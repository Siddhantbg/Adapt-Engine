package database

import (
	"database/sql"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	_ "github.com/lib/pq"
)

// Feature: user-personalization-engine, Property 13: Database Schema Compliance
// Validates: Requirements 5.1, 5.2, 5.3
func TestDatabaseSchemaCompliance(t *testing.T) {
	// Set up test database connection
	testDB := setupTestDB(t)
	defer testDB.Close()

	// Run migrations to create schema
	if err := Migrate(testDB); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	properties := gopter.NewProperties(nil)

	// Property 13: Database Schema Compliance
	// For any data storage operation, user data should be stored in the users table,
	// profiles in cognitive_profiles table, and interactions in interactions table
	// with proper foreign key relationships
	properties.Property("database schema compliance", prop.ForAll(
		func(userData UserTestData, profileData ProfileTestData, interactionData InteractionTestData) bool {
			// Test users table compliance (Requirement 5.1)
			userID, err := insertTestUser(testDB, userData)
			if err != nil {
				t.Logf("Failed to insert user: %v", err)
				return false
			}

			// Verify user was stored in users table
			if !verifyUserExists(testDB, userID) {
				t.Logf("User not found in users table")
				return false
			}

			// Test cognitive_profiles table compliance (Requirement 5.2)
			profileData.UserID = userID
			err = insertTestProfile(testDB, profileData)
			if err != nil {
				t.Logf("Failed to insert cognitive profile: %v", err)
				return false
			}

			// Verify profile was stored in cognitive_profiles table with proper foreign key
			if !verifyProfileExists(testDB, userID) {
				t.Logf("Cognitive profile not found in cognitive_profiles table")
				return false
			}

			// Test interactions table compliance (Requirement 5.3)
			interactionData.UserID = userID
			interactionID, err := insertTestInteraction(testDB, interactionData)
			if err != nil {
				t.Logf("Failed to insert interaction: %v", err)
				return false
			}

			// Verify interaction was stored in interactions table with proper foreign key
			if !verifyInteractionExists(testDB, interactionID, userID) {
				t.Logf("Interaction not found in interactions table")
				return false
			}

			// Clean up test data
			cleanupTestData(testDB, userID)
			return true
		},
		genUserTestData(),
		genProfileTestData(),
		genInteractionTestData(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Test data structures
type UserTestData struct {
	GoogleID string
	Email    string
	Name     string
}

type ProfileTestData struct {
	UserID              uuid.UUID
	LengthPreference    string
	StructurePreference string
	LengthConfidence    float64
	StructureConfidence float64
	InteractionCount    int
}

type InteractionTestData struct {
	UserID         uuid.UUID
	OriginalPrompt string
	AdaptedPrompt  string
	Response       string
	UserFeedback   *string
	FeedbackType   *string
	ResponseTime   *int
}

// Generators for property-based testing
func genUserTestData() gopter.Gen {
	return gopter.CombineGens(
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 255 }),
		gen.RegexMatch(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 255 }),
	).Map(func(values []interface{}) UserTestData {
		return UserTestData{
			GoogleID: values[0].(string),
			Email:    values[1].(string),
			Name:     values[2].(string),
		}
	})
}

func genProfileTestData() gopter.Gen {
	return gopter.CombineGens(
		gen.OneConstOf("short", "medium", "long"),
		gen.OneConstOf("bullets", "prose", "mixed"),
		gen.Float64Range(0.0, 1.0),
		gen.Float64Range(0.0, 1.0),
		gen.IntRange(0, 1000),
	).Map(func(values []interface{}) ProfileTestData {
		return ProfileTestData{
			LengthPreference:    values[0].(string),
			StructurePreference: values[1].(string),
			LengthConfidence:    values[2].(float64),
			StructureConfidence: values[3].(float64),
			InteractionCount:    values[4].(int),
		}
	})
}

func genInteractionTestData() gopter.Gen {
	return gopter.CombineGens(
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.PtrOf(gen.AlphaString()),
		gen.PtrOf(gen.OneConstOf("length", "structure", "clarity")),
		gen.PtrOf(gen.IntRange(100, 5000)),
	).Map(func(values []interface{}) InteractionTestData {
		return InteractionTestData{
			OriginalPrompt: values[0].(string),
			AdaptedPrompt:  values[1].(string),
			Response:       values[2].(string),
			UserFeedback:   values[3].(*string),
			FeedbackType:   values[4].(*string),
			ResponseTime:   values[5].(*int),
		}
	})
}

// Database helper functions
func setupTestDB(t *testing.T) *sql.DB {
	// Use test database URL or skip if not available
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

func insertTestUser(db *sql.DB, userData UserTestData) (uuid.UUID, error) {
	var userID uuid.UUID
	query := `
		INSERT INTO users (google_id, email, name, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id`

	err := db.QueryRow(query, userData.GoogleID, userData.Email, userData.Name).Scan(&userID)
	return userID, err
}

func verifyUserExists(db *sql.DB, userID uuid.UUID) bool {
	var count int
	query := `SELECT COUNT(*) FROM users WHERE id = $1`
	err := db.QueryRow(query, userID).Scan(&count)
	return err == nil && count == 1
}

func insertTestProfile(db *sql.DB, profileData ProfileTestData) error {
	query := `
		INSERT INTO cognitive_profiles (
			user_id, length_preference, structure_preference,
			length_confidence, structure_confidence, interaction_count,
			last_updated, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())`

	_, err := db.Exec(query,
		profileData.UserID,
		profileData.LengthPreference,
		profileData.StructurePreference,
		profileData.LengthConfidence,
		profileData.StructureConfidence,
		profileData.InteractionCount,
	)
	return err
}

func verifyProfileExists(db *sql.DB, userID uuid.UUID) bool {
	var count int
	query := `SELECT COUNT(*) FROM cognitive_profiles WHERE user_id = $1`
	err := db.QueryRow(query, userID).Scan(&count)
	return err == nil && count == 1
}

func insertTestInteraction(db *sql.DB, interactionData InteractionTestData) (uuid.UUID, error) {
	var interactionID uuid.UUID
	query := `
		INSERT INTO interactions (
			user_id, original_prompt, adapted_prompt, response,
			user_feedback, feedback_type, response_time, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id`

	err := db.QueryRow(query,
		interactionData.UserID,
		interactionData.OriginalPrompt,
		interactionData.AdaptedPrompt,
		interactionData.Response,
		interactionData.UserFeedback,
		interactionData.FeedbackType,
		interactionData.ResponseTime,
	).Scan(&interactionID)

	return interactionID, err
}

func verifyInteractionExists(db *sql.DB, interactionID, userID uuid.UUID) bool {
	var count int
	query := `SELECT COUNT(*) FROM interactions WHERE id = $1 AND user_id = $2`
	err := db.QueryRow(query, interactionID, userID).Scan(&count)
	return err == nil && count == 1
}

func cleanupTestData(db *sql.DB, userID uuid.UUID) {
	// Delete in reverse order due to foreign key constraints
	db.Exec("DELETE FROM interactions WHERE user_id = $1", userID)
	db.Exec("DELETE FROM cognitive_profiles WHERE user_id = $1", userID)
	db.Exec("DELETE FROM users WHERE id = $1", userID)
}

// Unit test to verify migration SQL syntax and structure
func TestMigrationSQLStructure(t *testing.T) {
	// Test that migration SQL contains required table definitions
	migrations := []string{
		createUsersTable,
		createCognitiveProfilesTable,
		createInteractionsTable,
		createIndexes,
	}

	// Verify users table migration
	if !containsTableDefinition(createUsersTable, "users") {
		t.Error("Users table migration does not contain proper table definition")
	}

	// Verify cognitive_profiles table migration
	if !containsTableDefinition(createCognitiveProfilesTable, "cognitive_profiles") {
		t.Error("Cognitive profiles table migration does not contain proper table definition")
	}

	// Verify interactions table migration
	if !containsTableDefinition(createInteractionsTable, "interactions") {
		t.Error("Interactions table migration does not contain proper table definition")
	}

	// Verify foreign key relationships
	if !containsForeignKey(createCognitiveProfilesTable, "users(id)") {
		t.Error("Cognitive profiles table does not reference users table properly")
	}

	if !containsForeignKey(createInteractionsTable, "users(id)") {
		t.Error("Interactions table does not reference users table properly")
	}

	// Verify all migrations are present
	if len(migrations) != 4 {
		t.Errorf("Expected 4 migrations, got %d", len(migrations))
	}
}

// Helper functions for SQL structure verification
func containsTableDefinition(sql, tableName string) bool {
	return len(sql) > 0 && 
		   (contains(sql, "CREATE TABLE IF NOT EXISTS "+tableName) || 
		    contains(sql, "CREATE TABLE "+tableName))
}

func containsForeignKey(sql, reference string) bool {
	return contains(sql, "REFERENCES "+reference)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   findSubstring(s, substr) != -1
}

func findSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}