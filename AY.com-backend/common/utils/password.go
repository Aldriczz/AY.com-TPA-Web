package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"mime/multipart"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func pictureFormToBytes(picture *multipart.FileHeader) (*bytes.Buffer, error) {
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

//AES (Advanced Encryption Standard)
func Encrypt(plainText, key []byte) ([]byte, []byte, error) {
    aesKey := make([]byte, 32)
    
    copy(aesKey, key)
    
    block, err := aes.NewCipher(aesKey)
    if err != nil {
        return nil, nil, err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, nil, err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
        return nil, nil, err
    }

    ciphertext := gcm.Seal(nil, nonce, plainText, nil)
    return nonce, ciphertext, nil
}

func Decrypt(cipherText, nonce, key []byte) ([]byte, error) {
    aesKey := make([]byte, 32)

    copy(aesKey, key)
    
    block, err := aes.NewCipher(aesKey)
    if err != nil {
        return nil, err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }

    return gcm.Open(nil, nonce, cipherText, nil)
}

