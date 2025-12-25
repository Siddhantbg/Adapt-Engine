package gemini

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	config := Config{
		APIKey:     "test-key",
		BaseURL:    "https://test.example.com",
		Timeout:    10 * time.Second,
		MaxRetries: 2,
	}

	client := NewClient(config)

	if client.apiKey != "test-key" {
		t.Errorf("Expected API key 'test-key', got '%s'", client.apiKey)
	}
	if client.baseURL != "https://test.example.com" {
		t.Errorf("Expected base URL 'https://test.example.com', got '%s'", client.baseURL)
	}
	if client.maxRetries != 2 {
		t.Errorf("Expected max retries 2, got %d", client.maxRetries)
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Errorf("Expected timeout 10s, got %v", client.httpClient.Timeout)
	}
}

func TestNewClientDefaults(t *testing.T) {
	config := Config{
		APIKey: "test-key",
	}

	client := NewClient(config)

	expectedBaseURL := "https://generativelanguage.googleapis.com/v1beta"
	if client.baseURL != expectedBaseURL {
		t.Errorf("Expected default base URL '%s', got '%s'", expectedBaseURL, client.baseURL)
	}
	if client.maxRetries != 3 {
		t.Errorf("Expected default max retries 3, got %d", client.maxRetries)
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", client.httpClient.Timeout)
	}
}

func TestGenerateContentSuccess(t *testing.T) {
	// Create a test server that returns a successful response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if !strings.Contains(r.URL.Path, "/models/gemini-pro:generateContent") {
			t.Errorf("Expected path to contain '/models/gemini-pro:generateContent', got %s", r.URL.Path)
		}

		// Verify API key in query params
		if r.URL.Query().Get("key") != "test-api-key" {
			t.Errorf("Expected API key 'test-api-key', got '%s'", r.URL.Query().Get("key"))
		}

		// Return successful response
		response := GenerateContentResponse{
			Candidates: []Candidate{
				{
					Content: Content{
						Parts: []Part{
							{Text: "This is a generated response"},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}
	client := NewClient(config)

	ctx := context.Background()
	result, err := client.GenerateContent(ctx, "Test prompt")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result != "This is a generated response" {
		t.Errorf("Expected 'This is a generated response', got '%s'", result)
	}
}

func TestGenerateContentAPIError(t *testing.T) {
	// Create a test server that returns an API error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		errorResponse := APIError{
			ErrorInfo: struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Status  string `json:"status"`
			}{
				Code:    400,
				Message: "Invalid request",
				Status:  "INVALID_ARGUMENT",
			},
		}
		json.NewEncoder(w).Encode(errorResponse)
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}
	client := NewClient(config)

	ctx := context.Background()
	_, err := client.GenerateContent(ctx, "Test prompt")

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	// Check if the error contains an APIError
	if !strings.Contains(err.Error(), "Gemini API error 400") {
		t.Fatalf("Expected APIError with code 400, got: %v", err)
	}
}

func TestGenerateContentEmptyResponse(t *testing.T) {
	// Create a test server that returns an empty response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := GenerateContentResponse{
			Candidates: []Candidate{}, // Empty candidates
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		BaseURL: server.URL,
		Timeout: 5 * time.Second,
	}
	client := NewClient(config)

	ctx := context.Background()
	_, err := client.GenerateContent(ctx, "Test prompt")

	if err == nil {
		t.Fatal("Expected error for empty response, got nil")
	}
	if !strings.Contains(err.Error(), "no content generated") {
		t.Errorf("Expected error about no content generated, got '%s'", err.Error())
	}
}

func TestIsRetryableError(t *testing.T) {
	client := &Client{}

	// Test retryable API errors
	serverError := &APIError{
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
	if !client.isRetryableError(serverError) {
		t.Error("Expected 500 error to be retryable")
	}

	rateLimitError := &APIError{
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
	if !client.isRetryableError(rateLimitError) {
		t.Error("Expected 429 error to be retryable")
	}

	// Test non-retryable API error
	clientError := &APIError{
		ErrorInfo: struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Status  string `json:"status"`
		}{
			Code:    400,
			Message: "Bad request",
			Status:  "INVALID_ARGUMENT",
		},
	}
	if client.isRetryableError(clientError) {
		t.Error("Expected 400 error to not be retryable")
	}

	// Test context errors
	if !client.isRetryableError(context.DeadlineExceeded) {
		t.Error("Expected context deadline exceeded to be retryable")
	}
	if !client.isRetryableError(context.Canceled) {
		t.Error("Expected context canceled to be retryable")
	}
}

func TestGenerateContentRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Return server error for first two attempts
			w.WriteHeader(http.StatusInternalServerError)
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
			return
		}

		// Return success on third attempt
		response := GenerateContentResponse{
			Candidates: []Candidate{
				{
					Content: Content{
						Parts: []Part{
							{Text: "Success after retry"},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		APIKey:     "test-api-key",
		BaseURL:    server.URL,
		Timeout:    5 * time.Second,
		MaxRetries: 3,
	}
	client := NewClient(config)

	ctx := context.Background()
	result, err := client.GenerateContent(ctx, "Test prompt")

	if err != nil {
		t.Fatalf("Expected success after retry, got error: %v", err)
	}
	if result != "Success after retry" {
		t.Errorf("Expected 'Success after retry', got '%s'", result)
	}
	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}