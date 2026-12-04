-include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@./scripts/linux/run.sh

xml:
	@./scripts/linux/xml.sh

env:
	@./scripts/linux/env.sh

bat: env

key-generate-xml:
	@./scripts/linux/key_generate_xml.sh

key-generate-env:
	@./scripts/linux/key_generate_env.sh

key-generate-bat: key-generate-env

key-generate: key-generate-env

migrate:
	@./scripts/linux/migrate.sh up

migrate-up: migrate

migrate-down:
	@./scripts/linux/migrate.sh down

migrate-reset:
	@./scripts/linux/migrate.sh reset

migrate-refresh:
	@./scripts/linux/migrate.sh refresh

migrate-status:
	@./scripts/linux/migrate.sh status

migrate-version:
	@./scripts/linux/migrate.sh version

migrate-up-to:
	@./scripts/linux/migrate.sh up-to $(version)

migrate-down-to:
	@./scripts/linux/migrate.sh down-to $(version)

create-migration:
	@./scripts/linux/create_migration.sh $(name)

seed:
	@./scripts/linux/seed.sh

seed-adhoc:
	@if [ "${APP_BIN:-binary}" = "service" ]; then \
		go run -tags service ./cmd/schedulerapp seed:adhoc $(name); \
	else \
		go run ./cmd/schedulerapp seed:adhoc $(name); \
	fi

test:
	go test ./...

lint:
	"$(shell go env GOPATH)/bin/golangci-lint" run ./...

fmt:
	go fmt ./...

build:
	@./scripts/linux/build.sh

build-dist:
	@./scripts/linux/build_dist.sh "$(VERSION)" "$(STORAGE)"
