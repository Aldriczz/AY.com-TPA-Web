package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap/zapcore"
)

func startSpamFilter(t *testing.T, code int, body string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// The browser parses each frame as one JSON document.
func TestQueuedEventsArriveInSeparateFrames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		client := &Client{conn: conn, send: make(chan []byte, 2)}
		client.send <- []byte(`{"type":"new_message"}`)
		client.send <- []byte(`{"type":"conversation_updated"}`)
		client.writePump()
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	for _, want := range []string{MessageTypeNewMessage, MessageTypeConversationUpdated} {
		_, frame, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var event WebSocketMessage
		if err := json.Unmarshal(frame, &event); err != nil {
			t.Fatalf("frame %q: %v", frame, err)
		}
		if event.Type != want {
			t.Errorf("got %s, want %s", event.Type, want)
		}
	}
}

func TestSenderIsToldWhenAMessageIsNotSent(t *testing.T) {
	for name, tt := range map[string]struct {
		code    int
		answer  string
		failing bool
	}{
		"filter has no model":     {code: http.StatusInternalServerError, answer: `{"error":"Model not loaded."}`},
		"filter gives no verdict": {code: http.StatusOK, answer: `{}`},
		"message service is down": {code: http.StatusOK, answer: `{"prediction":"ham"}`, failing: true},
		"filter is not answering": {},
	} {
		t.Run(name, func(t *testing.T) {
			spamURL := "http://127.0.0.1:1"
			if tt.code != 0 {
				spamURL = startSpamFilter(t, tt.code, tt.answer)
			}
			client := &fakeMessageClient{failing: tt.failing}
			_, dial := startWebSocketServerWith(t, client, spamURL)
			conn, err := dial("alice", AllowedOrigin)
			if err != nil {
				t.Fatal(err)
			}
			conn.WriteJSON(WebSocketMessage{Type: MessageTypeSendMessage, Data: map[string]string{"conversation_id": "c1", "content": "hello"}})

			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			for {
				var event struct {
					Type string
					Data map[string]any
				}
				if err := conn.ReadJSON(&event); err != nil {
					t.Fatalf("the sender was not told: %v", err)
				}
				if event.Type != MessageTypeError {
					continue
				}
				if text, _ := event.Data["message"].(string); !strings.Contains(text, "not sent") {
					t.Errorf("unhelpful message %q", text)
				}
				break
			}
			if client.sent != 0 {
				t.Error("the message was stored without a check")
			}
		})
	}
}

// The client falls back to HTTP while its socket is down, and always uses it for attachments.
func TestMessagesOverHTTPAreFilteredToo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for answer, want := range map[string]int{
		`{"prediction":"ham"}`:  http.StatusCreated,
		`{"prediction":"spam"}`: http.StatusBadRequest,
		`{}`:                    http.StatusServiceUnavailable,
	} {
		client := &fakeMessageClient{}
		h := NewMessageHandler(client, NewSpamDetectionClient(startSpamFilter(t, http.StatusOK, answer), utils.New(false, zapcore.FatalLevel)))
		r := gin.New()
		r.POST("/", func(c *gin.Context) { c.Set("userId", "alice") }, h.SendMessage)

		form := "--x\r\nContent-Disposition: form-data; name=\"conversationId\"\r\n\r\nc1\r\n" +
			"--x\r\nContent-Disposition: form-data; name=\"content\"\r\n\r\nhello\r\n--x--\r\n"
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != want || (client.sent == 1) != (want == http.StatusCreated) {
			t.Errorf("%s: status %d, want %d, %d messages stored", answer, w.Code, want, client.sent)
		}
	}
}
