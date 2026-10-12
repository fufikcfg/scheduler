package middleware

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
)

const PrivateTokenHeader = "X-PRIVATE-TOKEN"

func Auth(apiKey string, allowIPs []string, log *logger.Logger) Middleware {
	allowed := make(map[string]struct{}, len(allowIPs))
	for _, ip := range allowIPs {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		allowed[ip] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := response.NewResponse(log, w)

			if strings.TrimSpace(apiKey) == "" {
				resp.Error(apperr.ErrUnauthorized, "private token is not configured")
				return
			}

			got := strings.TrimSpace(r.Header.Get(PrivateTokenHeader))
			if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(apiKey)) != 1 {
				resp.Error(apperr.ErrUnauthorized, "invalid private token")
				return
			}

			if len(allowed) == 0 {
				resp.Error(apperr.ErrForbidden, "ip allowlist is empty")
				return
			}

			clientIP := clientIP(r)
			if _, ok := allowed[clientIP]; !ok {
				resp.Error(apperr.ErrForbidden, "ip is not allowed")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func ParseAllowIPs(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
