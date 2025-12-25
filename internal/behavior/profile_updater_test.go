package behavior

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

func TestNewProfileUpdater(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	if updater == nil {
		t.Fatal("NewProfileUpdater returned nil")
	}
	
	if updater.analyzer != analyzer {
		t.Error("ProfileUpdater analyzer not set correctly")
	}
}

func TestUpdateProfileFromFeedback_LengthAdjustment(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Test shorter feedback (Requirements 2.2)
	err := updater.UpdateProfileFromFeedback(profile, "make it shorter", time.Now())
	if err != nil {
		t.Fatalf("UpdateProfileFromFeedback failed: %v", err)
	}
	
	// Should move towards short preference
	if profile.LengthPreference == models.LengthLong {
		t.Error("Profile should not prefer long after 'shorter' feedback")
	}
	
	if profile.InteractionCount != 1 {
		t.Errorf("Expected interaction count 1, got %d", profile.InteractionCount)
	}
}

func TestUpdateProfileFromFeedback_StructureAdjustment(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Test bullet point feedback (Requirements 2.2)
	err := updater.UpdateProfileFromFeedback(profile, "use bullet points", time.Now())
	if err != nil {
		t.Fatalf("UpdateProfileFromFeedback failed: %v", err)
	}
	
	if profile.StructurePreference != models.StructureBullets {
		t.Errorf("Expected bullets preference, got %s", profile.StructurePreference)
	}
	
	if profile.StructureConfidence <= 0 {
		t.Errorf("Expected positive structure confidence, got %f", profile.StructureConfidence)
	}
}

func TestUpdateProfileFromFeedback_TemporalWeighting(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile1 := models.NewDefaultProfile(userID)
	profile2 := models.NewDefaultProfile(userID)
	
	now := time.Now()
	recentTime := now.Add(-1 * time.Hour)
	oldTime := now.Add(-30 * 24 * time.Hour) // 30 days ago
	
	// Apply same feedback at different times (Requirements 2.6)
	err1 := updater.UpdateProfileFromFeedback(profile1, "make it shorter", recentTime)
	err2 := updater.UpdateProfileFromFeedback(profile2, "make it shorter", oldTime)
	
	if err1 != nil || err2 != nil {
		t.Fatalf("UpdateProfileFromFeedback failed: %v, %v", err1, err2)
	}
	
	// Recent feedback should have more impact (allow for small differences)
	if profile1.LengthConfidence < profile2.LengthConfidence {
		t.Errorf("Recent feedback should have higher confidence impact. Recent: %f, Old: %f", 
			profile1.LengthConfidence, profile2.LengthConfidence)
	}
}

func TestUpdateProfileFromInteractionHistory(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Create interaction history with consistent feedback (Requirements 2.3)
	interactions := []models.Interaction{
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("too long"),
			CreatedAt:    time.Now().Add(-3 * time.Hour),
		},
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("make it shorter"),
			CreatedAt:    time.Now().Add(-2 * time.Hour),
		},
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("brief please"),
			CreatedAt:    time.Now().Add(-1 * time.Hour),
		},
	}
	
	err := updater.UpdateProfileFromInteractionHistory(profile, interactions)
	if err != nil {
		t.Fatalf("UpdateProfileFromInteractionHistory failed: %v", err)
	}
	
	// Should strongly prefer short responses
	if profile.LengthPreference != models.LengthShort {
		t.Errorf("Expected short preference after consistent feedback, got %s", profile.LengthPreference)
	}
	
	if profile.LengthConfidence < 0.2 {
		t.Errorf("Expected reasonable confidence after consistent feedback, got %f", profile.LengthConfidence)
	}
}

func TestCalculateAggregatePreferences(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	now := time.Now()
	
	// Create interactions with mixed feedback (Requirements 2.6)
	interactions := []models.Interaction{
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("too long"),
			CreatedAt:    now.Add(-1 * time.Hour), // Recent
		},
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("use bullets"),
			CreatedAt:    now.Add(-2 * time.Hour),
		},
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("more detail"),
			CreatedAt:    now.Add(-30 * 24 * time.Hour), // Old
		},
	}
	
	lengthAdj, structurePref, confidence := updater.CalculateAggregatePreferences(interactions)
	
	// Recent "too long" should outweigh old "more detail"
	if lengthAdj >= 0 {
		t.Errorf("Expected negative length adjustment, got %f", lengthAdj)
	}
	
	if structurePref != "bullets" {
		t.Errorf("Expected bullets preference, got %s", structurePref)
	}
	
	if confidence <= 0 {
		t.Errorf("Expected positive confidence, got %f", confidence)
	}
}

func TestUpdateLengthPreference_Boundaries(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Test extreme adjustment values
	err := updater.updateLengthPreference(profile, -2.0, 1.0) // Should be clamped
	if err != nil {
		t.Fatalf("updateLengthPreference failed: %v", err)
	}
	
	// Should still be valid preference
	if !models.IsValidLengthPreference(profile.LengthPreference) {
		t.Errorf("Invalid length preference after extreme adjustment: %s", profile.LengthPreference)
	}
}

func TestUpdateStructurePreference_ConsistencyBuilding(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	profile.StructurePreference = models.StructureBullets
	profile.StructureConfidence = 0.3
	
	// Consistent feedback should increase confidence
	initialConfidence := profile.StructureConfidence
	err := updater.updateStructurePreference(profile, models.StructureBullets, 0.8)
	if err != nil {
		t.Fatalf("updateStructurePreference failed: %v", err)
	}
	
	if profile.StructureConfidence <= initialConfidence {
		t.Error("Consistent feedback should increase confidence")
	}
	
	if profile.StructurePreference != models.StructureBullets {
		t.Error("Preference should remain the same for consistent feedback")
	}
}

func TestUpdateProfileFromFeedback_NilProfile(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	err := updater.UpdateProfileFromFeedback(nil, "test feedback", time.Now())
	if err == nil {
		t.Error("Expected error for nil profile")
	}
}

func TestUpdateProfileFromFeedback_InvalidWeight(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	updater := NewProfileUpdater(analyzer)
	
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)
	
	// Test with invalid weight (should be handled internally)
	err := updater.updateLengthPreference(profile, 0.5, 2.0) // Invalid weight > 1.0
	if err == nil {
		t.Error("Expected error for invalid weight")
	}
}