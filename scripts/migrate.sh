#!/bin/bash

# Скрипт для применения миграций
# Использование: ./scripts/migrate.sh [up|down]

DIRECTION=${1:-up}
DATABASE_URL="X://X:X@localhost:5432/subscriptions?sslmode=disable"

if command -v migrate &> /dev/null; then
    migrate -path ./migrations -database "$DATABASE_URL" $DIRECTION
else
    echo "golang-migrate не установлен. Установите его:"
    echo "go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    exit 1
fi
