package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"user-personalization-engine/internal/auth"
	"user-personalization-engine/internal/behavior"
	"user-personalization-engine/internal/config"
	"user-personalization-engine/internal/models"
	"user-personalization-engine/internal/adaptation"
	"user-personalization-engine/internal/gemini"
	"user-personalization-engine/internal/metrics"
	"user-personalization-engine/internal/errors"
	"user-personalization-engine/internal/middleware"
	"user-personalization-engine/internal/resilience"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Server represents the HTTP server
type Server struct {
	config             *config.Config
	db                 *sql.DB
	resilientDB        *resilience.ResilientDB
	router             *gin.Engine
	authService        *auth.Service
	behaviorService    *behavior.Service
	profileService     *models.CognitiveProfileService
	promptShaper       *adaptation.PromptShaper
	geminiClient       *resilience.ResilientGeminiClient
	metricsService     *metrics.Service
}

// New creates a new server instance
func New(cfg *config.Config, db *sql.DB) *Server {
	// Set Gin mode based on environment
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Create resilient database wrapper
	resilientDB := resilience.NewResilientDB(db, resilience.DefaultDatabaseConfig())

	// Initialize services
	authService := auth.New(cfg, db)
	behaviorService := behavior.NewService(db)
	profileService := models.NewCognitiveProfileService(db)
	promptShaper := adaptation.NewPromptShaper()
	metricsService := metrics.NewService(db)
	
	// Set up metrics service in behavior service
	behaviorService.SetMetricsService(metricsService)
	
	// Initialize Gemini client with resilience
	geminiClient := gemini.NewClient(gemini.Config{
		APIKey:     cfg.GeminiAPI.APIKey,
		BaseURL:    cfg.GeminiAPI.BaseURL,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
	})
	resilientGeminiClient := resilience.NewResilientGeminiClient(geminiClient)

	server := &Server{
		config:             cfg,
		db:                 db,
		resilientDB:        resilientDB,
		router:             router,
		authService:        authService,
		behaviorService:    behaviorService,
		profileService:     profileService,
		promptShaper:       promptShaper,
		geminiClient:       resilientGeminiClient,
		metricsService:     metricsService,
	}

	server.setupMiddleware()
	server.setupRoutes()
	return server
}

// Start starts the HTTP server
func (s *Server) Start() error {
	return s.router.Run(":" + s.config.Port)
}

// setupMiddleware configures all middleware
func (s *Server) setupMiddleware() {
	// Enhanced error handling middleware
	errorConfig := middleware.DefaultErrorHandlerConfig()
	// Enable stack traces in development (you can make this configurable)
	// errorConfig.IncludeStackTrace = true
	s.router.Use(middleware.ErrorHandler(errorConfig))

	// Request logging middleware
	s.router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))

	// CORS middleware
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "https://localhost:3000"}, // Frontend URLs
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}

