.PHONY: build run fmt test docker-up docker-down clean help

# Переменные
BINARY_NAME=rsshub
GO=go
GOFUMPT=gofumpt

# Цвета для вывода
COLOR_RESET=\033[0m
COLOR_BOLD=\033[1m
COLOR_GREEN=\033[32m

help: ## Показать эту справку
	@echo "$(COLOR_BOLD)Available commands:$(COLOR_RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(COLOR_GREEN)%-15s$(COLOR_RESET) %s\n", $$1, $$2}'

build: ## Собрать приложение
	@echo "$(COLOR_BOLD)Building $(BINARY_NAME)...$(COLOR_RESET)"
	$(GO) build -o $(BINARY_NAME) .
	@echo "$(COLOR_GREEN)Build complete!$(COLOR_RESET)"

run: build ## Собрать и запустить приложение
	./$(BINARY_NAME) --help

fmt: ## Форматировать код с помощью gofumpt
	@echo "$(COLOR_BOLD)Formatting code...$(COLOR_RESET)"
	$(GOFUMPT) -w .
	@echo "$(COLOR_GREEN)Formatting complete!$(COLOR_RESET)"

fmt-check: ## Проверить форматирование
	@echo "$(COLOR_BOLD)Checking code formatting...$(COLOR_RESET)"
	@$(GOFUMPT) -l . | tee /dev/stderr | wc -l | grep -q '^0$$' && echo "$(COLOR_GREEN)All files properly formatted$(COLOR_RESET)" || (echo "Some files need formatting" && exit 1)

race: ## Проверить на data races
	@echo "$(COLOR_BOLD)Checking for data races...$(COLOR_RESET)"
	$(GO) run -race main.go --help
	@echo "$(COLOR_GREEN)No data races detected!$(COLOR_RESET)"

test: ## Запустить тесты
	@echo "$(COLOR_BOLD)Running tests...$(COLOR_RESET)"
	$(GO) test -v ./...

docker-up: ## Запустить Docker Compose
	@echo "$(COLOR_BOLD)Starting Docker containers...$(COLOR_RESET)"
	docker-compose up -d
	@echo "$(COLOR_GREEN)Containers started!$(COLOR_RESET)"
	@echo "Run: docker-compose exec rsshub sh"

docker-down: ## Остановить Docker Compose
	@echo "$(COLOR_BOLD)Stopping Docker containers...$(COLOR_RESET)"
	docker-compose down
	@echo "$(COLOR_GREEN)Containers stopped!$(COLOR_RESET)"

docker-logs: ## Показать логи Docker
	docker-compose logs -f

docker-rebuild: ## Пересобрать Docker образы
	@echo "$(COLOR_BOLD)Rebuilding Docker images...$(COLOR_RESET)"
	docker-compose up -d --build
	@echo "$(COLOR_GREEN)Rebuild complete!$(COLOR_RESET)"

clean: ## Очистить собранные файлы
	@echo "$(COLOR_BOLD)Cleaning...$(COLOR_RESET)"
	rm -f $(BINARY_NAME)
	$(GO) clean
	@echo "$(COLOR_GREEN)Clean complete!$(COLOR_RESET)"

deps: ## Установить зависимости
	@echo "$(COLOR_BOLD)Installing dependencies...$(COLOR_RESET)"
	$(GO) mod download
	$(GO) mod tidy
	@echo "$(COLOR_GREEN)Dependencies installed!$(COLOR_RESET)"

install-tools: ## Установить необходимые инструменты
	@echo "$(COLOR_BOLD)Installing tools...$(COLOR_RESET)"
	$(GO) install mvdan.cc/gofumpt@latest
	@echo "$(COLOR_GREEN)Tools installed!$(COLOR_RESET)"

.DEFAULT_GOAL := help