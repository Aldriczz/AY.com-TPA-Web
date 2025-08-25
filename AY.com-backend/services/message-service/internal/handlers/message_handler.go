package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	pb_supabase "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/message-service/internal/repository"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MessageHandler struct {
	MessageRepo *repository.MessageRepository
	userClient  pb_user.UserServiceClient
	supabaseClient pb_supabase.SupabaseServiceClient
}

func NewMessageHandler(messageRepo *repository.MessageRepository, conn *grpc.ClientConn, supabaseConn *grpc.ClientConn) *MessageHandler {
	return &MessageHandler{
		MessageRepo: messageRepo,
		userClient:  pb_user.NewUserServiceClient(conn),
		supabaseClient: pb_supabase.NewSupabaseServiceClient(supabaseConn),
	}
}

func (h *MessageHandler) CreateConversation(ctx context.Context, req *pb_message.CreateConversationRequest) (*pb_message.Conversation, error) {
	if len(req.ParticipantIds) < 2 {
		return nil, errors.New("at least two participants are required for a conversation")
	}

	resp := h.MessageRepo.CreateConversation(ctx, req)
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}

	conversation, ok := resp.Data.(models.Conversation)
	if !ok {
		return nil, errors.New("failed to process conversation data")
	}
	
	userIDs := make([]string, 0, len(conversation.Participants))
	for _, participant := range conversation.Participants {
		userIDs = append(userIDs, participant.UserID)
	}
	
	usersResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: userIDs,
	})
	
	usersMap := make(map[string]*pb_user.User)
	if err == nil {
		for _, user := range usersResponse.Users {
			usersMap[user.UserId] = user
		}
	}
	
	protoConversation := &pb_message.Conversation{
		ConversationId: conversation.ConversationID,
		IsGroup:        conversation.IsGroup,
		CreatedAt:      timestamppb.New(conversation.CreatedAt),
		UpdatedAt:      timestamppb.New(conversation.UpdatedAt),
		Participants:   make([]*pb_message.UserMessage, 0, len(conversation.Participants)),
	}
	
	for _, participant := range conversation.Participants {
		if user, exists := usersMap[participant.UserID]; exists {
			protoConversation.Participants = append(protoConversation.Participants, &pb_message.UserMessage{
				UserId:           user.UserId,
				Name:             user.Name,
				Username:         user.Username,
				ProfilePictureUrl: user.ProfilePictureUrl,
				IsVerified:       user.IsVerified,
			})
		}
	}
	
	return protoConversation, nil
}

func (h *MessageHandler) AddParticipantToConversation(ctx context.Context, req *pb_message.AddParticipantRequest) (*pb_message.AddParticipantResponse, error) {
	resp := h.MessageRepo.AddParticipantToConversation(ctx, req)
	
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}
	
	participant, ok := resp.Data.(models.ConversationParticipant)
	if !ok {
		return nil, errors.New("failed to process participant data")
	}
	
	return &pb_message.AddParticipantResponse{
		Success:       true,
		Message:       resp.Message,
		ParticipantId: participant.ParticipantID,
	}, nil
}

func (h *MessageHandler) RemoveParticipantFromConversation(ctx context.Context, req *pb_message.RemoveParticipantRequest) (*pb_message.RemoveParticipantResponse, error) {
	resp := h.MessageRepo.RemoveParticipantFromConversation(ctx, req)
	
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}
	
	return &pb_message.RemoveParticipantResponse{
		Success: true,
		Message: resp.Message,
	}, nil
}

