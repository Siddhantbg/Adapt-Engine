package errors

import (
	"fmt"
	"net/http"
	"time"
)

// ErrorCode represents standardized error codes
type ErrorCode string

const (
	// Authentication errors
	ErrorCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrorCodeInvalidToken     ErrorCode = "INVALID_TOKEN"
	ErrorCodeTokenExpired     ErrorCode = "TOKEN_EXPIRED"
	
	// Request validation errors
	ErrorCodeInvalidRequest   ErrorCode = "INVALID_REQUEST"
	ErrorCodeBadRequest       ErrorCode = "BAD_REQUEST"
	ErrorCodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	
	// Database errors
	ErrorCodeDatabaseError    ErrorCode = "DATABASE_ERROR"
	ErrorCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrorCodeConflict         ErrorCode = "CONFLICT"
	
	// External service errors
	ErrorCodeExternalService  ErrorCode = "EXTERNAL_SERVICE_ERROR"
	ErrorCodeGeminiError      ErrorCode = "GEMINI_ERROR"
	ErrorCodeServiceTimeout   ErrorCode = "SERVICE_TIMEOUT"
	ErrorCodeRateLimit        ErrorCode = "RATE_LIMIT"
	
	// Internal errors
	ErrorCodeInternalError    ErrorCode = "INTERNAL_ERROR"
	ErrorCodeCircuitOpen      ErrorCode = "CIRCUIT_OPEN"
)

// AppError represents a standardized application error
type AppError struct {
	Code       ErrorCode   `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
	StatusCode int         `json:"-"`
	Retryable  bool        `json:"-"`
	Cause      error       `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying cause for error wrapping
func (e *AppError) Unwrap() error {
	return e.Cause
}

// IsRetryable returns whether the error is retryable
func (e *AppError) IsRetryable() bool {
	return e.Retryable
}

// ErrorResponse represents the standardized JSON error response
type ErrorResponse struct {
	Error     bool        `json:"error"`
	Code      ErrorCode   `json:"code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// ToResponse converts an AppError to an ErrorResponse
func (e *AppError) ToResponse() ErrorResponse {
	return ErrorResponse{
		Error:     true,
		Code:      e.Code,
		Message:   e.Message,
		Details:   e.Details,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// New creates a new AppError
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: getDefaultStatusCode(code),
		Retryable:  isRetryableByDefault(code),
	}
}

// Newf creates a new AppError with formatted message
func Newf(code ErrorCode, format string, args ...interface{}) *AppError {
	return New(code, fmt.Sprintf(format, args...))
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: getDefaultStatusCode(code),
		Retryable:  isRetryableByDefault(code),
		Cause:      err,
	}
}

// Wrapf wraps an existing error with formatted message
func Wrapf(err error, code ErrorCode, format string, args ...interface{}) *AppError {
	return Wrap(err, code, fmt.Sprintf(format, args...))
}

// WithDetails adds details to an AppError
func (e *AppError) WithDetails(details interface{}) *AppError {
	e.Details = details
	return e
}

// WithStatusCode sets a custom status code
func (e *AppError) WithStatusCode(statusCode int) *AppError {
	e.StatusCode = statusCode
	return e
}

// WithRetryable sets the retryable flag
func (e *AppError) WithRetryable(retryable bool) *AppError {
	e.Retryable = retryable
	return e
}

// getDefaultStatusCode returns the default HTTP status code for an error code
func getDefaultStatusCode(code ErrorCode) int {
	switch code {
	case ErrorCodeUnauthorized, ErrorCodeInvalidToken, ErrorCodeTokenExpired:
		return http.StatusUnauthorized
	case ErrorCodeInvalidRequest, ErrorCodeBadRequest, ErrorCodeValidationFailed:
		return http.StatusBadRequest
	case ErrorCodeNotFound:
		return http.StatusNotFound
	case ErrorCodeConflict:
		return http.StatusConflict
	case ErrorCodeRateLimit:
		return http.StatusTooManyRequests
	case ErrorCodeExternalService, ErrorCodeGeminiError, ErrorCodeServiceTimeout, ErrorCodeCircuitOpen:
		return http.StatusServiceUnavailable
	case ErrorCodeDatabaseError, ErrorCodeInternalError:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// isRetryableByDefault returns whether an error code is retryable by default
func isRetryableByDefault(code ErrorCode) bool {
	switch code {
	case ErrorCodeServiceTimeout, ErrorCodeRateLimit, ErrorCodeExternalService, ErrorCodeDatabaseError:
		return true
	case ErrorCodeCircuitOpen:
		return false // Circuit breaker should handle retry logic
	default:
		return false
	}
}

// Common error constructors for frequently used errors

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(message string) *AppError {
	return New(ErrorCodeUnauthorized, message)
}

// NewValidationError creates a validation error with field details
func NewValidationError(message string, fieldErrors map[string]string) *AppError {
	return New(ErrorCodeValidationFailed, message).WithDetails(map[string]interface{}{
		"field_errors": fieldErrors,
	})
}

// NewDatabaseError creates a database error
func NewDatabaseError(err error, operation string) *AppError {
	return Wrap(err, ErrorCodeDatabaseError, fmt.Sprintf("Database operation failed: %s", operation)).
		WithRetryable(true)
}

// NewExternalServiceError creates an external service error
func NewExternalServiceError(err error, service string) *AppError {
	return Wrap(err, ErrorCodeExternalService, fmt.Sprintf("External service error: %s", service)).
		WithRetryable(true)
}

// NewTimeoutError creates a timeout error
func NewTimeoutError(service string, timeout time.Duration) *AppError {
	return New(ErrorCodeServiceTimeout, fmt.Sprintf("Service timeout: %s (timeout: %v)", service, timeout)).
		WithRetryable(true)
}

// NewCircuitOpenError creates a circuit breaker open error
func NewCircuitOpenError(service string) *AppError {
	return New(ErrorCodeCircuitOpen, fmt.Sprintf("Circuit breaker is open for service: %s", service)).
		WithRetryable(false)
}