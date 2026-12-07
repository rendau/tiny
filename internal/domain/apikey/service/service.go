package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	"github.com/rendau/tiny/internal/errs"
)

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service {
	return &Service{repoDb: repoDb}
}

func (s *Service) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	items, tCount, err := s.repoDb.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("repoDb.List: %w", err)
	}
	return items, tCount, nil
}

func (s *Service) Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error) {
	result, found, err := s.repoDb.Get(ctx, id)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	if !found {
		if errNE {
			return nil, false, errs.ObjectNotFound
		}
		return nil, false, nil
	}
	return result, true, nil
}

func (s *Service) GetByHash(ctx context.Context, keyHash string) (*model.Main, bool, error) {
	result, found, err := s.repoDb.GetByHash(ctx, keyHash)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.GetByHash: %w", err)
	}
	return result, found, nil
}

func (s *Service) HasAnyActive(ctx context.Context) (bool, error) {
	result, err := s.repoDb.HasAnyActive(ctx)
	if err != nil {
		return false, fmt.Errorf("repoDb.HasAnyActive: %w", err)
	}
	return result, nil
}

// Create выпускает случайный ключ, сохраняет только его SHA-256 и возвращает открытое значение
func (s *Service) Create(ctx context.Context, obj *model.Edit) (*model.Created, error) {
	rawKey, hashHex, err := GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("GenerateKey: %w", err)
	}

	toInsert := &model.Edit{
		Name:    obj.Name,
		KeyHash: &hashHex,
	}

	newId, err := s.repoDb.Create(ctx, toInsert)
	if err != nil {
		return nil, fmt.Errorf("repoDb.Create: %w", err)
	}
	return &model.Created{
		Id:          newId,
		Key:         rawKey,
		Fingerprint: Fingerprint(hashHex),
	}, nil
}

// Update меняет только подпись ключа; хеш и отзыв через Update не меняются
func (s *Service) Update(ctx context.Context, id int64, obj *model.Edit) error {
	toUpdate := &model.Edit{
		ModifiedAt: new(time.Now()),
		Name:       obj.Name,
	}
	if err := s.repoDb.Update(ctx, id, toUpdate); err != nil {
		return fmt.Errorf("repoDb.Update: %w", err)
	}
	return nil
}

func (s *Service) Revoke(ctx context.Context, id int64) error {
	found, err := s.repoDb.Revoke(ctx, id, time.Now())
	if err != nil {
		return fmt.Errorf("repoDb.Revoke: %w", err)
	}
	if !found {
		return errs.ObjectNotFound
	}
	return nil
}

// Seed добавляет в таблицу ключи из API_KEYS (открытым текстом) и API_KEY_HASHES (SHA-256 hex),
// которых там ещё нет. Отозванные и подписанные записи не затрагиваются.
func (s *Service) Seed(ctx context.Context, plainKeys, hashKeys []string) (int64, error) {
	if err := CheckKeyHashes(hashKeys); err != nil {
		return 0, err
	}

	hashes := make([]string, 0, len(plainKeys)+len(hashKeys))
	for _, k := range plainKeys {
		if k = strings.TrimSpace(k); k != "" {
			hashes = append(hashes, HashKey(k))
		}
	}
	for _, h := range hashKeys {
		if normalized, ok := NormalizeKeyHash(h); ok {
			hashes = append(hashes, normalized)
		}
	}

	added, err := s.repoDb.EnsureHashes(ctx, lo.Uniq(hashes))
	if err != nil {
		return 0, fmt.Errorf("repoDb.EnsureHashes: %w", err)
	}
	return added, nil
}

func (s *Service) TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, minInterval time.Duration) error {
	if err := s.repoDb.TouchLastUsed(ctx, id, usedAt, minInterval); err != nil {
		return fmt.Errorf("repoDb.TouchLastUsed: %w", err)
	}
	return nil
}
