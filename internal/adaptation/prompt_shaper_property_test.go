package adaptation

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"user-personalization-engine/internal/models"
)

// Feature: user-personalization-engine, Property 8: Prompt Preservation
// Validates: Requirements 3.1, 3.5
func TestProperty_PromptPreservation(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("original prompt is always preserved in adapted prompt", prop.ForAll(
		func(originalPrompt string, profile models.CognitiveProfile) bool {
			// Skip empty prompts as they have special handling
			if originalPrompt == "" {
				return true
			}

			shaper := NewPromptShaper()
			adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)

			// The adapted prompt must always contain the complete original prompt
			return strings.Contains(adaptedPrompt, originalPrompt)
		},
		genNonEmptyPrompt(),
		genCognitiveProfile(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 9: Length Preference Application
// Validates: Requirements 3.2
func TestProperty_LengthPreferenceApplication(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("length preferences are applied when confidence is above threshold", prop.ForAll(
		func(originalPrompt string, lengthPreference string, lengthConfidence float64) bool {
			// Skip empty prompts
			if originalPrompt == "" {
				return true
			}

			shaper := NewPromptShaper()
			profile := models.CognitiveProfile{
				UserID:              uuid.New(),
				LengthPreference:    lengthPreference,
				StructurePreference: models.StructureMixed,
				LengthConfidence:    lengthConfidence,
				StructureConfidence: 0.1, // Low structure confidence to isolate length testing
				InteractionCount:    10,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}

			adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)

			// If confidence is above threshold, length instruction should be applied
			if lengthConfidence > shaper.GetConfidenceThreshold() {
				expectedInstruction := shaper.lengthInstructions[lengthPreference]
				return strings.Contains(adaptedPrompt, expectedInstruction)
			} else {
				// If confidence is below threshold, no length instruction should be applied
				// The adapted prompt should be the same as original (no adaptations)
				return adaptedPrompt == originalPrompt
			}
		},
		genNonEmptyPrompt(),
		genValidLengthPreference(),
		genConfidenceScore(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 10: Structure Preference Application
// Validates: Requirements 3.3
func TestProperty_StructurePreferenceApplication(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("structure preferences are applied when confidence is above threshold", prop.ForAll(
		func(originalPrompt string, structurePreference string, structureConfidence float64) bool {
			// Skip empty prompts
			if originalPrompt == "" {
				return true
			}

			shaper := NewPromptShaper()
			profile := models.CognitiveProfile{
				UserID:              uuid.New(),
				LengthPreference:    models.LengthMedium,
				StructurePreference: structurePreference,
				LengthConfidence:    0.1, // Low length confidence to isolate structure testing
				StructureConfidence: structureConfidence,
				InteractionCount:    10,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}

			adaptedPrompt := shaper.ShapePrompt(originalPrompt, profile)

			// If confidence is above threshold, structure instruction should be applied
			if structureConfidence > shaper.GetConfidenceThreshold() {
				expectedInstruction := shaper.structureInstructions[structurePreference]
				return strings.Contains(adaptedPrompt, expectedInstruction)
			} else {
				// If confidence is below threshold, no structure instruction should be applied
				// The adapted prompt should be the same as original (no adaptations)
				return adaptedPrompt == originalPrompt
			}
		},
		genNonEmptyPrompt(),
		genValidStructurePreference(),
		genConfidenceScore(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Generators for property-based testing

// genNonEmptyPrompt generates non-empty prompt strings
func genNonEmptyPrompt() gopter.Gen {
	return gen.OneConstOf(
		"Explain quantum computing",
		"What is machine learning?",
		"Tell me about blockchain technology",
		"How does photosynthesis work?",
		"Describe the solar system",
		"What are the benefits of renewable energy?",
		"Explain artificial intelligence",
		"How do neural networks function?",
		"What is climate change?",
		"Describe the process of evolution",
		"How does the internet work?",
		"What is cryptocurrency?",
		"Explain genetic engineering",
		"How do vaccines work?",
		"What is quantum mechanics?",
		"Describe the human brain",
		"How does GPS work?",
		"What is nanotechnology?",
		"Explain cloud computing",
		"How do computers process information?",
	)
}

// genCognitiveProfile generates random cognitive profiles
func genCognitiveProfile() gopter.Gen {
	return gopter.CombineGens(
		gen.Const(uuid.New()),
		genValidLengthPreference(),
		genValidStructurePreference(),
		genConfidenceScore(),
		genConfidenceScore(),
		gen.IntRange(0, 100),
		gen.Const(time.Now()),
		gen.Const(time.Now()),
	).Map(func(values []interface{}) models.CognitiveProfile {
		return models.CognitiveProfile{
			UserID:              values[0].(uuid.UUID),
			LengthPreference:    values[1].(string),
			StructurePreference: values[2].(string),
			LengthConfidence:    values[3].(float64),
			StructureConfidence: values[4].(float64),
			InteractionCount:    values[5].(int),
			LastUpdated:         values[6].(time.Time),
			CreatedAt:           values[7].(time.Time),
		}
	})
}

// genValidLengthPreference generates valid length preferences
func genValidLengthPreference() gopter.Gen {
	return gen.OneConstOf(
		models.LengthShort,
		models.LengthMedium,
		models.LengthLong,
	)
}

// genValidStructurePreference generates valid structure preferences
func genValidStructurePreference() gopter.Gen {
	return gen.OneConstOf(
		models.StructureBullets,
		models.StructureProse,
		models.StructureMixed,
	)
}

// genConfidenceScore generates confidence scores (0.0 to 1.0)
func genConfidenceScore() gopter.Gen {
	return gen.Float64Range(0.0, 1.0)
}