package routers

import (
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/rdev-org/api-gateway/handler/users"
	pb "github.com/rdev-org/contracts/pb/users"
)

type Router struct {
	Authentication pb.AuthenticationClient
}

func NewRouter(r Router) *Router {
	return &Router{
		Authentication: r.Authentication,
	}
}

func (rt *Router) RegisterRoutes() *chi.Mux {
	router := chi.NewRouter()

	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Heartbeat("/health"))

	router.Route("/api/v1", func(subRouter chi.Router) {
		rt.RegisterAuthenticationHandler(subRouter)
	})

	return router
}

func (rt *Router) RegisterAuthenticationHandler(r chi.Router) {
	h := users.NewAuthenticationHandler(rt.Authentication)

	r.Post("/login", h.Login)
}
