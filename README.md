# Subscription Service

Тестовое задание на позицию Junior Golang Developer (Effective Mobile).

REST-сервис для агрегации данных об онлайн-подписках пользователей с поддержкой полного CRUDL-цикла, расчетом суммарной стоимости подписок за период и автоматическим развертыванием через Docker Compose.

## Требования (из ТЗ)

Реализованы все требования Effective Mobile:

1. ✅ **CRUDL-операции** - полный набор операций для работы с подписками
2. ✅ **Расчет суммарной стоимости** - ручка для подсчета стоимости за период с фильтрацией
3. ✅ **PostgreSQL** - СУБД для хранения данных подписок с SQL-миграциями
4. ✅ **Логирование** - структурированные логи в JSON формате (slog)
5. ✅ **Конфигурация** - единый источник конфигурации через `.env` файл
6. ✅ **Swagger-документация** - полная документация API с OpenAPI 3.0
7. ✅ **Docker Compose** - одна команда для запуска сервиса с БД и миграциями

## Архитектура проекта

Проект использует **layered architecture** для четкого разделения ответственности:

```
cmd/main/main.go
    ↓
internal/http/handler/    ← Обработка HTTP-запросов, валидация, маршрутизация
    ↓
internal/service/         ← Бизнес-логика (расчеты, преобразования дат)
    ↓
internal/repository/      ← Работа с БД (SQL-запросы, миграции)
    ↓
internal/domain/          ← Модели данных, ошибки (ErrNotFound)
```

**Преимущества подхода:**
- Независимость слоев (изменение БД не влияет на handler)
- Переиспользование бизнес-логики

## Стек технологий

| Компонент | Описание |
|-----------|---------|
| **Go 1.26** | Язык программирования |
| **Gin v1.9** | HTTP-фреймворк и маршрутизатор |
| **PostgreSQL 16** | РЕЛЯЦИОННАЯ СУБД |
| **sqlx** | Работа с БД (query execution и mapping) |
| **swaggo v1.8** | Генерация Swagger/OpenAPI документации |
| **slog** | Структурированное логирование |
| **migrate/migrate** | Управление миграциями БД |
| **Docker & Compose** | Контейнеризация и оркестрация |

## Модель данных подписки

Каждая запись о подписке содержит:

| Поле | Тип | Описание |
|------|-----|---------|
| `id` | UUID | Уникальный идентификатор подписки (автогенерируется) |
| `user_id` | UUID | ID пользователя (не требуется проверка существования) |
| `service_name` | string | Название сервиса (Yandex Plus, Netflix, etc) |
| `price` | integer | Стоимость в рублях за месяц (целое число, копейки не учитываются) |
| `start_date` | date | Дата начала подписки (хранится как 1-е число месяца) |
| `end_date` | date | Дата окончания (опциональная, если NULL → подписка активна) |
| `created_at` | timestamp | Время создания записи |
| `updated_at` | timestamp | Время последнего обновления |

**Формат дат на уровне API:** `MM-YYYY` (например: `07-2025` для июля 2025)

## Установка и запуск

### Требования

- **Docker 24+** и **Docker Compose v2+** (рекомендуемый способ)
- **ИЛИ**: Go 1.26+, PostgreSQL 16+, migrate CLI (локальный запуск)
- Свободные порты:
  - `8080` для API (переопределяется `APP_PORT`)
  - `5432` для PostgreSQL (переопределяется `POSTGRES_PORT`)

### Быстрый старт (Docker Compose - рекомендуется)

```bash
# 1. Клонируем репозиторий и переходим в папку
git clone <repo-url>
cd subscription-service

# 2. Копируем пример конфигурации (опционально, .env уже есть)
cp .env.example .env

# 3. Запускаем все сервисы
docker compose up --build

# 4. API доступен по http://localhost:8080/api
# 5. Swagger доступен по http://localhost:8080/swagger/index.html
```

## Конфигурация

Все параметры конфигурации загружаются из **переменных окружения** (`.env` файл):

```bash
# Приложение
APP_PORT=8080

# PostgreSQL подключение
POSTGRES_HOST=postgres
POSTGRES_PORT=5432
POSTGRES_USER=subscription_user
POSTGRES_PASSWORD=subscription_pass
POSTGRES_DB=subscription_service
POSTGRES_SSLMODE=disable

# Полная строка подключения (используется в приложении)
DATABASE_URL=postgres://subscription_user:subscription_pass@postgres:5432/subscription_service?sslmode=disable
```

**Как конфигурация работает:**
1. В коде есть значения по умолчанию (для локального развития)
2. При запуске приложение проверяет `.env` файл
3. Переменные из `.env` переопределяют defaults
4. Docker Compose передает `.env` в контейнер через `env_file`

**Для Docker Compose:**
- Файл `.env` размещается в корне проекта
- Docker автоматически читает его и передает в контейнеры

## API-эндпоинты

Все эндпоинты находятся под префиксом `/api`.

### 1. CREATE - Создание подписки

