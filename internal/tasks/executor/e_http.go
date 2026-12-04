package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/apperr"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type HTTPExecutor struct {
	client *http.Client
}

type HTTPConfig struct {
	URL              string            `json:"url"`
	Method           string            `json:"method,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	Body             json.RawMessage   `json:"body,omitempty"`
	Command          string            `json:"command,omitempty"`
	Params           any               `json:"params,omitempty"`
	TimeoutSeconds   int               `json:"timeout_seconds,omitempty"`
	ExpectedStatuses []int             `json:"expected_statuses,omitempty"`
}

func NewHTTPExecutor() *HTTPExecutor {
	return &HTTPExecutor{
		client: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("stopped after 5 redirects")
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return fmt.Errorf("redirect to %s is not allowed", req.URL.Scheme)
				}
				return nil
			},
		},
	}
}

func (h *HTTPExecutor) ValidateConfig(config *string) error {
	_, err := parseHTTPConfig(config)
	return err
}

func (h *HTTPExecutor) Execute(ctx context.Context, task domain.Task) (Result, error) {
	cfg, err := parseHTTPConfig(task.Config)
	if err != nil {
		return Result{}, fmt.Errorf("task %d: %w", task.ID, err)
	}

	payload, err := cfg.payload()
	if err != nil {
		return Result{}, fmt.Errorf("task %d: %w", task.ID, err)
	}

	execCtx, cancel := context.WithTimeout(ctx, cfg.timeout())
	defer cancel()

	var body io.Reader
	if len(payload) > 0 {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(execCtx, cfg.method(), cfg.URL, body)
	if err != nil {
		return Result{}, fmt.Errorf("task %d: build request: %w", task.ID, err)
	}
	req.Header.Set("User-Agent", "scheduler")
	if len(payload) > 0 && !hasHeader(cfg.Headers, "Content-Type") {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range cfg.Headers {
		req.Header.Set(key, value)
	}

	client := h.client
	if client == nil {
		client = http.DefaultClient
	}

	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)
	if err != nil {
		return Result{}, fmt.Errorf("task %d: http request: %w", task.ID, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Result{}, fmt.Errorf("task %d: read response: %w", task.ID, err)
	}

	result := Result{
		Output: trimBody(respBody),
		Meta: map[string]any{
			"duration":    duration.String(),
			"status_code": resp.StatusCode,
		},
	}

	if !cfg.accepts(resp.StatusCode) {
		return result, fmt.Errorf("task %d: unexpected status %d: %s", task.ID, resp.StatusCode, trimBody(respBody))
	}
	return result, nil
}

func parseHTTPConfig(config *string) (HTTPConfig, error) {
	var cfg HTTPConfig
	if err := decodeJSONConfig(config, &cfg); err != nil {
		return HTTPConfig{}, apperr.NewValidationError(apperr.FieldError{
			Name:    "config",
			Message: fmt.Sprintf("http %s", err.Error()),
		})
	}
	if err := validateHTTPConfig(cfg); err != nil {
		return HTTPConfig{}, err
	}
	return cfg, nil
}

func httpFieldError(name, message string) *apperr.ValidationError {
	return apperr.NewValidationError(apperr.FieldError{
		Name:    "config." + name,
		Message: "http config." + name + " " + message,
	})
}

func validateHTTPConfig(cfg HTTPConfig) error {
	parsed, err := url.ParseRequestURI(cfg.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return httpFieldError("url", "must be an absolute http(s) URL")
	}
	if cfg.Method != "" {
		switch strings.ToUpper(cfg.Method) {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			return httpFieldError("method", "is not supported")
		}
	}
	if cfg.TimeoutSeconds < 0 {
		return httpFieldError("timeout_seconds", "must be >= 0")
	}
	if cfg.Command != "" && len(cfg.Body) > 0 && string(cfg.Body) != "null" {
		return httpFieldError("body", "and config.command are mutually exclusive")
	}
	switch cfg.Params.(type) {
	case nil, string, []any, map[string]any:
	default:
		return httpFieldError("params", "must be a string, array, or object")
	}
	for key, value := range cfg.Headers {
		if strings.TrimSpace(key) == "" {
			return httpFieldError("headers", "contains an empty name")
		}
		if strings.ContainsAny(key, "\r\n") || strings.ContainsAny(value, "\r\n") {
			return httpFieldError("headers", "contain invalid characters")
		}
	}
	for _, status := range cfg.ExpectedStatuses {
		if status < 100 || status > 599 {
			return httpFieldError("expected_statuses", fmt.Sprintf("contains invalid status %d", status))
		}
	}
	return nil
}

func (c HTTPConfig) method() string {
	if c.Method == "" {
		return http.MethodPost
	}
	return strings.ToUpper(c.Method)
}

func (c HTTPConfig) timeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return 30 * time.Second
	}
	return time.Duration(c.TimeoutSeconds) * time.Second
}

func (c HTTPConfig) accepts(status int) bool {
	if len(c.ExpectedStatuses) == 0 {
		return status >= 200 && status < 300
	}
	for _, expected := range c.ExpectedStatuses {
		if status == expected {
			return true
		}
	}
	return false
}

func (c HTTPConfig) payload() ([]byte, error) {
	if len(c.Body) > 0 && string(c.Body) != "null" {
		return c.Body, nil
	}
	if c.Command == "" && c.Params == nil {
		return nil, nil
	}
	params := c.Params
	if params == nil {
		params = []string{}
	}
	raw, err := json.Marshal(map[string]any{
		"command": c.Command,
		"params":  params,
	})
	if err != nil {
		return nil, fmt.Errorf("encode http body: %w", err)
	}
	return raw, nil
}

func hasHeader(headers map[string]string, name string) bool {
	for key := range headers {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

func trimBody(body []byte) string {
	const limit = 4096
	if len(body) > limit {
		return string(body[:limit]) + "...(truncated)"
	}
	return string(body)
}
