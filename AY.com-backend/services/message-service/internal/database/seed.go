package database

import (
	"context"
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	var conversationsCount int64
	db.Model(&models.Conversation{}).Count(&conversationsCount)
	if conversationsCount > 0 {
		fmt.Println("Seed data already exists, skipping...")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user1Id := "User1"
		user2Id := "User2"
		user3Id := "User3"

		directConversationID := uuid.NewString()
		directConversation := models.Conversation{
			ConversationID: directConversationID,
			IsGroup:        false,
			CreatedAt:      time.Now().Add(-48 * time.Hour),
			UpdatedAt:      time.Now().Add(-1 * time.Hour),
		}

		if err := tx.Create(&directConversation).Error; err != nil {
			return fmt.Errorf("failed to create direct conversation: %w", err)
		}
		fmt.Println("Created direct conversation:", directConversationID)

		participants := []models.ConversationParticipant{
			{
				ParticipantID:  uuid.NewString(),
				ConversationID: directConversationID,
				UserID:         user1Id,
				CreatedAt:      time.Now().Add(-48 * time.Hour),
				UpdatedAt:      time.Now().Add(-48 * time.Hour),
			},
			{
				ParticipantID:  uuid.NewString(),
				ConversationID: directConversationID,
				UserID:         user2Id,
				CreatedAt:      time.Now().Add(-48 * time.Hour),
				UpdatedAt:      time.Now().Add(-48 * time.Hour),
			},
		}

		for _, participant := range participants {
			if err := tx.Create(&participant).Error; err != nil {
				return fmt.Errorf("failed to create participant: %w", err)
			}
			fmt.Println("Added participant to direct conversation:", participant.UserID)
		}

		directMessages := []models.Message{
			{
				MessageID:      uuid.NewString(),
				ConversationID: directConversationID,
				SenderID:       user1Id,
				Content:        "Hey, how are you doing?",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-24 * time.Hour),
				UpdatedAt:      time.Now().Add(-24 * time.Hour),
			},
			{
				MessageID:      uuid.NewString(),
				ConversationID: directConversationID,
				SenderID:       user2Id,
				Content:        "I'm good! Just finished working on that project.",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-23 * time.Hour),
				UpdatedAt:      time.Now().Add(-23 * time.Hour),
			},
			{
				MessageID:      uuid.NewString(),
				ConversationID: directConversationID,
				SenderID:       user1Id,
				Content:        "Great! Let's catch up tomorrow.",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-22 * time.Hour),
				UpdatedAt:      time.Now().Add(-22 * time.Hour),
			},
		}

		for _, message := range directMessages {
			if err := tx.Create(&message).Error; err != nil {
				return fmt.Errorf("failed to create message: %w", err)
			}
			fmt.Println("Created message:", message.MessageID)
		}

		mediaMessageID := uuid.NewString()
		mediaMessage := models.Message{
			MessageID:      mediaMessageID,
			ConversationID: directConversationID,
			SenderID:       user2Id,
			Content:        "Check out this screenshot from the project!",
			IsUnsent:       false,
			CreatedAt:      time.Now().Add(-20 * time.Hour),
			UpdatedAt:      time.Now().Add(-20 * time.Hour),
		}

		if err := tx.Create(&mediaMessage).Error; err != nil {
			return fmt.Errorf("failed to create media message: %w", err)
		}
		fmt.Println("Created media message:", mediaMessageID)

		messageMedia := models.MessageMedia{
			MediaID:   uuid.NewString(),
			MessageID: mediaMessageID,
			MediaURL:  "https://ribocpadbbpontclcays.supabase.co/storage/v1/object/public/message_media/project_screenshot.jpg",
			MediaType: "image",
			CreatedAt: time.Now().Add(-20 * time.Hour),
		}

		if err := tx.Create(&messageMedia).Error; err != nil {
			return fmt.Errorf("failed to create message media: %w", err)
		}
		fmt.Println("Added media to message:", messageMedia.MediaID)

		groupConversationID := uuid.NewString()
		groupConversation := models.Conversation{
			ConversationID: groupConversationID,
			IsGroup:        true,
			CreatedAt:      time.Now().Add(-36 * time.Hour),
			UpdatedAt:      time.Now().Add(-2 * time.Hour),
		}

		if err := tx.Create(&groupConversation).Error; err != nil {
			return fmt.Errorf("failed to create group conversation: %w", err)
		}
		fmt.Println("Created group conversation:", groupConversationID)

		groupParticipants := []models.ConversationParticipant{
			{
				ParticipantID:  uuid.NewString(),
				ConversationID: groupConversationID,
				UserID:         user1Id,
				CreatedAt:      time.Now().Add(-36 * time.Hour),
				UpdatedAt:      time.Now().Add(-36 * time.Hour),
			},
			{
				ParticipantID:  uuid.NewString(),
				ConversationID: groupConversationID,
				UserID:         user2Id,
				CreatedAt:      time.Now().Add(-36 * time.Hour),
				UpdatedAt:      time.Now().Add(-36 * time.Hour),
			},
			{
				ParticipantID:  uuid.NewString(),
				ConversationID: groupConversationID,
				UserID:         user3Id,
				CreatedAt:      time.Now().Add(-36 * time.Hour),
				UpdatedAt:      time.Now().Add(-36 * time.Hour),
			},
		}

		for _, participant := range groupParticipants {
			if err := tx.Create(&participant).Error; err != nil {
				return fmt.Errorf("failed to create group participant: %w", err)
			}
			fmt.Println("Added participant to group conversation:", participant.UserID)
		}

		groupMessages := []models.Message{
			{
				MessageID:      uuid.NewString(),
				ConversationID: groupConversationID,
				SenderID:       user1Id,
				Content:        "Welcome to our project group chat!",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-35 * time.Hour),
				UpdatedAt:      time.Now().Add(-35 * time.Hour),
			},
			{
				MessageID:      uuid.NewString(),
				ConversationID: groupConversationID,
				SenderID:       user3Id,
				Content:        "Thanks for adding me! What's our timeline?",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-34 * time.Hour),
				UpdatedAt:      time.Now().Add(-34 * time.Hour),
			},
			{
				MessageID:      uuid.NewString(),
				ConversationID: groupConversationID,
				SenderID:       user2Id,
				Content:        "We should complete everything by next Friday.",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-33 * time.Hour),
				UpdatedAt:      time.Now().Add(-33 * time.Hour),
			},
			{
				MessageID:      uuid.NewString(),
				ConversationID: groupConversationID,
				SenderID:       user1Id,
				Content:        "Let's meet tomorrow to discuss details.",
				IsUnsent:       false,
				CreatedAt:      time.Now().Add(-30 * time.Hour),
				UpdatedAt:      time.Now().Add(-30 * time.Hour),
			},
		}

		for _, message := range groupMessages {
			if err := tx.Create(&message).Error; err != nil {
				return fmt.Errorf("failed to create group message: %w", err)
			}
			fmt.Println("Created message in group conversation:", message.MessageID)
		}

		return nil
	})
}