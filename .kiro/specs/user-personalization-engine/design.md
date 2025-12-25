# Design Document: User Personalization Engine

## Overview

The User Personalization Engine is a lightweight adaptation layer that sits between users and the Gemini LLM. It learns user preferences through behavioral observation and automatically shapes prompts to reduce re-prompting friction. The system uses rule-based heuristics rather than machine learning, making it fast, explainable, and suitable for free-tier deployment.

The core insight is that users repeatedly give the same style instructions ("make it shorter", "use bullet points") - we can eliminate this by learning these patterns and applying them automatically.

## Architecture

```mermaid
graph TB
    subgraph "Frontend (Next.js)"
        UI[Chat Interface]
        Auth[Google OAuth]
    end
    
    subgraph "Backend (Go)"
        API[REST API Server]
        BT[Behavior Tracker]
        PE[Personalization Engine]
        RA[Response Adapter]
        AS[Auth Service]
    end
    
    subgraph "External Services"
        GA[Google OAuth]
        GM[Gemini API]
    end
    
    subgraph "Database (PostgreSQL)"
        UT[users table]
        CPT[cognitive_profiles table]
        IT[interactions table]
    end
    
    UI --> API
    Auth --> GA
    API --> AS
    API --> BT
    API --> PE
    PE --> RA
    RA --> GM
    BT --> IT
    PE --> CPT
    AS --> UT
```

### Component Responsibilities

**Frontend (Next.js + Tailwind)**
- Chat interface for user interactions
- Google OAuth integration
- JWT token management
- Real-time response display

**Backend Components**
- **REST API Server**: HTTP request handling, routing, middleware
- **Auth Service**: JWT validation, user identification
- **Behavior Tracker**: Observes and categorizes user interactions
- **Personalization Engine**: Manages cognitive profiles and coordinates adaptation
- **Response Adapter**: Modifies prompts based on user preferences

## Components and Interfaces

### 1. Cognitive Profile Schema

```go
type CognitiveProfile struct {
    UserID           string    `json:"user_id" db:"user_id"`
    LengthPreference string    `json:"length_preference" db:"length_preference"` // "short", "medium", "long"
    StructurePreference string `json:"structure_preference" db:"structure_preference"` // "bullets", "prose", "mixed"
    LengthConfidence float64   `json:"length_confidence" db:"length_confidence"` // 0.0-1.0
    StructureConfidence float64 `json:"structure_confidence" db:"structure_confidence"` // 0.0-1.0
    InteractionCount int       `json:"interaction_count" db:"interaction_count"`
    LastUpdated      time.Time `json:"last_updated" db:"last_updated"`
    CreatedAt        time.Time `json:"created_at" db:"created_at"`
}
```

**Confidence Scoring**: Tracks how certain we are about preferences (0.0 = uncertain, 1.0 = very confident). Starts low and increases with consistent behavior patterns.

### 2. Interaction Tracking Schema

```go
type Interaction struct {
    ID              string    `json:"id" db:"id"`
    UserID          string    `json:"user_id" db:"user_id"`
    OriginalPrompt  string    `json:"original_prompt" db:"original_prompt"`
    AdaptedPrompt   string    `json:"adapted_prompt" db:"adapted_prompt"`
    Response        string    `json:"response" db:"response"`
    UserFeedback    *string   `json:"user_feedback" db:"user_feedback"` // re-prompt text if any
    FeedbackType    *string   `json:"feedback_type" db:"feedback_type"` // "length", "structure", "clarity"
    ResponseTime    int       `json:"response_time" db:"response_time"` // milliseconds
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
```

### 3. Behavior Analysis Engine

```go
type BehaviorAnalyzer struct {
    // Re-prompt pattern detection
    lengthPatterns    map[string]float64 // "shorter" -> -0.3, "longer" -> +0.3
    structurePatterns map[string]string  // "bullet points" -> "bullets"
}

func (ba *BehaviorAnalyzer) AnalyzeFeedback(feedback string) (feedbackType string, adjustment float64) {
    // Rule-based pattern matching for:
    // Length: "shorter", "brief", "concise" vs "longer", "detailed", "explain more"
    // Structure: "bullet points", "list" vs "paragraph", "prose"
    // Returns adjustment values between -1.0 and +1.0
}
```

### 4. Prompt Shaping Strategy

The Response Adapter modifies prompts sent to Gemini based on cognitive profiles:

