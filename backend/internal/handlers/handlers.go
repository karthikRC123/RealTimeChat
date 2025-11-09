package handlers

import (
	"log"
	"net/http"
	"realtime-chat-backend/internal/hub"
	"realtime-chat-backend/internal/models"
	"realtime-chat-backend/internal/repository"
	"realtime-chat-backend/internal/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// Handler handles HTTP requests
type Handler struct {
	hub     *hub.Hub
	msgRepo *repository.MessageRepository
}

// NewHandler creates a new Handler instance
func NewHandler(h *hub.Hub, msgRepo *repository.MessageRepository) *Handler {
	return &Handler{
		hub:     h,
		msgRepo: msgRepo,
	}
}

// CreateRoom handles room creation
func (h *Handler) CreateRoom(c *gin.Context) {
	var req models.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate unique room code
	roomCode := utils.GenerateRoomCode()

	// Create the room
	room := h.hub.CreateRoom(roomCode, req.RoomName)

	c.JSON(http.StatusCreated, models.RoomResponse{
		RoomCode:  room.Code,
		RoomName:  room.Name,
		CreatedAt: room.CreatedAt,
		UserCount: 0,
	})
}

// JoinRoom handles room joining validation
func (h *Handler) JoinRoom(c *gin.Context) {
	var req models.JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if room exists
	room, exists := h.hub.GetRoom(req.RoomCode)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, models.RoomResponse{
		RoomCode:  room.Code,
		RoomName:  room.Name,
		CreatedAt: room.CreatedAt,
		UserCount: room.GetUserCount(),
	})
}

// GetRoomInfo retrieves room information
func (h *Handler) GetRoomInfo(c *gin.Context) {
	roomCode := c.Param("roomCode")

	room, exists := h.hub.GetRoom(roomCode)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, models.RoomResponse{
		RoomCode:  room.Code,
		RoomName:  room.Name,
		CreatedAt: room.CreatedAt,
		UserCount: room.GetUserCount(),
	})
}

// HandleWebSocket handles WebSocket connections
func (h *Handler) HandleWebSocket(c *gin.Context) {
	roomCode := c.Param("roomCode")
	username := c.Query("username")

	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
		return
	}

	// Get the room
	room, exists := h.hub.GetRoom(roomCode)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	// Create new client
	client := &models.Client{
		ID:       uuid.New().String(),
		Username: username,
		Room:     room,
		Conn:     conn,
		Send:     make(chan *models.Message, 256),
	}

	// Register client with room
	room.Register <- client

	// Start goroutines for reading and writing
	go h.writePump(client, conn)
	go h.readPump(client, conn)
}

// GetRoomMessages retrieves message history for a room
func (h *Handler) GetRoomMessages(c *gin.Context) {
	roomCode := c.Param("roomCode")
	
	// Get limit from query parameter (default: 100)
	limit := 100
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	// Check if room exists
	_, exists := h.hub.GetRoom(roomCode)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	// Retrieve messages from database
	messages, err := h.msgRepo.GetMessagesByRoom(roomCode, limit)
	if err != nil {
		log.Printf("Failed to retrieve messages: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
		"count":    len(messages),
	})
}

// readPump reads messages from the WebSocket connection
func (h *Handler) readPump(client *models.Client, conn *websocket.Conn) {
	defer func() {
		client.Room.Unregister <- client
		conn.Close()
	}()

	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		var msg models.Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Set message metadata
		msg.Username = client.Username
		msg.RoomCode = client.Room.Code
		msg.Timestamp = time.Now()
		msg.Type = "message"

		// Save message to database
		if err := h.msgRepo.SaveMessage(&msg); err != nil {
			log.Printf("Failed to save message to database: %v", err)
		}

		// Broadcast message to room
		client.Room.Broadcast <- &msg
	}
}

// writePump writes messages to the WebSocket connection
func (h *Handler) writePump(client *models.Client, conn *websocket.Conn) {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			err := conn.WriteJSON(message)
			if err != nil {
				return
			}

		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
