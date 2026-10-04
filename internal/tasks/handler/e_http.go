package handler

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

	"github.com/fufikcfg/scheduler/internal/events"
	"github.com/fufikcfg/scheduler/internal/logger"
	"github.com/fufikcfg/scheduler/internal/loops"
	"github.com/fufikcfg/scheduler/internal/statuses"
	"github.com/fufikcfg/scheduler/internal/tasks/domain"
	"go.uber.org/zap"
)

type HTTPHandler struct {
	logger   *logger.Logger
	observer *loops.Observer
	client   *http.Client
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

func NewHTTPHandler(log *logger.Logger, obs *loops.Observer) *HTTPHandler {
	return &HTTPHandler{
		logger:   log,
		observer: obs,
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

func (h *HTTPHandler) ValidateConfig(config *string) error {
	cfg, err := parseHTTPConfig(config)
	if err != nil {
		return err
	}
	return validateHTTPConfig(cfg)
}

func (h *HTTPHandler) Before(ctx context.Context, task *domain.Task, data map[string]any) error {
	cfg, err := parseHTTPConfig(task.Config)
	if err != nil {
		return fmt.Errorf("task %d: %w", task.ID, err)
	}
	if err := validateHTTPConfig(cfg); err != nil {
		return fmt.Errorf("task %d: %w", task.ID, err)
	}

	data["config"] = &cfg
	h.observer.Send(events.NewEvent(
		events.EventTaskStarted,
		task.ID,
		statuses.StatusRunning,
		map[string]any{},
	))
	return nil
}

func (h *HTTPHandler) Execute(ctx context.Context, task *domain.Task, data map[string]any) (*TaskResult, error) {
	cfg, ok := data["config"].(*HTTPConfig)
	if !ok || cfg == nil {
		err := fmt.Errorf("task %d: http config is not prepared", task.ID)
		h.fail(task, err)
		return &TaskResult{Success: false, Error: err}, nil
	}

	payload, err := cfg.payload()
	if err != nil {
		h.fail(task, err)
		return &TaskResult{Success: false, Error: err}, nil
	}

	execCtx, cancel := context.WithTimeout(ctx, cfg.timeout())
	defer cancel()

	var body io.Reader
	if len(payload) > 0 {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(execCtx, cfg.method(), cfg.URL, body)
	if err != nil {
		h.fail(task, err)
		return &TaskResult{Success: false, Error: err}, nil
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
		h.fail(task, err)
		return &TaskResult{Success: false, Error: fmt.Errorf("http request: %w", err)}, nil
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			h.fail(task, err)
		}
	}(resp.Body)

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		h.fail(task, err)
		return &TaskResult{Success: false, Error: fmt.Errorf("read response: %w", err)}, nil
	}
	data["output"] = trimBody(respBody)
	data["status_code"] = resp.StatusCode

	if !cfg.accepts(resp.StatusCode) {
		err := fmt.Errorf("unexpected status %d: %s", resp.StatusCode, trimBody(respBody))
		h.fail(task, err)
		return &TaskResult{Success: false, Error: err}, nil
	}

	return &TaskResult{
		Success: true,
		Data: map[string]any{
			"duration":    duration.String(),
			"status_code": resp.StatusCode,
		},
	}, nil
}

func (h *HTTPHandler) After(ctx context.Context, task *domain.Task, result *TaskResult, data map[string]any) error {
	fields := []zap.Field{
		zap.Int64("task_id", task.ID),
		zap.String("task_name", task.Name),
	}
	if code, ok := data["status_code"].(int); ok {
		fields = append(fields, zap.Int("status_code", code))
	}
	if out, ok := data["output"].(string); ok && out != "" {
		fields = append(fields, zap.String("output", out))
	}
	h.logger.Info("http task finished", fields...)

	if result != nil && result.Success {
		h.observer.Send(events.NewEvent(
			events.EventTaskFinished,
			task.ID,
			statuses.StatusSuccess,
			map[string]any{
				"interval_sec": task.IntervalSec,
			},
		))
	}
	return nil
}

func (h *HTTPHandler) fail(task *domain.Task, err error) {
	h.observer.Send(events.NewEvent(
		events.EventTaskFailed,
		task.ID,
		statuses.StatusFailed,
		map[string]any{
			"error":        err,
			"interval_sec": task.IntervalSec,
		},
	))
}

func parseHTTPConfig(config *string) (HTTPConfig, error) {
	var cfg HTTPConfig
	if err := decodeJSONConfig(config, &cfg); err != nil {
		return HTTPConfig{}, fmt.Errorf("http %w", err)
	}
	return cfg, nil
}

func validateHTTPConfig(cfg HTTPConfig) error {
	parsed, err := url.ParseRequestURI(cfg.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("http config.url must be an absolute http(s) URL")
	}
	if cfg.Method != "" {
		switch strings.ToUpper(cfg.Method) {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			return fmt.Errorf("http config.method is not supported")
		}
	}
	if cfg.TimeoutSeconds < 0 {
		return fmt.Errorf("http config.timeout_seconds must be >= 0")
	}
	if cfg.Command != "" && len(cfg.Body) > 0 && string(cfg.Body) != "null" {
		return fmt.Errorf("http config.body and config.command are mutually exclusive")
	}
	switch cfg.Params.(type) {
	case nil, string, []any, map[string]any:
	default:
		return fmt.Errorf("http config.params must be a string, array, or object")
	}
	for key, value := range cfg.Headers {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("http config.headers contains an empty name")
		}
		if strings.ContainsAny(key, "\r\n") || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("http config.headers contain invalid characters")
		}
	}
	for _, status := range cfg.ExpectedStatuses {
		if status < 100 || status > 599 {
			return fmt.Errorf("http config.expected_statuses contains invalid status %d", status)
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
