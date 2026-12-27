package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	pb_community "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type fakeAuthClient struct {
	pb_auth.AuthServiceClient
}

func (fakeAuthClient) ValidateToken(_ context.Context, req *pb_auth.ValidateTokenRequest, _ ...grpc.CallOption) (*pb_auth.ValidateTokenResponse, error) {
	switch req.Token {
	case "admin-token":
		return &pb_auth.ValidateTokenResponse{Valid: true, UserId: "admin", IsAdmin: true}, nil
	case "user-token":
		return &pb_auth.ValidateTokenResponse{Valid: true, UserId: "alice"}, nil
	}
	return nil, errors.New("invalid token")
}

type fakeCommunityClient struct {
	pb_community.CommunityServiceClient
}

func (fakeCommunityClient) CheckMembershipStatus(_ context.Context, req *pb_community.CheckMembershipStatusRequest, _ ...grpc.CallOption) (*pb_community.CheckMembershipStatusResponse, error) {
	switch req.CommunityId {
	case "owned":
		return &pb_community.CheckMembershipStatusResponse{Status: "member", Role: "owner"}, nil
	case "moderated":
		return &pb_community.CheckMembershipStatusResponse{Status: "member", Role: "moderator"}, nil
	case "joined":
		return &pb_community.CheckMembershipStatusResponse{Status: "member", Role: "member"}, nil
	case "down":
		return nil, errors.New("community service unavailable")
	}
	return &pb_community.CheckMembershipStatusResponse{Status: "none"}, nil
}

func TestAccessControl(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }

	api := r.Group("/", NewAuthMiddleware(fakeAuthClient{}).Authenticate())
	api.GET("/any", ok)
	api.GET("/admin", RequireAdmin(), ok)
	api.GET("/user/:id", RequireSelf("id"), ok)
	api.GET("/community/:id", RequireCommunityModerator(fakeCommunityClient{}), ok)

	tests := []struct {
		name, path, auth string
		want             int
	}{
		{"missing header", "/any", "", http.StatusUnauthorized},
		{"wrong scheme", "/any", "Basic user-token", http.StatusUnauthorized},
		{"rejected token", "/any", "Bearer nope", http.StatusUnauthorized},
		{"valid token", "/any", "Bearer user-token", http.StatusOK},
		{"admin route as user", "/admin", "Bearer user-token", http.StatusForbidden},
		{"admin route as admin", "/admin", "Bearer admin-token", http.StatusOK},
		{"own resource", "/user/alice", "Bearer user-token", http.StatusOK},
		{"someone else's resource", "/user/bob", "Bearer user-token", http.StatusForbidden},
		{"community owner", "/community/owned", "Bearer user-token", http.StatusOK},
		{"community moderator", "/community/moderated", "Bearer user-token", http.StatusOK},
		{"plain member", "/community/joined", "Bearer user-token", http.StatusForbidden},
		{"non-member", "/community/other", "Bearer user-token", http.StatusForbidden},
		{"role lookup fails closed", "/community/down", "Bearer user-token", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.want {
				t.Fatalf("got %d, want %d", w.Code, tt.want)
			}
		})
	}
}
