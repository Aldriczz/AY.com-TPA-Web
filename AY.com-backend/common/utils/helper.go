package utils

import (
	"bytes"
	"io"
	"mime/multipart"
	"os"
	"time"
)

// EnvOr lets the compose host names be replaced, so the services can also run as local processes.
func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}


func PtrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func PtrTime(t time.Time) *time.Time {
	return &t
}

func PictureFormToBytes(picture *multipart.FileHeader) (*bytes.Buffer, error) {
	pictureFile, err := picture.Open()
	if err != nil {
		return nil, err
	}
	defer pictureFile.Close()

	pictureBuffer := bytes.NewBuffer(nil)
	if _, err := io.Copy(pictureBuffer, pictureFile); err != nil {
		return nil, err
	}

	return pictureBuffer, nil
}

func IsImageFromSignature(data []byte) bool {
    if len(data) < 8 {
        return false
    }
    
    if bytes.HasPrefix(data, []byte{0xFF, 0xD8}) {
        return true
    }
    
    if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
        return true
    }
    
    if bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")) {
        return true
    }
    
    if len(data) >= 12 && bytes.Equal(data[8:12], []byte("WEBP")) {
        return true
    }
    
    if bytes.HasPrefix(data, []byte("<?xml")) || bytes.HasPrefix(data, []byte("<svg")) {
        return true
    }
    
    return false
}