```go
type PromptShaper struct {
    lengthInstructions map[string]string
    structureInstructions map[string]string
}

func (ps *PromptShaper) ShapePrompt(originalPrompt string, profile CognitiveProfile) string {
    var instructions []string
    
    // Add length instruction based on preference and confidence
    if profile.LengthConfidence > 0.3 {
        instructions = append(instructions, ps.lengthInstructions[profile.LengthPreference])
    }
    
    // Add structure instruction based on preference and confidence  
    if profile.StructureConfidence > 0.3 {
        instructions = append(instructions, ps.structureInstructions[profile.StructurePreference])
    }
    
    // Combine original prompt with personalization instructions
    return fmt.Sprintf("%s\n\nResponse style: %s", originalPrompt, strings.Join(instructions, " "))
}
```

**Instruction Templates**:
- **Length**: 
  - Short: "Keep response concise, under 100 words"
  - Medium: "Provide balanced detail, 100-300 words"  
  - Long: "Give comprehensive explanation with examples"
- **Structure**:
  - Bullets: "Format response as bullet points when appropriate"
  - Prose: "Use paragraph format with flowing narrative"
  - Mixed: "Use the most natural format for the content"

## Data Models

### Database Schema

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Cognitive profiles table  
CREATE TABLE cognitive_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    length_preference VARCHAR(10) DEFAULT 'medium' CHECK (length_preference IN ('short', 'medium', 'long')),
    structure_preference VARCHAR(10) DEFAULT 'mixed' CHECK (structure_preference IN ('bullets', 'prose', 'mixed')),
    length_confidence DECIMAL(3,2) DEFAULT 0.0 CHECK (length_confidence >= 0.0 AND length_confidence <= 1.0),
    structure_confidence DECIMAL(3,2) DEFAULT 0.0 CHECK (structure_confidence >= 0.0 AND structure_confidence <= 1.0),
    interaction_count INTEGER DEFAULT 0,
    last_updated TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Interactions table
CREATE TABLE interactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    original_prompt TEXT NOT NULL,
    adapted_prompt TEXT NOT NULL,
    response TEXT NOT NULL,
    user_feedback TEXT,
    feedback_type VARCHAR(20) CHECK (feedback_type IN ('length', 'structure', 'clarity')),
    response_time INTEGER, -- milliseconds
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_interactions_user_id_created_at ON interactions(user_id, created_at DESC);
CREATE INDEX idx_cognitive_profiles_user_id ON cognitive_profiles(user_id);
```

## API Design

### REST Endpoints

**Base URL**: `/api/v1`

#### 1. Chat Endpoint
```
POST /chat
Authorization: Bearer <jwt_token>
Content-Type: application/json

Request:
{
  "message": "Explain quantum computing",
  "session_id": "optional-session-uuid"
}

Response:
{
  "response": "Quantum computing is...",
  "adapted": true,
  "adaptations_applied": ["length: short", "structure: bullets"],
  "session_id": "session-uuid",
  "response_time_ms": 1250
}
```

#### 2. Profile Management
```
GET /profile
Authorization: Bearer <jwt_token>

Response:
{
  "user_id": "user-uuid",
  "length_preference": "short",
  "structure_preference": "bullets", 
  "length_confidence": 0.75,
  "structure_confidence": 0.60,
  "interaction_count": 42,
  "last_updated": "2024-01-15T10:30:00Z"
}

PUT /profile
Authorization: Bearer <jwt_token>
Content-Type: application/json

Request:
{
  "length_preference": "medium",
  "structure_preference": "prose"
}

Response:
{
  "updated": true,
  "profile": { /* updated profile object */ }
}
```

#### 3. Feedback Endpoint
```
POST /feedback
Authorization: Bearer <jwt_token>
Content-Type: application/json

Request:
{
  "interaction_id": "interaction-uuid",
  "feedback": "too long, make it shorter",
  "feedback_type": "length" // optional, will be auto-detected
}

Response:
{
  "recorded": true,
  "feedback_type": "length",
  "profile_updated": true
}
```

#### 4. Metrics Endpoint (Admin)
```
GET /metrics
Authorization: Bearer <admin_jwt_token>

