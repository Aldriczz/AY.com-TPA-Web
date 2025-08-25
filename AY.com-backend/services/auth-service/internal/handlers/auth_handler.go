package handlers

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/repository"
)

type AuthHandler struct {
	authRepo    *repository.AuthRepository
	jwtUtil     *utils.JWTUtil
	redisService *utils.RedisService
}

func NewAutHandler(authRepo *repository.AuthRepository, jwtUtil *utils.JWTUtil, redisService *utils.RedisService) *AuthHandler {
	return &AuthHandler{
		authRepo:    authRepo,
		jwtUtil:     jwtUtil,
		redisService: redisService,
	}
}

func (s *AuthHandler) Login(ctx context.Context, email, password string) utils.ResponseFormat {
    response := s.authRepo.Login(ctx, email, password)
    if !response.Success {
        return response
    }

    user, ok := response.Data.(models.User)
    if !ok {
        return utils.ResponseFormat{
            Success: false,
            Message: "Invalid user data format",
            Data:    nil,
        }
    }

    accessToken, refreshToken, err := s.jwtUtil.GenerateTokens(user)
    if err != nil {
        return utils.ResponseFormat{
            Success: false,
            Message: "Failed to generate tokens",
            Data:    nil,
        }
    }
	fmt.Printf("AUTH_HANDLER login for email: %s\n", email)
    return utils.ResponseFormat{
        Success: true,
        Message: "Successfully logged in",
        Data: models.TokenResponse{
            AccessToken:  accessToken,
            RefreshToken: refreshToken,
            TokenType:    "Bearer",
            ExpiresIn:    int64(time.Hour.Seconds()),
        },
    }
}

func (s *AuthHandler) RefreshToken(ctx context.Context, refreshToken string) (*models.TokenResponse, error) {
	claims, err := s.jwtUtil.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}
	
	user := models.User{
		ID:    claims.UserID,
		Email: claims.Email,
	}
	
	accessToken, newRefreshToken, err := s.jwtUtil.GenerateTokens(user)
	if err != nil {
		return nil, err
	}
	
	return &models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Hour.Seconds()), 
	}, nil
}

func (s *AuthHandler) ValidateToken(ctx context.Context, token string) (*utils.JWTClaims, error) {
	return s.jwtUtil.ValidateAccessToken(token)
}

func (s *AuthHandler) SendVerificationCode(ctx context.Context, email string) utils.ResponseFormat {
	fmt.Printf("Sending verification code to email: %s\n", email)
	
	rand.Seed(time.Now().UnixNano())
	code := strconv.Itoa(rand.Intn(900000) + 100000)
	
	fmt.Printf("Generated code: %s\n", code)
	
	redisKey := fmt.Sprintf("verification:%s", email)
	redisErr := s.redisService.Set(redisKey, code, 5*time.Minute)
	if redisErr != nil {
		fmt.Printf("Redis error: %v\n", redisErr)
		return utils.ResponseFormat{
			Success: false,
			Message: "Failed to store verification code",
		}
	}
	
	storedCode, err := s.redisService.Get(redisKey)
	if err != nil {
		fmt.Printf("Failed to verify code storage: %v\n", err)
	} else {
		fmt.Printf("Verified code in Redis: %s\n", storedCode)
	}
	s.publishEmail(
		"Verification",
		"system",
		utils.EmailVerification,
		fmt.Sprintf("Your verification code is: %s. This code will expire in 5 minutes.", code),
		email,
		email,
	)
	
	fmt.Printf("Verification code sent to email: %s\n", email)

	return utils.ResponseFormat{
		Success: true,
		Message: "Verification code sent to your email",
	}
}

func (s *AuthHandler) ValidateVerificationCode(ctx context.Context, email, code string) utils.ResponseFormat {
	storedCode, err := s.redisService.Get(fmt.Sprintf("verification:%s", email))
	if err != nil {
		return utils.ResponseFormat{
			Success: false,
			Message: "Verification code has expired or is invalid",
		}
	}

	if storedCode != code {
		return utils.ResponseFormat{
			Success: false,
			Message: "Invalid verification code",
		}
	}

	_ = s.redisService.Del(fmt.Sprintf("verification:%s", email))

	return utils.ResponseFormat{
		Success: true,
		Message: "Code verified successfully",
	}
}

func (s *AuthHandler) publishEmail(
	recipientID string,
	actorID string,
	eventType utils.EmailEventType,
	message string,
	recipientEmail string,
	recipientName string,
) {
	go func() {
		rabbitmqURI := os.Getenv("RABBITMQ_URI")
		if rabbitmqURI == "" {
			rabbitmqURI = "amqp://guest:guest@rabbitmq:5672/"
		}

		rabbit, err := utils.NewRabbitMQ(rabbitmqURI)
		if err != nil {
			fmt.Printf("Failed to connect to RabbitMQ: %v\n", err)
			return
		}
		defer rabbit.Close()

		err = rabbit.DeclareExchange(utils.EmailExchangeName, utils.EmailExchangeType, true)
		if err != nil {
			fmt.Printf("Failed to declare exchange: %v\n", err)
			return
		}

		event := utils.EmailEvent{
			EventType:      eventType,
			ActorID:        actorID,
			RecipientID:    recipientID,
			RecipientEmail: recipientEmail,
			RecipientName:  recipientName,
			Subject:        "AY.com - Verification Code",
			Content:        message,
			Data:           message,
			Timestamp:      time.Now(),
		}

		err = rabbit.PublishEmailEvent(utils.EmailExchangeName, event)
		if err != nil {
			fmt.Printf("Failed to publish email: %v\n", err)
		}
	}()
}
