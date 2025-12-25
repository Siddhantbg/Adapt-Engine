package resilience

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"user-personalization-engine/internal/errors"
)

// DatabaseConfig holds configuration for database resilience
type DatabaseConfig struct {
	MaxRetries      int           // Maximum number of retries for failed operations
	RetryDelay      time.Duration // Base delay between retries
	MaxRetryDelay   time.Duration // Maximum delay between retries
	HealthCheckInterval time.Duration // How often to check database health
}

// DefaultDatabaseConfig returns default database resilience configuration
func DefaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		MaxRetries:      3,
		RetryDelay:      100 * time.Millisecond,
		MaxRetryDelay:   5 * time.Second,
		HealthCheckInterval: 30 * time.Second,
	}
}

// ResilientDB wraps a database connection with resilience features
type ResilientDB struct {
	db           *sql.DB
	config       DatabaseConfig
	circuitBreaker *CircuitBreaker
	isHealthy    bool
	lastHealthCheck time.Time
}

// NewResilientDB creates a new resilient database wrapper
func NewResilientDB(db *sql.DB, config DatabaseConfig) *ResilientDB {
	cbConfig := CircuitBreakerConfig{
		Name:               "database",
		FailureThreshold:   5,
		SuccessThreshold:   3,
		Timeout:            30 * time.Second,
		MaxConcurrentCalls: 50,
	}

	return &ResilientDB{
		db:             db,
		config:         config,
		circuitBreaker: NewCircuitBreaker(cbConfig),
		isHealthy:      true,
	}
}

// ExecuteQuery executes a query with resilience features
func (rdb *ResilientDB) ExecuteQuery(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	var rows *sql.Rows
	var err error

	executeErr := rdb.circuitBreaker.Execute(ctx, func() error {
		rows, err = rdb.executeQueryWithRetry(ctx, query, args...)
		return err
	})

	if executeErr != nil {
		return nil, executeErr
	}

	return rows, err
}

// ExecuteQueryRow executes a single row query with resilience features
func (rdb *ResilientDB) ExecuteQueryRow(ctx context.Context, query string, args ...interface{}) *ResilientRow {
	var row *sql.Row
	var err error

	executeErr := rdb.circuitBreaker.Execute(ctx, func() error {
		row, err = rdb.executeQueryRowWithRetry(ctx, query, args...)
		return err
	})

	return &ResilientRow{
		row: row,
		err: executeErr,
	}
}

// ExecuteExec executes a statement with resilience features
func (rdb *ResilientDB) ExecuteExec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	var result sql.Result
	var err error

	executeErr := rdb.circuitBreaker.Execute(ctx, func() error {
		result, err = rdb.executeExecWithRetry(ctx, query, args...)
		return err
	})

	if executeErr != nil {
		return nil, executeErr
	}

	return result, err
}

// ExecuteTransaction executes a function within a database transaction with resilience
func (rdb *ResilientDB) ExecuteTransaction(ctx context.Context, fn func(*sql.Tx) error) error {
	return rdb.circuitBreaker.Execute(ctx, func() error {
		return rdb.executeTransactionWithRetry(ctx, fn)
	})
}

// executeQueryWithRetry executes a query with retry logic
func (rdb *ResilientDB) executeQueryWithRetry(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	var lastErr error

	for attempt := 0; attempt <= rdb.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry with exponential backoff
			delay := rdb.calculateRetryDelay(attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		// Check database health before attempting operation
		if err := rdb.checkHealth(ctx); err != nil {
			lastErr = err
			continue
		}

		rows, err := rdb.db.QueryContext(ctx, query, args...)
		if err == nil {
			return rows, nil
		}

		lastErr = err

		// Check if error is retryable
		if !rdb.isRetryableError(err) {
			break
		}
	}

	return nil, errors.NewDatabaseError(lastErr, fmt.Sprintf("query: %s", query))
}

// executeQueryRowWithRetry executes a single row query with retry logic
func (rdb *ResilientDB) executeQueryRowWithRetry(ctx context.Context, query string, args ...interface{}) (*sql.Row, error) {
	var lastErr error

	for attempt := 0; attempt <= rdb.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := rdb.calculateRetryDelay(attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		if err := rdb.checkHealth(ctx); err != nil {
			lastErr = err
			continue
		}

		row := rdb.db.QueryRowContext(ctx, query, args...)
		// QueryRow doesn't return an error directly, so we return the row
		// The error will be checked when Scan is called
		return row, nil
	}

	return nil, errors.NewDatabaseError(lastErr, fmt.Sprintf("query row: %s", query))
}

