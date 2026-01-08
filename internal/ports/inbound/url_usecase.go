package inbound

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/application/url"
)

type URLUsecase interface {
	Create(ctx context.Context, req url.CreateShortURLRequest) (url.CreateShortURLResponse, error)
	Resolve(ctx context.Context, code string) (url.ResolveURLResponse, error)
}
