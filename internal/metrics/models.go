package metrics

import (
	"time"

	"github.com/google/uuid"
)

// SessionMetrics represents metrics for a user session
// Validates Requirements 8.1, 8.2: Re-prompt rate tracking per session
type SessionMetrics struct {
	ID               uuid.UUID `json:"id" db:"id"`
	UserID           uuid.UUID `json:"user_id" db:"user_id"`
	SessionID        string    `json:"session_id" db:"session_id"`
	TotalInteractions int      `json:"total_interactions" db:"total_interactions"`
	RePromptCount     int      `json:"re_prompt_count" db:"re_prompt_count"`
	RePromptRate      float64  `json:"re_prompt_rate" db:"re_prompt_rate"` // calculated field
	StartTime         time.Time `json:"start_time" db:"start_time"`
	EndTime           *time.Time `json:"end_time" db:"end_time"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// RePromptMetrics represents categorized re-prompt metrics
// Validates Requirements 8.3: Re-prompt categorization by type
type RePromptMetrics struct {
	ID             uuid.UUID `json:"id" db:"id"`
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	InteractionID  uuid.UUID `json:"interaction_id" db:"interaction_id"`
	SessionID      string    `json:"session_id" db:"session_id"`
	FeedbackType   string    `json:"feedback_type" db:"feedback_type"` // "length", "structure", "clarity"
	FeedbackText   string    `json:"feedback_text" db:"feedback_text"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// AggregatedMetrics represents system-wide aggregated metrics
// Validates Requirements 8.4: Aggregated metrics without exposing individual user data
type AggregatedMetrics struct {
	TotalUsers           int                    `json:"total_users"`
	AvgRePromptRate      float64               `json:"avg_reprompt_rate"`
	RePromptRateTrend    float64               `json:"reprompt_rate_trend"` // negative = improving
	FeedbackCategories   map[string]float64    `json:"feedback_categories"`
	TimeRange            TimeRange             `json:"time_range"`
	GeneratedAt          time.Time             `json:"generated_at"`
}

// TimeRange represents a time period for metrics
type TimeRange struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// UserMetricsSummary represents metrics summary for a specific user
// Used internally for calculations, not exposed in API
type UserMetricsSummary struct {
	UserID              uuid.UUID `json:"user_id"`
	TotalSessions       int       `json:"total_sessions"`
	TotalInteractions   int       `json:"total_interactions"`
	TotalRePrompts      int       `json:"total_re_prompts"`
	OverallRePromptRate float64   `json:"overall_re_prompt_rate"`
	LengthRePrompts     int       `json:"length_re_prompts"`
	StructureRePrompts  int       `json:"structure_re_prompts"`
	ClarityRePrompts    int       `json:"clarity_re_prompts"`
	FirstInteraction    time.Time `json:"first_interaction"`
	LastInteraction     time.Time `json:"last_interaction"`
}