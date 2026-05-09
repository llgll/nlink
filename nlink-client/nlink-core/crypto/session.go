package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"

	"golang.org/x/crypto/hkdf"
)

// SessionKey 会话密钥
type SessionKey struct {
	Key       []byte
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Session 会话加密上下文
type Session struct {
	encryptKey *ChaCha20Poly1305
	decryptKey *ChaCha20Poly1305
	mu         sync.RWMutex
}

// NewSession 从共享密钥派生会话密钥
func NewSession(sharedSecret []byte) (*Session, error) {
	// 使用HKDF派生加密和解密密钥
	encryptKey, err := deriveKey(sharedSecret, []byte("nlink-encrypt"), 32)
	if err != nil {
		return nil, err
	}
	decryptKey, err := deriveKey(sharedSecret, []byte("nlink-decrypt"), 32)
	if err != nil {
		return nil, err
	}
	enc, err := NewChaCha20Poly1305(encryptKey)
	if err != nil {
		return nil, err
	}
	dec, err := NewChaCha20Poly1305(decryptKey)
	if err != nil {
		return nil, err
	}
	return &Session{
		encryptKey: enc,
		decryptKey: dec,
	}, nil
}

// Encrypt 加密数据
func (s *Session) Encrypt(plaintext []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	nonce := make([]byte, s.encryptKey.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	ciphertext, err := s.encryptKey.Encrypt(plaintext, nonce)
	if err != nil {
		return nil, err
	}
	return append(nonce, ciphertext...), nil
}

// Decrypt 解密数据
func (s *Session) Decrypt(data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	nonceSize := s.decryptKey.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("data too short")
	}
	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]
	return s.decryptKey.Decrypt(ciphertext, nonce)
}

func deriveKey(secret, info []byte, length int) ([]byte, error) {
	hkdf := hkdf.New(sha256.New, secret, nil, info)
	key := make([]byte, length)
	if _, err := hkdf.Read(key); err != nil {
		return nil, err
	}
	return key, nil
}
