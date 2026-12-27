package handlers

import (
	"context"
	"errors"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/testdb"
	"gitHub.com/Aldriczz/AY.com-backend/services/message-service/internal/repository"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type noUsers struct{ pb_user.UserServiceClient }

func (noUsers) GetUsersByIds(context.Context, *pb_user.GetUsersByIdsRequest, ...grpc.CallOption) (*pb_user.GetUsersByIdsResponse, error) {
	return nil, errors.New("not available")
}

func TestOnlyParticipantsReadMessages(t *testing.T) {
	db := testdb.Open(t)
	if err := db.AutoMigrate(&models.ConversationParticipant{}, &models.Message{}, &models.MessageMedia{}); err != nil {
		t.Fatal(err)
	}
	conversation := uuid.NewString()
	if err := db.Create(&models.ConversationParticipant{ParticipantID: uuid.NewString(), ConversationID: conversation, UserID: "member"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.Message{MessageID: uuid.NewString(), ConversationID: conversation, SenderID: "member", Content: "hello"}).Error; err != nil {
		t.Fatal(err)
	}

	h := NewMessageGrpcHandler(&MessageHandler{MessageRepo: repository.NewMessageRepository(db), userClient: noUsers{}})

	resp, err := h.GetMessages(context.Background(), &pb_message.GetMessagesRequest{ConversationId: conversation, UserId: "outsider"})
	if err == nil {
		t.Errorf("a non-participant read %v", resp.Messages)
	}
	resp, err = h.GetMessages(context.Background(), &pb_message.GetMessagesRequest{ConversationId: conversation, UserId: "member"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Messages) != 1 || resp.Messages[0].Content != "hello" {
		t.Errorf("a participant got %v", resp.Messages)
	}
}
