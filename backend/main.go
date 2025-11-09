package main

import (
	"log"
	"realtime-chat-backend/internal/database"
	"realtime-chat-backend/internal/handlers"
	"realtime-chat-backend/internal/hub"
	"realtime-chat-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	if err := database.Connect(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Initialize message repository
	msgRepo := repository.NewMessageRepository(database.DB)

	// Initialize the chat hub
	chatHub := hub.NewHub()
	go chatHub.Run()

	// Setup Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize handlers
	handler := handlers.NewHandler(chatHub, msgRepo)

	// API routes
	api := router.Group("/api")
	{
		api.POST("/rooms", handler.CreateRoom)
		api.POST("/rooms/join", handler.JoinRoom)
		api.GET("/rooms/:roomCode", handler.GetRoomInfo)
		api.GET("/rooms/:roomCode/messages", handler.GetRoomMessages)
		api.GET("/ws/:roomCode", handler.HandleWebSocket)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Server starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
