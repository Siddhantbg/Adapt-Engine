package behavior

import (
	"fmt"
	"time"

	"user-personalization-engine/internal/models"
)

// ProfileUpdater handles cognitive profile updates based on behavior analysis
// Validates Requirements 2.2, 2.3, 2.6: Weighted preference adjustments and temporal weighting
type ProfileUpdater struct {
	analyzer *BehaviorAnalyzer
}

// NewProfileUpdater creates a new profile updater
func NewProfileUpdater(analyzer *BehaviorAnalyzer) *ProfileUpdater {
	return &ProfileUpdater{
		analyzer: analyzer,
	}
}

// UpdateProfileFromFeedback updates a cognitive profile based on user feedback
// Validates Requirements 2.2: Behavior pattern updates to cognitive profile
func (pu *ProfileUpdater) UpdateProfileFromFeedback(profile *models.CognitiveProfile, feedback string, interactionTime time.Time) error {
	if profile == nil {
		return fmt.Errorf("profile cannot be nil")
	}
	
	// Analyze the feedback
	analysis := pu.analyzer.AnalyzeFeedback(feedback)
	if analysis.FeedbackType == "none" || analysis.FeedbackType == "unclear" {
		return nil // No actionable feedback
	}
	
	// Calculate temporal weight for this interaction
	temporalWeight := pu.analyzer.CalculateTemporalWeight(interactionTime)
	
	// Apply confidence-weighted adjustment
	adjustmentWeight := analysis.ConfidenceScore * temporalWeight
	
	// Update profile based on feedback type
	switch analysis.FeedbackType {
	case "length":
		return pu.updateLengthPreference(profile, analysis.LengthAdjustment, adjustmentWeight)
	case "structure":
		return pu.updateStructurePreference(profile, analysis.StructurePreference, adjustmentWeight)
	case "clarity":
		// Clarity feedback suggests need for more detail
		return pu.updateLengthPreference(profile, 0.2, adjustmentWeight)
	}
	
	return nil
}

// UpdateProfileFromInteractionHistory updates profile based on multiple interactions
// Validates Requirements 2.3, 2.6: Preference changes over time with temporal weighting
func (pu *ProfileUpdater) UpdateProfileFromInteractionHistory(profile *models.CognitiveProfile, interactions []models.Interaction) error {
	if profile == nil {
		return fmt.Errorf("profile cannot be nil")
	}
	
	if len(interactions) == 0 {
		return nil
	}
	
	// Process each interaction with feedback
	for _, interaction := range interactions {
		if interaction.UserFeedback != nil && *interaction.UserFeedback != "" {
			err := pu.UpdateProfileFromFeedback(profile, *interaction.UserFeedback, interaction.CreatedAt)
			if err != nil {
				return fmt.Errorf("failed to update profile from interaction %s: %w", interaction.ID, err)
			}
		}
	}
	
	// Analyze interaction patterns for additional insights
	patternAnalysis := pu.analyzer.AnalyzeInteractionPattern(interactions)
	if patternAnalysis.FeedbackType != "none" {
		// Use the most recent interaction time for pattern-based updates
		mostRecentTime := interactions[len(interactions)-1].CreatedAt
		temporalWeight := pu.analyzer.CalculateTemporalWeight(mostRecentTime)
		adjustmentWeight := patternAnalysis.ConfidenceScore * temporalWeight
		
		if patternAnalysis.FeedbackType == "clarity" && patternAnalysis.LengthAdjustment > 0 {
			err := pu.updateLengthPreference(profile, patternAnalysis.LengthAdjustment, adjustmentWeight)
			if err != nil {
				return fmt.Errorf("failed to update profile from pattern analysis: %w", err)
			}
		}
	}
	
	return nil
}

// updateLengthPreference updates the length preference with weighted adjustment
// Validates Requirements 2.2: Weighted preference adjustments
func (pu *ProfileUpdater) updateLengthPreference(profile *models.CognitiveProfile, adjustment float64, weight float64) error {
	if weight < 0.0 || weight > 1.0 {
		return fmt.Errorf("weight must be between 0.0 and 1.0, got: %f", weight)
	}
	
	// Convert current preference to numeric value for calculation
	var currentValue float64
	switch profile.LengthPreference {
	case models.LengthShort:
		currentValue = -1.0
	case models.LengthMedium:
		currentValue = 0.0
	case models.LengthLong:
		currentValue = 1.0
	default:
		return fmt.Errorf("invalid current length preference: %s", profile.LengthPreference)
	}
	
	// Apply weighted adjustment (clamped to prevent extreme swings)
	clampedAdjustment := clamp(adjustment, -1.0, 1.0)
	newValue := currentValue + (clampedAdjustment * weight)
	newValue = clamp(newValue, -1.0, 1.0)
	
	// Convert back to preference string with hysteresis to prevent oscillation
	oldPreference := profile.LengthPreference
	if newValue < -0.4 {
		profile.LengthPreference = models.LengthShort
	} else if newValue > 0.4 {
		profile.LengthPreference = models.LengthLong
	} else {
		profile.LengthPreference = models.LengthMedium
	}
	
	// Update confidence based on consistency and strength of signal
	pu.updateLengthConfidence(profile, adjustment, weight, oldPreference)
	
	// Update metadata
	profile.InteractionCount++
	profile.LastUpdated = time.Now()
	
	return nil
}

