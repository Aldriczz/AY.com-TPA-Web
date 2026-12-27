package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb_thread "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
)

// actor records the user id each RPC was issued on behalf of.
type fakeUserClient struct {
	pb_user.UserServiceClient
	actor string
}

func (f *fakeUserClient) FollowUser(_ context.Context, r *pb_user.FollowUserRequest, _ ...grpc.CallOption) (*pb_user.FollowResponse, error) {
	f.actor = r.FollowerId
	return &pb_user.FollowResponse{Success: true}, nil
}

func (f *fakeUserClient) BlockUser(_ context.Context, r *pb_user.BlockUserRequest, _ ...grpc.CallOption) (*pb_user.BlockedUserResponse, error) {
	f.actor = r.BlockerUserId
	return &pb_user.BlockedUserResponse{}, nil
}

func (f *fakeUserClient) UnblockUser(_ context.Context, r *pb_user.UnblockUserRequest, _ ...grpc.CallOption) (*pb_user.UnblockedUserResponse, error) {
	f.actor = r.BlockerUserId
	return &pb_user.UnblockedUserResponse{}, nil
}

func (f *fakeUserClient) ReportUser(_ context.Context, r *pb_user.ReportUserRequest, _ ...grpc.CallOption) (*pb_user.ReportUserResponse, error) {
	f.actor = r.ReporterId
	return &pb_user.ReportUserResponse{}, nil
}

func (f *fakeUserClient) BanUser(_ context.Context, r *pb_user.BanUserRequest, _ ...grpc.CallOption) (*pb_user.BanUserResponse, error) {
	f.actor = r.RequesterId
	return &pb_user.BanUserResponse{}, nil
}

func (f *fakeUserClient) UnbanUser(_ context.Context, r *pb_user.UnbanUserRequest, _ ...grpc.CallOption) (*pb_user.UnbanUserResponse, error) {
	f.actor = r.RequesterId
	return &pb_user.UnbanUserResponse{}, nil
}

type fakeThreadClient struct {
	pb_thread.ThreadServiceClient
	actor   string
	deleted bool
}

func (f *fakeThreadClient) LikeThread(_ context.Context, r *pb_thread.LikeThreadRequest, _ ...grpc.CallOption) (*pb_thread.LikeResponse, error) {
	f.actor = r.UserId
	return &pb_thread.LikeResponse{Success: true}, nil
}

func (f *fakeThreadClient) RetweetThread(_ context.Context, r *pb_thread.RetweetThreadRequest, _ ...grpc.CallOption) (*pb_thread.RetweetResponse, error) {
	f.actor = r.UserId
	return &pb_thread.RetweetResponse{Success: true}, nil
}

func (f *fakeThreadClient) BookmarkThread(_ context.Context, r *pb_thread.BookmarkThreadRequest, _ ...grpc.CallOption) (*pb_thread.BookmarkResponse, error) {
	f.actor = r.UserId
	return &pb_thread.BookmarkResponse{Success: true}, nil
}

func (f *fakeThreadClient) DeleteThread(_ context.Context, r *pb_thread.DeleteThreadRequest, _ ...grpc.CallOption) (*pb_thread.DeleteThreadResponse, error) {
	f.actor = r.UserId
	return &pb_thread.DeleteThreadResponse{Success: f.deleted}, nil
}

func serve(handler gin.HandlerFunc, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/", func(c *gin.Context) { c.Set("userId", "alice") }, handler)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestActorComesFromTokenNotBody(t *testing.T) {
	logger := utils.New(false, zapcore.ErrorLevel)
	users := &fakeUserClient{}
	threads := &fakeThreadClient{deleted: true}
	uh := NewUserHandler(users, logger)
	th := NewThreadHandler(threads, logger)

	tests := []struct {
		name    string
		handler gin.HandlerFunc
		body    string
		actor   *string
	}{
		{"follow", uh.FollowUser, `{"followerId":"mallory","followingId":"bob"}`, &users.actor},
		{"block", uh.BlockUser, `{"user_id":"mallory","blocked_user_id":"bob"}`, &users.actor},
		{"unblock", uh.UnblockUser, `{"user_id":"mallory","blocked_user_id":"bob"}`, &users.actor},
		{"report", uh.ReportUser, `{"reporter_id":"mallory","reported_user_id":"bob","reason":"spam"}`, &users.actor},
		{"ban", uh.BanUser, `{"requester_id":"mallory","user_id":"bob"}`, &users.actor},
		{"unban", uh.UnbanUser, `{"requester_id":"mallory","user_id":"bob"}`, &users.actor},
		{"like", th.LikeThread, `{"user_id":"mallory","thread_id":"t1"}`, &threads.actor},
		{"retweet", th.RetweetThread, `{"user_id":"mallory","thread_id":"t1"}`, &threads.actor},
		{"bookmark", th.BookmarkThread, `{"user_id":"mallory","thread_id":"t1"}`, &threads.actor},
		{"delete thread", th.DeleteThread, `{"user_id":"mallory","thread_id":"t1"}`, &threads.actor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			*tt.actor = ""
			if w := serve(tt.handler, tt.body); w.Code != http.StatusOK {
				t.Fatalf("status %d: %s", w.Code, w.Body)
			}
			if *tt.actor != "alice" {
				t.Fatalf("RPC issued as %q, want the authenticated user", *tt.actor)
			}
		})
	}
}

func TestDeleteThreadNotOwnedReturns404(t *testing.T) {
	th := NewThreadHandler(&fakeThreadClient{deleted: false}, utils.New(false, zapcore.ErrorLevel))
	if w := serve(th.DeleteThread, `{"thread_id":"t1"}`); w.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", w.Code)
	}
}
