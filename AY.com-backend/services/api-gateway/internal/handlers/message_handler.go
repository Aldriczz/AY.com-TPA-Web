package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MessageHandler struct {
	client     pb_message.MessageServiceClient
	spamClient *SpamDetectionClient
}

func NewMessageServiceClient(addr string) (pb_message.MessageServiceClient, func()) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}

	return pb_message.NewMessageServiceClient(conn), func() {
		conn.Close()
	}
}

func NewMessageHandler(client pb_message.MessageServiceClient, spamClient *SpamDetectionClient) *MessageHandler {
	return &MessageHandler{client, spamClient}
}

func (h *MessageHandler) GetUserIdFromContext(c *gin.Context) string {
	userId, exists := c.Get("userId")
	if !exists {
		return ""
	}
	return userId.(string)
}

// requireParticipant answers 403 unless the caller belongs to the conversation.
func (h *MessageHandler) requireParticipant(ctx context.Context, c *gin.Context, conversationId string) bool {
	_, err := h.client.GetConversationById(ctx, &pb_message.GetConversationRequest{
		ConversationId: conversationId,
		RequesterId:    h.GetUserIdFromContext(c),
	})
	if err != nil {
		c.JSON(http.StatusForbidden, utils.ResponseFormat{
			Success: false,
			Message: "You are not a participant in this conversation",
			Data:    nil,
		})
		return false
	}
	return true
}

// @Summary Create a new conversation
// @Description Create a new conversation or chat between users
// @Tags message
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_message.CreateConversationRequest true "Conversation details"
// @Success 201 {object} utils.ResponseFormat{data=pb_message.Conversation}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation [post]
func (h *MessageHandler) CreateConversation(c *gin.Context) {
	var req pb_message.CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	currentUserId := h.GetUserIdFromContext(c)
	if currentUserId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	if !req.IsGroup && len(req.ParticipantIds) > 1 {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Direct conversations can only have 2 participants",
			Data:    nil,
		})
		return
	}

	hasCurrentUser := false
	for _, id := range req.ParticipantIds {
		if id == currentUserId {
			hasCurrentUser = true
			break
		}
	}

	if !hasCurrentUser {
		req.ParticipantIds = append(req.ParticipantIds, currentUserId)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.CreateConversation(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Conversation created successfully",
		Data:    resp,
	})
}

// @Summary Add participant to conversation
// @Description Add a new participant to an existing conversation
// @Tags message
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_message.AddParticipantRequest true "Add participant request"
// @Success 200 {object} utils.ResponseFormat{data=pb_message.Conversation}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation/participant/add [post]
func (h *MessageHandler) AddParticipantToConversation(c *gin.Context) {
	var req pb_message.AddParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if !h.requireParticipant(ctx, c, req.ConversationId) {
		return
	}

	resp, err := h.client.AddParticipantToConversation(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Participant added successfully",
		Data:    resp,
	})
}

// @Summary Remove participant from conversation
// @Description Remove a participant from an existing conversation
// @Tags message
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_message.RemoveParticipantRequest true "Remove participant request"
// @Success 200 {object} utils.ResponseFormat{data=pb_message.Conversation}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation/participant/remove [post]
func (h *MessageHandler) RemoveParticipantFromConversation(c *gin.Context) {
	var req pb_message.RemoveParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if !h.requireParticipant(ctx, c, req.ConversationId) {
		return
	}

	resp, err := h.client.RemoveParticipantFromConversation(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Participant removed successfully",
		Data:    resp,
	})
}

