package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"go.uber.org/zap"
)

type Server struct {
	apiConfig       APIConfig
	logger          *logger.Logger
	router          *Router
	server          *http.Server
	listener        net.Listener
	shutdownTimeout time.Duration
}

func NewServer(
	cfg config.ServerConfig,
	apiConfig APIConfig,
	logger *logger.Logger,
	auth middleware.AuthConfig,
) *Server {
	router := NewRouter(
		"api",
		middleware.BaseMiddlewares(logger),
		middleware.AuthMiddleware(logger, auth),
	)
	return &Server{
		apiConfig:       apiConfig,
		logger:          logger,
		router:          router,
		shutdownTimeout: cfg.ShutdownTimeout,
		server: &http.Server{
			Addr:              cfg.ListenAddr(),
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

func (s *Server) Listen() error {
	ln, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}
	s.listener = ln
	return nil
}

func (s *Server) Run(ctx context.Context) error {
	if s.listener == nil {
		if err := s.Listen(); err != nil {
			return err
		}
	}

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
	if err := s.server.Serve(s.listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed to start server: %w", err)
	}
	return nil
}
