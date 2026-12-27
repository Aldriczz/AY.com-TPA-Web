package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (r *AuthRepository) AuthenticateWithGoogle(ctx context.Context, googleInfo models.GoogleUserInfo) utils.ResponseFormat {
	userResp, err := r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
		Email: googleInfo.Email,
	})

	var user models.User

	if err == nil {
		user = models.User{
			ID:              userResp.UserId,
			Name:            userResp.Name,
			Username:        userResp.Username,
			Email:           userResp.Email,
			Gender:          userResp.Gender,
			ProfilePictureURL: userResp.ProfilePictureUrl,
			BannerURL:       userResp.BannerUrl,
			IsPrivate:       userResp.IsPrivate,
			IsPremium:       userResp.IsPremium,
			IsAdmin:         userResp.IsAdmin,
			IsVerified:      userResp.IsVerified,
			IsBanned:        userResp.IsBanned,
			IsDeactivated:   userResp.IsDeactivated,
		}
		
		if userResp.DateOfBirth != nil {
			user.DateOfBirth = userResp.DateOfBirth.AsTime()
		}

		if user.IsBanned {
			return utils.ResponseFormat{
				Success: false,
				Message: "Your account has been banned",
				Data:    nil,
			}
		}

		
	} else if status.Code(err) != codes.NotFound {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user",
			Data:    nil,
		}
	} else {
		username := generateUsernameFromEmail(googleInfo.Email)

		birthDate := time.Now().AddDate(-18, 0, 0)

		randomPassword := generateRandomString(12)
		hashedPassword, err := utils.HashPassword(randomPassword)
		if err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to hash password",
				Data:    nil,
			}
		}

		createReq := &pb.CreateUserRequest{
			Name:            googleInfo.Name,
			Username:        username,
			Email:           googleInfo.Email,
			Password:        hashedPassword,
			ConfirmPassword: hashedPassword,
			Dob:             timestamppb.New(birthDate),
		}

		createResp, err := r.userClient.CreateUser(ctx, createReq)
		if err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "Failed to create user account: " + err.Error(),
				Data:    nil,
			}
		}

		if !createResp.Success {
			return utils.ResponseFormat{
				Success: false,
				Message: createResp.Message,
				Data:    nil,
			}
		}

		userResp, err := r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
			Email: googleInfo.Email,
		})

		if err != nil {
			return utils.ResponseFormat{
				Success: false,
				Message: "User created but failed to retrieve user details",
				Data:    nil,
			}
		}

		user = models.User{
			ID:              userResp.UserId,
			Name:            userResp.Name,
			Username:        userResp.Username,
			Email:           userResp.Email,
			Gender:          userResp.Gender,
			ProfilePictureURL: userResp.ProfilePictureUrl,
			BannerURL:       userResp.BannerUrl,
			IsPrivate:       userResp.IsPrivate,
			IsPremium:       userResp.IsPremium,
			IsAdmin:         userResp.IsAdmin,
			IsVerified:      true,
			IsBanned:        userResp.IsBanned,
			IsDeactivated:   userResp.IsDeactivated,
		}
		
		if userResp.DateOfBirth != nil {
			user.DateOfBirth = userResp.DateOfBirth.AsTime()
		}

	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully authenticated with Google",
		Data:    user,
	}
}
func (r *AuthRepository) RegisterWithGoogle(ctx context.Context, request models.GoogleSignupRequest) utils.ResponseFormat {
	userResp, err := r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
		Email: request.Email,
	})

	if err == nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "A user with this email already exists",
			Data:    nil,
		}
	}
	if status.Code(err) != codes.NotFound {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to get user",
			Data:    nil,
		}
	}

	username := request.Username
	if username == "" {
		username = generateUsernameFromEmail(request.Email)
	}

	birthDate := time.Now().AddDate(-18, 0, 0)

	randomPassword := generateRandomString(12)
	hashedPassword, err := utils.HashPassword(randomPassword)
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to hash password",
			Data:    nil,
		}
	}

	createReq := &pb.CreateUserRequest{
		Name:            request.Name,
		Username:        username,
		Email:           request.Email,
		Password:        hashedPassword,
		ConfirmPassword: hashedPassword,
		Gender: "male",
		Dob:             timestamppb.New(birthDate),
	}
	
	if request.ProfilePicURL != "" {
	}

	createResp, err := r.userClient.CreateUserByGoogleAccount(ctx, createReq)
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to create user account: " + err.Error(),
			Data:    nil,
		}
	}

	if !createResp.Success {
		return utils.ResponseFormat{
			Success: false,
			Message: createResp.Message,
			Data:    nil,
		}
	}

	userResp, err = r.userClient.GetUserByEmail(ctx, &pb.GetUserRequest{
		Email: request.Email,
	})

	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "User created but failed to retrieve user details",
			Data:    nil,
		}
	}

	user := models.User{
		ID:                userResp.UserId,
		Name:              userResp.Name,
		Username:          userResp.Username,
		Email:             userResp.Email,
		Gender:            userResp.Gender,
		ProfilePictureURL: userResp.ProfilePictureUrl,
		BannerURL:         userResp.BannerUrl,
		IsPrivate:         userResp.IsPrivate,
		IsPremium:         userResp.IsPremium,
		IsAdmin:           userResp.IsAdmin,
		IsBanned:          userResp.IsBanned,
		IsDeactivated:     userResp.IsDeactivated,
	}
	
	if userResp.DateOfBirth != nil {
		user.DateOfBirth = userResp.DateOfBirth.AsTime()
	}

	return utils.ResponseFormat{
		Success: true,
		Message: "Successfully registered with Google",
		Data:    user,
	}
}
func generateUsernameFromEmail(email string) string {
	username := email
	for i, c := range email {
		if c == '@' {
			username = email[:i]
			break
		}
	}
	
	suffix := generateRandomString(4)
	return username + "_" + suffix
}
func generateRandomString(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return strings.ToLower(hex.EncodeToString(bytes))
}
