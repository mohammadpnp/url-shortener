package repositories

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/domain/entities"
)

type URLRepository interface {
	Save(ctx context.Context, shortURL entities.ShortURL) error
	GetByCode(ctx context.Context, code string) (entities.ShortURL, error)
}
