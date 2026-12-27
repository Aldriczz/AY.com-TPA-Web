package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestLogLeavesOutTheWebSocketToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var out bytes.Buffer
	defer func(w io.Writer) { gin.DefaultWriter = w }(gin.DefaultWriter)
	gin.DefaultWriter = &out

	r := gin.New()
	r.Use(RequestLogger())
	for _, path := range []string{"/api/v1/ws?userId=u1&token=secret", "/api/v1/ping"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	if strings.Contains(out.String(), "secret") {
		t.Errorf("the token was logged: %s", out.String())
	}
	if !strings.Contains(out.String(), "/api/v1/ping") {
		t.Error("other requests are no longer logged")
	}
}
