# ExpensesTracker

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/PostgreSQL-18-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/Redis-8-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis">
  <img src="https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose">
  <img src="https://img.shields.io/badge/Swagger-OpenAPI-85EA2D?style=for-the-badge&logo=swagger&logoColor=black" alt="Swagger">
</p>

<p align="center">
  <b>Backend-сервис для учета доходов, расходов, категорий, бюджетов и финансовой статистики.</b>
</p>

ExpensesTracker — учебно-практический backend-проект на Go. Пользователь может создавать категории, добавлять доходы и расходы, управлять бюджетами и получать статистику по своим операциям.

Приложение разделено на HTTP transport, service и repository. Для хранения данных используются PostgreSQL и Redis. Управление бюджетами и расчет их состояния вынесены в отдельный сервис [Budget](https://github.com/diekinari/budget), взаимодействие с которым происходит через gRPC.

---

## Что умеет проект

- Регистрация, авторизация и управление профилем пользователя.
- Создание, изменение и удаление категорий.
- CRUD и фильтрация транзакций, включая изменение даты операции.
- Управление бюджетами через HTTP API Tracker и gRPC API Budget.
- Передача расходов в Budget при создании, изменении и удалении транзакций.
- Финансовая статистика по пользователю, категориям и периоду, включая состояние бюджетов.
- Работа с транзакциями при временной недоступности Budget.
- Сессии через Redis, Swagger-документация и минимальный web-интерфейс.
- Запуск инфраструктуры через Docker Compose, миграции и автоматизированные тесты.

---

## Стек

| Категория | Технологии |
|---|---|
| Язык | Go 1.26 |
| База данных | PostgreSQL |
| Сессии | Redis |
| API | HTTP REST, gRPC, Protocol Buffers |
| Документация API | Swagger / OpenAPI |
| Миграции Tracker | golang-migrate v4.19.1 |
| Миграции Budget | Goose v3.24.1 |
| Логирование | zap |
| Конфигурация | envconfig, `.env`, `.env.budget` |
| Контейнеризация | Docker, Docker Compose |
| CI/CD | GitHub Actions |
| Frontend | HTML, CSS, JavaScript |

---

## Архитектура

```mermaid
flowchart TD
    Client[Browser / Postman / Client] --> HTTP[Tracker HTTP Server]
    HTTP --> Middleware[Middleware]
    Middleware --> Handlers[HTTP Handlers]
    Handlers --> Services[Service Layer]
    Services --> Repositories[Repository Layer]
    Repositories --> PostgreSQL[(Tracker PostgreSQL)]
    Services --> Redis[(Redis Sessions)]
    Services --> GRPC[gRPC Client]
    Repositories --> GRPC
    GRPC --> Budget[Budget Service]
    Budget --> BudgetDB[(Budget PostgreSQL)]
    HTTP --> Swagger[Swagger UI]
    HTTP --> Web[Static Web UI]
```

Tracker хранит пользователей, категории и транзакции. Budget самостоятельно хранит бюджеты и учитывает расходы в своей базе данных. Сервисы используют отдельные PostgreSQL и миграторы: `tracker-migrate` для Tracker и `migrate` для Budget.

При изменении расхода Tracker передает актуальные данные в Budget. При удалении расхода или категории связанные расходы отзываются. При недоступности Budget обычные операции Tracker остаются доступны, а ответ статистики сообщает об ошибке получения бюджетной части. Автоматическое восстановление пропущенных операций при возвращении Budget не предусмотрено; восстановление gRPC-соединения не равнозначно синхронизации данных.

Код внутри `internal/features` разделен по модулям:

```text
internal/features/
├── users/          # пользователи и сессии
├── category/       # категории
├── transaction/    # доходы и расходы
├── budget/         # HTTP API бюджетов и gRPC repository
├── static/         # финансовая и бюджетная статистика
├── health/         # проверка состояния приложения
└── web/            # отдача web-интерфейса
```

Общие компоненты:

```text
internal/core/
├── domain/         # доменные структуры
├── errors/         # обработка ошибок
├── logger/         # конфигурация логирования
├── repository/     # подключение к PostgreSQL и Redis
└── transport/      # HTTP server, middleware, routing

internal/infrastructure/
└── grpcclient/     # клиент сервиса Budget
```

---

## Основные сущности Tracker

```mermaid
erDiagram
    USERS ||--o{ CATEGORIES : owns
    USERS ||--o{ TRANSACTIONS : creates
    CATEGORIES ||--o{ TRANSACTIONS : contains

    USERS {
        int id
        string full_name
        string email
        string phone_number
        string password
        timestamptz time_add
    }

    CATEGORIES {
        int id
        string title
        int user_id
    }

    TRANSACTIONS {
        int id
        int sum
        string type_transaction
        timestamptz date
        int category_id
        string comments
        int user_id
        timestamptz time_create
        timestamptz time_changes
    }
```

Бюджеты находятся в отдельной базе Budget и связываются с пользователями и категориями по идентификаторам. Между базами нет общих внешних ключей.

---

## API

Базовый путь: `/api/v1`.

| Метод и путь | Назначение |
|---|---|
| `POST /users/register` | Регистрация |
| `POST /users/login` | Создание сессии |
| `POST /users/logout` | Завершение сессии |
| `GET`, `PATCH`, `DELETE /users` | Работа с текущим пользователем |
| `/category` | Создание и получение списка категорий |
| `/category/{id}` | Работа с отдельной категорией |
| `/transactions` | Создание и фильтрация транзакций |
| `/transactions/{id}` | Работа с отдельной транзакцией |
| `POST /budget` | Создание бюджета |
| `GET /budget` | Список бюджетов |
| `GET`, `PATCH`, `DELETE /budget/{id}` | Работа с отдельным бюджетом |
| `GET /static` | Финансовая и бюджетная статистика |
| `GET /health` | Проверка состояния Tracker |

Пользователь определяется по cookie-сессии. Для защищенных операций не нужно передавать `user_id` в теле запроса.

Swagger UI: http://localhost:8080/swagger/index.html

---

## Быстрый запуск через Docker Compose

### 1. Подготовить окружение

Потребуются Git, Docker с BuildKit, Docker Compose v2 с поддержкой `include`, удаленных Git-репозиториев и тегов `!reset`/`!override`, Make и Go 1.26 (для локального запуска и тестов).

Для скачивания приватного репозитория Budget и его Go-модуля требуется SSH-ключ с доступом к `diekinari/budget`.

```bash
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_ed25519
git ls-remote git@github.com:diekinari/budget.git HEAD
```

Если ключ имеет другое имя, укажите соответствующий путь. Docker использует SSH-агент; приватный ключ не нужно помещать в образ или репозиторий.

Для локальной работы с Go-модулем при использовании SSH:

```bash
export GOPRIVATE=github.com/diekinari/budget
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

Последняя команда меняет правила доступа к GitHub для текущего пользователя системы.

### 2. Клонировать репозиторий

```bash
git clone https://github.com/Hodorev-Evgeny/ExpensesTracker.git
cd ExpensesTracker
```

### 3. Создать файлы конфигурации

Оба файла обязательны для совместного запуска:

```bash
cp .env.example .env
cp .env.budget.example .env.budget
```

Пример `.env` для запуска Tracker в Docker Compose:

```env
HTTP_ADDR=:8080
HTTP_SHUTDOWN_TIMEOUT=30s
HTTP_ALLOWED_ORIGINS=http://localhost:8080,http://127.0.0.1:8080
HTTP_SECURE=false
HTTP_TIMEZONE=UTC

POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_HOST=data-base
POSTGRES_PORT=5432
POSTGRES_DB=expenses_tracker
POSTGRES_TIMEOUT=5s

REDIS_ADDR=redis-db:6379
REDIS_PASSWORD=redis
REDIS_DATABASE=0
REDIS_TIMEOUT=5s
REDIS_TTL=24h

LOGGER_LEVEL=DEBUG
LOGGER_FOLDER=/app

BUDGET_ADDR=budget:9091
BUDGET_TIMEOUT=5s
```

Пример `.env.budget` для локального окружения:

```env
GRPC_ADDR=:9091
SHUTDOWN_TIMEOUT=10s
LOG_LEVEL=debug

PGHOST=postgres
PGPORT=5432
PGUSER=budget
PGPASSWORD=budget
PGDATABASE=budget
PGSSLMODE=disable
PG_TIMEOUT=5s

GRPC_PUBLISH=127.0.0.1:9091:9091
PG_PUBLISH=127.0.0.1:5433:5432

GOOSE_VERSION=v3.24.1
```

| Параметры Budget | Назначение |
|---|---|
| `GRPC_ADDR` | Адрес gRPC-сервера внутри контейнера |
| `PGHOST`, `PGPORT` | Адрес PostgreSQL Budget внутри Docker-сети; для локального процесса используются опубликованные адрес и порт |
| `PGUSER`, `PGPASSWORD`, `PGDATABASE` | Пользователь, пароль и имя отдельной базы Budget |
| `PGSSLMODE`, `PG_TIMEOUT` | SSL-режим и таймаут подключения к базе |
| `GRPC_PUBLISH`, `PG_PUBLISH` | Публикация портов Budget и его базы на хосте |
| `GOOSE_VERSION` | Закрепленная версия мигратора Budget |
| `SHUTDOWN_TIMEOUT`, `LOG_LEVEL` | Таймаут остановки и уровень логирования |

Настройки подключения внутри контейнеров определяются также подключаемым Compose-файлом Budget. Проверить итоговую конфигурацию можно командой `docker compose config` после установки `PROJECT_ROOT`.

Внутри Docker Tracker обращается к `budget:9091`. При запуске Tracker на хосте используется `localhost:9091`. PostgreSQL Tracker и Budget используют разные базы и контейнеры; при публикации на хосте используются разные порты (5432 и 5433 соответственно).

Приведенные пароли предназначены только для локальной разработки. Реальные `.env` и `.env.budget` не должны попадать в Git или Docker build context. В репозитории хранятся только шаблоны `.example`.

### 4. Запустить оба сервиса

```bash
make tracker-deploy-run
```

Compose подключает конфигурацию Budget из его репозитория, собирает образы, запускает PostgreSQL и Redis, выполняет миграции и запускает Tracker после успешного завершения его мигратора и готовности Budget.

Приложение: http://localhost:8080

Проверка:

```bash
curl -fsS http://localhost:8080/api/v1/health
```

### 5. Остановить окружение

Чтобы остановить все сервисы совместного окружения:

```bash
export PROJECT_ROOT="$(pwd)"
docker compose down
```

Команда не удаляет постоянные данные баз. `make tracker-deploy-stop` предназначена для остановки Tracker, а не всего набора сервисов.

---

## Запуск для разработки

Поднять инфраструктуру, Budget и пробросы портов:

```bash
export PROJECT_ROOT="$(pwd)"
make env-up
docker compose up -d --build budget forwarder-port forwarder-port-redis
make migrate-up
```

Для локального запуска Tracker в `.env` установите:

```env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
REDIS_ADDR=localhost:6379
BUDGET_ADDR=localhost:9091
```

Запустить приложение из исходников:

```bash
make app-run
```

Перед последующим запуском Tracker в Docker верните адреса `data-base`, `redis-db:6379` и `budget:9091`.

### Backfill существующих расходов

Если в Tracker уже были расходы до подключения Budget, их можно отправить в сервис отдельной командой:

```bash
make send-transaction
```

Для выполнения команды на хосте нужны доступная база Tracker через порт 5432, работающий Budget и `BUDGET_ADDR=localhost:9091`. Backfill передает существующие транзакции, а не преобразует архивные лимиты в бюджеты.

---

## Миграции

Tracker использует `golang-migrate`, Budget — Goose. У каждого сервиса собственная база и история миграций.

Создать SQL-миграцию Tracker:

```bash
make migrate-create seq=add_some_feature
```

Применить миграции Tracker:

```bash
make migrate-up
```

Откатить миграции Tracker:

```bash
make migrate-down
```

Эта команда передает `down` без количества шагов, поэтому может откатить все миграции. Не используйте ее для проверки одного шага на рабочей базе.

### Архивирование старых лимитов

Миграция `000006_remove_legacy_limits` предусматривает сохранение прежних данных в `trackerapp.spending_limit_archive` и связей категорий в `trackerapp.category_limit_archive`. После архивирования старая таблица и поле связи удаляются из рабочей схемы.

При откате восстанавливаются таблица, данные, связи существующих пользователей и категорий, а также последовательность идентификаторов. Записи удаленных после миграции пользователей и категорий не восстанавливаются. Архивные данные не используются приложением и не превращаются автоматически в активные бюджеты: для такого переноса необходимо отдельно согласовать соответствие периода, суммы, часового пояса и категорий.

Проверку up/down следует выполнять на отдельной заполненной тестовой базе: сохранить исходные строки и связи, применить миграцию, проверить архив, откатить один шаг и сравнить восстановленные данные с исходными. Также следует проверить повторное применение миграции и создание новой записи без конфликта идентификаторов.

---

## Тестирование

Обычные тесты, race detector и проверки сборки:

```bash
go test ./...
go test -race -count=1 ./...
go build ./...
go vet ./...
```

Интеграционные тесты при подготовленном окружении:

```bash
make test-integration
```

Проверка компиляции и запуск cross-service теста backfill (нужны работающие Tracker PostgreSQL и Budget, конфигурация для хоста):

```bash
set -a
. ./.env
set +a
go test -tags=crossservice ./cmd/backfill -run '^$'
go test -tags=crossservice -count=1 -v ./cmd/backfill
```

### E2E-тесты

Для запуска нужны Docker Compose, Go, доступ к приватному Budget через SSH и оба файла конфигурации.

```bash
make test-e2e
```

Команда создает отдельный Compose-проект с уникальным именем, собирает сервисы, поднимает тестовые базы, выполняет миграции и запускает сценарий с тегом `e2e`. Порты Tracker и Budget назначаются динамически. После завершения теста Compose-окружение удаляется.

Сценарий проверяет создание расходов и бюджетов, повторный Apply, изменение категории и даты через Tracker, отзыв расходов, статистику до и во время отказа Budget, возвращение Budget и удаление категории со связанными расходами.

Для проверки изоляции можно запустить `make test-e2e` одновременно в двух терминалах. Результаты тестов оцениваются по фактическому выводу команд.

---

## Swagger

Сгенерировать документацию:

```bash
export PROJECT_ROOT="$(pwd)"
docker compose build swagger
make swagger-generate
```

Swagger использует SSH-агент для доступа к приватной protobuf-зависимости Budget. Документация генерируется в `docs/` и подключается при старте приложения.

---

## CI/CD

В репозитории используется GitHub Actions для автоматизации проверок, сборки и деплоя. Для совместного запуска Tracker и Budget в CI и на сервере необходимо подготовить оба файла конфигурации и обеспечить доступ к приватному репозиторию Budget. Секреты должны передаваться через защищенные переменные окружения, а не храниться в репозитории.

---

## Структура проекта

```text
.
├── .github/workflows/        # GitHub Actions
├── cmd/
│   ├── trackerapp/           # точка входа приложения и Dockerfile
│   └── backfill/             # отправка существующих расходов в Budget
├── docs/                     # Swagger/OpenAPI
├── internal/
│   ├── core/                 # общая инфраструктура
│   ├── features/             # бизнес-модули
│   └── infrastructure/      # gRPC-клиент Budget
├── migrations/               # SQL-миграции Tracker
├── public/                   # web-интерфейс
├── test/e2e/                 # E2E-сценарий и Compose-конфигурация
├── .env.example              # шаблон конфигурации Tracker
├── .env.budget.example       # шаблон конфигурации Budget
├── docker-compose.yaml       # совместное окружение Tracker и Budget
├── Makefile                  # команды запуска, тестов и миграций
├── config.go                 # конфигурация PostgreSQL
└── go.mod                    # зависимости Go
```

---

## Примеры запросов

### Регистрация пользователя

```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H 'Content-Type: application/json' \
  -d '{"full_name":"John Doe","email":"john@example.com","phone":"+71112223344","password":"password123"}'
```

### Вход и сохранение cookie

```bash
curl -c cookies.txt -X POST http://localhost:8080/api/v1/users/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"john@example.com","password":"password123"}'
```

### Создание категории

```bash
curl -b cookies.txt -X POST http://localhost:8080/api/v1/category \
  -H 'Content-Type: application/json' \
  -d '{"category_name":"Food"}'
```

В следующих примерах замените `1` на ID созданной категории.

### Создание транзакции

```bash
curl -b cookies.txt -X POST http://localhost:8080/api/v1/transactions \
  -H 'Content-Type: application/json' \
  -d '{"sum":1200,"type":"Expenditure","date":"2026-01-02T15:04:05+03:00","category_id":1,"comments":"Lunch"}'
```

### Получение бюджетов

```bash
curl -b cookies.txt http://localhost:8080/api/v1/budget
```

### Получение статистики

```bash
curl -b cookies.txt 'http://localhost:8080/api/v1/static?category_id=1'
```

Бюджетная часть ответа содержит `static_budget`. При ошибке взаимодействия с Budget возвращается `statistics_status`, при этом обычная статистика Tracker остается доступной.

Не добавляйте `cookies.txt` в Git: файл содержит данные сессии.

---

## Roadmap

- [ ] Расширить покрытие бизнес-логики тестами.
- [ ] Добавить экспорт операций в CSV.
- [ ] Добавить метрики и расширенные проверки готовности сервисов.
- [ ] Определить правила автоматической синхронизации пропущенных расходов после отказа Budget.

---

## Автор

**Evgeny Hodorev**

GitHub: [Hodorev-Evgeny](https://github.com/Hodorev-Evgeny)
