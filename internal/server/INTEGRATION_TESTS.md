# Integration Tests for Task 12.2

This document describes the integration tests implemented for Task 12.2: "Write integration tests".

## Overview

The integration tests validate the complete system integration with real database and API calls, covering three main areas as specified in the task requirements:

1. **Complete chat flow with real database and API calls**
2. **Authentication flow end-to-end**  
3. **Profile adaptation over multiple interactions**

## Test Files

### `task_integration_test.go`

Contains the main integration tests for Task 12.2:

- `TestTask12_2_CompleteChatFlowWithRealDatabaseAndAPICalls`
- `TestTask12_2_AuthenticationFlowEndToEnd`
- `TestTask12_2_ProfileAdaptationOverMultipleInteractions`
- `TestTask12_2_IntegrationTestStructure` (validation test)

## Test Coverage

### 1. Complete Chat Flow Test

**Function**: `TestTask12_2_CompleteChatFlowWithRealDatabaseAndAPICalls`

**Validates Requirements**: 6.1, 4.2, 4.3, 2.1, 1.1, 1.2, 3.1, 3.2, 3.3, 5.1, 5.2, 5.3

**Test Steps**:
1. ✓ User verification in database
2. ✓ Default profile creation/verification
3. ✓ Chat message processing
4. ✓ Interaction recording in database
5. ✓ Interaction details verification
6. ✓ Profile interaction count update
7. ✓ Feedback processing with real database
8. ✓ Feedback storage verification

### 2. Authentication Flow Test

**Function**: `TestTask12_2_AuthenticationFlowEndToEnd`

**Validates Requirements**: 4.1, 4.2, 4.3, 5.1

**Test Steps**:
1. ✓ User creation in database (simulating OAuth callback)
2. ✓ JWT token generation
3. ✓ Token validation with protected endpoint
4. ✓ Invalid token scenarios (no token, invalid format, wrong secret, expired)
5. ✓ Database user lookup during authentication

### 3. Profile Adaptation Test

**Function**: `TestTask12_2_ProfileAdaptationOverMultipleInteractions`

**Validates Requirements**: 1.1, 1.2, 1.3, 1.4, 1.6, 2.2, 2.3, 2.6, 3.1, 3.2, 3.3

**Test Steps**:
1. ✓ Initial profile state recording
2. ✓ Multiple interactions with consistent feedback patterns
3. ✓ Profile evolution analysis
4. ✓ Adaptation application based on learned preferences
5. ✓ Temporal weighting verification

## Running the Tests

### Prerequisites

1. **Database Setup**: A PostgreSQL test database must be available
2. **Environment Variable**: Set `TEST_DATABASE_URL` to your test database connection string

### Commands

```bash
# Set the test database URL (example)
export TEST_DATABASE_URL="postgres://user:password@localhost/testdb?sslmode=disable"

# Run all Task 12.2 integration tests
go test -v ./internal/server -run "TestTask12_2_" -timeout 60s

# Run individual tests
go test -v ./internal/server -run "TestTask12_2_CompleteChatFlowWithRealDatabaseAndAPICalls" -timeout 60s
go test -v ./internal/server -run "TestTask12_2_AuthenticationFlowEndToEnd" -timeout 60s
go test -v ./internal/server -run "TestTask12_2_ProfileAdaptationOverMultipleInteractions" -timeout 60s

# Run structure validation (no database required)
go test -v ./internal/server -run "TestTask12_2_IntegrationTestStructure" -timeout 30s
```

### Windows PowerShell Example

```powershell
$env:TEST_DATABASE_URL="postgres://user:password@localhost/testdb?sslmode=disable"
go test -v ./internal/server -run "TestTask12_2_" -timeout 60s
```

## Test Database Requirements

The integration tests require a PostgreSQL database with:

- **Schema**: The tests will run migrations to ensure proper schema
- **Permissions**: CREATE, INSERT, UPDATE, DELETE, SELECT permissions
- **Isolation**: Tests clean up their own data using unique prefixes

### Test Data Cleanup

Tests use unique prefixes to avoid conflicts:
- Email pattern: `integration-task-test-{uuid}@example.com`
- Google ID pattern: `test-integration-task-{uuid}`

Cleanup is performed automatically before and after tests.

## Helper Functions

The integration tests include comprehensive helper functions:

- `setupIntegrationTestDB`: Database setup and migration
- `createIntegrationTestUser`: Test user creation
- `generateIntegrationJWT`: JWT token generation
- `getIntegrationProfile`: Profile retrieval
- `sendIntegrationChatMessage`: Chat message sending
- `sendIntegrationFeedback`: Feedback submission
- `getLastIntegrationInteractionID`: Interaction ID retrieval
- `cleanupIntegrationTestData`: Test data cleanup

## Expected Output

When tests run successfully, you should see output like:

```
🧪 Testing complete chat flow with real database for user: integration-task-test-{uuid}@example.com
✓ Step 1: User verified in database
✓ Step 2: Default profile ensured in database
✓ Step 3: Chat message processed successfully
✓ Step 4-5: Interaction recorded and verified in database
✓ Step 6: Profile interaction count updated in database
✓ Step 7: Feedback processed and profile updated
✓ Step 8: Feedback verified in database
✅ Complete chat flow with real database and API calls test PASSED!
```

## Troubleshooting

### Common Issues

1. **TEST_DATABASE_URL not set**: Tests will skip with message "Skipping integration test: TEST_DATABASE_URL not set"
2. **Database connection failed**: Check database is running and connection string is correct
3. **Migration failures**: Ensure database user has proper permissions
4. **Test timeouts**: Increase timeout if database is slow: `-timeout 120s`

### Debug Mode

Add `-v` flag for verbose output to see detailed test execution steps.

## Integration with Existing Tests

These tests complement the existing integration test suite:

- `integration_test.go`: Core system integration tests
- `comprehensive_integration_test.go`: Comprehensive integration scenarios
- `end_to_end_test.go`: End-to-end user flow tests
- `comprehensive_e2e_test.go`: Comprehensive end-to-end system tests

The Task 12.2 tests focus specifically on the three requirements outlined in the task specification while maintaining compatibility with the existing test infrastructure.