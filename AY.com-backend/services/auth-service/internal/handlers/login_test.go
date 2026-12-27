package handlers

import (
	"context"
	"net"
	"testing"

	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type fakeUserServer struct {
	pb_user.UnimplementedUserServiceServer
	user *pb_user.User
	err  error
}

func (f *fakeUserServer) GetUserByEmail(context.Context, *pb_user.GetUserRequest) (*pb_user.User, error) {
	return f.user, f.err
}

// The gateway tells the user "Wrong email or password" for Unauthenticated only.
func TestFailedLoginTellsAnOutageFromAWrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		users *fakeUserServer
		want  codes.Code
	}{
		"wrong password":       {&fakeUserServer{user: &pb_user.User{Password: string(hash)}}, codes.Unauthenticated},
		"unknown email":        {&fakeUserServer{err: status.Error(codes.NotFound, "User not found")}, codes.Unauthenticated},
		"user service is down": {&fakeUserServer{err: status.Error(codes.Unavailable, "connection refused")}, codes.Unavailable},
	} {
		t.Run(name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			server := grpc.NewServer()
			pb_user.RegisterUserServiceServer(server, tt.users)
			go server.Serve(listener)
			t.Cleanup(server.Stop)
			conn, err := grpc.NewClient(listener.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { conn.Close() })

			h := NewAuthGrpcHandler(NewAutHandler(repository.NewAuthRepository(conn), nil, nil))
			_, err = h.Login(context.Background(), &pb_auth.LoginRequest{Email: "alice@example.com", Password: "wrong"})
			if got := status.Code(err); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