Response:
{
  "total_users": 1250,
  "avg_reprompt_rate": 0.23,
  "reprompt_rate_trend": -0.05, // negative = improving
  "feedback_categories": {
    "length": 0.45,
    "structure": 0.30, 
    "clarity": 0.25
  }
}
```

### Authentication Flow

1. **Frontend** redirects to Google OAuth
2. **Google** returns authorization code
3. **Backend** exchanges code for Google user info
4. **Backend** creates/updates user record
5. **Backend** issues JWT token with user claims
6. **Frontend** stores JWT for API requests

### Error Response Format

```json
{
  "error": true,
  "code": "INVALID_TOKEN",
  "message": "JWT token is expired or invalid",
  "details": {
    "field": "authorization_header",
    "expected": "Bearer <valid_jwt>"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

After analyzing the acceptance criteria, I've identified several key properties that can be tested. Here are the core correctness properties for the User Personalization Engine:

### Behavior Tracking Properties

**Property 1: Re-prompt Pattern Recognition**
*For any* user feedback containing length adjustment patterns ("shorter", "brief", "longer", "detailed"), the Behavior_Tracker should correctly categorize it as a length preference adjustment with appropriate direction and magnitude.
**Validates: Requirements 1.1, 1.2**

**Property 2: Structure Preference Detection**  
*For any* user feedback containing structure patterns ("bullet points", "list", "paragraph", "prose"), the Behavior_Tracker should correctly categorize it as a structure preference for the appropriate format.
**Validates: Requirements 1.3, 1.4**

**Property 3: Clarification Signal Detection**
*For any* follow-up question indicating confusion or need for clarification, the Behavior_Tracker should record this as indicating insufficient detail in the previous response.
**Validates: Requirements 1.5**

### Profile Management Properties

**Property 4: Default Profile Creation**
*For any* new user ID, creating a cognitive profile should result in the same default neutral state with medium length preference, mixed structure preference, and zero confidence scores.
**Validates: Requirements 2.1**

**Property 5: Profile Update Consistency**
*For any* sequence of behavior observations, profile updates should be deterministic and consistent - the same behavior patterns should always produce the same preference adjustments.
**Validates: Requirements 2.2**

**Property 6: Temporal Weighting**
*For any* set of interactions with different timestamps, recent interactions should have greater impact on preference calculations than older interactions when updating cognitive profiles.
**Validates: Requirements 2.6**

**Property 7: Profile Data Integrity**
*For any* cognitive profile, the length preference should be one of {"short", "medium", "long"} and structure preference should be one of {"bullets", "prose", "mixed"}.
**Validates: Requirements 2.4, 2.5**

### Response Adaptation Properties

**Property 8: Prompt Preservation**
*For any* original user prompt and cognitive profile, the adapted prompt should contain the complete original prompt content plus personalization instructions.
**Validates: Requirements 3.5**

**Property 9: Length Preference Application**
*For any* cognitive profile with high length confidence and short preference, the adapted prompt should contain length constraint instructions.
**Validates: Requirements 3.2**

**Property 10: Structure Preference Application**
*For any* cognitive profile with high structure confidence and bullet preference, the adapted prompt should contain structured formatting instructions.
**Validates: Requirements 3.3**

### Authentication Properties

**Property 11: JWT Token Validity**
*For any* successful authentication, the generated JWT token should be valid, properly signed, and contain the correct user identification claims.
**Validates: Requirements 4.2**

**Property 12: Token Validation Consistency**
*For any* API request, valid JWT tokens should always result in successful user identification, and invalid tokens should always be rejected.
**Validates: Requirements 4.3**

### Data Persistence Properties

**Property 13: Database Schema Compliance**
*For any* data storage operation, user data should be stored in the users table, profiles in cognitive_profiles table, and interactions in interactions table with proper foreign key relationships.
**Validates: Requirements 5.1, 5.2, 5.3**

**Property 14: Data Integrity Enforcement**
*For any* attempt to store invalid data (null required fields, invalid enum values, broken foreign keys), the database should reject the operation and maintain consistency.
**Validates: Requirements 5.5**

### API Properties

**Property 15: Authentication Enforcement**
*For any* API request to protected endpoints, requests without valid authentication tokens should be rejected with appropriate error responses.
**Validates: Requirements 6.4**

**Property 16: JSON Format Consistency**
*For any* API request or response, the data should be valid JSON format with proper content-type headers.
**Validates: Requirements 6.6**

### Error Handling Properties

**Property 17: External Service Failure Handling**
*For any* Gemini API failure or timeout, the system should return an appropriate error message without crashing or corrupting user data.
**Validates: Requirements 7.2**

**Property 18: Database Failure Resilience**
*For any* database operation failure, the system should handle the error gracefully without losing existing user data or leaving the system in an inconsistent state.
**Validates: Requirements 7.3**

### Metrics Properties

**Property 19: Re-prompt Rate Tracking**
*For any* user session with re-prompts, the metrics system should accurately count and track the re-prompt rate per session.
**Validates: Requirements 8.1**

**Property 20: Re-prompt Categorization**
*For any* user re-prompt, the metrics system should correctly categorize it as length, structure, or clarity type based on the content patterns.
**Validates: Requirements 8.3**

## Error Handling

### Error Categories and Responses

**Authentication Errors**
- Invalid JWT token → 401 Unauthorized with clear error message
- Expired token → 401 Unauthorized with token refresh instruction
- Missing token → 401 Unauthorized with authentication requirement

**External Service Errors**
- Gemini API timeout → 503 Service Unavailable with retry suggestion
- Gemini API rate limit → 429 Too Many Requests with backoff instruction
- Gemini API error → 502 Bad Gateway with fallback message

**Database Errors**
- Connection failure → 503 Service Unavailable with retry instruction
- Constraint violation → 400 Bad Request with validation details
- Transaction failure → 500 Internal Server Error with rollback confirmation

**Validation Errors**
- Invalid input format → 400 Bad Request with specific field errors
- Missing required fields → 400 Bad Request with field requirements
- Invalid enum values → 400 Bad Request with allowed values

### Graceful Degradation

When external services fail, the system should:
1. **Gemini API unavailable**: Return cached response patterns or simple acknowledgment
2. **Database temporarily down**: Queue operations in memory for short periods
3. **High load conditions**: Implement basic rate limiting and request queuing

## Testing Strategy

### Dual Testing Approach

The system requires both **unit tests** and **property-based tests** for comprehensive coverage:

**Unit Tests** focus on:
- Specific examples of re-prompt pattern matching
- Edge cases in preference calculation algorithms  
- Integration points between components
- Error conditions and boundary values
- API endpoint behavior with known inputs

**Property-Based Tests** focus on:
- Universal properties that hold across all inputs
- Behavioral consistency across random data sets
- Invariants that must be maintained regardless of input
- Comprehensive input coverage through randomization

### Property-Based Testing Configuration

**Framework**: Use `gopter` for Go property-based testing
**Test Configuration**: Minimum 100 iterations per property test
**Test Tagging**: Each property test must reference its design document property

Tag format: `// Feature: user-personalization-engine, Property X: [property description]`

### Testing Implementation Guidelines

**Behavior Tracking Tests**:
- Generate random re-prompt patterns and verify correct categorization
- Test preference update algorithms with various interaction sequences
- Validate temporal weighting with different timestamp distributions

**Profile Management Tests**:
- Test profile creation with random user IDs
- Verify preference updates with random behavior patterns
- Test confidence score calculations with various interaction histories

**Response Adaptation Tests**:
- Test prompt shaping with random profiles and original prompts
- Verify instruction injection with different preference combinations
- Test prompt preservation across all adaptation scenarios

**Database Tests**:
- Test schema compliance with random valid and invalid data
- Verify referential integrity with various data combinations
- Test constraint enforcement with boundary and invalid values

**API Tests**:
- Test authentication with random valid and invalid tokens
- Verify JSON format consistency across all endpoints
- Test error handling with various failure scenarios

### Test Data Generation

**Smart Generators** should:
- Generate realistic re-prompt patterns based on common user language
- Create valid cognitive profiles within system constraints
- Produce realistic interaction sequences with proper temporal ordering
- Generate edge cases like empty inputs, boundary values, and invalid data

**Example Generator Constraints**:
```go
// Generate realistic re-prompt feedback
func GenRePromptFeedback() gopter.Gen {
    return gopter.OneOf(
        // Length adjustments
        gopter.OneConstOf("shorter", "brief", "concise", "too long"),
        gopter.OneConstOf("longer", "more detail", "explain more", "too brief"),
        // Structure adjustments  
        gopter.OneConstOf("bullet points", "use bullets", "list format"),
        gopter.OneConstOf("paragraph form", "prose", "flowing text"),
        // Clarity requests
        gopter.OneConstOf("clarify", "explain again", "I don't understand"),
    )
}
```

This testing strategy ensures that the User Personalization Engine behaves correctly across all possible inputs while maintaining the specific behaviors required by the acceptance criteria.

<function_calls>
<invoke name="prework">
<parameter name="featureName">user-personalization-engine