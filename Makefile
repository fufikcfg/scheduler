include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@./scripts/run.sh

key-generate:
	@./scripts/key_generate.sh

env:
	@cp ./settings/.env.example ./.env

sqlite:
	@./scripts/sqlite.sh

migrate:
	@goose -dir migrations sqlite3 ./storage/scheduler.db up