package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"go.uber.org/zap"
)

type Server struct {
	config      Config
	logger      *logger.Logger
	router      *Router
	server      *http.Server
	middlewares []middleware.Middleware
}

func NewServer(
	config Config,
	logger *logger.Logger,
) *Server {
	router := NewRouter("api", middleware.GetMiddlewares(logger))
	return &Server{
		config: config,
		logger: logger,
		router: router,
		server: &http.Server{
			Addr:    config.Addr,
			Handler: router,
		},
	}
}

func (s *Server) Router() *Router {
	return s.router
}

func (s *Server) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		s.logger.Info("shutting down server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("failed to shutdown server", zap.Error(err))
		}
	}()

	s.logger.Info("starting server",
		zap.String("addr", s.config.Addr),
		zap.Int("routes", len(s.router.Routes())),
	)
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}
