package handlers

import (
	"context"
	"errors"
	"log"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_notification "gitHub.com/Aldriczz/AY.com-backend/common/proto/notification"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type NotificationGrpcHandler struct {
	pb_notification.UnimplementedNotificationServiceServer
	NotificationHandler *NotificationHandler
	userClient    pb_user.UserServiceClient
}

func NewGrpcNotificationHandler(notificationHandler *NotificationHandler, conn *grpc.ClientConn) *NotificationGrpcHandler {
	return &NotificationGrpcHandler{
		NotificationHandler: notificationHandler,
		userClient:    pb_user.NewUserServiceClient(conn),
	}
}

func (h *NotificationGrpcHandler) GetNotificationsByRecipientId(ctx context.Context, req *pb_notification.GetNotificationsByRecepientIdRequest) (*pb_notification.GetNotificationsByRecepientIdResponse, error) {

	response := h.NotificationHandler.GetNotificationsByRecipientId(ctx, req);
	if response.Success == false {
		return nil, errors.New(response.Message)
	}

	notifications, ok := response.Data.([]models.Notification)
	if !ok {
		return nil, status.Errorf(codes.Internal, "Failed to process threads data")
	}

	userIDs := extractSenderIDs(notifications)
	usersMap, err := h.getSendersMap(ctx, userIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get user data")
	}

	pbNotifications := h.convertModelsToProtoNotifications(ctx, notifications, usersMap)

	return &pb_notification.GetNotificationsByRecepientIdResponse{
		Notifications: pbNotifications,
	}, nil
}

func extractSenderIDs(notifications []models.Notification) []string {
	userIDsMap := make(map[string]bool)
	for _, notification := range notifications {
		userIDsMap[notification.ActorID] = true
	}

	userIDs := make([]string, 0, len(userIDsMap))
	for userID := range userIDsMap {
		userIDs = append(userIDs, userID)
	}
	
	return userIDs
}

func (h *NotificationGrpcHandler) getSendersMap(ctx context.Context, userIDs []string) (map[string]*pb_user.User, error) {
	if len(userIDs) == 0 {
		return map[string]*pb_user.User{}, nil
	}
	
	userResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{UserIds: userIDs})
	if err != nil {
		return nil, err
	}

	usersMap := make(map[string]*pb_user.User)
	for _, user := range userResponse.Users {
		usersMap[user.UserId] = user
	}
	
	return usersMap, nil
}

func (h *NotificationGrpcHandler) convertModelsToProtoNotifications(
	ctx context.Context,
	notifications []models.Notification,
	usersMap map[string]*pb_user.User,
) []*pb_notification.Notification {
	pbThreads := make([]*pb_notification.Notification, 0, len(notifications))
	
	for _, notification := range notifications {
		user, exists := usersMap[notification.ActorID]
		if !exists {
			log.Printf("User %s not found in map", notification.ActorID)
			continue
		}
		
		pbThread := convertNotificationToProto(
			ctx,
			notification,
			user,
		)
		
		pbThreads = append(pbThreads, pbThread)
	}
	
	return pbThreads
}

func convertNotificationToProto(
	ctx context.Context,
	notification models.Notification,
	user *pb_user.User,
) *pb_notification.Notification {
	sender := convertToSender(user)

	return &pb_notification.Notification{
		NotificationId: &notification.ID,
		NotificationType:           &notification.Type,
		RecipientId:               &notification.RecipientID,
		ResourceId: 			  &notification.ResourceID,
		ResourceType:             &notification.ResourceType,
		Message:                  &notification.Message,
		CreatedAt:                timestamppb.New(notification.CreatedAt),
		Sender: 				&sender,
	}
}

func convertToSender(user *pb_user.User) pb_notification.Sender {
	return pb_notification.Sender{
		UserId:           &user.UserId,
		Name:             &user.Name,
		Username:         &user.Username,
		Email:            &user.Email,
		Gender:           &user.Gender,
		ProfilePictureUrl: &user.ProfilePictureUrl,
		BannerUrl:        &user.BannerUrl,
		DateOfBirth:      user.DateOfBirth,
		IsDeactivated:    &user.IsDeactivated,
	}
}