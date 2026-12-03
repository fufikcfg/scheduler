package response

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

// SelectFields keeps only requested camelCase keys from value.
// Empty fieldsParam returns the original value unchanged.
//
// Maps are filtered in place. Structs and slices of structs are converted to
// maps by reflection over json tags — one pass, without the JSON round-trip
// per element; the final encoding happens once in write. Other types fall
// back to the Marshal/Unmarshal path. Behaviour is identical either way:
// unknown field names yield a 400 validation error.
func SelectFields(value any, fieldsParam string) (any, error) {
	wanted, err := ParseFields(fieldsParam)
	if err != nil {
		return nil, err
	}
	if len(wanted) == 0 {
		return value, nil
	}

	if m, ok := value.(map[string]any); ok {
		return filterMap(m, wanted)
	}

	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return selectFieldsViaJSON(value, wanted)
		}
		rv = rv.Elem()
	}

	switch rv.Kind() {
	case reflect.Struct:
		asMap, err := structToMap(rv)
		if err != nil {
			return nil, err
		}
		return filterMap(asMap, wanted)
	case reflect.Slice, reflect.Array:
		out := make([]map[string]any, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			item := rv.Index(i)
			for item.Kind() == reflect.Pointer {
				if item.IsNil() {
					return selectFieldsViaJSON(value, wanted)
				}
				item = item.Elem()
			}
			if item.Kind() != reflect.Struct {
				return selectFieldsViaJSON(value, wanted)
			}
			asMap, err := structToMap(item)
			if err != nil {
				return nil, err
			}
			filtered, err := filterMap(asMap, wanted)
			if err != nil {
				return nil, err
			}
			out = append(out, filtered)
		}
		return out, nil
	}

	return selectFieldsViaJSON(value, wanted)
}

// selectFieldsViaJSON — прежний путь для типов, которые не являются
// struct/[]struct/map: Marshal → Unmarshal → фильтр.
func selectFieldsViaJSON(value any, wanted map[string]struct{}) (any, error) {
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

// structToMap собирает map[string]any по json-тегам структуры. Имена ключей
// совпадают с тем, что дал бы encoding/json: учитываются "-" и omitempty
// (пустое значение с omitempty пропускается, как при Marshal).
func structToMap(rv reflect.Value) (map[string]any, error) {
	rt := rv.Type()
	out := make(map[string]any, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.PkgPath != "" {
			// Неэкспортируемое поле: encoding/json его не видит.
			continue
		}
		tag := field.Tag.Get("json")
		name, opts, _ := strings.Cut(tag, ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		fv := rv.Field(i)
		if strings.Contains(opts, "omitempty") && fv.IsZero() {
			continue
		}
		out[name] = fv.Interface()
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
