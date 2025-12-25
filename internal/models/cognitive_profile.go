package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CognitiveProfile represents a user's learned preferences
type CognitiveProfile struct {
	UserID              uuid.UUID `json:"user_id" db:"user_id"`
	LengthPreference    string    `json:"length_preference" db:"length_preference"`       // "short", "medium", "long"
	StructurePreference string    `json:"structure_preference" db:"structure_preference"` // "bullets", "prose", "mixed"
	LengthConfidence    float64   `json:"length_confidence" db:"length_confidence"`       // 0.0-1.0
	StructureConfidence float64   `json:"structure_confidence" db:"structure_confidence"` // 0.0-1.0
	InteractionCount    int       `json:"interaction_count" db:"interaction_count"`
	LastUpdated         time.Time `json:"last_updated" db:"last_updated"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
}

// Valid preference values
const (
	LengthShort  = "short"
	LengthMedium = "medium"
	LengthLong   = "long"

	StructureBullets = "bullets"
	StructureProse   = "prose"
	StructureMixed   = "mixed"
)

// NewDefaultProfile creates a new cognitive profile with default values
// Validates Requirements 2.1: Default profile creation with neutral preferences
func NewDefaultProfile(userID uuid.UUID) *CognitiveProfile {
	now := time.Now()
	return &CognitiveProfile{
		UserID:              userID,
		LengthPreference:    LengthMedium,
		StructurePreference: StructureMixed,
		LengthConfidence:    0.0,
		StructureConfidence: 0.0,
		InteractionCount:    0,
		LastUpdated:         now,
		CreatedAt:           now,
	}
}

// IsValidLengthPreference checks if the given length preference is valid
// Validates Requirements 2.4: Length preference validation
func IsValidLengthPreference(preference string) bool {
	return preference == LengthShort || preference == LengthMedium || preference == LengthLong
}

// IsValidStructurePreference checks if the given structure preference is valid
// Validates Requirements 2.5: Structure preference validation
func IsValidStructurePreference(preference string) bool {
	return preference == StructureBullets || preference == StructureProse || preference == StructureMixed
}

// Validate checks if the cognitive profile has valid values
// Validates Requirements 2.4, 2.5: Profile data integrity
func (cp *CognitiveProfile) Validate() error {
	if !IsValidLengthPreference(cp.LengthPreference) {
		return fmt.Errorf("invalid length preference: %s", cp.LengthPreference)
	}
	
	if !IsValidStructurePreference(cp.StructurePreference) {
		return fmt.Errorf("invalid structure preference: %s", cp.StructurePreference)
	}
	
	if cp.LengthConfidence < 0.0 || cp.LengthConfidence > 1.0 {
		return fmt.Errorf("length confidence must be between 0.0 and 1.0, got: %f", cp.LengthConfidence)
	}
	
	if cp.StructureConfidence < 0.0 || cp.StructureConfidence > 1.0 {
		return fmt.Errorf("structure confidence must be between 0.0 and 1.0, got: %f", cp.StructureConfidence)
	}
	
	if cp.InteractionCount < 0 {
		return fmt.Errorf("interaction count cannot be negative, got: %d", cp.InteractionCount)
	}
	
	return nil
}

// UpdatePreferences updates the profile preferences with weighted adjustments
// Validates Requirements 2.2, 2.3: Weighted preference adjustments and temporal weighting
func (cp *CognitiveProfile) UpdatePreferences(lengthAdjustment float64, structurePreference string, weight float64) error {
	// Validate inputs
	if weight < 0.0 || weight > 1.0 {
		return fmt.Errorf("weight must be between 0.0 and 1.0, got: %f", weight)
	}
	
	if structurePreference != "" && !IsValidStructurePreference(structurePreference) {
		return fmt.Errorf("invalid structure preference: %s", structurePreference)
	}
	
	// Update length preference based on adjustment
	if lengthAdjustment != 0.0 {
		cp.updateLengthPreference(lengthAdjustment, weight)
	}
	
	// Update structure preference if provided
	if structurePreference != "" {
		cp.updateStructurePreference(structurePreference, weight)
	}
	
	// Increment interaction count
	cp.InteractionCount++
	cp.LastUpdated = time.Now()
	
	return nil
}

// updateLengthPreference adjusts length preference based on feedback
func (cp *CognitiveProfile) updateLengthPreference(adjustment float64, weight float64) {
	// Convert current preference to numeric value for calculation
	var currentValue float64
	switch cp.LengthPreference {
	case LengthShort:
		currentValue = -1.0
	case LengthMedium:
		currentValue = 0.0
	case LengthLong:
		currentValue = 1.0
	}
	
	// Apply weighted adjustment
	newValue := currentValue + (adjustment * weight)
	
	// Convert back to preference string
	if newValue < -0.33 {
		cp.LengthPreference = LengthShort
	} else if newValue > 0.33 {
		cp.LengthPreference = LengthLong
	} else {
		cp.LengthPreference = LengthMedium
	}
	
	// Update confidence based on consistency
	if (adjustment > 0 && cp.LengthPreference == LengthLong) ||
		(adjustment < 0 && cp.LengthPreference == LengthShort) ||
		(adjustment == 0 && cp.LengthPreference == LengthMedium) {
		cp.LengthConfidence = min(1.0, cp.LengthConfidence+weight*0.1)
	} else {
		cp.LengthConfidence = max(0.0, cp.LengthConfidence-weight*0.05)
	}
}

// updateStructurePreference adjusts structure preference based on feedback
func (cp *CognitiveProfile) updateStructurePreference(newPreference string, weight float64) {
	// If the new preference matches current, increase confidence
	if cp.StructurePreference == newPreference {
		cp.StructureConfidence = min(1.0, cp.StructureConfidence+weight*0.1)
	} else {
		// Different preference, update with weighted change
		cp.StructurePreference = newPreference
		cp.StructureConfidence = weight * 0.5 // Start with moderate confidence
	}
}

// min returns the minimum of two float64 values
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// max returns the maximum of two float64 values
func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}