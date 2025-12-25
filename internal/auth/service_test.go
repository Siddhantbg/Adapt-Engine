package auth

import (
	"testing"
	"time"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestGenerateJWT(t *testing.T) {
	// Create a test config
	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	// Create a test service (no database needed for JWT generation)
	service := &Service{
		config: cfg,
	}

	// Create a test user
	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
	}

	// Generate JWT
	tokenString, err := service.generateJWT(user)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	if tokenString == "" {
		t.Fatal("Generated JWT token is empty")
	}

	// Validate the generated token
	claims, err := service.ValidateJWT(tokenString)
	if err != nil {
		t.Fatalf("Failed to validate generated JWT: %v", err)
	}

	// Check claims
	if claims.UserID != user.ID.String() {
		t.Errorf("Expected UserID %s, got %s", user.ID.String(), claims.UserID)
	}

	if claims.Email != user.Email {
		t.Errorf("Expected Email %s, got %s", user.Email, claims.Email)
	}

	if claims.Issuer != "user-personalization-engine" {
		t.Errorf("Expected Issuer 'user-personalization-engine', got %s", claims.Issuer)
	}

	if claims.Subject != user.ID.String() {
		t.Errorf("Expected Subject %s, got %s", user.ID.String(), claims.Subject)
	}
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Test with invalid token
	_, err := service.ValidateJWT("invalid-token")
	if err == nil {
		t.Fatal("Expected error for invalid token, got nil")
	}

	// Test with empty token
	_, err = service.ValidateJWT("")
	if err == nil {
		t.Fatal("Expected error for empty token, got nil")
	}
}

func TestValidateJWT_ExpiredToken(t *testing.T) {
	cfg := &config.Config{
		JWTSecret: "test-secret-key",
	}

	service := &Service{
		config: cfg,
	}

	// Create an expired token
	claims := JWTClaims{
		UserID: uuid.New().String(),
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			Issuer:    "user-personalization-engine",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatalf("Failed to create expired token: %v", err)
	}

	// Try to validate expired token
	_, err = service.ValidateJWT(tokenString)
	if err == nil {
		t.Fatal("Expected error for expired token, got nil")
	}
}

func TestValidateJWT_WrongSecret(t *testing.T) {
	cfg1 := &config.Config{
		JWTSecret: "secret-1",
	}

	cfg2 := &config.Config{
		JWTSecret: "secret-2",
	}

	service1 := &Service{config: cfg1}
	service2 := &Service{config: cfg2}

	// Create a test user
	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
	}

	// Generate token with service1
	tokenString, err := service1.generateJWT(user)
	if err != nil {
		t.Fatalf("Failed to generate JWT: %v", err)
	}

	// Try to validate with service2 (different secret)
	_, err = service2.ValidateJWT(tokenString)
	if err == nil {
		t.Fatal("Expected error when validating token with wrong secret, got nil")
	}
}

func TestGetAuthURL(t *testing.T) {
	cfg := &config.Config{
		GoogleOAuth: config.GoogleOAuthConfig{
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			RedirectURL:  "http://localhost:8080/auth/google/callback",
		},
	}

	service := New(cfg, nil)

	state := "test-state"
	authURL := service.GetAuthURL(state)

	if authURL == "" {
		t.Fatal("Generated auth URL is empty")
	}

	// Check if URL contains expected parameters
	if !contains(authURL, "client_id=test-client-id") {
		t.Error("Auth URL should contain client_id parameter")
	}

	if !contains(authURL, "state=test-state") {
		t.Error("Auth URL should contain state parameter")
	}

	if !contains(authURL, "redirect_uri=") {
		t.Error("Auth URL should contain redirect_uri parameter")
	}

	if !contains(authURL, "scope=") {
		t.Error("Auth URL should contain scope parameter")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsAt(s, substr)))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Property-Based Tests

