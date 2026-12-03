// Package health — ручки мониторинга /health и /ready. Они живут вне
// tasks-модуля: проверяют процесс и БД, а не задачи. Обе публичные
// (Route.Public — Auth не вешается), но проходят базовые middleware
// (request-id, логирование).
//
// Пути версионируются вместе с остальным API (/api/v1/health,
// /api/v1/ready) — Router строит путь как /{prefix}/{version}{path},
// отдельного механизма «вне версии» у него нет.
//
// Ответы намеренно без стандартного envelope ({"status":"success",…}):
// health-пробы парсятся оркестраторами и балансировщиками, им нужен
// минимальный предсказуемый контракт.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/server"
	"go.uber.org/zap"
)

// readyTimeout — потолок пинга БД: readiness-проба не должна висеть.
const readyTimeout = 2 * time.Second

// Pinger — минимум, который нужен readiness-пробе. *pool.ConnectionPool
// удовлетворяет через встроенный *pgxpool.Pool.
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

// Health — liveness: процесс жив и обслуживает HTTP. Зависимости не
// проверяются: по этой ручке оркестратор решает, перезапускать ли процесс.
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeStatus(w, http.StatusOK)
}

// Ready — readiness: процесс готов принимать трафик, т.е. БД доступна.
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
