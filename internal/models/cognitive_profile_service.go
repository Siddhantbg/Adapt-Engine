package models

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CognitiveProfileService handles cognitive profile database operations
type CognitiveProfileService struct {
	db *sql.DB
}

// NewCognitiveProfileService creates a new cognitive profile service
func NewCognitiveProfileService(db *sql.DB) *CognitiveProfileService {
	return &CognitiveProfileService{
		db: db,
	}
}

// CreateDefaultProfile creates a default cognitive profile for a new user
// Validates Requirements 2.1: Default profile creation with neutral preferences
func (s *CognitiveProfileService) CreateDefaultProfile(userID uuid.UUID) (*CognitiveProfile, error) {
	profile := NewDefaultProfile(userID)
	
	query := `
		INSERT INTO cognitive_profiles (
			user_id, length_preference, structure_preference,
			length_confidence, structure_confidence, interaction_count,
			last_updated, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err := s.db.Exec(query,
		profile.UserID,
		profile.LengthPreference,
		profile.StructurePreference,
		profile.LengthConfidence,
		profile.StructureConfidence,
		profile.InteractionCount,
		profile.LastUpdated,
		profile.CreatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create cognitive profile: %w", err)
	}
	
	return profile, nil
}

// GetProfileByUserID retrieves a cognitive profile by user ID
func (s *CognitiveProfileService) GetProfileByUserID(userID uuid.UUID) (*CognitiveProfile, error) {
	var profile CognitiveProfile
	
	query := `
		SELECT user_id, length_preference, structure_preference,
			   length_confidence, structure_confidence, interaction_count,
			   last_updated, created_at
		FROM cognitive_profiles
		WHERE user_id = $1`
	
	err := s.db.QueryRow(query, userID).Scan(
		&profile.UserID,
		&profile.LengthPreference,
		&profile.StructurePreference,
		&profile.LengthConfidence,
		&profile.StructureConfidence,
		&profile.InteractionCount,
		&profile.LastUpdated,
		&profile.CreatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &profile, nil
}

// UpdateProfile updates an existing cognitive profile
// Validates Requirements 2.2, 2.3: Profile updates with weighted adjustments and temporal weighting
func (s *CognitiveProfileService) UpdateProfile(profile *CognitiveProfile) error {
	profile.LastUpdated = time.Now()
	
	query := `
		UPDATE cognitive_profiles 
		SET length_preference = $2,
			structure_preference = $3,
			length_confidence = $4,
			structure_confidence = $5,
			interaction_count = $6,
			last_updated = $7
		WHERE user_id = $1`
	
	result, err := s.db.Exec(query,
		profile.UserID,
		profile.LengthPreference,
		profile.StructurePreference,
		profile.LengthConfidence,
		profile.StructureConfidence,
		profile.InteractionCount,
		profile.LastUpdated,
	)
	
	if err != nil {
		return fmt.Errorf("failed to update cognitive profile: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("no profile found for user ID: %s", profile.UserID)
	}
	
	return nil
}

// GetOrCreateProfile retrieves an existing profile or creates a default one if it doesn't exist
// This is a convenience method that combines the common pattern of get-or-create
func (s *CognitiveProfileService) GetOrCreateProfile(userID uuid.UUID) (*CognitiveProfile, error) {
	profile, err := s.GetProfileByUserID(userID)
	if err == sql.ErrNoRows {
		// Profile doesn't exist, create a default one
		return s.CreateDefaultProfile(userID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}
	
	return profile, nil
}

// DeleteProfile deletes a cognitive profile by user ID
// This method is included for completeness but may not be needed in normal operation
func (s *CognitiveProfileService) DeleteProfile(userID uuid.UUID) error {
	query := `DELETE FROM cognitive_profiles WHERE user_id = $1`
	
	result, err := s.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete cognitive profile: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("no profile found for user ID: %s", userID)
	}
	
	return nil
}

// ProfileExists checks if a cognitive profile exists for the given user ID
func (s *CognitiveProfileService) ProfileExists(userID uuid.UUID) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM cognitive_profiles WHERE user_id = $1`
	
	err := s.db.QueryRow(query, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check profile existence: %w", err)
	}
	
	return count > 0, nil
}