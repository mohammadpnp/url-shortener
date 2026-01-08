package inbound

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/application/admin"
)

type AdminUsecase interface {
	ListUsers(ctx context.Context, req admin.ListUsersRequest) (admin.ListUsersResponse, error)
}
