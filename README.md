# Граф связей для выявления мошеннических групп

## Запуск локально

Нужны Docker и `make`:

```bash
make up    # поднять Postgres, оба API и фронт
make logs  # смотреть логи
make down  # остановить
```

- Фронт аналитика: http://localhost:3000
- Админка: http://localhost:3000/admin/ (пока каркас)
- graph-api: http://localhost:8080
- graph-admin-api: http://localhost:8081

`.env` создаётся из `.env.example` при первом `make up`; в нём порты и пароли Postgres. Все документы и ссылки для сдачи: [docs/README.md](docs/README.md).

После запуска список групп пуст. Чтобы увидеть результат, запусти сценарий `device_farm`:

1. Открой [документацию admin API](http://localhost:8081/docs) и найди `POST /admin-api/v1/scenarios/{scenario_id}/run`.
2. В `scenario_id` укажи `device_farm`, в `delay_s` - `0`, нажми Execute.
3. Открой [рабочее место аналитика](http://localhost:3000): через несколько секунд появится группа «Ферма» с риском 75.

## Git-хуки

В репозитории настроен [lefthook](https://github.com/evilmartians/lefthook). Хук `commit-msg` добавляет к сообщению коммита префикс задачи из имени ветки: на ветке `GSD-N` коммит `feat: x` превращается в `[GSD-N] feat: x`. На `main` и ветках с другими именами сообщение не меняется.

**Установка** (любой вариант, остальные способы: https://lefthook.dev/install/):
- macOS / Linux с Homebrew:
    ```bash
    brew install lefthook && lefthook install
    ```
- через pnpm:
    ```bash
    pnpm setup && pnpm add -g lefthook && lefthook install
    ```
- через Go:
    ```bash
    go install github.com/evilmartians/lefthook/v2@latest && lefthook install
    ```
