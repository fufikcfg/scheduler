package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"go.uber.org/zap"
)

func TestAuth(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	tests := []struct {
		name       string
		key        string
		allow      []string
		token      string
		remoteAddr string
		want       int
	}{
		{
			name:       "empty key rejects everyone",
			remoteAddr: "127.0.0.1:1234",
			token:      "anything",
			want:       http.StatusUnauthorized,
		},
		{
			name:       "missing token",
			key:        "secret",
			allow:      []string{"127.0.0.1"},
			remoteAddr: "127.0.0.1:1234",
			want:       http.StatusUnauthorized,
		},
		{
			name:       "wrong token",
			key:        "secret",
			allow:      []string{"127.0.0.1"},
			token:      "other",
			remoteAddr: "127.0.0.1:1234",
			want:       http.StatusUnauthorized,
		},
		{
			name:       "empty allowlist",
			key:        "secret",
			token:      "secret",
			remoteAddr: "127.0.0.1:1234",
			want:       http.StatusForbidden,
		},
		{
			name:       "ip not in allowlist",
			key:        "secret",
			allow:      []string{"10.0.0.8"},
			token:      "secret",
			remoteAddr: "127.0.0.1:1234",
			want:       http.StatusForbidden,
		},
		{
			name:       "token and ip match",
			key:        "secret",
			allow:      []string{"127.0.0.1"},
			token:      "secret",
			remoteAddr: "127.0.0.1:1234",
			want:       http.StatusNoContent,
		},
		{
			name:       "allowlist ignores surrounding spaces",
			key:        "secret",
			allow:      []string{"  127.0.0.1  "},
			token:      "secret",
			remoteAddr: "127.0.0.1:9",
			want:       http.StatusNoContent,
		},
		{
			name:       "cidr allows address inside prefix",
			key:        "secret",
			allow:      []string{"10.0.0.0/8"},
			token:      "secret",
			remoteAddr: "10.11.12.13:8080",
			want:       http.StatusNoContent,
		},
		{
			name:       "cidr allows boundary address",
			key:        "secret",
			allow:      []string{"10.0.0.0/8"},
			token:      "secret",
			remoteAddr: "10.0.0.1:8080",
			want:       http.StatusNoContent,
		},
		{
			name:       "cidr rejects other subnet",
			key:        "secret",
			allow:      []string{"10.0.0.0/8"},
			token:      "secret",
			remoteAddr: "192.168.1.5:8080",
			want:       http.StatusForbidden,
		},
		{
			name:       "ipv6 loopback allowed",
			key:        "secret",
			allow:      []string{"::1"},
			token:      "secret",
			remoteAddr: "[::1]:1234",
			want:       http.StatusNoContent,
		},
		{
			name:       "ipv4-mapped ipv6 matches ipv4 entry",
			key:        "secret",
			allow:      []string{"127.0.0.1"},
			token:      "secret",
			remoteAddr: "[::ffff:127.0.0.1]:1234",
			want:       http.StatusNoContent,
		},
		{
			name:       "invalid entries are ignored",
			key:        "secret",
			allow:      []string{"not-an-ip", "10.0.0.0/8"},
			token:      "secret",
			remoteAddr: "10.1.2.3:80",
			want:       http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := middleware.Auth(tt.key, tt.allow, nopLog())(next)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.token != "" {
				req.Header.Set(middleware.PrivateTokenHeader, tt.token)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestParseAllowIPs(t *testing.T) {
	if got := middleware.ParseAllowIPs("  "); got != nil {
		t.Fatalf("blank = %#v, want nil", got)
	}
	got := middleware.ParseAllowIPs(" 127.0.0.1, ,10.0.0.8 ")
	want := []string{"127.0.0.1", "10.0.0.8"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("ParseAllowIPs = %#v, want %#v", got, want)
	}
}

func nopLog() *logger.Logger {
	return &logger.Logger{Logger: zap.NewNop()}
}
