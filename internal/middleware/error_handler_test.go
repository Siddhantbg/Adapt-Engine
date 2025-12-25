package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"user-personalization-engine/internal/errors"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestErrorHandler_AppError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.GET("/test", func(c *gin.Context) {
		appErr := errors.NewUnauthorizedError("Test unauthorized error")
		HandleAppError(c, appErr)
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "UNAUTHORIZED")
	assert.Contains(t, w.Body.String(), "Test unauthorized error")
}

func TestErrorHandler_ValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.POST("/test", func(c *gin.Context) {
		fieldErrors := map[string]string{
			"email": "Invalid email format",
			"name":  "Name is required",
		}
		appErr := errors.NewValidationError("Validation failed", fieldErrors)
		HandleAppError(c, appErr)
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_FAILED")
	assert.Contains(t, w.Body.String(), "field_errors")
}

func TestErrorHandler_DatabaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.GET("/test", func(c *gin.Context) {
		dbErr := DatabaseErrorHandler(assert.AnError, "get user profile")
		HandleAppError(c, dbErr)
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "DATABASE_ERROR")
}

func TestErrorHandler_ExternalServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.GET("/test", func(c *gin.Context) {
		serviceErr := ExternalServiceErrorHandler(assert.AnError, "Gemini API")
		HandleAppError(c, serviceErr)
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "EXTERNAL_SERVICE_ERROR")
}

func TestErrorHandler_Panic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.GET("/test", func(c *gin.Context) {
		panic("test panic")
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
	assert.Contains(t, w.Body.String(), "An unexpected error occurred")
}

func TestAbortWithError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	router.Use(ErrorHandler(DefaultErrorHandlerConfig()))
	
	router.GET("/test", func(c *gin.Context) {
		AbortWithError(c, assert.AnError)
		return // Explicitly return after abort
	})
	
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
}