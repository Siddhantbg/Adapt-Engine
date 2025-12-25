package adaptation

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

func TestNewPromptShaper(t *testing.T) {
	shaper := NewPromptShaper()
	
	if shaper == nil {
		t.Fatal("NewPromptShaper should not return nil")
	}
	
	if shaper.confidenceThreshold != 0.3 {
		t.Errorf("Expected confidence threshold 0.3, got %f", shaper.confidenceThreshold)
	}
	
	// Verify instruction templates are properly initialized
	expectedLengthInstructions := 3
	if len(shaper.lengthInstructions) != expectedLengthInstructions {
		t.Errorf("Expected %d length instructions, got %d", expectedLengthInstructions, len(shaper.lengthInstructions))
	}
	
	expectedStructureInstructions := 3
	if len(shaper.structureInstructions) != expectedStructureInstructions {
		t.Errorf("Expected %d structure instructions, got %d", expectedStructureInstructions, len(shaper.structureInstructions))
	}
}

func TestShapePrompt_OriginalPromptPreservation(t *testing.T) {
	// Validates Requirements 3.5: Original prompt preservation
	shaper := NewPromptShaper()
	originalPrompt := "Explain quantum computing"
	
	// Profile with high confidence preferences
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.8,
		StructureConfidence: 0.7,
		InteractionCount:    10,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
	
	// Original prompt should be preserved in the adapted version
	if !strings.Contains(adaptedPrompt, originalPrompt) {
		t.Errorf("Adapted prompt should contain original prompt. Original: %s, Adapted: %s", 
			originalPrompt, adaptedPrompt)
	}
}

func TestShapePrompt_LengthPreferenceApplication(t *testing.T) {
	// Validates Requirements 3.2: Length constraints based on user preference
	shaper := NewPromptShaper()
	originalPrompt := "Tell me about AI"
	
	testCases := []struct {
		name               string
		lengthPreference   string
		lengthConfidence   float64
		expectedInstruction string
	}{
		{
			name:               "Short preference with high confidence",
			lengthPreference:   models.LengthShort,
			lengthConfidence:   0.8,
			expectedInstruction: "Keep response concise, under 100 words",
		},
		{
			name:               "Medium preference with high confidence",
			lengthPreference:   models.LengthMedium,
			lengthConfidence:   0.7,
			expectedInstruction: "Provide balanced detail, 100-300 words",
		},
		{
			name:               "Long preference with high confidence",
			lengthPreference:   models.LengthLong,
			lengthConfidence:   0.9,
			expectedInstruction: "Give comprehensive explanation with examples",
		},
		{
			name:               "Short preference with low confidence",
			lengthPreference:   models.LengthShort,
			lengthConfidence:   0.2,
			expectedInstruction: "", // Should not apply adaptation
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			profile := models.CognitiveProfile{
				UserID:              uuid.New(),
				LengthPreference:    tc.lengthPreference,
				StructurePreference: models.StructureMixed,
				LengthConfidence:    tc.lengthConfidence,
				StructureConfidence: 0.1, // Low structure confidence
				InteractionCount:    5,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}
			
			adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
			
			if tc.expectedInstruction == "" {
				// Should return original prompt unchanged
				if adaptedPrompt != originalPrompt {
					t.Errorf("Expected original prompt unchanged, got: %s", adaptedPrompt)
				}
			} else {
				// Should contain the expected instruction
				if !strings.Contains(adaptedPrompt, tc.expectedInstruction) {
					t.Errorf("Expected adapted prompt to contain '%s', got: %s", 
						tc.expectedInstruction, adaptedPrompt)
				}
			}
		})
	}
}

func TestShapePrompt_StructurePreferenceApplication(t *testing.T) {
	// Validates Requirements 3.3: Structured formatting based on user preference
	shaper := NewPromptShaper()
	originalPrompt := "Explain machine learning"
	
	testCases := []struct {
		name                 string
		structurePreference  string
		structureConfidence  float64
		expectedInstruction  string
	}{
		{
			name:                "Bullets preference with high confidence",
			structurePreference: models.StructureBullets,
			structureConfidence: 0.8,
			expectedInstruction: "Format response as bullet points when appropriate",
		},
		{
			name:                "Prose preference with high confidence",
			structurePreference: models.StructureProse,
			structureConfidence: 0.7,
			expectedInstruction: "Use paragraph format with flowing narrative",
		},
		{
			name:                "Mixed preference with high confidence",
			structurePreference: models.StructureMixed,
			structureConfidence: 0.9,
			expectedInstruction: "Use the most natural format for the content",
		},
		{
			name:                "Bullets preference with low confidence",
			structurePreference: models.StructureBullets,
			structureConfidence: 0.2,
			expectedInstruction: "", // Should not apply adaptation
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			profile := models.CognitiveProfile{
				UserID:              uuid.New(),
				LengthPreference:    models.LengthMedium,
				StructurePreference: tc.structurePreference,
				LengthConfidence:    0.1, // Low length confidence
				StructureConfidence: tc.structureConfidence,
				InteractionCount:    5,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}
			
			adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
			
			if tc.expectedInstruction == "" {
				// Should return original prompt unchanged
				if adaptedPrompt != originalPrompt {
					t.Errorf("Expected original prompt unchanged, got: %s", adaptedPrompt)
				}
			} else {
				// Should contain the expected instruction
				if !strings.Contains(adaptedPrompt, tc.expectedInstruction) {
					t.Errorf("Expected adapted prompt to contain '%s', got: %s", 
						tc.expectedInstruction, adaptedPrompt)
				}
			}
		})
	}
}

