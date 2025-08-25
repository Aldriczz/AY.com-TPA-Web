package handlers

import (
	"context"
	"fmt"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
)

type SupabaseGrpcHandler struct {
	pb.UnimplementedSupabaseServiceServer
	SupabaseHandler *SupabaseHandler
}

func NewGrpcSupabaseHandler(supabaseHandler *SupabaseHandler) *SupabaseGrpcHandler {
	return &SupabaseGrpcHandler{
		SupabaseHandler: supabaseHandler,
	}
}

func (h *SupabaseGrpcHandler) UploadFile(ctx context.Context, req *pb.UploadFileRequest) (*pb.UploadFileResponse, error) {
	fmt.Printf("gRPC UploadFile request received for bucket: %s\n", *req.BucketName)
	response, err := h.SupabaseHandler.UploadFile(req)
	if err != nil {
		fmt.Printf("Error in gRPC UploadFile: %v\n", err)
		return nil, err
	}
	
	fmt.Printf("gRPC UploadFile success: %v, URL: %s, Media Type: %s\n", 
		*response.Success, *response.FileUrl, *response.MediaType)
	return response, nil
}