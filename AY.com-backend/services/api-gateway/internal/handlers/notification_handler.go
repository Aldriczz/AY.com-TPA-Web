package handlers

import (
	"context"
	"net/http"
	"time"

	pb_notification "gitHub.com/Aldriczz/AY.com-backend/common/proto/notification"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type NotificationHandler struct {
	client pb_notification.NotificationServiceClient
}

func NewNotificationServiceClient(addr string) (pb_notification.NotificationServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_notification.NewNotificationServiceClient(conn), func() {
		conn.Close()
	}
}

func NewNotificationHandler(client pb_notification.NotificationServiceClient) *NotificationHandler {
	return &NotificationHandler{client}
}

// @Summary Get user notifications
// @Description Get all notifications for a specific user
// @Tags notification
// @Security BearerAuth
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_notification.GetNotificationsByRecepientIdResponse}
// @Failure 500 {object} utils.ResponseFormat
// @Router /notification/{userId} [get]
func (h *NotificationHandler) GetNotificationsByRecipientId(c *gin.Context) {
	userId := c.Param("userId")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	notifications, err := h.client.GetNotificationsByRecipientId(ctx, &pb_notification.GetNotificationsByRecepientIdRequest{
		RecipientId: &userId,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
			Success: true,
			Message: "Successfully retrieved notifications",
			Data:    notifications,
		})
}

