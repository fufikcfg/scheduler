package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDHeader string = "X-Request-ID"
)

type Middleware func(http.Handler) http.Handler

func GetMiddlewares(logger *logger.Logger) []Middleware {
	return []Middleware{
		GetRequestID(),
		Logger(logger),
		Recoverer(logger),
	}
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
				context.WithValue(r.Context(), RequestIDHeader, requestID),
			))
		})
	}
}

func Logger(logger *logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			defer func() {
				fields := []zap.Field{
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.String("addr", r.RemoteAddr),
					zap.Int("status", ww.Status()),
					zap.Int("bytes", ww.BytesWritten()),
					zap.Duration("duration", time.Since(start)),
				}

				if ReqID := middleware.GetReqID(r.Context()); ReqID != "" {
					fields = append(fields, zap.String("request_id", ReqID))
				}

				switch {
				case ww.Status() >= 500:
					logger.Error("server error", fields...)
				case ww.Status() >= 400:
					logger.Warn("client warn", fields...)
				default:
					logger.Debug("client handled", fields...)
				}
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

func Recoverer(logger *logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered",
						zap.String("path", r.URL.Path),
						zap.String("method", r.Method),
						zap.Any("panic", err),
						zap.Stack("stack"),
					)
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()
		})
	}
}
