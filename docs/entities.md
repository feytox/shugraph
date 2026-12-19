# Сущности

Общая табличка:

```mermaid
erDiagram
    CLIENTS {
        string id PK
    }
    ACCOUNTS {
        string id PK
        string client_id FK
    }
    DEVICES {
        string device_id PK
    }
    NETWORK_ADDRESSES {
        string address_id PK
    }
    EVENTS {
        string event_id PK
        enum type
        timestamp occurred_at
    }
    TRANSFERS {
        string event_id PK, FK
        string from_account_id FK
        string to_account_id FK
        bigint amount
    }
    LOGIN_EVENTS {
        string event_id PK, FK
        string account_id FK
        string device_id FK
        string address_id FK
    }
    GROUPS {
        uuid id PK
        enum scheme
        enum status
        integer risk_score
        jsonb risk_parts
        jsonb features
        timestamp detected_at
        timestamp first_event_at
        timestamp last_event_at
        integer accounts_count
        bigint total_amount
        boolean is_frozen
        string? decision_comment
        timestamp? decided_at
        string? decided_by_login
        string? decided_by_name
        
    }
    GROUP_MEMBERS {
        uuid group_id PK, FK
        string account_id PK, FK
    }
    GROUP_EVENTS {
        uuid group_id PK, FK
        string event_id PK, FK
    }
    RING_ROUND_TRANSFERS {
        uuid group_id PK, FK
        string event_id PK, FK
        integer round_number
        integer position
    }
    CLIENTS ||--o{ ACCOUNTS : " "
    ACCOUNTS ||--o{ TRANSFERS : "отправитель"
    ACCOUNTS ||--o{ TRANSFERS : "получатель"
    EVENTS ||--o| TRANSFERS : " "
    EVENTS ||--o| LOGIN_EVENTS : " "
    ACCOUNTS ||--o{ LOGIN_EVENTS : " "
    DEVICES ||--o{ LOGIN_EVENTS : " "
    NETWORK_ADDRESSES ||--o{ LOGIN_EVENTS : " "
    GROUPS ||--o{ GROUP_MEMBERS : " "
    ACCOUNTS ||--o{ GROUP_MEMBERS : " "
    GROUPS ||--o{ GROUP_EVENTS : " "
    EVENTS ||--o{ GROUP_EVENTS : " "
    GROUP_EVENTS ||--o| RING_ROUND_TRANSFERS : " "
```

## Клиенты (`clients`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `id` | string | из события (владелец счёта) | `cli-0421` |

## Счета (`accounts`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `id` | string | из события (номер счёта отправителя/получателя, счёт входа) | `acc-6742` |
| `client_id` | string | из события (владелец счёта) | `cli-0421` |

## Устройства (`devices`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `device_id` | string | из события входа | `dev-a91f` |

## Сетевые адреса (`network_addresses`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `address_id` | string | из события входа (IP) | `84.17.52.10` |

## События (`events`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `event_id` | string | из события (номер от источника, задаётся в сценарии) | `evt-0001` |
| `type` | enum: `transfer` / `login` | из события | `transfer` |
| `occurred_at` | timestamp | из события (время события) | `2026-10-12T18:03:00Z` |

## Переводы (`transfers`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `event_id` | string | из события (тот же id) | `evt-0001` |
| `from_account_id` | string | из события (счёт отправителя) | `acc-6742` |
| `to_account_id` | string | из события (счёт получателя) | `acc-6801` |
| `amount` | bigint | из события (сумма в копейках) | `8350000` |

## События входа (`login_events`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `event_id` | string | из события | `evt-0002` |
| `account_id` | string | из события (счёт входа; владелец — через `accounts.client_id`) | `acc-6742` |
| `device_id` | string | из события (отпечаток) | `dev-a91f` |
| `address_id` | string | из события (IP) | `84.17.52.10` |

## Группы (`groups`)

