.PHONY: build run test clean docker-build docker-up docker-down migrate

# Переменные
BINARY_NAME=subscriptions-service
DOCKER_COMPOSE=docker-compose

# Сборка приложения
build:
	go build -o bin/$(BINARY_NAME) ./cmd/main.go

# Запуск приложения локально
run: build
	./bin/$(BINARY_NAME)

# Запуск тестов
test:
	go test -v ./...

# Очистка
clean:
	rm -rf bin/
	go clean

# Сборка Docker образа
docker-build:
	$(DOCKER_COMPOSE) build

# Запуск через Docker Compose
docker-up:
	$(DOCKER_COMPOSE) up -d

# Остановка Docker Compose
docker-down:
	$(DOCKER_COMPOSE) down

# Запуск с логами
docker-logs:
	$(DOCKER_COMPOSE) logs -f app

# Установка зависимостей
deps:
	go mod download
	go mod tidy

# Генерация Swagger документации
swagger:
	@which swag > /dev/null || (echo "Установите swag: go install github.com/swaggo/swag/cmd/swag@latest" && exit 1)
	swag init -g cmd/main.go -o docs

# Миграции (если используете golang-migrate)
migrate-up:
	./scripts/migrate.sh up

migrate-down:
	./scripts/migrate.sh down

# Проверка и установка зависимостей
install-deps:
	@echo "Установка зависимостей..."
	@which swag > /dev/null || go install github.com/swaggo/swag/cmd/swag@latest
	@which migrate > /dev/null || go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go mod download
	go mod tidy
