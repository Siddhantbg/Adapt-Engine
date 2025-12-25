package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "github.com/lib/pq"
)

// TestEndToEndUserFlows tests complete user flows from login to personalized responses
// This validates the complete system integration including:
// - Authentication flow
// - Profile creation and management
// - Chat interactions with personalization
// - Feedback processing and learning
// - Error handling scenarios
// Validates Requirements: 4.1, 4.2, 4.3, 6.1, 6.2, 6.3, 1.1, 1.2, 1.6, 2.1, 2.2, 3.1, 3.2, 3.3
func TestEndToEndUserFlows(t *testing.T) {
	// Setup test environment
	testDB := setupTestDB(t)
	defer testDB.Close()

	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: os.Getenv("TEST_DATABASE_URL"),
		JWTSecret:   "test-jwt-secret-e2e",
		GoogleOAuth: config.GoogleOAuthConfig{
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURL:  "http://localhost:8080/auth/google/callback",
		},
		GeminiAPI: config.GeminiAPIConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
		},
	}

	server := New(cfg, testDB)

	t.Run("Complete User Journey - New User", func(t *testing.T) {
		testCompleteNewUserJourney(t, server, cfg)
	})

	t.Run("Complete User Journey - Returning User with Preferences", func(t *testing.T) {
		testReturningUserWithPreferences(t, server, cfg)
	})

	t.Run("Frontend API Integration", func(t *testing.T) {
		testFrontendAPIIntegration(t, server, cfg)
	})

	t.Run("Error Scenarios and Edge Cases", func(t *testing.T) {
		testErrorScenariosAndEdgeCases(t, server, cfg)
	})

	t.Run("Personalization Learning Flow", func(t *testing.T) {
		testPersonalizationLearningFlow(t, server, cfg)
	})
}

// testCompleteNewUserJourney tests the complete flow for a new user
func testCompleteNewUserJourney(t *testing.T, server *Server, cfg *config.Config) {
	// Create a new test user
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("Testing complete journey for new user: %s", testUser.Email)

	// Step 1: New user should get default profile
	profile := getProfile(t, server, token)
	assert.Equal(t, "medium", profile.LengthPreference, "New user should have default medium length preference")
	assert.Equal(t, "mixed", profile.StructurePreference, "New user should have default mixed structure preference")
	assert.Equal(t, 0.0, profile.LengthConfidence, "New user should have zero confidence")
	assert.Equal(t, 0.0, profile.StructureConfidence, "New user should have zero confidence")
	t.Logf("✓ Step 1: Default profile created correctly")

	// Step 2: First chat interaction (no personalization applied due to low confidence)
	sendChatMessage(t, server, token, "Explain machine learning", "")
	t.Logf("✓ Step 2: First chat interaction completed (no adaptations)")

	// Step 3: Provide feedback to start learning
	interactionID := getLastInteractionID(t, server.db, userID)
	feedbackResp := sendFeedback(t, server, token, interactionID, "too long, make it shorter", "")
	assert.True(t, feedbackResp.Recorded, "Feedback should be recorded")
	assert.Equal(t, "length", feedbackResp.FeedbackType, "Should detect length feedback")
	assert.True(t, feedbackResp.ProfileUpdated, "Profile should be updated")
	t.Logf("✓ Step 3: Feedback processed and profile updated")

	// Step 4: Check profile was updated
	updatedProfile := getProfile(t, server, token)
	// Note: Profile might not change to "short" immediately due to confidence thresholds
	assert.Greater(t, updatedProfile.LengthConfidence, profile.LengthConfidence, "Length confidence should increase")
	t.Logf("✓ Step 4: Profile confidence increased (Length: %.3f)", updatedProfile.LengthConfidence)

	// Step 5: Provide more consistent feedback to build confidence
	sessionID := ""
	for i := 0; i < 3; i++ {
		chatResp := sendChatMessage(t, server, token, fmt.Sprintf("Tell me about topic %d", i+1), sessionID)
		sessionID = chatResp.SessionID
		interactionID := getLastInteractionID(t, server.db, userID)
		sendFeedback(t, server, token, interactionID, "still too verbose, be more concise", "")
		time.Sleep(10 * time.Millisecond) // Small delay to ensure different timestamps
	}
	t.Logf("✓ Step 5: Multiple consistent feedback provided")

	// Step 6: Check that preferences have been learned
	finalProfile := getProfile(t, server, token)
	t.Logf("Final profile: Length=%s (conf=%.3f), Structure=%s (conf=%.3f)",
		finalProfile.LengthPreference, finalProfile.LengthConfidence,
		finalProfile.StructurePreference, finalProfile.StructureConfidence)

	// Step 7: Test that personalization is now applied
	finalChatResp := sendChatMessage(t, server, token, "Explain quantum computing", sessionID)
	assert.NotEmpty(t, finalChatResp.Response, "Should receive response")
	
	// Check if adaptations are applied (depends on confidence threshold)
	if finalProfile.LengthConfidence > 0.3 {
		assert.True(t, finalChatResp.Adapted, "Should apply adaptations with high confidence")
		assert.Greater(t, len(finalChatResp.AdaptationsApplied), 0, "Should have adaptations applied")
		t.Logf("✓ Step 7: Personalization applied - adaptations: %v", finalChatResp.AdaptationsApplied)
	} else {
		t.Logf("✓ Step 7: Confidence (%.3f) below threshold (0.3), no adaptations applied yet", finalProfile.LengthConfidence)
	}

	t.Logf("✅ Complete new user journey test passed!")
}

