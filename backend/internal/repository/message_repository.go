package repository

import (
	"realtime-chat-backend/internal/database"
	"realtime-chat-backend/internal/models"
	"time"

	"gorm.io/gorm"
)

// MessageRepository handles database operations for messages
type MessageRepository struct {
	db *gorm.DB
}

// NewMessageRepository creates a new MessageRepository instance
func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// SaveMessage saves a message to the database
func (r *MessageRepository) SaveMessage(msg *models.Message) error {
	record := &database.MessageRecord{
		Type:      msg.Type,
		Content:   msg.Content,
		Username:  msg.Username,
		RoomCode:  msg.RoomCode,
		Timestamp: msg.Timestamp,
		CreatedAt: time.Now(),
	}

	return r.db.Create(record).Error
}

// GetMessagesByRoom retrieves all messages for a specific room
func (r *MessageRepository) GetMessagesByRoom(roomCode string, limit int) ([]*models.Message, error) {
	var records []database.MessageRecord

	query := r.db.Where("room_code = ?", roomCode).
		Order("timestamp ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, err
	}

	messages := make([]*models.Message, len(records))
	for i, record := range records {
		messages[i] = &models.Message{
			Type:      record.Type,
			Content:   record.Content,
			Username:  record.Username,
			RoomCode:  record.RoomCode,
			Timestamp: record.Timestamp,
		}
	}

	return messages, nil
}

// GetRecentMessages retrieves recent messages for a room with pagination
func (r *MessageRepository) GetRecentMessages(roomCode string, limit, offset int) ([]*models.Message, error) {
	var records []database.MessageRecord

	if err := r.db.Where("room_code = ?", roomCode).
		Order("timestamp DESC").
		Limit(limit).
		Offset(offset).
		Find(&records).Error; err != nil {
		return nil, err
	}

	// Reverse the order to get chronological order
	messages := make([]*models.Message, len(records))
	for i, record := range records {
		messages[len(records)-1-i] = &models.Message{
			Type:      record.Type,
			Content:   record.Content,
			Username:  record.Username,
			RoomCode:  record.RoomCode,
			Timestamp: record.Timestamp,
		}
	}

	return messages, nil
}

// DeleteOldMessages deletes messages older than the specified duration
func (r *MessageRepository) DeleteOldMessages(olderThan time.Duration) error {
	cutoffTime := time.Now().Add(-olderThan)
	return r.db.Where("timestamp < ?", cutoffTime).Delete(&database.MessageRecord{}).Error
}

// GetMessageCount returns the total number of messages in a room
func (r *MessageRepository) GetMessageCount(roomCode string) (int64, error) {
	var count int64
	err := r.db.Model(&database.MessageRecord{}).Where("room_code = ?", roomCode).Count(&count).Error
	return count, err
}
