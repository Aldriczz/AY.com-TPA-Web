package database

import (
	"context"
	"fmt"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	tables := []interface{}{
		&models.MessageMedia{},
		&models.Message{},
		&models.ConversationParticipant{},
		&models.Conversation{},
	}

	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			fmt.Printf("Warning: Failed to drop table: %v\n", err)
		}
	}

	migrationOrder := []struct {
		model interface{}
		name  string
	}{
		{&models.Conversation{}, "Conversation"},
		{&models.ConversationParticipant{}, "ConversationParticipant"},
		{&models.Message{}, "Message"},
		{&models.MessageMedia{}, "MessageMedia"},
	}

	for _, t := range migrationOrder {
		if err := db.AutoMigrate(t.model); err != nil {
			return fmt.Errorf("failed to migrate %s table: %w", t.name, err)
		}
		fmt.Printf("Created %s table\n", t.name)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		constraints := []struct {
			name  string
			query string
		}{
			{
				name: "fk_conversation_participants_conversation",
				query: `ALTER TABLE conversation_participants
					   ADD CONSTRAINT fk_conversation_participants_conversation
					   FOREIGN KEY (conversation_id) REFERENCES conversations(conversation_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_messages_conversation",
				query: `ALTER TABLE messages
					   ADD CONSTRAINT fk_messages_conversation
					   FOREIGN KEY (conversation_id) REFERENCES conversations(conversation_id) ON DELETE CASCADE`,
			},
			{
				name: "fk_message_media_message",
				query: `ALTER TABLE message_media
					   ADD CONSTRAINT fk_message_media_message
					   FOREIGN KEY (message_id) REFERENCES messages(message_id) ON DELETE CASCADE`,
			},
			{
				name: "uq_conversation_participants_user_conversation",
				query: `ALTER TABLE conversation_participants
					   ADD CONSTRAINT uq_conversation_participants_user_conversation
					   UNIQUE (user_id, conversation_id)`,
			},
		}

		for _, constraint := range constraints {
			var count int64
			tx.Raw("SELECT COUNT(*) FROM information_schema.table_constraints WHERE constraint_name = ? AND table_schema = current_schema()", constraint.name).Count(&count)

			if count == 0 {
				if err := tx.Exec(constraint.query).Error; err != nil {
					return fmt.Errorf("failed to create constraint %s: %w", constraint.name, err)
				}
				fmt.Printf("Created constraint: %s\n", constraint.name)
			} else {
				fmt.Printf("Constraint %s already exists\n", constraint.name)
			}
		}

		return nil
	})
}