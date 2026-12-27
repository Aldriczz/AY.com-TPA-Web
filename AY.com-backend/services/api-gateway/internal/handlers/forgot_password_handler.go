package handlers

import (
	"context"
	"net/http"
	"time"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ForgotPasswordHandler struct {
	client pb.UserServiceClient
	logger utils.Logger
	limiter *RateLimiter
}

func NewForgotPasswordHandler(client pb.UserServiceClient, logger utils.Logger, limiter *RateLimiter) *ForgotPasswordHandler {
	return &ForgotPasswordHandler{
		client: client,
		logger: logger,
		limiter: limiter,
	}
}

// GetSecurityQuestion retrieves a security question for a user by email
// @Summary Get security question by email
// @Description Get the security question for a user to validate their identity
// @Tags auth
// @Accept json
// @Produce json
// @Param data body map[string]string true "Email data"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 404 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /auth/forgot-password/get-question [post]
func (h *ForgotPasswordHandler) GetSecurityQuestion(c *gin.Context) {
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

	response, err := h.client.GetSecurityQuestion(ctx, &pb.GetSecurityQuestionRequest{
		Email: request.Email,
	})

	if err != nil {
		h.logger.Error("Failed to get security question", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to retrieve security question: " + err.Error(),
		})
		return
	}

	if !response.Success {
		c.JSON(http.StatusNotFound, utils.ResponseFormat{
			Success: false,
			Message: response.Message,
		})
		return
	}
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: response.Message,
		Data: map[string]interface{}{
			"security_question": response.SecurityQuestion,
			"user_id": response.UserId,
			"email": response.Email,
		},
	})
}

// ValidateSecurityAnswer validates the answer to a security question
// @Summary Validate security answer
// @Description Validate the answer to a security question for password reset
// @Tags auth
// @Accept json
// @Produce json
// @Param data body map[string]string true "Security answer data"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 404 {object} utils.ResponseFormat
// @Failure 429 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Failure 503 {object} utils.ResponseFormat
// @Router /auth/forgot-password/validate-answer [post]
func (h *ForgotPasswordHandler) ValidateSecurityAnswer(c *gin.Context) {
	var request struct {
		UserID string `json:"user_id" binding:"required"`
		Answer string `json:"answer" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if !h.limiter.allow(c, answerLimit, request.UserID) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	response, err := h.client.ValidateSecurityAnswer(ctx, &pb.ValidateSecurityAnswerRequest{
		UserId: request.UserID,
		Answer: request.Answer,
	})

	if err != nil {
		h.logger.Error("Failed to validate security answer", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to validate security answer: " + err.Error(),
		})
		return
	}

	if !response.Success {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: response.Message,
		})
		return
	}

	h.limiter.succeeded(answerLimit, request.UserID)
	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Security answer validated successfully",
	})
}

// ResetPassword resets a user's password after validating security answer
// @Summary Reset password
// @Description Reset a user's password after validating their identity
// @Tags auth
// @Accept json
// @Produce json
// @Param data body map[string]string true "Password reset data"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 429 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Failure 503 {object} utils.ResponseFormat
// @Router /auth/forgot-password/reset-password [post]
func (h *ForgotPasswordHandler) ResetPassword(c *gin.Context) {
	var request struct {
		UserID          string `json:"user_id" binding:"required"`
		Answer          string `json:"answer" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
		ConfirmPassword string `json:"confirm_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if !h.limiter.allow(c, answerLimit, request.UserID) {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// This endpoint is public, so the answer is the only proof of identity it gets.
	answer, err := h.client.ValidateSecurityAnswer(ctx, &pb.ValidateSecurityAnswerRequest{
		UserId: request.UserID,
		Answer: request.Answer,
	})
	if err != nil || !answer.Success {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Incorrect security answer",
		})
		return
	}
	h.limiter.succeeded(answerLimit, request.UserID)

	response, err := h.client.ResetPassword(ctx, &pb.ResetPasswordRequest{
		UserId:          request.UserID,
		NewPassword:     request.NewPassword,
		ConfirmPassword: request.ConfirmPassword,
	})

	if err != nil {
		h.logger.Error("Failed to reset password", zap.Error(err))
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: "Failed to reset password: " + err.Error(),
		})
		return
	}

	if !response.Success {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: response.Message,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Password reset successfully",
	})
}
