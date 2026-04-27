# Subscription Service

Тестовое задание на позицию Junior Golang Developer (Effective Mobile).

REST-сервис для агрегации данных об онлайн-подписках пользователей.

## Возможности

- CRUDL-операции по подпискам:
  - создание подписки
  - получение списка подписок с фильтрацией и пагинацией
  - получение подписки по ID
  - обновление подписки
  - удаление подписки
- Ручка для подсчета суммарной стоимости подписок за период
- Хранение данных в PostgreSQL
- SQL-миграции для инициализации схемы БД
- Структурированные логи (`slog`)
- Конфигурация через переменные окружения (`.env`)
- Swagger-документация
- Запуск через Docker Compose

## Стек

- Go
- Gin
- PostgreSQL
- swaggo (`swag`, `gin-swagger`)
- Docker / Docker Compose

## Модель данных

Поля записи о подписке:

- `service_name` - название сервиса подписки
- `price` - стоимость в рублях за месяц (целое число)
- `user_id` - UUID пользователя
- `start_date` - дата начала в формате `MM-YYYY` (на уровне API)
- `end_date` - опциональная дата окончания в формате `MM-YYYY` (на уровне API)

## Требования для запуска

- Docker 24+ (или совместимая версия)
- Docker Compose v2+
- Свободные порты:
  - `8080` для API (или значение из `APP_PORT`)
  - `5432` для PostgreSQL (или значение из `POSTGRES_PORT`)

## Конфигурация

Скопируйте шаблон переменных окружения:

```bash
cp .env.example .env
```

Основные переменные:

- `APP_PORT`
- `POSTGRES_HOST`
- `POSTGRES_PORT`
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `POSTGRES_SSLMODE`
- `DATABASE_URL` (опционально; если пусто, DSN собирается из `POSTGRES_*`)

## Запуск через Docker Compose

Запуск всех сервисов:

```bash
docker compose up --build
```

Что поднимется:

1. `postgres` - база данных
2. `migrate` - применение миграций из `migrations/*.up.sql`
3. `app` - API-сервис

После старта сервис доступен по адресам:

- API: `http://localhost:8080/api`
- Swagger UI: `http://localhost:8080/swagger/index.html`
- Healthcheck: `http://localhost:8080/healthz`

Остановка сервисов:

```bash
docker compose down
```

Остановка с удалением volume базы:

```bash
docker compose down -v
```

## Сборка бинарника

Локальная сборка:

```bash
go build -o bin/subscription-service ./cmd/main
```

Запуск собранного бинарника:

```bash
./bin/subscription-service
```

## API-эндпоинты

Базовый префикс: `/api`

- `POST /subscriptions` - создать подписку
- `GET /subscriptions` - список подписок (`user_id`, `service_name`, `start_from`, `start_to`, `limit`, `offset`)
- `GET /subscriptions/{id}` - получить подписку по ID
- `PUT /subscriptions/{id}` - обновить подписку
- `DELETE /subscriptions/{id}` - удалить подписку
- `GET /subscriptions/summary` - суммарная стоимость за период (`from`, `to`, опционально `user_id`, `service_name`)

## Пример запроса на создание

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```

## Swagger

Сгенерированная документация находится в `docs/`.

Перегенерация после изменения аннотаций:

```bash
swag init -g main.go -d cmd/main,internal/http/handler,internal/http/dto -o docs --parseInternal
```

## Миграции

- Up: `migrations/000001_init.up.sql`
- Down: `migrations/000001_init.down.sql`

## Логирование

Используется структурированное логирование в JSON-формате через `log/slog`.

## Покрытие требований ТЗ

1. CRUDL-ручки для подписок - выполнено
2. Ручка подсчета суммарной стоимости с фильтрами - выполнено
3. PostgreSQL + миграции - выполнено
4. Логирование - выполнено
5. Конфигурация через `.env` - выполнено
6. Swagger-документация - выполнено
7. Запуск через Docker Compose - выполнено
