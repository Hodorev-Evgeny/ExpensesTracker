-include .env
export
GOOSE_VERSION        := v3.24.1

export PROJECT_ROOT=$(shell pwd)



env-up:
	@docker compose up -d data-base redis-db

env-cleanup:
	@read -p "Очистить все volume файлы окружения? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down data-base forwarder-port && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

logs-clean:
	@read -p "Очистить все логи? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "логи очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Dont have seq"; \
		exit 1; \
	fi; \
	docker compose run --rm tracker-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Dont have action"; \
		exit 1; \
	fi; \
	docker compose run --rm tracker-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@data-base:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"

clean_migrate:
	@docker compose run --rm tracker-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@data-base:5432/${POSTGRES_DB}?sslmode=disable force 0

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

database-start:
	@docker compose up -d data-base

database-down:
	@docker compose down data-base

port-forwarder-postgres-start:
	@docker compose up -d forwarder-port

port-forwarder-postgres-stop:
	@docker compose down forwarder-port

port-forwarder-redis-start:
	@docker compose up -d forwarder-port-redis

port-forwarder-redis-stop:
	@docker compose down forwarder-port-redis

app-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/trackerapp/main.go

tracker-deploy-run:
	@docker compose build --build-arg GOOSE_VERSION=$(GOOSE_VERSION)
	@docker compose up -d tracker-app

tracker-deploy-stop:
	@docker compose down tracker-app

tracker-deploy-check:
	@docker compose up -d --build tracker-app
	@for i in 1 2 3 4 5; do \
		if curl -fsSL http://localhost:8080/api/v1/health; then \
			echo "App is ready!"; \
			exit 0; \
		fi; \
		echo "App is not ready"; \
		sleep 2; \
  	done && \
  	echo "App failed check" && \
  	exit 1

test-app-server-run:
	@for i in 1 2 3 4 5; do \
			if curl -fsSL "$(IP_SERVER_TEST)/api/v1/health" > /dev/null; then \
				echo "App is ready!"; \
				exit 0; \
			fi; \
			echo "App is not ready"; \
			sleep 2; \
		done; \
		echo "App failed check"; \
		exit 1

test-domain:
	@go test ./internal/core/domain/ -cover

swagger-generate:
	@docker compose run --rm swagger \
	init \
	-g cmd/trackerapp/main.go \
	-o docs \
	--parseInternal \
	--parseDependency

test-integration:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
    export POSTGRES_HOST=localhost && \
	go test -tags=integration -run '^TestIntegration' -v ./...

test-crossservice:
	go test -tags=crossservice -v -count=1 ./...

mock-generate:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
    export POSTGRES_HOST=localhost && \
	mockery --config .mockery.yml

lint:
	@golangci-lint config verify && golangci-lint run

send-transaction:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
     	export POSTGRES_HOST=localhost && \
     	go mod tidy && \
     	go run ${PROJECT_ROOT}/cmd/backfill/main.go

docker-config:
	docker compose config --services

.PHONY: test-e2e

test-e2e:
	@set -eu; \
	project="expensestracker-e2e-$$(date +%s%N)-$$$$"; \
	compose() { \
		docker compose \
			-p "$$project" \
			--env-file .env \
			-f test/e2e/docker-compose.e2e.yaml "$$@"; \
	}; \
	trap 'compose down -v --remove-orphans' EXIT; \
	compose up -d --build --wait tracker-app; \
	tracker_addr="$$(compose port tracker-app 8080)"; \
	budget_addr="$$(compose port budget 9091)"; \
	E2E_RUN=1 \
	E2E_PROJECT="$$project" \
	E2E_TRACKER_ADDR="$$tracker_addr" \
	E2E_BUDGET_ADDR="$$budget_addr" \
	go test -tags=e2e -count=1 -v ./test/e2e/...