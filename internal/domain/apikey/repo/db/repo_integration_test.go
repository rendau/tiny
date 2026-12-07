//go:build integration

package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	"github.com/rendau/tiny/internal/domain/apikey/repo/db"
	"github.com/rendau/tiny/internal/domain/apikey/service"
	commonModel "github.com/rendau/tiny/internal/domain/common/model"
	"github.com/rendau/tiny/internal/domain/link/linktest"
	"github.com/rendau/tiny/internal/errs"
)

func TestRepoLifecycleAndSeed(t *testing.T) {
	ctx := context.Background()
	repo := db.New(linktest.PgPool(t))
	svc := service.New(repo)

	hasActive, err := svc.HasAnyActive(ctx)
	require.NoError(t, err)
	assert.False(t, hasActive)

	// сид из env: plain + hash, повторный вызов идемпотентен
	hashEnv := service.HashKey("env-by-hash")
	added, err := svc.Seed(ctx, []string{"env-plain"}, []string{hashEnv})
	require.NoError(t, err)
	assert.Equal(t, int64(2), added)

	added, err = svc.Seed(ctx, []string{"env-plain"}, []string{hashEnv})
	require.NoError(t, err)
	assert.Equal(t, int64(0), added)

	hasActive, err = svc.HasAnyActive(ctx)
	require.NoError(t, err)
	assert.True(t, hasActive)

	// подписываем и отзываем один из env-ключей
	envItem, found, err := svc.GetByHash(ctx, service.HashKey("env-plain"))
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "", envItem.Name)
	assert.Nil(t, envItem.LastUsedAt)
	assert.Nil(t, envItem.RevokedAt)

	require.NoError(t, svc.Update(ctx, envItem.Id, &model.Edit{Name: new("Первый клиент")}))
	require.NoError(t, svc.Revoke(ctx, envItem.Id))

	revoked, _, err := svc.Get(ctx, envItem.Id, true)
	require.NoError(t, err)
	require.NotNil(t, revoked.RevokedAt)
	firstRevokedAt := *revoked.RevokedAt
	assert.Equal(t, "Первый клиент", revoked.Name)

	// повторный отзыв не перезаписывает исходное время отзыва
	time.Sleep(10 * time.Millisecond)
	require.NoError(t, svc.Revoke(ctx, envItem.Id))
	revokedAgain, _, err := svc.Get(ctx, envItem.Id, true)
	require.NoError(t, err)
	assert.True(t, revokedAgain.RevokedAt.Equal(firstRevokedAt))

	// отзыв несуществующего — object_not_found
	assert.ErrorIs(t, svc.Revoke(ctx, 999999), errs.ObjectNotFound)

	// повторный Seed не воскрешает отозванный ключ и не стирает подпись
	added, err = svc.Seed(ctx, []string{"env-plain"}, []string{hashEnv})
	require.NoError(t, err)
	assert.Equal(t, int64(0), added)
	stillRevoked, _, err := svc.Get(ctx, envItem.Id, true)
	require.NoError(t, err)
	assert.True(t, stillRevoked.IsRevoked())
	assert.Equal(t, "Первый клиент", stillRevoked.Name)

	// создание нового ключа через сервис
	created, err := svc.Create(ctx, &model.Edit{Name: new("Новый клиент")})
	require.NoError(t, err)
	assert.NotEmpty(t, created.Key)
	assert.Equal(t, service.HashKey(created.Key)[:8], created.Fingerprint)

	// TouchLastUsed: первая запись пишется, повтор раньше minInterval пропускается, после — пишется
	t1 := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	require.NoError(t, svc.TouchLastUsed(ctx, created.Id, t1, time.Minute))
	got, _, err := svc.Get(ctx, created.Id, true)
	require.NoError(t, err)
	require.NotNil(t, got.LastUsedAt)
	assert.True(t, got.LastUsedAt.Equal(t1))

	t2 := t1.Add(30 * time.Second)
	require.NoError(t, svc.TouchLastUsed(ctx, created.Id, t2, time.Minute))
	got, _, err = svc.Get(ctx, created.Id, true)
	require.NoError(t, err)
	assert.True(t, got.LastUsedAt.Equal(t1), "раньше минуты не перезаписывается")

	t3 := t1.Add(time.Minute)
	require.NoError(t, svc.TouchLastUsed(ctx, created.Id, t3, time.Minute))
	got, _, err = svc.Get(ctx, created.Id, true)
	require.NoError(t, err)
	assert.True(t, got.LastUsedAt.Equal(t3))

	// List: действующие сверху, отозванные ниже; фильтр revoked работает
	all, total, err := svc.List(ctx, &model.ListReq{
		ListParams: commonModel.ListParams{Page: 0, PageSize: 10, WithTotalCount: true},
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	require.Len(t, all, 3)
	assert.False(t, all[0].IsRevoked())
	assert.False(t, all[1].IsRevoked())
	assert.True(t, all[2].IsRevoked())
	assert.Equal(t, created.Id, all[0].Id, "новые действующие первыми")

	onlyRevoked, total, err := svc.List(ctx, &model.ListReq{
		ListParams: commonModel.ListParams{Page: 0, PageSize: 10, WithTotalCount: true},
		Revoked:    new(true),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, onlyRevoked, 1)
	assert.Equal(t, envItem.Id, onlyRevoked[0].Id)

	onlyActive, total, err := svc.List(ctx, &model.ListReq{
		ListParams: commonModel.ListParams{Page: 0, PageSize: 10, WithTotalCount: true},
		Revoked:    new(false),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, onlyActive, 2)
}
