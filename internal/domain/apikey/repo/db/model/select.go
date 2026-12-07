package model

import (
	"time"

	domainModel "github.com/rendau/tiny/internal/domain/apikey/model"
)

type Select struct {
	Id         int64
	CreatedAt  time.Time
	ModifiedAt time.Time
	Name       string
	KeyHash    string
	LastUsedAt *time.Time
	RevokedAt  *time.Time
}

func (m *Select) ListColumnMap() map[string]any {
	return map[string]any{
		"id":           &m.Id,
		"created_at":   &m.CreatedAt,
		"modified_at":  &m.ModifiedAt,
		"name":         &m.Name,
		"key_hash":     &m.KeyHash,
		"last_used_at": &m.LastUsedAt,
		"revoked_at":   &m.RevokedAt,
	}
}

func (m *Select) PKColumnMap() map[string]any {
	return map[string]any{"id": m.Id}
}

// DefaultSortColumns — действующие сверху, отозванные ниже; внутри группы новые первыми
func (m *Select) DefaultSortColumns() []string {
	return []string{"revoked_at is not null", "created_at desc", "id desc"}
}

// DTO

func EncodeSelect(v *Select, _ int) *domainModel.Main {
	return &domainModel.Main{
		Id:         v.Id,
		CreatedAt:  v.CreatedAt,
		ModifiedAt: v.ModifiedAt,
		Name:       v.Name,
		KeyHash:    v.KeyHash,
		LastUsedAt: v.LastUsedAt,
		RevokedAt:  v.RevokedAt,
	}
}
