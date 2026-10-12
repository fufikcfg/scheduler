package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"go.uber.org/zap"
)

type Server struct {
	config          Config
	apiConfig       APIConfig
	logger          *logger.Logger
	router          *Router
	server          *http.Server
	shutdownTimeout time.Duration
}

func NewServer(
	config Config,
	apiConfig APIConfig,
	logger *logger.Logger,
	auth middleware.AuthConfig,
) *Server {
	router := NewRouter(
		"api",
		middleware.BaseMiddlewares(logger),
		middleware.AuthMiddleware(logger, auth),
	)
	timeout, _ := config.ShutdownTimeoutDuration()
	addr := config.ListenAddr()
	return &Server{
		config:          config,
		apiConfig:       apiConfig,
		logger:          logger,
		router:          router,
		shutdownTimeout: timeout,
		server: &http.Server{
			Addr:              addr,
			Handler:           router,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

func (s *Server) Router() *Router {
	return s.router
}

func (s *Server) APIConfig() APIConfig {
	return s.apiConfig
}

func (s *Server) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		s.logger.Info("shutting down server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("failed to shutdown server", zap.Error(err))
		}
	}()

	s.logger.Info("starting server",
		zap.String("addr", s.server.Addr),
		zap.Int("routes", len(s.router.Routes())),
	)
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}
