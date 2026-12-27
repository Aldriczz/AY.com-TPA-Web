package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	pb_community "gitHub.com/Aldriczz/AY.com-backend/common/proto/community"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type emptyCommunityClient struct {
	pb_community.CommunityServiceClient
}

var errNoCommunity = status.Error(codes.NotFound, "Community not found")

func (emptyCommunityClient) ApproveCommunityRequest(context.Context, *pb_community.ApproveCommunityRequestRequest, ...grpc.CallOption) (*pb_community.BasicResponse, error) {
	return nil, errNoCommunity
}

func (emptyCommunityClient) RejectCommunityRequest(context.Context, *pb_community.RejectCommunityRequestRequest, ...grpc.CallOption) (*pb_community.BasicResponse, error) {
	return nil, errNoCommunity
}

func TestDecidingOnAnUnknownCommunityIsNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewCommunityHandler(emptyCommunityClient{}, utils.New(false, zapcore.FatalLevel))
	r := gin.New()
	r.POST("/:community_id/approve", h.ApproveCommunityRequest)
	r.POST("/:community_id/reject", h.RejectCommunityRequest)
	for _, path := range []string{"/unknown/approve", "/unknown/reject"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: got %d %s", path, w.Code, w.Body)
		}
	}
}