| Поле               | Тип                                                                            | Откуда берётся                                                                    | Пример                                                    |
|--------------------|--------------------------------------------------------------------------------|-----------------------------------------------------------------------------------|-----------------------------------------------------------|
| `id`               | uuid                                                                           | системное                                                                         | `b5f2a1c4-3d6e-4f7a-8b9c-0d1e2f3a4b5c`                    |
| `scheme`           | enum: `farm` (ферма) / `address` (адрес) / `chain` (цепочка) / `ring` (кольцо) | вычисление                                                                        | `chain`                                                   |
| `status`           | enum: `new` (новая) / `approved` (подтверждена) / `declined` (отклонена)       | по умолчанию `new`, дальше действия аналитика                                     | `approved`                                                |
| `risk_score`       | integer                                                                        | вычисление                                                                        | `85`                                                      |
| `risk_parts`       | jsonb                                                                          | вычисление (значения переменных формулы риска)                                    | `{"scheme": 55, "speed": 15, "hops": 10, "preserved": 5}` |
| `features` | jsonb | признаки схемы, которые детектор сохраняет вместе с риском | `{"chain": {"hops_count": 4, "preserved_percent": 94}}` |
| `detected_at`      | timestamp                                                                      | системное: время, когда группа найдена; не меняется                               | `2026-10-12T18:15:00Z`                                    |
| `first_event_at`   | timestamp                                                                      | вычисляется в приложении на основе событий                                        | `2026-10-12T18:03:00Z`                                    |
| `last_event_at`    | timestamp                                                                      | вычисляется в приложении на основе событий                                        | `2026-10-12T18:14:00Z`                                    |
| `accounts_count`   | integer                                                                        | вычисление                                                                        | `5`                                                       |
| `total_amount`     | bigint                                                                         | вычисление (сумма в копейках)                                                     | `32450000`                                                |
| `is_frozen`        | boolean                                                                        | решение аналитика или пришло событие с `occurred_at` позже `last_event_at + 24 ч` | `true`                                                    |
| `decision_comment` | string, nullable                                                               | действие аналитика, NULL пока статус `new`                                        | `транзит за 11 минут, подтверждаю`                        |
| `decided_at`       | timestamp, nullable                                                            | действие аналитика (Ф6), NULL пока статус `new`                                   | `2026-10-12T18:40:00Z`                                    |
 | `decided_by_login` | string, nullable                                                               | действие аналитика, NULL пока статус `new`                                        | `ivolzok`                                                 |
 | `decided_by_name`  | string, nullable                                                               | действие аналитика, NULL пока статус `new`                                        | `Ivan`                                                    |

Примечание по `total_amount`: это оборот в копейках, т.е. сумма всех переводов группы по `group_events` (повторы кругов суммируются).

Примечание по `span`: длительность группы отдельно не хранится, это `last_event_at - first_event_at`.

Примеры `risk_parts` по схемам (ключ — переменная формулы, значение — её подсчитанное значение; это не итоговый `risk_score`, он считается по [risk.md](schemes/risk.md) и ограничен 100):

Ферма:

```json
{"scheme": 50, "speed": 15, "clients": 0, "collector": 10}
```

Адрес:

```json
{"scheme": 40, "speed": 10, "clients": 0, "devices": 5, "burst": 10}
```

Цепочка:

```json
{"scheme": 55, "speed": 15, "hops": 10, "preserved": 5}
```

Кольцо:

```json
{"scheme": 65, "speed": 10, "rounds": 0, "accounts": 0, "preserved": 10}
```

Примечание: сущности "Гипотеза" нет, есть только подозрительная группа которая выявлена на основе правил.

## Участник группы (`group_members`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `group_id` | uuid | вычисление | `b5f2a1c4-3d6e-4f7a-8b9c-0d1e2f3a4b5c` |
| `account_id` | string | вычисление | `acc-6742` |

## Доказательства группы (`group_events`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `group_id` | uuid | вычисление | `b5f2a1c4-3d6e-4f7a-8b9c-0d1e2f3a4b5c` |
| `event_id` | string | вычисление | `evt-0001` |

События из `group_events` замороженной группы не засчитываются в новую группу того же типа (SRD-10). Отдельного поля не нужно: проверка идёт по `groups.is_frozen` и `groups.scheme` через связь с `group_events`.

События группы (`group_events`) служат источником для расчёта. Баллы лежат в `groups.risk_parts`, а значения признаков схемы — в `groups.features`. API добавляет к ним общие поля `accounts_count`, `total_amount` и `span_minutes` внутри `features`.

## Круги кольца (`ring_round_transfers`)

| Поле | Тип | Откуда берётся | Пример |
|---|---|---|---|
| `group_id` | uuid | вычисление | `b5f2a1c4-3d6e-4f7a-8b9c-0d1e2f3a4b5c` |
| `event_id` | string | вычисление | `evt-0001` |
| `round_number` | integer | номер круга в порядке добавления в группу | `1` |
| `position` | integer | место перевода внутри круга, с 1 | `3` |

Заполняется только для групп `ring`. Таблица хранит состав засчитанных кругов, чтобы опоздавшие переводы его не меняли.
