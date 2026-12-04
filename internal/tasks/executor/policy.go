package executor

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fufikcfg/scheduler/internal/apperr"
)

// Limits — ограничения на конфиг задач одного типа исполнителя
// (значения объекта APP_EXECUTORS_ALLOWED). Пустой список означает
// «без ограничений». Поля применяются только к тем типам, которые их
// понимают; сейчас все поля относятся к shell. Структура расширяема:
// новые ограничения добавляются полями с omitempty.
//
// config.args сознательно НЕ ограничивается: надёжно проверить аргументы
// нельзя (шаблоны, подстановки оболочки вроде bash -c "..." сводят любую
// проверку на нет). Возможные направления на будущее — allowlist
// regexp-паттернов на объединённую командную строку или запрет
// интерпретаторов (bash/cmd/powershell) в command.
type Limits struct {
	// Command — разрешённые команды shell-задач. Сравнение по базовому
	// имени (filepath.Base), на Windows — без учёта регистра; суффикс
	// .exe не отрезается, варианты перечисляются явно ("php", "php.exe").
	Command []string `json:"command,omitempty"`
	// WorkDir — разрешённые корневые каталоги shell-задач; config.work_dir
	// обязан лежать внутри одного из них (см. dirWithin).
	WorkDir []string `json:"work_dir,omitempty"`
}

// ExecutorsPolicy — итог разбора APP_EXECUTORS_ALLOWED: какие типы
// исполнителей регистрируются и с какими ограничениями.
type ExecutorsPolicy struct {
	unrestricted bool
	types        map[string]Limits
}

// ParseExecutorsPolicy разбирает значение APP_EXECUTORS_ALLOWED.
// Возвращает set=false, только если строка пустая (после trim) — это
// «опция не задана», действует обратная совместимость с APP_ALLOW_SHELL_TASKS.
// Пустой объект ("{}", "null") — set=true и unrestricted: разрешено всё.
// Непустой объект разрешает только перечисленные типы.
func ParseExecutorsPolicy(raw string) (policy ExecutorsPolicy, set bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ExecutorsPolicy{}, false, nil
	}

	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	var types map[string]Limits
	if err := dec.Decode(&types); err != nil {
		return ExecutorsPolicy{}, true, fmt.Errorf("invalid JSON object: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ExecutorsPolicy{}, true, fmt.Errorf("must be a single JSON object")
	}

	if len(types) == 0 {
		return ExecutorsPolicy{unrestricted: true}, true, nil
	}
	for taskType, limits := range types {
		if strings.TrimSpace(taskType) == "" {
			return ExecutorsPolicy{}, true, fmt.Errorf("executor type name must not be blank")
		}
		if err := limits.validate(taskType); err != nil {
			return ExecutorsPolicy{}, true, err
		}
	}
	return ExecutorsPolicy{types: types}, true, nil
}

// Lookup возвращает ограничения типа и флаг «тип разрешён».
// При unrestricted политике разрешён любой тип без ограничений.
func (p ExecutorsPolicy) Lookup(taskType string) (Limits, bool) {
	if p.unrestricted {
		return Limits{}, true
	}
	limits, ok := p.types[taskType]
	return limits, ok
}

func (l Limits) validate(taskType string) error {
	for i, cmd := range l.Command {
		if strings.TrimSpace(cmd) == "" {
			return fmt.Errorf("type %q: command entry #%d is blank", taskType, i)
		}
	}
	for i, dir := range l.WorkDir {
		if strings.TrimSpace(dir) == "" {
			return fmt.Errorf("type %q: work_dir entry #%d is blank", taskType, i)
		}
		if !filepath.IsAbs(dir) {
			return fmt.Errorf("type %q: work_dir entry #%d (%q) must be an absolute path", taskType, i, dir)
		}
	}
	return nil
}

// validateShellConfig проверяет конфиг shell-задачи против ограничений.
// Ошибки возвращаются как ValidationError с именами полей config.*.
func (l Limits) validateShellConfig(cfg ShellConfig) error {
	if !l.commandAllowed(cfg.Command) {
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "config.command",
			Message: fmt.Sprintf("shell config.command %q is not allowed by APP_EXECUTORS_ALLOWED", cfg.Command),
		})
	}
	if len(l.WorkDir) == 0 {
		return nil
	}
	dir := strings.TrimSpace(cfg.WorkDir)
	if dir == "" {
		// Ограничение задано, а каталог не указан: фактический cwd процесса
		// заранее неизвестен (зависит от способа запуска scheduler), поэтому
		// безопасное поведение — запретить.
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "config.work_dir",
			Message: "shell config.work_dir is required: APP_EXECUTORS_ALLOWED restricts work_dir",
		})
	}
	if !filepath.IsAbs(dir) {
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "config.work_dir",
			Message: "shell config.work_dir must be an absolute path when APP_EXECUTORS_ALLOWED restricts work_dir",
		})
	}
	if !l.workDirAllowed(dir) {
		return apperr.NewValidationError(apperr.FieldError{
			Name:    "config.work_dir",
			Message: fmt.Sprintf("shell config.work_dir %q is outside the directories allowed by APP_EXECUTORS_ALLOWED", cfg.WorkDir),
		})
	}
	return nil
}

func (l Limits) commandAllowed(command string) bool {
	if len(l.Command) == 0 {
		return true
	}
	want := normCommand(command)
	for _, allowed := range l.Command {
		if normCommand(allowed) == want {
			return true
		}
	}
	return false
}

func (l Limits) workDirAllowed(dir string) bool {
	for _, root := range l.WorkDir {
		if dirWithin(dir, root) {
			return true
		}
	}
	return false
}

// normCommand приводит команду к виду для сравнения: базовое имя,
// на Windows — в нижнем регистре (C:\PHP\PHP.EXE ≡ php.exe).
func normCommand(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if runtime.GOOS == "windows" {
		name = strings.ToLower(name)
	}
	return name
}

// dirWithin сообщает, лежит ли dir внутри root или совпадает с ним.
// Сравнение идёт по элементам пути через filepath.Rel, поэтому
// C:\Projects\weboffice2 не проходит за C:\Projects\weboffice.
// Симлинки не разрешаются (EvalSymlinks не вызывается): каталог,
// уходящий по симлинку за пределы root, всё равно считается внутри.
func dirWithin(dir, root string) bool {
	rel, err := filepath.Rel(normDir(root), normDir(dir))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func normDir(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}
