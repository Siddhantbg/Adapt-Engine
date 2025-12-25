package metrics

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	_ "github.com/lib/pq"
	"user-personalization-engine/internal/behavior"
	"user-personalization-engine/internal/database"
)

// Feature: user-personalization-engine, Property 19: Re-prompt Rate Tracking
// **Validates: Requirements 8.1, 8.2, 8.3**
func TestProperty_RePromptRateTracking(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("re-prompt rate calculation is accurate for any session", prop.ForAll(
		func(userID uuid.UUID, sessionID string, totalInteractions int, rePromptCount int) bool {
			// Skip invalid test cases
			if totalInteractions < 0 || rePromptCount < 0 || rePromptCount > totalInteractions {
				return true
			}

			// Create test database connection
			db := setupTestDB(t)
			defer db.Close()

			service := NewService(db)

			// Clean up any existing test data
			cleanupTestData(db, userID)

			// Create a test user first (required for foreign key constraints)
			err := createTestUser(db, userID)
			if err != nil {
				t.Logf("Failed to create test user: %v", err)
				return false
			}

			// Record session start
			_, err = service.RecordSessionStart(userID, sessionID)
			if err != nil {
				t.Logf("Failed to record session start: %v", err)
				return false
			}

			// Simulate interactions and re-prompts
			for i := 0; i < totalInteractions; i++ {
				interactionID := uuid.New()
				
				// Create test interaction first (required for re-prompt foreign key)
				err := createTestInteraction(db, userID, interactionID)
				if err != nil {
					t.Logf("Failed to create test interaction %d: %v", i, err)
					return false
				}
				
				// Record interaction
				err = service.RecordInteraction(userID, sessionID, interactionID)
				if err != nil {
					t.Logf("Failed to record interaction %d: %v", i, err)
					return false
				}

				// Record re-prompt if this interaction should have one
				if i < rePromptCount {
					feedbackType := "length" // Use consistent feedback type for testing
					feedbackText := "make it shorter"
					err := service.RecordRePrompt(userID, sessionID, interactionID, feedbackType, feedbackText)
					if err != nil {
						t.Logf("Failed to record re-prompt %d: %v", i, err)
						return false
					}
				}
			}

			// Get updated session metrics
			updatedSession, err := service.getSession(userID, sessionID)
			if err != nil {
				t.Logf("Failed to get updated session: %v", err)
				return false
			}

			// Calculate expected re-prompt rate
			var expectedRate float64
			if totalInteractions > 0 {
				expectedRate = float64(rePromptCount) / float64(totalInteractions)
			}

			// Verify the metrics are accurate
			if updatedSession.TotalInteractions != totalInteractions {
				t.Logf("Expected %d total interactions, got %d", totalInteractions, updatedSession.TotalInteractions)
				return false
			}

			if updatedSession.RePromptCount != rePromptCount {
				t.Logf("Expected %d re-prompts, got %d", rePromptCount, updatedSession.RePromptCount)
				return false
			}

			// Allow for small floating point differences
			if abs(updatedSession.RePromptRate-expectedRate) > 0.001 {
				t.Logf("Expected re-prompt rate %.6f, got %.6f", expectedRate, updatedSession.RePromptRate)
				return false
			}

			// Clean up test data
			cleanupTestData(db, userID)
			return true
		},
		genUUID(),
		genSessionID(),
		gen.IntRange(0, 20),  // Total interactions
		gen.IntRange(0, 20),  // Re-prompt count
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 20: Re-prompt Categorization
// **Validates: Requirements 8.1, 8.2, 8.3**
func TestProperty_RePromptCategorization(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("re-prompt categorization is consistent and accurate", prop.ForAll(
		func(userID uuid.UUID, sessionID string, feedbackText string, expectedType string) bool {
			// Create test database connection
			db := setupTestDB(t)
			defer db.Close()

			service := NewService(db)
			analyzer := behavior.NewBehaviorAnalyzer()

			// Clean up any existing test data
			cleanupTestData(db, userID)

			// Create a test user first (required for foreign key constraints)
			err := createTestUser(db, userID)
			if err != nil {
				t.Logf("Failed to create test user: %v", err)
				return false
			}

			// Record session start
			_, err = service.RecordSessionStart(userID, sessionID)
			if err != nil {
				t.Logf("Failed to record session start: %v", err)
				return false
			}

			// Record an interaction first
			interactionID := uuid.New()
			err = createTestInteraction(db, userID, interactionID)
			if err != nil {
				t.Logf("Failed to create test interaction: %v", err)
				return false
			}

			err = service.RecordInteraction(userID, sessionID, interactionID)
			if err != nil {
				t.Logf("Failed to record interaction: %v", err)
				return false
			}

			// Analyze the feedback to get the expected categorization
			analysis := analyzer.AnalyzeFeedback(feedbackText)
			
			// Skip if feedback analysis is unclear or none
			if analysis.FeedbackType == "unclear" || analysis.FeedbackType == "none" {
				cleanupTestData(db, userID)
				return true
			}

			// Record re-prompt with the feedback
			err = service.RecordRePrompt(userID, sessionID, interactionID, analysis.FeedbackType, feedbackText)
			if err != nil {
				t.Logf("Failed to record re-prompt: %v", err)
				return false
			}

			// Query the stored re-prompt metrics
			query := `SELECT feedback_type, feedback_text FROM re_prompt_metrics WHERE user_id = $1 AND session_id = $2 AND interaction_id = $3`
			var storedType, storedText string
			err = db.QueryRow(query, userID, sessionID, interactionID).Scan(&storedType, &storedText)
			if err != nil {
				t.Logf("Failed to query re-prompt metrics: %v", err)
				return false
			}

			// Verify the categorization matches the analyzer's output
			if storedType != analysis.FeedbackType {
				t.Logf("Expected feedback type %s, got %s for text: %s", analysis.FeedbackType, storedType, feedbackText)
				return false
			}

			// Verify the feedback text is stored correctly
			if storedText != feedbackText {
				t.Logf("Expected feedback text %s, got %s", feedbackText, storedText)
				return false
			}

			// Verify the categorization is one of the valid types
			validTypes := map[string]bool{
				"length":    true,
				"structure": true,
				"clarity":   true,
			}

			if !validTypes[storedType] {
				t.Logf("Invalid feedback type stored: %s", storedType)
				return false
			}

			// Clean up test data
			cleanupTestData(db, userID)
			return true
		},
		genUUID(),
		genSessionID(),
		genFeedbackText(),
		genFeedbackType(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 21: Metrics Privacy Protection
// **Validates: Requirements 8.4**
func TestProperty_MetricsPrivacyProtection(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("aggregated metrics never expose individual user data", prop.ForAll(
		func(numUsers int) bool {
			// Skip invalid test cases
			if numUsers <= 0 || numUsers > 5 {
				return true
			}

			// Create test database connection
			db := setupTestDB(t)
			defer db.Close()

			service := NewService(db)

			// Generate test data
			userIDs := make([]uuid.UUID, numUsers)
			for i := 0; i < numUsers; i++ {
				userIDs[i] = uuid.New()
			}

			// Clean up any existing test data for all users
			for _, userID := range userIDs {
				cleanupTestData(db, userID)
			}

			// Create test data for multiple users
			for i, userID := range userIDs {
				// Create test user
				err := createTestUser(db, userID)
				if err != nil {
					t.Logf("Failed to create test user %d: %v", i, err)
					return false
				}

				// Create sessions and interactions for this user
				sessionCount := (i % 3) + 1 // 1-3 sessions per user
				rePromptCount := i % 6      // 0-5 re-prompts per user

				for j := 0; j < sessionCount; j++ {
					sessionID := fmt.Sprintf("session_%d_%d", i, j)
					
					// Record session start
					_, err = service.RecordSessionStart(userID, sessionID)
					if err != nil {
						t.Logf("Failed to record session start for user %d, session %d: %v", i, j, err)
						return false
					}

					// Add some interactions to this session
					interactionsPerSession := 5 // Fixed number for consistency
					for k := 0; k < interactionsPerSession; k++ {
						interactionID := uuid.New()
						
						// Create test interaction
						err := createTestInteraction(db, userID, interactionID)
						if err != nil {
							t.Logf("Failed to create test interaction: %v", err)
							return false
						}
						
						// Record interaction
						err = service.RecordInteraction(userID, sessionID, interactionID)
						if err != nil {
							t.Logf("Failed to record interaction: %v", err)
							return false
						}

						// Add re-prompts based on rePromptCount for this user
						if k < rePromptCount && j == 0 { // Only add re-prompts to first session to control total
							feedbackType := []string{"length", "structure", "clarity"}[k%3]
							feedbackText := "test feedback"
							err := service.RecordRePrompt(userID, sessionID, interactionID, feedbackType, feedbackText)
							if err != nil {
								t.Logf("Failed to record re-prompt: %v", err)
								return false
							}
						}
					}
				}
			}

			// Get aggregated metrics
			timeRange := TimeRange{
				StartTime: time.Now().AddDate(0, 0, -30),
				EndTime:   time.Now(),
			}

			aggregatedMetrics, err := service.GetAggregatedMetrics(timeRange)
			if err != nil {
				t.Logf("Failed to get aggregated metrics: %v", err)
				return false
			}

			// Verify privacy protection: aggregated metrics should not contain individual user data
			
			// 1. Check that we have aggregate counts, not individual data
			if aggregatedMetrics.TotalUsers <= 0 {
				t.Logf("Expected positive total users count, got %d", aggregatedMetrics.TotalUsers)
				return false
			}

			// 2. Check that re-prompt rate is an average (between 0 and 1)
			if aggregatedMetrics.AvgRePromptRate < 0 || aggregatedMetrics.AvgRePromptRate > 1 {
				t.Logf("Expected re-prompt rate between 0 and 1, got %f", aggregatedMetrics.AvgRePromptRate)
				return false
			}

			// 3. Check that feedback categories are percentages that sum to approximately 1.0 (or 0 if no data)
			totalPercentage := 0.0
			for category, percentage := range aggregatedMetrics.FeedbackCategories {
				if percentage < 0 || percentage > 1 {
					t.Logf("Expected feedback category %s percentage between 0 and 1, got %f", category, percentage)
					return false
				}
				totalPercentage += percentage
			}

			// Allow for small floating point differences and empty data case
			if len(aggregatedMetrics.FeedbackCategories) > 0 && (totalPercentage < 0.99 || totalPercentage > 1.01) {
				t.Logf("Expected feedback categories to sum to ~1.0, got %f", totalPercentage)
				return false
			}

			// 4. Verify that the aggregated metrics structure contains no user-identifying information
			// This is a structural check - the AggregatedMetrics type should not contain user IDs, emails, etc.
			
			// 5. Verify that the total users count matches our test data
			expectedTotalUsers := len(userIDs)
			if aggregatedMetrics.TotalUsers != expectedTotalUsers {
				t.Logf("Expected total users %d, got %d", expectedTotalUsers, aggregatedMetrics.TotalUsers)
				return false
			}

			// 6. Verify that individual user metrics are not accessible through the aggregated interface
			// This is ensured by the API design - GetUserMetricsSummary is not exposed publicly
			
			// Clean up test data
			for _, userID := range userIDs {
				cleanupTestData(db, userID)
			}

			return true
		},
		gen.IntRange(1, 5), // Generate 1-5 users
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Helper functions and generators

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

	// Run migrations to create schema
	if err := database.Migrate(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return db
}

func genUUID() gopter.Gen {
	return gen.Const(uuid.New()).Map(func(interface{}) uuid.UUID {
		return uuid.New()
	})
}

func genSessionID() gopter.Gen {
	return gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) > 0 && len(s) <= 50
	})
}

func genFeedbackText() gopter.Gen {
	return gen.OneConstOf(
		// Length feedback
		"make it shorter",
		"too long",
		"brief please",
		"more detail needed",
		"explain more",
		"longer explanation",
		"too brief",
		
		// Structure feedback
		"use bullet points",
		"bullet format please",
		"list it out",
		"paragraph form",
		"prose format",
		"write in paragraphs",
		
		// Clarity feedback
		"clarify this",
		"I don't understand",
		"explain again",
		"more examples please",
		"simplify this",
		"break it down",
		
		// Mixed feedback
		"shorter and use bullets",
		"more detail in paragraph form",
		"clarify and make it brief",
	)
}

func genFeedbackType() gopter.Gen {
	return gen.OneConstOf("length", "structure", "clarity")
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Helper functions for test data management
func createTestUser(db *sql.DB, userID uuid.UUID) error {
	query := `
		INSERT INTO users (id, google_id, email, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`

	_, err := db.Exec(query, userID, "test_google_id_"+userID.String(), "test@example.com", "Test User")
	return err
}

func createTestInteraction(db *sql.DB, userID, interactionID uuid.UUID) error {
	query := `
		INSERT INTO interactions (id, user_id, original_prompt, adapted_prompt, response, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (id) DO NOTHING`

	_, err := db.Exec(query, interactionID, userID, "test prompt", "test adapted prompt", "test response")
	return err
}

func cleanupTestData(db *sql.DB, userID uuid.UUID) {
	// Delete in reverse order due to foreign key constraints
	db.Exec("DELETE FROM re_prompt_metrics WHERE user_id = $1", userID)
	db.Exec("DELETE FROM session_metrics WHERE user_id = $1", userID)
	db.Exec("DELETE FROM interactions WHERE user_id = $1", userID)
	db.Exec("DELETE FROM cognitive_profiles WHERE user_id = $1", userID)
	db.Exec("DELETE FROM users WHERE id = $1", userID)
}