package routers

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rdev-org/api-gateway/handler/users"
	pb "github.com/rdev-org/contracts/pb/users"
)

type Router struct {
	Authentication pb.AuthenticationClient
}

func NewRouter(r *Router) *Router {
	return &Router{
		Authentication: r.Authentication,
	}
}

func (rt *Router) RegisterRoutes() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(sub chi.Router) {
		rt.RegisterAuthenticationRoutes(sub)
	})

	return r
}

func (rt *Router) RegisterAuthenticationRoutes(r chi.Router) {
	if rt.Authentication == nil {
		log.Println("[Router] warning: authentication client is nil; skipping /login route")
		return
	}

	h, err := users.NewAuthenticationHandler(rt.Authentication)
	if err != nil {
		log.Printf("[Router] failed to init authentication handler: %v", err)
		return
	}

	r.Post("/login", h.Login)
}
