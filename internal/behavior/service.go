package behavior

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

// Service provides behavior tracking and profile management functionality
// Validates Requirements 1.1, 1.2, 1.3, 1.4, 1.5, 2.2, 2.3, 2.6
type Service struct {
	analyzer       *BehaviorAnalyzer
	profileUpdater *ProfileUpdater
	db             *sql.DB
	metricsService MetricsService // Interface for metrics service
}

// MetricsService interface for metrics tracking
type MetricsService interface {
	RecordInteraction(userID uuid.UUID, sessionID string, interactionID uuid.UUID) error
	RecordRePrompt(userID uuid.UUID, sessionID string, interactionID uuid.UUID, feedbackType, feedbackText string) error
}

// NewService creates a new behavior tracking service
func NewService(db *sql.DB) *Service {
	analyzer := NewBehaviorAnalyzer()
	profileUpdater := NewProfileUpdater(analyzer)
	
	return &Service{
		analyzer:       analyzer,
		profileUpdater: profileUpdater,
		db:             db,
		metricsService: nil, // Will be set via SetMetricsService
	}
}

// SetMetricsService sets the metrics service for tracking
func (s *Service) SetMetricsService(metricsService MetricsService) {
	s.metricsService = metricsService
}

// ProcessInteraction processes a new interaction and updates the user's cognitive profile
// Validates Requirements 1.1, 1.2, 1.3, 1.4, 1.5: Behavior observation and recording
func (s *Service) ProcessInteraction(userID uuid.UUID, originalPrompt, adaptedPrompt, response string, userFeedback *string, responseTime *int) (*models.Interaction, error) {
	// Create interaction record
	interaction := s.analyzer.RecordInteraction(userID, originalPrompt, adaptedPrompt, response, userFeedback, responseTime)
	
	// Store interaction in database
	err := s.storeInteraction(interaction)
	if err != nil {
		return nil, fmt.Errorf("failed to store interaction: %w", err)
	}
	
	// Record metrics if metrics service is available
	if s.metricsService != nil {
		// Use a default session ID if not provided - in practice this should come from the request
		sessionID := "default-session"
		err = s.metricsService.RecordInteraction(userID, sessionID, interaction.ID)
		if err != nil {
			// Log error but don't fail the interaction
			fmt.Printf("Warning: failed to record interaction metrics: %v\n", err)
		}
	}
	
	// Update cognitive profile if there's feedback
	if userFeedback != nil && *userFeedback != "" {
		err = s.updateProfileFromFeedback(userID, *userFeedback, interaction.CreatedAt)
		if err != nil {
			// Log error but don't fail the interaction
			fmt.Printf("Warning: failed to update profile from feedback: %v\n", err)
		}
	}
	
	return interaction, nil
}

// ProcessFeedback processes user feedback for an existing interaction
// Validates Requirements 1.1, 1.2, 1.3, 1.4: Re-prompt categorization and profile updates
func (s *Service) ProcessFeedback(interactionID uuid.UUID, feedback string) error {
	// Get the interaction
	interaction, err := s.getInteraction(interactionID)
	if err != nil {
		return fmt.Errorf("failed to get interaction: %w", err)
	}
	
	// Analyze feedback
	analysis := s.analyzer.AnalyzeFeedback(feedback)
	
	// Update interaction with feedback
	feedbackType := analysis.FeedbackType
	err = s.updateInteractionFeedback(interactionID, feedback, &feedbackType)
	if err != nil {
		return fmt.Errorf("failed to update interaction feedback: %w", err)
	}
	
	// Record re-prompt metrics if metrics service is available
	if s.metricsService != nil {
		// Use a default session ID if not provided - in practice this should come from the request
		sessionID := "default-session"
		err = s.metricsService.RecordRePrompt(interaction.UserID, sessionID, interactionID, feedbackType, feedback)
		if err != nil {
			// Log error but don't fail the feedback processing
			fmt.Printf("Warning: failed to record re-prompt metrics: %v\n", err)
		}
	}
	
	// Update cognitive profile
	err = s.updateProfileFromFeedback(interaction.UserID, feedback, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update profile from feedback: %w", err)
	}
	
	return nil
}

