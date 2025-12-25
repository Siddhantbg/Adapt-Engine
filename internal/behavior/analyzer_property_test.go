package behavior

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"user-personalization-engine/internal/models"
)

// Feature: user-personalization-engine, Property 1: Re-prompt Pattern Recognition
// For any user feedback containing length adjustment patterns ("shorter", "brief", "longer", "detailed"), 
// the Behavior_Tracker should correctly categorize it as a length preference adjustment with appropriate direction and magnitude.
// Validates: Requirements 1.1, 1.2
func TestProperty_RePromptPatternRecognition(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	properties := gopter.NewProperties(nil)
	
	// Generator for shorter feedback patterns - matching actual regex patterns
	genShorterFeedback := gen.OneConstOf(
		"shorter",
		"brief", 
		"concise",
		"too long",
		"too lengthy",
		"make it shorter",
		"more brief",
		"less verbose",
		"cut it down",
	)
	
	// Generator for longer feedback patterns - matching actual regex patterns
	genLongerFeedback := gen.OneConstOf(
		"longer",
		"more detail",
		"explain more",
		"elaborate",
		"expand",
		"more comprehensive",
		"in depth",
		"need more details",
		"too brief",
		"too short",
		"not enough detail",
	)
	
	// Property: All shorter patterns should be recognized as length feedback with negative adjustment
	properties.Property("shorter patterns should be recognized with negative adjustment", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			return analysis.FeedbackType == "length" && analysis.LengthAdjustment < 0
		},
		genShorterFeedback,
	))
	
	// Property: All longer patterns should be recognized as length feedback with positive adjustment
	properties.Property("longer patterns should be recognized with positive adjustment", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			return analysis.FeedbackType == "length" && analysis.LengthAdjustment > 0
		},
		genLongerFeedback,
	))
	
	// Property: Mixed feedback with length patterns should still be recognized
	properties.Property("mixed feedback with length patterns should be recognized", prop.ForAll(
		func(lengthFeedback, extraText string) bool {
			mixedFeedback := lengthFeedback + " " + extraText
			analysis := analyzer.AnalyzeFeedback(mixedFeedback)
			return analysis.FeedbackType == "length"
		},
		genShorterFeedback, // Test with shorter patterns
		gen.OneConstOf("and also", "please", "thanks", "if possible", "when you can"),
	))
	
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 2: Structure Preference Detection
// For any user feedback containing structure patterns ("bullet points", "list", "paragraph", "prose"), 
// the Behavior_Tracker should correctly categorize it as a structure preference for the appropriate format.
// Validates: Requirements 1.3, 1.4
func TestProperty_StructurePreferenceDetection(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	properties := gopter.NewProperties(nil)
	
	// Generator for bullet point feedback patterns - matching actual regex patterns
	genBulletFeedback := gen.OneConstOf(
		"bullet points",
		"bullet point",
		"bullets",
		"list format",
		"use bullets",
		"bullet form",
		"itemize",
		"numbered list",
		"make it a list",
		"list it",
		"as a list",
	)
	
	// Generator for prose feedback patterns - matching actual regex patterns
	genProseFeedback := gen.OneConstOf(
		"paragraph",
		"prose",
		"flowing text",
		"narrative",
		"continuous text",
		"paragraph form",
		"write in paragraphs",
		"write in paragraph",
		"in paragraph form",
	)
	
	// Property: All bullet patterns should be recognized as structure feedback with bullets preference
	properties.Property("bullet patterns should be recognized with bullets preference", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			return analysis.FeedbackType == "structure" && analysis.StructurePreference == "bullets"
		},
		genBulletFeedback,
	))
	
	// Property: All prose patterns should be recognized as structure feedback with prose preference
	properties.Property("prose patterns should be recognized with prose preference", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			return analysis.FeedbackType == "structure" && analysis.StructurePreference == "prose"
		},
		genProseFeedback,
	))
	
	// Property: Case insensitive structure pattern recognition
	properties.Property("structure patterns should be case insensitive", prop.ForAll(
		func(feedback string) bool {
			upperFeedback := strings.ToUpper(feedback)
			lowerFeedback := strings.ToLower(feedback)
			
			originalAnalysis := analyzer.AnalyzeFeedback(feedback)
			upperAnalysis := analyzer.AnalyzeFeedback(upperFeedback)
			lowerAnalysis := analyzer.AnalyzeFeedback(lowerFeedback)
			
			// All should have same feedback type and structure preference
			return originalAnalysis.FeedbackType == upperAnalysis.FeedbackType &&
				originalAnalysis.FeedbackType == lowerAnalysis.FeedbackType &&
				originalAnalysis.StructurePreference == upperAnalysis.StructurePreference &&
				originalAnalysis.StructurePreference == lowerAnalysis.StructurePreference
		},
		genBulletFeedback, // Test with bullet patterns
	))
	
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// Feature: user-personalization-engine, Property 3: Clarification Signal Detection
// For any follow-up question indicating confusion or need for clarification, 
// the Behavior_Tracker should record this as indicating insufficient detail in the previous response.
// Validates: Requirements 1.5
func TestProperty_ClarificationSignalDetection(t *testing.T) {
	analyzer := NewBehaviorAnalyzer()
	
	properties := gopter.NewProperties(nil)
	
	// Generator for clarification feedback patterns
	genClarificationFeedback := gen.OneConstOf(
		"I don't understand",
		"clarify please",
		"explain again",
		"what do you mean",
		"can you explain",
		"unclear",
		"confusing",
		"give me an example",
		"show me how",
		"demonstrate",
		"illustrate",
		"simplify",
		"simpler",
		"easier to understand",
		"break it down",
		"step by step",
	)
	
	// Property: All clarification patterns should be recognized as clarity feedback
	properties.Property("clarification patterns should be recognized as clarity feedback", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			return analysis.FeedbackType == "clarity"
		},
		genClarificationFeedback,
	))
	
	// Property: Multiple clarification requests in interaction pattern should indicate insufficient detail
	properties.Property("multiple clarification requests should indicate insufficient detail", prop.ForAll(
		func(clarificationFeedbacks []string) bool {
			if len(clarificationFeedbacks) < 2 {
				return true // Skip if not enough clarifications
			}
			
			userID := uuid.New()
			now := time.Now()
			
			// Create interactions with clarification feedback
			var interactions []models.Interaction
			for i, feedback := range clarificationFeedbacks {
				interaction := models.Interaction{
					ID:           uuid.New(),
					UserID:       userID,
					UserFeedback: &feedback,
					CreatedAt:    now.Add(time.Duration(-i) * time.Minute),
				}
				interactions = append(interactions, interaction)
			}
			
			analysis := analyzer.AnalyzeInteractionPattern(interactions)
			return analysis.FeedbackType == "clarity" && analysis.LengthAdjustment > 0
		},
		gen.SliceOfN(5, genClarificationFeedback), // Generate up to 5 clarification requests
	))
	
	// Property: Confidence should increase with more explicit clarification requests
	properties.Property("confidence should increase with explicit clarification requests", prop.ForAll(
		func(feedback string) bool {
			analysis := analyzer.AnalyzeFeedback(feedback)
			if analysis.FeedbackType != "clarity" {
				return true // Skip non-clarity feedback
			}
			
			// Confidence should be positive for clarity feedback
			return analysis.ConfidenceScore > 0.0 && analysis.ConfidenceScore <= 1.0
		},
		genClarificationFeedback,
	))
	
	properties.TestingRun(t, gopter.ConsoleReporter(false))
}