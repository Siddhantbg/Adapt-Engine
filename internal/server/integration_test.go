package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/database"
	"user-personalization-engine/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "github.com/lib/pq"
)

// TestCoreSystemIntegration tests the complete chat flow end-to-end
// This validates: authentication → profile lookup → prompt adaptation → Gemini API → response
// Validates Requirements: 6.1, 2.1, 3.1, 3.2, 3.3, 3.5, 1.1, 1.2, 1.6
func TestCoreSystemIntegration(t *testing.T) {
	// Setup test environment
	testDB := setupTestDB(t)
	defer testDB.Close()

	// Create test server
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: os.Getenv("TEST_DATABASE_URL"),
		JWTSecret:   "test-jwt-secret",
		GoogleOAuth: config.GoogleOAuthConfig{
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURL:  "http://localhost:8080/auth/google/callback",
		},
		GeminiAPI: config.GeminiAPIConfig{
			APIKey:  "test-api-key", // Will be mocked
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
		},
	}

	server := New(cfg, testDB)
	
	// Create test user and profile
	userID := uuid.New()
	testUser := createTestUser(t, testDB, userID)
	
	// Generate JWT token for authentication
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err, "Failed to generate test JWT token")

	t.Run("Complete Chat Flow", func(t *testing.T) {
		// Test the complete chat flow
		testCompleteChatFlow(t, server, token, userID)
	})

	t.Run("Profile Management Flow", func(t *testing.T) {
		// Test profile retrieval and updates
		testProfileManagementFlow(t, server, token, userID)
	})

	t.Run("Behavior Tracking Flow", func(t *testing.T) {
		// Test feedback processing and profile updates
		testBehaviorTrackingFlow(t, server, token, userID)
	})

	t.Run("Error Handling", func(t *testing.T) {
		// Test error scenarios
		testErrorHandling(t, server, token)
	})
}

// testCompleteChatFlow tests the complete chat interaction flow
func testCompleteChatFlow(t *testing.T, server *Server, token string, userID uuid.UUID) {
	// Create request
	chatReq := ChatRequest{
		Message:   "Explain quantum computing",
		SessionID: uuid.New().String(),
	}

	reqBody, err := json.Marshal(chatReq)
	require.NoError(t, err)

	// Create HTTP request
	req := httptest.NewRequest("POST", "/api/v1/chat", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	// Create response recorder
	w := httptest.NewRecorder()

	// Execute request
	server.router.ServeHTTP(w, req)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code, "Chat endpoint should return 200 OK")

	var chatResp ChatResponse
	err = json.Unmarshal(w.Body.Bytes(), &chatResp)
	require.NoError(t, err, "Response should be valid JSON")

	// Verify response structure
	assert.NotEmpty(t, chatResp.Response, "Response should contain generated content")
	assert.NotEmpty(t, chatResp.SessionID, "Response should contain session ID")
	assert.GreaterOrEqual(t, chatResp.ResponseTimeMs, int64(0), "Response time should be non-negative")

	// Verify that interaction was recorded
	// Check if interaction exists in database
	var interactionCount int
	err = server.db.QueryRow("SELECT COUNT(*) FROM interactions WHERE user_id = $1", userID).Scan(&interactionCount)
	require.NoError(t, err)
	assert.Greater(t, interactionCount, 0, "Interaction should be recorded in database")

	t.Logf("Chat flow completed successfully. Response: %s", chatResp.Response[:min(100, len(chatResp.Response))])
}

