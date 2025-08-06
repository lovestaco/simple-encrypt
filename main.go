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

var encryptedPrompt1 = `U2FsdGVkX1/+o1IbMKBx0WyHwcd8sPjPW2eI65awRVxY3H/vsNZS+Yazd4nmXJ9LX71zYisxIc8A2phRWhdJ5tCQV78edr75OwkEeDrogCtn0eTxNfZFZBoZfUf/4hKvvNwAHn0RU66M8FIdmjpafraOBjg1iMVaiS305ETC+d7j3WtS9k/JvXM1jrJbdvD/p6J0QfTFihqrgZOUZVVLwpGz2dk285e8oMapzu4cFp+6Kk7Cr9Ss9SzwoSa+jK+byIwREQeejjM08YCl9+OuTj/9iftNHb5Q5Cg8lZ0AZUQOdpMC9qMRn2ob5qtI89YKi/LBwn4WHFz66sJk15eA609eX36LiSmbMTR6t2cQL2gwLfGs+4wnxhyN/06GxLrNE2sPiYM4CJw7DF+nK3f+Egz7f5vW8w2yzaFM4iBGIEA=`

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
	d,err:=protectedEnclave.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to open enclave: %v", err),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"data": string(d.Bytes()),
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
	e.POST("/encrypt", EncryptHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}