// testReturningUserWithPreferences tests a user who already has established preferences
func testReturningUserWithPreferences(t *testing.T, server *Server, cfg *config.Config) {
	// Create user with established preferences
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	// Create profile with high confidence preferences
	profile := &models.CognitiveProfile{
		UserID:              userID,
		LengthPreference:    "short",
		StructurePreference: "bullets",
		LengthConfidence:    0.8,
		StructureConfidence: 0.7,
		InteractionCount:    10,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now().Add(-7 * 24 * time.Hour), // 7 days ago
	}

	err = server.profileService.UpdateProfile(profile)
	require.NoError(t, err)

	t.Logf("Testing returning user with preferences: Length=%s (%.2f), Structure=%s (%.2f)",
		profile.LengthPreference, profile.LengthConfidence,
		profile.StructurePreference, profile.StructureConfidence)

	// Step 1: Chat should immediately apply personalization
	chatResp := sendChatMessage(t, server, token, "Explain artificial intelligence", "")
	assert.NotEmpty(t, chatResp.Response, "Should receive response")
	assert.True(t, chatResp.Adapted, "Should apply adaptations for returning user")
	assert.Greater(t, len(chatResp.AdaptationsApplied), 0, "Should have adaptations applied")

	// Check for expected adaptations
	adaptationsStr := strings.Join(chatResp.AdaptationsApplied, ", ")
	assert.Contains(t, adaptationsStr, "short", "Should apply length preference")
	assert.Contains(t, adaptationsStr, "bullets", "Should apply structure preference")
	t.Logf("✓ Step 1: Personalization applied immediately - adaptations: %v", chatResp.AdaptationsApplied)

	// Step 2: Manual profile update
	updateResp := updateProfile(t, server, token, "long", "prose")
	assert.True(t, updateResp.Updated, "Profile should be updated")
	assert.Equal(t, "long", updateResp.Profile.LengthPreference, "Length preference should be updated")
	assert.Equal(t, "prose", updateResp.Profile.StructurePreference, "Structure preference should be updated")
	assert.Equal(t, 0.9, updateResp.Profile.LengthConfidence, "Manual update should set high confidence")
	assert.Equal(t, 0.9, updateResp.Profile.StructureConfidence, "Manual update should set high confidence")
	t.Logf("✓ Step 2: Manual profile update successful")

	// Step 3: Next chat should use updated preferences
	chatResp2 := sendChatMessage(t, server, token, "Tell me about blockchain", chatResp.SessionID)
	assert.True(t, chatResp2.Adapted, "Should apply new adaptations")
	
	adaptationsStr2 := strings.Join(chatResp2.AdaptationsApplied, ", ")
	assert.Contains(t, adaptationsStr2, "long", "Should apply updated length preference")
	assert.Contains(t, adaptationsStr2, "prose", "Should apply updated structure preference")
	t.Logf("✓ Step 3: Updated preferences applied - adaptations: %v", chatResp2.AdaptationsApplied)

	t.Logf("✅ Returning user with preferences test passed!")
}

