# Simple encryption Makefile
# Usage: make encrypt FILE=filename.txt
# Usage: make encrypt FILE=filename.txt OUTPUT=output.enc KEY=mykey
# Usage: make decrypt FILE=filename.enc
# Usage: make decrypt FILE=filename.enc OUTPUT=filename.dec KEY=mykey

# Include .env file if it exists
-include .env

# Check if OpenSSL is available
OPENSSL := $(shell command -v openssl 2> /dev/null)

.PHONY: encrypt decrypt help

# Help target
help:
	@echo "Simple Encryption Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make encrypt FILE=filename.txt"
	@echo "  make encrypt FILE=filename.txt OUTPUT=output.enc"
	@echo "  make encrypt FILE=filename.txt OUTPUT=output.enc KEY=mykey"
	@echo "  make decrypt FILE=filename.enc"
	@echo "  make decrypt FILE=filename.enc OUTPUT=filename.dec"
	@echo "  make decrypt FILE=filename.enc OUTPUT=filename.dec KEY=mykey"
	@echo ""
	@echo "Examples:"
	@echo "  make encrypt FILE=prompt1.txt"
	@echo "  make encrypt FILE=prompt1.txt OUTPUT=myfile.enc"
	@echo "  make encrypt FILE=prompt1.txt OUTPUT=myfile.enc KEY=mysecretkey123"
	@echo "  make decrypt FILE=prompt1.txt.enc"
	@echo "  make decrypt FILE=prompt1.txt.enc OUTPUT=myfile.dec"
	@echo "  make decrypt FILE=prompt1.txt.enc OUTPUT=myfile.dec KEY=mysecretkey123"
	@echo ""
	@echo "Note: For encrypt: If OUTPUT is not specified, it defaults to FILE.enc"
	@echo "      For decrypt: If OUTPUT is not specified, it defaults to FILE.dec"
	@echo "      If KEY is not specified, it uses ENCRYPT_KEY from .env file"
	@echo "      Make sure to create a .env file with ENCRYPT_KEY=your_key"
	@echo "      Encrypted output is base64 encoded string (not binary file)"

# Encrypt target - outputs base64 encoded string
encrypt:
	@if [ -z "$(FILE)" ]; then \
		echo "Error: FILE parameter is required"; \
		echo "Usage: make encrypt FILE=filename.txt"; \
		exit 1; \
	fi
	@if [ ! -f "$(FILE)" ]; then \
		echo "Error: Input file '$(FILE)' not found!"; \
		exit 1; \
	fi
	@if [ -z "$(OPENSSL)" ]; then \
		echo "Error: OpenSSL is not installed. Please install OpenSSL first."; \
		exit 1; \
	fi
	@if [ -z "$(ENCRYPT_KEY)" ]; then \
		echo "Error: ENCRYPT_KEY not found in .env file"; \
		echo "Please create a .env file with ENCRYPT_KEY=your_key"; \
		exit 1; \
	fi
	@$(eval OUTPUT_FILE := $(if $(OUTPUT),$(OUTPUT),$(FILE).enc))
	@$(eval KEY := $(if $(KEY),$(KEY),$(ENCRYPT_KEY)))
	@echo "Encrypting content of $(FILE) to $(OUTPUT_FILE)..."
	@echo "Using key: $(KEY)"
	@echo "Encrypted content (base64):"
	@openssl enc -aes-256-cbc -salt -in "$(FILE)" -out /tmp/temp_encrypted -k "$(KEY)" 2>/dev/null && base64 /tmp/temp_encrypted > "$(OUTPUT_FILE)" && rm /tmp/temp_encrypted
	@if [ $$? -eq 0 ]; then \
		echo "Encryption completed successfully!"; \
		echo "Original file: $(FILE)"; \
		echo "Encrypted string file: $(OUTPUT_FILE)"; \
		echo "Key: $(KEY)"; \
		echo ""; \
		echo "Encrypted content:"; \
		cat "$(OUTPUT_FILE)"; \
		echo ""; \
		echo "You can copy the above string and paste it anywhere."; \
	else \
		echo "Error: Encryption failed!"; \
		exit 1; \
	fi

# Decrypt target - reads base64 encoded string
decrypt:
	@if [ -z "$(FILE)" ]; then \
		echo "Error: FILE parameter is required"; \
		echo "Usage: make decrypt FILE=filename.enc"; \
		exit 1; \
	fi
	@if [ ! -f "$(FILE)" ]; then \
		echo "Error: Input file '$(FILE)' not found!"; \
		exit 1; \
	fi
	@if [ -z "$(OPENSSL)" ]; then \
		echo "Error: OpenSSL is not installed. Please install OpenSSL first."; \
		exit 1; \
	fi
	@if [ -z "$(ENCRYPT_KEY)" ]; then \
		echo "Error: ENCRYPT_KEY not found in .env file"; \
		echo "Please create a .env file with ENCRYPT_KEY=your_key"; \
		exit 1; \
	fi
	@$(eval BASE_NAME := $(basename $(FILE)))
	@$(eval OUTPUT_FILE := $(if $(OUTPUT),$(OUTPUT),$(BASE_NAME).dec))
	@$(eval KEY := $(if $(KEY),$(KEY),$(ENCRYPT_KEY)))
	@echo "Decrypting content from $(FILE) to $(OUTPUT_FILE)..."
	@echo "Using key: $(KEY)"
	@base64 -d "$(FILE)" | openssl enc -aes-256-cbc -d -salt -k "$(KEY)" > "$(OUTPUT_FILE)" 2>/dev/null
	@if [ $$? -eq 0 ]; then \
		echo "Decryption completed successfully!"; \
		echo "Encrypted string file: $(FILE)"; \
		echo "Decrypted file: $(OUTPUT_FILE)"; \
		echo "Key: $(KEY)"; \
		echo ""; \
		echo "Decrypted content:"; \
		cat "$(OUTPUT_FILE)"; \
	else \
		echo "Error: Decryption failed!"; \
		echo "Make sure the encrypted content is valid base64 and the key is correct."; \
		exit 1; \
	fi 



build:
	go build -o liveapi-runner main.go

run: build
	./liveapi-runner