package handlers

import (
	"context"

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
}

func NewMessageGrpcHandler(messageHandler *MessageHandler) *MessageGrpcHandler {
	return &MessageGrpcHandler{
		MessageHandler: messageHandler,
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
	return message, nil
}

func (h *MessageGrpcHandler) UnsendMessage(ctx context.Context, req *pb_message.UnsendMessageRequest) (*pb_message.UnsendMessageResponse, error) {
	response, _, err := h.MessageHandler.UnsendMessage(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to unsend message: %v", err)
	}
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
	response, err := h.MessageHandler.GetMessages(ctx, req)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get messages: %v", err)
	}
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
	return response, nil
}
