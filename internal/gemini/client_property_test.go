package gemini

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Property 17: External Service Failure Handling
// For any Gemini API failure or timeout, the system should return an appropriate error message
// without crashing or corrupting user data.
// Validates: Requirements 7.2
func TestProperty_ExternalServiceFailureHandling(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("API failures return appropriate error messages without crashing", prop.ForAll(
		func(failureType FailureType, prompt string) bool {
			// Create a test server that simulates the failure
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				simulateFailure(w, failureType)
			}))
			defer server.Close()

			// Create client with short timeout for faster testing
			config := Config{
				APIKey:     "test-api-key",
				BaseURL:    server.URL,
				Timeout:    1 * time.Second,
				MaxRetries: 1, // Reduce retries for faster testing
			}
			client := NewClient(config)

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Call GenerateContent and verify it handles the failure appropriately
			response, err := client.GenerateContent(ctx, prompt)

			// Property: Should always return an error for failures
			if err == nil {
				t.Logf("Expected error for failure type %v, but got success with response: %s", failureType, response)
				return false
			}

			// Property: Error message should be appropriate and not empty
			if err.Error() == "" {
				t.Logf("Error message should not be empty for failure type %v", failureType)
				return false
			}

			// Property: Should not crash (if we reach here, it didn't crash)
			// Property: Should not return partial/corrupted data
			if response != "" {
				t.Logf("Response should be empty when error occurs, got: %s", response)
				return false
			}

			// Property: Error should contain meaningful information
			// The key property is that we get an error (not crash) and it's not empty
			errorMsg := strings.ToLower(err.Error())
			
			// Ensure error message is meaningful (not empty or generic)
			if len(errorMsg) < 5 {
				t.Logf("Error message too short/generic for failure type %v: %s", failureType, err.Error())
				return false
			}
			
			// Ensure the error message doesn't indicate success
			if strings.Contains(errorMsg, "success") || strings.Contains(errorMsg, "successful") ||
			   strings.Contains(errorMsg, "completed successfully") {
				t.Logf("Error message should not indicate success for failure type %v: %s", failureType, err.Error())
				return false
			}
			
			// The core property is satisfied: we got an appropriate error without crashing
			// Different failure types may result in different error handling paths, which is fine
			// as long as we get a meaningful error message

			return true
		},
		genFailureType(),
		genPrompt(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// FailureType represents different types of external service failures
type FailureType int

const (
	FailureTypeServerError FailureType = iota
	FailureTypeRateLimit
	FailureTypeTimeout
	FailureTypeNetworkError
	FailureTypeInvalidJSON
)

// simulateFailure simulates different types of API failures
func simulateFailure(w http.ResponseWriter, failureType FailureType) {
	switch failureType {
	case FailureTypeServerError:
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		errorResponse := APIError{
			ErrorInfo: struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Status  string `json:"status"`
			}{
				Code:    500,
				Message: "Internal server error",
				Status:  "INTERNAL",
			},
		}
		json.NewEncoder(w).Encode(errorResponse)

	case FailureTypeRateLimit:
		w.WriteHeader(http.StatusTooManyRequests)
		w.Header().Set("Content-Type", "application/json")
		errorResponse := APIError{
			ErrorInfo: struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Status  string `json:"status"`
			}{
				Code:    429,
				Message: "Rate limit exceeded",
				Status:  "RESOURCE_EXHAUSTED",
			},
		}
		json.NewEncoder(w).Encode(errorResponse)

	case FailureTypeTimeout:
		// Simulate timeout by not responding at all
		// The client will timeout waiting for response
		select {
		case <-time.After(5 * time.Second):
			w.WriteHeader(http.StatusOK)
		}

	case FailureTypeNetworkError:
		// Simulate network error by closing connection immediately
		if hijacker, ok := w.(http.Hijacker); ok {
			conn, _, err := hijacker.Hijack()
			if err == nil {
				conn.Close()
			}
		}

	case FailureTypeInvalidJSON:
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		// Return invalid JSON
		w.Write([]byte(`{"invalid": json response`))
	}
}

// Generator functions for property-based testing

// genFailureType generates different types of failures to test
func genFailureType() gopter.Gen {
	return gen.OneConstOf(
		FailureTypeServerError,
		FailureTypeRateLimit,
		FailureTypeTimeout,
		FailureTypeNetworkError,
		FailureTypeInvalidJSON,
	)
}

// genPrompt generates various prompts to test with
func genPrompt() gopter.Gen {
	return gen.OneConstOf(
		// Simple prompts
		"Hello",
		"What is AI?",
		"Explain quantum computing",
		
		// Empty and edge case prompts
		"",
		" ",
		"\n",
		
		// Long prompts
		strings.Repeat("This is a long prompt. ", 50),
		
		// Special characters
		"Test with special chars: !@#$%^&*()",
		"Unicode test: 你好世界 🌍",
	).SuchThat(func(v interface{}) bool {
		s := v.(string)
		return len(s) < 1000 // Keep prompts reasonable for testing
	})
}