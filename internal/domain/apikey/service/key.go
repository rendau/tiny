package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/rendau/tiny/internal/domain/apikey/model"
)

const (
	keyPrefix   = "tiny_"
	keyRawBytes = 32
)

// GenerateKey создаёт случайный ключ и его SHA-256 в hex (нижний регистр)
func GenerateKey() (rawKey, hashHex string, err error) {
	var buf [keyRawBytes]byte
	if _, err = rand.Read(buf[:]); err != nil {
		return "", "", fmt.Errorf("rand.Read: %w", err)
	}
	rawKey = keyPrefix + base64.RawURLEncoding.EncodeToString(buf[:])
	return rawKey, HashKey(rawKey), nil
}

// HashKey возвращает SHA-256 ключа в hex (64 знака в нижнем регистре)
func HashKey(rawKey string) string {
	sum := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(sum[:])
}

// Fingerprint — первые 8 знаков SHA-256 в hex
func Fingerprint(hashHex string) string {
	if len(hashHex) <= model.FingerprintLen {
		return hashHex
	}
	return hashHex[:model.FingerprintLen]
}

// CheckKeyHashes проверяет, что каждая непустая строка — SHA-256 в hex (64 знака).
// Значения в текст ошибки не попадают — только номер строки в списке.
func CheckKeyHashes(hashes []string) error {
	for i, v := range hashes {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if _, ok := NormalizeKeyHash(v); !ok {
			return fmt.Errorf("api key hash #%d is not a sha-256 hex string (64 hex chars)", i+1)
		}
	}
	return nil
}

// NormalizeKeyHash проверяет строку SHA-256 hex и приводит к нижнему регистру
func NormalizeKeyHash(v string) (string, bool) {
	raw, err := hex.DecodeString(strings.TrimSpace(v))
	if err != nil || len(raw) != sha256.Size {
		return "", false
	}
	return hex.EncodeToString(raw), true
}
