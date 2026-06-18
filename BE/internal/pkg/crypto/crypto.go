package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	gcm cipher.AEAD
}

func NewService(aesKey string) (*Service, error) {
	key, err := decodeKey(aesKey)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Service{gcm: gcm}, nil
}

func decodeKey(raw string) ([]byte, error) {
	if len(raw) == 64 {
		if k, err := hex.DecodeString(raw); err == nil && len(k) == 32 {
			return k, nil
		}
	}
	if len(raw) == 32 {
		return []byte(raw), nil
	}
	return nil, errors.New("aes key must be 32 bytes or 64 hex chars")
}

func (s *Service) Encrypt(plain string) (string, error) {
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := s.gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (s *Service) Decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	nonceSize := s.gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plain, err := s.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func MaskIDCard(idCard string) string {
	if len(idCard) <= 10 {
		return strings.Repeat("*", len(idCard))
	}
	mid := len(idCard) - 10
	return idCard[:6] + strings.Repeat("*", mid) + idCard[len(idCard)-4:]
}

// MaskBankCard 保留前 6 位与后 4 位，中间以 * 脱敏（如 622202****0000）。
func MaskBankCard(card string) string {
	if len(card) <= 10 {
		return strings.Repeat("*", len(card))
	}
	mid := len(card) - 10
	return card[:6] + strings.Repeat("*", mid) + card[len(card)-4:]
}

func (s *Service) EncryptFloat(v float64) (string, error) {
	return s.Encrypt(formatFloat(v))
}

func (s *Service) DecryptFloat(enc string) (float64, error) {
	plain, err := s.Decrypt(enc)
	if err != nil {
		return 0, err
	}
	return parseFloat(plain)
}
