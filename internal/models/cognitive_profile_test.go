package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewDefaultProfile(t *testing.T) {
	userID := uuid.New()
	profile := NewDefaultProfile(userID)

	// Validate default values (Requirements 2.1)
	if profile.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, profile.UserID)
	}

	if profile.LengthPreference != LengthMedium {
		t.Errorf("Expected LengthPreference %s, got %s", LengthMedium, profile.LengthPreference)
	}

	if profile.StructurePreference != StructureMixed {
		t.Errorf("Expected StructurePreference %s, got %s", StructureMixed, profile.StructurePreference)
	}

	if profile.LengthConfidence != 0.0 {
		t.Errorf("Expected LengthConfidence 0.0, got %f", profile.LengthConfidence)
	}

	if profile.StructureConfidence != 0.0 {
		t.Errorf("Expected StructureConfidence 0.0, got %f", profile.StructureConfidence)
	}

	if profile.InteractionCount != 0 {
		t.Errorf("Expected InteractionCount 0, got %d", profile.InteractionCount)
	}

	// Check that timestamps are recent
	now := time.Now()
	if profile.CreatedAt.After(now) || profile.LastUpdated.After(now) {
		t.Error("Timestamps should not be in the future")
	}

	if now.Sub(profile.CreatedAt) > time.Second {
		t.Error("CreatedAt should be very recent")
	}
}

func TestIsValidLengthPreference(t *testing.T) {
	// Test valid preferences (Requirements 2.4)
	validPreferences := []string{LengthShort, LengthMedium, LengthLong}
	for _, pref := range validPreferences {
		if !IsValidLengthPreference(pref) {
			t.Errorf("Expected %s to be valid length preference", pref)
		}
	}

	// Test invalid preferences
	invalidPreferences := []string{"", "invalid", "SHORT", "Medium", "extra-long"}
	for _, pref := range invalidPreferences {
		if IsValidLengthPreference(pref) {
			t.Errorf("Expected %s to be invalid length preference", pref)
		}
	}
}

func TestIsValidStructurePreference(t *testing.T) {
	// Test valid preferences (Requirements 2.5)
	validPreferences := []string{StructureBullets, StructureProse, StructureMixed}
	for _, pref := range validPreferences {
		if !IsValidStructurePreference(pref) {
			t.Errorf("Expected %s to be valid structure preference", pref)
		}
	}

	// Test invalid preferences
	invalidPreferences := []string{"", "invalid", "BULLETS", "Prose", "numbered"}
	for _, pref := range invalidPreferences {
		if IsValidStructurePreference(pref) {
			t.Errorf("Expected %s to be invalid structure preference", pref)
		}
	}
}

func TestCognitiveProfile_Validate(t *testing.T) {
	userID := uuid.New()

	// Test valid profile
	validProfile := NewDefaultProfile(userID)
	if err := validProfile.Validate(); err != nil {
		t.Errorf("Expected valid profile to pass validation, got error: %v", err)
	}

	// Test invalid length preference
	invalidLengthProfile := NewDefaultProfile(userID)
	invalidLengthProfile.LengthPreference = "invalid"
	if err := invalidLengthProfile.Validate(); err == nil {
		t.Error("Expected validation error for invalid length preference")
	}

	// Test invalid structure preference
	invalidStructureProfile := NewDefaultProfile(userID)
	invalidStructureProfile.StructurePreference = "invalid"
	if err := invalidStructureProfile.Validate(); err == nil {
		t.Error("Expected validation error for invalid structure preference")
	}

	// Test invalid confidence values
	invalidConfidenceProfile := NewDefaultProfile(userID)
	invalidConfidenceProfile.LengthConfidence = -0.1
	if err := invalidConfidenceProfile.Validate(); err == nil {
		t.Error("Expected validation error for negative length confidence")
	}

	invalidConfidenceProfile2 := NewDefaultProfile(userID)
	invalidConfidenceProfile2.StructureConfidence = 1.1
	if err := invalidConfidenceProfile2.Validate(); err == nil {
		t.Error("Expected validation error for confidence > 1.0")
	}

	// Test negative interaction count
	invalidCountProfile := NewDefaultProfile(userID)
	invalidCountProfile.InteractionCount = -1
	if err := invalidCountProfile.Validate(); err == nil {
		t.Error("Expected validation error for negative interaction count")
	}
}

