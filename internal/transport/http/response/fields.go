package response

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

// SelectFields keeps only requested camelCase keys from value.
// Empty fieldsParam returns the original value unchanged.
func SelectFields(value any, fieldsParam string) (any, error) {
	wanted, err := ParseFields(fieldsParam)
	if err != nil {
		return nil, err
	}
	if len(wanted) == 0 {
		return value, nil
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to encode fields", apperr.ErrInvalidArgument)
	}

	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err == nil {
		return filterMap(asMap, wanted)
	}

	var asList []map[string]any
	if err := json.Unmarshal(raw, &asList); err != nil {
		return nil, fmt.Errorf("%w: fields filter requires object or list", apperr.ErrInvalidArgument)
	}

	out := make([]map[string]any, 0, len(asList))
	for _, item := range asList {
		filtered, err := filterMap(item, wanted)
		if err != nil {
			return nil, err
		}
		out = append(out, filtered)
	}
	return out, nil
}

func ParseFields(fieldsParam string) (map[string]struct{}, error) {
	fieldsParam = strings.TrimSpace(fieldsParam)
	if fieldsParam == "" {
		return nil, nil
	}

	wanted := make(map[string]struct{})
	for _, part := range strings.Split(fieldsParam, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			return nil, apperr.NewValidationError(apperr.FieldError{
				Name:    "fields",
				Message: "fields contains an empty name",
			})
		}
		wanted[name] = struct{}{}
	}
	return wanted, nil
}

func filterMap(src map[string]any, wanted map[string]struct{}) (map[string]any, error) {
	out := make(map[string]any, len(wanted))
	for name := range wanted {
		val, ok := src[name]
		if !ok {
			return nil, apperr.NewValidationError(apperr.FieldError{
				Name:    "fields",
				Message: "unknown field: " + name,
			})
		}
		out[name] = val
	}
	return out, nil
}
