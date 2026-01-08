package bootstrap

import "context"

type Container struct{}

func NewContainer() *Container {
	return &Container{}
}

func (c *Container) Shutdown(ctx context.Context) error {
	_ = ctx
	return nil
}
