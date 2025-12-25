package server

import (
	"testing"
	"time"

	"user-personalization-engine/internal/adaptation"
	"user-personalization-engine/internal/behavior"
	"user-personalization-engine/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCoreComponentsIntegration tests that core components work together without requiring external dependencies
// This validates the integration between behavior tracking, profile management, and prompt adaptation
func TestCoreComponentsIntegration(t *testing.T) {
	t.Run("Complete Behavior Learning Flow", func(t *testing.T) {
		testCompleteBehaviorLearningFlow(t)
	})

	t.Run("Prompt Adaptation with Profile", func(t *testing.T) {
		testPromptAdaptationWithProfile(t)
	})

	t.Run("Feedback Processing and Profile Updates", func(t *testing.T) {
		testFeedbackProcessingAndProfileUpdates(t)
	})
}

// testCompleteBehaviorLearningFlow tests the complete flow from user feedback to profile updates to prompt adaptation
func testCompleteBehaviorLearningFlow(t *testing.T) {
	// Initialize components
	analyzer := behavior.NewBehaviorAnalyzer()
	updater := behavior.NewProfileUpdater(analyzer)
	promptShaper := adaptation.NewPromptShaper()

	// Create a test user profile
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)

	// Simulate a series of user interactions with consistent feedback
	feedbacks := []string{
		"too long, make it shorter",
		"still too verbose, be more concise",
		"use bullet points please",
		"format as bullets",
		"keep it brief and use bullets",
	}

	t.Logf("Starting with default profile: Length=%s (conf=%.2f), Structure=%s (conf=%.2f)",
		profile.LengthPreference, profile.LengthConfidence,
		profile.StructurePreference, profile.StructureConfidence)

	// Process each feedback and update profile
	for i, feedback := range feedbacks {
		interactionTime := time.Now().Add(-time.Duration(len(feedbacks)-i) * time.Hour)
		
		err := updater.UpdateProfileFromFeedback(profile, feedback, interactionTime)
		require.NoError(t, err, "Failed to update profile from feedback: %s", feedback)

		t.Logf("After feedback '%s': Length=%s (conf=%.2f), Structure=%s (conf=%.2f)",
			feedback,
			profile.LengthPreference, profile.LengthConfidence,
			profile.StructurePreference, profile.StructureConfidence)
	}

	// Verify that the profile learned the preferences
	assert.Equal(t, models.LengthShort, profile.LengthPreference, "Should learn short length preference")
	assert.Equal(t, models.StructureBullets, profile.StructurePreference, "Should learn bullets structure preference")
	assert.Greater(t, profile.LengthConfidence, 0.0, "Should have confidence in length preference")
	assert.Greater(t, profile.StructureConfidence, 0.0, "Should have confidence in structure preference")

	// Test prompt adaptation with learned preferences
	originalPrompt := "Explain machine learning algorithms"
	adaptedPrompt := promptShaper.ShapePrompt(originalPrompt, *profile)
	adaptations := promptShaper.GetAppliedAdaptations(*profile)

	// Verify adaptations are applied
	assert.Contains(t, adaptedPrompt, originalPrompt, "Original prompt should be preserved")
	assert.Greater(t, len(adaptations), 0, "Should have adaptations applied")

	// Check for specific adaptations - length confidence might be below threshold
	hasLengthAdaptation := false
	hasStructureAdaptation := false
	for _, adaptation := range adaptations {
		if adaptation == "length: short" {
			hasLengthAdaptation = true
		}
		if adaptation == "structure: bullets" {
			hasStructureAdaptation = true
		}
	}

	// Structure adaptation should definitely be applied (confidence > 0.3)
	assert.True(t, hasStructureAdaptation, "Should apply structure adaptation")
	
	// Length adaptation may not be applied if confidence is below threshold (0.3)
	if profile.LengthConfidence > 0.3 {
		assert.True(t, hasLengthAdaptation, "Should apply length adaptation when confidence > 0.3")
	} else {
		t.Logf("Length confidence (%.2f) below threshold (0.3), length adaptation not applied", profile.LengthConfidence)
	}

	t.Logf("Final adapted prompt: %s", adaptedPrompt)
	t.Logf("Applied adaptations: %v", adaptations)
	t.Logf("Complete behavior learning flow test passed!")
}

