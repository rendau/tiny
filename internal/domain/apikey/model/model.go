package model

import (
	"time"

	commonModel "github.com/rendau/tiny/internal/domain/common/model"
)

// FingerprintLen — длина отпечатка ключа (первые 8 знаков SHA-256 в hex, как в журнале /rest/*)
const FingerprintLen = 8

// Main — ключ доступа к публичному API (/rest/*, заголовок X-Api-Key)
type Main struct {
	Id         int64
	CreatedAt  time.Time
	ModifiedAt time.Time
	Name       string
	KeyHash    string // SHA-256 в hex (64 знака); наружу не отдаётся
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

func (m *Main) Fingerprint() string {
	if len(m.KeyHash) <= FingerprintLen {
		return m.KeyHash
	}
	return m.KeyHash[:FingerprintLen]
}

func (m *Main) IsRevoked() bool {
	return m.RevokedAt != nil
}

// Edit — мутация (partial create/update)
type Edit struct {
	CreatedAt  *time.Time
	ModifiedAt *time.Time
	Name       *string
	KeyHash    *string
	RevokedAt  *time.Time
}

// Created — результат создания: открытый ключ возвращается один раз
type Created struct {
	Id          int64
	Key         string
	Fingerprint string
}

// ListReq — параметры выборки
type ListReq struct {
	commonModel.ListParams

	Revoked *bool
}
