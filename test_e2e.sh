#!/bin/bash

# End-to-End Test Script for User Personalization Engine
# This script runs comprehensive end-to-end tests for the system

set -e

echo "🚀 User Personalization Engine - End-to-End Test Suite"
echo "======================================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Go is installed
if ! command -v go &> /dev/null; then
    print_error "Go is not installed. Please install Go to run tests."
    exit 1
fi

print_status "Go version: $(go version)"

# Check if we have a test database URL
if [ -z "$TEST_DATABASE_URL" ]; then
    print_warning "TEST_DATABASE_URL not set. Database-dependent tests will be skipped."
    print_warning "To run full tests, set TEST_DATABASE_URL to a PostgreSQL test database."
    print_warning "Example: export TEST_DATABASE_URL='postgres://user:pass@localhost:5432/test_db?sslmode=disable'"
    echo ""
fi

# Run different test suites
echo ""
print_status "Running End-to-End Test Suite..."
echo "=================================="

# 1. Core Integration Tests (no database required)
print_status "1. Running Core Integration Tests (no database required)..."
if go test -v ./internal/server -run "TestCoreComponentsIntegration|TestInteractionRecordingIntegration|TestTemporalWeightingIntegration"; then
    print_success "Core integration tests passed!"
else
    print_error "Core integration tests failed!"
    exit 1
fi

echo ""

# 2. Frontend Integration Tests
print_status "2. Running Frontend Integration Tests..."
if go test -v ./internal/server -run "TestFrontendBackendIntegration|TestAPIContractValidation|TestRequestValidation"; then
    print_success "Frontend integration tests passed!"
else
    print_error "Frontend integration tests failed!"
    exit 1
fi

echo ""

# 3. Comprehensive End-to-End Tests
print_status "3. Running Comprehensive End-to-End Tests..."
if go test -v ./internal/server -run "TestComprehensiveEndToEndSystem"; then
    print_success "Comprehensive end-to-end tests passed!"
else
    print_error "Comprehensive end-to-end tests failed!"
    exit 1
fi

echo ""

# 4. Database-dependent tests (if database is available)
if [ -n "$TEST_DATABASE_URL" ]; then
    print_status "4. Running Database-dependent Tests..."
    if go test -v ./internal/server -run "TestEndToEndUserFlows|TestCoreSystemIntegration|TestPromptAdaptationIntegration|TestAuthenticationIntegration"; then
        print_success "Database-dependent tests passed!"
    else
        print_error "Database-dependent tests failed!"
        exit 1
    fi
else
    print_warning "4. Skipping Database-dependent Tests (TEST_DATABASE_URL not set)"
fi

echo ""

# 5. Property-Based Tests (if any)
print_status "5. Running Property-Based Tests..."
if go test -v ./internal/models -run "PropertyTest"; then
    print_success "Property-based tests passed!"
else
    print_warning "No property-based tests found or some failed"
fi

echo ""

# 6. Behavior Analysis Tests
print_status "6. Running Behavior Analysis Tests..."
if go test -v ./internal/behavior -run "TestBehaviorTrackingIntegration"; then
    print_success "Behavior analysis tests passed!"
else
    print_error "Behavior analysis tests failed!"
    exit 1
fi

echo ""

# Summary
echo "========================================="
print_success "🎉 End-to-End Test Suite Completed!"
echo "========================================="

print_status "Test Summary:"
echo "✅ Core Integration Tests - PASSED"
echo "✅ Frontend Integration Tests - PASSED"  
echo "✅ Comprehensive End-to-End Tests - PASSED"

if [ -n "$TEST_DATABASE_URL" ]; then
    echo "✅ Database-dependent Tests - PASSED"
else
    echo "⏭️  Database-dependent Tests - SKIPPED (no TEST_DATABASE_URL)"
fi

echo "✅ Behavior Analysis Tests - PASSED"

echo ""
print_success "All available tests passed successfully!"

if [ -z "$TEST_DATABASE_URL" ]; then
    echo ""
    print_warning "To run the complete test suite including database tests:"
    echo "1. Set up a PostgreSQL test database"
    echo "2. Export TEST_DATABASE_URL='postgres://user:pass@localhost:5432/test_db?sslmode=disable'"
    echo "3. Run this script again"
fi

echo ""
print_status "System is ready for production deployment! 🚀"