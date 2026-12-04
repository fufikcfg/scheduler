package middleware

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/response"
	"go.uber.org/zap"
)

const PrivateTokenHeader = "X-PRIVATE-TOKEN"

// ipAllowlist — распарсенный APP_ALLOW_IP: точные адреса и CIDR-префиксы.
type ipAllowlist struct {
	exact    map[netip.Addr]struct{}
	prefixes []netip.Prefix
}

func parseIPAllowlist(allowIPs []string, log *logger.Logger) ipAllowlist {
	list := ipAllowlist{exact: make(map[netip.Addr]struct{}, len(allowIPs))}
	for _, entry := range allowIPs {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(entry); err == nil {
			list.prefixes = append(list.prefixes, prefix.Masked())
			continue
		}
		if addr, err := netip.ParseAddr(entry); err == nil {
			list.exact[addr.Unmap()] = struct{}{}
			continue
		}
		log.Warn("ignoring invalid entry in ip allowlist", zap.String("entry", entry))
	}
	return list
}

func (l ipAllowlist) empty() bool {
	return len(l.exact) == 0 && len(l.prefixes) == 0
}

func (l ipAllowlist) contains(addr netip.Addr) bool {
	if _, ok := l.exact[addr]; ok {
		return true
	}
	for _, prefix := range l.prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func Auth(apiKey string, allowIPs []string, log *logger.Logger) Middleware {
	allowed := parseIPAllowlist(allowIPs, log)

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

			if allowed.empty() {
				resp.Error(apperr.ErrForbidden, "ip allowlist is empty")
				return
			}

			addr, ok := clientAddr(r)
			if !ok || !allowed.contains(addr) {
				resp.Error(apperr.ErrForbidden, "ip is not allowed")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// clientAddr извлекает IP клиента из RemoteAddr; Unmap приводит
// IPv4-mapped IPv6 (::ffff:127.0.0.1) к IPv4, чтобы совпадать с allowlist.
func clientAddr(r *http.Request) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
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
