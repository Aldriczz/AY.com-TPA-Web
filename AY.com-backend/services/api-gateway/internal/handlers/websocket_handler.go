package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	pb_user "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	messageClient pb_message.MessageServiceClient
	userClient    pb_user.UserServiceClient
	authClient    pb_auth.AuthServiceClient
	connections   *ConnectionManager
	spamDetectionClient *SpamDetectionClient
	logger utils.Logger
}

type ConnectionManager struct {
	clients          map[string]*Client              
	conversationSubs map[string]map[string]*Client
	mu               sync.RWMutex
}

type Client struct {
	userId         string
	conn           *websocket.Conn
	// send is never closed: several goroutines write to it. writePump stops when conn closes.
	send           chan []byte
	connectionTime time.Time
}

const (
	MessageTypeNewMessage       = "new_message"
	MessageTypeMessageUnsent    = "message_unsent"
	MessageTypeConversationList = "conversations_list"
	MessageTypeSendMessage      = "send_message"
	MessageTypeJoinConversation = "join_conversation"
	MessageTypeLeaveConversation = "leave_conversation"
	MessageTypeUnsendMessage    = "unsend_message"
	MessageTypeConversationUpdated = "conversation_updated"
	MessageTypeError            = "error"
)

// AllowedOrigin is the web client allowed to call the API from a browser.
const AllowedOrigin = "http://localhost:5173"

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Only browsers send Origin; other clients still need a valid token.
		origin := r.Header.Get("Origin")
		return origin == "" || origin == AllowedOrigin
	},
}

type WebSocketMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func NewWebSocketHandler(messageClient pb_message.MessageServiceClient, userClient pb_user.UserServiceClient, predictSpamURL string, logger utils.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		messageClient: messageClient,
		userClient:    userClient,
		connections: &ConnectionManager{
			clients:          make(map[string]*Client),
			conversationSubs: make(map[string]map[string]*Client),
		},
		spamDetectionClient: NewSpamDetectionClient(predictSpamURL, logger),
	}
}

func (h *WebSocketHandler) SetAuthClient(authClient pb_auth.AuthServiceClient) {
	h.authClient = authClient
}

// @Summary Connect to WebSocket
// @Description Establish a WebSocket connection for real-time messaging
// @Tags websocket
// @Produce json
// @Param userId query string true "User ID"
// @Param token query string true "JWT token"
// @Success 101 {string} string "Switching Protocols to WebSocket"
// @Failure 400 {object} utils.ResponseFormat
// @Failure 401 {object} utils.ResponseFormat
// @Router /ws [get]
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	userId := c.Query("userId")
	token := c.Query("token")

	if userId == "" || token == "" {
		c.JSON(http.StatusBadRequest, utils.ResponseFormat{
			Success: false,
			Message: "userId and token are required",
			Data:    nil,
		})
		return
	}

	if !h.validateToken(token, userId) {
		c.JSON(http.StatusUnauthorized, utils.ResponseFormat{
			Success: false,
			Message: "Invalid or expired token",
			Data:    nil,
		})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}

	client := &Client{
		userId:         userId,
		conn:           conn,
		send:           make(chan []byte, 256),
		connectionTime: time.Now(),
	}

	h.connections.registerClient(client)

	go client.writePump()
	go h.readPump(client)

	log.Printf("New WebSocket connection established for user: %s", userId)

	go h.sendInitialConversations(client)
}

func (h *WebSocketHandler) validateToken(token string, userId string) bool {
	if h.authClient == nil {
		log.Printf("Warning: Auth client not set, skipping token validation for WebSocket")
		return true
	}

	token = strings.TrimPrefix(token, "Bearer ")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.authClient.ValidateToken(ctx, &pb_auth.ValidateTokenRequest{
		Token: token,
	})

	if err != nil {
		log.Printf("Error validating token: %v", err)
		return false
	}

	if resp.UserId != userId {
		log.Printf("Token does not belong to user %s", userId)
		return false
	}

	return true
}

func (h *WebSocketHandler) sendErrorMessage(client *Client, errorMsg string) {
	wsMessage := WebSocketMessage{
		Type: MessageTypeError,
		Data: map[string]string{
			"message": errorMsg,
		},
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling error message: %v", err)
		return
	}

	client.send <- msgBytes
}

func (h *WebSocketHandler) readPump(client *Client) {
	defer func() {
		h.connections.unregisterClient(client)
		client.conn.Close()
	}()

	client.conn.SetReadLimit(512 * 1024) // 512 KB
	client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var wsMessage WebSocketMessage
		if err := json.Unmarshal(message, &wsMessage); err != nil {
			log.Printf("Error unmarshaling WebSocket message: %v", err)
			continue
		}

		h.handleClientMessage(client, wsMessage)
	}
}

