# 🚀 Service for Assigning Reviewers

Микросервис для автоматического назначения ревьюеров на Pull Request'ы.

## 🛠 Технологический стек

*   **Язык:** 1.24.2
*   **База данных:** PostgreSQL 15
*   **Роутер:** Chi (lightweight, idiomatic)
*   **Драйвер БД:** pgx/v5 (high performance connection pool)
*   **Инфраструктура:** Docker, Docker Compose
*   **Линтер:** golangci-lint

## ⚡️ Быстрый старт

Проект полностью контейнеризирован. Для удобства предусмотрен `Makefile`.

### 1. Запуск
```bash
make docker-up
```
*Альтернатива без make:* `docker-compose up --build`

**Что происходит автоматически:**
1.  Сборка Docker-образа (Multi-stage build).
2.  Запуск PostgreSQL.
3.  Применение SQL-миграций (создание таблиц).
4.  Запуск сервиса на порту `:8080`.

### 2. Остановка
```bash
make docker-down
```

## 🏛 Архитектура и решения

Проект построен по принципам **Clean Architecture** с четким разделением ответственности.

### Структура проекта
```text
.
├── cmd/                # Точка входа (main.go, migrator)
├── internal/
│   ├── entity/         # Доменные сущности (User, Team, PR)
│   ├── handler/        # HTTP Transport (Mapping JSON <-> Entity)
│   ├── usecase/        # Бизнес-логика (Алгоритмы выбора, транзакции)
│   ├── repository/     # Слой данных (PostgreSQL, pgx)
│   └── config/         # Конфигурация
├── migrations/         # SQL файлы миграций
├── tests/              # E2E тесты (Go) и нагрузочные тесты (k6)
└── openapi.yaml        # Спецификация API
```

## 🧪 Тестирование

### 1. Нагрузочное тестирование (k6)
Скрипт: `tests/load/script.js`

**Результаты:**
*   **RPS:** ~11 req/s (Требование: 5 req/s)
*   **Avg Latency:** 6.7 ms (Требование SLI: 300 ms)
*   **p(99) Latency:** 20.9 ms
*   **Success Rate:** 100%

<details>
<summary>📄 Показать лог k6</summary>

```text
  █ THRESHOLDS
    http_req_duration
    ✓ 'p(99)<300' p(99)=20.89ms

  █ TOTAL RESULTS
    checks_total.......: 463     22.245676/s
    checks_succeeded...: 100.00%
    http_req_duration..: avg=6.73ms max=117.16ms p(95)=8.1ms
    http_reqs..........: 232     11.146861/s
```
</details>

### 2. E2E Тестирование (Go)
Написан автоматический тест (`tests/e2e/`), проверяющий полный жизненный цикл:
*Создание команды -> Создание PR -> Проверка назначения ревьюеров -> Merge -> Проверка статуса.*

Запуск (при поднятом сервисе):
```bash
go test -v ./tests/e2e/...
```

## 📝 API Endpoints

Сервис работает на `http://localhost:8080`.

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/team/add` | Создать команду и участников |
| GET | `/team/get` | Получить команду и список участников |
| POST | `/users/setIsActive` | Изменить статус активности пользователя |
| GET | `/users/getReview` | Получить список PR, где пользователь ревьювер |
| POST | `/pullRequest/create` | Создать PR (авто-назначение ревьюверов) |
| POST | `/pullRequest/merge` | Принять PR (фиксация ревьюверов) |
| POST | `/pullRequest/reassign` | Сменить ревьювера |
| POST | `/team/mass-deactivate` | Массовая деактивация и переназначение |
| GET | `/stats` | Статистика по количеству ревью |

## 🧹 Линтер

Проект проверен `golangci-lint`. Конфигурация: `.golangci.yaml`.

Запуск проверки:
```bash
make lint
```
