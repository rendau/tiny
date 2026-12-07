package apikey

import (
	"context"
	"time"

	"github.com/rendau/tiny/internal/domain/apikey/model"
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error)
	GetByHash(ctx context.Context, keyHash string) (*model.Main, bool, error)
	HasAnyActive(ctx context.Context) (bool, error)
	Create(ctx context.Context, obj *model.Edit) (*model.Created, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Revoke(ctx context.Context, id int64) error
	Seed(ctx context.Context, plainKeys, hashKeys []string) (int64, error)
}

type SessionServiceI interface {
	CtxRequireAdmin(ctx context.Context) error
}

// UsageTrackerI — фоновая запись времени последнего использования ключа (internal/service/apikeytouch)
type UsageTrackerI interface {
	Used(id int64, lastUsedAt *time.Time)
}
