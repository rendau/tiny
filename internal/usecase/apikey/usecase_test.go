package apikey

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rendau/tiny/internal/domain/apikey/model"
	commonModel "github.com/rendau/tiny/internal/domain/common/model"
	"github.com/rendau/tiny/internal/errs"
)

type stubService struct {
	byHash map[string]*model.Main
	err    error
	lastOp string
	name   string
}

func (s *stubService) List(context.Context, *model.ListReq) ([]*model.Main, int64, error) {
	s.lastOp = "list"
	return nil, 0, s.err
}
func (s *stubService) Get(context.Context, int64, bool) (*model.Main, bool, error) {
	s.lastOp = "get"
	return &model.Main{Id: 1}, true, s.err
}
func (s *stubService) GetByHash(_ context.Context, keyHash string) (*model.Main, bool, error) {
	if s.err != nil {
		return nil, false, s.err
	}
	v, ok := s.byHash[keyHash]
	return v, ok, nil
}
func (s *stubService) HasAnyActive(context.Context) (bool, error) { return true, s.err }
func (s *stubService) Create(_ context.Context, obj *model.Edit) (*model.Created, error) {
	s.lastOp = "create"
	if obj.Name != nil {
		s.name = *obj.Name
	}
	return &model.Created{Id: 1, Key: "tiny_abc", Fingerprint: "12345678"}, s.err
}
func (s *stubService) Update(_ context.Context, _ int64, obj *model.Edit) error {
	s.lastOp = "update"
	if obj.Name != nil {
		s.name = *obj.Name
	}
	return s.err
}
func (s *stubService) Revoke(context.Context, int64) error {
	s.lastOp = "revoke"
	return s.err
}
func (s *stubService) Seed(context.Context, []string, []string) (int64, error) {
	return 0, s.err
}

type stubSession struct {
	err error
}

func (s stubSession) CtxRequireAdmin(context.Context) error { return s.err }

type stubTracker struct {
	ids []int64
}

func (t *stubTracker) Used(id int64, _ *time.Time) { t.ids = append(t.ids, id) }

func TestAdminRequired(t *testing.T) {
	uc := New(&stubService{}, stubSession{err: errs.NoPermission}, nil)
	ctx := context.Background()

	_, _, err := uc.List(ctx, &model.ListReq{ListParams: commonModel.ListParams{PageSize: 10}})
	assert.ErrorIs(t, err, errs.NoPermission)
	_, err = uc.Get(ctx, 1)
	assert.ErrorIs(t, err, errs.NoPermission)
	_, err = uc.Create(ctx, &model.Edit{})
	assert.ErrorIs(t, err, errs.NoPermission)
	assert.ErrorIs(t, uc.Update(ctx, 1, &model.Edit{}), errs.NoPermission)
	assert.ErrorIs(t, uc.Revoke(ctx, 1), errs.NoPermission)
}

func TestValidationAndTrimName(t *testing.T) {
	svc := &stubService{}
	uc := New(svc, stubSession{}, nil)
	ctx := context.Background()

	_, _, err := uc.List(ctx, &model.ListReq{})
	assert.ErrorIs(t, err, errs.IncorrectPageSize)
	_, err = uc.Get(ctx, 0)
	assert.ErrorIs(t, err, errs.IdRequired)
	assert.ErrorIs(t, uc.Update(ctx, 0, &model.Edit{}), errs.IdRequired)
	assert.ErrorIs(t, uc.Revoke(ctx, 0), errs.IdRequired)

	_, err = uc.Create(ctx, &model.Edit{Name: new("  1C prod  ")})
	require.NoError(t, err)
	assert.Equal(t, "1C prod", svc.name)

	require.NoError(t, uc.Update(ctx, 3, &model.Edit{Name: new("  delivery  ")}))
	assert.Equal(t, "delivery", svc.name)
}

func TestVerify(t *testing.T) {
	revokedAt := time.Now()
	svc := &stubService{
		byHash: map[string]*model.Main{
			"active-hash":  {Id: 10, KeyHash: "active-hash"},
			"revoked-hash": {Id: 11, KeyHash: "revoked-hash", RevokedAt: &revokedAt},
		},
	}
	tracker := &stubTracker{}
	uc := New(svc, stubSession{err: errs.NotAuthorized}, tracker)
	ctx := context.Background()

	ok, err := uc.Verify(ctx, "active-hash")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, []int64{10}, tracker.ids)

	ok, err = uc.Verify(ctx, "revoked-hash")
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, []int64{10}, tracker.ids, "отозванный ключ не отмечает last_used_at")

	ok, err = uc.Verify(ctx, "missing-hash")
	require.NoError(t, err)
	assert.False(t, ok)

	svc.err = errors.New("boom")
	ok, err = uc.Verify(ctx, "active-hash")
	require.Error(t, err)
	assert.False(t, ok)
}
