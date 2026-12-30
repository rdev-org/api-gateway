package routers

import (
	"net/http"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

type Router struct {
}

func NewRouter(r Router) *Router {
	return &Router{}
}

func (rt *Router) RegisterRoutes() *chi.Mux {
	router := chi.NewRouter()

	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Heartbeat("/health"))

	router.Route("/api/v1", func(subRouter chi.Router) {
		// can add /sample for viewing of pages
		subRouter.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Hello world!"))
		})
	})

	return router
}
