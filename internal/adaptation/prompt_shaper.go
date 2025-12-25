package adaptation

import (
	"fmt"
	"strings"

	"user-personalization-engine/internal/models"
)

// PromptShaper handles modification of prompts based on user cognitive profiles
// Validates Requirements 3.1, 3.2, 3.3, 3.4, 3.5: Response adaptation based on user preferences
type PromptShaper struct {
	lengthInstructions    map[string]string
	structureInstructions map[string]string
	confidenceThreshold   float64
}

// NewPromptShaper creates a new PromptShaper with predefined instruction templates
func NewPromptShaper() *PromptShaper {
	return &PromptShaper{
		lengthInstructions: map[string]string{
			models.LengthShort:  "Keep response concise, under 100 words",
			models.LengthMedium: "Provide balanced detail, 100-300 words",
			models.LengthLong:   "Give comprehensive explanation with examples",
		},
		structureInstructions: map[string]string{
			models.StructureBullets: "Format response as bullet points when appropriate",
			models.StructureProse:   "Use paragraph format with flowing narrative",
			models.StructureMixed:   "Use the most natural format for the content",
		},
		confidenceThreshold: 0.3, // Only apply adaptations when confidence > 30%
	}
}

// ShapePrompt modifies the original prompt based on the user's cognitive profile
// Validates Requirements 3.1: Prompt modification based on cognitive profile
// Validates Requirements 3.5: Original prompt preservation with personalization additions
func (ps *PromptShaper) ShapePrompt(originalPrompt string, profile models.CognitiveProfile) string {
	if originalPrompt == "" {
		return originalPrompt
	}

	var instructions []string

	// Add length instruction based on preference and confidence
	// Validates Requirements 3.2: Length constraints based on user preference
	if profile.LengthConfidence > ps.confidenceThreshold {
		if lengthInstruction, exists := ps.lengthInstructions[profile.LengthPreference]; exists {
			instructions = append(instructions, lengthInstruction)
		}
	}

	// Add structure instruction based on preference and confidence
	// Validates Requirements 3.3: Structured formatting based on user preference
	if profile.StructureConfidence > ps.confidenceThreshold {
		if structureInstruction, exists := ps.structureInstructions[profile.StructurePreference]; exists {
			instructions = append(instructions, structureInstruction)
		}
	}

	// If no adaptations are needed, return original prompt unchanged
	if len(instructions) == 0 {
		return originalPrompt
	}

	// Combine original prompt with personalization instructions
	// Ensures original intent is preserved while adding personalization
	adaptedPrompt := fmt.Sprintf("%s\n\nResponse style: %s", 
		originalPrompt, 
		strings.Join(instructions, " "))

	return adaptedPrompt
}

// GetAppliedAdaptations returns a list of adaptations that would be applied for a given profile
// This is useful for API responses to show users what adaptations were made
func (ps *PromptShaper) GetAppliedAdaptations(profile models.CognitiveProfile) []string {
	var adaptations []string

	// Check length adaptations
	if profile.LengthConfidence > ps.confidenceThreshold {
		adaptations = append(adaptations, fmt.Sprintf("length: %s", profile.LengthPreference))
	}

	// Check structure adaptations
	if profile.StructureConfidence > ps.confidenceThreshold {
		adaptations = append(adaptations, fmt.Sprintf("structure: %s", profile.StructurePreference))
	}

	return adaptations
}

// SetConfidenceThreshold allows customization of the confidence threshold
// for when adaptations should be applied
func (ps *PromptShaper) SetConfidenceThreshold(threshold float64) error {
	if threshold < 0.0 || threshold > 1.0 {
		return fmt.Errorf("confidence threshold must be between 0.0 and 1.0, got: %f", threshold)
	}
	ps.confidenceThreshold = threshold
	return nil
}

// GetConfidenceThreshold returns the current confidence threshold
func (ps *PromptShaper) GetConfidenceThreshold() float64 {
	return ps.confidenceThreshold
}