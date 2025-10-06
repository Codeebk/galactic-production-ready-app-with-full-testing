# API Contract Testing

OpenAPI schema validation utilities for ensuring API implementation matches the contract defined in `/api/openapi.yaml`.

## What This Does

Validates HTTP responses against OpenAPI schemas to catch breaking changes and ensure API consistency between backend and frontend.

## Structure

- **validator.go** - Core OpenAPI schema validator
- **contract.go** - Middleware for runtime validation (development mode)
- **../contracttest/** - Test suite using these validators

## Running Tests

```bash
make test-contract        # Contract tests only
make test-backend-all     # All backend tests including contract tests
```

## Key Features

- ✅ Status code validation
- ✅ Response structure validation against schemas
- ✅ Error response format validation
- ✅ Idempotency testing (POST non-idempotent, DELETE idempotent)

## Adding New Endpoints

1. Update `/api/openapi.yaml` with endpoint specification
2. Add test cases in `../contracttest/contract_test.go`
3. Test both success and error paths
4. Verify schema validation passes

For detailed contract testing strategy, see: `/docs/adr/0001-test-strategy-and-systems-thinking.md` (Section: Contract Testing)
