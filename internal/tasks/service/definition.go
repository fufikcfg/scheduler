package service

import (
	"encoding/json"
	"reflect"
	"strings"

	"github.com/fufikcfg/scheduler/internal/tasks/domain"
)

// SameDefinition сравнивает определяющие поля задачи (name, type, config,
// intervalSec, enabled) — те, что клиент задаёт при создании. Служебные
// поля (статусы, метки времени, блокировки) в сравнение не входят.
//
// Используется в CreateTask: повторный POST с тем же name и идентичным
// определением возвращает существующую задачу (200), с отличающимся —
// конфликт (409).
func SameDefinition(existing, requested domain.Task) bool {
	return existing.Name == requested.Name &&
		existing.Type == requested.Type &&
		existing.IntervalSec == requested.IntervalSec &&
		existing.Enabled == requested.Enabled &&
		configsEqual(existing.Config, requested.Config)
}

// configsEqual сравнивает конфиги как JSON семантически: порядок ключей
// и пробельное оформление значения не имеют. nil и пустая строка равны
// (конфиг не задан), nil и "{}" — различаются. Невалидный JSON сравнивается
// как строка (до сюда невалидный конфиг не доходит — его отсекает
// validateTask, ветка лишь для надёжности).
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