// ChatRequest represents a chat request
type ChatRequest struct {
	Message   string `json:"message" binding:"required"`
	SessionID string `json:"session_id,omitempty"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Response            string   `json:"response"`
	Adapted             bool     `json:"adapted"`
	AdaptationsApplied  []string `json:"adaptations_applied"`
	SessionID           string   `json:"session_id"`
	ResponseTimeMs      int64    `json:"response_time_ms"`
}

// chatHandler handles POST /api/v1/chat requests
// Validates Requirements 6.1: Chat endpoint with behavior tracking, profile lookup, and response adaptation
func (s *Server) chatHandler(c *gin.Context) {
	startTime := time.Now()
	
	// Get user ID from authentication context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		middleware.AbortWithAppError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	userIDString, ok := userIDStr.(string)
	if !ok {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Parse string to UUID
	userUUID, err := uuid.Parse(userIDString)
	if err != nil {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Parse request
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithAppError(c, middleware.ValidationErrorHandler(c, err))
		return
	}

	// Generate session ID if not provided
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	// Get or create user's cognitive profile with error handling
	profile, err := s.profileService.GetOrCreateProfile(userUUID)
	if err != nil {
		middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "get user profile"))
		return
	}

	// Adapt prompt based on user preferences
	adaptedPrompt := s.promptShaper.ShapePrompt(req.Message, *profile)
	adaptationsApplied := s.promptShaper.GetAppliedAdaptations(*profile)
	adapted := len(adaptationsApplied) > 0

	// Generate response using resilient Gemini API client
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	response, err := s.geminiClient.GenerateContent(ctx, adaptedPrompt)
	if err != nil {
		// The resilient client already wraps errors appropriately
		middleware.AbortWithError(c, err)
		return
	}

	// Calculate response time
	responseTime := time.Since(startTime)
	responseTimeMs := int(responseTime.Milliseconds())

	// Record interaction for behavior tracking with session metrics
	_, err = s.behaviorService.ProcessInteractionWithSession(
		userUUID,
		sessionID,
		req.Message,
		adaptedPrompt,
		response,
		nil, // No feedback yet
		&responseTimeMs,
	)
	if err != nil {
		// Log error but don't fail the request - this is non-critical
		fmt.Printf("Warning: failed to record interaction: %v\n", err)
	}

	// Return response
	c.JSON(http.StatusOK, ChatResponse{
		Response:           response,
		Adapted:            adapted,
		AdaptationsApplied: adaptationsApplied,
		SessionID:          sessionID,
		ResponseTimeMs:     responseTime.Milliseconds(),
	})
}

// ProfileResponse represents a profile response
type ProfileResponse struct {
	UserID              string    `json:"user_id"`
	LengthPreference    string    `json:"length_preference"`
	StructurePreference string    `json:"structure_preference"`
	LengthConfidence    float64   `json:"length_confidence"`
	StructureConfidence float64   `json:"structure_confidence"`
	InteractionCount    int       `json:"interaction_count"`
	LastUpdated         time.Time `json:"last_updated"`
}

// ProfileUpdateRequest represents a profile update request
type ProfileUpdateRequest struct {
	LengthPreference    string `json:"length_preference" binding:"omitempty,oneof=short medium long"`
	StructurePreference string `json:"structure_preference" binding:"omitempty,oneof=bullets prose mixed"`
}

// ProfileUpdateResponse represents a profile update response
type ProfileUpdateResponse struct {
	Updated bool            `json:"updated"`
	Profile ProfileResponse `json:"profile"`
}

// getProfileHandler handles GET /api/v1/profile requests
// Validates Requirements 6.2: Profile retrieval endpoint
func (s *Server) getProfileHandler(c *gin.Context) {
	// Get user ID from authentication context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		middleware.AbortWithAppError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	userIDString, ok := userIDStr.(string)
	if !ok {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Parse string to UUID
	userUUID, err := uuid.Parse(userIDString)
	if err != nil {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Get user's cognitive profile with error handling
	profile, err := s.profileService.GetOrCreateProfile(userUUID)
	if err != nil {
		middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "get user profile"))
		return
	}

	// Return profile
	c.JSON(http.StatusOK, ProfileResponse{
		UserID:              profile.UserID.String(),
		LengthPreference:    profile.LengthPreference,
		StructurePreference: profile.StructurePreference,
		LengthConfidence:    profile.LengthConfidence,
		StructureConfidence: profile.StructureConfidence,
		InteractionCount:    profile.InteractionCount,
		LastUpdated:         profile.LastUpdated,
	})
}

// updateProfileHandler handles PUT /api/v1/profile requests
// Validates Requirements 6.3: Profile manual adjustment endpoint
func (s *Server) updateProfileHandler(c *gin.Context) {
	// Get user ID from authentication context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		middleware.AbortWithAppError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	userIDString, ok := userIDStr.(string)
	if !ok {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Parse string to UUID
	userUUID, err := uuid.Parse(userIDString)
	if err != nil {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeInternalError, "Invalid user ID format"))
		return
	}

	// Parse request
	var req ProfileUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithAppError(c, middleware.ValidationErrorHandler(c, err))
		return
	}

	// Get user's current cognitive profile
	profile, err := s.profileService.GetOrCreateProfile(userUUID)
	if err != nil {
		middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "get user profile"))
		return
	}

	// Update profile with provided values
	updated := false
	if req.LengthPreference != "" && req.LengthPreference != profile.LengthPreference {
		profile.LengthPreference = req.LengthPreference
		// Set high confidence for manual adjustments
		profile.LengthConfidence = 0.9
		updated = true
	}

	if req.StructurePreference != "" && req.StructurePreference != profile.StructurePreference {
		profile.StructurePreference = req.StructurePreference
		// Set high confidence for manual adjustments
		profile.StructureConfidence = 0.9
		updated = true
	}

	// Save updated profile if changes were made
	if updated {
		err = s.profileService.UpdateProfile(profile)
		if err != nil {
			middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "update user profile"))
			return
		}
	}

	// Return updated profile
	c.JSON(http.StatusOK, ProfileUpdateResponse{
		Updated: updated,
		Profile: ProfileResponse{
			UserID:              profile.UserID.String(),
			LengthPreference:    profile.LengthPreference,
			StructurePreference: profile.StructurePreference,
			LengthConfidence:    profile.LengthConfidence,
			StructureConfidence: profile.StructureConfidence,
			InteractionCount:    profile.InteractionCount,
			LastUpdated:         profile.LastUpdated,
		},
	})
}

// FeedbackRequest represents a feedback request
type FeedbackRequest struct {
	InteractionID string `json:"interaction_id" binding:"required"`
	Feedback      string `json:"feedback" binding:"required"`
	FeedbackType  string `json:"feedback_type,omitempty"` // Optional, will be auto-detected if not provided
	SessionID     string `json:"session_id,omitempty"`    // Optional, for metrics tracking
}

// FeedbackResponse represents a feedback response
type FeedbackResponse struct {
	Recorded       bool   `json:"recorded"`
	FeedbackType   string `json:"feedback_type"`
	ProfileUpdated bool   `json:"profile_updated"`
}

// feedbackHandler handles POST /api/v1/feedback requests
// Validates Requirements 1.6: Feedback endpoint integration with behavior tracking
func (s *Server) feedbackHandler(c *gin.Context) {
	// Get user ID from authentication context (for authentication validation)
	_, exists := c.Get("user_id")
	if !exists {
		middleware.AbortWithAppError(c, errors.NewUnauthorizedError("User not authenticated"))
		return
	}

	// Parse request
	var req FeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithAppError(c, middleware.ValidationErrorHandler(c, err))
		return
	}

	// Parse interaction ID
	interactionUUID, err := uuid.Parse(req.InteractionID)
	if err != nil {
		middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeBadRequest, "Invalid interaction ID format"))
		return
	}

	// Process feedback through behavior service with session tracking
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = "default-session" // Fallback for requests without session ID
	}
	
	err = s.behaviorService.ProcessFeedbackWithSession(interactionUUID, sessionID, req.Feedback)
	if err != nil {
		// Check if it's a "not found" error
		if err.Error() == "sql: no rows in result set" {
			middleware.AbortWithAppError(c, errors.New(errors.ErrorCodeNotFound, "Interaction not found"))
			return
		}

		middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "process feedback"))
		return
	}

	// Get the feedback type that was determined by the behavior analyzer
	// For now, we'll return a simple success response
	// In a more sophisticated implementation, we could return the actual detected type
	feedbackType := req.FeedbackType
	if feedbackType == "" {
		// Auto-detect feedback type based on content
		// This is a simplified detection - the behavior service does the real analysis
		if containsLengthKeywords(req.Feedback) {
			feedbackType = "length"
		} else if containsStructureKeywords(req.Feedback) {
			feedbackType = "structure"
		} else {
			feedbackType = "clarity"
		}
	}

	// Return success response
	c.JSON(http.StatusOK, FeedbackResponse{
		Recorded:       true,
		FeedbackType:   feedbackType,
		ProfileUpdated: true,
	})
}

// Helper functions for feedback type detection
func containsLengthKeywords(feedback string) bool {
	lengthKeywords := []string{"shorter", "longer", "brief", "detailed", "concise", "expand", "too long", "too short"}
	feedbackLower := strings.ToLower(feedback)
	for _, keyword := range lengthKeywords {
		if strings.Contains(feedbackLower, keyword) {
			return true
		}
	}
	return false
}

func containsStructureKeywords(feedback string) bool {
	structureKeywords := []string{"bullet", "list", "paragraph", "prose", "format", "structure", "points"}
	feedbackLower := strings.ToLower(feedback)
	for _, keyword := range structureKeywords {
		if strings.Contains(feedbackLower, keyword) {
			return true
		}
	}
	return false
}

// MetricsResponse represents the metrics API response
// Validates Requirements 8.4: Aggregated metrics without exposing individual user data
type MetricsResponse struct {
	TotalUsers         int                `json:"total_users"`
	AvgRePromptRate    float64            `json:"avg_reprompt_rate"`
	RePromptRateTrend  float64            `json:"reprompt_rate_trend"` // negative = improving
	FeedbackCategories map[string]float64 `json:"feedback_categories"`
	TimeRange          string             `json:"time_range"`
	GeneratedAt        time.Time          `json:"generated_at"`
}

// metricsHandler handles GET /api/v1/metrics requests
// Validates Requirements 8.4: Metrics API endpoint with privacy protection
func (s *Server) metricsHandler(c *gin.Context) {
	// For now, this is a simple implementation without admin authentication
	// In production, this should require admin privileges
	
	// Parse query parameters for time range (optional)
	daysParam := c.DefaultQuery("days", "30") // Default to last 30 days
	var days int
	if _, err := fmt.Sscanf(daysParam, "%d", &days); err != nil || days <= 0 {
		days = 30
	}
	
	// Limit maximum range to prevent performance issues
	if days > 365 {
		days = 365
	}
	
	// Calculate time range
	endTime := time.Now()
	startTime := endTime.AddDate(0, 0, -days)
	timeRange := metrics.TimeRange{
		StartTime: startTime,
		EndTime:   endTime,
	}
	
	// Get aggregated metrics with error handling
	aggregatedMetrics, err := s.metricsService.GetAggregatedMetrics(timeRange)
	if err != nil {
		middleware.AbortWithAppError(c, middleware.DatabaseErrorHandler(err, "get aggregated metrics"))
		return
	}
	
	// Format time range for response
	timeRangeStr := fmt.Sprintf("Last %d days (%s to %s)", 
		days, 
		startTime.Format("2006-01-02"), 
		endTime.Format("2006-01-02"))
	
	// Return aggregated metrics (no individual user data exposed)
	response := MetricsResponse{
		TotalUsers:         aggregatedMetrics.TotalUsers,
		AvgRePromptRate:    aggregatedMetrics.AvgRePromptRate,
		RePromptRateTrend:  aggregatedMetrics.RePromptRateTrend,
		FeedbackCategories: aggregatedMetrics.FeedbackCategories,
		TimeRange:          timeRangeStr,
		GeneratedAt:        aggregatedMetrics.GeneratedAt,
	}
	
	c.JSON(http.StatusOK, response)
}

// healthHandler provides a simple health check
func (s *Server) healthHandler(c *gin.Context) {
	// Basic health check - just return that the service is running
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "user-personalization-engine",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// detailedHealthHandler provides detailed health information including circuit breaker status
func (s *Server) detailedHealthHandler(c *gin.Context) {
	// Check database health
	dbStats := s.resilientDB.GetStats()
	
	// Check Gemini client circuit breaker status
	geminiStats := s.geminiClient.GetStats()
	
	// Determine overall health
	overallHealth := "healthy"
	if !dbStats.IsHealthy {
		overallHealth = "degraded"
	}
	if geminiStats.State == resilience.StateOpen {
		if overallHealth == "healthy" {
			overallHealth = "degraded"
		}
	}
	
	response := gin.H{
		"status":    overallHealth,
		"service":   "user-personalization-engine",
		"timestamp": time.Now().Format(time.RFC3339),
		"components": gin.H{
			"database": gin.H{
				"status":            map[bool]string{true: "healthy", false: "unhealthy"}[dbStats.IsHealthy],
				"last_health_check": dbStats.LastHealthCheck.Format(time.RFC3339),
				"circuit_breaker": gin.H{
					"state":         dbStats.CircuitBreaker.State.String(),
					"failure_count": dbStats.CircuitBreaker.FailureCount,
					"active_calls":  dbStats.CircuitBreaker.ActiveCalls,
				},
			},
			"gemini_api": gin.H{
				"circuit_breaker": gin.H{
					"state":         geminiStats.State.String(),
					"failure_count": geminiStats.FailureCount,
					"active_calls":  geminiStats.ActiveCalls,
				},
			},
		},
	}
	
	// Set appropriate HTTP status based on health
	statusCode := http.StatusOK
	if overallHealth == "degraded" {
		statusCode = http.StatusServiceUnavailable
	}
	
	c.JSON(statusCode, response)
}

// setupRoutes configures all the routes
func (s *Server) setupRoutes() {
	// Health check endpoint with resilience status
	s.router.GET("/health", s.healthHandler)

	// Detailed health check with circuit breaker status (for monitoring)
	s.router.GET("/health/detailed", s.detailedHealthHandler)

	// Authentication routes
	auth := s.router.Group("/auth")
	{
		auth.GET("/google/login", s.authService.LoginHandler)
		auth.GET("/google/callback", s.authService.CallbackHandler)
		auth.POST("/logout", s.authService.LogoutHandler)
		auth.GET("/validate", s.authService.AuthMiddleware(), s.authService.ValidateTokenHandler)
		auth.GET("/profile", s.authService.AuthMiddleware(), s.authService.ProfileHandler)
	}

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		// Protected routes that require authentication
		protected := v1.Group("")
		protected.Use(s.authService.AuthMiddleware())
		{
			// Chat endpoint
			protected.POST("/chat", s.chatHandler)
			
			// Profile management endpoints
			protected.GET("/profile", s.getProfileHandler)
			protected.PUT("/profile", s.updateProfileHandler)
			
			// Feedback endpoint
			protected.POST("/feedback", s.feedbackHandler)
			
			// Metrics endpoint (for now, accessible to all authenticated users)
			// In production, this should be restricted to admin users
			protected.GET("/metrics", s.metricsHandler)
		}

		// Public routes (no authentication required)
		// Example: v1.GET("/public-info", s.publicInfoHandler)
	}
}