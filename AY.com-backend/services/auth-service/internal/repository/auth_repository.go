package repository

import (
	"context"
	"errors"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrInvalidPassword  = errors.New("invalid password")
	ErrUserAlreadyExists = errors.New("user already exists")
)

type AuthRepository struct {
	userClient pb.UserServiceClient
}

func NewAuthRepository(conn *grpc.ClientConn) *AuthRepository {
	return &AuthRepository{
		userClient: pb.NewUserServiceClient(conn),
	}
}

func (r *AuthRepository) Login(ctx context.Context, email, password string) utils.ResponseFormat {
	userResp, err := r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
		Email: email,
	})
	
	if status.Code(err) == codes.NotFound {
		return utils.ResponseFormat{Message: ErrUserNotFound.Error()}
	}
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user",
			Data:    nil,
		}
	}
	
	if !utils.CheckPasswordHash(password, userResp.Password) {
		return utils.ResponseFormat{
			Success: false,
			Message: ErrInvalidPassword.Error(),
			Data:    nil,
		}
	}
	
	user := models.User{
		ID:    userResp.UserId,
		Name:  userResp.Name,
		Username: userResp.Username,
		Email: userResp.Email,
		ProfilePictureURL: userResp.ProfilePictureUrl,
		BannerURL: userResp.BannerUrl,
		IsAdmin: userResp.IsAdmin,
	}
	return utils.ResponseFormat{
			Success: true,
			Message: "Successfully logged in",
			Data:    user,
		}
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*pb.User, error) {
	userResp, err := r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
		Email: email,
	})
	if err != nil {
		return nil, err
	}
	return userResp, nil
}