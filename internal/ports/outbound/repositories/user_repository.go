package repositories

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, user entities.User) error
	GetByID(ctx context.Context, id string) (entities.User, error)
}
