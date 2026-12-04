package service

import (
	"encoding/json"
	"reflect"
	"strings"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

func SameDefinition(existing, requested domain.Task) bool {
	return existing.Name == requested.Name &&
		existing.Type == requested.Type &&
		existing.IntervalSec == requested.IntervalSec &&
		existing.Enabled == requested.Enabled &&
		configsEqual(existing.Config, requested.Config)
}

func configsEqual(a, b *string) bool {
	av, aSet := parseJSON(a)
	bv, bSet := parseJSON(b)
	if aSet != bSet {
		return false
	}
	if !aSet {
		return true
	}
	return reflect.DeepEqual(av, bv)
}

func parseJSON(s *string) (any, bool) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, false
	}
	var v any
	if err := json.Unmarshal([]byte(*s), &v); err != nil {
		return *s, true
	}
	return v, true
}
