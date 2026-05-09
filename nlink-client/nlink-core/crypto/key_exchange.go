package crypto

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
)

// KeyExchange X25519密钥交换
type KeyExchange struct {
	privateKey *ecdh.PrivateKey
	PublicKey  *ecdh.PublicKey
}

// NewKeyExchange 创建密钥交换实例
func NewKeyExchange() (*KeyExchange, error) {
	curve := ecdh.X25519()
	privateKey, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key failed: %w", err)
	}
	return &KeyExchange{
		privateKey: privateKey,
		PublicKey:  privateKey.PublicKey(),
	}, nil
}

// ComputeSharedSecret 计算共享密钥
func (k *KeyExchange) ComputeSharedSecret(remotePublicKey []byte) ([]byte, error) {
	remoteKey, err := ecdh.X25519().NewPublicKey(remotePublicKey)
	if err != nil {
		return nil, fmt.Errorf("invalid remote public key: %w", err)
	}
	sharedSecret, err := k.privateKey.ECDH(remoteKey)
	if err != nil {
		return nil, fmt.Errorf("ECDH failed: %w", err)
	}
	return sharedSecret, nil
}

// PublicKeyBytes 获取公钥字节
func (k *KeyExchange) PublicKeyBytes() []byte {
	return k.PublicKey.Bytes()
}
