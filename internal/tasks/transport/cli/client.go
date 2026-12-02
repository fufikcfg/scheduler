package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
)

const responseLimit = 4 << 20

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

type APIError struct {
	Message     string `json:"message"`
	Code        int    `json:"code"`
	Description string `json:"description"`
	Fields      []struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	} `json:"fields"`
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%d %s)", e.Message, e.Code, e.Description)
	for _, field := range e.Fields {
		fmt.Fprintf(&b, "\n%s: %s", field.Name, field.Message)
	}
	return b.String()
}

func NewClientFromConfig(cfg config.Config) (*Client, error) {
	baseURL, err := BaseURL(cfg.Server.ListenAddr())
	if err != nil {
		return nil, err
	}
	return NewClient(baseURL, cfg.App.Key), nil
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func BaseURL(listenAddr string) (string, error) {
	addr := strings.TrimSpace(listenAddr)
	if addr == "" {
		return "", errors.New("APP_SERVER_URL is empty")
	}
	if strings.Contains(addr, "://") {
		parsed, err := url.Parse(addr)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", fmt.Errorf("APP_SERVER_URL: invalid URL %q", listenAddr)
		}
		parsed.Path = ""
		parsed.RawQuery = ""
		parsed.Fragment = ""
		return parsed.String(), nil
	}

	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("APP_SERVER_URL: %w", err)
	}
	if port == "" {
		return "", fmt.Errorf("APP_SERVER_URL: missing port in %q", listenAddr)
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port), nil
}

func (c *Client) ListTasks(ctx context.Context, query url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/tasks", query, nil)
}

func (c *Client) GetTask(ctx context.Context, id string, query url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, "/tasks/"+url.PathEscape(id), query, nil)
}

func (c *Client) CreateTask(ctx context.Context, body any) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, "/tasks", nil, body)
}

func (c *Client) UpdateTask(ctx context.Context, id string, body any) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPut, "/tasks/"+url.PathEscape(id), nil, body)
}

func (c *Client) DeleteTask(ctx context.Context, id string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodDelete, "/tasks/"+url.PathEscape(id), nil, nil)
}

func (c *Client) EnableTask(ctx context.Context, id string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/enable", nil, nil)
}

func (c *Client) DisableTask(ctx context.Context, id string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/disable", nil, nil)
}

func (c *Client) RunTask(ctx context.Context, id string) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, "/tasks/"+url.PathEscape(id)+"/run", nil, nil)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}

	endpoint := c.baseURL + "/api/v1" + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-PRIVATE-TOKEN", c.token)
	req.Header.Set("User-Agent", "scheduler-cli")
	req.Header.Set(middleware.ClientHeader, "cli")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scheduler API %s: %w", c.baseURL, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return parseResponse(resp.StatusCode, payload)
}

func parseResponse(status int, body []byte) (json.RawMessage, error) {
	var env struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return nil, fmt.Errorf("scheduler API status %d: %s", status, snippet)
	}
	if env.Status != "success" || status >= 300 {
		var apiErr APIError
		if err := json.Unmarshal(env.Data, &apiErr); err != nil || apiErr.Message == "" {
			return nil, fmt.Errorf("scheduler API status %d", status)
		}
		if apiErr.Code == 0 {
			apiErr.Code = status
		}
		return nil, &apiErr
	}
	return env.Data, nil
}
