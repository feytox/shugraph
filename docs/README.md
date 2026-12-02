# Документация

Всё, что нужно для знакомства с проектом и сдачи: архитектура, API, схема БД, запуск и деплой. Остальные документы - ниже.

## Архитектура

- [RFC 01: нулевой RFC](rfc/01-zeroth-rfc/README.md) - общая схема системы, цели и границы спринтов
  - [backend.md](rfc/01-zeroth-rfc/backend.md) - стек и устройство graph-api и graph-admin-api, хранение данных
  - [frontend.md](rfc/01-zeroth-rfc/frontend.md) - стек и устройство фронтендов
  - [ci.md](rfc/01-zeroth-rfc/ci.md) - сборка, площадки и деплой
- [data-flow.md](data-flow.md) - путь события от сценария до решения аналитика

## API (Swagger)

- [graph-api/openapi.yaml](../backend/graph-api/openapi.yaml) - спека graph-api, [открыть в Swagger Editor](https://editor.swagger.io/?url=https://raw.githubusercontent.com/feytox/shugraph/main/backend/graph-api/openapi.yaml)
- [graph-admin-api/openapi.yaml](../backend/graph-admin-api/openapi.yaml) - спека graph-admin-api, [открыть в Swagger Editor](https://editor.swagger.io/?url=https://raw.githubusercontent.com/feytox/shugraph/main/backend/graph-admin-api/openapi.yaml)

Спеки генерируются из кода: `make openapi` в папке сервиса. Клиент graph-api в graph-admin-api тоже генерируется из спеки, руками не пишется.

После `make up` Swagger UI доступен локально: http://localhost:8080/docs для graph-api и http://localhost:8081/docs для graph-admin-api.

## Схема БД

- [entities.md](entities.md) - сущности и модель данных
- Миграции: [graph-api](../backend/graph-api/db/migrations/), [graph-admin-api](../backend/graph-admin-api/db/migrations/)

## Запуск локально

Нужны Docker и `make`:

```bash
make up    # поднять Postgres, оба API и фронт
make logs  # смотреть логи
make down  # остановить
```

- Фронт аналитика: http://localhost:3000
- graph-api: http://localhost:8080
- graph-admin-api: http://localhost:8081

Порты и пароли меняются в `.env` (шаблон `.env.example`). Подробнее: [ci.md](rfc/01-zeroth-rfc/ci.md#локальный-запуск), [README](../README.md#запуск-локально).

## Деплой

- [infra/deploy/README.md](../infra/deploy/README.md) - площадки, workflow `deploy`, stage-площадки, миграции и пароли Postgres
- [infra/vm/README.md](../infra/vm/README.md) - ВМ в Яндекс Облаке
- prod: https://shugraph.feytox.ru

## Цели спринтов

- Спринт 1: [цели первого спринта](rfc/01-zeroth-rfc/README.md#цели-первого-спринта)
- Спринт 2: [план](plans/sprint-2.md), [кратко для экспертов](plans/sprint-2-for-experts.md)
- Спринт 3: [план](plans/sprint-3.md), [кратко для экспертов](plans/sprint-3-for-experts.md)

## Тест-планы

- [plans/test-plan-scheme-1.md](plans/test-plan-scheme-1.md) - тест-план схемы 1: ручная проверка на prod

## Остальная документация

- [definitions.md](definitions.md) - общий словарь проекта
- [tz.md](tz.md) - техническое задание
- [features.md](features.md) - фичи продукта
- [input-events.md](input-events.md) - входные события сценариев
- [schemes/README.md](schemes/README.md) - мошеннические схемы и правила их обнаружения (SRD)
  - [schemes/device-farm.md](schemes/device-farm.md) - схема 1: одно устройство на толпу
  - [schemes/shared-address.md](schemes/shared-address.md) - схема 2: один адрес на толпу
  - [schemes/fast-chain.md](schemes/fast-chain.md) - схема 3: быстрая цепочка
  - [schemes/ring.md](schemes/ring.md) - схема 4: кольцо
  - [schemes/risk.md](schemes/risk.md) - подсчёт риска
  - [schemes/legal.md](schemes/legal.md) - правовые приложения к схемам
- [cards/README.md](cards/README.md) - карточки расследования: общий шаблон и тексты по схемам
  - [cards/device-farm.md](cards/device-farm.md) - схема 1: одно устройство на толпу
  - [cards/shared-address.md](cards/shared-address.md) - схема 2: один адрес на толпу
  - [cards/fast-chain.md](cards/fast-chain.md) - схема 3: быстрая цепочка
  - [cards/ring.md](cards/ring.md) - схема 4: кольцо
