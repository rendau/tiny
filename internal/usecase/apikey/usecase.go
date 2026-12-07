package apikey

import (
	"context"
	"fmt"
	"strings"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	"github.com/rendau/tiny/internal/errs"
	"github.com/rendau/tiny/internal/util"
)

type Usecase struct {
	svc          ServiceI
	sessionSvc   SessionServiceI
	usageTracker UsageTrackerI
}

func New(svc ServiceI, sessionSvc SessionServiceI, usageTracker UsageTrackerI) *Usecase {
	return &Usecase{
		svc:          svc,
		sessionSvc:   sessionSvc,
		usageTracker: usageTracker,
	}
}

func (u *Usecase) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	if err := u.sessionSvc.CtxRequireAdmin(ctx); err != nil {
		return nil, 0, err
	}
	if err := util.RequirePageSize(pars.ListParams, 0); err != nil {
		return nil, 0, err
	}
	items, tCount, err := u.svc.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("svc.List: %w", err)
	}
	return items, tCount, nil
}

func (u *Usecase) Get(ctx context.Context, id int64) (*model.Main, error) {
	if err := u.sessionSvc.CtxRequireAdmin(ctx); err != nil {
		return nil, err
	}
	if id == 0 {
		return nil, errs.IdRequired
	}
	result, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	return result, nil
}

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (*model.Created, error) {
	if err := u.sessionSvc.CtxRequireAdmin(ctx); err != nil {
		return nil, err
	}
	normalizeEdit(obj)
	created, err := u.svc.Create(ctx, obj)
	if err != nil {
		return nil, fmt.Errorf("svc.Create: %w", err)
	}
	return created, nil
}

func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit) error {
	if err := u.sessionSvc.CtxRequireAdmin(ctx); err != nil {
		return err
	}
	if id == 0 {
		return errs.IdRequired
	}
	normalizeEdit(obj)
	if err := u.svc.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}
	return nil
}

func (u *Usecase) Revoke(ctx context.Context, id int64) error {
	if err := u.sessionSvc.CtxRequireAdmin(ctx); err != nil {
		return err
	}
	if id == 0 {
		return errs.IdRequired
	}
	if err := u.svc.Revoke(ctx, id); err != nil {
		return fmt.Errorf("svc.Revoke: %w", err)
	}
	return nil
}

// Seed подтягивает стартовые ключи из переменных окружения при запуске сервиса
func (u *Usecase) Seed(ctx context.Context, plainKeys, hashKeys []string) (int64, error) {
	added, err := u.svc.Seed(ctx, plainKeys, hashKeys)
	if err != nil {
		return 0, fmt.Errorf("svc.Seed: %w", err)
	}
	return added, nil
}

func (u *Usecase) HasAnyActive(ctx context.Context) (bool, error) {
	ok, err := u.svc.HasAnyActive(ctx)
	if err != nil {
		return false, fmt.Errorf("svc.HasAnyActive: %w", err)
	}
	return ok, nil
}

// Verify проверяет SHA-256 хеш ключа для публичного /rest/* и отмечает время использования в фоне
func (u *Usecase) Verify(ctx context.Context, keyHash string) (bool, error) {
	item, found, err := u.svc.GetByHash(ctx, keyHash)
	if err != nil {
		return false, fmt.Errorf("svc.GetByHash: %w", err)
	}
	if !found || item.IsRevoked() {
		return false, nil
	}
	if u.usageTracker != nil {
		u.usageTracker.Used(item.Id, item.LastUsedAt)
	}
	return true, nil
}

func normalizeEdit(obj *model.Edit) {
	if obj.Name != nil {
		obj.Name = new(strings.TrimSpace(*obj.Name))
	}
}
