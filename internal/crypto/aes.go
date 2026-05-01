package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Service provides AES-256-GCM encryption for provider credentials.
// Nonce is prepended to the ciphertext ([nonce][ciphertext+tag]) so the stored
// blob is self-contained — no separate nonce column or out-of-band storage needed.
type Service struct {
	key []byte
}

// NewService accepts a base64-encoded key so it can be passed as an env var
// without binary-encoding issues in shell and CI environments.
func NewService(base64Key string) (*Service, error) {
	key, err := base64.StdEncoding.DecodeString(base64Key)
	if err != nil {
		return nil, errors.New("crypto: invalid base64 key")
	}
	if len(key) != 32 {
		return nil, errors.New("crypto: key must be 32 bytes (256 bits)")
	}
	return &Service{key: key}, nil
}

func (s *Service) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func (s *Service) Decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(data) < ns {
		return nil, errors.New("crypto: ciphertext too short")
	}
	return gcm.Open(nil, data[:ns], data[ns:], nil)
}
