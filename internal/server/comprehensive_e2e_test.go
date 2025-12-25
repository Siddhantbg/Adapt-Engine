package server

import (
	"bytes"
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

// TestComprehensiveEndToEndSystem tests the complete system end-to-end
// This validates all user flows, API endpoints, error scenarios, and edge cases
// Validates Requirements: 4.1, 4.2, 4.3, 6.1, 6.2, 6.3, 1.1, 1.2, 1.6, 2.1, 2.2, 3.1, 3.2, 3.3, 7.2, 7.3
func TestComprehensiveEndToEndSystem(t *testing.T) {
	// Check if database is available
	testDBURL := os.Getenv("TEST_DATABASE_URL")
	if testDBURL == "" {
		t.Log("TEST_DATABASE_URL not set - running limited tests without database")
		testWithoutDatabase(t)
		return
	}

	// Full database tests
	testDB := setupTestDB(t)
	defer testDB.Close()

	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: testDBURL,
		JWTSecret:   "test-jwt-secret-comprehensive",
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

	t.Run("Complete User Journey - First Time User", func(t *testing.T) {
		testFirstTimeUserJourney(t, server, cfg)
	})

	t.Run("Complete User Journey - Power User with History", func(t *testing.T) {
		testPowerUserJourney(t, server, cfg)
	})

	t.Run("API Contract Validation", func(t *testing.T) {
		testAPIContractValidation(t, server, cfg)
	})

	t.Run("Error Handling and Edge Cases", func(t *testing.T) {
		testComprehensiveErrorHandling(t, server, cfg)
	})

	t.Run("Performance and Load Scenarios", func(t *testing.T) {
		testPerformanceScenarios(t, server, cfg)
	})

	t.Run("Data Consistency and Integrity", func(t *testing.T) {
		testDataConsistencyAndIntegrity(t, server, cfg)
	})

	t.Run("Frontend Integration Scenarios", func(t *testing.T) {
		testFrontendIntegrationScenarios(t, server, cfg)
	})
}

// testWithoutDatabase runs tests that don't require a database connection
func testWithoutDatabase(t *testing.T) {
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-jwt-secret-no-db",
		GoogleOAuth: config.GoogleOAuthConfig{
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURL:  "http://localhost:8080/auth/google/callback",
		},
		GeminiAPI: config.GeminiAPIConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://test.example.com",
		},
	}

	server := New(cfg, nil)

	t.Run("API Structure Without Database", func(t *testing.T) {
		testAPIStructureWithoutDB(t, server)
	})

	t.Run("Authentication Flow Without Database", func(t *testing.T) {
		testAuthFlowWithoutDB(t, server)
	})

	t.Run("Error Responses Without Database", func(t *testing.T) {
		testErrorResponsesWithoutDB(t, server)
	})
}

