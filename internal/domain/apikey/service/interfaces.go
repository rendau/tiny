package service

import (
	"context"
	"time"

	"github.com/rendau/tiny/internal/domain/apikey/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64) (*model.Main, bool, error)
	GetByHash(ctx context.Context, keyHash string) (*model.Main, bool, error)
	HasAnyActive(ctx context.Context) (bool, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Revoke(ctx context.Context, id int64, at time.Time) (bool, error)
	EnsureHashes(ctx context.Context, hashes []string) (int64, error)
	TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, minInterval time.Duration) error
}
