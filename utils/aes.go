package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// AesKey is the AES-256 key used by EncryptAES and DecryptAES. It is populated from
// the AES_KEY environment variable by MustLoadAESKey during boot. There is
// deliberately no built-in fallback: a missing or malformed AES_KEY stops the
// process at startup instead of silently encrypting with a placeholder key.
var AesKey []byte

// MustLoadAESKey reads AES_KEY and populates AesKey. It panics when the variable is
// missing or not exactly 32 bytes, so a misconfigured deployment fails closed at boot.
func MustLoadAESKey() {
	raw := os.Getenv("AES_KEY")
	if raw == "" {
		panic("utils: AES_KEY is not set; refusing to start (AES-256 requires exactly 32 bytes)")
	}
	if len(raw) != 32 {
		panic(fmt.Sprintf("utils: AES_KEY must be exactly 32 bytes for AES-256, got %d bytes", len(raw)))
	}
	AesKey = []byte(raw)
}

// EncryptAES Use AES to encrypt the plaintext, return the encrypted Base64 encoded string
func EncryptAES(plaintext string) (string, error) {
	if len(AesKey) != 32 {
		return "", fmt.Errorf("utils: AES_KEY is not configured (must be exactly 32 bytes)")
	}

	// Create a cipher.Block instance
	block, err := aes.NewCipher(AesKey)
	if err != nil {
		return "", err
	}

	// Convert the plaintext to a byte array
	plaintextBytes := []byte(plaintext)

	// Pad the data
	paddedPlaintext := pad(plaintextBytes, block.BlockSize())

	// Initialize the IV
	iv := make([]byte, block.BlockSize())
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	// Create a CBC mode encryptor
	ciphertext := make([]byte, len(paddedPlaintext))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedPlaintext)

	// Append the IV to the beginning of the ciphertext
	ciphertext = append(iv, ciphertext...)

	// Return the encrypted Base64 encoded ciphertext
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAES Decrypt the ciphertext, return the plaintext string
func DecryptAES(ciphertextBase64 string) (string, error) {
	// Decode the Base64 encoded ciphertext
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextBase64)
	if err != nil {
		return "", err
	}

	if len(AesKey) != 32 {
		return "", fmt.Errorf("utils: AES_KEY is not configured (must be exactly 32 bytes)")
	}

	// Create a cipher.Block instance
	block, err := aes.NewCipher(AesKey)
	if err != nil {
		return "", err
	}

	// Extract the IV (first 16 bytes)
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	// Create a CBC decryptor
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// Remove the padding characters
	plaintext = pkcs7Unpad(plaintext, block.BlockSize())

	// Return the decrypted plaintext string
	return string(plaintext), nil
}

// pad Use PKCS#7 to pad the data, ensure the length is a multiple of the block size
func pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padded := make([]byte, len(data)+padding)
	copy(padded, data)
	for i := len(data); i < len(padded); i++ {
		padded[i] = byte(padding)
	}
	return padded
}

// pkcs7Unpad Remove PKCS#7 padding
func pkcs7Unpad(data []byte, blockSize int) []byte {
	padding := data[len(data)-1]
	if padding < 1 || padding > byte(blockSize) {
		return nil
	}
	for i := 0; i < int(padding); i++ {
		if data[len(data)-i-1] != padding {
			return nil
		}
	}
	return data[:len(data)-int(padding)]
}
