# backend

- Из `graph-api/openapi.yaml` генерируются клиент `graph-admin-api` (`make gen` в `graph-admin-api`) и типы фронтенда (`pnpm gen:api` в `frontend`). Если меняешь API `graph-api`, обнови спеку (`make openapi` в `graph-api`), перегенерируй оба и закоммить все изменения.
- Интеграционные тесты под build-тегом `integration`, Postgres через testcontainers (нужен Docker). Обычный `go test` их не запускает, используй `make integration-test`.
- Каркас graph-api и graph-admin-api пока одинаковый: меняешь его в одном модуле, повтори в другом. В будущем общий код будет вынесен.
