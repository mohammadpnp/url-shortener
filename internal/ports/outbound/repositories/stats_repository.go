package repositories

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/domain/entities"
)

type StatsRepository interface {
	Save(ctx context.Context, stats entities.Stats) error
	GetByShortURL(ctx context.Context, shortURLID string) (entities.Stats, error)
}