// testProfileManagementFlow tests profile retrieval and updates
func testProfileManagementFlow(t *testing.T, server *Server, token string, userID uuid.UUID) {
	// Test profile retrieval
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Profile GET should return 200 OK")

	var profileResp ProfileResponse
	err := json.Unmarshal(w.Body.Bytes(), &profileResp)
	require.NoError(t, err, "Profile response should be valid JSON")

	// Verify default profile values
	assert.Equal(t, userID.String(), profileResp.UserID)
	assert.Equal(t, "medium", profileResp.LengthPreference)
	assert.Equal(t, "mixed", profileResp.StructurePreference)
	assert.Equal(t, 0.0, profileResp.LengthConfidence)
	assert.Equal(t, 0.0, profileResp.StructureConfidence)

	// Test profile update
	updateReq := ProfileUpdateRequest{
		LengthPreference:    "short",
		StructurePreference: "bullets",
	}

	reqBody, err := json.Marshal(updateReq)
	require.NoError(t, err)

	req = httptest.NewRequest("PUT", "/api/v1/profile", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Profile PUT should return 200 OK")

	var updateResp ProfileUpdateResponse
	err = json.Unmarshal(w.Body.Bytes(), &updateResp)
	require.NoError(t, err, "Profile update response should be valid JSON")

	assert.True(t, updateResp.Updated, "Profile should be marked as updated")
	assert.Equal(t, "short", updateResp.Profile.LengthPreference)
	assert.Equal(t, "bullets", updateResp.Profile.StructurePreference)
	assert.Equal(t, 0.9, updateResp.Profile.LengthConfidence) // Manual updates get high confidence
	assert.Equal(t, 0.9, updateResp.Profile.StructureConfidence)

	t.Logf("Profile management flow completed successfully")
}

// testBehaviorTrackingFlow tests feedback processing and profile updates
func testBehaviorTrackingFlow(t *testing.T, server *Server, token string, userID uuid.UUID) {
	// First, create an interaction to provide feedback on
	chatReq := ChatRequest{
		Message:   "Tell me about machine learning",
		SessionID: uuid.New().String(),
	}

	reqBody, err := json.Marshal(chatReq)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/api/v1/chat", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, "Chat request should succeed")

	// Get the interaction ID from the database
	var interactionID uuid.UUID
	err = server.db.QueryRow("SELECT id FROM interactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1", userID).Scan(&interactionID)
	require.NoError(t, err, "Should be able to find the interaction")

	// Now provide feedback
	feedbackReq := FeedbackRequest{
		InteractionID: interactionID.String(),
		Feedback:      "too long, make it shorter",
		FeedbackType:  "length",
	}

	reqBody, err = json.Marshal(feedbackReq)
	require.NoError(t, err)

	req = httptest.NewRequest("POST", "/api/v1/feedback", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()

	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Feedback should be processed successfully")

	var feedbackResp FeedbackResponse
	err = json.Unmarshal(w.Body.Bytes(), &feedbackResp)
	require.NoError(t, err, "Feedback response should be valid JSON")

	assert.True(t, feedbackResp.Recorded, "Feedback should be recorded")
	assert.Equal(t, "length", feedbackResp.FeedbackType)
	assert.True(t, feedbackResp.ProfileUpdated, "Profile should be updated")

	// Verify that the interaction was updated with feedback
	var storedFeedback sql.NullString
	var feedbackType sql.NullString
	err = server.db.QueryRow("SELECT user_feedback, feedback_type FROM interactions WHERE id = $1", interactionID).Scan(&storedFeedback, &feedbackType)
	require.NoError(t, err)

	assert.True(t, storedFeedback.Valid, "Feedback should be stored")
	assert.Equal(t, "too long, make it shorter", storedFeedback.String)
	assert.True(t, feedbackType.Valid, "Feedback type should be stored")
	assert.Equal(t, "length", feedbackType.String)

	t.Logf("Behavior tracking flow completed successfully")
}

// testErrorHandling tests various error scenarios
func testErrorHandling(t *testing.T, server *Server, token string) {
	// Test unauthorized access
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code, "Should require authentication")

	// Test invalid JSON
	req = httptest.NewRequest("POST", "/api/v1/chat", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code, "Should reject invalid JSON")

	// Test missing required fields
	chatReq := ChatRequest{} // Missing required Message field
	reqBody, _ := json.Marshal(chatReq)
	req = httptest.NewRequest("POST", "/api/v1/chat", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code, "Should reject missing required fields")

	// Test invalid profile update values
	updateReq := ProfileUpdateRequest{
		LengthPreference: "invalid", // Invalid enum value
	}
	reqBody, _ = json.Marshal(updateReq)
	req = httptest.NewRequest("PUT", "/api/v1/profile", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code, "Should reject invalid enum values")

	t.Logf("Error handling tests completed successfully")
}

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sql.DB {
	testDBURL := os.Getenv("TEST_DATABASE_URL")
	if testDBURL == "" {
		t.Skip("Skipping integration test: TEST_DATABASE_URL not set")
	}

	db, err := sql.Open("postgres", testDBURL)
	if err != nil {
		t.Skipf("Failed to connect to test database: %v (set TEST_DATABASE_URL to run database tests)", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Failed to ping test database: %v (ensure test database is running)", err)
	}

	// Run migrations to ensure schema is up to date
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Failed to run migrations on test database: %v", err)
	}

	// Clean up any existing test data
	cleanupTestData(t, db)

	return db
}

// createTestUser creates a test user in the database
func createTestUser(t *testing.T, db *sql.DB, userID uuid.UUID) *models.User {
	user := &models.User{
		ID:       userID,
		GoogleID: "test-google-id-" + userID.String(),
		Email:    "test-" + userID.String() + "@example.com",
		Name:     "Test User",
	}

	_, err := db.Exec(`
		INSERT INTO users (id, google_id, email, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		user.ID, user.GoogleID, user.Email, user.Name)
	require.NoError(t, err, "Failed to create test user")

	return user
}

// cleanupTestData removes any existing test data
func cleanupTestData(t *testing.T, db *sql.DB) {
	// Delete in order to respect foreign key constraints
	tables := []string{"interactions", "cognitive_profiles", "users"}
	
	for _, table := range tables {
		_, err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE email LIKE 'test-%%' OR google_id LIKE 'test-%%'", table))
		if err != nil {
			t.Logf("Warning: failed to clean up table %s: %v", table, err)
		}
	}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// generateTestJWT creates a JWT token for testing purposes
func generateTestJWT(secret string, userID uuid.UUID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"email":   email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
		"iss":     "user-personalization-engine",
		"sub":     userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// TestPromptAdaptationIntegration tests that prompt adaptation works correctly with different profiles
func TestPromptAdaptationIntegration(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: os.Getenv("TEST_DATABASE_URL"),
		JWTSecret:   "test-jwt-secret",
		GeminiAPI: config.GeminiAPIConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
		},
	}

	server := New(cfg, testDB)

	// Create test user with specific preferences
	userID := uuid.New()
	testUser := createTestUser(t, testDB, userID)
	
	// Create a default profile first
	_, err := server.profileService.CreateDefaultProfile(userID)
	require.NoError(t, err, "Failed to create default profile")

	// Update the profile with specific preferences
	profile := &models.CognitiveProfile{
		UserID:              userID,
		LengthPreference:    "short",
		StructurePreference: "bullets",
		LengthConfidence:    0.8,
		StructureConfidence: 0.7,
		InteractionCount:    5,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}

	err = server.profileService.UpdateProfile(profile)
	require.NoError(t, err, "Failed to update test profile")

	// Generate JWT token
	_, err = generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	// Test that prompt adaptation is applied
	originalPrompt := "Explain artificial intelligence"
	
	// The prompt shaper should modify the prompt based on the profile
	adaptedPrompt := server.promptShaper.ShapePrompt(originalPrompt, *profile)
	
	// Verify that adaptations are applied
	assert.Contains(t, adaptedPrompt, originalPrompt, "Original prompt should be preserved")
	
	adaptations := server.promptShaper.GetAppliedAdaptations(*profile)
	assert.Greater(t, len(adaptations), 0, "Should have adaptations applied")
	
	// Check that the adaptations match the profile preferences
	hasLengthAdaptation := false
	hasStructureAdaptation := false
	
	for _, adaptation := range adaptations {
		if adaptation == "length: short" {
			hasLengthAdaptation = true
		}
		if adaptation == "structure: bullets" {
			hasStructureAdaptation = true
		}
	}
	
	assert.True(t, hasLengthAdaptation, "Should apply length adaptation for high confidence preference")
	assert.True(t, hasStructureAdaptation, "Should apply structure adaptation for high confidence preference")

	t.Logf("Prompt adaptation integration test completed successfully")
	t.Logf("Original prompt: %s", originalPrompt)
	t.Logf("Adapted prompt: %s", adaptedPrompt)
	t.Logf("Applied adaptations: %v", adaptations)
}

// TestAuthenticationIntegration tests the authentication flow
func TestAuthenticationIntegration(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	cfg := &config.Config{
		JWTSecret: "test-jwt-secret",
	}

	server := New(cfg, testDB)

	// Create test user
	userID := uuid.New()
	testUser := createTestUser(t, testDB, userID)

	// Generate JWT token
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err, "Should be able to generate JWT token")
	assert.NotEmpty(t, token, "Token should not be empty")

	// Test token validation by making an authenticated request
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code, "Valid token should allow access to protected endpoint")

	// Test invalid token
	req = httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w = httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code, "Invalid token should be rejected")

	t.Logf("Authentication integration test completed successfully")
}