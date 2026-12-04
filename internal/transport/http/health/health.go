package health

import (
	"context"
	"net/http"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"go.uber.org/zap"
)

const readyTimeout = 2 * time.Second

type Pinger interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	db     Pinger
	logger *logger.Logger
}

func NewHandler(db Pinger, logger *logger.Logger) *Handler {
	return &Handler{db: db, logger: logger}
}

func (h *Handler) Routes() []server.Route {
	return []server.Route{
		{Version: "v1", Method: http.MethodGet, Path: "/health", Module: h.Health, Public: true},
		{Version: "v1", Method: http.MethodGet, Path: "/ready", Module: h.Ready, Public: true},
	}
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeStatus(w, http.StatusOK)
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		h.logger.Error("readiness check failed", zap.Error(err))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"status":"error","description":"database unavailable"}` + "\n"))
		return
	}
	writeStatus(w, http.StatusOK)
}

func writeStatus(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
}
