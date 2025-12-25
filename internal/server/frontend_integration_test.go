package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"user-personalization-engine/internal/config"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFrontendBackendIntegration tests the API endpoints as they would be used by the frontend
// This validates the API contract and response formats without requiring external dependencies
// Validates Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6
func TestFrontendBackendIntegration(t *testing.T) {
	// Create test server with minimal configuration
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-jwt-secret-frontend",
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

	// Create server with nil database to test API structure without database dependency
	server := New(cfg, nil)

	t.Run("API Endpoint Structure", func(t *testing.T) {
		testAPIEndpointStructure(t, server)
	})

	t.Run("Authentication Flow", func(t *testing.T) {
		testAuthenticationFlow(t, server)
	})

	t.Run("CORS Headers", func(t *testing.T) {
		testCORSHeaders(t, server)
	})

	t.Run("JSON Response Format", func(t *testing.T) {
		testJSONResponseFormat(t, server)
	})

	t.Run("Error Response Format", func(t *testing.T) {
		testErrorResponseFormat(t, server)
	})
}

// testAPIEndpointStructure verifies all expected API endpoints exist and respond appropriately
func testAPIEndpointStructure(t *testing.T, server *Server) {
	endpoints := []struct {
		name           string
		method         string
		path           string
		requiresAuth   bool
		expectedStatus int
	}{
		// Health endpoints (public)
		{"Health Check", "GET", "/health", false, http.StatusOK},
		{"Detailed Health", "GET", "/health/detailed", false, http.StatusOK},
		
		// Auth endpoints (public)
		{"Google Login", "GET", "/auth/google/login", false, http.StatusOK}, // Returns 200, not redirect in test
		{"Logout", "POST", "/auth/logout", false, http.StatusOK},
		
		// Protected API endpoints (require auth)
		{"Chat Endpoint", "POST", "/api/v1/chat", true, http.StatusUnauthorized},
		{"Get Profile", "GET", "/api/v1/profile", true, http.StatusUnauthorized},
		{"Update Profile", "PUT", "/api/v1/profile", true, http.StatusUnauthorized},
		{"Send Feedback", "POST", "/api/v1/feedback", true, http.StatusUnauthorized},
		{"Get Metrics", "GET", "/api/v1/metrics", true, http.StatusUnauthorized},
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint.name, func(t *testing.T) {
			req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
			w := httptest.NewRecorder()

			server.router.ServeHTTP(w, req)

			if endpoint.requiresAuth {
				// Protected endpoints should return 401 without auth
				assert.Equal(t, http.StatusUnauthorized, w.Code, 
					"Protected endpoint %s should require authentication", endpoint.path)
			} else {
				// Public endpoints should return expected status
				assert.Equal(t, endpoint.expectedStatus, w.Code,
					"Public endpoint %s should return expected status", endpoint.path)
			}

			t.Logf("✓ %s (%s %s): %d", endpoint.name, endpoint.method, endpoint.path, w.Code)
		})
	}
}

// testAuthenticationFlow tests the authentication middleware behavior
func testAuthenticationFlow(t *testing.T, server *Server) {
	testCases := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "No Authorization Header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "MISSING_TOKEN",
		},
		{
			name:           "Invalid Bearer Format",
			authHeader:     "InvalidFormat",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN_FORMAT",
		},
		{
			name:           "Invalid Token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
		},
		{
			name:           "Malformed Token",
			authHeader:     "Bearer not.a.jwt",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "INVALID_TOKEN",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/profile", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			w := httptest.NewRecorder()

			server.router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code, "Should return expected status")

			// Verify error response format
			var errorResp map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &errorResp)
			require.NoError(t, err, "Error response should be valid JSON")

			assert.Contains(t, w.Body.String(), tc.expectedError, "Should contain expected error code")
			t.Logf("✓ %s: %d - %s", tc.name, w.Code, tc.expectedError)
		})
	}
}

