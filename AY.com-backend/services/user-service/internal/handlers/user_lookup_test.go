package handlers

import (
	"context"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/testdb"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

func lookupCodes(db *gorm.DB) (byEmail, byId codes.Code) {
	h := &UserGrpcHandler{UserHandler: &UserHandler{UserRepo: &repository.UserRepository{DB: db}}}
	req := &pb.GetUserRequest{Email: "nobody@example.com", UserId: "nobody"}
	_, emailErr := h.GetUserByEmail(context.Background(), req)
	_, idErr := h.GetUserById(context.Background(), req)
	return status.Code(emailErr), status.Code(idErr)
}

// Login reports a wrong password for NotFound, so an outage must not look like one.
func TestADatabaseOutageIsNotAMissingUser(t *testing.T) {
	if byEmail, byId := lookupCodes(testdb.Unreachable(t)); byEmail != codes.Unavailable || byId != codes.Unavailable {
		t.Errorf("by email %s, by id %s, want Unavailable", byEmail, byId)
	}
}

func TestAMissingUserIsNotFound(t *testing.T) {
	db := testdb.Open(t)
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}
	if byEmail, byId := lookupCodes(db); byEmail != codes.NotFound || byId != codes.NotFound {
		t.Errorf("by email %s, by id %s, want NotFound", byEmail, byId)
	}
}