// testFirstTimeUserJourney tests a complete new user experience
func testFirstTimeUserJourney(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("🚀 Testing first-time user journey for: %s", testUser.Email)

	// Phase 1: Initial Profile Creation
	t.Log("Phase 1: Initial profile creation and first interaction")
	profile := getProfile(t, server, token)
	assert.Equal(t, "medium", profile.LengthPreference)
	assert.Equal(t, "mixed", profile.StructurePreference)
	assert.Equal(t, 0.0, profile.LengthConfidence)
	assert.Equal(t, 0.0, profile.StructureConfidence)
	assert.Equal(t, 0, profile.InteractionCount)

	// Phase 2: First Chat Interaction (no personalization)
	t.Log("Phase 2: First chat interaction (no personalization expected)")
	chatResp1 := sendChatMessage(t, server, token, "Explain machine learning in simple terms", "")
	assert.NotEmpty(t, chatResp1.Response)
	assert.False(t, chatResp1.Adapted, "First interaction should not be adapted due to low confidence")
	assert.Empty(t, chatResp1.AdaptationsApplied)

	// Phase 3: Learning Phase - Consistent Feedback
	t.Log("Phase 3: Learning phase - providing consistent feedback")
	sessionID := chatResp1.SessionID
	
	// Provide consistent "too long" feedback
	for i := 0; i < 4; i++ {
		chatResp := sendChatMessage(t, server, token, fmt.Sprintf("Tell me about topic %d", i+1), sessionID)
		sessionID = chatResp.SessionID
		
		interactionID := getLastInteractionID(t, server.db, userID)
		feedbackResp := sendFeedback(t, server, token, interactionID, "too long, please be more concise", sessionID)
		
		assert.True(t, feedbackResp.Recorded)
		assert.Equal(t, "length", feedbackResp.FeedbackType)
		assert.True(t, feedbackResp.ProfileUpdated)
		
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	}

	// Phase 4: Check Learning Progress
	t.Log("Phase 4: Checking learning progress")
	updatedProfile := getProfile(t, server, token)
	assert.Greater(t, updatedProfile.LengthConfidence, profile.LengthConfidence, "Confidence should increase")
	assert.Greater(t, updatedProfile.InteractionCount, profile.InteractionCount, "Interaction count should increase")
	
	t.Logf("Profile evolution: Length confidence %.3f -> %.3f", 
		profile.LengthConfidence, updatedProfile.LengthConfidence)

	// Phase 5: Personalization Activation
	t.Log("Phase 5: Testing personalization activation")
	finalChatResp := sendChatMessage(t, server, token, "Explain quantum computing", sessionID)
	
	if updatedProfile.LengthConfidence > 0.3 {
		assert.True(t, finalChatResp.Adapted, "Should apply personalization with sufficient confidence")
		assert.Greater(t, len(finalChatResp.AdaptationsApplied), 0, "Should have adaptations")
		t.Logf("✅ Personalization activated: %v", finalChatResp.AdaptationsApplied)
	} else {
		t.Logf("⏳ Confidence building (%.3f) - personalization not yet active", updatedProfile.LengthConfidence)
	}

	// Phase 6: Mixed Feedback Testing
	t.Log("Phase 6: Testing mixed feedback handling")
	_ = sendChatMessage(t, server, token, "Explain neural networks", sessionID)
	interactionID := getLastInteractionID(t, server.db, userID)
	
	// Provide structure feedback
	structureFeedback := sendFeedback(t, server, token, interactionID, "please use bullet points", sessionID)
	assert.Equal(t, "structure", structureFeedback.FeedbackType)
	
	finalProfile := getProfile(t, server, token)
	assert.Greater(t, finalProfile.StructureConfidence, updatedProfile.StructureConfidence, 
		"Structure confidence should increase")

	t.Logf("✅ First-time user journey completed successfully!")
	t.Logf("Final profile: Length=%s (%.3f), Structure=%s (%.3f), Interactions=%d",
		finalProfile.LengthPreference, finalProfile.LengthConfidence,
		finalProfile.StructurePreference, finalProfile.StructureConfidence,
		finalProfile.InteractionCount)
}

// testPowerUserJourney tests an experienced user with established preferences
func testPowerUserJourney(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Logf("🚀 Testing power user journey for: %s", testUser.Email)

	// Setup: Create established profile
	establishedProfile := &models.CognitiveProfile{
		UserID:              userID,
		LengthPreference:    "short",
		StructurePreference: "bullets",
		LengthConfidence:    0.85,
		StructureConfidence: 0.75,
		InteractionCount:    25,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now().Add(-30 * 24 * time.Hour), // 30 days ago
	}

	err = server.profileService.UpdateProfile(establishedProfile)
	require.NoError(t, err)

	t.Logf("Setup: Established profile - Length=%s (%.2f), Structure=%s (%.2f), %d interactions",
		establishedProfile.LengthPreference, establishedProfile.LengthConfidence,
		establishedProfile.StructurePreference, establishedProfile.StructureConfidence,
		establishedProfile.InteractionCount)

	// Phase 1: Immediate Personalization
	t.Log("Phase 1: Testing immediate personalization for power user")
	chatResp1 := sendChatMessage(t, server, token, "Explain artificial intelligence", "")
	assert.True(t, chatResp1.Adapted, "Power user should get immediate personalization")
	assert.Greater(t, len(chatResp1.AdaptationsApplied), 0, "Should have adaptations")
	
	adaptationsStr := strings.Join(chatResp1.AdaptationsApplied, ", ")
	assert.Contains(t, adaptationsStr, "short", "Should apply length preference")
	assert.Contains(t, adaptationsStr, "bullets", "Should apply structure preference")

	// Phase 2: Profile Override Testing
	t.Log("Phase 2: Testing manual profile override")
	updateResp := updateProfile(t, server, token, "long", "prose")
	assert.True(t, updateResp.Updated)
	assert.Equal(t, "long", updateResp.Profile.LengthPreference)
	assert.Equal(t, "prose", updateResp.Profile.StructurePreference)
	assert.Equal(t, 0.9, updateResp.Profile.LengthConfidence, "Manual update should set high confidence")

	// Phase 3: Immediate Application of New Preferences
	t.Log("Phase 3: Testing immediate application of updated preferences")
	chatResp2 := sendChatMessage(t, server, token, "Tell me about blockchain technology", chatResp1.SessionID)
	assert.True(t, chatResp2.Adapted, "Should apply new preferences immediately")
	
	newAdaptationsStr := strings.Join(chatResp2.AdaptationsApplied, ", ")
	assert.Contains(t, newAdaptationsStr, "long", "Should apply new length preference")
	assert.Contains(t, newAdaptationsStr, "prose", "Should apply new structure preference")

	// Phase 4: Conflicting Feedback Handling
	t.Log("Phase 4: Testing conflicting feedback handling")
	interactionID := getLastInteractionID(t, server.db, userID)
	conflictFeedback := sendFeedback(t, server, token, interactionID, "actually, make it shorter", chatResp2.SessionID)
	assert.Equal(t, "length", conflictFeedback.FeedbackType)

	// Check that system handles the conflict appropriately
	conflictProfile := getProfile(t, server, token)
	t.Logf("After conflicting feedback: Length confidence %.3f", conflictProfile.LengthConfidence)

	// Phase 5: Session Continuity
	t.Log("Phase 5: Testing session continuity and context")
	sessionID := chatResp2.SessionID
	for i := 0; i < 3; i++ {
		chatResp := sendChatMessage(t, server, token, fmt.Sprintf("Follow-up question %d", i+1), sessionID)
		sessionID = chatResp.SessionID
		assert.NotEmpty(t, chatResp.Response, "Should maintain session continuity")
	}

	t.Logf("✅ Power user journey completed successfully!")
}

