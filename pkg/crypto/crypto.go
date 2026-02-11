package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	SaltSize   = 32
	KeySize    = 32
	NonceSize  = 12
	Time       = 1
	Memory     = 64 * 1024
	Threads    = 4
)

type CryptoHandler struct {
	key []byte
}

func NewCryptoHandler(password string, salt []byte) (*CryptoHandler, error) {
	key := argon2.IDKey([]byte(password), salt, Time, Memory, Threads, KeySize)
	return &CryptoHandler{key: key}, nil
}

func (c *CryptoHandler) Encrypt(plaintext string) (ciphertext, nonce []byte, err error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}

	nonce = make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}

	ciphertext = gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return ciphertext, nonce, nil
}

func (c *CryptoHandler) Decrypt(ciphertext, nonce []byte) (string, error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

func GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	return salt, nil
}

func HashPassword(password string, salt []byte) string {
	hash := argon2.IDKey([]byte(password), salt, Time, Memory, Threads, KeySize)
	return base64.StdEncoding.EncodeToString(hash)
}

func VerifyPassword(password, expectedHash string, salt []byte) bool {
	hash := HashPassword(password, salt)
	return hash == expectedHash
}

func DeriveKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, Time, Memory, Threads, KeySize)
}

func GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
