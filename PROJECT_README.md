See CANDIDATE_INSTRUCTIONS.md for instructions on how to complete the take home project.

# 🚀 Galactic Crew Management System

A full-stack crew management application built with Go (Gin framework) backend and React with TypeScript (Vite) frontend. Manage your starfleet crew across the galaxy!

## 🏗️ Architecture

```
my-app/
├── backend/              # Go service with Gin
│   ├── cmd/server/       # Application entry point
│   ├── internal/         # Private application code
│   │   ├── handlers/     # HTTP request handlers
│   │   ├── models/       # Data models
│   │   ├── router/       # Route definitions
│   │   └── datastore/    # In-memory data store
│   └── pkg/              # Public packages
├── frontend/             # React TypeScript application with Vite
│   ├── src/
│   │   ├── components/   # React TypeScript components
│   │   ├── services/     # API client (TypeScript)
│   │   └── types/        # TypeScript type definitions
├── api/                  # OpenAPI specification
└── Makefile             # Build commands
```

## 🚀 Quick Start

### Prerequisites

- Go 1.24 or higher
- Node.js 18 or higher
- npm or yarn

### Installation

1. **Install frontend dependencies:**

   ```bash
   make install-frontend
   ```

2. **Run the application in development mode:**

   ```bash
   make dev
   ```

   This will start:

   - Backend server on http://localhost:8080
   - Frontend dev server on http://localhost:5173

### Individual Services

**Start only the backend:**

```bash
make run-backend
```

**Start only the frontend:**

```bash
make run-frontend
```

## 📝 API Documentation

The API is documented using OpenAPI 3.0 specification. See `api/openapi.yaml` for complete API documentation.

### Available Endpoints

- `GET /health` - Health check
- `GET /api/crew` - List all active crew members
- `GET /api/crew/{id}` - Get crew member by ID
- `POST /api/crew` - Recruit new crew member
- `PUT /api/crew/{id}` - Update crew member
- `DELETE /api/crew/{id}` - Discharge crew member

## 🔧 Development

### Build Commands

```bash
# Build both frontend and backend
make build

# Build only backend
make build-backend

# Build only frontend
make build-frontend
```

### TypeScript Commands

```bash
# Type check TypeScript files
npm run type-check

# Type check in watch mode
npm run type-check:watch

# Lint TypeScript/JavaScript files
npm run lint

# Fix linting issues automatically
npm run lint:fix
```

### Testing

```bash
# Run all tests
make test

# Test backend only
make test-backend

# Test frontend only
make test-frontend
```

### Other Commands

```bash
# Clean build artifacts
make clean

# Check service health
make check-backend
make check-frontend

# View all available commands
make help
```

## 🎯 Features

### Backend (Go + Gin)

- RESTful API with proper HTTP status codes
- JSON request/response handling with validation
- In-memory data store with synthetic data
- CORS middleware for frontend integration
- Graceful shutdown handling
- Request logging and recovery middleware
- Error handling with structured responses

### Frontend (React + TypeScript + Vite)

- Modern React with hooks and TypeScript
- Fast development with Vite HMR
- Responsive space-themed user interface
- CRUD operations for crew management
- Form validation with type safety
- Error handling and loading states
- API proxy configuration for development
- Full TypeScript type coverage for better DX

### Data Model

- **CrewMember**: ID (UUID), Name, Comm_ID (Email), Rank, Ship, Sector, Enlisted, Updated
- Pre-populated with 15 space-themed crew members (astronauts, commanders, etc.)
- Communication ID uniqueness validation
- Automatic timestamp management
- Rich type definitions with TypeScript interfaces

## 🌐 Environment Variables

### Backend

- `PORT` - Server port (default: 8080)
- `GIN_MODE` - Gin mode (development/production)

### Frontend

- `VITE_API_URL` - API base URL (handled by proxy in dev mode)

## 📊 Sample Data

The application comes pre-loaded with 15 space-themed crew members for testing:

- Captain Neil Armstrong, Commander Buzz Aldrin, Pilot Sally Ride, etc.
- Realistic starfleet email addresses (@starfleet.space domain)
- Various ranks, ships (USS Discovery, USS Enterprise, etc.)
- Different operational sectors (Alpha, Beta, Gamma, etc.)
- Proper timestamps and UUID-based IDs

## 🔒 Security Notes

- No real authentication implemented (demo purposes)
- Uses synthetic data only
- No real secrets or sensitive information
- CORS configured for local development

## 🛠️ Technology Stack

**Backend:**

- Go 1.24+
- Gin Web Framework
- UUID generation
- Standard library HTTP server

**Frontend:**

- React 18
- TypeScript for type safety
- Vite build tool
- Modern TypeScript/TSX
- Space-themed CSS with animations

**API:**

- OpenAPI 3.0 specification
- RESTful design principles
- JSON content type

## 🤝 Contributing

This is a demonstration project. To extend it:

1. Add authentication/authorization
2. Implement persistent database storage
3. Add comprehensive testing
4. Add Docker support
5. Implement CI/CD pipeline
