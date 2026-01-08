package cache

import (
	"context"
	"time"
)

type URLCache interface {
	Get(ctx context.Context, code string) (string, bool)
	Set(ctx context.Context, code string, url string, ttl time.Duration) error
}
