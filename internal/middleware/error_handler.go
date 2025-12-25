package middleware

import (
	"fmt"
	"runtime/debug"

	"user-personalization-engine/internal/errors"

	"github.com/gin-gonic/gin"
)

// ErrorHandlerConfig holds configuration for error handling middleware
type ErrorHandlerConfig struct {
	IncludeStackTrace bool // Whether to include stack traces in error responses (dev mode)
	LogErrors         bool // Whether to log errors
}

// DefaultErrorHandlerConfig returns default error handler configuration
func DefaultErrorHandlerConfig() ErrorHandlerConfig {
	return ErrorHandlerConfig{
		IncludeStackTrace: false, // Should be true only in development
		LogErrors:         true,
	}
}

// ErrorHandler creates an error handling middleware
func ErrorHandler(config ErrorHandlerConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use recovery middleware to catch panics
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				if config.LogErrors {
					fmt.Printf("PANIC: %v\n%s\n", err, debug.Stack())
				}

				// Create an internal error response
				appErr := errors.New(errors.ErrorCodeInternalError, "An unexpected error occurred")
				if config.IncludeStackTrace {
					appErr = appErr.WithDetails(map[string]interface{}{
						"panic":      fmt.Sprintf("%v", err),
						"stack_trace": string(debug.Stack()),
					})
				}

				c.JSON(appErr.StatusCode, appErr.ToResponse())
				c.Abort()
			}
		}()

		// Process the request
		c.Next()

		// Handle any errors that occurred during request processing
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// Log the error if configured
			if config.LogErrors {
				fmt.Printf("Request error: %v\n", err)
			}

			// Convert to AppError if not already
			var appErr *errors.AppError
			if ae, ok := err.(*errors.AppError); ok {
				appErr = ae
			} else {
				// Wrap unknown errors
				appErr = errors.Wrap(err, errors.ErrorCodeInternalError, "An error occurred")
			}

			// Add stack trace in development mode
			if config.IncludeStackTrace && appErr.Details == nil {
				appErr = appErr.WithDetails(map[string]interface{}{
					"stack_trace": string(debug.Stack()),
				})
			}

			// Send error response
			c.JSON(appErr.StatusCode, appErr.ToResponse())
			c.Abort()
		}
	}
}

// HandleError is a helper function to handle errors in handlers
func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	// Add error to Gin context so middleware can handle it
	c.Error(err)
}

// HandleAppError is a helper function to handle AppErrors in handlers
func HandleAppError(c *gin.Context, appErr *errors.AppError) {
	if appErr == nil {
		return
	}

	c.Error(appErr)
}

// AbortWithError aborts the request with an error
func AbortWithError(c *gin.Context, err error) {
	HandleError(c, err)
	c.Abort()
}

// AbortWithAppError aborts the request with an AppError
func AbortWithAppError(c *gin.Context, appErr *errors.AppError) {
	HandleAppError(c, appErr)
	c.Abort()
}

// ValidationErrorHandler creates validation errors from Gin binding errors
func ValidationErrorHandler(c *gin.Context, err error) *errors.AppError {
	fieldErrors := make(map[string]string)
	
	// This is a simplified validation error handler
	// In a production system, you might want to parse specific validation errors
	fieldErrors["general"] = err.Error()

	return errors.NewValidationError("Request validation failed", fieldErrors)
}

// DatabaseErrorHandler handles database-related errors
func DatabaseErrorHandler(err error, operation string) *errors.AppError {
	if err == nil {
		return nil
	}

	// Check if it's already an AppError
	if appErr, ok := err.(*errors.AppError); ok {
		return appErr
	}

	// Create a new database error
	return errors.NewDatabaseError(err, operation)
}

// ExternalServiceErrorHandler handles external service errors
func ExternalServiceErrorHandler(err error, service string) *errors.AppError {
	if err == nil {
		return nil
	}

	// Check if it's already an AppError
	if appErr, ok := err.(*errors.AppError); ok {
		return appErr
	}

	// Create a new external service error
	return errors.NewExternalServiceError(err, service)
}