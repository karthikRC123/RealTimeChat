# Real-Time Messaging System

A high-level, production-ready real-time messaging system built with Go (backend) and React (frontend), featuring WebSocket communication, room-based chat, and Docker deployment.

## 🚀 Features

- **Real-time messaging** using WebSocket (Gorilla WebSocket)
- **Message persistence** with PostgreSQL database
- **Message history** - Load previous messages when joining a room
- **Room creation and joining** with unique 6-character codes
- **Concurrent chat broadcasting** using Go channels and goroutines
- **User connection tracking** and room cleanup
- **Responsive React frontend** with modern UI/UX
- **Docker containerization** for easy deployment
- **Nginx reverse proxy** for production scalability
- **CORS support** for cross-origin requests
- **Connection status indicators**
- **User count tracking**
- **System notifications** for user join/leave events

## 📁 Project Structure

```
GOPROJECT/
├── backend/                    # Go backend module
│   ├── internal/
│   │   ├── handlers/          # HTTP and WebSocket handlers
│   │   ├── hub/               # Chat hub and room management
│   │   ├── models/            # Data models
│   │   └── utils/             # Utility functions
│   ├── main.go                # Application entry point
│   ├── go.mod                 # Go module definition
│   ├── Dockerfile             # Backend Docker configuration
│   └── .dockerignore
├── frontend/                   # React frontend module
│   ├── public/
│   ├── src/
│   │   ├── components/        # React components
│   │   ├── App.js             # Main app component
│   │   └── index.js           # Entry point
│   ├── package.json           # Node dependencies
│   ├── Dockerfile             # Frontend Docker configuration
│   └── .dockerignore
├── nginx/
│   └── nginx.conf             # Nginx reverse proxy config
├── docker-compose.yml         # Docker Compose orchestration
└── README.md
```

## 🛠️ Technology Stack

### Backend
- **Go 1.21+**
- **Gin** - HTTP web framework
- **Gorilla WebSocket** - WebSocket implementation
- **GORM** - ORM library for database operations
- **PostgreSQL** - Relational database for message storage
- **UUID** - Unique identifier generation

### Frontend
- **React 18** - UI library
- **React Router** - Client-side routing
- **Axios** - HTTP client
- **WebSocket API** - Real-time communication

### Infrastructure
- **PostgreSQL 15** - Database server
- **Docker** - Containerization
- **Docker Compose** - Multi-container orchestration
- **Nginx** - Reverse proxy and load balancing

## 🚦 Getting Started

### Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- PostgreSQL 15 or higher (for local development)
- Docker and Docker Compose (for containerized deployment)

### Local Development

#### Backend Setup

```bash
cd backend

# Install dependencies
go mod download

# Set up PostgreSQL database
# Create a database named 'chatdb' with user 'chatuser'
# Or update the .env file with your database credentials

# Copy environment variables
cp .env.example .env

# Run the server
go run main.go
```

The backend will start on `http://localhost:8080` and automatically create database tables

#### Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm start
```

The frontend will start on `http://localhost:3000`

### Docker Deployment

#### Build and run all services:

```bash
# Build and start all containers
docker-compose up --build

# Run in detached mode
docker-compose up -d --build
```

#### Access the application:
- **Frontend**: http://localhost (via Nginx)
- **Backend API**: http://localhost/api
- **Direct Backend**: http://localhost:8080
- **Direct Frontend**: http://localhost:3000

#### Stop all services:

```bash
docker-compose down
```

## 📡 API Endpoints

