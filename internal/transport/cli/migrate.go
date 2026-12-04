package cli

import (
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/internal/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	schemaTable  = "goose_db_version"
	seedTable    = "goose_seed_version"
	migrateUsage = "usage: migrate <up|down|reset|refresh|status|version> | migrate <up-to|down-to> <version>"
)

func runMigrate(args []string) error {
	action, version, err := parseMigrateArgs(args)
	if err != nil {
		return err
	}
	if action == "up" {
		return Up()
	}
	return runSchemaMigration(action, version)
}

func parseMigrateArgs(args []string) (action string, version int64, err error) {
	if len(args) == 0 {
		return "", 0, fmt.Errorf("%s", migrateUsage)
	}

	action = args[0]
	switch action {
	case "up", "down", "reset", "refresh", "status", "version":
		if len(args) != 1 {
			return "", 0, fmt.Errorf("%s", migrateUsage)
		}
		return action, 0, nil
	case "up-to", "down-to":
		if len(args) != 2 {
			return "", 0, fmt.Errorf("%s", migrateUsage)
		}
		version, err = strconv.ParseInt(args[1], 10, 64)
		if err != nil || version < 0 {
			return "", 0, fmt.Errorf("migration version must be a non-negative integer")
		}
		return action, version, nil
	default:
		return "", 0, fmt.Errorf("unknown migrate command %q (want: up, down, reset, refresh, status, version, up-to, down-to)", action)
	}
}

func Up() error {
	return runSchemaMigration("up", 0)
}

func runSchemaMigration(action string, version int64) error {
	return withDB(func(db *sql.DB) error {
		goose.SetTableName(schemaTable)
		goose.SetBaseFS(migrations.SchemaFS)
		if err := goose.SetDialect("postgres"); err != nil {
			return fmt.Errorf("set dialect: %w", err)
		}

		var err error
		switch action {
		case "up":
			err = goose.Up(db, ".")
		case "down":
			err = goose.Down(db, ".")
		case "reset":
			err = goose.Reset(db, ".")
		case "refresh":
			if err = goose.Reset(db, "."); err == nil {
				err = goose.Up(db, ".")
			}
		case "status":
			err = goose.Status(db, ".")
		case "version":
			current := goose.Version(db, ".")
			_, err = fmt.Printf("current migration version: %d\n", current)
		case "up-to":
			err = goose.UpTo(db, ".", version)
		case "down-to":
			err = goose.DownTo(db, ".", version)
		default:
			return fmt.Errorf("unknown migrate command %q", action)
		}
		if err != nil {
			return fmt.Errorf("migrate %s: %w", action, err)
		}
		return nil
	})
}

func Seed() error {
	return withDB(func(db *sql.DB) error {
		goose.SetTableName(seedTable)
		defer goose.SetTableName(schemaTable)

		goose.SetBaseFS(migrations.SeedFS)
		if err := goose.SetDialect("postgres"); err != nil {
			return fmt.Errorf("set dialect: %w", err)
		}
		if err := goose.Up(db, "seed"); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
		return nil
	})
}

// seedAdhocDir — каталог внутри migrations.AdhocSeedFS с разовыми отладочными данными.
const seedAdhocDir = "seed/adhoc"

// adhocNameRE не даёт выйти за пределы seedAdhocDir (никаких «/», «..» и т.п.).
var adhocNameRE = regexp.MustCompile(`^[a-z0-9_-]+$`)

// SeedAdhoc применяет internal/migrations/seed/adhoc/<name>.sql в одной транзакции.
// goose здесь не используется: файл — разовые тестовые/отладочные данные, не часть
// схемы и не общий seed, таблица версий для него не ведётся. Идемпотентность —
// ответственность SQL (INSERT ... ON CONFLICT (name) DO NOTHING): тогда файл
// можно применять повторно.
func SeedAdhoc(name string) error {
	if !adhocNameRE.MatchString(name) {
		return fmt.Errorf("invalid seed name %q: allowed only [a-z0-9_-]+", name)
	}
	file := seedAdhocDir + "/" + name + ".sql"
	script, err := migrations.AdhocSeedFS.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w (available: %s)", file, err, strings.Join(adhocSeedNames(), ", "))
	}
	return withDB(func(db *sql.DB) error {
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin tx: %w", err)
		}
		defer func() { _ = tx.Rollback() }()
		// Запрос без параметров pgx выполняет по simple protocol,
		// поэтому многостейтментный скрипт проходит одним Exec.
		if _, err := tx.Exec(string(script)); err != nil {
			return fmt.Errorf("apply %s: %w", file, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit %s: %w", file, err)
		}
		return nil
	})
}

// adhocSeedNames — имена доступных seed-файлов без расширения (для usage-подсказки).
func adhocSeedNames() []string {
	entries, err := migrations.AdhocSeedFS.ReadDir(seedAdhocDir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, strings.TrimSuffix(e.Name(), ".sql"))
		}
	}
	sort.Strings(names)
	return names
}

func runSeedAdhoc(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: seed:adhoc <name> (available: %s)", strings.Join(adhocSeedNames(), ", "))
	}
	return SeedAdhoc(args[0])
}

func withDB(fn func(*sql.DB) error) (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DB.ConnString())
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer func() {
		if cerr := db.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close db: %w", cerr)
		}
	}()

	if err = db.Ping(); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	return fn(db)
}