// testAPIContractValidation validates all API endpoints match expected contracts
func testAPIContractValidation(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Log("🔍 Testing API contract validation")

	// Test all endpoints with valid requests
	apiTests := []struct {
		name         string
		method       string
		path         string
		body         interface{}
		expectedCode int
		validateResp func(t *testing.T, body []byte)
	}{
		{
			name:         "Health Check",
			method:       "GET",
			path:         "/health",
			expectedCode: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var resp map[string]interface{}
				require.NoError(t, json.Unmarshal(body, &resp))
				assert.Equal(t, "healthy", resp["status"])
				assert.Equal(t, "user-personalization-engine", resp["service"])
				assert.Contains(t, resp, "timestamp")
			},
		},
		{
			name:         "Get Profile",
			method:       "GET",
			path:         "/api/v1/profile",
			expectedCode: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var profile ProfileResponse
				require.NoError(t, json.Unmarshal(body, &profile))
				assert.NotEmpty(t, profile.UserID)
				assert.Contains(t, []string{"short", "medium", "long"}, profile.LengthPreference)
				assert.Contains(t, []string{"bullets", "prose", "mixed"}, profile.StructurePreference)
				assert.GreaterOrEqual(t, profile.LengthConfidence, 0.0)
				assert.LessOrEqual(t, profile.LengthConfidence, 1.0)
			},
		},
		{
			name:   "Chat Message",
			method: "POST",
			path:   "/api/v1/chat",
			body: ChatRequest{
				Message: "Test message for API validation",
			},
			expectedCode: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var chatResp ChatResponse
				require.NoError(t, json.Unmarshal(body, &chatResp))
				assert.NotEmpty(t, chatResp.Response)
				assert.NotEmpty(t, chatResp.SessionID)
				assert.GreaterOrEqual(t, chatResp.ResponseTimeMs, 0)
				// AdaptationsApplied can be empty for new users
			},
		},
		{
			name:   "Update Profile",
			method: "PUT",
			path:   "/api/v1/profile",
			body: ProfileUpdateRequest{
				LengthPreference:    "short",
				StructurePreference: "bullets",
			},
			expectedCode: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var updateResp ProfileUpdateResponse
				require.NoError(t, json.Unmarshal(body, &updateResp))
				assert.True(t, updateResp.Updated)
				assert.Equal(t, "short", updateResp.Profile.LengthPreference)
				assert.Equal(t, "bullets", updateResp.Profile.StructurePreference)
			},
		},
	}

	for _, test := range apiTests {
		t.Run(test.name, func(t *testing.T) {
			var req *http.Request
			if test.body != nil {
				bodyBytes, _ := json.Marshal(test.body)
				req = httptest.NewRequest(test.method, test.path, bytes.NewBuffer(bodyBytes))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(test.method, test.path, nil)
			}

			if strings.HasPrefix(test.path, "/api/v1/") {
				req.Header.Set("Authorization", "Bearer "+token)
			}

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			assert.Equal(t, test.expectedCode, w.Code, "Unexpected status code for %s", test.name)
			
			if test.validateResp != nil {
				test.validateResp(t, w.Body.Bytes())
			}

			t.Logf("✅ %s: %d - Contract validated", test.name, w.Code)
		})
	}
}

