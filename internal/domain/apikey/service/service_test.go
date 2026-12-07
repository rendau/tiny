package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	"github.com/rendau/tiny/internal/errs"
)

type stubRepo struct {
	created      *model.Edit
	updatedId    int64
	updated      *model.Edit
	revokeFound  bool
	ensuredInput []string
}

func (r *stubRepo) List(context.Context, *model.ListReq) ([]*model.Main, int64, error) {
	return nil, 0, nil
}
func (r *stubRepo) Get(context.Context, int64) (*model.Main, bool, error) { return nil, false, nil }
func (r *stubRepo) GetByHash(context.Context, string) (*model.Main, bool, error) {
	return nil, false, nil
}
func (r *stubRepo) HasAnyActive(context.Context) (bool, error) { return false, nil }
func (r *stubRepo) Create(_ context.Context, obj *model.Edit) (int64, error) {
	r.created = obj
	return 7, nil
}
func (r *stubRepo) Update(_ context.Context, id int64, obj *model.Edit) error {
	r.updatedId = id
	r.updated = obj
	return nil
}
func (r *stubRepo) Revoke(context.Context, int64, time.Time) (bool, error) {
	return r.revokeFound, nil
}
func (r *stubRepo) EnsureHashes(_ context.Context, hashes []string) (int64, error) {
	r.ensuredInput = hashes
	return int64(len(hashes)), nil
}
func (r *stubRepo) TouchLastUsed(context.Context, int64, time.Time, time.Duration) error {
	return nil
}

func TestCheckKeyHashes(t *testing.T) {
	hash := HashKey("key-by-hash")

	require.NoError(t, CheckKeyHashes([]string{hash, "", " " + strings.ToUpper(hash) + " "}))
	require.Error(t, CheckKeyHashes([]string{hash, "not-a-hash"}))
	require.Error(t, CheckKeyHashes([]string{hash[:62]}), "короткая строка — не хеш")

	err := CheckKeyHashes([]string{"secret-plain-value"})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret-plain-value", "значение не попадает в текст ошибки")
}

func TestCreateGeneratesKeyAndStoresOnlyHash(t *testing.T) {
	repo := &stubRepo{}
	svc := New(repo)

	created, err := svc.Create(context.Background(), &model.Edit{Name: new("1C")})
	require.NoError(t, err)
	assert.Equal(t, int64(7), created.Id)
	assert.True(t, strings.HasPrefix(created.Key, keyPrefix))
	assert.Equal(t, HashKey(created.Key), *repo.created.KeyHash)
	assert.Equal(t, (*repo.created.KeyHash)[:model.FingerprintLen], created.Fingerprint)
	assert.Equal(t, "1C", *repo.created.Name)
	assert.Nil(t, repo.created.ModifiedAt)
}

func TestUpdateOnlyTouchesNameAndModifiedAt(t *testing.T) {
	repo := &stubRepo{}
	svc := New(repo)

	now := time.Now()
	err := svc.Update(context.Background(), 5, &model.Edit{
		Name:      new("delivery"),
		KeyHash:   new("tampered"),
		RevokedAt: &now,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(5), repo.updatedId)
	assert.Equal(t, "delivery", *repo.updated.Name)
	assert.NotNil(t, repo.updated.ModifiedAt)
	assert.Nil(t, repo.updated.KeyHash)
	assert.Nil(t, repo.updated.RevokedAt)
}

func TestRevokeNotFound(t *testing.T) {
	svc := New(&stubRepo{revokeFound: false})
	assert.ErrorIs(t, svc.Revoke(context.Background(), 99), errs.ObjectNotFound)

	svcFound := New(&stubRepo{revokeFound: true})
	assert.NoError(t, svcFound.Revoke(context.Background(), 1))
}

func TestSeedDedupAndNormalize(t *testing.T) {
	repo := &stubRepo{}
	svc := New(repo)

	hash1 := HashKey("plain-1")
	hash2 := HashKey("from-hash")

	added, err := svc.Seed(
		context.Background(),
		[]string{" plain-1 ", "", "plain-1"},
		[]string{" " + strings.ToUpper(hash1) + " ", strings.ToUpper(hash2), ""},
	)
	require.NoError(t, err)
	assert.Equal(t, int64(2), added)
	assert.Equal(t, []string{hash1, hash2}, repo.ensuredInput)

	_, err = svc.Seed(context.Background(), []string{"ok"}, []string{"bad-hash"})
	require.Error(t, err)
}
