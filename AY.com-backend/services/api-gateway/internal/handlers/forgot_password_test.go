package handlers

import (
	"context"
	"net/http"
	"testing"

	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
)

type fakeResetClient struct {
	pb_user.UserServiceClient
	reset bool
}

func (f *fakeResetClient) ValidateSecurityAnswer(_ context.Context, r *pb_user.ValidateSecurityAnswerRequest, _ ...grpc.CallOption) (*pb_user.ValidateSecurityAnswerResponse, error) {
	return &pb_user.ValidateSecurityAnswerResponse{Success: r.UserId == "alice" && r.Answer == "rex"}, nil
}

func (f *fakeResetClient) ResetPassword(context.Context, *pb_user.ResetPasswordRequest, ...grpc.CallOption) (*pb_user.ResetPasswordResponse, error) {
	f.reset = true
	return &pb_user.ResetPasswordResponse{Success: true}, nil
}

func TestResetPasswordRequiresSecurityAnswer(t *testing.T) {
	for answer, want := range map[string]int{"": http.StatusBadRequest, "wrong": http.StatusBadRequest, "rex": http.StatusOK} {
		client := &fakeResetClient{}
		logger := utils.New(false, zapcore.ErrorLevel)
		h := NewForgotPasswordHandler(client, logger, &RateLimiter{counter: &memoryCounter{counts: map[string]int64{}}, logger: logger})
		w := serve(h.ResetPassword, `{"user_id":"alice","answer":"`+answer+`","new_password":"x","confirm_password":"x"}`)
		if w.Code != want || client.reset != (want == http.StatusOK) {
			t.Errorf("answer %q: status %d, password reset %v", answer, w.Code, client.reset)
		}
	}
}
