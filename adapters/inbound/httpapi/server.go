package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	countersapi "lesson/adapters/inbound/httpapi/counters"
	"lesson/app"
)

type Server struct {
	Router chi.Router
}

func NewServer(uc app.UseCases) *Server {
	r := chi.NewRouter()

	// Глобальные middleware: request-id, recover, логгер, компрессия.
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(middleware.Compress(5))

	// Health (примитив)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Модуль "counters": свой контроллер и, при желании, свои middleware
	counters := countersapi.New(uc)
	r.Route("/counters", counters.Routes)

	return &Server{Router: r}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Router.ServeHTTP(w, r)
}
