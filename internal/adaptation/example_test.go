package adaptation

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

// ExamplePromptShaper_ShapePrompt demonstrates how to use the PromptShaper
// with a cognitive profile to adapt prompts based on user preferences
func ExamplePromptShaper_ShapePrompt() {
	// Create a new prompt shaper
	shaper := NewPromptShaper()
	
	// Create a user profile with specific preferences
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.8,  // High confidence in length preference
		StructureConfidence: 0.7,  // High confidence in structure preference
		InteractionCount:    15,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	// Original user prompt
	originalPrompt := "Explain how machine learning works"
	
	// Shape the prompt based on user preferences
	adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
	
	fmt.Println("Original:", originalPrompt)
	fmt.Println("Adapted:", adaptedPrompt)
	
	// Get list of applied adaptations
	adaptations := shaper.GetAppliedAdaptations(profile)
	fmt.Println("Adaptations:", adaptations)
	
	// Output:
	// Original: Explain how machine learning works
	// Adapted: Explain how machine learning works
	//
	// Response style: Keep response concise, under 100 words Format response as bullet points when appropriate
	// Adaptations: [length: short structure: bullets]
}

// ExamplePromptShaper_lowConfidence demonstrates behavior when confidence is too low
func ExamplePromptShaper_lowConfidence() {
	shaper := NewPromptShaper()
	
	// Profile with low confidence - adaptations won't be applied
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.2,  // Low confidence
		StructureConfidence: 0.1,  // Low confidence
		InteractionCount:    2,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	originalPrompt := "What is quantum computing?"
	adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
	
	fmt.Println("Original:", originalPrompt)
	fmt.Println("Adapted:", adaptedPrompt)
	fmt.Println("Same?", originalPrompt == adaptedPrompt)
	
	// Output:
	// Original: What is quantum computing?
	// Adapted: What is quantum computing?
	// Same? true
}