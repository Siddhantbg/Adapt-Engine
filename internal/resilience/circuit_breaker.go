package resilience

import (
	"context"
	"fmt"
	"sync"
	"time"

	"user-personalization-engine/internal/errors"
)

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

func (s CircuitState) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF_OPEN"
	default:
		return "UNKNOWN"
	}
}

// CircuitBreakerConfig holds configuration for a circuit breaker
type CircuitBreakerConfig struct {
	Name               string        // Name of the circuit breaker for logging
	FailureThreshold   int           // Number of failures before opening
	SuccessThreshold   int           // Number of successes needed to close from half-open
	Timeout            time.Duration // How long to wait before trying half-open
	MaxConcurrentCalls int           // Maximum concurrent calls allowed
}

// DefaultConfig returns a default circuit breaker configuration
func DefaultConfig(name string) CircuitBreakerConfig {
	return CircuitBreakerConfig{
		Name:               name,
		FailureThreshold:   5,
		SuccessThreshold:   3,
		Timeout:            30 * time.Second,
		MaxConcurrentCalls: 10,
	}
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config           CircuitBreakerConfig
	state            CircuitState
	failureCount     int
	successCount     int
	lastFailureTime  time.Time
	activeCalls      int
	mutex            sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		config: config,
		state:  StateClosed,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	// Check if we can execute
	if err := cb.beforeCall(); err != nil {
		return err
	}

	// Execute the function
	err := fn()

	// Handle the result
	cb.afterCall(err)

	return err
}

// beforeCall checks if the call should be allowed
func (cb *CircuitBreaker) beforeCall() error {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	// Check concurrent calls limit
	if cb.activeCalls >= cb.config.MaxConcurrentCalls {
		return errors.New(errors.ErrorCodeRateLimit, 
			fmt.Sprintf("Circuit breaker %s: too many concurrent calls", cb.config.Name))
	}

	switch cb.state {
	case StateClosed:
		// Allow the call
		cb.activeCalls++
		return nil

	case StateOpen:
		// Check if timeout has passed
		if time.Since(cb.lastFailureTime) >= cb.config.Timeout {
			// Transition to half-open
			cb.state = StateHalfOpen
			cb.successCount = 0
			cb.activeCalls++
			return nil
		}
		// Circuit is still open
		return errors.NewCircuitOpenError(cb.config.Name)

	case StateHalfOpen:
		// Allow limited calls in half-open state
		if cb.activeCalls == 0 {
			cb.activeCalls++
			return nil
		}
		// Only allow one call at a time in half-open state
		return errors.NewCircuitOpenError(cb.config.Name)

	default:
		return errors.New(errors.ErrorCodeInternalError, 
			fmt.Sprintf("Circuit breaker %s: unknown state", cb.config.Name))
	}
}

// afterCall handles the result of a call
func (cb *CircuitBreaker) afterCall(err error) {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.activeCalls--

	if err != nil {
		cb.onFailure()
	} else {
		cb.onSuccess()
	}
}

// onFailure handles a failed call
func (cb *CircuitBreaker) onFailure() {
	cb.failureCount++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateClosed:
		if cb.failureCount >= cb.config.FailureThreshold {
			cb.state = StateOpen
		}

	case StateHalfOpen:
		// Go back to open state on any failure
		cb.state = StateOpen
		cb.successCount = 0
	}
}

// onSuccess handles a successful call
func (cb *CircuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		// Reset failure count on success
		cb.failureCount = 0

	case StateHalfOpen:
		cb.successCount++
		if cb.successCount >= cb.config.SuccessThreshold {
			// Close the circuit
			cb.state = StateClosed
			cb.failureCount = 0
			cb.successCount = 0
		}
	}
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.state
}

// GetStats returns statistics about the circuit breaker
func (cb *CircuitBreaker) GetStats() CircuitBreakerStats {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()

	return CircuitBreakerStats{
		Name:            cb.config.Name,
		State:           cb.state,
		FailureCount:    cb.failureCount,
		SuccessCount:    cb.successCount,
		ActiveCalls:     cb.activeCalls,
		LastFailureTime: cb.lastFailureTime,
	}
}

// CircuitBreakerStats holds statistics about a circuit breaker
type CircuitBreakerStats struct {
	Name            string        `json:"name"`
	State           CircuitState  `json:"state"`
	FailureCount    int           `json:"failure_count"`
	SuccessCount    int           `json:"success_count"`
	ActiveCalls     int           `json:"active_calls"`
	LastFailureTime time.Time     `json:"last_failure_time"`
}

// Reset resets the circuit breaker to its initial state
func (cb *CircuitBreaker) Reset() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.state = StateClosed
	cb.failureCount = 0
	cb.successCount = 0
	cb.activeCalls = 0
	cb.lastFailureTime = time.Time{}
}