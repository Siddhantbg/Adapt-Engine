package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"user-personalization-engine/internal/config"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: user-personalization-engine, Property 15: Authentication Enforcement
// **Validates: Requirements 6.4**
func TestProperty_AuthenticationEnforcement(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Create test server with minimal config
	cfg := &config.Config{
		Port:        "8080",
		JWTSecret:   "test-jwt-secret-for-property-testing",
		DatabaseURL: "postgres://localhost/test?sslmode=disable",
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

	// Create server with nil database for property testing (we're testing auth, not DB)
	server := New(cfg, nil)

	// Define protected endpoints to test
	protectedEndpoints := []struct {
		method string
		path   string
		body   interface{}
	}{
		{"POST", "/api/v1/chat", ChatRequest{Message: "test"}},
		{"GET", "/api/v1/profile", nil},
		{"PUT", "/api/v1/profile", ProfileUpdateRequest{LengthPreference: "short"}},
		{"POST", "/api/v1/feedback", FeedbackRequest{InteractionID: uuid.New().String(), Feedback: "test"}},
		{"GET", "/api/v1/metrics", nil},
	}

	// Generator for invalid authorization headers
	genInvalidAuth := gen.OneConstOf(
		"",                           // Missing header
		"InvalidFormat token",        // Wrong format
		"Bearer ",                    // Empty token
		"Bearer invalid-token",       // Invalid token
		"Basic dGVzdDp0ZXN0",        // Wrong auth type
		"Bearer eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.invalid.signature", // Malformed JWT
	)

	properties.Property("For any protected endpoint and invalid auth, request should be rejected with 401",
		prop.ForAll(
			func(endpointIndex int, invalidAuth string) bool {
				// Select endpoint based on index
				endpoint := protectedEndpoints[endpointIndex%len(protectedEndpoints)]

				// Create request
				var req *http.Request
				if endpoint.body != nil {
					bodyBytes, _ := json.Marshal(endpoint.body)
					req = httptest.NewRequest(endpoint.method, endpoint.path, bytes.NewBuffer(bodyBytes))
					req.Header.Set("Content-Type", "application/json")
				} else {
					req = httptest.NewRequest(endpoint.method, endpoint.path, nil)
				}

				// Set invalid authorization header (if not empty)
				if invalidAuth != "" {
					req.Header.Set("Authorization", invalidAuth)
				}

				// Execute request
				w := httptest.NewRecorder()
				server.router.ServeHTTP(w, req)

				// Should return 401 Unauthorized
				if w.Code != http.StatusUnauthorized {
					return false
				}

				// Response should be JSON with error structure
				var response map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					return false
				}

				// Should have error field set to true
				if errorField, exists := response["error"]; !exists || errorField != true {
					return false
				}

				// Should have appropriate error code
				if codeField, exists := response["code"]; !exists {
					return false
				} else {
					code, ok := codeField.(string)
					if !ok {
						return false
					}
					// Should be one of the expected error codes
					validCodes := []string{"MISSING_TOKEN", "INVALID_TOKEN_FORMAT", "EMPTY_TOKEN", "INVALID_TOKEN"}
					found := false
					for _, validCode := range validCodes {
						if code == validCode {
							found = true
							break
						}
					}
					if !found {
						return false
					}
				}

				// Should have message field
				if _, exists := response["message"]; !exists {
					return false
				}

				return true
			},
			gen.IntRange(0, len(protectedEndpoints)-1),
			genInvalidAuth,
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 16: JSON Format Consistency
// **Validates: Requirements 6.5, 6.6**
func TestProperty_JSONFormatConsistency(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Create test server with minimal config
	cfg := &config.Config{
		Port:        "8080",
		JWTSecret:   "test-jwt-secret-for-property-testing",
		DatabaseURL: "postgres://localhost/test?sslmode=disable",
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

	// Create a valid JWT token for testing authenticated endpoints
	testUserID := uuid.New()
	validToken, _ := generateTestJWT(cfg.JWTSecret, testUserID, "test@example.com")

	// Define all API endpoints to test
	allEndpoints := []struct {
		method      string
		path        string
		body        interface{}
		requireAuth bool
		expectJSON  bool
	}{
		// Public endpoints
		{"GET", "/health", nil, false, true},
		{"GET", "/health/detailed", nil, false, true},
		
		// Protected endpoints (will fail due to no DB, but should return JSON errors)
		{"POST", "/api/v1/chat", ChatRequest{Message: "test"}, true, true},
		{"GET", "/api/v1/profile", nil, true, true},
		{"PUT", "/api/v1/profile", ProfileUpdateRequest{LengthPreference: "short"}, true, true},
		{"POST", "/api/v1/feedback", FeedbackRequest{InteractionID: uuid.New().String(), Feedback: "test"}, true, true},
		{"GET", "/api/v1/metrics", nil, true, true},
	}

	// Generator for endpoint selection
	genEndpointIndex := gen.IntRange(0, len(allEndpoints)-1)

	properties.Property("For any API endpoint, response should be valid JSON with proper content-type",
		prop.ForAll(
			func(endpointIndex int) bool {
				endpoint := allEndpoints[endpointIndex]

				// Create request
				var req *http.Request
				if endpoint.body != nil {
					bodyBytes, err := json.Marshal(endpoint.body)
					if err != nil {
						return false
					}
					req = httptest.NewRequest(endpoint.method, endpoint.path, bytes.NewBuffer(bodyBytes))
					req.Header.Set("Content-Type", "application/json")
				} else {
					req = httptest.NewRequest(endpoint.method, endpoint.path, nil)
				}

				// Add auth header if required
				if endpoint.requireAuth {
					req.Header.Set("Authorization", "Bearer "+validToken)
				}

				// Execute request
				w := httptest.NewRecorder()
				server.router.ServeHTTP(w, req)

				// Skip if endpoint doesn't exist (404)
				if w.Code == http.StatusNotFound {
					return true
				}

				// Check content-type header if JSON is expected
				if endpoint.expectJSON {
					contentType := w.Header().Get("Content-Type")
					if !strings.Contains(contentType, "application/json") {
						return false
					}
				}

				// Response body should be valid JSON
				var response interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					// If we expect JSON but can't parse it, that's a failure
					if endpoint.expectJSON {
						return false
					}
					// Otherwise, it might be a non-JSON response which is acceptable
					return true
				}

				// If it's JSON, verify it has proper structure
				if responseMap, ok := response.(map[string]interface{}); ok {
					// Error responses should have consistent structure
					if w.Code >= 400 {
						// Should have error field
						if errorField, exists := responseMap["error"]; exists {
							if errorBool, ok := errorField.(bool); ok && errorBool {
								// Should have code and message
								if _, hasCode := responseMap["code"]; !hasCode {
									return false
								}
								if _, hasMessage := responseMap["message"]; !hasMessage {
									return false
								}
							}
						}
					}
				}

				return true
			},
			genEndpointIndex,
		))

	// Additional property for request/response JSON validation
	properties.Property("For any JSON request body, server should handle it properly",
		prop.ForAll(
			func(endpointIndex int) bool {
				endpoint := allEndpoints[endpointIndex]
				
				// Only test endpoints that accept JSON bodies
				if endpoint.body == nil {
					return true
				}

				// Test with valid JSON
				bodyBytes, err := json.Marshal(endpoint.body)
				if err != nil {
					return false
				}

				req := httptest.NewRequest(endpoint.method, endpoint.path, bytes.NewBuffer(bodyBytes))
				req.Header.Set("Content-Type", "application/json")

				if endpoint.requireAuth {
					req.Header.Set("Authorization", "Bearer "+validToken)
				}

				w := httptest.NewRecorder()
				server.router.ServeHTTP(w, req)

				// Should not return 400 for valid JSON structure
				// (might return other errors due to business logic or missing DB)
				if w.Code == http.StatusBadRequest {
					// Check if it's a JSON parsing error
					var response map[string]interface{}
					if err := json.Unmarshal(w.Body.Bytes(), &response); err == nil {
						if code, exists := response["code"]; exists {
							if codeStr, ok := code.(string); ok {
								// These codes indicate JSON parsing issues
								invalidCodes := []string{"INVALID_JSON", "MALFORMED_REQUEST"}
								for _, invalidCode := range invalidCodes {
									if codeStr == invalidCode {
										return false
									}
								}
							}
						}
					}
				}

				return true
			},
			genEndpointIndex,
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Helper function to generate random valid JSON request bodies
func genValidJSONBody() gopter.Gen {
	return gen.OneConstOf(
		ChatRequest{Message: "test message"},
		ProfileUpdateRequest{LengthPreference: "short"},
		ProfileUpdateRequest{StructurePreference: "bullets"},
		FeedbackRequest{InteractionID: uuid.New().String(), Feedback: "test feedback"},
	)
}

// Helper function to generate invalid JSON strings
func genInvalidJSON() gopter.Gen {
	return gen.OneConstOf(
		`{"invalid": json}`,           // Missing quotes
		`{"incomplete":`,              // Incomplete JSON
		`{invalid: "json"}`,           // Unquoted key
		`{"trailing": "comma",}`,      // Trailing comma
		`{"unclosed": "string`,        // Unclosed string
		`{"number": 123.}`,            // Invalid number
		`{"duplicate": 1, "duplicate": 2}`, // Duplicate keys (valid JSON but potentially problematic)
	)
}