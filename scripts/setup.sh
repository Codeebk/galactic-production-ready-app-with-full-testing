#!/bin/bash
# Setup script for Galactic Crew Management System
# This script ensures all dependencies are installed and the project is ready to run

set -e  # Exit on error

echo "🚀 Setting up Galactic Crew Management System..."
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Check if Go is installed
echo "Checking Go installation..."
if ! command -v go &> /dev/null; then
    echo -e "${RED}✗ Go is not installed${NC}"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi
echo -e "${GREEN}✓ Go $(go version | awk '{print $3}') found${NC}"

# Check if Node.js is installed
echo "Checking Node.js installation..."
if ! command -v node &> /dev/null; then
    echo -e "${RED}✗ Node.js is not installed${NC}"
    echo "Please install Node.js from https://nodejs.org/"
    exit 1
fi
NODE_VERSION=$(node --version)
echo -e "${GREEN}✓ Node.js ${NODE_VERSION} found${NC}"

# Check Node version (need v18+)
NODE_MAJOR=$(echo $NODE_VERSION | cut -d'v' -f2 | cut -d'.' -f1)
if [ "$NODE_MAJOR" -lt 18 ]; then
    echo -e "${YELLOW}⚠ Warning: Node.js version 18+ recommended (found ${NODE_VERSION})${NC}"
fi

echo ""
echo "Installing dependencies..."
echo ""

# Check if nvm is available and use Node version from .nvmrc
if [ -d "$HOME/.nvm" ]; then
    export NVM_DIR="$HOME/.nvm"
    [ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
    
    if command -v nvm &> /dev/null; then
        if [ -f ".nvmrc" ]; then
            echo "Using Node.js from nvm (version specified in .nvmrc)..."
            nvm install || true  # Install if not present
            nvm use || echo "Warning: Could not switch to .nvmrc version"
        else
            echo "Using Node.js from nvm..."
            nvm use 22.20.0 || nvm install 22.20.0
        fi
    fi
fi

# Install Go dependencies
echo "📦 Installing Go dependencies..."
cd backend
go mod download
go mod verify
echo -e "${GREEN}✓ Go dependencies installed${NC}"
cd ..

# Install frontend dependencies
echo "📦 Installing frontend dependencies..."
cd frontend
npm install
echo -e "${GREEN}✓ Frontend dependencies installed${NC}"
cd ..

# Install Playwright browsers (if Playwright is installed)
if [ -f "package.json" ]; then
    echo "📦 Installing Playwright browsers..."
    if npx playwright install chromium 2>/dev/null; then
        echo -e "${GREEN}✓ Playwright browsers installed${NC}"
    else
        echo -e "${YELLOW}⚠ Playwright not found, skipping browser installation${NC}"
    fi
fi

echo ""
echo "Running initial build..."
echo ""

# Build backend
echo "🔨 Building backend..."
cd backend
go build -o bin/server ./cmd/server
echo -e "${GREEN}✓ Backend built successfully${NC}"
cd ..

# Build frontend
echo "🔨 Building frontend..."
cd frontend
npm run build
echo -e "${GREEN}✓ Frontend built successfully${NC}"
cd ..

echo ""
echo "Running tests to verify setup..."
echo ""

# Run backend tests
echo "🧪 Running backend tests..."
cd backend
if go test ./... -v; then
    echo -e "${GREEN}✓ Backend tests passed${NC}"
else
    echo -e "${RED}✗ Backend tests failed${NC}"
    echo "Please check the errors above"
    exit 1
fi
cd ..

echo ""
echo -e "${GREEN}✅ Dependencies installed and tests passing!${NC}"
echo ""
echo "Next steps:"
echo "  1. Start the application:  ${GREEN}make dev${NC}"
echo "  2. Run all tests:          ${GREEN}make test${NC}"
echo "  3. Run E2E tests:          ${GREEN}make test-e2e${NC}"
echo ""
echo "The backend will run on:    http://localhost:8080"
echo "The frontend will run on:   http://localhost:5173"
echo ""
echo "For more commands, run:     ${GREEN}make help${NC}"
echo ""