// executeExecWithRetry executes a statement with retry logic
func (rdb *ResilientDB) executeExecWithRetry(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	var lastErr error

	for attempt := 0; attempt <= rdb.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := rdb.calculateRetryDelay(attempt)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		if err := rdb.checkHealth(ctx); err != nil {
			lastErr = err
			continue
		}

		result, err := rdb.db.ExecContext(ctx, query, args...)
		if err == nil {
			return result, nil
		}

		lastErr = err

		if !rdb.isRetryableError(err) {
			break
		}
	}

	return nil, errors.NewDatabaseError(lastErr, fmt.Sprintf("exec: %s", query))
}

// executeTransactionWithRetry executes a transaction with retry logic
func (rdb *ResilientDB) executeTransactionWithRetry(ctx context.Context, fn func(*sql.Tx) error) error {
	var lastErr error

	for attempt := 0; attempt <= rdb.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := rdb.calculateRetryDelay(attempt)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		if err := rdb.checkHealth(ctx); err != nil {
			lastErr = err
			continue
		}

		tx, err := rdb.db.BeginTx(ctx, nil)
		if err != nil {
			lastErr = err
			if !rdb.isRetryableError(err) {
				break
			}
			continue
		}

		err = fn(tx)
		if err != nil {
			// Rollback the transaction
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				// Log rollback error but return original error
				fmt.Printf("Warning: failed to rollback transaction: %v\n", rollbackErr)
			}
			lastErr = err
			if !rdb.isRetryableError(err) {
				break
			}
			continue
		}

		// Commit the transaction
		if err := tx.Commit(); err != nil {
			lastErr = err
			if !rdb.isRetryableError(err) {
				break
			}
			continue
		}

		return nil
	}

	return errors.NewDatabaseError(lastErr, "transaction")
}

// checkHealth checks if the database is healthy
func (rdb *ResilientDB) checkHealth(ctx context.Context) error {
	// Only check health if enough time has passed since last check
	if time.Since(rdb.lastHealthCheck) < rdb.config.HealthCheckInterval && rdb.isHealthy {
		return nil
	}

	err := rdb.db.PingContext(ctx)
	rdb.lastHealthCheck = time.Now()
	rdb.isHealthy = (err == nil)

	if err != nil {
		return errors.NewDatabaseError(err, "health check")
	}

	return nil
}

// calculateRetryDelay calculates the delay for a retry attempt with exponential backoff
func (rdb *ResilientDB) calculateRetryDelay(attempt int) time.Duration {
	delay := rdb.config.RetryDelay * time.Duration(1<<uint(attempt-1))
	if delay > rdb.config.MaxRetryDelay {
		delay = rdb.config.MaxRetryDelay
	}
	return delay
}

// isRetryableError determines if a database error is retryable
func (rdb *ResilientDB) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Check for common retryable database errors
	errStr := err.Error()
	
	// Connection errors
	if contains(errStr, "connection refused") ||
		contains(errStr, "connection reset") ||
		contains(errStr, "connection timeout") ||
		contains(errStr, "no such host") ||
		contains(errStr, "network is unreachable") {
		return true
	}

	// Temporary errors
	if contains(errStr, "temporary failure") ||
		contains(errStr, "timeout") ||
		contains(errStr, "deadlock") {
		return true
	}

	// PostgreSQL specific errors
	if contains(errStr, "server closed the connection unexpectedly") ||
		contains(errStr, "connection to server was lost") {
		return true
	}

	return false
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
		    (len(s) > len(substr) && 
		     (s[:len(substr)] == substr || 
		      s[len(s)-len(substr):] == substr || 
		      containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// GetStats returns statistics about the resilient database
func (rdb *ResilientDB) GetStats() DatabaseStats {
	return DatabaseStats{
		IsHealthy:       rdb.isHealthy,
		LastHealthCheck: rdb.lastHealthCheck,
		CircuitBreaker:  rdb.circuitBreaker.GetStats(),
	}
}

// DatabaseStats holds statistics about the resilient database
type DatabaseStats struct {
	IsHealthy       bool                `json:"is_healthy"`
	LastHealthCheck time.Time           `json:"last_health_check"`
	CircuitBreaker  CircuitBreakerStats `json:"circuit_breaker"`
}

// ResilientRow wraps sql.Row with error handling
type ResilientRow struct {
	row *sql.Row
	err error
}

// Scan scans the row into the provided arguments
func (rr *ResilientRow) Scan(dest ...interface{}) error {
	if rr.err != nil {
		return rr.err
	}
	if rr.row == nil {
		return errors.New(errors.ErrorCodeDatabaseError, "no row available")
	}
	return rr.row.Scan(dest...)
}

// GetDB returns the underlying database connection for cases where direct access is needed
func (rdb *ResilientDB) GetDB() *sql.DB {
	return rdb.db
}