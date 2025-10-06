# 🚀 Galactic Crew Management System - Setup Guide

Quick setup guide for getting the Galactic Crew Management System running with all tests passing.

## ⚡ Quick Start (One Command)

```bash
git clone <repository-url>
cd galactic-crew-management-cdumfh
make quick-start
```

That's it! The command will:
1. ✅ Check dependencies (Go, Node.js)
2. ✅ Install all packages (Go modules, npm, Playwright browsers)
3. ✅ Build backend and frontend
4. ✅ Run tests to verify everything works
5. ✅ Start both backend and frontend servers

**Services will be running at:**
- Backend API: http://localhost:8080
- Frontend UI: http://localhost:5173
- API Health Check: http://localhost:8080/health

## 📋 Prerequisites

- **Go 1.24+** - [Download](https://golang.org/dl/)
- **Node.js 18+** (we use v22.20.0) - [Download](https://nodejs.org/)
- **npm** (comes with Node.js)

### Recommended (Optional)
- **nvm** - Node version manager for easy Node.js version switching
- **jq** - JSON processor for manual API testing

## 🔧 Manual Setup (Step-by-Step)

If you prefer to run setup steps individually:

### 1. Install Dependencies

```bash
make setup
```

This runs `./scripts/setup.sh` which:
- Verifies Go and Node.js installation
- Installs Go modules
- Installs frontend npm packages  
- Installs Playwright browsers
- Builds backend and frontend
- Runs all tests to verify

### 2. Start the Application

```bash
make dev
```

Starts both backend (port 8080) and frontend (port 5173) in development mode.

### 3. Verify Everything Works

```bash
# Run all tests
make test

# Run E2E tests
make test-e2e

# Check backend health
curl http://localhost:8080/health
```

## 🧪 Running Tests

```bash
# All tests (backend unit, contract, E2E)
make test

# Backend tests only
make test-backend

# Contract tests only
make test-contract

# E2E tests (headless)
make test-e2e

# E2E tests (visible browser)
make test-e2e-headed

# E2E tests (interactive UI)
make test-e2e-ui

# View E2E test report
make playwright-report
```

## 🐛 Debugging Failed Tests

### E2E Test Failures

When E2E tests fail, Playwright automatically captures:

1. **Screenshot** - Exact page state at failure
2. **Video** - Full test recording
3. **Trace** - Detailed timeline with network, console, DOM

Find artifacts in:
```
test-results/
└── [test-name]-[browser]/
    ├── test-failed-1.png    # Screenshot
    ├── video.webm           # Video recording
    └── trace.zip            # Playwright trace
```

**View the HTML report:**
```bash
make playwright-report
```

### Backend Test Failures

Run tests with verbose output:
```bash
cd backend
go test -v ./...

# With race detection
go test -race ./...

# Specific package
go test -v ./internal/handlers
```

## 🔄 Reset Environment

```bash
# Clean build artifacts and test data
make reset

# Deep clean (includes node_modules)
make reset-deep

# After deep clean, re-run setup
make setup
```

## 📁 Project Structure

```
galactic-crew-management-cdumfh/
├── backend/              # Go service (Gin framework)
│   ├── cmd/server/       # Application entry point
│   ├── internal/         # Private application code
│   │   ├── handlers/     # HTTP request handlers
│   │   ├── models/       # Data models
│   │   ├── datastore/    # In-memory data store
│   │   ├── testfactory/  # Test data factories 🆕
│   │   └── contracttest/ # Contract tests
│   └── go.mod
├── frontend/             # React + TypeScript (Vite)
│   ├── src/
│   │   ├── components/   # React components
│   │   ├── services/     # API client
│   │   └── types/        # TypeScript types
│   └── package.json
├── e2e/                  # Playwright E2E tests 🆕
├── api/openapi.yaml      # API specification
├── scripts/              # Setup and utility scripts 🆕
│   ├── setup.sh          # Idempotent setup
│   └── reset.sh          # Clean artifacts
├── Makefile              # Build commands
└── .nvmrc                # Node.js version 🆕
```

## 🧰 Useful Commands

```bash
# View all available commands
make help

# Build without running
make build

# Run only backend
make run-backend

# Run only frontend  
make run-frontend

# Check Go formatting
cd backend && go fmt ./...

# Run Go linter (if installed)
cd backend && golangci-lint run

# TypeScript type check
cd frontend && npm run type-check
```

## 🌐 API Endpoints

Once running, the API provides:

- `GET /health` - Health check
- `GET /api/crew` - List all crew members
- `GET /api/crew/{id}` - Get specific crew member
- `POST /api/crew` - Recruit new crew member
- `PUT /api/crew/{id}` - Update crew member
- `DELETE /api/crew/{id}` - Discharge crew member

**Try it:**
```bash
# Health check
curl http://localhost:8080/health

# List crew
curl http://localhost:8080/api/crew | jq

# Create crew member
curl -X POST http://localhost:8080/api/crew \
  -H "Content-Type: application/json" \
  -d '{
    "name": "James Kirk",
    "comm_id": "kirk@enterprise.com",
    "rank": "Captain",
    "ship": "USS Enterprise",
    "sector": "Alpha-1"
  }' | jq
```

## 🐛 Troubleshooting

### Node.js Version Issues

```bash
# Using nvm (recommended)
nvm install 22.20.0
nvm use 22.20.0

# The project includes .nvmrc, so you can just run:
nvm use
```

### Port Already in Use

```bash
# Find process using port 8080
lsof -ti:8080 | xargs kill

# Find process using port 5173
lsof -ti:5173 | xargs kill
```

### Go Module Issues

```bash
cd backend
go mod tidy
go mod download
go mod verify
```

### Playwright Browser Installation

```bash
npx playwright install chromium
```

### Clean Slate

```bash
make reset-deep   # Remove everything
make setup        # Reinstall
make dev          # Start fresh
```

## 📚 Additional Documentation

- **Test Strategy**: See `docs/adr/0001-test-strategy-and-systems-thinking.md`
- **AI Usage**: See `docs/AI_NOTES.md` for AI tool documentation
- **E2E Tests**: See `e2e/e2e/TESTING.md` for E2E testing guide
- **Test Factories**: See `backend/internal/testfactory/TESTING.md` for test data utilities
- **API Spec**: See `api/openapi.yaml` for complete API documentation
- **Project Readme**: See `PROJECT_README.md` for original project documentation

## ❓ Common Questions

**Q: Do I need Docker?**  
A: No, this project uses an in-memory data store. No external dependencies required.

**Q: How do I know if everything is working?**  
A: Run `make test` - if all tests pass, you're good!

**Q: Where are the test artifacts?**  
A: Check `test-results/` and `playwright-report/` directories.

**Q: Can I run tests in parallel?**  
A: Yes! Go tests run in parallel by default. E2E tests use `--workers=1` for determinism.

**Q: How do I reset to a clean state?**  
A: Run `make reset` to clean artifacts, or `make reset-deep` to remove node_modules too.

## 🎯 Success Criteria

After setup, you should see:

✅ **All backend tests passing**
```
ok      my-app/internal/datastore       1.779s
ok      my-app/internal/handlers        0.869s
ok      my-app/internal/models          1.459s
ok      my-app/internal/testfactory     1.118s
ok      my-app/internal/contracttest    0.395s
```

✅ **All E2E tests passing**
```
8 passed (17s)
```

✅ **Services running**
- Backend: http://localhost:8080/health returns `{"status":"OK"}`
- Frontend: http://localhost:5173 loads the UI

---

**Need help?** Check the logs, review the documentation in the repo, or file an issue.

**Ready to contribute?** See the test strategy ADR and use the test factories in `internal/testfactory/`!
