package behavior

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"user-personalization-engine/internal/models"
)

// FeedbackAnalysis represents the result of analyzing user feedback
type FeedbackAnalysis struct {
	FeedbackType      string  // "length", "structure", "clarity"
	LengthAdjustment  float64 // -1.0 to 1.0, negative for shorter, positive for longer
	StructurePreference string // "bullets", "prose", "mixed"
	ConfidenceScore   float64 // 0.0 to 1.0, how confident we are in the analysis
}

// BehaviorAnalyzer analyzes user feedback and interaction patterns
// Validates Requirements 1.1, 1.2, 1.3, 1.4, 1.5
type BehaviorAnalyzer struct {
	// Pre-compiled regex patterns for efficiency
	lengthPatterns    map[string]*regexp.Regexp
	structurePatterns map[string]*regexp.Regexp
	clarityPatterns   []*regexp.Regexp
}

// NewBehaviorAnalyzer creates a new behavior analyzer with pre-compiled patterns
func NewBehaviorAnalyzer() *BehaviorAnalyzer {
	ba := &BehaviorAnalyzer{
		lengthPatterns:    make(map[string]*regexp.Regexp),
		structurePatterns: make(map[string]*regexp.Regexp),
	}
	
	// Initialize length patterns (case-insensitive)
	ba.lengthPatterns["shorter"] = regexp.MustCompile(`(?i)\b(shorter|brief|concise|too long|too lengthy|make it shorter|more brief|less verbose|cut it down)\b`)
	ba.lengthPatterns["longer"] = regexp.MustCompile(`(?i)\b(longer|more detail|explain more|elaborate|expand|more comprehensive|in depth|need more details)\b`)
	ba.lengthPatterns["too_brief"] = regexp.MustCompile(`(?i)\b(too brief|too short|not enough detail)\b`)
	
	// Initialize structure patterns (case-insensitive)
	ba.structurePatterns["bullets"] = regexp.MustCompile(`(?i)\b(bullet points?|bullets|list format|use bullets|bullet form|itemize|numbered list|make it a list|list it|as a list)\b`)
	ba.structurePatterns["prose"] = regexp.MustCompile(`(?i)\b(paragraph|prose|flowing text|narrative|continuous text|paragraph form|write in paragraphs?|in paragraph form)\b`)
	
	// Initialize clarity patterns (case-insensitive)
	ba.clarityPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(clarify|explain again|I don't understand|unclear|confusing|what do you mean|can you explain)\b`),
		regexp.MustCompile(`(?i)\b(more examples?|give me an example|show me how|demonstrate|illustrate)\b`),
		regexp.MustCompile(`(?i)\b(simplify|simpler|easier to understand|break it down|step by step)\b`),
	}
	
	return ba
}

// AnalyzeFeedback analyzes user feedback to determine feedback type and adjustments
// Validates Requirements 1.1, 1.2, 1.3, 1.4: Re-prompt pattern recognition
func (ba *BehaviorAnalyzer) AnalyzeFeedback(feedback string) FeedbackAnalysis {
	if feedback == "" {
		return FeedbackAnalysis{
			FeedbackType:    "none",
			ConfidenceScore: 0.0,
		}
	}
	
	feedback = strings.TrimSpace(feedback)
	
	// Check for length adjustments first (highest priority)
	if lengthAnalysis := ba.analyzeLengthFeedback(feedback); lengthAnalysis.FeedbackType == "length" {
		return lengthAnalysis
	}
	
	// Check for structure preferences
	if structureAnalysis := ba.analyzeStructureFeedback(feedback); structureAnalysis.FeedbackType == "structure" {
		return structureAnalysis
	}
	
	// Check for clarity requests
	if clarityAnalysis := ba.analyzeClarityFeedback(feedback); clarityAnalysis.FeedbackType == "clarity" {
		return clarityAnalysis
	}
	
	// No clear pattern detected
	return FeedbackAnalysis{
		FeedbackType:    "unclear",
		ConfidenceScore: 0.0,
	}
}

// analyzeLengthFeedback checks for length-related feedback patterns
func (ba *BehaviorAnalyzer) analyzeLengthFeedback(feedback string) FeedbackAnalysis {
	// Check for "too brief" patterns first (more specific)
	if ba.lengthPatterns["too_brief"].MatchString(feedback) {
		confidence := ba.calculatePatternConfidence(feedback, ba.lengthPatterns["too_brief"])
		return FeedbackAnalysis{
			FeedbackType:     "length",
			LengthAdjustment: 0.5, // Positive for longer
			ConfidenceScore:  confidence,
		}
	}
	
	// Check for "shorter" patterns
	if ba.lengthPatterns["shorter"].MatchString(feedback) {
		confidence := ba.calculatePatternConfidence(feedback, ba.lengthPatterns["shorter"])
		return FeedbackAnalysis{
			FeedbackType:     "length",
			LengthAdjustment: -0.5, // Negative for shorter
			ConfidenceScore:  confidence,
		}
	}
	
	// Check for "longer" patterns
	if ba.lengthPatterns["longer"].MatchString(feedback) {
		confidence := ba.calculatePatternConfidence(feedback, ba.lengthPatterns["longer"])
		return FeedbackAnalysis{
			FeedbackType:     "length",
			LengthAdjustment: 0.5, // Positive for longer
			ConfidenceScore:  confidence,
		}
	}
	
	return FeedbackAnalysis{FeedbackType: "none"}
}

