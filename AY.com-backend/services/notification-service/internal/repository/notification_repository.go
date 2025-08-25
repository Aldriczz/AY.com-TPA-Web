package repository

import (
	"context"
	"log"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_notification "gitHub.com/Aldriczz/AY.com-backend/common/proto/notification"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	DB *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{
		DB: db,
	}
}

func (r *NotificationRepository) SaveNotification(ctx context.Context, notification models.Notification) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	var existingNotification models.Notification
	result := tx.Where("notification_type = ? AND actor_id = ? AND recipient_id = ? AND resource_id = ?", notification.Type, notification.ActorID, notification.RecipientID, notification.ResourceID).First(&existingNotification)

	if result.Error == nil {
		return utils.ResponseFormat{
			Success: true,
			Message: "Notification already exists",
			Data:    existingNotification,
		}
	}
	if err := r.DB.WithContext(ctx).Create(&notification).Error; err != nil {
		log.Printf("Error saving notification: %v", err)
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to save notification",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Notification saved successfully",
		Data:    notification,
	}
}

func (r *NotificationRepository) GetNotificationsByRecipientId(ctx context.Context, req *pb_notification.GetNotificationsByRecepientIdRequest) utils.ResponseFormat {
	var notifications []models.Notification
	
	if err := r.DB.WithContext(ctx).
		Where("recipient_id = ?", req.RecipientId).
		Order("created_at DESC").
		Find(&notifications).Error; err != nil {
		
		log.Printf("Error retrieving notifications: %v", err)
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to retrieve notifications",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Notifications retrieved successfully",
		Data:    notifications,
	}
}


func ConvertEventToNotification(event utils.NotificationEvent) models.Notification {
	return models.Notification{
		ID:           uuid.New().String(),
		Type:         string(event.EventType),
		ActorID:      event.ActorID,
		RecipientID:  event.RecipientID,
		ResourceID:   event.ResourceID,
		ResourceType: event.ResourceType,
		Message:      event.Message,
		CreatedAt:    event.Timestamp,
		UpdatedAt:    time.Now(),
	}
}