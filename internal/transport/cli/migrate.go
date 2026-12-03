package cli

import (
	"database/sql"
	"fmt"

	"github.com/fufikcfg/scheduler/internal/config"
	"github.com/fufikcfg/scheduler/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	schemaTable = "goose_db_version"
	seedTable   = "goose_seed_version"
)

func runMigrate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: migrate up")
	}
	switch args[0] {
	case "up":
		return Up()
	default:
		return fmt.Errorf("unknown migrate command %q (want: up)", args[0])
	}
}

func Up() error {
	return withDB(func(db *sql.DB) error {
		goose.SetTableName(schemaTable)
		goose.SetBaseFS(migrations.SchemaFS)
		if err := goose.SetDialect("postgres"); err != nil {
			return fmt.Errorf("set dialect: %w", err)
		}
		if err := goose.Up(db, "."); err != nil {
			return fmt.Errorf("migrate up: %w", err)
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