// GetUserInteractionHistory retrieves recent interactions for a user
func (s *Service) GetUserInteractionHistory(userID uuid.UUID, limit int) ([]models.Interaction, error) {
	query := `
		SELECT id, user_id, original_prompt, adapted_prompt, response, 
		       user_feedback, feedback_type, response_time, created_at
		FROM interactions 
		WHERE user_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2`
	
	rows, err := s.db.Query(query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query interactions: %w", err)
	}
	defer rows.Close()
	
	var interactions []models.Interaction
	for rows.Next() {
		var interaction models.Interaction
		err := rows.Scan(
			&interaction.ID,
			&interaction.UserID,
			&interaction.OriginalPrompt,
			&interaction.AdaptedPrompt,
			&interaction.Response,
			&interaction.UserFeedback,
			&interaction.FeedbackType,
			&interaction.ResponseTime,
			&interaction.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan interaction: %w", err)
		}
		interactions = append(interactions, interaction)
	}
	
	return interactions, nil
}

// UpdateProfileFromHistory updates a user's cognitive profile based on their interaction history
// Validates Requirements 2.3, 2.6: Preference changes over time with temporal weighting
func (s *Service) UpdateProfileFromHistory(userID uuid.UUID) error {
	// Get user's cognitive profile
	profile, err := s.getCognitiveProfile(userID)
	if err != nil {
		return fmt.Errorf("failed to get cognitive profile: %w", err)
	}
	
	// Get recent interactions (last 50 for analysis)
	interactions, err := s.GetUserInteractionHistory(userID, 50)
	if err != nil {
		return fmt.Errorf("failed to get interaction history: %w", err)
	}
	
	// Update profile based on interaction history
	err = s.profileUpdater.UpdateProfileFromInteractionHistory(profile, interactions)
	if err != nil {
		return fmt.Errorf("failed to update profile from history: %w", err)
	}
	
	// Save updated profile
	err = s.saveCognitiveProfile(profile)
	if err != nil {
		return fmt.Errorf("failed to save updated profile: %w", err)
	}
	
	return nil
}

// updateProfileFromFeedback updates cognitive profile based on feedback
func (s *Service) updateProfileFromFeedback(userID uuid.UUID, feedback string, interactionTime time.Time) error {
	// Get user's cognitive profile
	profile, err := s.getCognitiveProfile(userID)
	if err != nil {
		return fmt.Errorf("failed to get cognitive profile: %w", err)
	}
	
	// Update profile based on feedback
	err = s.profileUpdater.UpdateProfileFromFeedback(profile, feedback, interactionTime)
	if err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}
	
	// Save updated profile
	err = s.saveCognitiveProfile(profile)
	if err != nil {
		return fmt.Errorf("failed to save profile: %w", err)
	}
	
	return nil
}

// Database operations

