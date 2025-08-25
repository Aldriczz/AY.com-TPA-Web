package models

import "time"

type Conversation struct {
	ConversationID  string    `gorm:"type:uuid;primaryKey;column:conversation_id" json:"conversation_id"`
	IsGroup         bool      `gorm:"default:false;column:is_group" json:"is_group"`
	CreatedAt       time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`
	
	Participants []ConversationParticipant `gorm:"foreignKey:ConversationID;references:ConversationID" json:"participants"`
	Messages     []Message                 `gorm:"foreignKey:ConversationID;references:ConversationID" json:"messages"`

	tableName struct{} `gorm:"conversations"`
}

type ConversationParticipant struct {
	ParticipantID  string    `gorm:"type:uuid;primaryKey;column:participant_id" json:"participant_id"`
	ConversationID string    `gorm:"type:uuid;not null;column:conversation_id" json:"conversation_id"`
	UserID         string    `gorm:"not null;column:user_id" json:"user_id"`
	CreatedAt      time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`

	tableName struct{} `gorm:"conversation_participants"`
}

type Message struct {
	MessageID      string    `gorm:"type:uuid;primaryKey;column:message_id" json:"message_id"`
	ConversationID string    `gorm:"type:uuid;not null;column:conversation_id" json:"conversation_id"`
	SenderID       string    `gorm:"not null;column:sender_id" json:"sender_id"`
	Content        string    `gorm:"type:text;column:content" json:"content"`
	IsUnsent       bool      `gorm:"default:false;column:is_unsent" json:"is_unsent"`
	CreatedAt      time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime;column:updated_at" json:"updated_at"`
	
	Media []MessageMedia `gorm:"foreignKey:MessageID;references:MessageID" json:"media"`

	tableName struct{} `gorm:"messages"`
}

type MessageMedia struct {
	MediaID   string    `gorm:"type:uuid;primaryKey;column:media_id" json:"media_id"`
	MessageID string    `gorm:"type:uuid;not null;column:message_id" json:"message_id"`
	MediaURL  string    `gorm:"type:text;column:media_url" json:"media_url"`
	MediaType string    `gorm:"type:varchar(20);column:media_type" json:"media_type"`
	CreatedAt time.Time `gorm:"autoCreateTime;column:created_at" json:"created_at"`

	tableName struct{} `gorm:"message_media"`
}

type MessagesResponse struct {
	Messages   []Message `json:"messages"`
}