func TestCognitiveProfile_UpdatePreferences(t *testing.T) {
	userID := uuid.New()
	profile := NewDefaultProfile(userID)
	originalTime := profile.LastUpdated

	// Wait a small amount to ensure timestamp changes
	time.Sleep(time.Millisecond)

	// Test length adjustment (Requirements 2.2, 2.3)
	err := profile.UpdatePreferences(-0.5, "", 0.5)
	if err != nil {
		t.Errorf("Expected successful preference update, got error: %v", err)
	}

	// Check that interaction count increased
	if profile.InteractionCount != 1 {
		t.Errorf("Expected InteractionCount 1, got %d", profile.InteractionCount)
	}

	// Check that timestamp was updated
	if !profile.LastUpdated.After(originalTime) {
		t.Error("Expected LastUpdated to be updated")
	}

	// Test structure preference update
	err = profile.UpdatePreferences(0.0, StructureBullets, 0.7)
	if err != nil {
		t.Errorf("Expected successful preference update, got error: %v", err)
	}

	if profile.StructurePreference != StructureBullets {
		t.Errorf("Expected StructurePreference %s, got %s", StructureBullets, profile.StructurePreference)
	}

	if profile.InteractionCount != 2 {
		t.Errorf("Expected InteractionCount 2, got %d", profile.InteractionCount)
	}

	// Test invalid weight
	err = profile.UpdatePreferences(0.0, "", 1.5)
	if err == nil {
		t.Error("Expected error for weight > 1.0")
	}

	// Test invalid structure preference
	err = profile.UpdatePreferences(0.0, "invalid", 0.5)
	if err == nil {
		t.Error("Expected error for invalid structure preference")
	}
}

func TestCognitiveProfile_LengthPreferenceAdjustment(t *testing.T) {
	userID := uuid.New()
	profile := NewDefaultProfile(userID)

	// Test adjustment towards short
	profile.UpdatePreferences(-0.8, "", 1.0)
	if profile.LengthPreference != LengthShort {
		t.Errorf("Expected LengthPreference %s after negative adjustment, got %s", LengthShort, profile.LengthPreference)
	}

	// Reset to medium
	profile = NewDefaultProfile(userID)

	// Test adjustment towards long
	profile.UpdatePreferences(0.8, "", 1.0)
	if profile.LengthPreference != LengthLong {
		t.Errorf("Expected LengthPreference %s after positive adjustment, got %s", LengthLong, profile.LengthPreference)
	}

	// Test small adjustment stays medium
	profile = NewDefaultProfile(userID)
	profile.UpdatePreferences(0.2, "", 1.0)
	if profile.LengthPreference != LengthMedium {
		t.Errorf("Expected LengthPreference %s after small adjustment, got %s", LengthMedium, profile.LengthPreference)
	}
}

func TestCognitiveProfile_ConfidenceUpdates(t *testing.T) {
	userID := uuid.New()
	profile := NewDefaultProfile(userID)

	// Test confidence increase with consistent preference
	profile.StructurePreference = StructureBullets
	profile.StructureConfidence = 0.5
	
	profile.UpdatePreferences(0.0, StructureBullets, 0.8)
	
	if profile.StructureConfidence <= 0.5 {
		t.Error("Expected structure confidence to increase with consistent preference")
	}

	// Test confidence adjustment with preference change
	profile = NewDefaultProfile(userID)
	profile.UpdatePreferences(0.0, StructureProse, 0.6)
	
	if profile.StructureConfidence != 0.3 { // 0.6 * 0.5
		t.Errorf("Expected structure confidence 0.3 with new preference, got %f", profile.StructureConfidence)
	}
}