func (client *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		client.conn.Close()
	}()

	for {
		select {
		case message := <-client.send:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			// One event per frame: the browser parses each frame as a single JSON document.
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (cm *ConnectionManager) registerClient(client *Client) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if existingClient, isExist := cm.clients[client.userId]; isExist {
		existingClient.conn.Close()

		for convId, clients := range cm.conversationSubs {
			if _, isExist := clients[client.userId]; isExist {
				delete(cm.conversationSubs[convId], client.userId)
			}
		}
	}

	cm.clients[client.userId] = client
}

func (cm *ConnectionManager) unregisterClient(client *Client) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// A reconnect may already have replaced this client; its successor must stay registered.
	if cm.clients[client.userId] == client {
		delete(cm.clients, client.userId)

		for convId, clients := range cm.conversationSubs {
			if _, exists := clients[client.userId]; exists {
				delete(cm.conversationSubs[convId], client.userId)

				if len(cm.conversationSubs[convId]) == 0 {
					delete(cm.conversationSubs, convId)
				}
			}
		}
	}
}

func (cm *ConnectionManager) joinConversation(client *Client, conversationId string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, ok := cm.conversationSubs[conversationId]; !ok {
		cm.conversationSubs[conversationId] = make(map[string]*Client)
	}

	cm.conversationSubs[conversationId][client.userId] = client
	log.Printf("User %s joined conversation %s", client.userId, conversationId)
}

func (cm *ConnectionManager) leaveConversation(client *Client, conversationId string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if clients, ok := cm.conversationSubs[conversationId]; ok {
		delete(clients, client.userId)

		if len(clients) == 0 {
			delete(cm.conversationSubs, conversationId)
		}

		log.Printf("User %s left conversation %s", client.userId, conversationId)
	}
}

func (cm *ConnectionManager) broadcastToConversation(conversationId string, message []byte, excludeUserId string) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if clients, ok := cm.conversationSubs[conversationId]; ok {
		for userId, client := range clients {
			log.Printf("Broadcast To: %s", userId)
			select {
			case client.send <- message:
			default:
				cm.mu.RUnlock()
				cm.unregisterClient(client)
				cm.mu.RLock()
			}
		}
	}
}

func (cm *ConnectionManager) sendToUser(userId string, message []byte) bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if client, ok := cm.clients[userId]; ok {
		select {
		case client.send <- message:
			return true
		default:
			return false
		}
	}
	return false
}

func (h *WebSocketHandler) handleClientMessage(client *Client, message WebSocketMessage) {
	switch message.Type {
	case MessageTypeSendMessage:
		h.handleSendMessage(client, message.Data)
	case MessageTypeJoinConversation:
		h.handleJoinConversation(client, message.Data)
	case MessageTypeLeaveConversation:
		h.handleLeaveConversation(client, message.Data)
	case MessageTypeUnsendMessage:
		h.handleUnsendMessage(client, message.Data)
	default:
		log.Printf("Unknown message type: %s", message.Type)
	}
}

func (h *WebSocketHandler) handleSendMessage(client *Client, data interface{}) {
	msgData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid message data format")
		return
	}

	conversationId, ok := msgData["conversation_id"].(string)
	if !ok || conversationId == "" {
		log.Printf("Invalid conversation_id")
		return
	}

	content, ok := msgData["content"].(string)
	if !ok {
		log.Printf("Invalid content")
		return
	}

	isSpam, err := h.spamDetectionClient.DetectSpam(content)

	if err != nil {
		log.Printf("Error detecting spam: %v", err)
		h.sendErrorMessage(client, notSentUnchecked)
		return
	}

	if isSpam {
		h.sendErrorMessage(client, notSentSpam)
		return
	}

	req := pb_message.SendMessageRequest{
		ConversationId: conversationId,
		SenderId:       client.userId,
		Content:        content,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.messageClient.SendMessage(ctx, &req)
	if err != nil {
		log.Printf("Error sending message: %v", err)
		h.sendErrorMessage(client, "Your message was not sent. Please try again later.")
		return
	}

	h.broadcastNewMessage(resp, conversationId)
}

func (h *WebSocketHandler) handleJoinConversation(client *Client, data interface{}) {
	msgData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid join conversation data format")
		return
	}

	conversationId, ok := msgData["conversation_id"].(string)
	if !ok || conversationId == "" {
		log.Printf("Invalid conversation_id for join")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := h.messageClient.GetConversationById(ctx, &pb_message.GetConversationRequest{
		ConversationId: conversationId,
		RequesterId:    client.userId,
	}); err != nil {
		log.Printf("Join refused: %v", err)
		h.sendErrorMessage(client, "You are not a participant in this conversation")
		return
	}

	h.connections.joinConversation(client, conversationId)

	resp, err := h.messageClient.GetMessages(ctx, &pb_message.GetMessagesRequest{
		ConversationId: conversationId,
		UserId:         client.userId,
	})

	if err != nil {
		log.Printf("Error fetching messages: %v", err)
		return
	}

	wsMessage := WebSocketMessage{
		Type: "messages_history",
		Data: resp.Messages,
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling message history: %v", err)
		return
	}

	client.send <- msgBytes
}