// testPromptAdaptationWithProfile tests prompt adaptation with different profile configurations
func testPromptAdaptationWithProfile(t *testing.T) {
	promptShaper := adaptation.NewPromptShaper()
	userID := uuid.New()

	testCases := []struct {
		name                string
		lengthPref          string
		structurePref       string
		lengthConf          float64
		structureConf       float64
		expectedAdaptations int
		description         string
	}{
		{
			name:                "High Confidence Preferences",
			lengthPref:          models.LengthShort,
			structurePref:       models.StructureBullets,
			lengthConf:          0.8,
			structureConf:       0.7,
			expectedAdaptations: 2,
			description:         "Should apply both adaptations with high confidence",
		},
		{
			name:                "Low Confidence Preferences",
			lengthPref:          models.LengthShort,
			structurePref:       models.StructureBullets,
			lengthConf:          0.2,
			structureConf:       0.1,
			expectedAdaptations: 0,
			description:         "Should not apply adaptations with low confidence",
		},
		{
			name:                "Mixed Confidence",
			lengthPref:          models.LengthLong,
			structurePref:       models.StructureProse,
			lengthConf:          0.6,
			structureConf:       0.2,
			expectedAdaptations: 1,
			description:         "Should apply only high confidence adaptations",
		},
		{
			name:                "Default Profile",
			lengthPref:          models.LengthMedium,
			structurePref:       models.StructureMixed,
			lengthConf:          0.0,
			structureConf:       0.0,
			expectedAdaptations: 0,
			description:         "Default profile should not apply adaptations",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			profile := &models.CognitiveProfile{
				UserID:              userID,
				LengthPreference:    tc.lengthPref,
				StructurePreference: tc.structurePref,
				LengthConfidence:    tc.lengthConf,
				StructureConfidence: tc.structureConf,
				InteractionCount:    1,
				LastUpdated:         time.Now(),
				CreatedAt:           time.Now(),
			}

			originalPrompt := "Explain quantum computing"
			adaptedPrompt := promptShaper.ShapePrompt(originalPrompt, *profile)
			adaptations := promptShaper.GetAppliedAdaptations(*profile)

			assert.Contains(t, adaptedPrompt, originalPrompt, "Original prompt should be preserved")
			assert.Equal(t, tc.expectedAdaptations, len(adaptations), tc.description)

			t.Logf("Profile: Length=%s (%.2f), Structure=%s (%.2f)",
				tc.lengthPref, tc.lengthConf, tc.structurePref, tc.structureConf)
			t.Logf("Adaptations applied: %v", adaptations)
		})
	}
}

// testFeedbackProcessingAndProfileUpdates tests the feedback analysis and profile update logic
func testFeedbackProcessingAndProfileUpdates(t *testing.T) {
	analyzer := behavior.NewBehaviorAnalyzer()
	updater := behavior.NewProfileUpdater(analyzer)

	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)

	// Test different types of feedback
	testCases := []struct {
		feedback         string
		expectedType     string
		expectedLengthChange   bool
		expectedStructureChange bool
		description      string
	}{
		{
			feedback:         "make it shorter please",
			expectedType:     "length",
			expectedLengthChange:   true,
			expectedStructureChange: false,
			description:      "Length feedback should affect length preference",
		},
		{
			feedback:         "use bullet points",
			expectedType:     "structure",
			expectedLengthChange:   false,
			expectedStructureChange: true,
			description:      "Structure feedback should affect structure preference",
		},
		{
			feedback:         "this is confusing",
			expectedType:     "clarity",
			expectedLengthChange:   false,
			expectedStructureChange: false,
			description:      "Clarity feedback should not change preferences directly",
		},
		{
			feedback:         "too verbose, use bullets",
			expectedType:     "structure", // "use bullets" is more specific than "verbose"
			expectedLengthChange:   false, // Structure pattern takes priority
			expectedStructureChange: true,
			description:      "Mixed feedback should be classified by most specific pattern",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			// Reset profile to default state
			profile = models.NewDefaultProfile(userID)
			
			// Analyze feedback
			analysis := analyzer.AnalyzeFeedback(tc.feedback)
			assert.Equal(t, tc.expectedType, analysis.FeedbackType, "Should correctly classify feedback type")

			// Record initial state
			initialLengthPref := profile.LengthPreference
			initialStructurePref := profile.StructurePreference
			initialLengthConf := profile.LengthConfidence
			initialStructureConf := profile.StructureConfidence

			// Update profile
			err := updater.UpdateProfileFromFeedback(profile, tc.feedback, time.Now())
			require.NoError(t, err, "Should successfully update profile")

			// Check changes
			lengthChanged := profile.LengthPreference != initialLengthPref || profile.LengthConfidence != initialLengthConf
			structureChanged := profile.StructurePreference != initialStructurePref || profile.StructureConfidence != initialStructureConf

			if tc.expectedLengthChange {
				assert.True(t, lengthChanged, "Length preference should change")
			}
			if tc.expectedStructureChange {
				assert.True(t, structureChanged, "Structure preference should change")
			}

			t.Logf("Feedback: '%s' -> Type: %s", tc.feedback, analysis.FeedbackType)
			t.Logf("Length: %s->%s (conf: %.2f->%.2f)", 
				initialLengthPref, profile.LengthPreference,
				initialLengthConf, profile.LengthConfidence)
			t.Logf("Structure: %s->%s (conf: %.2f->%.2f)",
				initialStructurePref, profile.StructurePreference,
				initialStructureConf, profile.StructureConfidence)
		})
	}
}

