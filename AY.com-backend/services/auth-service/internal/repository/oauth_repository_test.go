package repository

import (
	"context"
	"testing"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeUsers struct {
	pb.UserServiceClient
	lookup  error
	created int
}

func (f *fakeUsers) GetUserByEmail(context.Context, *pb.GetUserRequest, ...grpc.CallOption) (*pb.User, error) {
	if f.lookup != nil && f.created == 0 {
		return nil, f.lookup
	}
	return &pb.User{UserId: "u1"}, nil
}

func (f *fakeUsers) CreateUser(context.Context, *pb.CreateUserRequest, ...grpc.CallOption) (*pb.CreateUserResponse, error) {
	f.created++
	return &pb.CreateUserResponse{Success: true}, nil
}

func (f *fakeUsers) CreateUserByGoogleAccount(context.Context, *pb.CreateUserRequest, ...grpc.CallOption) (*pb.CreateUserResponse, error) {
	f.created++
	return &pb.CreateUserResponse{Success: true}, nil
}

// A lookup that failed says nothing about whether the account exists.
func TestGoogleCreatesAnAccountOnlyWhenNoneExists(t *testing.T) {
	for _, tt := range []struct {
		code    codes.Code
		created int
	}{{codes.NotFound, 1}, {codes.Unavailable, 0}} {
		for name, call := range map[string]func(*AuthRepository) bool{
			"sign in": func(r *AuthRepository) bool {
				return r.AuthenticateWithGoogle(context.Background(), models.GoogleUserInfo{Email: "a@example.com"}).Success
			},
			"sign up": func(r *AuthRepository) bool {
				return r.RegisterWithGoogle(context.Background(), models.GoogleSignupRequest{Email: "a@example.com"}).Success
			},
		} {
			users := &fakeUsers{lookup: status.Error(tt.code, "lookup failed")}
			if ok := call(&AuthRepository{userClient: users}); ok != (tt.created == 1) || users.created != tt.created {
				t.Errorf("%s after %s: success %t, %d accounts created, want %d", name, tt.code, ok, users.created, tt.created)
			}
		}
	}
}
