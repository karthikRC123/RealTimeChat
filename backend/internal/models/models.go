package models

import "time"

// Message represents a chat message
type Message struct {
	Type      string    `json:"type"`      // "message", "join", "leave", "system"
	Content   string    `json:"content"`
	Username  string    `json:"username"`
	RoomCode  string    `json:"roomCode"`
	Timestamp time.Time `json:"timestamp"`
}

// Room represents a chat room
type Room struct {
	Code      string              `json:"code"`
	Name      string              `json:"name"`
	CreatedAt time.Time           `json:"createdAt"`
	Clients   map[*Client]bool    `json:"-"`
	Broadcast chan *Message       `json:"-"`
	Register  chan *Client        `json:"-"`
	Unregister chan *Client       `json:"-"`
}

// Client represents a connected user
type Client struct {
	ID       string
	Username string
	Room     *Room
	Conn     interface{} // WebSocket connection
	Send     chan *Message
}

// CreateRoomRequest represents the request to create a room
type CreateRoomRequest struct {
	RoomName string `json:"roomName" binding:"required"`
	Username string `json:"username" binding:"required"`
}

// JoinRoomRequest represents the request to join a room
type JoinRoomRequest struct {
	RoomCode string `json:"roomCode" binding:"required"`
	Username string `json:"username" binding:"required"`
}

// RoomResponse represents the response after creating/joining a room
type RoomResponse struct {
	RoomCode  string    `json:"roomCode"`
	RoomName  string    `json:"roomName"`
	CreatedAt time.Time `json:"createdAt"`
	UserCount int       `json:"userCount"`
}
