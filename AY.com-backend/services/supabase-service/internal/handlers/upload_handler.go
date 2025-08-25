package handlers

import (
	"bytes"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	storage_go "github.com/supabase-community/storage-go"
	"github.com/supabase-community/supabase-go"
)

type SupabaseHandler struct {
	client *supabase.Client
}

func NewSupabaseHandler(client *supabase.Client) *SupabaseHandler {
	return &SupabaseHandler{
		client: client,
	}
}

func GetMediaType(mimeType string) string {
	fmt.Printf("Detecting media type for MIME: %s\n", mimeType)
	if strings.HasPrefix(mimeType, "image/gif") {
		return "gif"
	} else if strings.HasPrefix(mimeType, "image/") {
		return "image"
	} else if strings.HasPrefix(mimeType, "video/") {
		return "video"
	}
	return "unknown"
}

func (h *SupabaseHandler) UploadFile(req *pb.UploadFileRequest) (*pb.UploadFileResponse, error) {
	fmt.Printf("Uploading file to Supabase, size: %d bytes\n", len(req.FileData))
	fmt.Printf("Bucket: %s, Path: %s\n", *req.BucketName, *req.FilePath)

	mimeType := http.DetectContentType(req.FileData)
	fmt.Printf("Detected MIME type: %s\n", mimeType)

	exts, err := mime.ExtensionsByType(mimeType)
	var ext string
	if err != nil || len(exts) == 0 {
		ext = "" 
		fmt.Printf("Could not determine file extension for MIME type: %s\n", mimeType)
	} else {
		ext = exts[0] 
		fmt.Printf("Using file extension: %s\n", ext)
	}

	timestamp := time.Now().Unix()
	baseName := strings.TrimSuffix(filepath.Base(*req.FilePath), filepath.Ext(*req.FilePath))
	newFileName := fmt.Sprintf("%s_%d%s", baseName, timestamp, ext)
	fmt.Printf("Generated filename: %s\n", newFileName)

	newFilePath := filepath.Join(filepath.Dir(*req.FilePath), newFileName)
	fmt.Printf("Full path for upload: %s\n", newFilePath)

	contentType := mimeType
	_, err = h.client.Storage.UploadFile(*req.BucketName, newFilePath, bytes.NewReader(req.FileData), storage_go.FileOptions{
		ContentType: &contentType,
	})

	if err != nil {
		fmt.Printf("Error uploading to Supabase: %v\n", err)
		success := false
		return &pb.UploadFileResponse{
			Success: &success,
			FileUrl: nil,
			MediaType: nil,
		}, err
	}

	publicURL := h.client.Storage.GetPublicUrl(*req.BucketName, newFilePath)
	urlString := publicURL.SignedURL
	fmt.Printf("Public URL: %s\n", urlString)
	
	mediaType := GetMediaType(mimeType)
	fmt.Printf("Media type determined: %s\n", mediaType)
	
	success := true
	return &pb.UploadFileResponse{
		Success: &success,
		FileUrl: &urlString,
		MediaType: &mediaType,
	}, nil
}
