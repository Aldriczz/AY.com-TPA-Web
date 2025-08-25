package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MessageGrpcHandler struct {
	pb_message.UnimplementedMessageServiceServer
	MessageHandler *MessageHandler
	redisService    *RedisService
}

func NewMessageGrpcHandler(messageHandler *MessageHandler, redis_service *RedisService) *MessageGrpcHandler {
	return &MessageGrpcHandler{
		MessageHandler: messageHandler,
		redisService:  redis_service,
	}
}

func (h *MessageGrpcHandler) CreateConversation(ctx context.Context, req *pb_message.CreateConversationRequest) (*pb_message.Conversation, error) {
	conversation, err := h.MessageHandler.CreateConversation(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create conversation: %v", err)
	}
	return conversation, nil
}

func (h *MessageGrpcHandler) AddParticipantToConversation(ctx context.Context, req *pb_message.AddParticipantRequest) (*pb_message.AddParticipantResponse, error) {
	response, err := h.MessageHandler.AddParticipantToConversation(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to add participant: %v", err)
	}
	return response, nil
}

func (h *MessageGrpcHandler) RemoveParticipantFromConversation(ctx context.Context, req *pb_message.RemoveParticipantRequest) (*pb_message.RemoveParticipantResponse, error) {
	response, err := h.MessageHandler.RemoveParticipantFromConversation(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to remove participant: %v", err)
	}
	return response, nil
}

func (h *MessageGrpcHandler) SendMessage(ctx context.Context, req *pb_message.SendMessageRequest) (*pb_message.Message, error) {
	message, err := h.MessageHandler.SendMessage(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to send message: %v", err)
	}
	h.DeleteRedisCache(ctx, "messages:"+req.ConversationId)
	return message, nil
}

func (h *MessageGrpcHandler) UnsendMessage(ctx context.Context, req *pb_message.UnsendMessageRequest) (*pb_message.UnsendMessageResponse, error) {
	response, convId, err := h.MessageHandler.UnsendMessage(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to unsend message: %v", err)
	}
	h.DeleteRedisCache(ctx, "messages:"+convId)
	return response, nil
}

func (h *MessageGrpcHandler) GetConversations(ctx context.Context, req *pb_message.GetConversationsRequest) (*pb_message.GetConversationsResponse, error) {
	response, err := h.MessageHandler.GetConversations(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get conversations: %v", err)
	}
	return response, nil
}

func (h *MessageGrpcHandler) GetMessages(ctx context.Context, req *pb_message.GetMessagesRequest) (*pb_message.GetMessagesResponse, error) {
	cacheKey := "messages:" + req.ConversationId
	
	if cachedThreads := h.getMessagesFromCache(cacheKey); cachedThreads != nil {
		return &pb_message.GetMessagesResponse{Messages: cachedThreads}, nil
	}

	response, err := h.MessageHandler.GetMessages(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get messages: %v", err)
	}
	h.setCache(cacheKey, response)
	return response, nil
}

func (h *MessageGrpcHandler) GetConversationById(ctx context.Context, req *pb_message.GetConversationRequest) (*pb_message.ConversationWithDetails, error) {
	response, err := h.MessageHandler.GetConversationById(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get conversation: %v", err)
	}
	return response, nil
}

func userToUserMessage(user *pb_user.User) *pb_message.UserMessage {
	if user == nil {
		return nil
	}
	
	return &pb_message.UserMessage{
		UserId:           user.UserId,
		Name:             user.Name,
		Username:         user.Username,
		ProfilePictureUrl: user.ProfilePictureUrl,
		IsVerified:       user.IsVerified,
	}
}

func messageToProtoWithUser(message models.Message, user *pb_user.User) *pb_message.Message {
	protoMessage := &pb_message.Message{
		MessageId:      message.MessageID,
		ConversationId: message.ConversationID,
		SenderId:       message.SenderID,
		Content:        message.Content,
		IsUnsent:       message.IsUnsent,
		CreatedAt:      timestamppb.New(message.CreatedAt),
		UpdatedAt:      timestamppb.New(message.UpdatedAt),
		Media:          make([]*pb_message.MessageMedia, 0, len(message.Media)),
	}
	
	for _, media := range message.Media {
		protoMessage.Media = append(protoMessage.Media, &pb_message.MessageMedia{
			MediaId:   media.MediaID,
			MessageId: media.MessageID,
			MediaUrl:  media.MediaURL,
			MediaType: media.MediaType,
			CreatedAt: timestamppb.New(media.CreatedAt),
		})
	}
	
	if user != nil {
		protoMessage.Sender = userToUserMessage(user)
	}
	
	return protoMessage
}

func (h *MessageGrpcHandler) DeleteConversation(ctx context.Context, req *pb_message.DeleteConversationRequest) (*pb_message.DeleteConversationResponse, error) {
	response, err := h.MessageHandler.DeleteConversation(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete conversation: %v", err)
	}
	h.DeleteRedisCache(ctx, "messages:"+req.ConversationId)
	return response, nil
}

func (h *MessageGrpcHandler) getMessagesFromCache(cacheKey string) []*pb_message.Message {
	var messages []*pb_message.Message
	err := h.getFromCache(cacheKey, &messages)
	if err != nil {
		return nil
	}
	return messages
}

func (h *MessageGrpcHandler) getFromCache(cacheKey string, result interface{}) error {
	isCache, err := h.redisService.Exists(cacheKey)
	if err != nil {
		log.Println("Failed to check cache:", err)
		return err
	}

	if isCache {
		data, err := h.redisService.Get(cacheKey)
		if err == nil && data != "" {
			err = json.Unmarshal([]byte(data), result)
			if err == nil {
				return nil
			}
			log.Printf("Failed to unmarshal cached data: %v\n", err)
			return err
		}
	}

	return fmt.Errorf("cache miss or error")
}

func (h *MessageGrpcHandler) setCache(cacheKey string, data interface{}) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		log.Printf("Failed to marshal data for cache: %v", err)
		return
	}

	err = h.redisService.Set(cacheKey, string(dataJSON), 10*time.Minute)
	if err != nil {
		log.Printf("Failed to set cache: %v", err)
	}
}

func (h *MessageGrpcHandler) DeleteRedisCache(ctx context.Context, cacheKey string) {
	isExists, err := h.redisService.Exists(cacheKey)
	if err != nil {
		log.Println("Error checking cache:", err)
		return
	}

	if isExists {
		h.redisService.Del(cacheKey)
	}
}