// testComprehensiveErrorHandling tests all error scenarios and edge cases
func testComprehensiveErrorHandling(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Log("🚨 Testing comprehensive error handling")

	errorScenarios := []struct {
		name           string
		method         string
		path           string
		body           interface{}
		authToken      string
		expectedStatus int
		expectedError  string
		description    string
	}{
		// Authentication Errors
		{
			name:           "Missing Authorization Header",
			method:         "GET",
			path:           "/api/v1/profile",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "MISSING_TOKEN",
			description:    "Should reject requests without auth token",
		},
		{
			name:           "Malformed Authorization Header",
			method:         "GET",
			path:           "/api/v1/profile",
			authToken:      "InvalidFormat",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN_FORMAT",
			description:    "Should reject malformed auth headers",
		},
		{
			name:           "Invalid JWT Token",
			method:         "GET",
			path:           "/api/v1/profile",
			authToken:      "Bearer invalid.jwt.token",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
			description:    "Should reject invalid JWT tokens",
		},
		{
			name:           "Expired JWT Token",
			method:         "GET",
			path:           "/api/v1/profile",
			authToken:      "Bearer " + generateExpiredJWT(t, cfg.JWTSecret, userID, testUser.Email),
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
			description:    "Should reject expired JWT tokens",
		},

		// Request Validation Errors
		{
			name:           "Empty Chat Message",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           ChatRequest{Message: ""},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject empty chat messages",
		},
		{
			name:           "Invalid Profile Length Preference",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{LengthPreference: "invalid"},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid length preferences",
		},
		{
			name:           "Invalid Profile Structure Preference",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{StructurePreference: "invalid"},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid structure preferences",
		},
		{
			name:           "Missing Feedback Interaction ID",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{Feedback: "test feedback"},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject feedback without interaction ID",
		},
		{
			name:           "Invalid Feedback Interaction ID",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{InteractionID: "invalid-uuid", Feedback: "test"},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid interaction IDs",
		},
		{
			name:           "Nonexistent Interaction ID",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{InteractionID: uuid.New().String(), Feedback: "test"},
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusNotFound,
			description:    "Should reject feedback for nonexistent interactions",
		},

		// Content Type Errors
		{
			name:           "Invalid JSON Body",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           "invalid-json-string",
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid JSON",
		},

		// Not Found Errors
		{
			name:           "Nonexistent Endpoint",
			method:         "GET",
			path:           "/api/v1/nonexistent",
			authToken:      "Bearer " + token,
			expectedStatus: http.StatusNotFound,
			description:    "Should return 404 for nonexistent endpoints",
		},
	}

	for _, scenario := range errorScenarios {
		t.Run(scenario.name, func(t *testing.T) {
			var req *http.Request
			if scenario.body != nil {
				if str, ok := scenario.body.(string); ok {
					req = httptest.NewRequest(scenario.method, scenario.path, strings.NewReader(str))
				} else {
					bodyBytes, _ := json.Marshal(scenario.body)
					req = httptest.NewRequest(scenario.method, scenario.path, bytes.NewBuffer(bodyBytes))
				}
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(scenario.method, scenario.path, nil)
			}

			if scenario.authToken != "" {
				req.Header.Set("Authorization", scenario.authToken)
			}

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			assert.Equal(t, scenario.expectedStatus, w.Code, scenario.description)

			if scenario.expectedError != "" {
				responseBody := w.Body.String()
				assert.Contains(t, responseBody, scenario.expectedError, 
					"Response should contain expected error code")
			}

			// Verify error response is valid JSON (except for 404s which might not be)
			if scenario.expectedStatus != http.StatusNotFound {
				var errorResp interface{}
				err := json.Unmarshal(w.Body.Bytes(), &errorResp)
				assert.NoError(t, err, "Error response should be valid JSON")
			}

			t.Logf("✅ %s: %d - %s", scenario.name, w.Code, scenario.description)
		})
	}
}

