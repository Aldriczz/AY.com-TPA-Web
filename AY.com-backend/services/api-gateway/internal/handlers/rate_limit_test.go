package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	pb_auth "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type memoryCounter struct {
	counts map[string]int64
	down   bool
}

func (m *memoryCounter) hit(_ context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	if m.down {
		return 0, 0, errors.New("redis is down")
	}
	m.counts[key]++
	return m.counts[key], window, nil
}

func (m *memoryCounter) reset(_ context.Context, key string) error {
	delete(m.counts, key)
	return nil
}

type fakeLoginClient struct {
	pb_auth.AuthServiceClient
	calls int
	down  bool
}

func (f *fakeLoginClient) Login(_ context.Context, r *pb_auth.LoginRequest, _ ...grpc.CallOption) (*pb_auth.TokenResponse, error) {
	f.calls++
	if f.down {
		return nil, status.Error(codes.Unavailable, "connection refused")
	}
	if r.Email == "unknown@x.com" {
		return nil, status.Error(codes.Unauthenticated, "user not found")
	}
	if r.Password != "right" {
		return nil, status.Error(codes.Unauthenticated, "Invalid password")
	}
	return &pb_auth.TokenResponse{}, nil
}

func (f *fakeLoginClient) ValidateVerificationCode(_ context.Context, r *pb_auth.ValidateVerificationCodeRequest, _ ...grpc.CallOption) (*pb_auth.ValidateVerificationCodeResponse, error) {
	f.calls++
	return &pb_auth.ValidateVerificationCodeResponse{Success: r.Code == "123456"}, nil
}

type limitedGateway struct {
	*testing.T
	router  *gin.Engine
	counter *memoryCounter
	login   *fakeLoginClient
}

func newLimitedGateway(t *testing.T) *limitedGateway {
	gin.SetMode(gin.TestMode)
	logger := utils.New(false, zapcore.FatalLevel)
	g := &limitedGateway{T: t, router: gin.New(), counter: &memoryCounter{counts: map[string]int64{}}, login: &fakeLoginClient{}}
	limiter := &RateLimiter{counter: g.counter, logger: logger}
	forgot := NewForgotPasswordHandler(&fakeResetClient{}, logger, limiter)
	auth := NewAuthHandler(g.login, logger, limiter)
	g.router.POST("/login", auth.Login)
	g.router.POST("/code", auth.ValidateVerificationCode)
	g.router.POST("/validate", forgot.ValidateSecurityAnswer)
	g.router.POST("/reset", forgot.ResetPassword)
	return g
}

func (g *limitedGateway) post(path, address, body string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.RemoteAddr = address + ":4000"
	if len(header) == 2 {
		req.Header.Set(header[0], header[1])
	}
	w := httptest.NewRecorder()
	g.router.ServeHTTP(w, req)
	return w
}

func (g *limitedGateway) expect(w *httptest.ResponseRecorder, want int, when string) {
	g.Helper()
	if w.Code != want {
		g.Fatalf("%s: got %d %s, want %d", when, w.Code, w.Body, want)
	}
}

func loginBody(email, password string) string {
	return fmt.Sprintf(`{"email":"%s","password":"%s"}`, email, password)
}

func codeBody(email, code string) string {
	return fmt.Sprintf(`{"email":"%s","code":"%s"}`, email, code)
}

func answerBody(user, answer string) string {
	return fmt.Sprintf(`{"user_id":"%s","answer":"%s","new_password":"x","confirm_password":"x"}`, user, answer)
}

func TestLoginStopsGuessingOneAccount(t *testing.T) {
	g := newLimitedGateway(t)
	for i := range loginLimit.perAccount {
		// A new address each time, as a botnet would.
		g.expect(g.post("/login", fmt.Sprintf("10.0.0.%d", i), loginBody("a@x.com", "wrong")), http.StatusUnauthorized, "within the limit")
	}

	w := g.post("/login", "10.0.1.1", loginBody("a@x.com", "right"))
	g.expect(w, http.StatusTooManyRequests, "after the limit")
	if g.login.calls != int(loginLimit.perAccount) {
		t.Errorf("the refused attempt still reached the auth service")
	}
	if w.Header().Get("Retry-After") != "900" || !strings.Contains(w.Body.String(), "Try again in 15 minutes") {
		t.Errorf("unhelpful refusal: Retry-After %q, body %s", w.Header().Get("Retry-After"), w.Body)
	}
	g.expect(g.post("/login", "10.0.1.1", loginBody("b@x.com", "right")), http.StatusOK, "another account")
}

func TestAnswerLimitIsSharedByValidateAndReset(t *testing.T) {
	for _, last := range []string{"/validate", "/reset"} {
		g := newLimitedGateway(t)
		for i := range answerLimit.perAccount {
			path := []string{"/validate", "/reset"}[i%2]
			g.expect(g.post(path, fmt.Sprintf("10.0.0.%d", i), answerBody("alice", "wrong")), http.StatusBadRequest, "within the limit")
		}
		g.expect(g.post(last, "10.0.1.1", answerBody("alice", "rex")), http.StatusTooManyRequests, last+" after the limit")
	}
}

func TestAddressLimitIgnoresForwardedHeaders(t *testing.T) {
	g := newLimitedGateway(t)
	for i := range answerLimit.perAddress {
		g.post("/validate", "10.0.0.1", answerBody(fmt.Sprint("user", i), "wrong"), "X-Forwarded-For", fmt.Sprintf("1.2.3.%d", i))
	}
	g.expect(g.post("/validate", "10.0.0.1", answerBody("alice", "rex"), "X-Forwarded-For", "9.9.9.9"), http.StatusTooManyRequests, "spoofed address")
	g.expect(g.post("/validate", "10.0.0.2", answerBody("alice", "rex")), http.StatusOK, "another address")
}

