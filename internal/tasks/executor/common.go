package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

type Result struct {
	Output string
	Meta   map[string]any
}

type Executor interface {
	ValidateConfig(config *string) error
	Execute(ctx context.Context, task domain.Task) (Result, error)
}

func decodeJSONConfig(config *string, dest any) error {
	if config == nil || strings.TrimSpace(*config) == "" {
		return fmt.Errorf("config is required")
	}

	dec := json.NewDecoder(strings.NewReader(*config))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		return fmt.Errorf("config is not valid JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("config must be a single JSON value")
	}
	return nil
}
