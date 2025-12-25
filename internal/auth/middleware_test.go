package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestAuthMiddleware_ValidToken(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test user and generate a valid token
	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
	}

	token, err := service.generateJWT(user)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	// Create a test router with the auth middleware
	router := gin.New()
	router.Use(service.AuthMiddleware())
	router.GET("/protected", func(c *gin.Context) {
		userID, exists := GetUserIDFromContext(c)
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id not found in context"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})

	// Create a request with valid token
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Check the response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d. Body: %s", http.StatusOK, w.Code, w.Body.String())
	}
}

func TestAuthMiddleware_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test router with the auth middleware
	router := gin.New()
	router.Use(service.AuthMiddleware())
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Create a request without token
	req, _ := http.NewRequest("GET", "/protected", nil)

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Check the response
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthMiddleware_InvalidTokenFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test router with the auth middleware
	router := gin.New()
	router.Use(service.AuthMiddleware())
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Test cases for invalid token formats
	testCases := []struct {
		name   string
		header string
	}{
		{"No Bearer prefix", "invalid-token"},
		{"Empty Bearer", "Bearer "},
		{"Wrong prefix", "Basic token123"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/protected", nil)
			req.Header.Set("Authorization", tc.header)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Errorf("Expected status %d, got %d for case: %s", http.StatusUnauthorized, w.Code, tc.name)
			}
		})
	}
}

func TestAuthMiddleware_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test router with the auth middleware
	router := gin.New()
	router.Use(service.AuthMiddleware())
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	// Create a request with invalid token
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-jwt-token")

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Check the response
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestOptionalAuthMiddleware_NoToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test router with the optional auth middleware
	router := gin.New()
	router.Use(service.OptionalAuthMiddleware())
	router.GET("/public", func(c *gin.Context) {
		userID, exists := GetUserIDFromContext(c)
		c.JSON(http.StatusOK, gin.H{
			"authenticated": exists,
			"user_id":       userID,
		})
	})

	// Create a request without token
	req, _ := http.NewRequest("GET", "/public", nil)

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Check the response - should be OK even without token
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestOptionalAuthMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create a test user and generate a valid token
	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
	}

	token, err := service.generateJWT(user)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	// Create a test router with the optional auth middleware
	router := gin.New()
	router.Use(service.OptionalAuthMiddleware())
	router.GET("/public", func(c *gin.Context) {
		userID, exists := GetUserIDFromContext(c)
		c.JSON(http.StatusOK, gin.H{
			"authenticated": exists,
			"user_id":       userID,
		})
	})

	// Create a request with valid token
	req, _ := http.NewRequest("GET", "/public", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	// Record the response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Check the response - should be OK and include user info
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}