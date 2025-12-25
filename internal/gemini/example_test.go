package gemini

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

// ExampleClient demonstrates how to use the Gemini client
func ExampleClient() {
	// This example shows how to integrate the Gemini client
	// Note: This requires a real API key to run
	
	config := Config{
		APIKey:     "your-api-key-here",
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}
	
	client := NewClient(config)
	
	ctx := context.Background()
	response, err := client.GenerateContent(ctx, "Explain quantum computing in simple terms")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	
	fmt.Printf("Response: %s\n", response)
}

// TestClientIntegration tests the client with environment variables
// This test is skipped unless GEMINI_API_KEY is set
func TestClientIntegration(t *testing.T) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		t.Skip("Skipping integration test: GEMINI_API_KEY not set")
	}

	config := Config{
		APIKey:     apiKey,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	}
	
	client := NewClient(config)
	
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	
	response, err := client.GenerateContent(ctx, "What is 2+2?")
	if err != nil {
		t.Fatalf("Integration test failed: %v", err)
	}
	
	if response == "" {
		t.Error("Expected non-empty response")
	}
	
	t.Logf("Received response: %s", response)
}