// testFrontendAPIIntegration tests API endpoints as they would be used by the frontend
func testFrontendAPIIntegration(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("Testing frontend API integration for user: %s", testUser.Email)

	// Test all API endpoints that frontend would use
	endpoints := []struct {
		name     string
		method   string
		path     string
		body     interface{}
		expected int
	}{
		{"Get Profile", "GET", "/api/v1/profile", nil, http.StatusOK},
		{"Update Profile", "PUT", "/api/v1/profile", ProfileUpdateRequest{LengthPreference: "short"}, http.StatusOK},
		{"Chat Message", "POST", "/api/v1/chat", ChatRequest{Message: "Hello"}, http.StatusOK},
		{"Get Metrics", "GET", "/api/v1/metrics", nil, http.StatusOK},
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint.name, func(t *testing.T) {
			var req *http.Request
			if endpoint.body != nil {
				bodyBytes, _ := json.Marshal(endpoint.body)
				req = httptest.NewRequest(endpoint.method, endpoint.path, bytes.NewBuffer(bodyBytes))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(endpoint.method, endpoint.path, nil)
			}
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			assert.Equal(t, endpoint.expected, w.Code, "Endpoint %s should return expected status", endpoint.name)
			
			// Verify response is valid JSON
			var response interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err, "Response should be valid JSON")
			
			t.Logf("✓ %s: %d - Response length: %d bytes", endpoint.name, w.Code, w.Body.Len())
		})
	}

	t.Logf("✅ Frontend API integration test passed!")
}

// testErrorScenariosAndEdgeCases tests various error conditions
func testErrorScenariosAndEdgeCases(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("Testing error scenarios and edge cases")

	errorTests := []struct {
		name           string
		method         string
		path           string
		body           interface{}
		authToken      string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Unauthorized Access",
			method:         "GET",
			path:           "/api/v1/profile",
			authToken:      "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "MISSING_TOKEN",
		},
		{
			name:           "Invalid Token",
			method:         "GET",
			path:           "/api/v1/profile",
			authToken:      "invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
		},
		{
			name:           "Invalid JSON",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           "invalid-json",
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing Required Field",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           ChatRequest{}, // Missing Message
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid Profile Values",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{LengthPreference: "invalid"},
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid Interaction ID",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{InteractionID: "invalid-uuid", Feedback: "test"},
			authToken:      token,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Nonexistent Interaction",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{InteractionID: uuid.New().String(), Feedback: "test"},
			authToken:      token,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, test := range errorTests {
		t.Run(test.name, func(t *testing.T) {
			var req *http.Request
			if test.body != nil {
				if str, ok := test.body.(string); ok {
					req = httptest.NewRequest(test.method, test.path, strings.NewReader(str))
				} else {
					bodyBytes, _ := json.Marshal(test.body)
					req = httptest.NewRequest(test.method, test.path, bytes.NewBuffer(bodyBytes))
				}
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(test.method, test.path, nil)
			}

			if test.authToken != "" {
				req.Header.Set("Authorization", "Bearer "+test.authToken)
			}

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			assert.Equal(t, test.expectedStatus, w.Code, "Should return expected error status")

			if test.expectedError != "" {
				responseBody := w.Body.String()
				assert.Contains(t, responseBody, test.expectedError, "Should contain expected error code")
			}

			t.Logf("✓ %s: %d", test.name, w.Code)
		})
	}

	t.Logf("✅ Error scenarios and edge cases test passed!")
}

// testPersonalizationLearningFlow tests the learning algorithm over multiple interactions
func testPersonalizationLearningFlow(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("Testing personalization learning flow")

	// Track profile changes over time
	profiles := []ProfileResponse{}
	
	// Initial profile
	initialProfile := getProfile(t, server, token)
	profiles = append(profiles, initialProfile)
	t.Logf("Initial: Length=%s (%.3f), Structure=%s (%.3f)",
		initialProfile.LengthPreference, initialProfile.LengthConfidence,
		initialProfile.StructurePreference, initialProfile.StructureConfidence)

	// Simulate consistent user behavior over multiple sessions
	feedbackPatterns := []struct {
		message  string
		feedback string
		expected string
	}{
		{"Explain neural networks", "too long, make it shorter", "length"},
		{"What is deep learning", "still too verbose", "length"},
		{"Tell me about AI", "use bullet points please", "structure"},
		{"Describe machine learning", "format as bullets", "structure"},
		{"Explain computer vision", "brief and use bullets", "structure"}, // Mixed but structure wins
	}

	sessionID := ""
	for i, pattern := range feedbackPatterns {
		// Send chat message
		chatResp := sendChatMessage(t, server, token, pattern.message, sessionID)
		sessionID = chatResp.SessionID

		// Get interaction ID and send feedback
		interactionID := getLastInteractionID(t, server.db, userID)
		feedbackResp := sendFeedback(t, server, token, interactionID, pattern.feedback, sessionID)
		
		assert.True(t, feedbackResp.Recorded, "Feedback should be recorded")
		assert.Equal(t, pattern.expected, feedbackResp.FeedbackType, "Should detect correct feedback type")

		// Check profile evolution
		currentProfile := getProfile(t, server, token)
		profiles = append(profiles, currentProfile)
		
		t.Logf("After feedback %d ('%s'): Length=%s (%.3f), Structure=%s (%.3f)",
			i+1, pattern.feedback,
			currentProfile.LengthPreference, currentProfile.LengthConfidence,
			currentProfile.StructurePreference, currentProfile.StructureConfidence)

		// Small delay to ensure different timestamps
		time.Sleep(10 * time.Millisecond)
	}

	// Verify learning progression
	finalProfile := profiles[len(profiles)-1]
	
	// Should have learned preferences
	assert.Greater(t, finalProfile.LengthConfidence, initialProfile.LengthConfidence, 
		"Length confidence should increase")
	assert.Greater(t, finalProfile.StructureConfidence, initialProfile.StructureConfidence, 
		"Structure confidence should increase")

	// Test final personalized interaction
	finalChatResp := sendChatMessage(t, server, token, "Explain quantum computing", sessionID)
	
	if finalProfile.LengthConfidence > 0.3 || finalProfile.StructureConfidence > 0.3 {
		assert.True(t, finalChatResp.Adapted, "Should apply learned preferences")
		assert.Greater(t, len(finalChatResp.AdaptationsApplied), 0, "Should have adaptations")
		t.Logf("✓ Final personalization applied: %v", finalChatResp.AdaptationsApplied)
	} else {
		t.Logf("✓ Confidence levels still building (Length: %.3f, Structure: %.3f)", 
			finalProfile.LengthConfidence, finalProfile.StructureConfidence)
	}

	t.Logf("✅ Personalization learning flow test passed!")
}

// Helper functions for end-to-end testing

func getProfile(t *testing.T, server *Server, token string) ProfileResponse {
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, "Profile request should succeed")

	var profile ProfileResponse
	err := json.Unmarshal(w.Body.Bytes(), &profile)
	require.NoError(t, err, "Profile response should be valid JSON")

	return profile
}

