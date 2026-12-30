package container

import (
	"log"

	"github.com/go-chi/chi/v5"
	"github.com/rdev-org/api-gateway/config"
	"github.com/rdev-org/api-gateway/routers"
)

type Container struct {
	Host   string
	Port   string
	Routes *chi.Mux
}

func NewContainer() *Container {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	routers := routers.NewRouter(routers.Router{})

	return &Container{
		Host:   cfg.Host,
		Port:   cfg.Port,
		Routes: routers.RegisterRoutes(),
	}
}