func (h *MessageHandler) SendMessage(ctx context.Context, req *pb_message.SendMessageRequest) (*pb_message.Message, error) {
	if req.Content == "" {
		return nil, errors.New("message must have content")
	}

	var messageMedias []models.MessageMedia
	
	var counter int = 0
	for i, mediaFile := range req.MediaFiles {
		var mediaType string
		if req.MediaTypes[i] != "" {
			mediaType = req.MediaTypes[i]
			fmt.Printf("Using specified media type: %s\n", mediaType)
		} else {
			mimeType := http.DetectContentType(mediaFile)
			fmt.Printf("Detected MIME type: %s\n", mimeType)
			
			if mimeType == "image/gif" {
				mediaType = "gif"
			} else if strings.HasPrefix(mimeType, "image") {
				mediaType = "image"
			} else if strings.HasPrefix(mimeType, "video") {
				mediaType = "video"
			} else {
				mediaType = "unknown"
			}
			fmt.Printf("Auto-detected media type: %s\n", mediaType)
		}
		
		bucketName := "chat"
		fmt.Printf("Uploading to bucket: %s\n", bucketName)
		
		filePath := fmt.Sprintf("%s_%d", req.SenderId, counter)
		fmt.Printf("File path for upload: %s\n", filePath)
		
		responSupabase, err := h.supabaseClient.UploadFile(ctx, &pb_supabase.UploadFileRequest{
			BucketName: utils.PtrString(bucketName),
			FilePath:   utils.PtrString(filePath),
			FileData:   mediaFile,
		})

		if err != nil {
			fmt.Printf("Error uploading file to Supabase: %v\n", err)
			return nil, errors.New(fmt.Sprintf("Error uploading file to Supabase: %v", err))
		}
		
		if responSupabase == nil {
			fmt.Printf("Error: Supabase response is nil\n")
			return nil, errors.New("Error: Supabase response is nil")
		}
		
		fmt.Printf("File upload success: %v\n", *responSupabase.Success)
		fmt.Printf("File URL: %s\n", *responSupabase.FileUrl)
		
		finalMediaType := mediaType
		if responSupabase.MediaType != nil && *responSupabase.MediaType != "" {
			finalMediaType = *responSupabase.MediaType
			fmt.Printf("Using media type from Supabase response: %s\n", finalMediaType)
		}
		
		messageMedia := models.MessageMedia{
			MediaID:   uuid.New().String(),
			MediaURL:  *responSupabase.FileUrl,
			MediaType: finalMediaType,
			CreatedAt: time.Now(),	
		}
		
		messageMedias = append(messageMedias, messageMedia)
		counter++	
	}

	messageId := uuid.New().String()
	message := models.Message{
		MessageID:      messageId,
		ConversationID: req.ConversationId,
		SenderID:       req.SenderId,
		Content:        req.Content,
		IsUnsent:       false,
		Media: 		messageMedias,
	}

	resp := h.MessageRepo.SendMessage(ctx, message)
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}

	messageData, ok := resp.Data.(models.Message)
	if !ok {
		return nil, errors.New("failed to process message data")
	}

	userResp, err := h.userClient.GetUserById(ctx, &pb_user.GetUserRequest{
		UserId: req.SenderId,
	})
	
	protoMessage := &pb_message.Message{
		MessageId:      messageData.MessageID,
		ConversationId: messageData.ConversationID,
		SenderId:       messageData.SenderID,
		Content:        messageData.Content,
		IsUnsent:       messageData.IsUnsent,
		CreatedAt:      timestamppb.New(messageData.CreatedAt),
		UpdatedAt:      timestamppb.New(messageData.UpdatedAt),
		Media:          make([]*pb_message.MessageMedia, 0, len(messageData.Media)),
	}

	for _, media := range messageData.Media {
		protoMessage.Media = append(protoMessage.Media, &pb_message.MessageMedia{
			MediaId:   media.MediaID,
			MessageId: media.MessageID,
			MediaUrl:  media.MediaURL,
			MediaType: media.MediaType,
			CreatedAt: timestamppb.New(media.CreatedAt),
		})
	}

	if err == nil {
		protoMessage.Sender = &pb_message.UserMessage{
			UserId:           userResp.UserId,
			Name:             userResp.Name,
			Username:         userResp.Username,
			ProfilePictureUrl: userResp.ProfilePictureUrl,
			IsVerified:       userResp.IsVerified,
		}
	}

	return protoMessage, nil
}

func (h *MessageHandler) UnsendMessage(ctx context.Context, req *pb_message.UnsendMessageRequest) (*pb_message.UnsendMessageResponse, string, error) {
	resp, convId := h.MessageRepo.UnsendMessage(ctx, req)
	
	if !resp.Success {
		return nil, "", errors.New(resp.Message)
	}

	respData, ok := resp.Data.(models.Message)
	if !ok {
		return nil,"", errors.New("failed to process unsend message data")
	}
	
	return &pb_message.UnsendMessageResponse{
		Success:   true,
		Message:   resp.Message,
		MessageId: req.MessageId,
		ConversationId: respData.ConversationID,
	},convId, nil
}