// @Summary Send a message
// @Description Send a new message in a conversation with optional media attachments
// @Tags message
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param conversationId formData string true "Conversation ID"
// @Param content formData string true "Message content"
// @Param images formData file false "Image attachments (multiple allowed)"
// @Param videos formData file false "Video attachments (multiple allowed)"
// @Param gifs formData file false "GIF attachments (multiple allowed)"
// @Success 201 {object} utils.ResponseFormat{data=pb_message.Message}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Failure 503 {object} utils.ResponseFormat
// @Router /message/send [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	senderId := h.GetUserIdFromContext(c)
	if senderId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Failed to parse form: " + err.Error(),
			Data:    nil,
		})
		return
	}

	conversationId := c.PostForm("conversationId")
	content := c.PostForm("content")

	if conversationId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Conversation ID is required",
			Data:    nil,
		})
		return
	}

	if content != "" {
		isSpam, err := h.spamClient.DetectSpam(content)
		if err != nil {
			log.Printf("Error detecting spam: %v", err)
			c.JSON(http.StatusServiceUnavailable, utils.ResponseFormat{Message: notSentUnchecked})
			return
		}
		if isSpam {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{Message: notSentSpam})
			return
		}
	}

	var mediaFiles [][]byte
	var mediaTypes []string

	imageFiles := c.Request.MultipartForm.File["images"]
	fmt.Printf("Found %d image files\n", len(imageFiles))
	for _, file := range imageFiles {
		mediaBuffer, err := utils.PictureFormToBytes(file)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{
				Success: false,
				Message: "Failed to read image file: " + err.Error(),
				Data:    nil,
			})
			return
		}
		mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
		mediaTypes = append(mediaTypes, "image")
	}

	videoFiles := c.Request.MultipartForm.File["videos"]
	for _, file := range videoFiles {
		mediaBuffer, err := utils.PictureFormToBytes(file)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{
				Success: false,
				Message: "Failed to read video file: " + err.Error(),
				Data:    nil,
			})
			return
		}
		mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
		mediaTypes = append(mediaTypes, "video")
	}

	gifFiles := c.Request.MultipartForm.File["gifs"]
	for _, file := range gifFiles {
		mediaBuffer, err := utils.PictureFormToBytes(file)
		if err != nil {
			c.JSON(http.StatusBadRequest, utils.ResponseFormat{
				Success: false,
				Message: "Failed to read GIF file: " + err.Error(),
				Data:    nil,
			})
			return
		}
		mediaFiles = append(mediaFiles, mediaBuffer.Bytes())
		mediaTypes = append(mediaTypes, "gif")
	}
	req := pb_message.SendMessageRequest{
		ConversationId: conversationId,
		SenderId:       senderId,
		Content:        content,
		MediaFiles:     mediaFiles,
		MediaTypes:     mediaTypes,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.SendMessage(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusCreated, utils.ResponseFormat{
		Success: true,
		Message: "Message sent successfully",
		Data:    resp,
	})
}

// @Summary Unsend a message
// @Description Remove a sent message from a conversation
// @Tags message
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body pb_message.UnsendMessageRequest true "Unsend message request"
// @Success 200 {object} utils.ResponseFormat{data=pb_message.Message}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/unsend [post]
func (h *MessageHandler) UnsendMessage(c *gin.Context) {
	var req pb_message.UnsendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	req.RequesterId = h.GetUserIdFromContext(c)
	if req.RequesterId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.UnsendMessage(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Message unsent successfully",
		Data:    resp,
	})
}

// @Summary Get user conversations
// @Description Get all conversations the current user is part of
// @Tags message
// @Security BearerAuth
// @Produce json
// @Success 200 {object} utils.ResponseFormat{data=[]pb_message.Conversation}
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversations [get]
func (h *MessageHandler) GetConversations(c *gin.Context) {
	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_message.GetConversationsRequest{
		UserId: userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetConversations(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Conversations retrieved successfully",
		Data:    resp.Conversations,
	})
}

// @Summary Get conversation messages
// @Description Get all messages in a specific conversation
// @Tags message
// @Security BearerAuth
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation/{id}/messages [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	conversationId := c.Param("id")
	if conversationId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Conversation ID is required",
			Data:    nil,
		})
		return
	}

	userId := h.GetUserIdFromContext(c)
	if userId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_message.GetMessagesRequest{
		ConversationId: conversationId,
		UserId:         userId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetMessages(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Messages retrieved successfully",
		Data: gin.H{
			"messages":    resp.Messages,
			"total_count": resp.TotalCount,
			"has_more":    resp.HasMore,
		},
	})
}

// @Summary Get conversation by ID
// @Description Get details of a specific conversation
// @Tags message
// @Security BearerAuth
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} utils.ResponseFormat{data=pb_message.Conversation}
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation/{id} [get]
func (h *MessageHandler) GetConversationById(c *gin.Context) {
	conversationId := c.Param("id")
	if conversationId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Conversation ID is required",
			Data:    nil,
		})
		return
	}

	requesterId := h.GetUserIdFromContext(c)
	if requesterId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_message.GetConversationRequest{
		ConversationId: conversationId,
		RequesterId:    requesterId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.GetConversationById(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: "Conversation retrieved successfully",
		Data:    resp,
	})
}

// @Summary Delete conversation
// @Description Delete an entire conversation
// @Tags message
// @Security BearerAuth
// @Produce json
// @Param id path string true "Conversation ID"
// @Success 200 {object} utils.ResponseFormat
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Failure 500 {object} utils.ResponseFormat
// @Router /message/conversation/{id} [delete]
func (h *MessageHandler) DeleteConversation(c *gin.Context) {
	conversationId := c.Param("id")
	if conversationId == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "Conversation ID is required",
			Data:    nil,
		})
		return
	}

	requesterId := h.GetUserIdFromContext(c)
	if requesterId == "" {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "User is not authenticated",
			Data:    nil,
		})
		return
	}

	req := pb_message.DeleteConversationRequest{
		ConversationId: conversationId,
		RequesterId:    requesterId,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	resp, err := h.client.DeleteConversation(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ResponseFormat{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, utils.ResponseFormat{
		Success: true,
		Message: resp.Message,
		Data:    nil,
	})
}