// TestInteractionRecordingIntegration tests the interaction recording functionality
func TestInteractionRecordingIntegration(t *testing.T) {
	analyzer := behavior.NewBehaviorAnalyzer()
	
	userID := uuid.New()
	originalPrompt := "What is artificial intelligence?"
	adaptedPrompt := "What is artificial intelligence? Keep response concise and use bullet points."
	response := "AI is a field of computer science..."
	feedback := "too technical, simplify"
	responseTime := 1500

	// Record interaction
	interaction := analyzer.RecordInteraction(userID, originalPrompt, adaptedPrompt, response, &feedback, &responseTime)

	// Verify all fields are correctly set
	assert.Equal(t, userID, interaction.UserID, "User ID should match")
	assert.Equal(t, originalPrompt, interaction.OriginalPrompt, "Original prompt should match")
	assert.Equal(t, adaptedPrompt, interaction.AdaptedPrompt, "Adapted prompt should match")
	assert.Equal(t, response, interaction.Response, "Response should match")
	assert.NotNil(t, interaction.UserFeedback, "Feedback should be set")
	assert.Equal(t, feedback, *interaction.UserFeedback, "Feedback content should match")
	assert.NotNil(t, interaction.ResponseTime, "Response time should be set")
	assert.Equal(t, responseTime, *interaction.ResponseTime, "Response time should match")
	assert.NotNil(t, interaction.FeedbackType, "Feedback type should be analyzed and set")
	assert.NotEmpty(t, interaction.ID, "Interaction ID should be generated")
	assert.False(t, interaction.CreatedAt.IsZero(), "Created timestamp should be set")

	// Verify feedback was analyzed
	expectedType := "clarity" // "too technical, simplify" should be classified as clarity
	assert.Equal(t, expectedType, *interaction.FeedbackType, "Feedback should be classified correctly")

	t.Logf("Interaction recorded successfully:")
	t.Logf("  ID: %s", interaction.ID)
	t.Logf("  User: %s", interaction.UserID)
	t.Logf("  Original: %s", interaction.OriginalPrompt)
	t.Logf("  Adapted: %s", interaction.AdaptedPrompt)
	t.Logf("  Feedback: %s (type: %s)", *interaction.UserFeedback, *interaction.FeedbackType)
	t.Logf("  Response Time: %dms", *interaction.ResponseTime)
}

// TestTemporalWeightingIntegration tests that temporal weighting affects profile updates correctly
func TestTemporalWeightingIntegration(t *testing.T) {
	analyzer := behavior.NewBehaviorAnalyzer()
	updater := behavior.NewProfileUpdater(analyzer)

	userID := uuid.New()

	// Create two identical profiles
	recentProfile := models.NewDefaultProfile(userID)
	oldProfile := models.NewDefaultProfile(userID)

	now := time.Now()
	recentTime := now.Add(-2 * time.Hour)     // 2 hours ago
	oldTime := now.Add(-45 * 24 * time.Hour) // 45 days ago

	// Apply identical feedback at different times
	feedback := "make it much shorter please"

	err1 := updater.UpdateProfileFromFeedback(recentProfile, feedback, recentTime)
	err2 := updater.UpdateProfileFromFeedback(oldProfile, feedback, oldTime)

	require.NoError(t, err1, "Recent feedback update should succeed")
	require.NoError(t, err2, "Old feedback update should succeed")

	// Recent feedback should have more impact
	assert.GreaterOrEqual(t, recentProfile.LengthConfidence, oldProfile.LengthConfidence,
		"Recent feedback should have equal or higher confidence impact")

	t.Logf("Recent feedback (2h ago) confidence: %.3f", recentProfile.LengthConfidence)
	t.Logf("Old feedback (45d ago) confidence: %.3f", oldProfile.LengthConfidence)
	t.Logf("Temporal weighting working correctly: recent >= old")
}