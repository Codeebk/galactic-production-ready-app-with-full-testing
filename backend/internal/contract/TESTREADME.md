# API Contract Testing````markdown

# API Contract Testing

Validates API responses against the OpenAPI specification in `/api/openapi.yaml`.

This directory contains the validation utility and tests that verify our API implementation conforms to the OpenAPI specification defined in `/api/openapi.yaml`.

## Running Tests

## Overview

```bash

make test-contractContract testing ensures that our API implementation matches the defined contract (OpenAPI spec).

```This helps detect breaking changes and ensures consistent API behavior between backend and frontend.



Or directly:## Project Structure



```bashThe contract testing implementation is organized as follows:

cd backend

go test -v ./internal/contracttest- **contract/**: Contains the core validation utility

```  - **validator.go**: Schema validator for validating responses against OpenAPI schema

  - **middleware.go**: Optional middleware for runtime validation during development

## How It Works

- **contracttest/**: Contains the actual test implementations

- **validator.go**: Validates HTTP requests/responses against OpenAPI schema using kin-openapi  - **contract_test.go**: Main contract tests that verify endpoints against the OpenAPI schema

- **contracttest/contract_test.go**: Tests that verify real API endpoints match the OpenAPI contract  - **debug_test.go**: Simpler tests used for debugging and isolating issues



## What Gets Tested## Key Components



- Response status codes match specification1. **Schema Validator**: Validates requests and responses against OpenAPI schemas

- Response bodies conform to defined schemas2. **Contract Tests**: Test cases that exercise endpoints and validate responses

- Error responses have correct structure3. **Validation Middleware**: Optional middleware for real-time validation during development

- All CRUD operations work as documented

## Running Tests

See ADR-0001 for the overall testing strategy.

Run contract tests with:

```bash
make test-contract
```

Or run all backend tests including contract tests:

```bash
make test-backend-all
```

For more verbose output:

```bash
cd backend
go test -v ./internal/contracttest
```

## Benefits

- **Early Detection**: Catch contract violations before they reach production
- **Documentation Consistency**: Ensure API behavior matches documentation
- **Safe Refactoring**: Prevent accidental breaking changes during refactoring
- **Scientific Debugging**: Isolate and fix issues methodically when tests fail

## Implementation Details

- **Idempotency**: Tests verify that POST operations are not idempotent (409 on duplicate) but DELETE operations are (404 on second delete)
- **Status Codes**: Validates correct status codes for all operations
- **Response Structure**: Ensures response bodies match defined schemas
- **Error Handling**: Verifies proper error responses for invalid inputs

## Test Patterns

1. **Setup & Validation**: Each test:
   - Sets up a test router mimicking the real API
   - Executes requests against endpoints
   - Validates responses against the OpenAPI schema

2. **Coverage Areas**:
   - **Status Codes**: Verifies correct status codes for success and error cases
   - **Response Structure**: Ensures response bodies match defined schemas
   - **Error Responses**: Validates error responses have correct structure and fields
   - **Idempotency**: Tests idempotent and non-idempotent behavior

3. **Scientific Debugging Method**:
   - `debug_test.go` uses a simplified approach for isolating issues
   - Focus on one endpoint at a time when troubleshooting
   - Verify schema conformance piece by piece

## Adding New Tests

When adding new API endpoints:

1. First update the OpenAPI specification in `/api/openapi.yaml`
2. Add test cases following the pattern in `contract_test.go`
3. Ensure you test both success and error paths
4. Verify schema validation passes

## Usage in Development

Enable live contract validation during development by setting the environment variable:

```bash
CONTRACT_VALIDATION=1 go run ./cmd/server
```

This will validate all API responses against the OpenAPI spec in real-time.