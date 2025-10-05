#!/bin/bash
# Reset script for development and testing
# This script provides idempotent cleanup of build artifacts and test data

set -e

echo "🧹 Resetting Galactic Crew Management System..."
echo ""

# Clean backend artifacts
echo "Cleaning backend artifacts..."
cd backend
rm -rf bin/
rm -f *.out *.test *_coverage.out
echo "✓ Backend cleaned"
cd ..

# Clean frontend artifacts
echo "Cleaning frontend artifacts..."
cd frontend
rm -rf dist/
rm -f *.tsbuildinfo
echo "✓ Frontend cleaned"
cd ..

# Clean test artifacts
echo "Cleaning test artifacts..."
rm -rf test-results/
rm -rf playwright-report/
rm -rf .playwright/
echo "✓ Test artifacts cleaned"

# Clean node_modules if requested
if [ "$1" = "--deep" ]; then
    echo "Deep clean: removing node_modules..."
    rm -rf node_modules/
    rm -rf frontend/node_modules/
    echo "✓ node_modules removed (run ./scripts/setup.sh to reinstall)"
fi

echo ""
echo "✅ Reset complete!"
echo ""
echo "To rebuild the project, run: make build"
echo "To reinstall all dependencies, run: ./scripts/setup.sh"
echo ""
