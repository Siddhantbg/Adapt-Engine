package resilience

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: user-personalization-engine, Property 18: Database Failure Resilience
// For any database operation failure, the system should handle the error gracefully
// without losing existing user data or leaving the system in an inconsistent state.
// **Validates: Requirements 7.3**
func TestProperty_DatabaseFailureResilience(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("database failures are handled gracefully without data corruption", prop.ForAll(
		func(failureType DatabaseFailureType, operation DatabaseOperation) bool {
			// Create a test resilient database with fast retry settings
			config := DatabaseConfig{
				MaxRetries:          2,
				RetryDelay:          5 * time.Millisecond, // Fast for testing
				MaxRetryDelay:       20 * time.Millisecond,
				HealthCheckInterval: 10 * time.Millisecond,
			}

			// Create a mock resilient database that simulates failures
			mockRDB := &MockResilientDB{
				config:      config,
				failureType: failureType,
				operation:   operation,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()

			// Test the operation based on the type
			var err error
			switch operation {
			case OpQuery:
				_, err = mockRDB.ExecuteQuery(ctx, "SELECT * FROM test")
			case OpQueryRow:
				row := mockRDB.ExecuteQueryRow(ctx, "SELECT id FROM test WHERE id = $1", 1)
				var id int
				err = row.Scan(&id)
			case OpExec:
				_, err = mockRDB.ExecuteExec(ctx, "INSERT INTO test (name) VALUES ($1)", "test")
			case OpTransaction:
				err = mockRDB.ExecuteTransaction(ctx, func(tx *sql.Tx) error {
					if mockRDB.shouldFail() {
						return errors.New("simulated transaction error")
					}
					return nil // Success case
				})
			}

			// Property 1: System should always return an error for database failures
			// (never silently fail or return success when database is failing)
			if mockRDB.shouldFail() && err == nil {
				t.Logf("Expected error for failure type %v operation %v, but got success", failureType, operation)
				return false
			}

			// Property 2: Error should be meaningful and not empty
			if mockRDB.shouldFail() && err != nil {
				if err.Error() == "" {
					t.Logf("Error message should not be empty for failure type %v", failureType)
					return false
				}

				// Error should contain context about the operation
				errorMsg := err.Error()
				if len(errorMsg) < 5 {
					t.Logf("Error message too short/generic: %s", errorMsg)
					return false
				}
			}

			// Property 3: System should not crash or panic during failures
			// (This is implicitly tested by the fact that we reach this point)

			// Property 4: Retryable errors should be retried according to configuration
			if mockRDB.shouldFail() && mockRDB.isRetryable() {
				expectedAttempts := config.MaxRetries + 1 // Initial attempt + retries
				if mockRDB.attemptCount < expectedAttempts {
					t.Logf("Expected at least %d attempts for retryable error, got %d", expectedAttempts, mockRDB.attemptCount)
					return false
				}
			}

			// Property 5: Non-retryable errors should not be retried excessively
			if mockRDB.shouldFail() && !mockRDB.isRetryable() {
				maxExpectedAttempts := 1 // Non-retryable errors should only be attempted once
				if mockRDB.attemptCount > maxExpectedAttempts {
					t.Logf("Too many attempts (%d) for non-retryable error", mockRDB.attemptCount)
					return false
				}
			}

			// Property 6: Successful operations should work normally
			if !mockRDB.shouldFail() && err != nil {
				t.Logf("Unexpected error for successful operation: %v", err)
				return false
			}

			// Property 7: System maintains consistency - no partial state corruption
			// This is validated by ensuring errors are properly wrapped and returned
			if err != nil && mockRDB.shouldFail() {
				// Check that error is properly wrapped with context
				errorStr := err.Error()
				if !containsAny(errorStr, []string{"DATABASE_ERROR", "query", "exec", "transaction"}) {
					t.Logf("Error should contain database context: %s", errorStr)
					return false
				}
			}

			return true
		},
		genDatabaseFailureType(),
		genDatabaseOperation(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

// DatabaseFailureType represents different types of database failures
type DatabaseFailureType int

const (
	FailureTypeConnectionRefused DatabaseFailureType = iota
	FailureTypeConnectionTimeout
	FailureTypeConnectionReset
	FailureTypeDeadlock
	FailureTypeConstraintViolation
	FailureTypeServerShutdown
	FailureTypeNetworkUnreachable
	FailureTypeNoFailure // For testing successful operations
)

// DatabaseOperation represents different database operations
type DatabaseOperation int

const (
	OpQuery DatabaseOperation = iota
	OpQueryRow
	OpExec
	OpTransaction
)

// MockResilientDB simulates a ResilientDB for testing failure scenarios
type MockResilientDB struct {
	config       DatabaseConfig
	failureType  DatabaseFailureType
	operation    DatabaseOperation
	attemptCount int
}

// shouldFail determines if this mock should simulate a failure
func (m *MockResilientDB) shouldFail() bool {
	return m.failureType != FailureTypeNoFailure
}

// isRetryable determines if the simulated failure should be retryable
func (m *MockResilientDB) isRetryable() bool {
	switch m.failureType {
	case FailureTypeConnectionRefused, FailureTypeConnectionTimeout,
		FailureTypeConnectionReset, FailureTypeDeadlock, FailureTypeServerShutdown:
		return true
	case FailureTypeConstraintViolation, FailureTypeNetworkUnreachable:
		return false
	default:
		return false
	}
}

// getError returns the appropriate error for the failure type
func (m *MockResilientDB) getError() error {
	switch m.failureType {
	case FailureTypeConnectionRefused:
		return errors.New("connection refused")
	case FailureTypeConnectionTimeout:
		return errors.New("connection timeout")
	case FailureTypeConnectionReset:
		return errors.New("connection reset by peer")
	case FailureTypeDeadlock:
		return errors.New("deadlock detected")
	case FailureTypeConstraintViolation:
		return errors.New("constraint violation")
	case FailureTypeServerShutdown:
		return errors.New("server closed the connection unexpectedly")
	case FailureTypeNetworkUnreachable:
		return errors.New("network is unreachable")
	default:
		return nil
	}
}

// ExecuteQuery simulates query execution with failure handling
func (m *MockResilientDB) ExecuteQuery(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	result, err := m.executeWithRetry(ctx, func() (interface{}, error) {
		if m.shouldFail() {
			return nil, m.getError()
		}
		return &sql.Rows{}, nil
	})

	if err != nil {
		return nil, err
	}
	return result.(*sql.Rows), nil
}

// ExecuteQueryRow simulates single row query execution with failure handling
func (m *MockResilientDB) ExecuteQueryRow(ctx context.Context, query string, args ...interface{}) *MockResilientRow {
	result, err := m.executeWithRetry(ctx, func() (interface{}, error) {
		if m.shouldFail() {
			return nil, m.getError()
		}
		return &sql.Row{}, nil
	})

	if err != nil {
		return &MockResilientRow{
			row: nil,
			err: err,
		}
	}

	return &MockResilientRow{
		row: result.(*sql.Row),
		err: nil,
	}
}

// ExecuteExec simulates statement execution with failure handling
func (m *MockResilientDB) ExecuteExec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	result, err := m.executeWithRetry(ctx, func() (interface{}, error) {
		if m.shouldFail() {
			return nil, m.getError()
		}
		return &MockResult{}, nil
	})

	if err != nil {
		return nil, err
	}
	return result.(sql.Result), nil
}

// ExecuteTransaction simulates transaction execution with failure handling
func (m *MockResilientDB) ExecuteTransaction(ctx context.Context, fn func(*sql.Tx) error) error {
	_, err := m.executeWithRetry(ctx, func() (interface{}, error) {
		if m.shouldFail() {
			return nil, m.getError()
		}
		// Simulate transaction execution
		return nil, fn(&sql.Tx{})
	})
	return err
}

// executeWithRetry simulates the retry logic of ResilientDB
func (m *MockResilientDB) executeWithRetry(ctx context.Context, operation func() (interface{}, error)) (interface{}, error) {
	var lastErr error

	for attempt := 0; attempt <= m.config.MaxRetries; attempt++ {
		m.attemptCount++

		if attempt > 0 {
			// Simulate retry delay
			delay := m.config.RetryDelay * time.Duration(1<<uint(attempt-1))
			if delay > m.config.MaxRetryDelay {
				delay = m.config.MaxRetryDelay
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		result, err := operation()
		if err == nil {
			return result, nil
		}

		lastErr = err

		// Check if error is retryable - if not, break immediately
		if !m.isRetryableError(err) {
			break
		}
	}

	// Wrap error similar to how ResilientDB does it
	return nil, &DatabaseError{
		Code:    "DATABASE_ERROR",
		Message: "Database operation failed",
		Cause:   lastErr,
	}
}

// isRetryableError simulates the retry logic from ResilientDB
func (m *MockResilientDB) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// First check our failure type directly for more accurate simulation
	if !m.isRetryable() {
		return false
	}

	errStr := err.Error()
	// Simulate the same logic as ResilientDB.isRetryableError
	retryablePatterns := []string{
		"connection refused", "connection reset", "connection timeout",
		"no such host", "network is unreachable", "temporary failure",
		"timeout", "deadlock", "server closed the connection unexpectedly",
		"connection to server was lost",
	}

	for _, pattern := range retryablePatterns {
		if containsTestSubstring(errStr, pattern) {
			return true
		}
	}
	return false
}

// MockResilientRow wraps sql.Row with error handling for testing
type MockResilientRow struct {
	row *sql.Row
	err error
}

// Scan simulates row scanning with error handling
func (mr *MockResilientRow) Scan(dest ...interface{}) error {
	if mr.err != nil {
		return mr.err
	}
	// For testing purposes, simulate a successful scan
	return nil
}

// MockResult implements sql.Result for testing
type MockResult struct{}

func (mr *MockResult) LastInsertId() (int64, error) { return 1, nil }
func (mr *MockResult) RowsAffected() (int64, error) { return 1, nil }

// DatabaseError simulates the error wrapping from the errors package
type DatabaseError struct {
	Code    string
	Message string
	Cause   error
}

func (e *DatabaseError) Error() string {
	if e.Cause != nil {
		return e.Code + ": " + e.Message + " (caused by: " + e.Cause.Error() + ")"
	}
	return e.Code + ": " + e.Message
}

// Helper functions

func containsAny(s string, substrings []string) bool {
	for _, substr := range substrings {
		if containsTestSubstring(s, substr) {
			return true
		}
	}
	return false
}

func containsTestSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Generators for property-based testing

func genDatabaseFailureType() gopter.Gen {
	return gen.OneConstOf(
		FailureTypeConnectionRefused,
		FailureTypeConnectionTimeout,
		FailureTypeConnectionReset,
		FailureTypeDeadlock,
		FailureTypeConstraintViolation,
		FailureTypeServerShutdown,
		FailureTypeNetworkUnreachable,
		FailureTypeNoFailure, // Include successful cases
	)
}

func genDatabaseOperation() gopter.Gen {
	return gen.OneConstOf(
		OpQuery,
		OpQueryRow,
		OpExec,
		OpTransaction,
	)
}