func (h *MessageHandler) GetConversations(ctx context.Context, req *pb_message.GetConversationsRequest) (*pb_message.GetConversationsResponse, error) {
	conversationsResponse := h.MessageRepo.GetConversations(ctx, req.UserId)

	if !conversationsResponse.Success {
		return nil, errors.New(conversationsResponse.Message)
	}

	if conversationsResponse.Data == nil {
		return &pb_message.GetConversationsResponse{
			Conversations: []*pb_message.Conversation{},
		}, nil
	}

	conversationsWithDetails, ok := conversationsResponse.Data.([]repository.ConversationWithMessage)
	if !ok {
		return nil, errors.New("failed to process conversations data")
	}

	if len(conversationsWithDetails) == 0 {
		return &pb_message.GetConversationsResponse{
			Conversations: []*pb_message.Conversation{},
		}, nil
	}

	userIDs := make(map[string]bool)
	for _, item := range conversationsWithDetails {
		for _, participant := range item.Conversation.Participants {
			userIDs[participant.UserID] = true
		}
		
		if item.LastMessage.MessageID != "" {
			userIDs[item.LastMessage.SenderID] = true
		}
	}

	uniqueUserIDs := make([]string, 0, len(userIDs))
	for userID := range userIDs {
		uniqueUserIDs = append(uniqueUserIDs, userID)
	}

	usersResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: uniqueUserIDs,
	})
	
	usersMap := make(map[string]*pb_user.User)
	if err == nil {
		for _, user := range usersResponse.Users {
			usersMap[user.UserId] = user
		}
	}
	
	protoResponse := &pb_message.GetConversationsResponse{
		Conversations: make([]*pb_message.Conversation, 0, len(conversationsWithDetails)),
	}
	
	for _, item := range conversationsWithDetails {
		conversation := item.Conversation
		lastMessage := item.LastMessage
		
		protoConversation := &pb_message.Conversation{
			ConversationId: conversation.ConversationID,
			IsGroup:        conversation.IsGroup,
			CreatedAt:      timestamppb.New(conversation.CreatedAt),
			UpdatedAt:      timestamppb.New(conversation.UpdatedAt),
			Participants:   make([]*pb_message.UserMessage, 0, len(conversation.Participants)),
		}
		
		for _, participant := range conversation.Participants {
			if user, exists := usersMap[participant.UserID]; exists {
				protoConversation.Participants = append(protoConversation.Participants, &pb_message.UserMessage{
					UserId:           user.UserId,
					Name:             user.Name,
					Username:         user.Username,
					ProfilePictureUrl: user.ProfilePictureUrl,
					IsVerified:       user.IsVerified,
				})
			}
		}
		
		if lastMessage.MessageID != "" {
			protoLastMessage := &pb_message.Message{
				MessageId:      lastMessage.MessageID,
				ConversationId: lastMessage.ConversationID,
				SenderId:       lastMessage.SenderID,
				Content:        lastMessage.Content,
				IsUnsent:       lastMessage.IsUnsent,
				CreatedAt:      timestamppb.New(lastMessage.CreatedAt),
				UpdatedAt:      timestamppb.New(lastMessage.UpdatedAt),
				Media:          make([]*pb_message.MessageMedia, 0, len(lastMessage.Media)),
			}
			
			for _, media := range lastMessage.Media {
				protoLastMessage.Media = append(protoLastMessage.Media, &pb_message.MessageMedia{
					MediaId:   media.MediaID,
					MessageId: media.MessageID,
					MediaUrl:  media.MediaURL,
					MediaType: media.MediaType,
					CreatedAt: timestamppb.New(media.CreatedAt),
				})
			}
			
			if sender, exists := usersMap[lastMessage.SenderID]; exists {
				protoLastMessage.Sender = &pb_message.UserMessage{
					UserId:           sender.UserId,
					Name:             sender.Name,
					Username:         sender.Username,
					ProfilePictureUrl: sender.ProfilePictureUrl,
					IsVerified:       sender.IsVerified,
				}
			}
			
			protoConversation.LastMessage = protoLastMessage
		}
		
		protoResponse.Conversations = append(protoResponse.Conversations, protoConversation)
	}
	
	return protoResponse, nil
}

func (h *MessageHandler) GetMessages(ctx context.Context, req *pb_message.GetMessagesRequest) (*pb_message.GetMessagesResponse, error) {
	messagesResponse := h.MessageRepo.GetMessages(ctx, req)
	
	if !messagesResponse.Success {
		return nil, errors.New(messagesResponse.Message)
	}
	
	messagesData, ok := messagesResponse.Data.(models.MessagesResponse)
	if !ok {
		return nil, errors.New("failed to process messages data")
	}
	
	messages := messagesData.Messages
	if len(messages) == 0 {
		return &pb_message.GetMessagesResponse{
			Messages:   []*pb_message.Message{},
			TotalCount: 0,
			HasMore:    false,
		}, nil
	}
	
	senderIDs := make(map[string]bool)
	for _, message := range messages {
		senderIDs[message.SenderID] = true
	}
	
	uniqueSenderIDs := make([]string, 0, len(senderIDs))
	for senderID := range senderIDs {
		uniqueSenderIDs = append(uniqueSenderIDs, senderID)
	}
	
	usersResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: uniqueSenderIDs,
	})
	
	usersMap := make(map[string]*pb_user.User)
	if err == nil {
		for _, user := range usersResponse.Users {
			usersMap[user.UserId] = user
		}
	}
	
	protoResponse := &pb_message.GetMessagesResponse{
		Messages:   make([]*pb_message.Message, 0, len(messages)),
	}
	
	for _, message := range messages {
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
		if sender, exists := usersMap[message.SenderID]; exists {
			protoMessage.Sender = &pb_message.UserMessage{
				UserId:           sender.UserId,
				Name:             sender.Name,
				Username:         sender.Username,
				ProfilePictureUrl: sender.ProfilePictureUrl,
				IsVerified:       sender.IsVerified,
			}
		}
		
		protoResponse.Messages = append(protoResponse.Messages, protoMessage)
	}
	
	return protoResponse, nil
}

