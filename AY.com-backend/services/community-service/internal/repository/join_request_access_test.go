package repository

import (
	"context"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gitHub.com/Aldriczz/AY.com-backend/common/testdb"
	"github.com/google/uuid"
)

func TestCanModerateJoinRequest(t *testing.T) {
	db := testdb.Open(t)
	if err := db.AutoMigrate(&models.CommunityMember{}, &models.JoinRequest{}); err != nil {
		t.Fatal(err)
	}
	repo := &CommunityRepository{DB: db}

	const community, other, request = "c1", "c2", "r1"
	members := []models.CommunityMember{
		{CommunityID: community, UserID: "owner", Role: "owner"},
		{CommunityID: community, UserID: "moderator", Role: "moderator"},
		{CommunityID: community, UserID: "member", Role: "member"},
		{CommunityID: other, UserID: "other-owner", Role: "owner"},
	}
	for i := range members {
		members[i].ComunityMemberID = uuid.NewString()
	}
	if err := db.Create(&members).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.JoinRequest{JoinRequestID: request, CommunityID: community, UserID: "applicant", Status: "pending"}).Error; err != nil {
		t.Fatal(err)
	}

	for user, want := range map[string]bool{
		"owner": true, "moderator": true, "member": false, "other-owner": false, "applicant": false, "": false,
	} {
		if got := repo.CanModerateJoinRequest(context.Background(), request, user); got != want {
			t.Errorf("%q: got %v, want %v", user, got, want)
		}
	}
	if repo.CanModerateJoinRequest(context.Background(), "unknown", "owner") {
		t.Error("an unknown request was accepted")
	}
}
