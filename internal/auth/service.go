package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Service handles authentication operations
type Service struct {
	config      *config.Config
	db          *sql.DB
	oauthConfig *oauth2.Config
}

// GoogleUserInfo represents user information from Google OAuth
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	VerifiedEmail bool   `json:"verified_email"`
}

// JWTClaims represents the JWT token claims
type JWTClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// New creates a new authentication service
func New(cfg *config.Config, db *sql.DB) *Service {
	oauthConfig := &oauth2.Config{
		ClientID:     cfg.GoogleOAuth.ClientID,
		ClientSecret: cfg.GoogleOAuth.ClientSecret,
		RedirectURL:  cfg.GoogleOAuth.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	return &Service{
		config:      cfg,
		db:          db,
		oauthConfig: oauthConfig,
	}
}

// GetAuthURL generates the Google OAuth authorization URL
func (s *Service) GetAuthURL(state string) string {
	return s.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// HandleCallback processes the OAuth callback and returns a JWT token
func (s *Service) HandleCallback(ctx context.Context, code string) (string, error) {
	// Exchange authorization code for token
	token, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code for token: %w", err)
	}

	// Get user info from Google
	userInfo, err := s.getUserInfo(ctx, token)
	if err != nil {
		return "", fmt.Errorf("failed to get user info: %w", err)
	}

	// Create or update user in database
	user, err := s.createOrUpdateUser(userInfo)
	if err != nil {
		return "", fmt.Errorf("failed to create or update user: %w", err)
	}

	// Generate JWT token
	jwtToken, err := s.generateJWT(user)
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT: %w", err)
	}

	return jwtToken, nil
}

// getUserInfo fetches user information from Google API
func (s *Service) getUserInfo(ctx context.Context, token *oauth2.Token) (*GoogleUserInfo, error) {
	client := s.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info, status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userInfo GoogleUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

// createOrUpdateUser creates a new user or updates existing user in database
func (s *Service) createOrUpdateUser(userInfo *GoogleUserInfo) (*models.User, error) {
	// Check if user already exists
	var user models.User
	query := `SELECT id, google_id, email, name, created_at, updated_at 
			  FROM users WHERE google_id = $1`
	
	err := s.db.QueryRow(query, userInfo.ID).Scan(
		&user.ID, &user.GoogleID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// User doesn't exist, create new user
		user.ID = uuid.New()
		user.GoogleID = userInfo.ID
		user.Email = userInfo.Email
		user.Name = userInfo.Name
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		insertQuery := `INSERT INTO users (id, google_id, email, name, created_at, updated_at) 
						VALUES ($1, $2, $3, $4, $5, $6)`
		
		_, err = s.db.Exec(insertQuery, user.ID, user.GoogleID, user.Email, user.Name, user.CreatedAt, user.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to query user: %w", err)
	} else {
		// User exists, update information
		user.Email = userInfo.Email
		user.Name = userInfo.Name
		user.UpdatedAt = time.Now()

		updateQuery := `UPDATE users SET email = $1, name = $2, updated_at = $3 WHERE id = $4`
		_, err = s.db.Exec(updateQuery, user.Email, user.Name, user.UpdatedAt, user.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
	}

	return &user, nil
}

// generateJWT creates a JWT token for the user
func (s *Service) generateJWT(user *models.User) (string, error) {
	claims := JWTClaims{
		UserID: user.ID.String(),
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "user-personalization-engine",
			Subject:   user.ID.String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

// ValidateJWT validates a JWT token and returns the user ID
func (s *Service) ValidateJWT(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GetUserByID retrieves a user by their ID
func (s *Service) GetUserByID(userID string) (*models.User, error) {
	var user models.User
	query := `SELECT id, google_id, email, name, created_at, updated_at 
			  FROM users WHERE id = $1`
	
	err := s.db.QueryRow(query, userID).Scan(
		&user.ID, &user.GoogleID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}