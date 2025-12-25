package models

import (
	"database/sql"
	"os"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sql.DB {
	testDBURL := os.Getenv("TEST_DATABASE_URL")
	if testDBURL == "" {
		// For CI/testing purposes, try to use a default local test database
		testDBURL = "postgres://postgres:password@localhost:5432/test_personalization?sslmode=disable"
	}

	db, err := sql.Open("postgres", testDBURL)
	if err != nil {
		t.Skipf("Failed to connect to test database: %v (set TEST_DATABASE_URL to run database tests)", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Failed to ping test database: %v (ensure test database is running)", err)
	}

	return db
}

// createTestUser creates a test user in the database
func createTestUser(t *testing.T, db *sql.DB) uuid.UUID {
	userID := uuid.New()
	query := `
		INSERT INTO users (id, google_id, email, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())`

	_, err := db.Exec(query, userID, "test-google-id", "test@example.com", "Test User")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	return userID
}

// cleanupTestData removes test data from the database
func cleanupTestData(db *sql.DB, userID uuid.UUID) {
	// Delete in reverse order due to foreign key constraints
	db.Exec("DELETE FROM cognitive_profiles WHERE user_id = $1", userID)
	db.Exec("DELETE FROM users WHERE id = $1", userID)
}

func TestCognitiveProfileService_CreateDefaultProfile(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Test creating default profile (Requirements 2.1)
	profile, err := service.CreateDefaultProfile(userID)
	if err != nil {
		t.Fatalf("Failed to create default profile: %v", err)
	}

	// Verify profile values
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

	// Test duplicate creation should fail
	_, err = service.CreateDefaultProfile(userID)
	if err == nil {
		t.Error("Expected error when creating duplicate profile")
	}
}

func TestCognitiveProfileService_GetProfileByUserID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Test getting non-existent profile
	_, err := service.GetProfileByUserID(userID)
	if err != sql.ErrNoRows {
		t.Errorf("Expected sql.ErrNoRows for non-existent profile, got: %v", err)
	}

	// Create profile and test retrieval
	createdProfile, err := service.CreateDefaultProfile(userID)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	retrievedProfile, err := service.GetProfileByUserID(userID)
	if err != nil {
		t.Fatalf("Failed to get profile: %v", err)
	}

	// Compare profiles
	if retrievedProfile.UserID != createdProfile.UserID {
		t.Errorf("UserID mismatch: expected %s, got %s", createdProfile.UserID, retrievedProfile.UserID)
	}

	if retrievedProfile.LengthPreference != createdProfile.LengthPreference {
		t.Errorf("LengthPreference mismatch: expected %s, got %s", createdProfile.LengthPreference, retrievedProfile.LengthPreference)
	}

	if retrievedProfile.StructurePreference != createdProfile.StructurePreference {
		t.Errorf("StructurePreference mismatch: expected %s, got %s", createdProfile.StructurePreference, retrievedProfile.StructurePreference)
	}
}

func TestCognitiveProfileService_UpdateProfile(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Create initial profile
	profile, err := service.CreateDefaultProfile(userID)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	// Update profile values (Requirements 2.2, 2.3)
	profile.LengthPreference = LengthShort
	profile.StructurePreference = StructureBullets
	profile.LengthConfidence = 0.7
	profile.StructureConfidence = 0.8
	profile.InteractionCount = 5

	err = service.UpdateProfile(profile)
	if err != nil {
		t.Fatalf("Failed to update profile: %v", err)
	}

	// Retrieve and verify updates
	updatedProfile, err := service.GetProfileByUserID(userID)
	if err != nil {
		t.Fatalf("Failed to get updated profile: %v", err)
	}

	if updatedProfile.LengthPreference != LengthShort {
		t.Errorf("Expected LengthPreference %s, got %s", LengthShort, updatedProfile.LengthPreference)
	}

	if updatedProfile.StructurePreference != StructureBullets {
		t.Errorf("Expected StructurePreference %s, got %s", StructureBullets, updatedProfile.StructurePreference)
	}

	if updatedProfile.LengthConfidence != 0.7 {
		t.Errorf("Expected LengthConfidence 0.7, got %f", updatedProfile.LengthConfidence)
	}

	if updatedProfile.StructureConfidence != 0.8 {
		t.Errorf("Expected StructureConfidence 0.8, got %f", updatedProfile.StructureConfidence)
	}

	if updatedProfile.InteractionCount != 5 {
		t.Errorf("Expected InteractionCount 5, got %d", updatedProfile.InteractionCount)
	}

	// Test updating non-existent profile
	nonExistentProfile := NewDefaultProfile(uuid.New())
	err = service.UpdateProfile(nonExistentProfile)
	if err == nil {
		t.Error("Expected error when updating non-existent profile")
	}
}

func TestCognitiveProfileService_GetOrCreateProfile(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Test creating profile when it doesn't exist
	profile1, err := service.GetOrCreateProfile(userID)
	if err != nil {
		t.Fatalf("Failed to get or create profile: %v", err)
	}

	if profile1.LengthPreference != LengthMedium {
		t.Errorf("Expected default LengthPreference %s, got %s", LengthMedium, profile1.LengthPreference)
	}

	// Test getting existing profile
	profile2, err := service.GetOrCreateProfile(userID)
	if err != nil {
		t.Fatalf("Failed to get existing profile: %v", err)
	}

	if profile1.UserID != profile2.UserID {
		t.Error("Expected same profile to be returned")
	}

	// Verify only one profile exists
	exists, err := service.ProfileExists(userID)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}

	if !exists {
		t.Error("Expected profile to exist")
	}
}

func TestCognitiveProfileService_ProfileExists(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Test non-existent profile
	exists, err := service.ProfileExists(userID)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}

	if exists {
		t.Error("Expected profile to not exist")
	}

	// Create profile and test existence
	_, err = service.CreateDefaultProfile(userID)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	exists, err = service.ProfileExists(userID)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}

	if !exists {
		t.Error("Expected profile to exist")
	}
}

func TestCognitiveProfileService_DeleteProfile(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewCognitiveProfileService(db)
	userID := createTestUser(t, db)
	defer cleanupTestData(db, userID)

	// Test deleting non-existent profile
	err := service.DeleteProfile(userID)
	if err == nil {
		t.Error("Expected error when deleting non-existent profile")
	}

	// Create profile and test deletion
	_, err = service.CreateDefaultProfile(userID)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	err = service.DeleteProfile(userID)
	if err != nil {
		t.Fatalf("Failed to delete profile: %v", err)
	}

	// Verify profile is deleted
	exists, err := service.ProfileExists(userID)
	if err != nil {
		t.Fatalf("Failed to check profile existence: %v", err)
	}

	if exists {
		t.Error("Expected profile to be deleted")
	}
}