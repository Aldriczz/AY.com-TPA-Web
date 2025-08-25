package repository

import (
	"context"
	"fmt"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConversationWithMessage struct {
	Conversation models.Conversation
	LastMessage  models.Message
}

type MessageRepository struct {
	DB *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{
		DB: db,
	}
}

func (r *MessageRepository) CreateConversation(ctx context.Context, req *pb_message.CreateConversationRequest) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()

	if !req.IsGroup && len(req.ParticipantIds) == 2 {
		var existingConversationIds []string
		
		user1ConvQuery := tx.Table("conversation_participants").
			Select("conversation_participants.conversation_id").
			Where("conversation_participants.user_id = ?", req.ParticipantIds[0])
		
		tx.Table("conversation_participants").
			Select("conversation_participants.conversation_id").
			Joins("JOIN conversations ON conversations.conversation_id = conversation_participants.conversation_id").
			Where("conversation_participants.user_id = ? AND conversation_participants.conversation_id IN (?)", 
				req.ParticipantIds[1], user1ConvQuery).
			Where("conversations.is_group = ?", false).
			Pluck("conversation_participants.conversation_id", &existingConversationIds)
		
		if len(existingConversationIds) > 0 {
			var conversation models.Conversation
			if err := tx.
				Preload("Participants").
				Where("conversation_id = ?", existingConversationIds[0]).
				First(&conversation).Error; err == nil {
				tx.Commit()
				return utils.ResponseFormat{
					Success: true,
					Message: "Conversation already exists",
					Data:    conversation,
				}
			}
		}
	}

	conversation := models.Conversation{
		ConversationID: uuid.New().String(),
		IsGroup:        req.IsGroup,
	}

	if err := tx.Create(&conversation).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create conversation",
			Data:    nil,
		}
	}

	for _, participantId := range req.ParticipantIds {
		participant := models.ConversationParticipant{
			ParticipantID:  uuid.New().String(),
			ConversationID: conversation.ConversationID,
			UserID:         participantId,
		}

		if err := tx.Create(&participant).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to add participant to conversation",
				Data:    nil,
			}
		}
	}

	tx.Commit()

	r.DB.WithContext(ctx).
		Preload("Participants").
		Where("conversation_id = ?", conversation.ConversationID).
		First(&conversation)

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully created conversation",
		Data:    conversation,
	}
}

func (r *MessageRepository) AddParticipantToConversation(ctx context.Context, req *pb_message.AddParticipantRequest) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()
	
	var conversation models.Conversation
	if err := tx.Where("conversation_id = ?", req.ConversationId).First(&conversation).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false, 
			Message: "Conversation not found",
			Data:    nil,
		}
	}
	
	if !conversation.IsGroup {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Cannot add participants to a direct conversation",
			Data:    nil,
		}
	}
	
	var existingParticipant models.ConversationParticipant
	result := tx.Where("conversation_id = ? AND user_id = ?", req.ConversationId, req.UserId).First(&existingParticipant)
	
	if result.Error == nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "User is already a participant in this conversation",
			Data:    nil,
		}
	}
	
	participant := models.ConversationParticipant{
		ParticipantID:  uuid.New().String(),
		ConversationID: req.ConversationId,
		UserID:         req.UserId,
	}
	
	if err := tx.Create(&participant).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to add participant to conversation",
			Data:    nil,
		}
	}
	
	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully added participant to conversation",
		Data:    participant,
	}
}

func (r *MessageRepository) RemoveParticipantFromConversation(ctx context.Context, req *pb_message.RemoveParticipantRequest) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()
	
	var conversation models.Conversation
	if err := tx.Where("conversation_id = ?", req.ConversationId).First(&conversation).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Conversation not found",
			Data:    nil,
		}
	}
	
	if !conversation.IsGroup {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Cannot remove participants from a direct conversation",
			Data:    nil,
		}
	}
	fmt.Println("CONV: ", req.ConversationId, "USER: ", req.UserId)
	result := tx.Where("conversation_id = ? AND user_id = ?", req.ConversationId, req.UserId).Delete(&models.ConversationParticipant{})
	
	if result.Error != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to remove participant from conversation",
			Data:    nil,
		}
	}
	
	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully removed participant from conversation",
		Data:    nil,
	}
}

func (r *MessageRepository) SendMessage(ctx context.Context, req models.Message) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()
	
	var conversation models.Conversation
	if err := tx.Where("conversation_id = ?", req.ConversationID).First(&conversation).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Conversation not found",
			Data:    nil,
		}
	}
	
	var participant models.ConversationParticipant
	if err := tx.Where("conversation_id = ? AND user_id = ?", req.ConversationID, req.SenderID).First(&participant).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Sender is not a participant in this conversation",
			Data:    nil,
		}
	}
	
	if err := tx.Create(&req).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to send message",
			Data:    nil,
		}
	}
	
	if err := tx.Model(&models.Conversation{}).Where("conversation_id = ?", req.ConversationID).
		Update("updated_at", gorm.Expr("NOW()")).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to update conversation timestamp",
			Data:    nil,
		}
	}
	
	tx.Commit()
	
	var completeMessage models.Message
	r.DB.WithContext(ctx).
		Preload("Media").
		Where("message_id = ?", req.MessageID).
		First(&completeMessage)
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Message sent successfully",
		Data:    completeMessage,
	}
}

