package models

import "time"

type Notification struct {
	ID           string    `json:"id" gorm:"primaryKey;column:notification_id"`
	Type         string    `json:"type" gorm:"column:notification_type"`
	ActorID      string    `json:"actor_id" gorm:"column:actor_id"`
	RecipientID  string    `json:"recipient_id" gorm:"column:recipient_id"`
	ResourceID   string    `json:"resource_id" gorm:"column:resource_id"`
	ResourceType string    `json:"resource_type" gorm:"column:resource_type"`
	Message      string    `json:"message" gorm:"column:message"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}