```bash
curl -X POST http://localhost:8080/api/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

**Ответ (201 Created):**
```json
{
  "id": "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d",
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "created_at": "2025-07-15T10:30:00Z",
  "updated_at": "2025-07-15T10:30:00Z"
}
```

### 2. LIST - Получить список подписок

```bash
curl "http://localhost:8080/api/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=10&offset=0"
```

**Параметры:**
- `user_id` (UUID, опционально) - фильтр по пользователю
- `service_name` (string, опционально) - поиск по названию (ILIKE)
- `start_from` (MM-YYYY, опционально) - начало периода
- `start_to` (MM-YYYY, опционально) - конец периода
- `limit` (int, 1-100, default: 10) - размер страницы
- `offset` (int, default: 0) - смещение

**Ответ (200 OK):**
```json
{
  "items": [
    {
      "id": "...",
      "service_name": "Yandex Plus",
      "price": 400,
      "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
      "start_date": "07-2025",
      "end_date": null,
      "created_at": "2025-07-15T10:30:00Z",
      "updated_at": "2025-07-15T10:30:00Z"
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

### 3. READ - Получить подписку по ID

```bash
curl http://localhost:8080/api/subscriptions/a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d
```

**Ответ (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d",
  "service_name": "Yandex Plus",
  "price": 400,
  ...
}
```

**Если не найдена (404 Not Found):**
```json
{
  "error": "not found"
}
```

### 4. UPDATE - Обновить подписку

```bash
curl -X PUT http://localhost:8080/api/subscriptions/a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d \
  -H "Content-Type: application/json" \
  -d '{
    "price": 500,
    "end_date": "12-2025"
  }'
```

**Поддерживает частичное обновление** (передайте только нужные поля).

**Ответ (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d",
  "service_name": "Yandex Plus",
  "price": 500,
  "end_date": "12-2025",
  ...
}
```

### 5. DELETE - Удалить подписку

```bash
curl -X DELETE http://localhost:8080/api/subscriptions/a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d
```

**Ответ (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d"
}
```

### 6. SUMMARY - Расчет суммарной стоимости за период

```bash
curl "http://localhost:8080/api/subscriptions/summary?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

**Параметры:**
- `from` (MM-YYYY, **требуется**) - начало периода
- `to` (MM-YYYY, **требуется**) - конец периода
- `user_id` (UUID, опционально) - фильтр по пользователю
- `service_name` (string, опционально) - фильтр по названию сервиса

**Логика расчета:**
- Подписка учитывается если она активна хотя бы частично в периоде [from, to]
- Если подписка действует несколько месяцев в периоде → стоимость умножается на кол-во месяцев
- Пример: подписка 400₽/мес с 07-2025 по 12-2025 в периоде 01-2025 до 12-2025 = 400 × 6 месяцев = 2400₽

**Ответ (200 OK):**
```json
{
  "total_cost": 2400,
  "currency": "RUB",
  "period": {
    "from": "01-2025",
    "to": "12-2025"
  }
}
```

## Swagger-документация

После запуска сервис автоматически генерирует и предоставляет Swagger-документацию.

**Доступ к Swagger UI:**
```
http://localhost:8080/swagger/index.html
```

Все эндпоинты задокументированы с:
- Полным описанием параметров
- Примерами запросов/ответов
-코ды ошибок (400, 404, 500)

## Структура проекта

```
.
├── .env                              ← Конфигурация (переменные окружения)
├── .env.example                      ← Шаблон конфигурации
├── Dockerfile                        ← Описание образа приложения
├── docker-compose.yml                ← Оркестрация сервисов (postgres, app)
├── README.md                         ← Этот файл
│
├── cmd/
│   └── main/
│       └── main.go                   ← Точка входа, инициализация, маршруты
│
├── internal/
│   ├── config/
│   │   └── config.go                 ← Загрузка конфигурации из .env
│   ├── domain/
│   │   └── subscriptions.go          ← Модели данных, ошибки
│   ├── http/
│   │   ├── dto/
│   │   │   └── subscriptions.go      ← Request/Response контракты
│   │   └── handler/
│   │       └── handler.go            ← HTTP-обработчики (6 эндпоинтов)
│   ├── repository/
│   │   └── subscriptions_repository.go ← SQL-запросы к БД
│   └── service/
│       └── service.go                ← Бизнес-логика (валидация, расчеты)
│
├── docs/                             ← Сгенерированная Swagger-документация
│   └── docs.go
│
├── migrations/                       ← SQL-миграции для инициализации БД
│   └── 000001_init.up.sql
│
├── go.mod                            ← Модуль Go, зависимости
└── go.sum                            ← Хеши зависимостей
```

## Примеры использования

### cURL

```bash
# Создание подписки
curl -X POST http://localhost:8080/api/subscriptions \
  -H "Content-Type: application/json" \
  -d '{"service_name":"Netflix","price":350,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"01-2025"}'

# Список всех подписок
curl http://localhost:8080/api/subscriptions

# Расчет стоимости за год 2025
curl "http://localhost:8080/api/subscriptions/summary?from=01-2025&to=12-2025"

# Удаление подписки
curl -X DELETE http://localhost:8080/api/subscriptions/a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d
```

## Управление Docker Compose

```bash
# Запуск в режиме разработки (с логами)
docker compose up

# Запуск в фоне
docker compose up -d

# Просмотр логов
docker compose logs -f app

# Остановка сервисов
docker compose down

# Остановка И удаление volume БД (очистка)
docker compose down -v

# Пересборка образов
docker compose build --no-cache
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
5. Конфигурация через env - выполнено
6. Swagger-документация - выполнено
7. Запуск через Docker Compose - выполнено
