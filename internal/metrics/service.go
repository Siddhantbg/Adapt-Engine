package metrics

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service provides metrics collection and aggregation functionality
// Validates Requirements 8.1, 8.2, 8.3, 8.5: Metrics tracking and storage
type Service struct {
	db *sql.DB
}

// NewService creates a new metrics service
func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

// RecordSessionStart records the start of a new user session
// Validates Requirements 8.1: Re-prompt rate tracking per session
func (s *Service) RecordSessionStart(userID uuid.UUID, sessionID string) (*SessionMetrics, error) {
	session := &SessionMetrics{
		ID:                uuid.New(),
		UserID:            userID,
		SessionID:         sessionID,
		TotalInteractions: 0,
		RePromptCount:     0,
		RePromptRate:      0.0,
		StartTime:         time.Now(),
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	query := `
		INSERT INTO session_metrics (
			id, user_id, session_id, total_interactions, re_prompt_count, 
			re_prompt_rate, start_time, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := s.db.Exec(query,
		session.ID,
		session.UserID,
		session.SessionID,
		session.TotalInteractions,
		session.RePromptCount,
		session.RePromptRate,
		session.StartTime,
		session.CreatedAt,
		session.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to record session start: %w", err)
	}

	return session, nil
}

// RecordInteraction records a new interaction and updates session metrics
// Validates Requirements 8.1: Re-prompt rate tracking per session
func (s *Service) RecordInteraction(userID uuid.UUID, sessionID string, interactionID uuid.UUID) error {
	// Get or create session metrics
	session, err := s.getOrCreateSession(userID, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get or create session: %w", err)
	}

	// Update session metrics
	session.TotalInteractions++
	session.UpdatedAt = time.Now()

	// Calculate re-prompt rate
	if session.TotalInteractions > 0 {
		session.RePromptRate = float64(session.RePromptCount) / float64(session.TotalInteractions)
	}

	// Update session in database
	err = s.updateSession(session)
	if err != nil {
		return fmt.Errorf("failed to update session metrics: %w", err)
	}

	return nil
}

// RecordRePrompt records a re-prompt and updates metrics
// Validates Requirements 8.1, 8.3: Re-prompt tracking and categorization
func (s *Service) RecordRePrompt(userID uuid.UUID, sessionID string, interactionID uuid.UUID, feedbackType, feedbackText string) error {
	// Record the re-prompt metrics
	rePrompt := &RePromptMetrics{
		ID:            uuid.New(),
		UserID:        userID,
		InteractionID: interactionID,
		SessionID:     sessionID,
		FeedbackType:  feedbackType,
		FeedbackText:  feedbackText,
		CreatedAt:     time.Now(),
	}

	err := s.storeRePromptMetrics(rePrompt)
	if err != nil {
		return fmt.Errorf("failed to store re-prompt metrics: %w", err)
	}

	// Update session metrics
	session, err := s.getOrCreateSession(userID, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session for re-prompt update: %w", err)
	}

	session.RePromptCount++
	session.UpdatedAt = time.Now()

	// Recalculate re-prompt rate
	if session.TotalInteractions > 0 {
		session.RePromptRate = float64(session.RePromptCount) / float64(session.TotalInteractions)
	}

	err = s.updateSession(session)
	if err != nil {
		return fmt.Errorf("failed to update session after re-prompt: %w", err)
	}

	return nil
}

// GetAggregatedMetrics returns system-wide aggregated metrics
// Validates Requirements 8.4: Aggregated metrics without exposing individual user data
func (s *Service) GetAggregatedMetrics(timeRange TimeRange) (*AggregatedMetrics, error) {
	// Get total users count
	totalUsers, err := s.getTotalUsersCount(timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get total users count: %w", err)
	}

	// Get average re-prompt rate
	avgRePromptRate, err := s.getAverageRePromptRate(timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get average re-prompt rate: %w", err)
	}

	// Get re-prompt rate trend (compare with previous period)
	rePromptRateTrend, err := s.getRePromptRateTrend(timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get re-prompt rate trend: %w", err)
	}

	// Get feedback categories distribution
	feedbackCategories, err := s.getFeedbackCategoriesDistribution(timeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get feedback categories: %w", err)
	}

	return &AggregatedMetrics{
		TotalUsers:         totalUsers,
		AvgRePromptRate:    avgRePromptRate,
		RePromptRateTrend:  rePromptRateTrend,
		FeedbackCategories: feedbackCategories,
		TimeRange:          timeRange,
		GeneratedAt:        time.Now(),
	}, nil
}

// GetUserMetricsSummary returns metrics summary for a specific user
// Used internally for analysis, not exposed in public API
func (s *Service) GetUserMetricsSummary(userID uuid.UUID, timeRange TimeRange) (*UserMetricsSummary, error) {
	query := `
		SELECT 
			COUNT(DISTINCT sm.session_id) as total_sessions,
			COALESCE(SUM(sm.total_interactions), 0) as total_interactions,
			COALESCE(SUM(sm.re_prompt_count), 0) as total_re_prompts,
			COALESCE(AVG(sm.re_prompt_rate), 0) as overall_re_prompt_rate,
			COALESCE(SUM(CASE WHEN rm.feedback_type = 'length' THEN 1 ELSE 0 END), 0) as length_re_prompts,
			COALESCE(SUM(CASE WHEN rm.feedback_type = 'structure' THEN 1 ELSE 0 END), 0) as structure_re_prompts,
			COALESCE(SUM(CASE WHEN rm.feedback_type = 'clarity' THEN 1 ELSE 0 END), 0) as clarity_re_prompts,
			MIN(sm.start_time) as first_interaction,
			MAX(COALESCE(sm.end_time, sm.updated_at)) as last_interaction
		FROM session_metrics sm
		LEFT JOIN re_prompt_metrics rm ON sm.user_id = rm.user_id AND sm.session_id = rm.session_id
		WHERE sm.user_id = $1 
		AND sm.start_time >= $2 
		AND sm.start_time <= $3
		GROUP BY sm.user_id`

	var summary UserMetricsSummary
	summary.UserID = userID

	err := s.db.QueryRow(query, userID, timeRange.StartTime, timeRange.EndTime).Scan(
		&summary.TotalSessions,
		&summary.TotalInteractions,
		&summary.TotalRePrompts,
		&summary.OverallRePromptRate,
		&summary.LengthRePrompts,
		&summary.StructureRePrompts,
		&summary.ClarityRePrompts,
		&summary.FirstInteraction,
		&summary.LastInteraction,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// Return empty summary if no data found
			return &summary, nil
		}
		return nil, fmt.Errorf("failed to get user metrics summary: %w", err)
	}

	return &summary, nil
}

// EndSession marks a session as ended
func (s *Service) EndSession(userID uuid.UUID, sessionID string) error {
	query := `
		UPDATE session_metrics 
		SET end_time = $1, updated_at = $2
		WHERE user_id = $3 AND session_id = $4 AND end_time IS NULL`

	now := time.Now()
	_, err := s.db.Exec(query, now, now, userID, sessionID)
	if err != nil {
		return fmt.Errorf("failed to end session: %w", err)
	}

	return nil
}

// Private helper methods

func (s *Service) getOrCreateSession(userID uuid.UUID, sessionID string) (*SessionMetrics, error) {
	// Try to get existing session
	session, err := s.getSession(userID, sessionID)
	if err == nil {
		return session, nil
	}

	// If session doesn't exist, create it
	if err == sql.ErrNoRows {
		return s.RecordSessionStart(userID, sessionID)
	}

	return nil, fmt.Errorf("failed to get or create session: %w", err)
}

func (s *Service) getSession(userID uuid.UUID, sessionID string) (*SessionMetrics, error) {
	query := `
		SELECT id, user_id, session_id, total_interactions, re_prompt_count,
		       re_prompt_rate, start_time, end_time, created_at, updated_at
		FROM session_metrics 
		WHERE user_id = $1 AND session_id = $2`

	var session SessionMetrics
	err := s.db.QueryRow(query, userID, sessionID).Scan(
		&session.ID,
		&session.UserID,
		&session.SessionID,
		&session.TotalInteractions,
		&session.RePromptCount,
		&session.RePromptRate,
		&session.StartTime,
		&session.EndTime,
		&session.CreatedAt,
		&session.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (s *Service) updateSession(session *SessionMetrics) error {
	query := `
		UPDATE session_metrics 
		SET total_interactions = $1, re_prompt_count = $2, re_prompt_rate = $3, updated_at = $4
		WHERE id = $5`

	_, err := s.db.Exec(query,
		session.TotalInteractions,
		session.RePromptCount,
		session.RePromptRate,
		session.UpdatedAt,
		session.ID,
	)

	return err
}

func (s *Service) storeRePromptMetrics(rePrompt *RePromptMetrics) error {
	query := `
		INSERT INTO re_prompt_metrics (
			id, user_id, interaction_id, session_id, feedback_type, feedback_text, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := s.db.Exec(query,
		rePrompt.ID,
		rePrompt.UserID,
		rePrompt.InteractionID,
		rePrompt.SessionID,
		rePrompt.FeedbackType,
		rePrompt.FeedbackText,
		rePrompt.CreatedAt,
	)

	return err
}

func (s *Service) getTotalUsersCount(timeRange TimeRange) (int, error) {
	query := `
		SELECT COUNT(DISTINCT user_id) 
		FROM session_metrics 
		WHERE start_time >= $1 AND start_time <= $2`

	var count int
	err := s.db.QueryRow(query, timeRange.StartTime, timeRange.EndTime).Scan(&count)
	return count, err
}

func (s *Service) getAverageRePromptRate(timeRange TimeRange) (float64, error) {
	query := `
		SELECT COALESCE(AVG(re_prompt_rate), 0) 
		FROM session_metrics 
		WHERE start_time >= $1 AND start_time <= $2 AND total_interactions > 0`

	var avgRate float64
	err := s.db.QueryRow(query, timeRange.StartTime, timeRange.EndTime).Scan(&avgRate)
	return avgRate, err
}

func (s *Service) getRePromptRateTrend(timeRange TimeRange) (float64, error) {
	// Calculate the duration of the current period
	duration := timeRange.EndTime.Sub(timeRange.StartTime)
	
	// Define previous period (same duration, ending at current period start)
	prevEndTime := timeRange.StartTime
	prevStartTime := prevEndTime.Add(-duration)

	// Get current period average
	currentAvg, err := s.getAverageRePromptRate(timeRange)
	if err != nil {
		return 0, err
	}

	// Get previous period average
	prevTimeRange := TimeRange{StartTime: prevStartTime, EndTime: prevEndTime}
	prevAvg, err := s.getAverageRePromptRate(prevTimeRange)
	if err != nil {
		return 0, err
	}

	// Calculate trend (negative means improvement)
	if prevAvg == 0 {
		return 0, nil // No previous data to compare
	}

	trend := currentAvg - prevAvg
	return trend, nil
}

func (s *Service) getFeedbackCategoriesDistribution(timeRange TimeRange) (map[string]float64, error) {
	query := `
		SELECT 
			feedback_type,
			COUNT(*) as count,
			COUNT(*) * 100.0 / SUM(COUNT(*)) OVER() as percentage
		FROM re_prompt_metrics 
		WHERE created_at >= $1 AND created_at <= $2
		GROUP BY feedback_type`

	rows, err := s.db.Query(query, timeRange.StartTime, timeRange.EndTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make(map[string]float64)
	
	for rows.Next() {
		var feedbackType string
		var count int
		var percentage float64
		
		err := rows.Scan(&feedbackType, &count, &percentage)
		if err != nil {
			return nil, err
		}
		
		categories[feedbackType] = percentage / 100.0 // Convert to decimal
	}

	// Ensure all categories are present with 0 if no data
	if len(categories) == 0 {
		categories["length"] = 0.0
		categories["structure"] = 0.0
		categories["clarity"] = 0.0
	}

	return categories, nil
}