// Feature: user-personalization-engine, Property 11: JWT Token Validity
// **Validates: Requirements 4.2**
func TestProperty_JWTTokenValidity(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid user data
	genUserID := gen.AlphaString().Map(func(s string) uuid.UUID {
		return uuid.New()
	})

	genEmail := gen.RegexMatch(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	genName := gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) < 100 })
	genSecret := gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 8 })

	properties.Property("For any valid user and secret, generated JWT should be valid and contain correct claims", 
		prop.ForAll(
			func(userID uuid.UUID, email, name, secret string) bool {
				cfg := &config.Config{JWTSecret: secret}
				service := &Service{config: cfg}

				user := &models.User{
					ID:    userID,
					Email: email,
					Name:  name,
				}

				// Generate JWT token
				tokenString, err := service.generateJWT(user)
				if err != nil {
					return false
				}

				// Token should not be empty
				if tokenString == "" {
					return false
				}

				// Validate the token
				claims, err := service.ValidateJWT(tokenString)
				if err != nil {
					return false
				}

				// Check that claims contain correct user information
				if claims.UserID != user.ID.String() {
					return false
				}

				if claims.Email != user.Email {
					return false
				}

				if claims.Issuer != "user-personalization-engine" {
					return false
				}

				if claims.Subject != user.ID.String() {
					return false
				}

				// Check that token is not expired (should be valid for 24 hours)
				if claims.ExpiresAt.Time.Before(time.Now()) {
					return false
				}

				// Check that token was issued recently (within last minute)
				if claims.IssuedAt.Time.After(time.Now()) || claims.IssuedAt.Time.Before(time.Now().Add(-1*time.Minute)) {
					return false
				}

				return true
			},
			genUserID,
			genEmail,
			genName,
			genSecret,
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 12: Token Validation Consistency  
// **Validates: Requirements 4.3**
func TestProperty_TokenValidationConsistency(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Generator for valid user data
	genUserID := gen.AlphaString().Map(func(s string) uuid.UUID {
		return uuid.New()
	})
	genEmail := gen.RegexMatch(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	genSecret := gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 8 })

	// Generator for invalid tokens
	genInvalidToken := gen.OneConstOf(
		"",                    // Empty token
		"invalid-token",       // Malformed token
		"eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.invalid.signature", // Invalid JWT
	).Map(func(s string) string { return s })

	properties.Property("Valid tokens should always validate successfully with correct secret",
		prop.ForAll(
			func(userID uuid.UUID, email, secret string) bool {
				cfg := &config.Config{JWTSecret: secret}
				service := &Service{config: cfg}

				// Create a valid user
				user := &models.User{
					ID:    userID,
					Email: email,
				}

				// Generate token
				tokenString, err := service.generateJWT(user)
				if err != nil {
					return false
				}

				// Validate token - should always succeed
				claims, err := service.ValidateJWT(tokenString)
				if err != nil {
					return false
				}

				// Claims should match original user data
				return claims.UserID == userID.String() && claims.Email == email
			},
			genUserID,
			genEmail,
			genSecret,
		))

	properties.Property("Invalid tokens should always be rejected",
		prop.ForAll(
			func(invalidToken string, secret string) bool {
				if len(secret) < 8 {
					secret = "test-secret-key" // Ensure valid secret
				}

				cfg := &config.Config{JWTSecret: secret}
				service := &Service{config: cfg}

				// Try to validate invalid token - should always fail
				_, err := service.ValidateJWT(invalidToken)
				return err != nil
			},
			genInvalidToken,
			genSecret,
		))

	properties.Property("Tokens signed with different secrets should be rejected",
		prop.ForAll(
			func(userID uuid.UUID, email, secret1, secret2 string) bool {
				if len(secret1) < 8 {
					secret1 = "test-secret-key-1"
				}
				if len(secret2) < 8 || secret2 == secret1 {
					secret2 = secret1 + "-different" // Ensure different secret
				}

				// Create token with original secret
				cfg1 := &config.Config{JWTSecret: secret1}
				service1 := &Service{config: cfg1}

				user := &models.User{
					ID:    userID,
					Email: email,
				}

				tokenString, err := service1.generateJWT(user)
				if err != nil {
					return false
				}

				// Try to validate with different secret - should fail
				cfg2 := &config.Config{JWTSecret: secret2}
				service2 := &Service{config: cfg2}

				_, err = service2.ValidateJWT(tokenString)
				return err != nil
			},
			genUserID,
			genEmail,
			genSecret,
			genSecret,
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}