// updateStructurePreference updates the structure preference with weighted adjustment
// Validates Requirements 2.2: Weighted preference adjustments
func (pu *ProfileUpdater) updateStructurePreference(profile *models.CognitiveProfile, newPreference string, weight float64) error {
	if weight < 0.0 || weight > 1.0 {
		return fmt.Errorf("weight must be between 0.0 and 1.0, got: %f", weight)
	}
	
	if !models.IsValidStructurePreference(newPreference) {
		return fmt.Errorf("invalid structure preference: %s", newPreference)
	}
	
	// If the new preference matches current, increase confidence
	if profile.StructurePreference == newPreference {
		confidenceIncrease := weight * 0.15 // Gradual confidence building
		profile.StructureConfidence = minFloat(1.0, profile.StructureConfidence+confidenceIncrease)
	} else {
		// Different preference - update with weighted transition
		if profile.StructureConfidence < 0.3 || weight > 0.7 {
			// Low confidence or strong signal - change preference
			profile.StructurePreference = newPreference
			profile.StructureConfidence = weight * 0.6 // Start with moderate confidence
		} else {
			// High confidence in current preference - reduce confidence but don't change yet
			confidenceDecrease := weight * 0.1
			profile.StructureConfidence = maxFloat(0.0, profile.StructureConfidence-confidenceDecrease)
		}
	}
	
	// Update metadata
	profile.InteractionCount++
	profile.LastUpdated = time.Now()
	
	return nil
}

// updateLengthConfidence updates confidence score for length preference
func (pu *ProfileUpdater) updateLengthConfidence(profile *models.CognitiveProfile, adjustment float64, weight float64, oldPreference string) {
	// Check if the adjustment is consistent with the resulting preference
	consistent := false
	
	switch profile.LengthPreference {
	case models.LengthShort:
		consistent = adjustment < 0
	case models.LengthLong:
		consistent = adjustment > 0
	case models.LengthMedium:
		consistent = abs(adjustment) < 0.3 // Small adjustments are consistent with medium
	}
	
	// Also check if preference remained stable
	stable := oldPreference == profile.LengthPreference
	
	if consistent && stable {
		// Consistent feedback reinforces confidence
		confidenceIncrease := weight * 0.12
		profile.LengthConfidence = minFloat(1.0, profile.LengthConfidence+confidenceIncrease)
	} else if !consistent {
		// Inconsistent feedback reduces confidence
		confidenceDecrease := weight * 0.08
		profile.LengthConfidence = maxFloat(0.0, profile.LengthConfidence-confidenceDecrease)
	}
	// If stable but not consistent, confidence remains unchanged
}

// CalculateAggregatePreferences calculates aggregate preferences from multiple interactions
// Validates Requirements 2.6: Temporal weighting for recent interactions
func (pu *ProfileUpdater) CalculateAggregatePreferences(interactions []models.Interaction) (lengthAdjustment float64, structurePreference string, confidence float64) {
	if len(interactions) == 0 {
		return 0.0, models.StructureMixed, 0.0
	}
	
	var totalLengthAdjustment float64
	var totalWeight float64
	structureCounts := make(map[string]float64)
	
	// Process each interaction with temporal weighting
	for _, interaction := range interactions {
		if interaction.UserFeedback == nil || *interaction.UserFeedback == "" {
			continue
		}
		
		analysis := pu.analyzer.AnalyzeFeedback(*interaction.UserFeedback)
		if analysis.FeedbackType == "none" {
			continue
		}
		
		temporalWeight := pu.analyzer.CalculateTemporalWeight(interaction.CreatedAt)
		adjustmentWeight := analysis.ConfidenceScore * temporalWeight
		
		totalWeight += adjustmentWeight
		
		if analysis.FeedbackType == "length" {
			totalLengthAdjustment += analysis.LengthAdjustment * adjustmentWeight
		} else if analysis.FeedbackType == "structure" && analysis.StructurePreference != "" {
			structureCounts[analysis.StructurePreference] += adjustmentWeight
		}
	}
	
	// Calculate weighted average length adjustment
	if totalWeight > 0 {
		lengthAdjustment = totalLengthAdjustment / totalWeight
		confidence = minFloat(1.0, totalWeight/float64(len(interactions)))
	}
	
	// Find most preferred structure
	maxCount := 0.0
	for preference, count := range structureCounts {
		if count > maxCount {
			maxCount = count
			structurePreference = preference
		}
	}
	
	if structurePreference == "" {
		structurePreference = models.StructureMixed
	}
	
	return lengthAdjustment, structurePreference, confidence
}

// Helper functions
func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}