func (r *MessageRepository) UnsendMessage(ctx context.Context, req *pb_message.UnsendMessageRequest) (utils.ResponseFormat, string) {
	tx := r.DB.WithContext(ctx).Begin()
	
	var message models.Message
	if err := tx.Where("message_id = ?", req.MessageId).First(&message).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Message not found",
			Data:    nil,
		}, ""
	}
	
	if message.SenderID != req.RequesterId {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Only the sender can unsend this message",
			Data:    nil,
		}, ""
	}
	
	if err := tx.Model(&message).Update("is_unsent", true).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to unsend message",
			Data:    nil,
		}, ""
	}
	
	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Message unsent successfully",
		Data:    message,
	}, message.ConversationID
}

func (r *MessageRepository) GetConversations(ctx context.Context, userId string) utils.ResponseFormat {
	var conversations []models.Conversation
	
	err := r.DB.WithContext(ctx).
		Distinct("conversations.*").
		Joins("JOIN conversation_participants ON conversations.conversation_id = conversation_participants.conversation_id").
		Where("conversation_participants.user_id = ?", userId).
		Order("conversations.updated_at DESC").
		Find(&conversations).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to fetch conversations",
			Data:    nil,
		}
	}
	
	if len(conversations) == 0 {
		return utils.ResponseFormat{
			Success: true,
			Message: "No conversations found",
			Data:    []models.Conversation{},
		}
	}
	
	conversationsWithDetails := make([]ConversationWithMessage, 0, len(conversations))
	
	for i := range conversations {
		r.DB.WithContext(ctx).
			Preload("Participants").
			Where("conversation_id = ?", conversations[i].ConversationID).
			First(&conversations[i])
		
		var lastMessage models.Message
		r.DB.WithContext(ctx).
			Preload("Media").
			Where("conversation_id = ?", conversations[i].ConversationID).
			Order("created_at DESC").
			First(&lastMessage)
		
		conversationsWithDetails = append(conversationsWithDetails, ConversationWithMessage{
			Conversation: conversations[i],
			LastMessage:  lastMessage,
		})
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully fetched conversations",
		Data:    conversationsWithDetails,
	}
}

func (r *MessageRepository) GetMessages(ctx context.Context, req *pb_message.GetMessagesRequest) utils.ResponseFormat {
	var participant models.ConversationParticipant
	if err := r.DB.WithContext(ctx).
		Where("conversation_id = ? AND user_id = ?", req.ConversationId, req.UserId).
		First(&participant).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a participant in this conversation",
			Data:    nil,
		}
	}

	query := r.DB.WithContext(ctx).
		Preload("Media").
		Where("conversation_id = ?", req.ConversationId).
		Order("created_at ASC")
	
	var messages []models.Message
	if err := query.Find(&messages).Error; err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to fetch messages",
			Data:    nil,
		}
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully fetched messages",
		Data: models.MessagesResponse{
			Messages: messages,
		},
	}
}

func (r *MessageRepository) GetConversationParticipants(ctx context.Context, conversationId string) utils.ResponseFormat {
	var participants []models.ConversationParticipant
	
	err := r.DB.WithContext(ctx).
		Where("conversation_id = ?", conversationId).
		Find(&participants).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to fetch conversation participants",
			Data:    nil,
		}
	}
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully fetched conversation participants",
		Data:    participants,
	}
}

func (r *MessageRepository) GetConversationById(ctx context.Context, req *pb_message.GetConversationRequest) utils.ResponseFormat {
	var conversation models.Conversation
	
	err := r.DB.WithContext(ctx).
		Preload("Participants").
		Where("conversation_id = ?", req.ConversationId).
		First(&conversation).Error
	
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Conversation not found",
			Data:    nil,
		}
	}
	
	isParticipant := false
	for _, p := range conversation.Participants {
		if p.UserID == req.RequesterId {
			isParticipant = true
			break
		}
	}
	
	if !isParticipant {
		return utils.ResponseFormat{
			Success: false,
			Message: "User is not a participant in this conversation",
			Data:    nil,
		}
	}
	
	var lastMessage models.Message
	r.DB.WithContext(ctx).
		Preload("Media").
		Where("conversation_id = ?", req.ConversationId).
		Order("created_at DESC").
		First(&lastMessage)
	
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully fetched conversation",
		Data: ConversationWithMessage{
			Conversation: conversation,
			LastMessage: lastMessage,
		},
	}
}

func (r *MessageRepository) DeleteConversation(ctx context.Context, conversationId string) utils.ResponseFormat {
	tx := r.DB.WithContext(ctx).Begin()
	
	var conversation models.Conversation
	if err := tx.Where("conversation_id = ?", conversationId).First(&conversation).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Conversation not found",
			Data:    nil,
		}
	}
	
	var messages []models.Message
	if err := tx.Where("conversation_id = ?", conversationId).Find(&messages).Error; err == nil {
		for _, msg := range messages {
			if err := tx.Where("message_id = ?", msg.MessageID).Delete(&models.MessageMedia{}).Error; err != nil {
				tx.Rollback()
				return utils.ResponseFormat{
					Success: false,
					Message: "Failed to delete message media",
					Data:    nil,
				}
			}
		}
		
	if err := tx.Where("conversation_id = ?", conversationId).Delete(&models.Message{}).Error; err != nil {
			tx.Rollback()
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to delete messages",
				Data:    nil,
			}
		}
	}
	
	if err := tx.Where("conversation_id = ?", conversationId).Delete(&models.ConversationParticipant{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to delete conversation participants",
			Data:    nil,
		}
	}
	
	if err := tx.Where("conversation_id = ?", conversationId).Delete(&models.Conversation{}).Error; err != nil {
		tx.Rollback()
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to delete conversation",
			Data:    nil,
		}
	}
	
	tx.Commit()
	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully deleted conversation",
		Data:    nil,
	}
}