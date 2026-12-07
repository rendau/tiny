package service

import (
	"context"
	"time"
)

type apiKeyServiceI interface {
	TouchLastUsed(ctx context.Context, id int64, usedAt time.Time, minInterval time.Duration) error
}
