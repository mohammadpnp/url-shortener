package auth

import "context"

type TokenManager interface {
	Issue(ctx context.Context, subject string, claims map[string]string) (string, error)
	Verify(ctx context.Context, token string) (map[string]string, error)
}