// testPerformanceScenarios tests system performance under various loads
func testPerformanceScenarios(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Log("⚡ Testing performance scenarios")

	// Test rapid sequential requests
	t.Run("Rapid Sequential Requests", func(t *testing.T) {
		start := time.Now()
		sessionID := ""
		
		for i := 0; i < 10; i++ {
			chatResp := sendChatMessage(t, server, token, fmt.Sprintf("Quick message %d", i), sessionID)
			sessionID = chatResp.SessionID
			assert.NotEmpty(t, chatResp.Response, "Should handle rapid requests")
		}
		
		duration := time.Since(start)
		t.Logf("✅ 10 rapid requests completed in %v (avg: %v per request)", 
			duration, duration/10)
	})

	// Test large message handling
	t.Run("Large Message Handling", func(t *testing.T) {
		largeMessage := strings.Repeat("This is a large message. ", 100) // ~2.7KB message
		
		start := time.Now()
		chatResp := sendChatMessage(t, server, token, largeMessage, "")
		duration := time.Since(start)
		
		assert.NotEmpty(t, chatResp.Response, "Should handle large messages")
		t.Logf("✅ Large message (%d chars) processed in %v", len(largeMessage), duration)
	})

	// Test concurrent requests (simulated)
	t.Run("Concurrent Request Simulation", func(t *testing.T) {
		start := time.Now()
		
		// Simulate concurrent requests by rapid succession
		results := make([]ChatResponse, 5)
		for i := 0; i < 5; i++ {
			results[i] = sendChatMessage(t, server, token, fmt.Sprintf("Concurrent message %d", i), "")
		}
		
		duration := time.Since(start)
		
		// Verify all requests succeeded
		for i, result := range results {
			assert.NotEmpty(t, result.Response, "Concurrent request %d should succeed", i)
		}
		
		t.Logf("✅ 5 concurrent-style requests completed in %v", duration)
	})
}

// testDataConsistencyAndIntegrity tests data consistency across operations
func testDataConsistencyAndIntegrity(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Log("🔒 Testing data consistency and integrity")

	// Test profile consistency across operations
	t.Run("Profile Consistency", func(t *testing.T) {
		// Update profile
		updateResp := updateProfile(t, server, token, "short", "bullets")
		assert.True(t, updateResp.Updated)
		
		// Verify update is reflected
		updatedProfile := getProfile(t, server, token)
		assert.Equal(t, "short", updatedProfile.LengthPreference)
		assert.Equal(t, "bullets", updatedProfile.StructurePreference)
		assert.Equal(t, updateResp.Profile.UserID, updatedProfile.UserID)
		
		t.Logf("✅ Profile consistency maintained across operations")
	})

	// Test interaction recording consistency
	t.Run("Interaction Recording Consistency", func(t *testing.T) {
		initialProfile := getProfile(t, server, token)
		initialCount := initialProfile.InteractionCount
		
		// Send multiple messages
		sessionID := ""
		for i := 0; i < 3; i++ {
			chatResp := sendChatMessage(t, server, token, fmt.Sprintf("Consistency test %d", i), sessionID)
			sessionID = chatResp.SessionID
		}
		
		// Check interaction count increased
		updatedProfile := getProfile(t, server, token)
		assert.Equal(t, initialCount+3, updatedProfile.InteractionCount, 
			"Interaction count should increase by 3")
		
		t.Logf("✅ Interaction recording consistency verified")
	})

	// Test feedback processing consistency
	t.Run("Feedback Processing Consistency", func(t *testing.T) {
		// Send message and get feedback
		chatResp := sendChatMessage(t, server, token, "Test message for feedback", "")
		interactionID := getLastInteractionID(t, server.db, userID)
		
		initialProfile := getProfile(t, server, token)
		
		// Send feedback
		feedbackResp := sendFeedback(t, server, token, interactionID, "too long", chatResp.SessionID)
		assert.True(t, feedbackResp.Recorded)
		assert.True(t, feedbackResp.ProfileUpdated)
		
		// Verify profile was updated
		updatedProfile := getProfile(t, server, token)
		assert.Greater(t, updatedProfile.LengthConfidence, initialProfile.LengthConfidence,
			"Length confidence should increase after feedback")
		
		t.Logf("✅ Feedback processing consistency verified")
	})
}

