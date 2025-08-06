package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

// DecryptionService interface for secure decryption
type DecryptionService interface {
	Decrypt(encryptedData, keyString string) (string, error)
}

// SimpleDecryptionService implements DecryptionService with simple AES
type SimpleDecryptionService struct{}

// NewSimpleDecryptionService creates a new simple decryption service
func NewSimpleDecryptionService() DecryptionService {
	return &SimpleDecryptionService{}
}

// Decrypt decrypts data using simple AES-CFB
func (s *SimpleDecryptionService) Decrypt(encryptedData, keyString string) (string, error) {
	// Clean up the encrypted data (remove newlines and spaces)
	cleanEncryptedData := strings.ReplaceAll(encryptedData, "\n", "")
	cleanEncryptedData = strings.ReplaceAll(cleanEncryptedData, " ", "")
	
	// Decode base64
	ciphertext, err := base64.StdEncoding.DecodeString(cleanEncryptedData)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %v", err)
	}
	
	// Create key from string (pad to 32 bytes for AES-256)
	key := make([]byte, 32)
	copy(key, []byte(keyString))
	
	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}
	
	if len(ciphertext) < aes.BlockSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	
	// Extract IV and ciphertext
	iv := ciphertext[:aes.BlockSize]
	ciphertextData := ciphertext[aes.BlockSize:]
	
	// Decrypt
	stream := cipher.NewCFBDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertextData))
	stream.XORKeyStream(plaintext, ciphertextData)
	
	return string(plaintext), nil
}



var encryptedPrompt1 = `l4xhEI7QGMwkoCOv6CPLrTvOy0nj7TMlqKjTgxlX0bzg/aBFYxIFRFXKmcGGo/LYvFWOydcOrig
o/lS8PubyDZ7fxdJe7dnrw0yvthKgdYQfbpUPNToKtXjpfmSYhIjtoqPqwsMhlyeHlwgUQULqIhLYh7FwdxesaUMzWNt6dD
2+0n5pYjIFteMkVFiPwb0xp9rIt0VWRtiO5dli6qohiZ2GWAxs6RGYEYmbXJ3BFhU984CeqgEUzUcjVPtUSb/gy8YCbi2wv
XqxIbxzqx55bWGtCxuLOXd3nmNXZauHSKhr7fapTRTQit9MbU0eK8o2fbdJeJU3BVG0lL+I5K4ecYS0USceBlJQwum4gl/F
TKIhOU4kRinIShT+FGNafYLlrVIjK7B5hTBoybrDvYsZlFkQFu1jMcj0DJrf662Bnm1e`

// dataHandler handles the /data endpoint
func dataHandler(c echo.Context) error {
	// Get encryption key from environment
	encryptKey := os.Getenv("ENCRYPT_KEY")
	if encryptKey == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ENCRYPT_KEY environment variable not set",
		})
	}

	// Create simple decryption service
	decryptionService := NewSimpleDecryptionService()
	
	// Decrypt the data
	decryptedData, err := decryptionService.Decrypt(encryptedPrompt1, encryptKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to decrypt data: %v", err),
		})
	}
	
	return c.JSON(http.StatusOK, map[string]string{
		"data": decryptedData,
		"size": fmt.Sprintf("%d", len(decryptedData)),
	})
}

func main() {
	// Create echo instance
	e := echo.New()

	// Routes
	e.GET("/data", dataHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}