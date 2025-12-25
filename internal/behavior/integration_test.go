package behavior

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

// TestBehaviorTrackingIntegration tests the complete behavior tracking workflow
// This validates the integration between analyzer, profile updater, and service components
func TestBehaviorTrackingIntegration(t *testing.T) {
	// Create analyzer and updater
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	// Create a test user profile
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Simulate a series of user interactions with feedback
	interactions := []struct {
		feedback string
		expected string // expected preference change
	}{
		{"too long", "shorter"},
		{"make it brief", "shorter"},
		{"use bullet points", "bullets"},
		{"more concise please", "shorter"},
	}
	
	// Process each interaction
	for i, interaction := range interactions {
		// Simulate temporal spacing
		interactionTime := time.Now().Add(-time.Duration(len(interactions)-i) * time.Hour)
		
		// Update profile from feedback
		err := updater.UpdateProfileFromFeedback(profile, interaction.feedback, interactionTime)
		if err != nil {
			t.Fatalf("Failed to update profile from feedback '%s': %v", interaction.feedback, err)
		}
		
		t.Logf("After feedback '%s': Length=%s (conf=%.2f), Structure=%s (conf=%.2f)", 
			interaction.feedback, 
			profile.LengthPreference, profile.LengthConfidence,
			profile.StructurePreference, profile.StructureConfidence)
	}
	
	// Verify final state
	if profile.LengthPreference != models.LengthShort {
		t.Errorf("Expected short length preference after consistent 'shorter' feedback, got %s", profile.LengthPreference)
	}
	
	if profile.StructurePreference != models.StructureBullets {
		t.Errorf("Expected bullets structure preference after bullet feedback, got %s", profile.StructurePreference)
	}
	
	if profile.LengthConfidence <= 0 {
		t.Errorf("Expected positive length confidence, got %f", profile.LengthConfidence)
	}
	
	if profile.StructureConfidence <= 0 {
		t.Errorf("Expected positive structure confidence, got %f", profile.StructureConfidence)
	}
	
	if profile.InteractionCount != len(interactions) {
		t.Errorf("Expected interaction count %d, got %d", len(interactions), profile.InteractionCount)
	}
}

// TestFeedbackAnalysisAccuracy tests the accuracy of feedback pattern recognition
func TestFeedbackAnalysisAccuracy(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	testCases := []struct {
		feedback     string
		expectedType string
		description  string
	}{
		{"Can you make this shorter?", "length", "polite length request"},
		{"Too verbose, please be more concise", "length", "verbose feedback"},
		{"I need more details on this topic", "length", "detail request"},
		{"Please format this as bullet points", "structure", "structure request"},
		{"I prefer paragraph format", "structure", "prose preference"},
		{"This is confusing, can you clarify?", "clarity", "clarity request"},
		{"I don't understand this explanation", "clarity", "understanding issue"},
		{"Great response, thanks!", "unclear", "positive feedback"},
		{"", "none", "empty feedback"},
	}
	
	for _, tc := range testCases {
		analysis := analyzer.AnalyzeFeedback(tc.feedback)
		if analysis.FeedbackType != tc.expectedType {
			t.Errorf("For feedback '%s' (%s): expected type '%s', got '%s'", 
				tc.feedback, tc.description, tc.expectedType, analysis.FeedbackType)
		}
		
		// Verify confidence scores are reasonable
		if tc.expectedType != "none" && tc.expectedType != "unclear" {
			if analysis.ConfidenceScore <= 0 {
				t.Errorf("Expected positive confidence for '%s', got %f", tc.feedback, analysis.ConfidenceScore)
			}
		}
	}
}

// TestTemporalWeightingEffect tests that temporal weighting affects profile updates correctly
func TestTemporalWeightingEffect(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	
	// Create two identical profiles
	recentProfile := models.NewDefaultProfile(userID)
	oldProfile := models.NewDefaultProfile(userID)
	
	now := time.Now()
	recentTime := now.Add(-2 * time.Hour)   // 2 hours ago
	oldTime := now.Add(-45 * 24 * time.Hour) // 45 days ago
	
	// Apply identical feedback at different times
	feedback := "make it much shorter please"
	
	err1 := updater.UpdateProfileFromFeedback(recentProfile, feedback, recentTime)
	err2 := updater.UpdateProfileFromFeedback(oldProfile, feedback, oldTime)
	
	if err1 != nil || err2 != nil {
		t.Fatalf("UpdateProfileFromFeedback failed: %v, %v", err1, err2)
	}
	
	// Recent feedback should have more impact
	if recentProfile.LengthConfidence < oldProfile.LengthConfidence {
		t.Errorf("Recent feedback should have higher confidence impact. Recent: %f, Old: %f", 
			recentProfile.LengthConfidence, oldProfile.LengthConfidence)
	}
	
	t.Logf("Recent feedback confidence: %f", recentProfile.LengthConfidence)
	t.Logf("Old feedback confidence: %f", oldProfile.LengthConfidence)
}

// TestInteractionRecording tests the interaction recording functionality
func TestInteractionRecording(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	userID := uuid.New()
	originalPrompt := "Explain machine learning"
	adaptedPrompt := "Explain machine learning. Keep it concise."
	response := "Machine learning is a subset of AI..."
	feedback := "too technical, simplify please"
	responseTime := 2500
	
	// Record interaction
	interaction := analyzer.RecordInteraction(userID, originalPrompt, adaptedPrompt, response, &feedback, &responseTime)
	
	// Verify all fields are set correctly
	if interaction.UserID != userID {
		t.Errorf("Expected userID %s, got %s", userID, interaction.UserID)
	}
	
	if interaction.OriginalPrompt != originalPrompt {
		t.Errorf("Expected original prompt '%s', got '%s'", originalPrompt, interaction.OriginalPrompt)
	}
	
	if interaction.AdaptedPrompt != adaptedPrompt {
		t.Errorf("Expected adapted prompt '%s', got '%s'", adaptedPrompt, interaction.AdaptedPrompt)
	}
	
	if interaction.Response != response {
		t.Errorf("Expected response '%s', got '%s'", response, interaction.Response)
	}
	
	if interaction.UserFeedback == nil || *interaction.UserFeedback != feedback {
		t.Errorf("Expected feedback '%s', got %v", feedback, interaction.UserFeedback)
	}
	
	if interaction.ResponseTime == nil || *interaction.ResponseTime != responseTime {
		t.Errorf("Expected response time %d, got %v", responseTime, interaction.ResponseTime)
	}
	
	// Verify feedback was analyzed and categorized
	if interaction.FeedbackType == nil {
		t.Error("Expected feedback type to be set")
	} else if *interaction.FeedbackType != "clarity" {
		t.Errorf("Expected feedback type 'clarity', got '%s'", *interaction.FeedbackType)
	}
	
	// Verify timestamp is recent
	if time.Since(interaction.CreatedAt) > time.Minute {
		t.Error("Interaction timestamp should be recent")
	}
}