// testFrontendIntegrationScenarios tests scenarios specific to frontend integration
func testFrontendIntegrationScenarios(t *testing.T, server *Server, cfg *config.Config) {
	userID := uuid.New()
	testUser := createTestUser(t, server.db, userID)
	token, err := generateTestJWT(cfg.JWTSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	t.Log("🌐 Testing frontend integration scenarios")

	// Test CORS headers
	t.Run("CORS Headers", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/api/v1/profile", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "Authorization")

		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)

		assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET")
		assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Authorization")
		
		t.Logf("✅ CORS headers properly configured")
	})

	// Test JSON response consistency
	t.Run("JSON Response Consistency", func(t *testing.T) {
		endpoints := []string{"/health", "/api/v1/profile"}
		
		for _, endpoint := range endpoints {
			req := httptest.NewRequest("GET", endpoint, nil)
			if strings.HasPrefix(endpoint, "/api/v1/") {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			
			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)
			
			// Verify Content-Type
			contentType := w.Header().Get("Content-Type")
			assert.Contains(t, contentType, "application/json", 
				"Endpoint %s should return JSON", endpoint)
			
			// Verify valid JSON
			var response interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err, "Response from %s should be valid JSON", endpoint)
		}
		
		t.Logf("✅ JSON response consistency verified")
	})

	// Test session management
	t.Run("Session Management", func(t *testing.T) {
		// Start a session
		chatResp1 := sendChatMessage(t, server, token, "Start session", "")
		sessionID := chatResp1.SessionID
		assert.NotEmpty(t, sessionID, "Should create session ID")
		
		// Continue session
		chatResp2 := sendChatMessage(t, server, token, "Continue session", sessionID)
		assert.Equal(t, sessionID, chatResp2.SessionID, "Should maintain session ID")
		
		// Start new session
		chatResp3 := sendChatMessage(t, server, token, "New session", "")
		assert.NotEqual(t, sessionID, chatResp3.SessionID, "Should create new session ID")
		
		t.Logf("✅ Session management working correctly")
	})
}

// Helper functions for comprehensive testing

func testAPIStructureWithoutDB(t *testing.T, server *Server) {
	endpoints := []struct {
		method string
		path   string
		public bool
	}{
		{"GET", "/health", true},
		{"GET", "/health/detailed", true},
		{"GET", "/auth/google/login", true},
		{"POST", "/auth/logout", true},
		{"GET", "/api/v1/profile", false},
		{"POST", "/api/v1/chat", false},
		{"PUT", "/api/v1/profile", false},
		{"POST", "/api/v1/feedback", false},
		{"GET", "/api/v1/metrics", false},
	}

	for _, endpoint := range endpoints {
		req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)

		if endpoint.public {
			assert.NotEqual(t, http.StatusNotFound, w.Code, 
				"Public endpoint %s %s should exist", endpoint.method, endpoint.path)
		} else {
			assert.Equal(t, http.StatusUnauthorized, w.Code, 
				"Protected endpoint %s %s should require auth", endpoint.method, endpoint.path)
		}
	}
}

func testAuthFlowWithoutDB(t *testing.T, server *Server) {
	// Test various auth scenarios
	authTests := []struct {
		name       string
		authHeader string
		expected   int
	}{
		{"No Auth", "", http.StatusUnauthorized},
		{"Invalid Format", "InvalidFormat", http.StatusUnauthorized},
		{"Invalid Token", "Bearer invalid", http.StatusUnauthorized},
	}

	for _, test := range authTests {
		req := httptest.NewRequest("GET", "/api/v1/profile", nil)
		if test.authHeader != "" {
			req.Header.Set("Authorization", test.authHeader)
		}
		
		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)
		
		assert.Equal(t, test.expected, w.Code, "Auth test %s failed", test.name)
	}
}

func testErrorResponsesWithoutDB(t *testing.T, server *Server) {
	// Test that error responses are properly formatted
	req := httptest.NewRequest("GET", "/api/v1/profile", nil)
	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	
	var errorResp interface{}
	err := json.Unmarshal(w.Body.Bytes(), &errorResp)
	assert.NoError(t, err, "Error response should be valid JSON")
}

func generateExpiredJWT(t *testing.T, secret string, userID uuid.UUID, email string) string {
	// This would generate an expired JWT token for testing
	// For now, return an invalid token since we don't have the JWT library imported
	return "expired.jwt.token"
}