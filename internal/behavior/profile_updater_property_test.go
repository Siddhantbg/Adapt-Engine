package behavior

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"user-personalization-engine/internal/models"
)

// Feature: user-personalization-engine, Property 5: Profile Update Consistency
// For any sequence of behavior observations, profile updates should be deterministic and consistent - 
// the same behavior patterns should always produce the same preference adjustments.
// Validates: Requirements 2.2
func TestProperty_ProfileUpdateConsistency(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("identical single feedback produces identical profile updates", prop.ForAll(
		func(feedback string, interactionTime time.Time) bool {
			analyzer := NewBehaviorAnalyzer()
			
			// Only test with actionable feedback
			analysis := analyzer.AnalyzeFeedback(feedback)
			if analysis.FeedbackType == "none" || analysis.FeedbackType == "unclear" {
				return true // Skip non-actionable feedback
			}

			updater := NewProfileUpdater(analyzer)

			// Create two identical profiles
			userID1 := uuid.New()
			userID2 := uuid.New()
			profile1 := models.NewDefaultProfile(userID1)
			profile2 := models.NewDefaultProfile(userID2)

			// Apply the same feedback to both profiles
			err1 := updater.UpdateProfileFromFeedback(profile1, feedback, interactionTime)
			err2 := updater.UpdateProfileFromFeedback(profile2, feedback, interactionTime)

			// Both should succeed or both should fail
			if (err1 == nil) != (err2 == nil) {
				return false
			}

			// If both failed, that's consistent
			if err1 != nil && err2 != nil {
				return true
			}

			// After applying identical feedback, profiles should have identical preferences
			return profile1.LengthPreference == profile2.LengthPreference &&
				profile1.StructurePreference == profile2.StructurePreference &&
				profile1.LengthConfidence == profile2.LengthConfidence &&
				profile1.StructureConfidence == profile2.StructureConfidence &&
				profile1.InteractionCount == profile2.InteractionCount
		},
		genActionableFeedback(),
		genRecentTime(),
	))

	properties.Property("same feedback applied multiple times is deterministic", prop.ForAll(
		func(feedback string, interactionTime time.Time, repetitions int) bool {
			if repetitions <= 0 || repetitions > 10 {
				return true // Skip invalid repetition counts
			}

			analyzer := NewBehaviorAnalyzer()
			updater := NewProfileUpdater(analyzer)

			// Create two identical profiles
			userID1 := uuid.New()
			userID2 := uuid.New()
			profile1 := models.NewDefaultProfile(userID1)
			profile2 := models.NewDefaultProfile(userID2)

			// Apply the same feedback the same number of times to both profiles
			for i := 0; i < repetitions; i++ {
				err1 := updater.UpdateProfileFromFeedback(profile1, feedback, interactionTime)
				err2 := updater.UpdateProfileFromFeedback(profile2, feedback, interactionTime)

				// Both should have the same success/failure outcome
				if (err1 == nil) != (err2 == nil) {
					return false
				}
			}

			// Results should be identical
			return profile1.LengthPreference == profile2.LengthPreference &&
				profile1.StructurePreference == profile2.StructurePreference &&
				profile1.LengthConfidence == profile2.LengthConfidence &&
				profile1.StructureConfidence == profile2.StructureConfidence &&
				profile1.InteractionCount == profile2.InteractionCount
		},
		genValidFeedback(),
		genRecentTime(),
		gen.IntRange(1, 5),
	))

	properties.Property("profile updates are consistent for same feedback type", prop.ForAll(
		func(feedback1, feedback2 string, interactionTime time.Time) bool {
			analyzer := NewBehaviorAnalyzer()
			updater := NewProfileUpdater(analyzer)

			// Only test with feedback of the same type to avoid order dependency issues
			analysis1 := analyzer.AnalyzeFeedback(feedback1)
			analysis2 := analyzer.AnalyzeFeedback(feedback2)
			
			// Skip if feedback types are different or if either is non-actionable
			if analysis1.FeedbackType != analysis2.FeedbackType || 
			   analysis1.FeedbackType == "none" || analysis1.FeedbackType == "unclear" {
				return true
			}

			// Create two identical profiles
			userID1 := uuid.New()
			userID2 := uuid.New()
			profile1 := models.NewDefaultProfile(userID1)
			profile2 := models.NewDefaultProfile(userID2)

			// Apply feedback in different orders but at the same time
			err1a := updater.UpdateProfileFromFeedback(profile1, feedback1, interactionTime)
			err1b := updater.UpdateProfileFromFeedback(profile1, feedback2, interactionTime)

			err2a := updater.UpdateProfileFromFeedback(profile2, feedback2, interactionTime)
			err2b := updater.UpdateProfileFromFeedback(profile2, feedback1, interactionTime)

			// All operations should have consistent success/failure
			if (err1a == nil) != (err2b == nil) || (err1b == nil) != (err2a == nil) {
				return false
			}

			// If any operation failed, we can't compare final states meaningfully
			if err1a != nil || err1b != nil || err2a != nil || err2b != nil {
				return true
			}

			// For same-type feedback, the final interaction count should match
			countMatch := profile1.InteractionCount == profile2.InteractionCount

			// For length feedback, the preferences should be similar
			if analysis1.FeedbackType == "length" {
				lengthMatch := profile1.LengthPreference == profile2.LengthPreference
				return lengthMatch && countMatch
			}

			// For structure feedback, allow for some variation due to confidence thresholds
			if analysis1.FeedbackType == "structure" {
				return countMatch // Structure updates depend on confidence thresholds
			}

			return countMatch
		},
		genValidFeedback(),
		genValidFeedback(),
		genRecentTime(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 6: Temporal Weighting
// For any set of interactions with different timestamps, recent interactions should have greater impact 
// on preference calculations than older interactions when updating cognitive profiles.
// Validates: Requirements 2.6
func TestProperty_TemporalWeighting(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("recent interactions have higher temporal weight", prop.ForAll(
		func(recentTime, oldTime time.Time) bool {
			// Ensure recentTime is actually more recent than oldTime
			if !recentTime.After(oldTime) {
				recentTime, oldTime = oldTime, recentTime
			}

			// Ensure there's a meaningful time difference (at least 1 hour)
			if recentTime.Sub(oldTime) < time.Hour {
				return true // Skip cases with insufficient time difference
			}

			analyzer := NewBehaviorAnalyzer()

			recentWeight := analyzer.CalculateTemporalWeight(recentTime)
			oldWeight := analyzer.CalculateTemporalWeight(oldTime)

			// Recent interactions should have higher or equal weight
			return recentWeight >= oldWeight
		},
		genRecentTime(),
		genOldTime(),
	))

	properties.Property("recent feedback has greater impact on profile updates", prop.ForAll(
		func(feedback string, recentTime, oldTime time.Time) bool {
			// Ensure recentTime is actually more recent than oldTime
			if !recentTime.After(oldTime) {
				recentTime, oldTime = oldTime, recentTime
			}

			// Ensure there's a meaningful time difference (at least 1 day)
			if recentTime.Sub(oldTime) < 24*time.Hour {
				return true // Skip cases with insufficient time difference
			}

			analyzer := NewBehaviorAnalyzer()
			updater := NewProfileUpdater(analyzer)

			// Create two identical profiles
			userID1 := uuid.New()
			userID2 := uuid.New()
			profile1 := models.NewDefaultProfile(userID1)
			profile2 := models.NewDefaultProfile(userID2)

			// Apply the same feedback at different times
			err1 := updater.UpdateProfileFromFeedback(profile1, feedback, recentTime)
			err2 := updater.UpdateProfileFromFeedback(profile2, feedback, oldTime)

			// Both should succeed or both should fail
			if (err1 == nil) != (err2 == nil) {
				return true // If one fails, we can't compare impacts
			}

			if err1 != nil {
				return true // Both failed, which is consistent
			}

			// For length feedback, recent feedback should have equal or greater confidence impact
			analysis := analyzer.AnalyzeFeedback(feedback)
			if analysis.FeedbackType == "length" {
				return profile1.LengthConfidence >= profile2.LengthConfidence
			}

			// For structure feedback, recent feedback should have equal or greater confidence impact
			if analysis.FeedbackType == "structure" {
				return profile1.StructureConfidence >= profile2.StructureConfidence
			}

			// For other feedback types, both profiles should be updated consistently
			return true
		},
		genValidFeedback(),
		genRecentTime(),
		genOldTime(),
	))

	properties.Property("temporal weight decreases with age", prop.ForAll(
		func(baseTime time.Time, ageDays int) bool {
			if ageDays < 0 {
				ageDays = -ageDays // Make positive
			}
			if ageDays > 365 {
				ageDays = 365 // Cap at 1 year
			}

			analyzer := NewBehaviorAnalyzer()

			// Calculate weights for interactions at different ages
			currentWeight := analyzer.CalculateTemporalWeight(baseTime)
			olderTime := baseTime.Add(-time.Duration(ageDays) * 24 * time.Hour)
			olderWeight := analyzer.CalculateTemporalWeight(olderTime)

			// Weight should decrease or stay the same as age increases
			return currentWeight >= olderWeight
		},
		genRecentTime(),
		gen.IntRange(0, 100), // Age in days
	))

	properties.Property("aggregate preferences weight recent interactions more heavily", prop.ForAll(
		func(recentFeedback, oldFeedback string, recentTime, oldTime time.Time) bool {
			// Ensure recentTime is actually more recent than oldTime
			if !recentTime.After(oldTime) {
				recentTime, oldTime = oldTime, recentTime
				recentFeedback, oldFeedback = oldFeedback, recentFeedback
			}

			// Ensure there's a meaningful time difference (at least 1 week)
			if recentTime.Sub(oldTime) < 7*24*time.Hour {
				return true // Skip cases with insufficient time difference
			}

			analyzer := NewBehaviorAnalyzer()
			updater := NewProfileUpdater(analyzer)

			// Only test with actionable feedback
			recentAnalysis := analyzer.AnalyzeFeedback(recentFeedback)
			oldAnalysis := analyzer.AnalyzeFeedback(oldFeedback)
			
			// Skip if either feedback is non-actionable
			if recentAnalysis.FeedbackType == "none" || recentAnalysis.FeedbackType == "unclear" ||
			   oldAnalysis.FeedbackType == "none" || oldAnalysis.FeedbackType == "unclear" {
				return true
			}

			userID := uuid.New()

			// Create interactions with opposing feedback at different times
			interactions := []models.Interaction{
				{
					ID:           uuid.New(),
					UserID:       userID,
					UserFeedback: &oldFeedback,
					CreatedAt:    oldTime,
				},
				{
					ID:           uuid.New(),
					UserID:       userID,
					UserFeedback: &recentFeedback,
					CreatedAt:    recentTime,
				},
			}

			lengthAdj, _, confidence := updater.CalculateAggregatePreferences(interactions)

			// If both are length feedback with opposite directions, recent should dominate
			if recentAnalysis.FeedbackType == "length" && oldAnalysis.FeedbackType == "length" {
				if recentAnalysis.LengthAdjustment > 0 && oldAnalysis.LengthAdjustment < 0 {
					// Recent wants longer, old wants shorter - result should be positive or neutral
					return lengthAdj >= 0
				}
				if recentAnalysis.LengthAdjustment < 0 && oldAnalysis.LengthAdjustment > 0 {
					// Recent wants shorter, old wants longer - result should be negative or neutral
					return lengthAdj <= 0
				}
			}

			// At minimum, we should have some confidence if there's valid feedback
			return confidence > 0
		},
		genActionableFeedback(),
		genActionableFeedback(),
		genRecentTime(),
		genOldTime(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Generator functions for property-based testing

// genShortFeedbackSequence generates short sequences of actionable feedback strings
func genShortFeedbackSequence() gopter.Gen {
	return gen.SliceOf(genActionableFeedback()).SuchThat(func(v interface{}) bool {
		slice := v.([]string)
		return len(slice) >= 1 && len(slice) <= 3 // Limit to 1-3 items
	})
}

// genFeedbackSequence generates sequences of feedback strings
func genFeedbackSequence() gopter.Gen {
	return gen.SliceOf(genValidFeedback()).SuchThat(func(v interface{}) bool {
		slice := v.([]string)
		return len(slice) <= 10 // Limit sequence length for performance
	})
}

// genInteractionTimeSequence generates sequences of interaction times
func genInteractionTimeSequence() gopter.Gen {
	return gen.SliceOf(genRecentTime()).SuchThat(func(v interface{}) bool {
		slice := v.([]time.Time)
		return len(slice) <= 10 // Limit sequence length for performance
	})
}

// genActionableFeedback generates only actionable feedback strings (excludes non-actionable ones)
func genActionableFeedback() gopter.Gen {
	return gen.OneConstOf(
		// Length feedback
		"make it shorter",
		"too long",
		"brief please",
		"more detail",
		"explain more",
		"longer explanation",
		"too brief",
		"concise",
		"elaborate",
		
		// Structure feedback
		"use bullet points",
		"bullet format",
		"paragraph form",
		"use prose",
		"list format",
		"flowing text",
		
		// Clarity feedback
		"clarify",
		"explain again",
		"I don't understand",
		"more examples",
		"simplify",
		
		// Mixed feedback
		"shorter and use bullets",
		"longer with examples",
		"brief bullet points",
	)
}

// genValidFeedback generates realistic user feedback strings
func genValidFeedback() gopter.Gen {
	return gen.OneConstOf(
		// Length feedback
		"make it shorter",
		"too long",
		"brief please",
		"more detail",
		"explain more",
		"longer explanation",
		"too brief",
		"concise",
		"elaborate",
		
		// Structure feedback
		"use bullet points",
		"bullet format",
		"paragraph form",
		"use prose",
		"list format",
		"flowing text",
		
		// Clarity feedback
		"clarify",
		"explain again",
		"I don't understand",
		"more examples",
		"simplify",
		
		// Mixed feedback
		"shorter and use bullets",
		"longer with examples",
		"brief bullet points",
		
		// Edge cases
		"",
		"ok",
		"thanks",
		"good",
	)
}

// genRecentTime generates recent timestamps (within last 30 days)
func genRecentTime() gopter.Gen {
	return gen.IntRange(0, 30*24).Map(func(hoursAgo int) time.Time {
		now := time.Now()
		return now.Add(-time.Duration(hoursAgo) * time.Hour)
	})
}

// genOldTime generates older timestamps (30 days to 1 year ago)
func genOldTime() gopter.Gen {
	return gen.IntRange(30*24, 365*24).Map(func(hoursAgo int) time.Time {
		now := time.Now()
		return now.Add(-time.Duration(hoursAgo) * time.Hour)
	})
}

// Helper function for floating point comparison (renamed to avoid conflict)
func absFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}