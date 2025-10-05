# User Management App Makefile

.PHONY: help build run-backend run-frontend dev test clean install-frontend setup reset quick-start

# Default target
help:
	@echo "Available commands:"
	@echo "  quick-start        🚀 One-command setup and run (clone → green)"
	@echo "  setup              Initial setup - install all dependencies and verify"
	@echo "  reset              Clean all build artifacts and test data"
	@echo "  build              Build both backend and frontend"
	@echo "  run-backend        Start the Go backend server"
	@echo "  run-frontend       Start the React frontend dev server"
	@echo "  dev                Run both backend and frontend concurrently"
	@echo "  test               Run all tests (backend, frontend, contract)"
	@echo "  test-e2e           Run E2E tests with Playwright"
	@echo "  test-e2e-ui        Open Playwright UI for interactive testing"
	@echo "  verify-no-flakes   Run tests 10x to verify stability (flake detection)"
	@echo "  ai-discover-edges  🤖 AI-powered edge case discovery tool (Step 8)"
	@echo "  playwright-report  View Playwright HTML report"
	@echo "  clean              Clean build artifacts"
	@echo "  install-frontend   Install frontend dependencies"

# One-command experience: clone → quick-start → green
quick-start:
	@echo "🚀 Running one-command setup and start..."
	@./scripts/setup.sh
	@echo ""
	@echo "✅ Setup complete! Starting services..."
	@echo ""
	@$(MAKE) dev

# Setup and Environment Management
setup:
	@./scripts/setup.sh

reset:
	@./scripts/reset.sh

reset-deep:
	@./scripts/reset.sh --deep

# Build commands
build: build-backend build-frontend

build-backend:
	@echo "Building Go backend..."
	cd backend && go build -o bin/server ./cmd/server

build-frontend:
	@echo "Building React frontend..."
	cd frontend && npm run build

# Run commands
run-backend:
	@echo "Starting Go backend server on port 8080..."
	cd backend && go run ./cmd/server

run-frontend:
	@echo "Starting React frontend dev server on port 5173..."
	@bash -c 'source ~/.nvm/nvm.sh && nvm use && cd frontend && npm run dev'

# Development - run both services concurrently
dev:
	@echo "Starting both backend and frontend in development mode..."
	@echo "Backend will run on http://localhost:8080"
	@echo "Frontend will run on http://localhost:5173"
	@echo "Press Ctrl+C to stop both services"
	@make -j2 run-backend run-frontend

# Test commands
test: test-backend test-frontend test-contract

test-backend:
	@echo "Running Go tests..."
	cd backend && go test ./... -v

test-contract:
	@echo "Running contract tests..."
	@echo "Installing contract test dependencies if needed..."
	cd backend && bash scripts/install_contract_deps.sh
	cd backend && go test ./internal/contracttest -v

test-backend-all: test-backend test-contract
	@echo "All backend tests completed"

test-frontend:
	@echo "Running React tests..."
	cd frontend && npm test

cover-backend:
	@echo "Running Go tests with coverage..."
	cd backend && go test ./... -coverprofile=cover.out && go tool cover -func=cover.out | tee cover.txt

race-backend:
	@echo "Running Go tests with race detector..."
	cd backend && go test ./... -race

# AI-Powered Edge Case Discovery (Step 8)
ai-discover-edges:
	@./scripts/ai-edge-case-discovery.sh

# Flake Resistance Verification
verify-no-flakes:
	@echo "Running tests 10 times to verify no flakiness..."
	@for i in 1 2 3 4 5 6 7 8 9 10; do \
		echo "=== Run $$i/10 ==="; \
		(cd backend && go test ./... > /dev/null 2>&1) || (echo "FAILED on run $$i" && exit 1); \
	done
	@echo "✅ All 10 runs passed - no flakes detected!"

# E2E Tests
test-e2e:
	@echo "Running Playwright E2E tests..."
	@echo "Note: This will automatically start backend and frontend servers"
	BASE_URL=http://localhost:5173 npx playwright test

test-e2e-headed:
	@echo "Running Playwright E2E tests in headed mode (visible browser)..."
	BASE_URL=http://localhost:5173 npx playwright test --headed

test-e2e-ui:
	@echo "Opening Playwright UI for interactive testing..."
	BASE_URL=http://localhost:5173 npx playwright test --ui

test-e2e-debug:
	@echo "Running Playwright tests in debug mode..."
	BASE_URL=http://localhost:5173 npx playwright test --debug

playwright-report:
	@echo "Opening Playwright HTML report..."
	npx playwright show-report

# Installation
install-frontend:
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

# Clean
clean:
	@echo "Cleaning build artifacts..."
	cd backend && rm -rf bin/
	cd frontend && rm -rf dist/

# Check if services are running
check-backend:
	@echo "Checking backend health..."
	@curl -f http://localhost:8080/health || echo "Backend not responding"

check-frontend:
	@echo "Checking frontend..."
	@curl -f http://localhost:5173 || echo "Frontend not responding"

# Database/Store operations (for future use)
seed-data:
	@echo "Data is automatically seeded when backend starts"

# Docker commands (for future use)
docker-build:
	@echo "Docker support not yet implemented"

docker-run:
	@echo "Docker support not yet implemented"