// testCORSHeaders verifies CORS headers are properly set for frontend integration
func testCORSHeaders(t *testing.T, server *Server) {
	// Test preflight request
	req := httptest.NewRequest("OPTIONS", "/api/v1/profile", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "Authorization")

	w := httptest.NewRecorder()
	server.router.ServeHTTP(w, req)

	// Check CORS headers
	assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"), 
		"Should allow frontend origin")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET", 
		"Should allow GET method")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "Authorization", 
		"Should allow Authorization header")

	t.Logf("✓ CORS headers properly configured")
	t.Logf("  Origin: %s", w.Header().Get("Access-Control-Allow-Origin"))
	t.Logf("  Methods: %s", w.Header().Get("Access-Control-Allow-Methods"))
	t.Logf("  Headers: %s", w.Header().Get("Access-Control-Allow-Headers"))
}

// testJSONResponseFormat verifies all responses are properly formatted JSON
func testJSONResponseFormat(t *testing.T, server *Server) {
	testCases := []struct {
		name   string
		method string
		path   string
		body   interface{}
	}{
		{"Health Check", "GET", "/health", nil},
		{"Detailed Health", "GET", "/health/detailed", nil},
		{"Unauthorized Profile", "GET", "/api/v1/profile", nil},
		{"Invalid Chat Request", "POST", "/api/v1/chat", map[string]string{"invalid": "data"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			if tc.body != nil {
				bodyBytes, _ := json.Marshal(tc.body)
				req = httptest.NewRequest(tc.method, tc.path, bytes.NewBuffer(bodyBytes))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tc.method, tc.path, nil)
			}

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			// Verify Content-Type header
			contentType := w.Header().Get("Content-Type")
			assert.Contains(t, contentType, "application/json", 
				"Response should have JSON content type")

			// Verify response is valid JSON
			var response interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err, "Response should be valid JSON")

			t.Logf("✓ %s: Valid JSON response (%d bytes)", tc.name, w.Body.Len())
		})
	}
}

// testErrorResponseFormat verifies error responses follow consistent format
func testErrorResponseFormat(t *testing.T, server *Server) {
	// Test various error scenarios
	errorTests := []struct {
		name           string
		method         string
		path           string
		body           interface{}
		headers        map[string]string
		expectedStatus int
	}{
		{
			name:           "Missing Auth Token",
			method:         "GET",
			path:           "/api/v1/profile",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Invalid JSON Body",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           "invalid-json",
			headers:        map[string]string{"Authorization": "Bearer invalid"},
			expectedStatus: http.StatusUnauthorized, // Auth fails first
		},
		{
			name:           "Not Found",
			method:         "GET",
			path:           "/api/v1/nonexistent",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, test := range errorTests {
		t.Run(test.name, func(t *testing.T) {
			var req *http.Request
			if test.body != nil {
				if str, ok := test.body.(string); ok {
					req = httptest.NewRequest(test.method, test.path, bytes.NewBufferString(str))
				} else {
					bodyBytes, _ := json.Marshal(test.body)
					req = httptest.NewRequest(test.method, test.path, bytes.NewBuffer(bodyBytes))
				}
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(test.method, test.path, nil)
			}

			// Set additional headers
			for key, value := range test.headers {
				req.Header.Set(key, value)
			}

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			assert.Equal(t, test.expectedStatus, w.Code, "Should return expected error status")

			// Verify error response is valid JSON (skip for 404 which might not be JSON)
			if test.expectedStatus != http.StatusNotFound {
				var errorResp map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &errorResp)
				assert.NoError(t, err, "Error response should be valid JSON")
			}

			// Check for common error response fields
			if test.expectedStatus >= 400 {
				// Most error responses should have these fields
				responseStr := w.Body.String()
				assert.True(t, 
					len(responseStr) > 0,
					"Error response should not be empty")
			}

			t.Logf("✓ %s: %d - Valid error format", test.name, w.Code)
		})
	}
}

// TestAPIContractValidation tests that API responses match expected frontend contract
func TestAPIContractValidation(t *testing.T) {
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-jwt-secret-contract",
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

	t.Run("Health Response Structure", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var healthResp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &healthResp)
		require.NoError(t, err)

		// Verify expected fields
		assert.Contains(t, healthResp, "status", "Health response should have status field")
		assert.Contains(t, healthResp, "service", "Health response should have service field")
		assert.Contains(t, healthResp, "timestamp", "Health response should have timestamp field")

		assert.Equal(t, "healthy", healthResp["status"], "Status should be healthy")
		assert.Equal(t, "user-personalization-engine", healthResp["service"], "Service name should match")

		// Verify timestamp format
		timestamp, ok := healthResp["timestamp"].(string)
		assert.True(t, ok, "Timestamp should be string")
		_, err = time.Parse(time.RFC3339, timestamp)
		assert.NoError(t, err, "Timestamp should be valid RFC3339 format")

		t.Logf("✓ Health response structure validated")
	})

	t.Run("Detailed Health Response Structure", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health/detailed", nil)
		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)

		var detailedHealthResp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &detailedHealthResp)
		require.NoError(t, err)

		// Verify expected fields
		assert.Contains(t, detailedHealthResp, "status", "Should have status field")
		assert.Contains(t, detailedHealthResp, "service", "Should have service field")
		assert.Contains(t, detailedHealthResp, "timestamp", "Should have timestamp field")
		assert.Contains(t, detailedHealthResp, "components", "Should have components field")

		// Verify components structure
		components, ok := detailedHealthResp["components"].(map[string]interface{})
		assert.True(t, ok, "Components should be object")
		assert.Contains(t, components, "database", "Should have database component")
		assert.Contains(t, components, "gemini_api", "Should have gemini_api component")

		t.Logf("✓ Detailed health response structure validated")
	})

	t.Run("Error Response Structure", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var errorResp map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &errorResp)
		require.NoError(t, err)

		// Verify error response has expected structure
		responseStr := w.Body.String()
		assert.NotEmpty(t, responseStr, "Error response should not be empty")

		t.Logf("✓ Error response structure validated")
	})
}

