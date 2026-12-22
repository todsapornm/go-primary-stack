package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go-primary-stack/internal/config"
	"go-primary-stack/internal/handler"
)

type Server struct {
	httpServer *http.Server
}

func New(cfg config.Config) *Server {
	apiHandler := handler.New(cfg.ServiceName)
	router := http.NewServeMux()

	router.HandleFunc("GET /healthz", apiHandler.Health)
	router.HandleFunc("GET /readyz", apiHandler.Ready)
	router.HandleFunc("GET /hello", apiHandler.Hello)
	router.HandleFunc("GET /api/v1/status", apiHandler.Status)

	return &Server{
		httpServer: &http.Server{
			Addr:              cfg.Address(),
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	err := s.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
