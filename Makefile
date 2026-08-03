include .env
export

export PROJECT_ROOT=$(shell pwd)

run:
	@./scripts/run.sh

env:
	@cp ./settings/.env.example ./.env

sqlite:
	@./scripts/sqlite.sh
