package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	client pb_auth.AuthServiceClient
	logger           utils.Logger
	limiter          *RateLimiter
}

func NewAuthServiceClient(addr string) (pb_auth.AuthServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_auth.NewAuthServiceClient(conn), func() {
		conn.Close()
	}
}

func NewAuthHandler(client pb_auth.AuthServiceClient, logger utils.Logger, limiter *RateLimiter) *AuthHandler {
	return &AuthHandler{client, logger, limiter}
}

// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login credentials"
// @Success 200 {object} utils.ResponseFormat{data=models.TokenResponse}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} utils.ResponseFormat
// @Failure 429 {object} utils.ResponseFormat
// @Failure 503 {object} utils.ResponseFormat
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !h.limiter.allow(c, loginLimit, req.Email) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.Login(ctx, &pb_auth.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if status.Code(err) == codes.Unauthenticated {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{Message: "Wrong email or password."})
		return
	}
	if err != nil {
		h.logger.Error("Failed to log in", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, utils.ResponseFormat{Message: "Signing in is temporarily unavailable. Please try again later."})
		return
	}

	h.limiter.succeeded(loginLimit, req.Email)
	h.logger.Info("User logged in successfully")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully logged in",
		Data: models.TokenResponse{
			AccessToken:  resp.AccessToken,
			RefreshToken: resp.RefreshToken,
			TokenType:    resp.TokenType,
			ExpiresIn:    resp.ExpiresIn,
		},
	})
}

// @Summary Validate JWT token
// @Description Validate the provided JWT token and return user information if valid
// @Tags auth
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=pb_auth.ValidateTokenResponse}
// @Failure 401 {object} gin.H
// @Router /auth/verifyToken [get]
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing or invalid"})
		return
	}
	token := parts[1]

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.ValidateToken(ctx, &pb_auth.ValidateTokenRequest{Token: token})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Token is valid",
		Data:    resp,
	})
}

// @Summary Send verification code
// @Description Send a verification code to the user's email
// @Tags auth
// @Accept json
// @Produce json
// @Param data body map[string]string true "Email data"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /auth/send-verification-code [post]
func (h *AuthHandler) SendVerificationCode(c *gin.Context) {
	var request struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	response, err := h.client.SendVerificationCode(ctx, &pb_auth.SendVerificationCodeRequest{
		Email: request.Email,
	})

	if err != nil {
		h.logger.Error("Failed to send verification code", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to send verification code: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: response.Success,
		Message: response.Message,
	})
}

// @Summary Validate verification code
// @Description Validate a verification code sent to the user's email
// @Tags auth
// @Accept json
// @Produce json
// @Param data body map[string]string true "Verification data"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 429 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Failure 503 {object} utils.ResponseFormat
// @Router /auth/validate-verification-code [post]
func (h *AuthHandler) ValidateVerificationCode(c *gin.Context) {
	var request struct {
		Email string `json:"email" binding:"required,email"`
		Code  string `json:"code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if !h.limiter.allow(c, codeLimit, request.Email) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	response, err := h.client.ValidateVerificationCode(ctx, &pb_auth.ValidateVerificationCodeRequest{
		Email: request.Email,
		Code:  request.Code,
	})

	if err != nil {
		h.logger.Error("Failed to validate verification code", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to validate verification code: " + err.Error(),
		})
		return
	}

	if response.Success {
		h.limiter.succeeded(codeLimit, request.Email)
	}
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: response.Success,
		Message: response.Message,
	})
}


// @Summary Google OAuth Login
// @Description Authenticate user with Google OAuth and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.GoogleOAuthRequest true "Google OAuth credentials"
// @Success 200 {object} utils.ResponseFormat{data=models.TokenResponse}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/google [post]
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req models.GoogleOAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TokenID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token_id is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	resp, err := h.client.GoogleLogin(ctx, &pb_auth.GoogleLoginRequest{
		TokenId:     req.TokenID,
		AccessToken: req.AccessToken,
	})
	
	if err != nil {
		h.logger.Error("Failed to login with Google", zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.logger.Info("User logged in successfully with Google OAuth")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully logged in with Google",
		Data: models.TokenResponse{
			AccessToken:  resp.AccessToken,
			RefreshToken: resp.RefreshToken,
			TokenType:    resp.TokenType,
			ExpiresIn:    resp.ExpiresIn,
		},
	})
}



// @Summary Google OAuth Signup
// @Description Register user with Google OAuth and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body models.GoogleOAuthRequest true "Google OAuth credentials"
// @Success 200 {object} utils.ResponseFormat{data=models.TokenResponse}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/google/signup [post]
func (h *AuthHandler) GoogleSignup(c *gin.Context) {
	var req models.GoogleOAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind JSON", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TokenID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token_id is required"})
		return
	}

	username := c.Query("username")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GoogleSignup(ctx, &pb_auth.GoogleSignupRequest{
		TokenId:     req.TokenID,
		AccessToken: req.AccessToken,
		Username:    username,
	})
	if err != nil {
		h.logger.Error("Failed to register with Google", zap.Error(err))
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.logger.Info("User registered successfully with Google OAuth")
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Successfully registered with Google",
		Data: models.TokenResponse{
			AccessToken:  resp.AccessToken,
			RefreshToken: resp.RefreshToken,
			TokenType:    resp.TokenType,
			ExpiresIn:    resp.ExpiresIn,
		},
	})
}