func (h *WebSocketHandler) handleLeaveConversation(client *Client, data interface{}) {
	msgData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid leave conversation data format")
		return
	}

	conversationId, ok := msgData["conversation_id"].(string)
	if !ok || conversationId == "" {
		log.Printf("Invalid conversation_id for leave")
		return
	}

	h.connections.leaveConversation(client, conversationId)
}

func (h *WebSocketHandler) handleUnsendMessage(client *Client, data interface{}) {
	msgData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid unsend message data format")
		return
	}

	messageId, ok := msgData["message_id"].(string)
	if !ok || messageId == "" {
		log.Printf("Invalid message_id for unsend")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &pb_message.UnsendMessageRequest{
		MessageId:   messageId,
		RequesterId: client.userId,
	}

	resp, err := h.messageClient.UnsendMessage(ctx, req)
	if err != nil {
		log.Printf("Error unsending message: %v", err)
		return
	}

	h.broadcastMessageUnsent(messageId, resp.ConversationId)
}

func (h *WebSocketHandler) sendInitialConversations(client *Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.messageClient.GetConversations(ctx, &pb_message.GetConversationsRequest{
		UserId: client.userId,
	})

	if err != nil {
		log.Printf("Error getting conversations: %v", err)
		return
	}

	wsMessage := WebSocketMessage{
		Type: MessageTypeConversationList,
		Data: map[string]interface{}{
			"conversations": resp.Conversations,
		},
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling conversations: %v", err)
		return
	}

	client.send <- msgBytes
}

func (h *WebSocketHandler) broadcastNewMessage(message *pb_message.Message, conversationId string) {
	wsMessage := WebSocketMessage{
		Type: MessageTypeNewMessage,
		Data: message,
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.connections.broadcastToConversation(conversationId, msgBytes, "")

	h.updateConversationForParticipants(conversationId)
}

func (h *WebSocketHandler) broadcastMessageUnsent(messageId string, conversationId string) {
	wsMessage := WebSocketMessage{
		Type: MessageTypeMessageUnsent,
		Data: map[string]string{
			"message_id": messageId,
		},
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling unsend notification: %v", err)
		return
	}

	h.connections.broadcastToConversation(conversationId, msgBytes, "")

	h.updateConversationForParticipants(conversationId)
}

func (h *WebSocketHandler) updateConversationForParticipants(conversationId string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var requesterId string
	h.connections.mu.RLock()
	if clients, ok := h.connections.conversationSubs[conversationId]; ok && len(clients) > 0 {
		for id := range clients {
			requesterId = id
			break
		}
	}
	h.connections.mu.RUnlock()

	conversation, err := h.messageClient.GetConversationById(ctx, &pb_message.GetConversationRequest{
		ConversationId: conversationId,
		RequesterId:    requesterId,
	})

	if err != nil {
		log.Printf("Error getting conversation: %v", err)
		return
	}

	wsMessage := WebSocketMessage{
		Type: MessageTypeConversationUpdated,
		Data: conversation,
	}

	msgBytes, err := json.Marshal(wsMessage)
	if err != nil {
		log.Printf("Error marshaling conversation update: %v", err)
		return
	}

	for _, participant := range conversation.Participants {
		h.connections.sendToUser(participant.UserId, msgBytes)
	}
}

func (cm *ConnectionManager) ConnectedClients() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return len(cm.clients)
}

func (cm *ConnectionManager) ConversationSubscribers(conversationId string) int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	if clients, ok := cm.conversationSubs[conversationId]; ok {
		return len(clients)
	}
	return 0
}

// @Summary Get WebSocket connection status
// @Description Get statistics about current WebSocket connections
// @Tags websocket
// @Security BearerAuth
// @Produce json
// @Success 200 {object} gin.H
// @Router /ws/status [get]
func (h *WebSocketHandler) GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"connected_clients":      h.connections.ConnectedClients(),
			"active_conversations":   len(h.connections.conversationSubs),
		},
	})
}

func (h *WebSocketHandler) MessageReceived(message *pb_message.Message, conversationId string) {
	h.broadcastNewMessage(message, conversationId)
}

func (h *WebSocketHandler) MessageUnsent(messageId string, conversationId string) {
	h.broadcastMessageUnsent(messageId, conversationId)
}