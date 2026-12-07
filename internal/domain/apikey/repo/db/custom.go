package db

import (
	"context"
	"fmt"
	"time"

	"github.com/rendau/mobone/v2"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	repoModel "github.com/rendau/tiny/internal/domain/apikey/repo/db/model"
)

var allowedSortFields = map[string]string{
	"id":           "id",
	"created_at":   "created_at",
	"name":         "name",
	"last_used_at": "last_used_at",
	"revoked_at":   "revoked_at",
}

func (r *Repo) getConditions(pars *model.ListReq) (map[string]any, map[string][]any) {
	conditions := make(map[string]any)
	conditionExps := make(map[string][]any, 1)

	if pars == nil {
		return conditions, conditionExps
	}

	if pars.Revoked != nil {
		if *pars.Revoked {
			conditionExps["revoked_at is not null"] = nil
		} else {
			conditionExps["revoked_at is null"] = nil
		}
	}

	return conditions, conditionExps
}

func (r *Repo) GetByHash(ctx context.Context, keyHash string) (*model.Main, bool, error) {
	items := make([]*repoModel.Select, 0, 1)
	_, err := r.ModelStore.List(ctx, mobone.ListParams{
		Conditions: map[string]any{"key_hash": keyHash},
		PageSize:   1,
	}, func(add bool) mobone.ListModelI {
		item := &repoModel.Select{}
		if add {
			items = append(items, item)
		}
		return item
	})
	if err != nil {
		return nil, false, fmt.Errorf("ModelStore.List: %w", err)
	}
	if len(items) == 0 {
		return nil, false, nil
	}
	return repoModel.EncodeSelect(items[0], 0), true, nil
}

// EnsureHashes дописывает хеши, которых ещё нет в таблице; существующие (в том числе отозванные
// и подписанные) не трогает
func (r *Repo) EnsureHashes(ctx context.Context, hashes []string) (int64, error) {
	if len(hashes) == 0 {
		return 0, nil
	}
	tag, err := r.Con.Exec(
		ctx,
		`insert into api_key (key_hash) select unnest($1::text[]) on conflict (key_hash) do nothing`,
		hashes,
	)
	if err != nil {
		return 0, fmt.Errorf("insert api_key hashes: %w", err)
	}
	return tag.RowsAffected(), nil
}

// Revoke помечает ключ отозванным; повторный вызов не перезаписывает исходное время отзыва
func (r *Repo) Revoke(ctx context.Context, id int64, at time.Time) (bool, error) {
	tag, err := r.Con.Exec(
		ctx,
		`update api_key
		 set revoked_at = coalesce(revoked_at, $2),
		     modified_at = case when revoked_at is null then $2 else modified_at end
		 where id = $1`,
		id, at,
	)
	if err != nil {
		return false, fmt.Errorf("revoke api_key: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// TouchLastUsed обновляет время последнего использования, если прошло не меньше minInterval
func (r *Repo) TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, minInterval time.Duration) error {
	_, err := r.Con.Exec(
		ctx,
		`update api_key
		 set last_used_at = $2
		 where id = $1
		   and (last_used_at is null or last_used_at <= $3)`,
		id, usedAt, usedAt.Add(-minInterval),
	)
	if err != nil {
		return fmt.Errorf("touch api_key last_used_at: %w", err)
	}
	return nil
}

func (r *Repo) HasAnyActive(ctx context.Context) (bool, error) {
	var exists bool
	if err := r.Con.QueryRow(ctx, `select exists(select 1 from api_key where revoked_at is null)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("select exists active api_key: %w", err)
	}
	return exists, nil
}
