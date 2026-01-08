package counter

import "context"

type ClickCounter interface {
	Incr(ctx context.Context, code string, delta int64) error
}
