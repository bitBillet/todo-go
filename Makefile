include .env
export
export PROJECT_ROOT=$(shell pwd)

env-up:
	docker compose up -d todo-postgres port-forwarder

env-down:
	docker compose down todo-postgres port-forwarder

env-clean:
	@read -p "Очистить все volume файлы? Опасность потери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
	  docker compose down todo-postgres port-forwarder && \
	  sudo rm -rf out/postgres \
	  echo "Файлы окружения очищены" \
	else \
	  echo "Очистка отменена"; \
	fi

env-port-forward:
	@docker compose up -d port-forwarder

env-port-forward-close:
	@docker compose down -d port-forwarder

migrate-create:
	@if [ -z "$(seq)" ]; then \
  		echo "Отсутствует параметр 'seq'. Пример: make migrate-create seq=init"; \
  		exit 1; \
  	fi; \
	docker compose run --rm todo-postgres-migrate \
	create \
	-ext sql \
	-dir /migrations \
	-seq "$(seq)" \
	sudo chmod -R 777 migrations

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
      		echo "Отсутствует параметр 'action'. Пример: make migrate-action action=up"; \
      		exit 1; \
    fi; \

	@docker compose run --rm todo-postgres-migrate \
    		-path /migrations \
    		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@todo-postgres:5432/${POSTGRES_DB}?sslmode=disable \
    		$(action)

test-target:
	@echo "value: $(var)"

todoapp-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run cmd/todoapp/main.go