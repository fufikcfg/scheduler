package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/ctxkey"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDHeader string = "X-Request-ID"
	// ClientHeader помечает источник запроса (cli и т.п.), попадает в access-лог.
	ClientHeader string = "X-Scheduler-Client"
)

type Middleware func(http.Handler) http.Handler

type AuthConfig struct {
	APIKey   string
	AllowIPs []string
}

func BaseMiddlewares(log *logger.Logger) []Middleware {
	return []Middleware{
		GetRequestID(),
		Logger(log),
		Recoverer(log),
	}
}

func GetMiddlewares(log *logger.Logger, auth AuthConfig) []Middleware {
	return append(BaseMiddlewares(log), Auth(auth.APIKey, auth.AllowIPs, log))
}

func AuthMiddleware(log *logger.Logger, auth AuthConfig) Middleware {
	return Auth(auth.APIKey, auth.AllowIPs, log)
}

func GetRequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(RequestIDHeader)
			if requestID == "" {
				requestID = uuid.NewString()
			}
			r.Header.Set(RequestIDHeader, requestID)
			w.Header().Set(RequestIDHeader, requestID)

			next.ServeHTTP(w, r.WithContext(
				context.WithValue(r.Context(), ctxkey.RequestID, requestID),
			))
		})
	}
}

func Logger(log *logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			defer func() {
				fields := []zap.Field{
					zap.String("request_id", w.Header().Get(RequestIDHeader)),
					zap.String("proto", r.Proto),
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.String("addr", r.RemoteAddr),
					zap.String("client", requestClient(r)),
					zap.Int("status", ww.Status()),
					zap.Int("bytes", ww.BytesWritten()),
					zap.Duration("duration", time.Since(start)),
				}

				switch {
				case ww.Status() >= 500:
					log.Error("server error", fields...)
				case ww.Status() >= 400:
					log.Warn("client warn", fields...)
				default:
					log.Debug("client handled", fields...)
				}
			}()

			ctx := context.WithValue(r.Context(), ctxkey.Logger, log)
			next.ServeHTTP(ww, r.WithContext(ctx))
		})
	}
}

// requestClient возвращает метку источника запроса для access-лога:
// значение X-Scheduler-Client, либо "api", если заголовка нет.
func requestClient(r *http.Request) string {
	if client := strings.TrimSpace(r.Header.Get(ClientHeader)); client != "" {
		return client
	}
	return "api"
}

func Recoverer(log *logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic recovered",
						zap.String("path", r.URL.Path),
						zap.String("method", r.Method),
						zap.Any("panic", rec),
						zap.Stack("stack"),
					)
					asErr, ok := rec.(error)
					if !ok {
						asErr = fmt.Errorf("%v", rec)
					}
					response.NewResponse(log, w).Error(asErr, "internal server error")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
