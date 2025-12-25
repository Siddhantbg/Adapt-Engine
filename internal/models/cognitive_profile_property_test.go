package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: user-personalization-engine, Property 4: Default Profile Creation
// For any new user ID, creating a cognitive profile should result in the same default neutral state 
// with medium length preference, mixed structure preference, and zero confidence scores.
// Validates: Requirements 2.1
func TestProperty_DefaultProfileCreation(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("default profile creation consistency", prop.ForAll(
		func(userID1, userID2 uuid.UUID) bool {
			// Create two profiles with different user IDs
			profile1 := NewDefaultProfile(userID1)
			profile2 := NewDefaultProfile(userID2)

			// Both profiles should have identical default values except for UserID
			return profile1.LengthPreference == profile2.LengthPreference &&
				profile1.StructurePreference == profile2.StructurePreference &&
				profile1.LengthConfidence == profile2.LengthConfidence &&
				profile1.StructureConfidence == profile2.StructureConfidence &&
				profile1.InteractionCount == profile2.InteractionCount &&
				// Verify the expected default values
				profile1.LengthPreference == LengthMedium &&
				profile1.StructurePreference == StructureMixed &&
				profile1.LengthConfidence == 0.0 &&
				profile1.StructureConfidence == 0.0 &&
				profile1.InteractionCount == 0 &&
				// UserIDs should be different but both profiles should be valid
				profile1.UserID == userID1 &&
				profile2.UserID == userID2
		},
		genUUID(),
		genUUID(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 7: Profile Data Integrity
// For any cognitive profile, the length preference should be one of {"short", "medium", "long"} 
// and structure preference should be one of {"bullets", "prose", "mixed"}.
// Validates: Requirements 2.4, 2.5
func TestProperty_ProfileDataIntegrity(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("valid preferences pass validation", prop.ForAll(
		func(userID uuid.UUID, lengthPref, structurePref string, lengthConf, structureConf float64, interactionCount int) bool {
			profile := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    lengthPref,
				StructurePreference: structurePref,
				LengthConfidence:    lengthConf,
				StructureConfidence: structureConf,
				InteractionCount:    interactionCount,
			}

			// If all values are valid, validation should pass
			if IsValidLengthPreference(lengthPref) &&
				IsValidStructurePreference(structurePref) &&
				lengthConf >= 0.0 && lengthConf <= 1.0 &&
				structureConf >= 0.0 && structureConf <= 1.0 &&
				interactionCount >= 0 {
				return profile.Validate() == nil
			}

			// If any value is invalid, validation should fail
			return profile.Validate() != nil
		},
		genUUID(),
		genLengthPreference(),
		genStructurePreference(),
		genConfidenceScore(),
		genConfidenceScore(),
		genInteractionCount(),
	))

	properties.Property("invalid length preferences fail validation", prop.ForAll(
		func(userID uuid.UUID, invalidLengthPref string) bool {
			profile := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    invalidLengthPref,
				StructurePreference: StructureMixed, // Valid
				LengthConfidence:    0.5,            // Valid
				StructureConfidence: 0.5,            // Valid
				InteractionCount:    1,              // Valid
			}

			// Should fail validation due to invalid length preference
			return profile.Validate() != nil
		},
		genUUID(),
		genInvalidLengthPreference(),
	))

	properties.Property("invalid structure preferences fail validation", prop.ForAll(
		func(userID uuid.UUID, invalidStructurePref string) bool {
			profile := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    LengthMedium, // Valid
				StructurePreference: invalidStructurePref,
				LengthConfidence:    0.5, // Valid
				StructureConfidence: 0.5, // Valid
				InteractionCount:    1,   // Valid
			}

			// Should fail validation due to invalid structure preference
			return profile.Validate() != nil
		},
		genUUID(),
		genInvalidStructurePreference(),
	))

	properties.Property("invalid confidence scores fail validation", prop.ForAll(
		func(userID uuid.UUID, invalidConf float64) bool {
			// Test invalid length confidence
			profile1 := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    LengthMedium,   // Valid
				StructurePreference: StructureMixed, // Valid
				LengthConfidence:    invalidConf,
				StructureConfidence: 0.5, // Valid
				InteractionCount:    1,   // Valid
			}

			// Test invalid structure confidence
			profile2 := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    LengthMedium,   // Valid
				StructurePreference: StructureMixed, // Valid
				LengthConfidence:    0.5,            // Valid
				StructureConfidence: invalidConf,
				InteractionCount:    1, // Valid
			}

			// Both should fail validation due to invalid confidence scores
			return profile1.Validate() != nil && profile2.Validate() != nil
		},
		genUUID(),
		genInvalidConfidenceScore(),
	))

	properties.Property("negative interaction count fails validation", prop.ForAll(
		func(userID uuid.UUID, negativeCount int) bool {
			profile := &CognitiveProfile{
				UserID:              userID,
				LengthPreference:    LengthMedium,   // Valid
				StructurePreference: StructureMixed, // Valid
				LengthConfidence:    0.5,            // Valid
				StructureConfidence: 0.5,            // Valid
				InteractionCount:    negativeCount,
			}

			// Should fail validation due to negative interaction count
			return profile.Validate() != nil
		},
		genUUID(),
		gen.IntRange(-1000, -1), // Generate negative integers
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Generator functions for property-based testing

// genUUID generates random UUIDs
func genUUID() gopter.Gen {
	return gen.Const(uuid.New()).Map(func(interface{}) uuid.UUID {
		return uuid.New()
	})
}

// genLengthPreference generates valid and invalid length preferences
func genLengthPreference() gopter.Gen {
	return gen.OneConstOf(
		LengthShort,
		LengthMedium,
		LengthLong,
		"", // Invalid
		"invalid", // Invalid
		"SHORT", // Invalid
		"Medium", // Invalid
		"extra-long", // Invalid
	)
}

// genStructurePreference generates valid and invalid structure preferences
func genStructurePreference() gopter.Gen {
	return gen.OneConstOf(
		StructureBullets,
		StructureProse,
		StructureMixed,
		"", // Invalid
		"invalid", // Invalid
		"BULLETS", // Invalid
		"Prose", // Invalid
		"numbered", // Invalid
	)
}

// genInvalidLengthPreference generates only invalid length preferences
func genInvalidLengthPreference() gopter.Gen {
	return gen.OneConstOf(
		"",
		"invalid",
		"SHORT",
		"Medium",
		"extra-long",
		"brief",
		"detailed",
		"tiny",
		"huge",
	)
}

// genInvalidStructurePreference generates only invalid structure preferences
func genInvalidStructurePreference() gopter.Gen {
	return gen.OneConstOf(
		"",
		"invalid",
		"BULLETS",
		"Prose",
		"numbered",
		"list",
		"table",
		"outline",
	)
}

// genConfidenceScore generates valid confidence scores (0.0 to 1.0) and some invalid ones
func genConfidenceScore() gopter.Gen {
	return gen.OneGenOf(
		gen.Float64Range(0.0, 1.0), // Valid range
		gen.Float64Range(-10.0, -0.1), // Invalid negative
		gen.Float64Range(1.1, 10.0),  // Invalid > 1.0
	)
}

// genInvalidConfidenceScore generates only invalid confidence scores
func genInvalidConfidenceScore() gopter.Gen {
	return gen.OneGenOf(
		gen.Float64Range(-10.0, -0.1), // Negative values
		gen.Float64Range(1.1, 10.0),  // Values > 1.0
	)
}

// genInteractionCount generates valid and invalid interaction counts
func genInteractionCount() gopter.Gen {
	return gen.OneGenOf(
		gen.IntRange(0, 1000),     // Valid range
		gen.IntRange(-1000, -1),   // Invalid negative
	)
}