// analyzeStructureFeedback checks for structure-related feedback patterns
func (ba *BehaviorAnalyzer) analyzeStructureFeedback(feedback string) FeedbackAnalysis {
	// Check for bullet point requests
	if ba.structurePatterns["bullets"].MatchString(feedback) {
		confidence := ba.calculatePatternConfidence(feedback, ba.structurePatterns["bullets"])
		return FeedbackAnalysis{
			FeedbackType:        "structure",
			StructurePreference: "bullets",
			ConfidenceScore:     confidence,
		}
	}
	
	// Check for prose requests
	if ba.structurePatterns["prose"].MatchString(feedback) {
		confidence := ba.calculatePatternConfidence(feedback, ba.structurePatterns["prose"])
		return FeedbackAnalysis{
			FeedbackType:        "structure",
			StructurePreference: "prose",
			ConfidenceScore:     confidence,
		}
	}
	
	return FeedbackAnalysis{FeedbackType: "none"}
}

// analyzeClarityFeedback checks for clarity-related feedback patterns
func (ba *BehaviorAnalyzer) analyzeClarityFeedback(feedback string) FeedbackAnalysis {
	for _, pattern := range ba.clarityPatterns {
		if pattern.MatchString(feedback) {
			confidence := ba.calculatePatternConfidence(feedback, pattern)
			return FeedbackAnalysis{
				FeedbackType:    "clarity",
				ConfidenceScore: confidence,
			}
		}
	}
	
	return FeedbackAnalysis{FeedbackType: "none"}
}

// calculatePatternConfidence calculates confidence based on pattern match strength
func (ba *BehaviorAnalyzer) calculatePatternConfidence(text string, pattern *regexp.Regexp) float64 {
	matches := pattern.FindAllString(text, -1)
	if len(matches) == 0 {
		return 0.0
	}
	
	// Base confidence for a match
	confidence := 0.7
	
	// Increase confidence for multiple matches
	if len(matches) > 1 {
		confidence = min(1.0, confidence+float64(len(matches)-1)*0.1)
	}
	
	// Increase confidence for shorter text (more focused feedback)
	textLength := len(strings.Fields(text))
	if textLength <= 5 {
		confidence = min(1.0, confidence+0.2)
	} else if textLength <= 10 {
		confidence = min(1.0, confidence+0.1)
	}
	
	return confidence
}

// AnalyzeInteractionPattern analyzes a sequence of interactions to detect behavioral patterns
// Validates Requirements 1.5: Follow-up clarification detection
func (ba *BehaviorAnalyzer) AnalyzeInteractionPattern(interactions []models.Interaction) FeedbackAnalysis {
	if len(interactions) < 2 {
		return FeedbackAnalysis{FeedbackType: "none"}
	}
	
	// Look for patterns in recent interactions
	clarificationCount := 0
	totalInteractions := len(interactions)
	
	// Check last 5 interactions for clarification patterns
	start := max(0, totalInteractions-5)
	for i := start; i < totalInteractions; i++ {
		interaction := interactions[i]
		if interaction.UserFeedback != nil {
			analysis := ba.AnalyzeFeedback(*interaction.UserFeedback)
			if analysis.FeedbackType == "clarity" {
				clarificationCount++
			}
		}
	}
	
	// If multiple clarification requests, indicate insufficient detail
	if clarificationCount >= 2 {
		return FeedbackAnalysis{
			FeedbackType:     "clarity",
			LengthAdjustment: 0.3, // Suggest more detailed responses
			ConfidenceScore:  min(1.0, float64(clarificationCount)*0.3),
		}
	}
	
	return FeedbackAnalysis{FeedbackType: "none"}
}

// RecordInteraction creates a new interaction record
// Validates Requirements 1.1, 1.2, 1.3, 1.4, 1.5: Interaction recording system
func (ba *BehaviorAnalyzer) RecordInteraction(userID uuid.UUID, originalPrompt, adaptedPrompt, response string, userFeedback *string, responseTime *int) *models.Interaction {
	interaction := &models.Interaction{
		ID:             uuid.New(),
		UserID:         userID,
		OriginalPrompt: originalPrompt,
		AdaptedPrompt:  adaptedPrompt,
		Response:       response,
		UserFeedback:   userFeedback,
		ResponseTime:   responseTime,
		CreatedAt:      time.Now(),
	}
	
	// Analyze feedback if provided
	if userFeedback != nil && *userFeedback != "" {
		analysis := ba.AnalyzeFeedback(*userFeedback)
		feedbackType := analysis.FeedbackType
		interaction.FeedbackType = &feedbackType
	}
	
	return interaction
}

// CalculateTemporalWeight calculates the weight for an interaction based on its age
// Validates Requirements 2.6: Temporal weighting for recent interactions
func (ba *BehaviorAnalyzer) CalculateTemporalWeight(interactionTime time.Time) float64 {
	now := time.Now()
	age := now.Sub(interactionTime)
	
	// Weight decreases exponentially with age
	// Recent interactions (< 1 day) get full weight
	// Interactions older than 30 days get minimal weight
	
	hours := age.Hours()
	
	if hours <= 24 {
		return 1.0 // Full weight for recent interactions
	} else if hours <= 168 { // 1 week
		return 0.8
	} else if hours <= 720 { // 30 days
		return 0.5
	} else {
		return 0.1 // Minimal weight for old interactions
	}
}

// Helper functions
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}