func (h *MessageHandler) GetConversationById(ctx context.Context, req *pb_message.GetConversationRequest) (*pb_message.ConversationWithDetails, error) {
	resp := h.MessageRepo.GetConversationById(ctx, req)
	
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}
	
	data, ok := resp.Data.(repository.ConversationWithMessage)
	if !ok {
		return nil, errors.New("failed to process conversation data")
	}
	
	conversation := data.Conversation
	lastMessage := data.LastMessage
	
	userIDs := make(map[string]bool)
	for _, participant := range conversation.Participants {
		userIDs[participant.UserID] = true
	}
	
	if lastMessage.MessageID != "" {
		userIDs[lastMessage.SenderID] = true
	}
	
	uniqueUserIDs := make([]string, 0, len(userIDs))
	for userID := range userIDs {
		uniqueUserIDs = append(uniqueUserIDs, userID)
	}
	usersResponse, err := h.userClient.GetUsersByIds(ctx, &pb_user.GetUsersByIdsRequest{
		UserIds: uniqueUserIDs,
	})
	
	usersMap := make(map[string]*pb_user.User)
	if err == nil {
		for _, user := range usersResponse.Users {
			usersMap[user.UserId] = user
		}
	}
	
	protoConversation := &pb_message.ConversationWithDetails{
		ConversationId: conversation.ConversationID,
		IsGroup:        conversation.IsGroup,
		CreatedAt:      timestamppb.New(conversation.CreatedAt),
		UpdatedAt:      timestamppb.New(conversation.UpdatedAt),
		Participants:   make([]*pb_message.UserMessage, 0, len(conversation.Participants)),
	}
	
	for _, participant := range conversation.Participants {
		if user, exists := usersMap[participant.UserID]; exists {
			protoConversation.Participants = append(protoConversation.Participants, &pb_message.UserMessage{
				UserId:           user.UserId,
				Name:             user.Name,
				Username:         user.Username,
				ProfilePictureUrl: user.ProfilePictureUrl,
				IsVerified:       user.IsVerified,
			})
		}
	}
	
	if lastMessage.MessageID != "" {
		protoLastMessage := &pb_message.Message{
			MessageId:      lastMessage.MessageID,
			ConversationId: lastMessage.ConversationID,
			SenderId:       lastMessage.SenderID,
			Content:        lastMessage.Content,
			IsUnsent:       lastMessage.IsUnsent,
			CreatedAt:      timestamppb.New(lastMessage.CreatedAt),
			UpdatedAt:      timestamppb.New(lastMessage.UpdatedAt),
			Media:          make([]*pb_message.MessageMedia, 0, len(lastMessage.Media)),
		}
		
		for _, media := range lastMessage.Media {
			protoLastMessage.Media = append(protoLastMessage.Media, &pb_message.MessageMedia{
				MediaId:   media.MediaID,
				MessageId: media.MessageID,
				MediaUrl:  media.MediaURL,
				MediaType: media.MediaType,
				CreatedAt: timestamppb.New(media.CreatedAt),
			})
		}
		
		if sender, exists := usersMap[lastMessage.SenderID]; exists {
			protoLastMessage.Sender = &pb_message.UserMessage{
				UserId:           sender.UserId,
				Name:             sender.Name,
				Username:         sender.Username,
				ProfilePictureUrl: sender.ProfilePictureUrl,
				IsVerified:       sender.IsVerified,
			}
		}
		
		protoConversation.LastMessage = protoLastMessage
	}
	
	return protoConversation, nil
}

func (h *MessageHandler) DeleteConversation(ctx context.Context, req *pb_message.DeleteConversationRequest) (*pb_message.DeleteConversationResponse, error) {
	conversationResp := h.MessageRepo.GetConversationById(ctx, &pb_message.GetConversationRequest{
		ConversationId: req.ConversationId,
		RequesterId:    req.RequesterId,
	})
	
	if !conversationResp.Success {
		return nil, errors.New(conversationResp.Message)
	}
	
	resp := h.MessageRepo.DeleteConversation(ctx, req.ConversationId)
	if !resp.Success {
		return nil, errors.New(resp.Message)
	}
	
	return &pb_message.DeleteConversationResponse{
		Success: true,
		Message: resp.Message,
	}, nil
}