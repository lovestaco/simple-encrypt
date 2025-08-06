package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/labstack/echo/v4"
)

var encryptedPrompt1 = `U2FsdGVkX19m6fJh5l4wmRHpxxCtvVug0ggB//oYEA+7TgpMWhQVaruZ0bLsNzUjaqfiN22MOcWD
KIIDBsH1dCWhWQFSNnxUeLDCZ/ZC8eDsfMPMs4qGuy9lHlGZQN+61GeoGPrawylOaMURsvxZzXay
J0RGAHUsMKvUq0EWy225amXjzCCoxFDgZYDXSrCCO7KbS3FZl3KOOKqaFljFxuV2b3s4+svcajWs
x0bgb5Uydva6cCRPgbTZlU/HFhgVEdbq/4frufQyT9xc29odL7hvMQUU+/7Lq9eo6Xi0Zg+eKPV0
iwUYXHUI39txTd0xik50U4cT8d1K4BmJy904/wx0aoamv29YLPKSaWprqgOnJo3i0Kb4Ozvx6V1i
5CzVYS3GJ/lp0YKHbRpTNeN0lYh04pziKJ05hqPRt3A2DoLlz0+RlY1nJSujiz44lqL3`

// decryptOpenSSL decrypts data using OpenSSL command line
func decryptOpenSSL(encryptedData, keyString string) (string, error) {
	// Clean up the encrypted data (remove newlines and spaces)
	cleanEncryptedData := strings.ReplaceAll(encryptedData, "\n", "")
	cleanEncryptedData = strings.ReplaceAll(cleanEncryptedData, " ", "")
	
	// Decode base64
	encryptedBytes, err := base64.StdEncoding.DecodeString(cleanEncryptedData)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %v", err)
	}
	
	// Create command to decrypt using OpenSSL
	cmd := exec.Command("openssl", "enc", "-aes-256-cbc", "-d", "-salt", "-k", keyString)
	cmd.Stdin = strings.NewReader(string(encryptedBytes))
	
	// Capture output
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %v", err)
	}
	
	return string(output), nil
}

// dataHandler handles the /data endpoint
func dataHandler(c echo.Context) error {
	// Get encryption key from environment
	encryptKey := os.Getenv("ENCRYPT_KEY")
	if encryptKey == "" {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "ENCRYPT_KEY environment variable not set",
		})
	}

	// Decrypt the data
	decryptedData, err := decryptOpenSSL(encryptedPrompt1, encryptKey)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("Failed to decrypt data: %v", err),
		})
	}
	length:=len(decryptedData)
	fmt.Println("len(decryptedData)",length)
	return c.JSON(http.StatusOK, map[string]string{
		"data": "All good",
		"length": fmt.Sprintf("%d", length),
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