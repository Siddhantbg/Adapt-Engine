package models

import (
	"time"

	"github.com/google/uuid"
)

// Interaction represents a user interaction with the system
type Interaction struct {
	ID             uuid.UUID `json:"id" db:"id"`
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	OriginalPrompt string    `json:"original_prompt" db:"original_prompt"`
	AdaptedPrompt  string    `json:"adapted_prompt" db:"adapted_prompt"`
	Response       string    `json:"response" db:"response"`
	UserFeedback   *string   `json:"user_feedback" db:"user_feedback"`     // re-prompt text if any
	FeedbackType   *string   `json:"feedback_type" db:"feedback_type"`     // "length", "structure", "clarity"
	ResponseTime   *int      `json:"response_time" db:"response_time"`     // milliseconds
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}