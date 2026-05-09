package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// KeyManager 设备密钥管理
type KeyManager struct {
	privateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
}

// NewKeyManager 创建密钥管理器
func NewKeyManager() (*KeyManager, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key failed: %w", err)
	}
	return &KeyManager{
		privateKey: priv,
		PublicKey:  pub,
	}, nil
}

// LoadKeyManager 从字节加载密钥
func LoadKeyManager(privateKeyBytes []byte) (*KeyManager, error) {
	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size")
	}
	priv := ed25519.PrivateKey(privateKeyBytes)
	return &KeyManager{
		privateKey: priv,
		PublicKey:  priv.Public().(ed25519.PublicKey),
	}, nil
}

// Sign 签名
func (m *KeyManager) Sign(message []byte) []byte {
	return ed25519.Sign(m.privateKey, message)
}

// Verify 验证签名
func (m *KeyManager) Verify(message, signature []byte) bool {
	return ed25519.Verify(m.PublicKey, message, signature)
}

// PrivateKeyBytes 获取私钥字节
func (m *KeyManager) PrivateKeyBytes() []byte {
	return []byte(m.privateKey)
}

// PublicKeyBase64 获取Base64编码的公钥
func (m *KeyManager) PublicKeyBase64() string {
	return base64.StdEncoding.EncodeToString(m.PublicKey)
}
