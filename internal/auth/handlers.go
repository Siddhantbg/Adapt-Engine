package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Simple in-memory state store for development
var (
	stateStore = make(map[string]time.Time)
	stateMutex = sync.RWMutex{}
)

// cleanupExpiredStates removes expired states from the store
func cleanupExpiredStates() {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	
	now := time.Now()
	for state, expiry := range stateStore {
		if now.After(expiry) {
			delete(stateStore, state)
		}
	}
}

// storeState stores a state with expiration
func storeState(state string) {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	
	// Clean up expired states periodically
	if len(stateStore) > 100 { // Arbitrary cleanup threshold
		cleanupExpiredStates()
	}
	
	stateStore[state] = time.Now().Add(10 * time.Minute)
}

// validateAndRemoveState validates a state and removes it from store
func validateAndRemoveState(state string) bool {
	stateMutex.Lock()
	defer stateMutex.Unlock()
	
	expiry, exists := stateStore[state]
	if !exists {
		return false
	}
	
	// Check if expired
	if time.Now().After(expiry) {
		delete(stateStore, state)
		return false
	}
	
	// Valid state, remove it (one-time use)
	delete(stateStore, state)
	return true
}

// LoginHandler initiates the Google OAuth flow
func (s *Service) LoginHandler(c *gin.Context) {
	// Generate a random state parameter for CSRF protection
	state, err := generateRandomState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   true,
			"code":    "STATE_GENERATION_FAILED",
			"message": "Failed to generate OAuth state parameter",
		})
		return
	}

	// Store state in memory store instead of cookie
	storeState(state)

	// Get the authorization URL
	authURL := s.GetAuthURL(state)

	// Return the authorization URL to the client
	c.JSON(http.StatusOK, gin.H{
		"auth_url": authURL,
		"state":    state,
	})
}

// CallbackHandler handles the OAuth callback from Google
func (s *Service) CallbackHandler(c *gin.Context) {
	// Get the authorization code and state from query parameters
	code := c.Query("code")
	state := c.Query("state")

	if code == "" {
		// Redirect to frontend with error
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/login?error=missing_code")
		return
	}

	if state == "" {
		// Redirect to frontend with error
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/login?error=missing_state")
		return
	}

	// Verify the state parameter to prevent CSRF attacks
	if !validateAndRemoveState(state) {
		// Redirect to frontend with error
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/login?error=invalid_state")
		return
	}

	// Handle the OAuth callback and get JWT token
	jwtToken, err := s.HandleCallback(c.Request.Context(), code)
	if err != nil {
		// Redirect to frontend with error
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/login?error=oauth_failed")
		return
	}

	// Redirect to frontend with token
	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("http://localhost:3000/auth/callback?token=%s", jwtToken))
}

// ProfileHandler returns the current user's profile information
func (s *Service) ProfileHandler(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"code":    "USER_NOT_AUTHENTICATED",
			"message": "User authentication required",
		})
		return
	}

	// Get user from database
	user, err := s.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   true,
			"code":    "USER_NOT_FOUND",
			"message": "User not found",
		})
		return
	}

	// Return user profile
	c.JSON(http.StatusOK, gin.H{
		"id":         user.ID,
		"email":      user.Email,
		"name":       user.Name,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	})
}

// LogoutHandler handles user logout (mainly for client-side token cleanup)
func (s *Service) LogoutHandler(c *gin.Context) {
	// Since we're using stateless JWT tokens, logout is mainly handled client-side
	// by removing the token from storage. This endpoint confirms the logout action.
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
		"note":    "Please remove the JWT token from client storage",
	})
}

// ValidateTokenHandler validates a JWT token and returns user info
func (s *Service) ValidateTokenHandler(c *gin.Context) {
	// Get user information from context (set by auth middleware)
	userID, exists := GetUserIDFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   true,
			"code":    "INVALID_TOKEN",
			"message": "Token validation failed",
		})
		return
	}

	email, _ := GetUserEmailFromContext(c)
	claims, _ := GetJWTClaimsFromContext(c)

	// Return token validation result
	c.JSON(http.StatusOK, gin.H{
		"valid":      true,
		"user_id":    userID,
		"email":      email,
		"expires_at": claims.ExpiresAt.Time,
		"issued_at":  claims.IssuedAt.Time,
	})
}

// generateRandomState generates a random state parameter for OAuth
func generateRandomState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}