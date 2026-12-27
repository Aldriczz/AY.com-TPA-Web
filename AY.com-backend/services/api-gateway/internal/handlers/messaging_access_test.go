package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pb_message "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
)

// fakeMessageClient knows one conversation, "c1", whose participants are alice and bob.
type fakeMessageClient struct {
	pb_message.MessageServiceClient
	changed bool
	sent    int
	failing bool
}

func (f *fakeMessageClient) SendMessage(_ context.Context, r *pb_message.SendMessageRequest, _ ...grpc.CallOption) (*pb_message.Message, error) {
	if f.failing {
		return nil, errors.New("message service is down")
	}
	f.sent++
	return &pb_message.Message{ConversationId: r.ConversationId, Content: r.Content}, nil
}

func (f *fakeMessageClient) GetConversationById(_ context.Context, r *pb_message.GetConversationRequest, _ ...grpc.CallOption) (*pb_message.ConversationWithDetails, error) {
	if r.ConversationId == "c1" && (r.RequesterId == "alice" || r.RequesterId == "bob") {
		return &pb_message.ConversationWithDetails{ConversationId: "c1"}, nil
	}
	return nil, errors.New("User is not a participant in this conversation")
}

func (f *fakeMessageClient) AddParticipantToConversation(context.Context, *pb_message.AddParticipantRequest, ...grpc.CallOption) (*pb_message.AddParticipantResponse, error) {
	f.changed = true
	return &pb_message.AddParticipantResponse{Success: true}, nil
}

func (f *fakeMessageClient) RemoveParticipantFromConversation(context.Context, *pb_message.RemoveParticipantRequest, ...grpc.CallOption) (*pb_message.RemoveParticipantResponse, error) {
	f.changed = true
	return &pb_message.RemoveParticipantResponse{Success: true}, nil
}

func (f *fakeMessageClient) GetConversations(context.Context, *pb_message.GetConversationsRequest, ...grpc.CallOption) (*pb_message.GetConversationsResponse, error) {
	return &pb_message.GetConversationsResponse{}, nil
}

func (f *fakeMessageClient) GetMessages(context.Context, *pb_message.GetMessagesRequest, ...grpc.CallOption) (*pb_message.GetMessagesResponse, error) {
	return &pb_message.GetMessagesResponse{}, nil
}

func TestOnlyParticipantsChangeMembership(t *testing.T) {
	for _, tt := range []struct {
		conversation string
		want         int
	}{{"c1", http.StatusOK}, {"someone-elses", http.StatusForbidden}} {
		client := &fakeMessageClient{}
		h := NewMessageHandler(client, nil)
		for name, handler := range map[string]gin.HandlerFunc{"add": h.AddParticipantToConversation, "remove": h.RemoveParticipantFromConversation} {
			client.changed = false
			w := serve(handler, `{"conversation_id":"`+tt.conversation+`","user_id":"carol"}`)
			if w.Code != tt.want || client.changed != (tt.want == http.StatusOK) {
				t.Errorf("%s %s: status %d, membership changed %v", name, tt.conversation, w.Code, client.changed)
			}
		}
	}
}

func startWebSocketServer(t *testing.T) (*WebSocketHandler, func(user, origin string) (*websocket.Conn, error)) {
	t.Helper()
	return startWebSocketServerWith(t, &fakeMessageClient{}, "")
}

func startWebSocketServerWith(t *testing.T, client *fakeMessageClient, spamURL string) (*WebSocketHandler, func(user, origin string) (*websocket.Conn, error)) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := NewWebSocketHandler(client, nil, spamURL, utils.New(false, zapcore.ErrorLevel))
	r := gin.New()
	r.GET("/ws", h.HandleWebSocket)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	return h, func(user, origin string) (*websocket.Conn, error) {
		conn, _, err := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(srv.URL, "http")+"/ws?token=t&userId="+user, http.Header{"Origin": {origin}})
		if err == nil {
			t.Cleanup(func() { conn.Close() })
		}
		return conn, err
	}
}

func TestWebSocketRejectsForeignOrigin(t *testing.T) {
	_, dial := startWebSocketServer(t)
	if _, err := dial("alice", "http://localhost:5173"); err != nil {
		t.Errorf("frontend origin refused: %v", err)
	}
	if _, err := dial("alice", "https://evil.example"); err == nil {
		t.Error("foreign origin was accepted")
	}
}

func TestWebSocketJoinRequiresMembership(t *testing.T) {
	h, dial := startWebSocketServer(t)
	for _, user := range []string{"mallory", "alice"} {
		conn, err := dial(user, "http://localhost:5173")
		if err != nil {
			t.Fatal(err)
		}
		conn.WriteJSON(WebSocketMessage{Type: MessageTypeJoinConversation, Data: map[string]string{"conversation_id": "c1"}})
	}

	deadline := time.Now().Add(2 * time.Second)
	for h.connections.ConversationSubscribers("c1") == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	h.connections.mu.RLock()
	defer h.connections.mu.RUnlock()
	subs := h.connections.conversationSubs["c1"]
	if subs["alice"] == nil {
		t.Error("participant was not subscribed")
	}
	if subs["mallory"] != nil {
		t.Error("non-participant can listen to the conversation")
	}
}

// A second tab or a reconnect replaces the first connection. The first one's cleanup must
// neither panic, which would stop the gateway, nor evict the replacement.
func TestWebSocketReconnectKeepsNewConnection(t *testing.T) {
	h, dial := startWebSocketServer(t)
	for range 2 {
		if _, err := dial("alice", "http://localhost:5173"); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(200 * time.Millisecond)
	if n := h.connections.ConnectedClients(); n != 1 {
		t.Fatalf("%d connected clients after reconnect, want 1", n)
	}
}
