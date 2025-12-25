package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates a middleware function for JWT authentication
func (s *Service) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   true,
				"code":    "MISSING_TOKEN",
				"message": "Authorization header is required",
				"details": gin.H{
					"field":    "authorization_header",
					"expected": "Bearer <jwt_token>",
				},
			})
			c.Abort()
			return
		}

		// Check if the header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   true,
				"code":    "INVALID_TOKEN_FORMAT",
				"message": "Authorization header must start with 'Bearer '",
				"details": gin.H{
					"field":    "authorization_header",
					"expected": "Bearer <jwt_token>",
				},
			})
			c.Abort()
			return
		}

		// Extract the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   true,
				"code":    "EMPTY_TOKEN",
				"message": "JWT token cannot be empty",
				"details": gin.H{
					"field":    "authorization_header",
					"expected": "Bearer <valid_jwt>",
				},
			})
			c.Abort()
			return
		}

		// Validate the token
		claims, err := s.ValidateJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   true,
				"code":    "INVALID_TOKEN",
				"message": "JWT token is expired or invalid",
				"details": gin.H{
					"field":    "authorization_header",
					"expected": "Bearer <valid_jwt>",
					"error":    err.Error(),
				},
			})
			c.Abort()
			return
		}

		// Store user information in context for use in handlers
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("jwt_claims", claims)

		// Continue to the next handler
		c.Next()
	}
}

// OptionalAuthMiddleware creates a middleware that doesn't require authentication
// but will set user context if a valid token is provided
func (s *Service) OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// No auth header, continue without setting user context
			c.Next()
			return
		}

		// Check if the header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			// Invalid format, continue without setting user context
			c.Next()
			return
		}

		// Extract the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			// Empty token, continue without setting user context
			c.Next()
			return
		}

		// Validate the token
		claims, err := s.ValidateJWT(tokenString)
		if err != nil {
			// Invalid token, continue without setting user context
			c.Next()
			return
		}

		// Store user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("jwt_claims", claims)

		// Continue to the next handler
		c.Next()
	}
}

// GetUserIDFromContext extracts the user ID from the Gin context
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}
	
	userIDStr, ok := userID.(string)
	return userIDStr, ok
}

// GetUserEmailFromContext extracts the user email from the Gin context
func GetUserEmailFromContext(c *gin.Context) (string, bool) {
	email, exists := c.Get("user_email")
	if !exists {
		return "", false
	}
	
	emailStr, ok := email.(string)
	return emailStr, ok
}

// GetJWTClaimsFromContext extracts the JWT claims from the Gin context
func GetJWTClaimsFromContext(c *gin.Context) (*JWTClaims, bool) {
	claims, exists := c.Get("jwt_claims")
	if !exists {
		return nil, false
	}
	
	jwtClaims, ok := claims.(*JWTClaims)
	return jwtClaims, ok
}