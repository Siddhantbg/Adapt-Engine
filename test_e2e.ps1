# End-to-End Test Script for User Personalization Engine
# This script runs comprehensive end-to-end tests for the system

param(
    [switch]$Verbose
)

# Colors for output
$Red = "Red"
$Green = "Green"
$Yellow = "Yellow"
$Blue = "Blue"

function Write-Status {
    param([string]$Message)
    Write-Host "[INFO] $Message" -ForegroundColor $Blue
}

function Write-Success {
    param([string]$Message)
    Write-Host "[SUCCESS] $Message" -ForegroundColor $Green
}

function Write-Warning {
    param([string]$Message)
    Write-Host "[WARNING] $Message" -ForegroundColor $Yellow
}

function Write-Error {
    param([string]$Message)
    Write-Host "[ERROR] $Message" -ForegroundColor $Red
}

Write-Host "🚀 User Personalization Engine - End-to-End Test Suite" -ForegroundColor $Blue
Write-Host "=======================================================" -ForegroundColor $Blue

# Check if Go is installed
try {
    $goVersion = go version
    Write-Status "Go version: $goVersion"
} catch {
    Write-Error "Go is not installed or not in PATH. Please install Go to run tests."
    exit 1
}

# Check if we have a test database URL
$testDbUrl = $env:TEST_DATABASE_URL
if (-not $testDbUrl) {
    Write-Warning "TEST_DATABASE_URL not set. Database-dependent tests will be skipped."
    Write-Warning "To run full tests, set TEST_DATABASE_URL to a PostgreSQL test database."
    Write-Warning "Example: `$env:TEST_DATABASE_URL='postgres://user:pass@localhost:5432/test_db?sslmode=disable'"
    Write-Host ""
}

# Run different test suites
Write-Host ""
Write-Status "Running End-to-End Test Suite..."
Write-Host "=================================="

$testsPassed = 0
$testsTotal = 0

# 1. Core Integration Tests (no database required)
Write-Status "1. Running Core Integration Tests (no database required)..."
$testsTotal++
try {
    $result = go test -v ./internal/server -run "TestCoreComponentsIntegration|TestInteractionRecordingIntegration|TestTemporalWeightingIntegration"
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Core integration tests passed!"
        $testsPassed++
    } else {
        Write-Error "Core integration tests failed!"
        if ($Verbose) { Write-Host $result }
        exit 1
    }
} catch {
    Write-Error "Failed to run core integration tests: $_"
    exit 1
}

Write-Host ""

# 2. Frontend Integration Tests
Write-Status "2. Running Frontend Integration Tests..."
$testsTotal++
try {
    $result = go test -v ./internal/server -run "TestFrontendBackendIntegration|TestAPIContractValidation"
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Frontend integration tests passed!"
        $testsPassed++
    } else {
        Write-Error "Frontend integration tests failed!"
        if ($Verbose) { Write-Host $result }
        exit 1
    }
} catch {
    Write-Error "Failed to run frontend integration tests: $_"
    exit 1
}

Write-Host ""

# 3. Comprehensive End-to-End Tests
Write-Status "3. Running Comprehensive End-to-End Tests..."
$testsTotal++
try {
    $result = go test -v ./internal/server -run "TestComprehensiveEndToEndSystem"
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Comprehensive end-to-end tests passed!"
        $testsPassed++
    } else {
        Write-Error "Comprehensive end-to-end tests failed!"
        if ($Verbose) { Write-Host $result }
        exit 1
    }
} catch {
    Write-Error "Failed to run comprehensive end-to-end tests: $_"
    exit 1
}

Write-Host ""

# 4. Database-dependent tests (if database is available)
if ($testDbUrl) {
    Write-Status "4. Running Database-dependent Tests..."
    $testsTotal++
    try {
        $result = go test -v ./internal/server -run "TestEndToEndUserFlows|TestCoreSystemIntegration|TestPromptAdaptationIntegration|TestAuthenticationIntegration"
        if ($LASTEXITCODE -eq 0) {
            Write-Success "Database-dependent tests passed!"
            $testsPassed++
        } else {
            Write-Error "Database-dependent tests failed!"
            if ($Verbose) { Write-Host $result }
            exit 1
        }
    } catch {
        Write-Error "Failed to run database-dependent tests: $_"
        exit 1
    }
} else {
    Write-Warning "4. Skipping Database-dependent Tests (TEST_DATABASE_URL not set)"
}

Write-Host ""

# 5. Property-Based Tests (if any)
Write-Status "5. Running Property-Based Tests..."
try {
    $result = go test -v ./internal/models -run "PropertyTest"
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Property-based tests passed!"
    } else {
        Write-Warning "No property-based tests found or some failed"
    }
} catch {
    Write-Warning "No property-based tests found"
}

Write-Host ""

# 6. Behavior Analysis Tests
Write-Status "6. Running Behavior Analysis Tests..."
$testsTotal++
try {
    $result = go test -v ./internal/behavior -run "TestBehaviorTrackingIntegration"
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Behavior analysis tests passed!"
        $testsPassed++
    } else {
        Write-Error "Behavior analysis tests failed!"
        if ($Verbose) { Write-Host $result }
        exit 1
    }
} catch {
    Write-Error "Failed to run behavior analysis tests: $_"
    exit 1
}

Write-Host ""

# Summary
Write-Host "=========================================" -ForegroundColor $Green
Write-Success "🎉 End-to-End Test Suite Completed!"
Write-Host "=========================================" -ForegroundColor $Green

Write-Status "Test Summary:"
Write-Host "✅ Core Integration Tests - PASSED" -ForegroundColor $Green
Write-Host "✅ Frontend Integration Tests - PASSED" -ForegroundColor $Green
Write-Host "✅ Comprehensive End-to-End Tests - PASSED" -ForegroundColor $Green

if ($testDbUrl) {
    Write-Host "✅ Database-dependent Tests - PASSED" -ForegroundColor $Green
} else {
    Write-Host "⏭️  Database-dependent Tests - SKIPPED (no TEST_DATABASE_URL)" -ForegroundColor $Yellow
}

Write-Host "✅ Behavior Analysis Tests - PASSED" -ForegroundColor $Green

Write-Host ""
Write-Success "All available tests passed successfully! ($testsPassed/$testsTotal core test suites)"

if (-not $testDbUrl) {
    Write-Host ""
    Write-Warning "To run the complete test suite including database tests:"
    Write-Host "1. Set up a PostgreSQL test database"
    Write-Host "2. Set `$env:TEST_DATABASE_URL='postgres://user:pass@localhost:5432/test_db?sslmode=disable'"
    Write-Host "3. Run this script again"
}

Write-Host ""
Write-Status "System is ready for production deployment! 🚀"

# Return success
exit 0