package container

import (
	"log"

	"github.com/go-chi/chi/v5"
	"github.com/rdev-org/api-gateway/config"
	"github.com/rdev-org/api-gateway/routers"
	"github.com/rdev-org/api-gateway/service"
	"google.golang.org/grpc"
)

type Container struct {
	Host     string
	Port     string
	Routes   *chi.Mux
	UserConn *grpc.ClientConn
}

func NewContainer() *Container {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	userSvc, err := service.SetUserService(cfg.UserGRPCAddr)
	if err != nil {
		log.Fatalf("failed to set user client %v", err)
	}

	routers := routers.NewRouter(routers.Router{
		Authentication: userSvc.Auth,
	})

	return &Container{
		Host:     cfg.Host,
		Port:     cfg.Port,
		Routes:   routers.RegisterRoutes(),
		UserConn: userSvc.Conn,
	}
}
