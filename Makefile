# Nexus — единая точка входа для локальной разработки.
# `make check` — единая проверка кода, одинаковая на машинах всех разработчиков.

BACKEND_DIR         := backend
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT       := $(CURDIR)/$(BACKEND_DIR)/bin/golangci-lint
COMPOSE             ?= docker compose
COMPOSE_FILE        := deploy/docker-compose.yml

.DEFAULT_GOAL := help
.PHONY: help up down run test build vet fmt lint check tools

help: ## Показать список целей
	@awk 'BEGIN {FS = ":.*?## "}; /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Поднять окружение (docker compose up -d)
	@test -f "$(COMPOSE_FILE)" || { echo "Не найден $(COMPOSE_FILE)"; exit 1; }
	$(COMPOSE) -f "$(COMPOSE_FILE)" up -d

down: ## Остановить окружение (docker compose down)
	@test -f "$(COMPOSE_FILE)" || { echo "Не найден $(COMPOSE_FILE)"; exit 1; }
	$(COMPOSE) -f "$(COMPOSE_FILE)" down

run: ## Запустить сервер локально
	cd $(BACKEND_DIR) && go run ./cmd/server

test: ## Тесты (с race-детектором)
	cd $(BACKEND_DIR) && go test -race ./...

vet: ## go vet
	cd $(BACKEND_DIR) && go vet ./...

build: ## Собираем
	cd $(BACKEND_DIR) && go build ./...

fmt: tools ## Отформатировать код (gofmt + goimports)
	cd $(BACKEND_DIR) && "$(GOLANGCI_LINT)" fmt ./...

lint: tools ## Запустить линтер
	cd $(BACKEND_DIR) && "$(GOLANGCI_LINT)" run ./...

check: build vet lint test ## Всё, что проверяет CI: build + vet + lint + test -race

tools: ## Установить golangci-lint в локальный backend/bin
	@if ! "$(GOLANGCI_LINT)" version 2>/dev/null | grep -q "version $(GOLANGCI_LINT_VERSION:v%=%)"; then \
		echo "installing golangci-lint $(GOLANGCI_LINT_VERSION)..."; \
		cd $(BACKEND_DIR) && GOBIN="$(CURDIR)/$(BACKEND_DIR)/bin" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION); \
	fi