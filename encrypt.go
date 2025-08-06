package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
)

// EncryptService interface for encryption
type EncryptService interface {
	Encrypt(data, keyString string) (string, error)
}

// SimpleEncryptService implements EncryptService
type SimpleEncryptService struct{}

// NewSimpleEncryptService creates a new encryption service
func NewSimpleEncryptService() EncryptService {
	return &SimpleEncryptService{}
}

// Encrypt encrypts data using AES-256-CBC and returns base64 encoded string
func (s *SimpleEncryptService) Encrypt(data, keyString string) (string, error) {
	// Generate random salt
	salt := make([]byte, 8)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %v", err)
	}
	
	// Derive key from password using the same method as decryption
	key, _ := deriveKeyFromPassword(keyString, append([]byte("Salted__"), salt...))
	
	// Create cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}
	
	// Create IV from salt (same as OpenSSL)
	iv := make([]byte, 16)
	for i := 0; i < 8; i++ {
		iv[i] = salt[i]
		iv[i+8] = salt[i]
	}
	
	// Pad the data to block size
	paddedData := padPKCS7([]byte(data), aes.BlockSize)
	
	// Encrypt the data
	encryptedData := make([]byte, len(paddedData))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(encryptedData, paddedData)
	
	// Create OpenSSL format: "Salted__" + salt + encrypted_data
	result := append([]byte("Salted__"), salt...)
	result = append(result, encryptedData...)
	
	// Encode to base64
	return base64.StdEncoding.EncodeToString(result), nil
}

// padPKCS7 adds PKCS7 padding to data
func padPKCS7(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	return append(data, padtext...)
}

// encryptHandler handles the /encrypt endpoint
func EncryptHandler(c echo.Context) error {
	// Get encryption key from environment
	encryptKey := os.Getenv("ENCRYPT_KEY")
	if encryptKey == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ENCRYPT_KEY environment variable not set",
		})
	}

	// Parse request body
	var request struct {
		Data string `json:"data"`
	}
	
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}
	
	if request.Data == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Data field is required",
		})
	}

	// Create encryption service
	encryptionService := NewSimpleEncryptService()
	
	// Encrypt the data
	encryptedData, err := encryptionService.Encrypt(request.Data, encryptKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to encrypt data: %v", err),
		})
	}
	
	return c.JSON(http.StatusOK, map[string]string{
		"encrypted_data": encryptedData,
	})
} 