func (s *Service) storeInteraction(interaction *models.Interaction) error {
	query := `
		INSERT INTO interactions (
			id, user_id, original_prompt, adapted_prompt, response,
			user_feedback, feedback_type, response_time, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	
	_, err := s.db.Exec(query,
		interaction.ID,
		interaction.UserID,
		interaction.OriginalPrompt,
		interaction.AdaptedPrompt,
		interaction.Response,
		interaction.UserFeedback,
		interaction.FeedbackType,
		interaction.ResponseTime,
		interaction.CreatedAt,
	)
	
	return err
}

func (s *Service) getInteraction(interactionID uuid.UUID) (*models.Interaction, error) {
	query := `
		SELECT id, user_id, original_prompt, adapted_prompt, response,
		       user_feedback, feedback_type, response_time, created_at
		FROM interactions 
		WHERE id = $1`
	
	var interaction models.Interaction
	err := s.db.QueryRow(query, interactionID).Scan(
		&interaction.ID,
		&interaction.UserID,
		&interaction.OriginalPrompt,
		&interaction.AdaptedPrompt,
		&interaction.Response,
		&interaction.UserFeedback,
		&interaction.FeedbackType,
		&interaction.ResponseTime,
		&interaction.CreatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &interaction, nil
}

func (s *Service) updateInteractionFeedback(interactionID uuid.UUID, feedback string, feedbackType *string) error {
	query := `
		UPDATE interactions 
		SET user_feedback = $1, feedback_type = $2
		WHERE id = $3`
	
	_, err := s.db.Exec(query, feedback, feedbackType, interactionID)
	return err
}

func (s *Service) getCognitiveProfile(userID uuid.UUID) (*models.CognitiveProfile, error) {
	query := `
		SELECT user_id, length_preference, structure_preference,
		       length_confidence, structure_confidence, interaction_count,
		       last_updated, created_at
		FROM cognitive_profiles 
		WHERE user_id = $1`
	
	var profile models.CognitiveProfile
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

func (s *Service) saveCognitiveProfile(profile *models.CognitiveProfile) error {
	query := `
		UPDATE cognitive_profiles 
		SET length_preference = $1, structure_preference = $2,
		    length_confidence = $3, structure_confidence = $4,
		    interaction_count = $5, last_updated = $6
		WHERE user_id = $7`
	
	_, err := s.db.Exec(query,
		profile.LengthPreference,
		profile.StructurePreference,
		profile.LengthConfidence,
		profile.StructureConfidence,
		profile.InteractionCount,
		profile.LastUpdated,
		profile.UserID,
	)
	
	return err
}

// ProcessInteractionWithSession processes a new interaction with session tracking
// Validates Requirements 1.1, 1.2, 1.3, 1.4, 1.5: Behavior observation and recording with session metrics
func (s *Service) ProcessInteractionWithSession(userID uuid.UUID, sessionID, originalPrompt, adaptedPrompt, response string, userFeedback *string, responseTime *int) (*models.Interaction, error) {
	// Create interaction record
	interaction := s.analyzer.RecordInteraction(userID, originalPrompt, adaptedPrompt, response, userFeedback, responseTime)
	
	// Store interaction in database
	err := s.storeInteraction(interaction)
	if err != nil {
		return nil, fmt.Errorf("failed to store interaction: %w", err)
	}
	
	// Record metrics if metrics service is available
	if s.metricsService != nil {
		err = s.metricsService.RecordInteraction(userID, sessionID, interaction.ID)
		if err != nil {
			// Log error but don't fail the interaction
			fmt.Printf("Warning: failed to record interaction metrics: %v\n", err)
		}
	}
	
	// Update cognitive profile if there's feedback
	if userFeedback != nil && *userFeedback != "" {
		err = s.updateProfileFromFeedback(userID, *userFeedback, interaction.CreatedAt)
		if err != nil {
			// Log error but don't fail the interaction
			fmt.Printf("Warning: failed to update profile from feedback: %v\n", err)
		}
	}
	
	return interaction, nil
}

// ProcessFeedbackWithSession processes user feedback with session tracking
// Validates Requirements 1.1, 1.2, 1.3, 1.4: Re-prompt categorization and profile updates with session metrics
func (s *Service) ProcessFeedbackWithSession(interactionID uuid.UUID, sessionID, feedback string) error {
	// Get the interaction
	interaction, err := s.getInteraction(interactionID)
	if err != nil {
		return fmt.Errorf("failed to get interaction: %w", err)
	}
	
	// Analyze feedback
	analysis := s.analyzer.AnalyzeFeedback(feedback)
	
	// Update interaction with feedback
	feedbackType := analysis.FeedbackType
	err = s.updateInteractionFeedback(interactionID, feedback, &feedbackType)
	if err != nil {
		return fmt.Errorf("failed to update interaction feedback: %w", err)
	}
	
	// Record re-prompt metrics if metrics service is available
	if s.metricsService != nil {
		err = s.metricsService.RecordRePrompt(interaction.UserID, sessionID, interactionID, feedbackType, feedback)
		if err != nil {
			// Log error but don't fail the feedback processing
			fmt.Printf("Warning: failed to record re-prompt metrics: %v\n", err)
		}
	}
	
	// Update cognitive profile
	err = s.updateProfileFromFeedback(interaction.UserID, feedback, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update profile from feedback: %w", err)
	}
	
	return nil
}