package handlers

import (
	"context"
	"fmt"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/service"
)

func (s *AuthHandler) GoogleLogin(ctx context.Context, tokenID string, accessToken string) (*models.TokenResponse, error) {
	googleService := service.NewGoogleOAuthService()
	
	userInfo, err := googleService.ValidateGoogleToken(ctx, tokenID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate Google token: %w", err)
	}
	
	if accessToken != "" {
		profileInfo, err := googleService.GetUserProfileInfo(ctx, accessToken)
		if err == nil && profileInfo != nil {
			if profileInfo.Picture != "" {
				userInfo.Picture = profileInfo.Picture
			}
		}
	}
	
	response := s.authRepo.AuthenticateWithGoogle(ctx, *userInfo)
	if !response.Success {
		return nil, fmt.Errorf("authentication failed: %s", response.Message)
	}
	
	user, ok := response.Data.(models.User)
	if !ok {
		return nil, fmt.Errorf("invalid user data format")
	}
	
	accessToken, refreshToken, err := s.jwtUtil.GenerateTokens(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
		return &models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
	}, nil
}
