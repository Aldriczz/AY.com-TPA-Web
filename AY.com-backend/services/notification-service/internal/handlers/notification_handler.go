package handlers

import (
	"context"

	pb_notification "gitHub.com/Aldriczz/AY.com-backend/common/proto/notification"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/notification-service/internal/repository"
)

type NotificationHandler struct {
	NotificationRepo     *repository.NotificationRepository
}

func NewNotificationHandler(notificationRepo *repository.NotificationRepository, ) *NotificationHandler {
	return &NotificationHandler{
		NotificationRepo:     notificationRepo,
	}
}

func (s *NotificationHandler) GetNotificationsByRecipientId(ctx context.Context, req *pb_notification.GetNotificationsByRecepientIdRequest) utils.ResponseFormat {
	return s.NotificationRepo.GetNotificationsByRecipientId(ctx, req)
}