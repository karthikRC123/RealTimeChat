package hub

import (
	"log"
	"realtime-chat-backend/internal/models"
	"sync"
	"time"
)

// Hub maintains the set of active rooms and coordinates message broadcasting
type Hub struct {
	// Registered rooms
	rooms map[string]*models.Room

	// Mutex for thread-safe room operations
	mu sync.RWMutex

	// Register requests from rooms
	register chan *models.Room

	// Unregister requests from rooms
	unregister chan *models.Room
}

// NewHub creates a new Hub instance
func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]*models.Room),
		register:   make(chan *models.Room),
		unregister: make(chan *models.Room),
	}
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	for {
		select {
		case room := <-h.register:
			h.mu.Lock()
			h.rooms[room.Code] = room
			h.mu.Unlock()
			log.Printf("Room registered: %s", room.Code)
			go room.Run()

		case room := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.rooms[room.Code]; ok {
				delete(h.rooms, room.Code)
				close(room.Broadcast)
				close(room.Register)
				close(room.Unregister)
				log.Printf("Room unregistered: %s", room.Code)
			}
			h.mu.Unlock()
		}
	}
}

// CreateRoom creates a new chat room
func (h *Hub) CreateRoom(code, name string) *models.Room {
	room := &models.Room{
		Code:       code,
		Name:       name,
		CreatedAt:  time.Now(),
		Clients:    make(map[*models.Client]bool),
		Broadcast:  make(chan *models.Message, 256),
		Register:   make(chan *models.Client),
		Unregister: make(chan *models.Client),
	}

	h.register <- room
	return room
}

// GetRoom retrieves a room by its code
func (h *Hub) GetRoom(code string) (*models.Room, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	room, ok := h.rooms[code]
	return room, ok
}

// Run starts the room's message broadcasting loop
func (r *models.Room) Run() {
	for {
		select {
		case client := <-r.Register:
			r.Clients[client] = true
			// Broadcast join message
			joinMsg := &models.Message{
				Type:      "join",
				Content:   client.Username + " joined the room",
				Username:  "System",
				RoomCode:  r.Code,
				Timestamp: time.Now(),
			}
			r.broadcastToAll(joinMsg)
			log.Printf("Client %s joined room %s", client.Username, r.Code)

		case client := <-r.Unregister:
			if _, ok := r.Clients[client]; ok {
				delete(r.Clients, client)
				close(client.Send)
				// Broadcast leave message
				leaveMsg := &models.Message{
					Type:      "leave",
					Content:   client.Username + " left the room",
					Username:  "System",
					RoomCode:  r.Code,
					Timestamp: time.Now(),
				}
				r.broadcastToAll(leaveMsg)
				log.Printf("Client %s left room %s", client.Username, r.Code)
			}

		case message := <-r.Broadcast:
			r.broadcastToAll(message)
		}
	}
}

// broadcastToAll sends a message to all clients in the room
func (r *models.Room) broadcastToAll(message *models.Message) {
	for client := range r.Clients {
		select {
		case client.Send <- message:
		default:
			// Client's send channel is full, remove the client
			close(client.Send)
			delete(r.Clients, client)
		}
	}
}

// GetUserCount returns the number of users in the room
func (r *models.Room) GetUserCount() int {
	return len(r.Clients)
}
