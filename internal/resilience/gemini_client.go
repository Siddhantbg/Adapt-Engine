package resilience

import (
	"context"
	"time"

	"user-personalization-engine/internal/errors"
	"user-personalization-engine/internal/gemini"
)

// ResilientGeminiClient wraps the Gemini client with resilience features
type ResilientGeminiClient struct {
	client         *gemini.Client
	circuitBreaker *CircuitBreaker
}

// NewResilientGeminiClient creates a new resilient Gemini client
func NewResilientGeminiClient(client *gemini.Client) *ResilientGeminiClient {
	cbConfig := CircuitBreakerConfig{
		Name:               "gemini-api",
		FailureThreshold:   3, // Open after 3 failures
		SuccessThreshold:   2, // Close after 2 successes
		Timeout:            60 * time.Second, // Wait 1 minute before trying again
		MaxConcurrentCalls: 10, // Limit concurrent calls to Gemini
	}

	return &ResilientGeminiClient{
		client:         client,
		circuitBreaker: NewCircuitBreaker(cbConfig),
	}
}

// GenerateContent generates content with circuit breaker protection
func (rgc *ResilientGeminiClient) GenerateContent(ctx context.Context, prompt string) (string, error) {
	var response string
	var err error

	executeErr := rgc.circuitBreaker.Execute(ctx, func() error {
		response, err = rgc.client.GenerateContent(ctx, prompt)
		
		// Classify errors for circuit breaker decision
		if err != nil {
			// Check if it's a retryable error that should open the circuit
			if rgc.isCircuitBreakerError(err) {
				return err
			}
			// Non-retryable errors (like invalid API key) shouldn't open the circuit
			return nil
		}
		
		return nil
	})

	// If circuit breaker prevented execution
	if executeErr != nil {
		return "", executeErr
	}

	// If the original call failed with a non-circuit-breaker error
	if err != nil {
		return "", rgc.wrapGeminiError(err)
	}

	return response, nil
}

// isCircuitBreakerError determines if an error should trigger circuit breaker logic
func (rgc *ResilientGeminiClient) isCircuitBreakerError(err error) bool {
	if err == nil {
		return false
	}

	// Check for Gemini API errors that indicate service issues
	if apiErr, ok := err.(*gemini.APIError); ok {
		// Server errors and rate limiting should open circuit
		return apiErr.ErrorInfo.Code >= 500 || apiErr.ErrorInfo.Code == 429
	}

	// Network errors and timeouts should open circuit
	errStr := err.Error()
	return contains(errStr, "timeout") ||
		   contains(errStr, "connection refused") ||
		   contains(errStr, "connection reset") ||
		   contains(errStr, "no such host") ||
		   contains(errStr, "network is unreachable") ||
		   errStr == "context deadline exceeded"
}

// wrapGeminiError wraps Gemini errors with appropriate error types
func (rgc *ResilientGeminiClient) wrapGeminiError(err error) error {
	if apiErr, ok := err.(*gemini.APIError); ok {
		switch apiErr.ErrorInfo.Code {
		case 401, 403:
			return errors.Wrap(err, errors.ErrorCodeUnauthorized, "Gemini API authentication failed")
		case 429:
			return errors.Wrap(err, errors.ErrorCodeRateLimit, "Gemini API rate limit exceeded")
		case 400:
			return errors.Wrap(err, errors.ErrorCodeBadRequest, "Invalid request to Gemini API")
		default:
			if apiErr.ErrorInfo.Code >= 500 {
				return errors.Wrap(err, errors.ErrorCodeExternalService, "Gemini API server error")
			}
			return errors.Wrap(err, errors.ErrorCodeGeminiError, "Gemini API error")
		}
	}

	// Handle timeout errors
	if err.Error() == "context deadline exceeded" {
		return errors.NewTimeoutError("Gemini API", 30*time.Second)
	}

	// Handle network errors
	errStr := err.Error()
	if contains(errStr, "timeout") ||
		contains(errStr, "connection") ||
		contains(errStr, "network") {
		return errors.NewExternalServiceError(err, "Gemini API")
	}

	// Default to external service error
	return errors.NewExternalServiceError(err, "Gemini API")
}

// GetStats returns statistics about the resilient Gemini client
func (rgc *ResilientGeminiClient) GetStats() CircuitBreakerStats {
	return rgc.circuitBreaker.GetStats()
}

// Reset resets the circuit breaker (useful for testing or manual recovery)
func (rgc *ResilientGeminiClient) Reset() {
	rgc.circuitBreaker.Reset()
}