### REST API

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/rooms` | Create a new chat room |
| POST | `/api/rooms/join` | Join an existing room |
| GET | `/api/rooms/:roomCode` | Get room information |
| GET | `/api/rooms/:roomCode/messages` | Get message history (query: ?limit=100) |
| GET | `/health` | Health check endpoint |

### WebSocket

| Endpoint | Description |
|----------|-------------|
| `/api/ws/:roomCode?username=<name>` | WebSocket connection for chat |

## 💬 Message Types

### Client to Server
```json
{
  "type": "message",
  "content": "Hello, World!",
  "username": "John",
  "roomCode": "ABC123",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

### Server to Client

**Regular Message:**
```json
{
  "type": "message",
  "content": "Hello, World!",
  "username": "John",
  "roomCode": "ABC123",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

**System Message (Join/Leave):**
```json
{
  "type": "join",
  "content": "John joined the room",
  "username": "System",
  "roomCode": "ABC123",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## 🏗️ Architecture

### Backend Architecture

1. **Hub Pattern**: Central hub manages all chat rooms
2. **Room Management**: Each room runs in its own goroutine
3. **Client Management**: Each client connection has dedicated read/write goroutines
4. **Channel-based Communication**: Go channels for concurrent message broadcasting
5. **Thread-safe Operations**: Mutex locks for room registry operations
6. **Database Layer**: GORM-based repository pattern for message persistence
7. **Message History**: PostgreSQL stores all messages with timestamps and room associations

### Frontend Architecture

1. **Component-based**: Modular React components
2. **WebSocket Management**: Persistent WebSocket connections with automatic reconnection
3. **State Management**: React hooks for local state
4. **Routing**: React Router for navigation
5. **Responsive Design**: Mobile-first CSS approach

## 🔒 Security Features

- CORS configuration for cross-origin requests
- Input validation and sanitization
- Maximum message length limits
- Connection timeout handling
- Graceful error handling

## 🎨 UI Features

- Modern gradient design
- Smooth animations and transitions
- Real-time connection status
- User count display
- Click-to-copy room codes
- Responsive mobile layout
- Empty state messaging
- System notifications

## 📊 Performance Optimizations

- Buffered channels for message queuing
- Goroutine pooling for concurrent operations
- WebSocket ping/pong for connection health
- Efficient message broadcasting
- Database connection pooling
- Indexed database queries for fast message retrieval
- Docker multi-stage builds
- Production-optimized React builds
- Message deduplication on frontend

## 🧪 Testing

### Backend Testing
```bash
cd backend
go test ./...
```

### Frontend Testing
```bash
cd frontend
npm test
```

## 📝 Environment Variables

### Backend
- `GIN_MODE`: Set to `release` for production
- `DB_HOST`: PostgreSQL host (default: localhost)
- `DB_PORT`: PostgreSQL port (default: 5432)
- `DB_USER`: Database user (default: chatuser)
- `DB_PASSWORD`: Database password (default: chatpassword)
- `DB_NAME`: Database name (default: chatdb)

### Frontend
- `REACT_APP_API_URL`: Backend API URL
- `REACT_APP_WS_URL`: WebSocket URL

## 🚀 Production Deployment

1. Update environment variables in `docker-compose.yml`
2. Configure domain and SSL in `nginx.conf`
3. Build and deploy:
```bash
docker-compose -f docker-compose.yml up -d --build
```

## 📈 Scaling Considerations

- ✅ **Message persistence** implemented with PostgreSQL
- Use Redis for distributed room management across multiple servers
- Implement horizontal scaling with load balancing
- Add database read replicas for message history
- Implement user authentication and authorization
- Add rate limiting for API endpoints
- Monitor with Prometheus/Grafana
- Implement message archival for old messages

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Open a Pull Request

## 📄 License

This project is open source and available under the MIT License.

## 👥 Authors

Built with ❤️ using Go and React

## 🐛 Known Issues

- WebSocket reconnection needs manual refresh
- Room cleanup on server restart needs improvement

## 🔮 Future Enhancements

- [ ] User authentication and authorization
- [x] Message history persistence (✅ Completed)
- [ ] Message search functionality
- [ ] File sharing capabilities
- [ ] Typing indicators
- [ ] Read receipts
- [ ] Private messaging
- [ ] Room passwords
- [ ] Message reactions
- [ ] Message editing and deletion
- [ ] User profiles and avatars
- [ ] Message pagination for large histories
- [ ] Export chat history
- [ ] Mobile app (React Native)
