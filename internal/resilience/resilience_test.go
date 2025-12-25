package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_BasicOperation(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:               "test",
		FailureThreshold:   2,
		SuccessThreshold:   1,
		Timeout:            100 * time.Millisecond,
		MaxConcurrentCalls: 5,
	}
	
	cb := NewCircuitBreaker(config)
	
	// Test successful execution
	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Test circuit remains closed after success
	if cb.GetState() != StateClosed {
		t.Errorf("Expected circuit to be closed, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_FailureHandling(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:               "test",
		FailureThreshold:   2,
		SuccessThreshold:   1,
		Timeout:            100 * time.Millisecond,
		MaxConcurrentCalls: 5,
	}
	
	cb := NewCircuitBreaker(config)
	testError := errors.New("test error")
	
	// First failure - circuit should remain closed
	err := cb.Execute(context.Background(), func() error {
		return testError
	})
	if err != testError {
		t.Errorf("Expected test error, got %v", err)
	}
	if cb.GetState() != StateClosed {
		t.Errorf("Expected circuit to be closed after first failure, got %v", cb.GetState())
	}
	
	// Second failure - circuit should open
	err = cb.Execute(context.Background(), func() error {
		return testError
	})
	if err != testError {
		t.Errorf("Expected test error, got %v", err)
	}
	if cb.GetState() != StateOpen {
		t.Errorf("Expected circuit to be open after threshold failures, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_OpenState(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:               "test",
		FailureThreshold:   1,
		SuccessThreshold:   1,
		Timeout:            50 * time.Millisecond,
		MaxConcurrentCalls: 5,
	}
	
	cb := NewCircuitBreaker(config)
	
	// Trigger circuit to open
	cb.Execute(context.Background(), func() error {
		return errors.New("failure")
	})
	
	// Verify circuit is open
	if cb.GetState() != StateOpen {
		t.Errorf("Expected circuit to be open, got %v", cb.GetState())
	}
	
	// Calls should be rejected while circuit is open
	err := cb.Execute(context.Background(), func() error {
		t.Error("Function should not be called when circuit is open")
		return nil
	})
	
	if err == nil {
		t.Error("Expected error when circuit is open, got nil")
	}
}

func TestCircuitBreaker_HalfOpenTransition(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:               "test",
		FailureThreshold:   1,
		SuccessThreshold:   1,
		Timeout:            10 * time.Millisecond, // Short timeout for testing
		MaxConcurrentCalls: 5,
	}
	
	cb := NewCircuitBreaker(config)
	
	// Trigger circuit to open
	cb.Execute(context.Background(), func() error {
		return errors.New("failure")
	})
	
	// Wait for timeout
	time.Sleep(15 * time.Millisecond)
	
	// Next call should transition to half-open
	executed := false
	err := cb.Execute(context.Background(), func() error {
		executed = true
		return nil // Success
	})
	
	if err != nil {
		t.Errorf("Expected no error in half-open state, got %v", err)
	}
	if !executed {
		t.Error("Function should have been executed in half-open state")
	}
	
	// Circuit should now be closed after successful execution
	if cb.GetState() != StateClosed {
		t.Errorf("Expected circuit to be closed after successful half-open execution, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_Stats(t *testing.T) {
	config := DefaultConfig("test-stats")
	cb := NewCircuitBreaker(config)
	
	stats := cb.GetStats()
	
	if stats.Name != "test-stats" {
		t.Errorf("Expected name 'test-stats', got %s", stats.Name)
	}
	if stats.State != StateClosed {
		t.Errorf("Expected initial state to be closed, got %v", stats.State)
	}
	if stats.FailureCount != 0 {
		t.Errorf("Expected initial failure count to be 0, got %d", stats.FailureCount)
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:               "test",
		FailureThreshold:   1,
		SuccessThreshold:   1,
		Timeout:            100 * time.Millisecond,
		MaxConcurrentCalls: 5,
	}
	
	cb := NewCircuitBreaker(config)
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("failure")
	})
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected circuit to be open, got %v", cb.GetState())
	}
	
	// Reset circuit
	cb.Reset()
	
	if cb.GetState() != StateClosed {
		t.Errorf("Expected circuit to be closed after reset, got %v", cb.GetState())
	}
	
	stats := cb.GetStats()
	if stats.FailureCount != 0 {
		t.Errorf("Expected failure count to be 0 after reset, got %d", stats.FailureCount)
	}
}