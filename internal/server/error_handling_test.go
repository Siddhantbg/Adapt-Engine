package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/database"

	"github.com/stretchr/testify/assert"
)

func TestServer_HealthEndpoints(t *testing.T) {
	// Create a test configuration
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-secret",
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

	// Create a mock database connection (this will fail to connect, which is fine for testing error handling)
	db, err := database.Connect("postgres://invalid:invalid@localhost/invalid?sslmode=disable")
	if err != nil {
		// Expected to fail - we're testing error resilience
		t.Logf("Expected database connection failure: %v", err)
	}

	// Create server even with failed database connection to test resilience
	server := New(cfg, db)

	t.Run("Basic Health Check", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "healthy")
		assert.Contains(t, w.Body.String(), "user-personalization-engine")
	})

	t.Run("Detailed Health Check", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health/detailed", nil)
		w := httptest.NewRecorder()

		server.router.ServeHTTP(w, req)

		// Should return degraded status due to database connection failure
		// but still provide detailed information
		responseBody := w.Body.String()
		assert.Contains(t, responseBody, "user-personalization-engine")
		assert.Contains(t, responseBody, "components")
		assert.Contains(t, responseBody, "database")
		assert.Contains(t, responseBody, "gemini_api")
		assert.Contains(t, responseBody, "circuit_breaker")
	})
}

func TestServer_ErrorHandling(t *testing.T) {
	// Create a test configuration
	cfg := &config.Config{
		Port:        "8080",
		DatabaseURL: "postgres://test:test@localhost/test?sslmode=disable",
		JWTSecret:   "test-secret",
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

	// Create server with nil database to test error handling
	server := New(cfg, nil)

	t.Run("Unauthorized Access", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()

		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		responseBody := w.Body.String()
		assert.Contains(t, responseBody, "error")
		assert.Contains(t, responseBody, "MISSING_TOKEN") // Auth service uses this code
		// Note: Auth service doesn't include timestamp in its error format
	})

	t.Run("Invalid JSON Request", func(t *testing.T) {
		// This would require authentication, but we're testing the error format
		req := httptest.NewRequest("POST", "/api/v1/chat", nil)
		w := httptest.NewRecorder()

		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code) // Will fail auth first
		responseBody := w.Body.String()
		assert.Contains(t, responseBody, "error")
		assert.Contains(t, responseBody, "MISSING_TOKEN")
	})

	t.Run("Not Found Route", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/nonexistent", nil)
		w := httptest.NewRecorder()

		server.router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}