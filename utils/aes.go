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

var AesKey []byte

func MustLoadAESKey(configuredKey string) {
	raw := os.Getenv("AES_KEY")
	if raw == "" {
		raw = configuredKey
	}
	if raw == "" {
		panic("utils: AES key is not configured; set AES_KEY or security.aes-key (AES-256 requires exactly 32 bytes)")
	}
	if len(raw) != 32 {
		panic(fmt.Sprintf("utils: AES key must be exactly 32 bytes for AES-256, got %d bytes", len(raw)))
	}
	AesKey = []byte(raw)
}

// EncryptAES Use AES to encrypt the plaintext, return the encrypted Base64 encoded string
func EncryptAES(plaintext string) (string, error) {
	if len(AesKey) != 32 {
		return "", fmt.Errorf("utils: AES_KEY is not configured (must be exactly 32 bytes)")
	}
	block, err := aes.NewCipher(AesKey)
	if err != nil {
		return "", err
	}
	plaintextBytes := []byte(plaintext)
	paddedPlaintext := pad(plaintextBytes, block.BlockSize())
	iv := make([]byte, block.BlockSize())
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	ciphertext := make([]byte, len(paddedPlaintext))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedPlaintext)
	ciphertext = append(iv, ciphertext...)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAES Decrypt the ciphertext, return the plaintext string
func DecryptAES(ciphertextBase64 string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextBase64)
	if err != nil {
		return "", err
	}
	if len(AesKey) != 32 {
		return "", fmt.Errorf("utils: AES_KEY is not configured (must be exactly 32 bytes)")
	}
	block, err := aes.NewCipher(AesKey)
	if err != nil {
		return "", err
	}
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)
	plaintext = pkcs7Unpad(plaintext, block.BlockSize())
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
