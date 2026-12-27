package handlers

import (
	"context"
	"errors"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"gitHub.com/Aldriczz/AY.com-backend/common/testdb"
	"gitHub.com/Aldriczz/AY.com-backend/services/community-service/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// decide returns the status of each decision, in the order approve and reject community, approve and reject join request.
func decide(db *gorm.DB, id string) [4]codes.Code {
	h := &CommunityHandler{repo: repository.NewCommunityRepository(db)}
	ctx := context.Background()
	_, approve := h.ApproveCommunityRequest(ctx, &pb.ApproveCommunityRequestRequest{CommunityId: id})
	_, reject := h.RejectCommunityRequest(ctx, &pb.RejectCommunityRequestRequest{CommunityId: id})
	_, approveJoin := h.ApproveJoinRequest(ctx, &pb.ApproveJoinRequestRequest{RequestId: id, RequesterId: "owner"})
	_, rejectJoin := h.RejectJoinRequest(ctx, &pb.RejectJoinRequestRequest{RequestId: id, RequesterId: "owner"})
	return [4]codes.Code{status.Code(approve), status.Code(reject), status.Code(approveJoin), status.Code(rejectJoin)}
}

func TestADecisionDuringAnOutageFails(t *testing.T) {
	// Nobody can be shown to moderate the community, so join requests are refused before the lookup.
	want := [4]codes.Code{codes.Internal, codes.Internal, codes.PermissionDenied, codes.PermissionDenied}
	if got := decide(testdb.Unreachable(t), "k1"); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDecisionsReportWhatHappened(t *testing.T) {
	db := testdb.Open(t)
	if err := db.AutoMigrate(&models.CommunityCategory{}, &models.Community{}, &models.CommunityMember{}, &models.JoinRequest{}); err != nil {
		t.Fatal(err)
	}
	for _, row := range []any{
		&models.CommunityCategory{CommunityCategoryID: "film", Name: "Film"},
		&models.Community{ID: "k1", Name: "Film club", Status: "pending", CategoryID: "film"},
		&models.CommunityMember{ComunityMemberID: "m1", CommunityID: "k1", UserID: "owner", Role: "owner"},
		&models.JoinRequest{JoinRequestID: "k1", CommunityID: "k1", UserID: "applicant", Status: "pending"},
	} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}

	if got, want := decide(db, "k1"), [4]codes.Code{}; got != want {
		t.Errorf("existing: got %v, want %v", got, want)
	}
	// A stranger gets the same refusal for an unknown join request as for somebody else's.
	if got, want := decide(db, "unknown"), [4]codes.Code{codes.NotFound, codes.NotFound, codes.PermissionDenied, codes.PermissionDenied}; got != want {
		t.Errorf("unknown: got %v, want %v", got, want)
	}

	fail := func(tx *gorm.DB) { tx.AddError(errors.New("disk is full")) }
	db.Callback().Create().Before("gorm:create").Register("test:fail", fail)
	db.Callback().Update().Before("gorm:update").Register("test:fail", fail)
	if got, want := decide(db, "k1"), [4]codes.Code{codes.Internal, codes.Internal, codes.Internal, codes.Internal}; got != want {
		t.Errorf("failed write: got %v, want %v", got, want)
	}
}