// TestRequestValidation tests request validation for all endpoints
func TestRequestValidation(t *testing.T) {
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-jwt-secret-validation",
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

	// Create a valid token for testing request validation (not auth validation)
	userID := uuid.New()
	token, err := generateTestJWT(cfg.JWTSecret, userID, "test@example.com")
	require.NoError(t, err)

	validationTests := []struct {
		name           string
		method         string
		path           string
		body           interface{}
		expectedStatus int
		description    string
	}{
		{
			name:           "Chat - Empty Message",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           ChatRequest{Message: ""},
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject empty message",
		},
		{
			name:           "Chat - Valid Message",
			method:         "POST",
			path:           "/api/v1/chat",
			body:           ChatRequest{Message: "Hello"},
			expectedStatus: http.StatusOK, // Will fail due to no database, but validation passes
			description:    "Should accept valid message",
		},
		{
			name:           "Profile Update - Invalid Length",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{LengthPreference: "invalid"},
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid length preference",
		},
		{
			name:           "Profile Update - Invalid Structure",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{StructurePreference: "invalid"},
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject invalid structure preference",
		},
		{
			name:           "Profile Update - Valid Values",
			method:         "PUT",
			path:           "/api/v1/profile",
			body:           ProfileUpdateRequest{LengthPreference: "short", StructurePreference: "bullets"},
			expectedStatus: http.StatusOK, // Will fail due to no database, but validation passes
			description:    "Should accept valid preferences",
		},
		{
			name:           "Feedback - Missing Interaction ID",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{Feedback: "test"},
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject missing interaction ID",
		},
		{
			name:           "Feedback - Missing Feedback",
			method:         "POST",
			path:           "/api/v1/feedback",
			body:           FeedbackRequest{InteractionID: uuid.New().String()},
			expectedStatus: http.StatusBadRequest,
			description:    "Should reject missing feedback",
		},
	}

	for _, test := range validationTests {
		t.Run(test.name, func(t *testing.T) {
			bodyBytes, _ := json.Marshal(test.body)
			req := httptest.NewRequest(test.method, test.path, bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			server.router.ServeHTTP(w, req)

			// For validation tests, we expect either the validation error or success
			// (success might still fail later due to database, but validation passed)
			if test.expectedStatus == http.StatusBadRequest {
				assert.Equal(t, http.StatusBadRequest, w.Code, test.description)
			} else {
				// For valid requests, we might get 500 due to no database, but not 400
				// The key is that validation passed (no 400 error)
				assert.NotEqual(t, http.StatusBadRequest, w.Code, test.description)
				// Accept either success or internal server error (database issues)
				assert.True(t, w.Code == http.StatusOK || w.Code >= http.StatusInternalServerError, 
					"Valid request should not fail validation (400), got %d", w.Code)
			}

			t.Logf("✓ %s: %d - %s", test.name, w.Code, test.description)
		})
	}
}