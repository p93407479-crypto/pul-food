# pul-food

Backend-сервис **Pul**, отвечающий за каталог ингредиентов, категорий и расчёт КБЖУ. Реализует gRPC-контракт `pul.food.v1` из [`pul-proto`](https://github.com/p93407479-crypto/pul-proto).

## Структура репозитория

- `cmd/pul-food/` — точка входа приложения
- `internal/config/` — загрузка и валидация конфигурации из переменных окружения
- `gen/proto/` — сгенерированный Go-код из `pul-proto` (не редактировать вручную)
- `migrations/` — SQL-миграции PostgreSQL (`goose`)
- `scripts/` — вспомогательные скрипты (валидация формата коммитов)
- `mise.toml` — фиксированные версии инструментов (`go`, `golangci-lint`, `buf`, `goose`, `gitleaks`, `lefthook`, `govulncheck`) и кроссплатформенные задачи
- `buf.gen.yaml` — конфигурация кодогенерации gRPC/Protobuf
- `.golangci.yml` — правила линтера и форматирования Go
- `lefthook.yml` — локальные Git-хуки (`pre-commit`, `commit-msg`)
- `docker-compose.yml` — локальный PostgreSQL для разработки
- `Dockerfile` — production multi-stage сборка сервиса

## Быстрый старт

Для фиксации версий инструментов и запуска задач используется [`mise`](https://mise.jdx.dev).

```bash
# 1. Разрешить конфиг репозитория, установить инструменты и Git-хуки (один раз)
mise trust
mise install
mise run hooks:install

# 2. Создать локальный .env из шаблона
cp .env.example .env

# 3. Поднять PostgreSQL в Docker
mise run up

# 4. Применить миграции (когда появятся)
mise run migrate:up

# 5. Запустить сервис
mise run run
```

## Основные команды

```bash
# Полная локальная проверка (форматирование, линтер, тесты, сборка)
mise run check

# Отформатировать Go-код / проверить форматирование
mise run fmt
mise run fmt:check

# Запустить тесты / отчёт по покрытию
mise run test
mise run test:cover

# Проверить уязвимости в зависимостях и утечки секретов
mise run vuln
mise run secrets

# Обновить сгенерированный gRPC-код из pul-proto (ветка main)
mise run proto

# Обновить сгенерированный gRPC-код из локальной папки ../pul-proto
mise run proto:local

# Остановить локальный Docker Compose
mise run down

# Посмотреть все доступные задачи
mise tasks
```
