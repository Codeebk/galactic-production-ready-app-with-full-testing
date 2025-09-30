# API & Contract Testing

This directory contains tests that validate API responses against the OpenAPI specification
defined in `/api/openapi.yaml`.

## Overview

Contract testing ensures that our API implementation matches the defined contract (OpenAPI spec).
This helps detect breaking changes and ensures consistent API behavior.

## Key Components

1. **Schema Validator**: Validates requests and responses against OpenAPI schemas
2. **Contract Tests**: Test cases that exercise endpoints and validate responses
3. **Validation Middleware**: Optional middleware for real-time validation during development

## Running Tests

Run contract tests with:

```bash
make test-contract
```

Or run all backend tests including contract tests:

```bash
make test-backend-all
```

## Benefits

- **Early Detection**: Catch contract violations before they reach production
- **Documentation Consistency**: Ensure API behavior matches documentation
- **Safe Refactoring**: Prevent accidental breaking changes during refactoring

## Implementation Details

- **Idempotency**: Tests verify that POST operations are not idempotent (409 on duplicate) but DELETE operations are (404 on second delete)
- **Status Codes**: Validates correct status codes for all operations
- **Response Structure**: Ensures response bodies match defined schemas
- **Error Handling**: Verifies proper error responses for invalid inputs

## Usage in Development

Enable live contract validation during development by setting the environment variable:

```bash
CONTRACT_VALIDATION=1 go run ./cmd/server
```

This will validate all API responses against the OpenAPI spec in real-time.