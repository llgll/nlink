package crypto

import (
	"crypto/cipher"
	"fmt"

	"golang.org/x/crypto/chacha20poly1305"
)

// ChaCha20Poly1305 AEAD加密
type ChaCha20Poly1305 struct {
	aead cipher.AEAD
}

// NewChaCha20Poly1305 创建加密实例
func NewChaCha20Poly1305(key []byte) (*ChaCha20Poly1305, error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, fmt.Errorf("create chacha20 failed: %w", err)
	}
	return &ChaCha20Poly1305{aead: aead}, nil
}

// Encrypt 加密
func (c *ChaCha20Poly1305) Encrypt(plaintext, nonce []byte) ([]byte, error) {
	if len(nonce) != c.aead.NonceSize() {
		return nil, fmt.Errorf("invalid nonce size")
	}
	return c.aead.Seal(nil, nonce, plaintext, nil), nil
}

// Decrypt 解密
func (c *ChaCha20Poly1305) Decrypt(ciphertext, nonce []byte) ([]byte, error) {
	if len(nonce) != c.aead.NonceSize() {
		return nil, fmt.Errorf("invalid nonce size")
	}
	return c.aead.Open(nil, nonce, ciphertext, nil)
}

// NonceSize 返回nonce大小
func (c *ChaCha20Poly1305) NonceSize() int {
	return c.aead.NonceSize()
}
