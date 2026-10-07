include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@./scripts/linux/run.sh

key-generate:
	@./scripts/linux/key_generate.sh

env:
	@cp ./settings/.env.example ./.env

migrate:
	@goose -dir migrations postgres "host=$(DB_HOST) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) port=$(DB_PORT) sslmode=disable" up

build:
	@./scripts/linux/build.sh

build-dist:
	@./scripts/linux/build_dist.sh $(VERSION)