func TestShapePrompt_CombinedAdaptations(t *testing.T) {
	// Test both length and structure adaptations applied together
	shaper := NewPromptShaper()
	originalPrompt := "What is blockchain technology?"
	
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.8,
		StructureConfidence: 0.7,
		InteractionCount:    15,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
	
	// Should contain original prompt
	if !strings.Contains(adaptedPrompt, originalPrompt) {
		t.Errorf("Adapted prompt should contain original prompt")
	}
	
	// Should contain both length and structure instructions
	expectedLengthInstruction := "Keep response concise, under 100 words"
	expectedStructureInstruction := "Format response as bullet points when appropriate"
	
	if !strings.Contains(adaptedPrompt, expectedLengthInstruction) {
		t.Errorf("Expected length instruction not found in: %s", adaptedPrompt)
	}
	
	if !strings.Contains(adaptedPrompt, expectedStructureInstruction) {
		t.Errorf("Expected structure instruction not found in: %s", adaptedPrompt)
	}
}

func TestShapePrompt_EmptyPrompt(t *testing.T) {
	shaper := NewPromptShaper()
	
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.8,
		StructureConfidence: 0.7,
		InteractionCount:    5,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	result := shaper.ShapePrompt("", profile)
	
	// Empty prompt should remain empty
	if result != "" {
		t.Errorf("Expected empty prompt to remain empty, got: %s", result)
	}
}

func TestGetAppliedAdaptations(t *testing.T) {
	shaper := NewPromptShaper()
	
	testCases := []struct {
		name                string
		lengthConfidence    float64
		structureConfidence float64
		lengthPreference    string
		structurePreference string
		expectedCount       int
		expectedContains    []string
	}{
		{
			name:                "Both adaptations applied",
			lengthConfidence:    0.8,
			structureConfidence: 0.7,
			lengthPreference:    models.LengthShort,
			structurePreference: models.StructureBullets,
			expectedCount:       2,
			expectedContains:    []string{"length: short", "structure: bullets"},
		},
		{
			name:                "Only length adaptation applied",
			lengthConfidence:    0.8,
			structureConfidence: 0.2,
			lengthPreference:    models.LengthLong,
			structurePreference: models.StructureProse,
			expectedCount:       1,
			expectedContains:    []string{"length: long"},
		},
		{
			name:                "Only structure adaptation applied",
			lengthConfidence:    0.2,
			structureConfidence: 0.7,
			lengthPreference:    models.LengthMedium,
			structurePreference: models.StructureProse,
			expectedCount:       1,
			expectedContains:    []string{"structure: prose"},
		},
		{
			name:                "No adaptations applied",
			lengthConfidence:    0.2,
			structureConfidence: 0.1,
			lengthPreference:    models.LengthMedium,
			structurePreference: models.StructureMixed,
			expectedCount:       0,
			expectedContains:    []string{},
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			profile := models.CognitiveProfile{
				UserID:              uuid.New(),
				LengthPreference:    tc.lengthPreference,
				StructurePreference: tc.structurePreference,
				LengthConfidence:    tc.lengthConfidence,
				StructureConfidence: tc.structureConfidence,
				InteractionCount:    5,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}
			
			adaptations := shaper.GetAppliedAdaptations(profile)
			
			if len(adaptations) != tc.expectedCount {
				t.Errorf("Expected %d adaptations, got %d: %v", 
					tc.expectedCount, len(adaptations), adaptations)
			}
			
			for _, expected := range tc.expectedContains {
				found := false
				for _, adaptation := range adaptations {
					if adaptation == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected adaptation '%s' not found in: %v", expected, adaptations)
				}
			}
		})
	}
}

func TestSetConfidenceThreshold(t *testing.T) {
	shaper := NewPromptShaper()
	
	// Test valid threshold
	err := shaper.SetConfidenceThreshold(0.5)
	if err != nil {
		t.Errorf("Expected no error for valid threshold, got: %v", err)
	}
	
	if shaper.GetConfidenceThreshold() != 0.5 {
		t.Errorf("Expected threshold 0.5, got %f", shaper.GetConfidenceThreshold())
	}
	
	// Test invalid thresholds
	invalidThresholds := []float64{-0.1, 1.1, -1.0, 2.0}
	
	for _, threshold := range invalidThresholds {
		err := shaper.SetConfidenceThreshold(threshold)
		if err == nil {
			t.Errorf("Expected error for invalid threshold %f, got nil", threshold)
		}
	}
}

func TestConfidenceThresholdBehavior(t *testing.T) {
	shaper := NewPromptShaper()
	originalPrompt := "Explain photosynthesis"
	
	// Set a high confidence threshold
	err := shaper.SetConfidenceThreshold(0.9)
	if err != nil {
		t.Fatalf("Failed to set confidence threshold: %v", err)
	}
	
	// Profile with moderate confidence (below threshold)
	profile := models.CognitiveProfile{
		UserID:              uuid.New(),
		LengthPreference:    models.LengthShort,
		StructurePreference: models.StructureBullets,
		LengthConfidence:    0.7, // Below 0.9 threshold
		StructureConfidence: 0.8, // Below 0.9 threshold
		InteractionCount:    5,
		LastUpdated:         time.Now(),
		CreatedAt:           time.Now(),
	}
	
	adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)
	
	// Should return original prompt unchanged due to high threshold
	if adaptedPrompt != originalPrompt {
		t.Errorf("Expected original prompt unchanged with high threshold, got: %s", adaptedPrompt)
	}
	
	// Verify no adaptations are applied
	adaptations := shaper.GetAppliedAdaptations(profile)
	if len(adaptations) != 0 {
		t.Errorf("Expected no adaptations with high threshold, got: %v", adaptations)
	}
}