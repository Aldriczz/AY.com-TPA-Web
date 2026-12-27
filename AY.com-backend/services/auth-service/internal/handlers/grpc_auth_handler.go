package handlers

import (
	"context"
	"fmt"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthGrpcHandler struct {
	pb.UnimplementedAuthServiceServer
	AuthHandler *AuthHandler
}

func NewAuthGrpcHandler(authHandler *AuthHandler) *AuthGrpcHandler {
	return &AuthGrpcHandler{
		AuthHandler: authHandler,
	}
}

func (h *AuthGrpcHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.TokenResponse, error) {
	response := h.AuthHandler.Login(ctx, req.Email, req.Password)
	if response.Success == false {
		if response.Message == repository.ErrUserNotFound.Error() || response.Message == repository.ErrInvalidPassword.Error() {
			return nil, status.Error(codes.Unauthenticated, response.Message)
		}
		return nil, status.Error(codes.Unavailable, response.Message)
	}
	fmt.Printf("GRPC_AUTH_HANDLER for login")
	return &pb.TokenResponse{
		AccessToken:  response.Data.(models.TokenResponse).AccessToken,
		RefreshToken: response.Data.(models.TokenResponse).RefreshToken,
		TokenType:    response.Data.(models.TokenResponse).TokenType,
		ExpiresIn:    response.Data.(models.TokenResponse).ExpiresIn,
	}, nil
}

func (h *AuthGrpcHandler) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.TokenResponse, error) {
	tokens, err := h.AuthHandler.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid refresh token")
	}
	
	return &pb.TokenResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    tokens.TokenType,
		ExpiresIn:    tokens.ExpiresIn,
	}, nil
}

func (h *AuthGrpcHandler) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	claims, err := h.AuthHandler.ValidateToken(ctx, req.Token)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid token")
	}
	
	return &pb.ValidateTokenResponse{
		Valid:  true,
		UserId: claims.UserID,
		Email:  claims.Email,
		Name: claims.Name ,
		Username: claims.Username,
		IsAdmin: claims.IsAdmin,
		ProfilePictureUrl: claims.ProfilePictureURL,
		BannerUrl: claims.BannerURL,
	}, nil
}

func (h *AuthGrpcHandler) SendVerificationCode(ctx context.Context, req *pb.SendVerificationCodeRequest) (*pb.SendVerificationCodeResponse, error) {
	response := h.AuthHandler.SendVerificationCode(ctx, req.Email)
	
	return &pb.SendVerificationCodeResponse{
		Success: response.Success,
		Message: response.Message,
	}, nil
}

func (h *AuthGrpcHandler) ValidateVerificationCode(ctx context.Context, req *pb.ValidateVerificationCodeRequest) (*pb.ValidateVerificationCodeResponse, error) {
	response := h.AuthHandler.ValidateVerificationCode(ctx, req.Email, req.Code)
	
	return &pb.ValidateVerificationCodeResponse{
		Success: response.Success,
		Message: response.Message,
	}, nil
}