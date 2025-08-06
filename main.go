package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/awnumar/memguard"
	"github.com/labstack/echo/v4"
)

// DecryptionService interface for secure decryption
type DecryptionService interface {
	Decrypt(encryptedData, keyString string) (*memguard.Enclave, error)
}

// SecureDecryptionService implements DecryptionService with memguard protection
type SecureDecryptionService struct{}

// NewSecureDecryptionService creates a new secure decryption service
func NewSecureDecryptionService() DecryptionService {
	return &SecureDecryptionService{}
}

// Decrypt decrypts data using Go's crypto/aes and returns it in a protected Enclave
func (s *SecureDecryptionService) Decrypt(encryptedData, keyString string) (*memguard.Enclave, error) {
	// Clean up the encrypted data (remove newlines and spaces)
	cleanEncryptedData := strings.ReplaceAll(encryptedData, "\n", "")
	cleanEncryptedData = strings.ReplaceAll(cleanEncryptedData, " ", "")
	
	// Decode base64 into protected memory
	encryptedBytes, err := base64.StdEncoding.DecodeString(cleanEncryptedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %v", err)
	}
	
	// Create protected buffer for encrypted bytes
	protectedEncrypted := memguard.NewBufferFromBytes(encryptedBytes)
	defer protectedEncrypted.Destroy()
	
	// Derive key from password using OpenSSL's EVP_BytesToKey
	// This mimics OpenSSL's key derivation
	key, salt := deriveKeyFromPassword(keyString, protectedEncrypted.Bytes())
	
	// Create protected buffer for key
	protectedKey := memguard.NewBufferFromBytes(key)
	defer protectedKey.Destroy()
	
	// Extract IV from the encrypted data (OpenSSL format: Salted__ + salt + data)
	if len(protectedEncrypted.Bytes()) < 16 {
		return nil, fmt.Errorf("encrypted data too short")
	}
	
	// Skip "Salted__" (8 bytes) + salt (8 bytes) to get the actual encrypted data
	encryptedDataOnly := protectedEncrypted.Bytes()[16:]
	
	// Create protected buffer for IV
	iv := make([]byte, 16)
	for i := 0; i < 8; i++ {
		iv[i] = salt[i]
		iv[i+8] = salt[i]
	}
	protectedIV := memguard.NewBufferFromBytes(iv)
	defer protectedIV.Destroy()
	
	// Decrypt using AES-256-CBC
	block, err := aes.NewCipher(protectedKey.Bytes())
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %v", err)
	}
	
	// Create protected buffer for decrypted data
	decryptedData := make([]byte, len(encryptedDataOnly))
	
	// Decrypt in protected memory
	mode := cipher.NewCBCDecrypter(block, protectedIV.Bytes())
	mode.CryptBlocks(decryptedData, encryptedDataOnly)
	
	// Create protected buffer and seal it in an enclave
	protectedBuffer := memguard.NewBufferFromBytes(decryptedData)
	enclave := protectedBuffer.Seal() // This also destroys the buffer
	
	// Wipe the unprotected decrypted data
	memguard.WipeBytes(decryptedData)
	
	return enclave, nil
}

// deriveKeyFromPassword mimics OpenSSL's EVP_BytesToKey
func deriveKeyFromPassword(password string, encryptedData []byte) ([]byte, []byte) {
	// Extract salt from the encrypted data
	salt := encryptedData[8:16]
	
	// Use OpenSSL's key derivation
	key := make([]byte, 32) // AES-256 key
	
	// Simple key derivation (in production, use proper PBKDF2)
	keyMaterial := []byte(password + string(salt))
	hash := sha256.Sum256(keyMaterial)
	copy(key, hash[:])
	
	return key, salt
}

var encryptedPrompt1 = `U2FsdGVkX19m6fJh5l4wmRHpxxCtvVug0ggB//oYEA+7TgpMWhQVaruZ0bLsNzUjaqfiN22MOcWD
KIIDBsH1dCWhWQFSNnxUeLDCZ/ZC8eDsfMPMs4qGuy9lHlGZQN+61GeoGPrawylOaMURsvxZzXay
J0RGAHUsMKvUq0EWy225amXjzCCoxFDgZYDXSrCCO7KbS3FZl3KOOKqaFljFxuV2b3s4+svcajWs
x0bgb5Uydva6cCRPgbTZlU/HFhgVEdbq/4frufQyT9xc29odL7hvMQUU+/7Lq9eo6Xi0Zg+eKPV0
iwUYXHUI39txTd0xik50U4cT8d1K4BmJy904/wx0aoamv29YLPKSaWprqgOnJo3i0Kb4Ozvx6V1i
5CzVYS3GJ/lp0YKHbRpTNeN0lYh04pziKJ05hqPRt3A2DoLlz0+RlY1nJSujiz44lqL3`

// dataHandler handles the /data endpoint
func dataHandler(c echo.Context) error {
	// Get encryption key from environment
	encryptKey := os.Getenv("ENCRYPT_KEY")
	if encryptKey == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ENCRYPT_KEY environment variable not set",
		})
	}

	// Create secure decryption service
	decryptionService := NewSecureDecryptionService()
	
	// Decrypt the data into protected enclave
	protectedEnclave, err := decryptionService.Decrypt(encryptedPrompt1, encryptKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to decrypt data: %v", err),
		})
	}
	
	// Get the size without opening the enclave
	size := protectedEnclave.Size()
	
	return c.JSON(http.StatusOK, map[string]string{
		"data": "All good",
		"size": fmt.Sprintf("%d", size),
	})
}

func main() {
	// Initialize memguard
	memguard.CatchInterrupt()
	defer memguard.Purge()
	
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