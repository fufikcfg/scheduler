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
	@goose -dir migrations postgres "host=$(DB_HOST) user=$(DB_USER) password=$(DB_PASSWORD) dbname=$(DB_NAME) port=$(DB_PORT) sslmode=disable" up

build:
	@./scripts/linux/build.sh

build-dist:
	@./scripts/linux/build_dist.sh $(VERSION)
