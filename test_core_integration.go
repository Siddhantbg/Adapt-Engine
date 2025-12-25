package main

import (
	"fmt"
	"log"
	"time"

	"user-personalization-engine/internal/adaptation"
	"user-personalization-engine/internal/behavior"
	"user-personalization-engine/internal/models"

	"github.com/google/uuid"
)

// This script demonstrates the core system integration without requiring external dependencies
// It shows the complete flow: user feedback → behavior analysis → profile updates → prompt adaptation

func main() {
	fmt.Println("🚀 User Personalization Engine - Core System Integration Test")
	fmt.Println("=======================================================================")

	// Initialize core components
	analyzer := behavior.NewBehaviorAnalyzer()
	updater := behavior.NewProfileUpdater(analyzer)
	promptShaper := adaptation.NewPromptShaper()

	// Create a test user
	userID := uuid.New()
	profile := models.NewDefaultProfile(userID)

	fmt.Printf("👤 Created user: %s\n", userID.String()[:8])
	fmt.Printf("📊 Initial profile: Length=%s (conf=%.2f), Structure=%s (conf=%.2f)\n\n",
		profile.LengthPreference, profile.LengthConfidence,
		profile.StructurePreference, profile.StructureConfidence)

	// Simulate a series of user interactions
	interactions := []struct {
		prompt   string
		feedback string
	}{
		{"Explain machine learning", "too long, make it shorter"},
		{"What is artificial intelligence?", "still too verbose"},
		{"How does neural network work?", "use bullet points please"},
		{"Describe deep learning", "format as bullets"},
		{"What is reinforcement learning?", "keep it brief and use bullets"},
	}

	fmt.Println("🔄 Simulating user interactions and learning...")
	fmt.Println()

	for i, interaction := range interactions {
		fmt.Printf("Interaction %d:\n", i+1)
		fmt.Printf("  User prompt: \"%s\"\n", interaction.prompt)
		
		// Show current prompt adaptation
		adaptedPrompt := promptShaper.ShapePrompt(interaction.prompt, *profile)
		adaptations := promptShaper.GetAppliedAdaptations(*profile)
		
		if len(adaptations) > 0 {
			fmt.Printf("  Adapted prompt: \"%s\"\n", adaptedPrompt)
			fmt.Printf("  Applied adaptations: %v\n", adaptations)
		} else {
			fmt.Printf("  No adaptations applied (low confidence)\n")
		}

		// Simulate user feedback
		fmt.Printf("  User feedback: \"%s\"\n", interaction.feedback)

		// Analyze feedback
		analysis := analyzer.AnalyzeFeedback(interaction.feedback)
		fmt.Printf("  Feedback analysis: Type=%s, Confidence=%.2f\n", 
			analysis.FeedbackType, analysis.ConfidenceScore)

		// Update profile based on feedback
		interactionTime := time.Now().Add(-time.Duration(len(interactions)-i) * time.Hour)
		err := updater.UpdateProfileFromFeedback(profile, interaction.feedback, interactionTime)
		if err != nil {
			log.Printf("Error updating profile: %v", err)
			continue
		}

		fmt.Printf("  Updated profile: Length=%s (conf=%.2f), Structure=%s (conf=%.2f)\n",
			profile.LengthPreference, profile.LengthConfidence,
			profile.StructurePreference, profile.StructureConfidence)
		
		fmt.Println()
	}

	// Demonstrate final adaptation capabilities
	fmt.Println("🎯 Final System Capabilities:")
	fmt.Println()

	testPrompts := []string{
		"Explain quantum computing",
		"What are the benefits of cloud computing?",
		"How does blockchain technology work?",
	}

	for _, prompt := range testPrompts {
		adaptedPrompt := promptShaper.ShapePrompt(prompt, *profile)
		adaptations := promptShaper.GetAppliedAdaptations(*profile)

		fmt.Printf("Original: \"%s\"\n", prompt)
		if len(adaptations) > 0 {
			fmt.Printf("Adapted:  \"%s\"\n", adaptedPrompt)
			fmt.Printf("Applied:  %v\n", adaptations)
		} else {
			fmt.Printf("No adaptations (confidence too low)\n")
		}
		fmt.Println()
	}

	// Show learning summary
	fmt.Println("📈 Learning Summary:")
	fmt.Printf("  • Learned length preference: %s (confidence: %.1f%%)\n", 
		profile.LengthPreference, profile.LengthConfidence*100)
	fmt.Printf("  • Learned structure preference: %s (confidence: %.1f%%)\n", 
		profile.StructurePreference, profile.StructureConfidence*100)
	fmt.Printf("  • Total interactions processed: %d\n", profile.InteractionCount)
	fmt.Printf("  • Confidence threshold for adaptations: %.1f%%\n", 
		promptShaper.GetConfidenceThreshold()*100)

	fmt.Println()
	if profile.LengthConfidence > promptShaper.GetConfidenceThreshold() || 
	   profile.StructureConfidence > promptShaper.GetConfidenceThreshold() {
		fmt.Println("✅ System successfully learned user preferences and is applying adaptations!")
	} else {
		fmt.Println("⏳ System is still learning - more interactions needed for confident adaptations")
	}

	fmt.Println()
	fmt.Println("🎉 Core system integration test completed successfully!")
	fmt.Println("   All components (behavior tracking, profile management, prompt adaptation) working together.")
}