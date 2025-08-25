package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

func main() {
	// Generate a random 32-byte key for AES-256
	key := make([]byte, 32)
	_, err := rand.Read(key)
	if err != nil {
		fmt.Println("Error generating random key:", err)
		return
	}

	// Convert to base64 for easier storage in .env file
	encodedKey := base64.StdEncoding.EncodeToString(key)
	fmt.Println("Your new 32-byte encryption key (base64 encoded):")
	fmt.Println(encodedKey)
}
