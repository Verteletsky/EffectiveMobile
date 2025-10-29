# Быстрый старт

## Запуск через Docker Compose (самый простой способ)

```bash
# 1. Клонируйте репозиторий (если нужно)
# git clone https://github.com/Verteletsky/EffectiveMobile

# 2. Перейдите в директорию проекта
cd EffectiveMobileTest

# 3. Запустите все сервисы
docker-compose up -d

# 4. Проверьте, что все запущено
docker-compose ps

# 5. Проверьте логи
docker-compose logs -f app
```

Сервис будет доступен по адресу: `http://localhost:8080`

## Проверка работы

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Ожидаемый ответ: `{"status":"ok"}`

### 2. Swagger документация
Откройте в браузере: `http://localhost:8080/swagger/index.html`

### 3. Создание подписки
```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### 4. Получение списка подписок
```bash
curl http://localhost:8080/api/v1/subscriptions?page=1&page_size=10
```

### 5. Подсчет стоимости
```bash
curl -X POST http://localhost:8080/api/v1/subscriptions/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "start_date": "01-2025",
    "end_date": "12-2025",
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba"
  }'
```

## Локальный запуск (без Docker)

### Требования
- Go 1.23+
- PostgreSQL 15+
- golang-migrate (опционально)

### Шаги

1. **Установите зависимости**
```bash
make install-deps
# или
go mod download
```

2. **Настройте PostgreSQL**
```bash
createdb subscriptions
```

3. **Примените миграции**
```bash
make migrate-up
# или вручную:
migrate -path ./migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up
```

4. **Настройте конфигурацию**
Скопируйте `.env.example` в `.env` и настройте параметры (или используйте значения по умолчанию из `config.yaml`)

5. **Запустите сервис**
```bash
make run
# или
go run cmd/main.go
```

## Генерация Swagger документации

После изменения API необходимо сгенерировать Swagger документацию:

```bash
make swagger
```

Это создаст файлы в директории `docs/`.

## Остановка сервисов

```bash
# Остановка Docker Compose
docker-compose down

# Остановка с удалением данных (⚠️ удалит все данные БД)
docker-compose down -v
```

## Проблемы при запуске

### Порт уже занят
Измените порт в `config.yaml` или `.env`:
```yaml
server:
  port: 8081  # вместо 8080
```

### База данных недоступна
Проверьте, что PostgreSQL запущен и доступен:
```bash
# Проверка через Docker
docker-compose ps postgres

# Проверка соединения
psql -h localhost -U postgres -d subscriptions
```

### Ошибки миграций
Если миграции уже применены, можно пропустить их:
```bash
docker-compose up migrate --force-recreate
```

## Следующие шаги

- Прочитайте `README.md` для подробной документации
- Используйте Swagger UI для тестирования API
