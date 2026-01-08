package inbound

import (
	"context"

	"github.com/mohammadpnp/url-shortener/internal/application/auth"
)

type AuthUsecase interface {
	Register(ctx context.Context, req auth.RegisterRequest) (auth.AuthResponse, error)
	Login(ctx context.Context, req auth.LoginRequest) (auth.AuthResponse, error)
}