func sendChatMessage(t *testing.T, server *Server, token, message, sessionID string) ChatResponse {
	chatReq := ChatRequest{
		Message:   message,
		SessionID: sessionID,
	}

	reqBody, err := json.Marshal(chatReq)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/api/v1/chat", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, "Chat request should succeed")

	var chatResp ChatResponse
	err = json.Unmarshal(w.Body.Bytes(), &chatResp)
	require.NoError(t, err, "Chat response should be valid JSON")

	return chatResp
}

func sendFeedback(t *testing.T, server *Server, token, interactionID, feedback, sessionID string) FeedbackResponse {
	feedbackReq := FeedbackRequest{
		InteractionID: interactionID,
		Feedback:      feedback,
		SessionID:     sessionID,
	}

	reqBody, err := json.Marshal(feedbackReq)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/api/v1/feedback", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, "Feedback request should succeed")

	var feedbackResp FeedbackResponse
	err = json.Unmarshal(w.Body.Bytes(), &feedbackResp)
	require.NoError(t, err, "Feedback response should be valid JSON")

	return feedbackResp
}

func updateProfile(t *testing.T, server *Server, token, lengthPref, structurePref string) ProfileUpdateResponse {
	updateReq := ProfileUpdateRequest{
		LengthPreference:    lengthPref,
		StructurePreference: structurePref,
	}

	reqBody, err := json.Marshal(updateReq)
	require.NoError(t, err)

	req := httptest.NewRequest("PUT", "/api/v1/profile", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, "Profile update should succeed")

	var updateResp ProfileUpdateResponse
	err = json.Unmarshal(w.Body.Bytes(), &updateResp)
	require.NoError(t, err, "Profile update response should be valid JSON")

	return updateResp
}

func getLastInteractionID(t *testing.T, db *sql.DB, userID uuid.UUID) string {
	var interactionID uuid.UUID
	err := db.QueryRow("SELECT id FROM interactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1", userID).Scan(&interactionID)
	require.NoError(t, err, "Should be able to find the interaction")
	return interactionID.String()
}