package behavior

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

func TestNewBehaviorAnalyzer(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	if analyzer == nil {
		t.Fatal("NewBehaviorAnalyzer returned nil")
	}
	
	if analyzer.lengthPatterns == nil {
		t.Error("lengthPatterns not initialized")
	}
	
	if analyzer.structurePatterns == nil {
		t.Error("structurePatterns not initialized")
	}
	
	if analyzer.clarityPatterns == nil {
		t.Error("clarityPatterns not initialized")
	}
}

func TestAnalyzeFeedback_LengthPatterns(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	// Test shorter patterns (Requirements 1.1)
	shorterFeedbacks := []string{
		"make it shorter",
		"too long",
		"brief please",
		"more concise",
	}
	
	for _, feedback := range shorterFeedbacks {
		analysis := analyzer.AnalyzeFeedback(feedback)
		if analysis.FeedbackType != "length" {
			t.Errorf("Expected 'length' for feedback '%s', got '%s'", feedback, analysis.FeedbackType)
		}
		if analysis.LengthAdjustment >= 0 {
			t.Errorf("Expected negative adjustment for '%s', got %f", feedback, analysis.LengthAdjustment)
		}
	}
	
	// Test longer patterns (Requirements 1.2)
	longerFeedbacks := []string{
		"make it longer",
		"more detail please",
		"explain more",
		"too brief",
	}
	
	for _, feedback := range longerFeedbacks {
		analysis := analyzer.AnalyzeFeedback(feedback)
		if analysis.FeedbackType != "length" {
			t.Errorf("Expected 'length' for feedback '%s', got '%s'", feedback, analysis.FeedbackType)
		}
		if analysis.LengthAdjustment <= 0 {
			t.Errorf("Expected positive adjustment for '%s', got %f", feedback, analysis.LengthAdjustment)
		}
	}
}

func TestAnalyzeFeedback_StructurePatterns(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	// Test bullet point patterns (Requirements 1.3)
	bulletFeedbacks := []string{
		"use bullet points",
		"list format please",
		"bullets would be better",
	}
	
	for _, feedback := range bulletFeedbacks {
		analysis := analyzer.AnalyzeFeedback(feedback)
		if analysis.FeedbackType != "structure" {
			t.Errorf("Expected 'structure' for feedback '%s', got '%s'", feedback, analysis.FeedbackType)
		}
		if analysis.StructurePreference != "bullets" {
			t.Errorf("Expected 'bullets' for '%s', got '%s'", feedback, analysis.StructurePreference)
		}
	}
	
	// Test prose patterns (Requirements 1.4)
	proseFeedbacks := []string{
		"paragraph form",
		"use prose",
		"flowing text please",
	}
	
	for _, feedback := range proseFeedbacks {
		analysis := analyzer.AnalyzeFeedback(feedback)
		if analysis.FeedbackType != "structure" {
			t.Errorf("Expected 'structure' for feedback '%s', got '%s'", feedback, analysis.FeedbackType)
		}
		if analysis.StructurePreference != "prose" {
			t.Errorf("Expected 'prose' for '%s', got '%s'", feedback, analysis.StructurePreference)
		}
	}
}

func TestAnalyzeFeedback_ClarityPatterns(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	// Test clarity patterns (Requirements 1.5)
	clarityFeedbacks := []string{
		"I don't understand",
		"clarify please",
		"explain again",
		"give me an example",
	}
	
	for _, feedback := range clarityFeedbacks {
		analysis := analyzer.AnalyzeFeedback(feedback)
		if analysis.FeedbackType != "clarity" {
			t.Errorf("Expected 'clarity' for feedback '%s', got '%s'", feedback, analysis.FeedbackType)
		}
	}
}

func TestAnalyzeFeedback_EmptyInput(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	analysis := analyzer.AnalyzeFeedback("")
	if analysis.FeedbackType != "none" {
		t.Errorf("Expected 'none' for empty feedback, got '%s'", analysis.FeedbackType)
	}
	
	if analysis.ConfidenceScore != 0.0 {
		t.Errorf("Expected 0.0 confidence for empty feedback, got %f", analysis.ConfidenceScore)
	}
}

func TestAnalyzeInteractionPattern(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	// Create test interactions with clarity requests (Requirements 1.5)
	userID := uuid.New()
	now := time.Now()
	
	interactions := []models.Interaction{
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("I don't understand"),
			CreatedAt:    now.Add(-10 * time.Minute),
		},
		{
			ID:           uuid.New(),
			UserID:       userID,
			UserFeedback: stringPtr("clarify please"),
			CreatedAt:    now.Add(-5 * time.Minute),
		},
	}
	
	analysis := analyzer.AnalyzeInteractionPattern(interactions)
	if analysis.FeedbackType != "clarity" {
		t.Errorf("Expected 'clarity' for pattern with multiple clarification requests, got '%s'", analysis.FeedbackType)
	}
	
	if analysis.LengthAdjustment <= 0 {
		t.Errorf("Expected positive length adjustment for clarity pattern, got %f", analysis.LengthAdjustment)
	}
}

func TestRecordInteraction(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	userID := uuid.New()
	originalPrompt := "What is AI?"
	adaptedPrompt := "What is AI? Keep it brief."
	response := "AI is artificial intelligence."
	feedback := "too long"
	responseTime := 1500
	
	interaction := analyzer.RecordInteraction(userID, originalPrompt, adaptedPrompt, response, &feedback, &responseTime)
	
	if interaction.UserID != userID {
		t.Errorf("Expected userID %s, got %s", userID, interaction.UserID)
	}
	
	if interaction.OriginalPrompt != originalPrompt {
		t.Errorf("Expected original prompt '%s', got '%s'", originalPrompt, interaction.OriginalPrompt)
	}
	
	if interaction.FeedbackType == nil || *interaction.FeedbackType != "length" {
		t.Errorf("Expected feedback type 'length', got %v", interaction.FeedbackType)
	}
}

func TestCalculateTemporalWeight(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	now := time.Now()
	
	// Test recent interaction (Requirements 2.6)
	recentTime := now.Add(-1 * time.Hour)
	weight := analyzer.CalculateTemporalWeight(recentTime)
	if weight != 1.0 {
		t.Errorf("Expected weight 1.0 for recent interaction, got %f", weight)
	}
	
	// Test old interaction
	oldTime := now.Add(-60 * 24 * time.Hour) // 60 days ago
	weight = analyzer.CalculateTemporalWeight(oldTime)
	if weight != 0.1 {
		t.Errorf("Expected weight 0.1 for old interaction, got %f", weight)
	}
}

// Helper function
func stringPtr(s string) *string {
	return &s
}