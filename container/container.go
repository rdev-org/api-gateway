package container

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/go-chi/chi/v5"
	"github.com/rdev-org/api-gateway/config"
	"github.com/rdev-org/api-gateway/routers"
	"github.com/rdev-org/api-gateway/service"
)

type Container struct {
	Host    string
	Port    string
	Routes  *chi.Mux
	userSvc *service.UserService
}

func NewContainer(ctx context.Context, cfg *config.Config) (*Container, error) {
	userSvc, err := service.NewUserService(ctx, cfg.UserGRPCAddr, service.UserServiceOptions{
		WaitForReady: true, // set true only if you want fail-fast startup checks
	})
	if err != nil {
		return nil, fmt.Errorf("init user service: %w", err)
	}

	r := routers.NewRouter(&routers.Router{
		Authentication: userSvc.Auth,
	})

	return &Container{
		Host:    cfg.Host,
		Port:    cfg.Port,
		Routes:  r.RegisterRoutes(),
		userSvc: userSvc,
	}, nil
}

func MustNewContainer(ctx context.Context, cfg *config.Config) *Container {
	c, err := NewContainer(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize container: %v", err)
	}
	return c
}

func (c *Container) Close() error {
	if c == nil || c.userSvc == nil {
		return nil
	}
	var errs []error
	if err := c.userSvc.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close user service: %w", err))
	}
	return errors.Join(errs...)
}
