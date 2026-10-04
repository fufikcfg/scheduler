include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@./scripts/linux/run.sh

key-generate:
	@./scripts/linux/key_generate.sh

env:
	@cp ./settings/.env.example ./.env

sqlite:
	@./scripts/linux/sqlite.sh

migrate:
	@goose -dir migrations sqlite3 ./storage/scheduler.db up