func TestAddressLimitCoversAnIPv6Network(t *testing.T) {
	g := newLimitedGateway(t)
	for i := range answerLimit.perAddress {
		g.post("/validate", fmt.Sprintf("[2001:db8::%x]", i+1), answerBody(fmt.Sprint("user", i), "wrong"))
	}
	g.expect(g.post("/validate", "[2001:db8::ffff]", answerBody("alice", "rex")), http.StatusTooManyRequests, "same /64")
	g.expect(g.post("/validate", "[2001:db8:0:1::1]", answerBody("alice", "rex")), http.StatusOK, "another /64")
}

func TestSuccessClearsTheAccountButNotTheAddress(t *testing.T) {
	g := newLimitedGateway(t)
	var calls int64
	for ; calls < loginLimit.perAddress; calls++ {
		password := "wrong"
		if calls%loginLimit.perAccount == loginLimit.perAccount-1 {
			password = "right"
		}
		if w := g.post("/login", "10.0.0.1", loginBody("a@x.com", password)); w.Code == http.StatusTooManyRequests {
			t.Fatalf("refused after %d attempts although a correct password came in between", calls)
		}
	}
	g.expect(g.post("/login", "10.0.0.1", loginBody("a@x.com", "right")), http.StatusTooManyRequests, "address limit")
}

func TestVerificationCodeStopsGuessing(t *testing.T) {
	g := newLimitedGateway(t)
	for i := range codeLimit.perAccount {
		w := g.post("/code", fmt.Sprintf("10.0.0.%d", i), codeBody("a@x.com", "000000"))
		g.expect(w, http.StatusOK, "within the limit")
		if !strings.Contains(w.Body.String(), `"success":false`) {
			t.Fatalf("a wrong code was accepted: %s", w.Body)
		}
	}
	g.expect(g.post("/code", "10.0.1.1", codeBody("a@x.com", "123456")), http.StatusTooManyRequests, "after the limit")
	if g.login.calls != int(codeLimit.perAccount) {
		t.Error("the refused attempt still reached the auth service")
	}
	g.expect(g.post("/code", "10.0.1.1", codeBody("b@x.com", "123456")), http.StatusOK, "another email")
}

func TestCorrectVerificationCodeClearsTheCount(t *testing.T) {
	g := newLimitedGateway(t)
	for i := range 12 {
		code := "000000"
		if i%4 == 3 {
			code = "123456"
		}
		g.expect(g.post("/code", "10.0.0.1", codeBody("a@x.com", code)), http.StatusOK, fmt.Sprint("attempt ", i))
	}
}

func TestFailedLoginSaysWhy(t *testing.T) {
	message := func(w *httptest.ResponseRecorder) string {
		var body utils.ResponseFormat
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Message
	}
	g := newLimitedGateway(t)
	w := g.post("/login", "10.0.0.1", loginBody("a@x.com", "wrong"))
	g.expect(w, http.StatusUnauthorized, "wrong password")
	if got := message(w); got != "Wrong email or password." {
		t.Errorf("wrong password: message %q", got)
	}

	unknown := g.post("/login", "10.0.0.1", loginBody("unknown@x.com", "wrong"))
	if unknown.Code != w.Code || unknown.Body.String() != w.Body.String() {
		t.Errorf("an unknown email can be told from a wrong password: %d %s", unknown.Code, unknown.Body)
	}

	g.login.down = true
	w = g.post("/login", "10.0.0.1", loginBody("a@x.com", "right"))
	g.expect(w, http.StatusServiceUnavailable, "auth service down")
	if got := message(w); got == "" || strings.Contains(got, "password") {
		t.Errorf("auth service down: message %q", got)
	}
}

func TestWhenRedisIsDown(t *testing.T) {
	g := newLimitedGateway(t)
	g.counter.down = true
	g.expect(g.post("/login", "10.0.0.1", loginBody("a@x.com", "right")), http.StatusOK, "login")
	g.expect(g.post("/validate", "10.0.0.1", answerBody("alice", "rex")), http.StatusServiceUnavailable, "validate")
	g.expect(g.post("/reset", "10.0.0.1", answerBody("alice", "rex")), http.StatusServiceUnavailable, "reset")
	g.expect(g.post("/code", "10.0.0.1", codeBody("a@x.com", "123456")), http.StatusServiceUnavailable, "code")
}

func TestUnreachableRedisIsReportedQuickly(t *testing.T) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, _, err := newRedisCounter("127.0.0.1:1").hit(ctx, "key", time.Minute); err == nil {
		t.Error("an unreachable Redis must not look like an allowed attempt")
	}
	if took := time.Since(started); took > 3*time.Second {
		t.Errorf("took %s", took)
	}
}

func TestRedisCounter(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not set")
	}
	ctx := context.Background()
	counter := newRedisCounter(addr)
	key := "test:" + uuid.NewString()
	defer counter.reset(ctx, key)

	hit := func(want int64) time.Duration {
		t.Helper()
		count, resetIn, err := counter.hit(ctx, key, time.Second)
		if err != nil || count != want {
			t.Fatalf("got count %d, error %v, want %d", count, err, want)
		}
		return resetIn
	}

	first := hit(1)
	time.Sleep(100 * time.Millisecond)
	if second := hit(2); first > time.Second || second <= 0 || second >= first {
		t.Errorf("the window moved: %s, then %s", first, second)
	}
	time.Sleep(1100 * time.Millisecond)
	hit(1)
	if err := counter.reset(ctx, key); err != nil {
		t.Fatal(err)
	}
	hit(1)
}
