package handlers

import (
	"context"

	auth_pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h *AuthGrpcHandler) GoogleLogin(ctx context.Context, req *auth_pb.GoogleLoginRequest) (*auth_pb.TokenResponse, error) {
	if req.TokenId == "" {
		return nil, status.Error(codes.InvalidArgument, "token_id is required")
	}

	tokenResp, err := h.AuthHandler.GoogleLogin(ctx, req.TokenId, req.AccessToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &auth_pb.TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenType:    tokenResp.TokenType,
		ExpiresIn:    tokenResp.ExpiresIn,
	}, nil
}
