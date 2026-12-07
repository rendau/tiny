package model

import (
	"time"

	domainModel "github.com/rendau/tiny/internal/domain/apikey/model"
)

type Upsert struct {
	PKId  int64
	NewId int64 // id новой записи, заполняется в Create через RETURNING

	CreatedAt  *time.Time
	ModifiedAt *time.Time
	Name       *string
	KeyHash    *string
	RevokedAt  *time.Time
}

func (m *Upsert) CreateColumnMap() map[string]any {
	result := make(map[string]any, 5)
	if m.CreatedAt != nil {
		result["created_at"] = *m.CreatedAt
	}
	if m.ModifiedAt != nil {
		result["modified_at"] = *m.ModifiedAt
	}
	if m.Name != nil {
		result["name"] = *m.Name
	}
	if m.KeyHash != nil {
		result["key_hash"] = *m.KeyHash
	}
	if m.RevokedAt != nil {
		result["revoked_at"] = *m.RevokedAt
	}
	return result
}

func (m *Upsert) UpdateColumnMap() map[string]any {
	return m.CreateColumnMap()
}

func (m *Upsert) PKColumnMap() map[string]any {
	return map[string]any{"id": m.PKId}
}

// ReturningColumnMap — Create использует RETURNING id, чтобы вернуть id новой записи
func (m *Upsert) ReturningColumnMap() map[string]any {
	return map[string]any{"id": &m.NewId}
}

// DTO

func DecodeUpsert(v *domainModel.Edit) *Upsert {
	return &Upsert{
		CreatedAt:  v.CreatedAt,
		ModifiedAt: v.ModifiedAt,
		Name:       v.Name,
		KeyHash:    v.KeyHash,
		RevokedAt:  v.RevokedAt,
	}
}
