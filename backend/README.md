# Backend - Real-Time Chat Server

Go-based backend server using Gin framework and Gorilla WebSocket for real-time messaging.

## Structure

```
backend/
├── internal/
│   ├── handlers/       # HTTP and WebSocket request handlers
│   ├── hub/           # Chat hub and room management logic
│   ├── models/        # Data structures and models
│   └── utils/         # Helper functions
├── main.go            # Application entry point
├── go.mod             # Go module dependencies
└── Dockerfile         # Docker configuration
```

## Key Components

### Hub (`internal/hub/hub.go`)
- Manages all active chat rooms
- Handles room registration/unregistration
- Thread-safe room operations with mutex

### Handlers (`internal/handlers/handlers.go`)
- REST API endpoints for room operations
- WebSocket upgrade and connection handling
- Message read/write pumps for each client

### Models (`internal/models/models.go`)
- Message, Room, and Client data structures
- Request/Response DTOs

## Running Locally

```bash
# Install dependencies
go mod download

# Run the server
go run main.go

# Build binary
go build -o chat-server
./chat-server
```

## API Documentation

See main README.md for complete API documentation.

## Environment Variables

- `GIN_MODE`: Set to `release` for production (default: debug)
- Port: 8080 (hardcoded, can be made configurable)
