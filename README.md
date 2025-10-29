# Subscriptions Service

Высокопроизводительный REST-сервис для управления онлайн-подписками пользователей с целевой производительностью 50K+ RPS.

## Возможности

- ✅ CRUDL операции над подписками
- ✅ Подсчет суммарной стоимости подписок за период с фильтрацией
- ✅ PostgreSQL с миграциями
- ✅ Структурированное логирование
- ✅ Конфигурация через .env и YAML
- ✅ Swagger документация
- ✅ Docker Compose для запуска
- ✅ Оптимизация для высокой нагрузки

## Архитектура

Проект следует принципам Clean Architecture с разделением на слои:

```
├── cmd/main.go              # Точка входа приложения
├── internal/
│   ├── config/              # Конфигурация
│   ├── database/            # Подключение к БД
│   ├── handler/             # HTTP handlers
│   ├── logger/              # Логирование
│   ├── model/               # Модели данных
│   ├── repository/          # Слой доступа к данным
│   └── router/              # HTTP роутинг
├── migrations/              # SQL миграции
└── docker-compose.yml       # Docker Compose конфигурация
```

## Быстрый старт

### Через Docker Compose (рекомендуется)

```bash
# Запуск всех сервисов
docker-compose up -d

# Просмотр логов
docker-compose logs -f app

# Остановка
docker-compose down
```

Сервис будет доступен по адресу: `http://localhost:8080`

Swagger документация: `http://localhost:8080/swagger/index.html`

### Локальный запуск

1. Установите зависимости:
```bash
go mod download
```

2. Настройте PostgreSQL и создайте базу данных:
```bash
createdb subscriptions
```

3. Выполните миграции (см. раздел Миграции)

4. Скопируйте `.env.example` в `.env` и настройте параметры

5. Запустите приложение:
```bash
make run
# или
go run cmd/main.go
```

## API Endpoints

### Subscriptions

- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Список подписок (с пагинацией)
- `GET /api/v1/subscriptions/{id}` - Получить подписку по ID
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `POST /api/v1/subscriptions/calculate` - Подсчитать стоимость за период

### Health Check

- `GET /health` - Проверка здоровья сервиса

## Примеры запросов

### Создание подписки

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

### Подсчет стоимости

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "start_date": "01-2025",
    "end_date": "12-2025",
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "service_name": "Yandex Plus"
  }'
```

## Конфигурация

Конфигурация загружается из `config.yaml` с возможностью переопределения через переменные окружения (.env файл).

Основные параметры:

- `SERVER_HOST`, `SERVER_PORT` - настройки сервера
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` - настройки БД
- `DB_MAX_CONNECTIONS` - максимальное количество соединений (критично для производительности)
- `LOG_LEVEL`, `LOG_FORMAT` - настройки логирования

## Миграции

Миграции автоматически применяются при первом запуске через Docker Compose (файлы в `./migrations` копируются в `/docker-entrypoint-initdb.d`).

Для ручного применения миграций используйте `golang-migrate`:

```bash
# Установка
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Применение
make migrate-up
```

## Оптимизации для высокой нагрузки

- Connection pooling с настраиваемым лимитом соединений
- Подготовленные запросы (prepared statements)
- Индексы в БД для ускорения запросов
- Оптимизированный HTTP роутер (Gin в Release mode)
- Таймауты для предотвращения зависаний
- Graceful shutdown

## Разработка

```bash
# Установка всех зависимостей (включая инструменты)
make install-deps

# Генерация Swagger документации
make swagger

# Запуск тестов
make test

# Сборка
make build

# Локальный запуск
make run
```

## Swagger документация

После первого запуска или изменения API необходимо сгенерировать Swagger документацию:

```bash
# Установите swag если еще не установлен
go install github.com/swaggo/swag/cmd/swag@latest

# Генерируйте документацию
make swagger
```

Swagger UI будет доступен по адресу: `http://localhost:8080/swagger/index.html`

## Лицензия

MIT
