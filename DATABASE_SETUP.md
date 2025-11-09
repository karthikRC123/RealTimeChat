# Database Setup Guide

This guide explains how to set up and use the PostgreSQL database for message persistence in the real-time chat application.

## 📊 Database Schema

### Messages Table

```sql
CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    content TEXT NOT NULL,
    username VARCHAR(100) NOT NULL,
    room_code VARCHAR(10) NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL,
    INDEX idx_room_code (room_code),
    INDEX idx_timestamp (timestamp)
);
```

**Fields:**
- `id`: Auto-incrementing primary key
- `type`: Message type (message, join, leave, system)
- `content`: The actual message content
- `username`: Username of the sender
- `room_code`: Room identifier (6-character code)
- `timestamp`: When the message was sent
- `created_at`: When the record was created in the database

**Indexes:**
- `room_code`: For fast retrieval of messages by room
- `timestamp`: For chronological ordering

## 🚀 Quick Start with Docker

The easiest way to run the application with database is using Docker Compose:

```bash
# Start all services including PostgreSQL
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down

# Stop and remove volumes (deletes all data)
docker-compose down -v
```

The database will be automatically:
- Created with the name `chatdb`
- Configured with user `chatuser` and password `chatpassword`
- Schema auto-migrated on backend startup
- Persisted in a Docker volume

## 💻 Local Development Setup

### 1. Install PostgreSQL

**Windows:**
Download from [postgresql.org](https://www.postgresql.org/download/windows/)

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Linux (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
```

### 2. Create Database and User

```bash
# Connect to PostgreSQL
psql -U postgres

# Create user
CREATE USER chatuser WITH PASSWORD 'chatpassword';

# Create database
CREATE DATABASE chatdb OWNER chatuser;

# Grant privileges
GRANT ALL PRIVILEGES ON DATABASE chatdb TO chatuser;

# Exit
\q
```

### 3. Configure Backend

Create a `.env` file in the `backend` directory:

```bash
cp .env.example .env
```

Update with your database credentials:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=chatuser
DB_PASSWORD=chatpassword
DB_NAME=chatdb
```

### 4. Run Backend

```bash
cd backend
go mod download
go run main.go
```

The backend will automatically create the necessary tables on startup.

## 🔍 Database Operations

### View Messages

```sql
-- Connect to database
psql -U chatuser -d chatdb

-- View all messages
SELECT * FROM messages ORDER BY timestamp DESC LIMIT 10;

-- View messages for a specific room
SELECT * FROM messages WHERE room_code = 'ABC123' ORDER BY timestamp ASC;

-- Count messages per room
SELECT room_code, COUNT(*) as message_count 
FROM messages 
GROUP BY room_code 
ORDER BY message_count DESC;

-- View recent activity
SELECT room_code, username, content, timestamp 
FROM messages 
WHERE timestamp > NOW() - INTERVAL '1 hour'
ORDER BY timestamp DESC;
```

### Clean Up Old Messages

```sql
-- Delete messages older than 30 days
DELETE FROM messages WHERE timestamp < NOW() - INTERVAL '30 days';

-- Delete all messages from a specific room
DELETE FROM messages WHERE room_code = 'ABC123';
```

## 🔧 Repository Methods

The `MessageRepository` provides the following methods:

### SaveMessage
```go
err := msgRepo.SaveMessage(&message)
```
Saves a new message to the database.

### GetMessagesByRoom
```go
messages, err := msgRepo.GetMessagesByRoom(roomCode, limit)
```
Retrieves all messages for a room (up to limit).

### GetRecentMessages
```go
messages, err := msgRepo.GetRecentMessages(roomCode, limit, offset)
```
Retrieves recent messages with pagination support.

### DeleteOldMessages
```go
err := msgRepo.DeleteOldMessages(30 * 24 * time.Hour)
```
Deletes messages older than the specified duration.

### GetMessageCount
```go
count, err := msgRepo.GetMessageCount(roomCode)
```
Returns the total number of messages in a room.

## 📈 Performance Tuning

### Connection Pool Settings

The application uses the following connection pool settings:

```go
sqlDB.SetMaxIdleConns(10)      // Max idle connections
sqlDB.SetMaxOpenConns(100)     // Max open connections
sqlDB.SetConnMaxLifetime(time.Hour) // Connection lifetime
```

### Indexes

The following indexes are automatically created:
- `idx_messages_room_code`: Speeds up room-based queries
- `idx_messages_timestamp`: Speeds up chronological ordering

### Query Optimization

- Messages are retrieved with a default limit of 100
- Queries use indexed columns (room_code, timestamp)
- Connection pooling reduces overhead

## 🔐 Security Best Practices

1. **Change Default Credentials**: Update database password in production
2. **Use Environment Variables**: Never hardcode credentials
3. **Enable SSL**: For production, enable SSL connections
4. **Restrict Access**: Configure PostgreSQL to only accept connections from backend
5. **Regular Backups**: Set up automated database backups

## 🔄 Backup and Restore

### Backup Database

```bash
# Backup entire database
pg_dump -U chatuser chatdb > backup.sql

# Backup with Docker
docker exec chat-postgres pg_dump -U chatuser chatdb > backup.sql
```

### Restore Database

```bash
# Restore from backup
psql -U chatuser chatdb < backup.sql

# Restore with Docker
docker exec -i chat-postgres psql -U chatuser chatdb < backup.sql
```

## 🐛 Troubleshooting

### Connection Refused

**Issue**: Backend cannot connect to PostgreSQL

**Solution**:
```bash
# Check if PostgreSQL is running
sudo systemctl status postgresql

# Check connection
psql -U chatuser -d chatdb -h localhost

# Verify environment variables
echo $DB_HOST $DB_PORT $DB_USER
```

### Permission Denied

**Issue**: User doesn't have permissions

**Solution**:
```sql
GRANT ALL PRIVILEGES ON DATABASE chatdb TO chatuser;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO chatuser;
```

### Table Not Found

**Issue**: Tables not created automatically

**Solution**:
- Check backend logs for migration errors
- Manually run migrations or restart backend
- Verify database connection settings

## 📊 Monitoring

### Check Database Size

```sql
SELECT pg_size_pretty(pg_database_size('chatdb'));
```

### Check Table Size

```sql
SELECT pg_size_pretty(pg_total_relation_size('messages'));
```

### Active Connections

```sql
SELECT count(*) FROM pg_stat_activity WHERE datname = 'chatdb';
```

### Slow Queries

```sql
SELECT query, calls, total_time, mean_time
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;
```

## 🔄 Migration Strategy

For production deployments, consider using a migration tool:

- **golang-migrate**: Database migrations in Go
- **Flyway**: Version control for database
- **Liquibase**: Database schema change management

This ensures controlled, versioned database changes across environments.
