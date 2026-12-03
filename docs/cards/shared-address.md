# Карточка расследования: «Один адрес на толпу»

Тексты и правила формирования карточки для [Ф5](../features.md#ф5-карточка-расследования), схема «адрес» (`scheme: address`). Общий шаблон карточки, плашки и правила таблицы описаны в [README.md](README.md).

## Специфичные данные схемы

| Что | Откуда в ответе API | Пример |
|---|---|---|
| Слагаемые риска | `risk_parts.address` | `{"scheme": 40, "speed": 10, "clients": 0, "devices": 5, "burst": 10}` |
| Число клиентов | `features.address.clients_count` | `4` |
| Число устройств | `features.address.devices_count` | `3` |
| Кучность первых входов | `features.address.burst_minutes` | `10` |

`risk_parts.address` содержит баллы: `clients` — баллы за число клиентов, `devices` — баллы за число устройств, `burst` — баллы за кучность первых входов.

- `features.address.clients_count` — число различных `client_id` в `logins` группы.
- `features.address.devices_count` — число различных `device_id` в `logins` группы.
- `features.address.burst_minutes` — время в минутах между самым ранним и самым поздним первым входом клиента в окне группы.

Признаки схемы хранятся вместе с `risk_parts` и обновляются вместе с риском; фронт берёт готовые числа.

## Плашки с числами

Порядок: `счетов`, `клиентов`, `за`, `оборот`.

- `счетов` — `features.accounts_count`;
- `клиентов` — `features.address.clients_count`;
- `за` — `features.span_minutes` в формате `{span_minutes} мин`;
- `оборот` — `total_amount_rub` в формате `{total_amount_rub} ₽`.

Число устройств и кучность входов в плашки не выносятся — они видны в строках таблицы «Из чего риск».

## Строки таблицы «Из чего риск»

| Признак | Значение | Баллы |
|---|---|---|
| `Схема «адрес»` | — | `risk_parts.address.scheme` |
| `Скорость, {span_minutes} мин` | `features.span_minutes` | `risk_parts.address.speed` |
| `Клиентов на одном адресе, {clients_count}` | `features.address.clients_count` | `risk_parts.address.clients` |
| `Устройств на одном адресе, {devices_count}` | `features.address.devices_count` | `risk_parts.address.devices` |
| `Кучность первых входов, {burst_minutes} мин` | `features.address.burst_minutes` | `risk_parts.address.burst` |

Строка скорости (`speed_row`) формируется по [общим правилам](README.md#общие-слагаемые-риска).

Состав строк «Из чего риск» для адреса, в порядке сверху вниз:
- `{scheme_row}`
- `{speed_row}`
- `{clients_row}`
- `{devices_row}`
- `{burst_row}`

## Текст «Что произошло»

`summary_lead`:
`С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.`

`summary_details`:
`Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.`

Раскрытый текст не повторяет плашки и таблицу: число клиентов видно в плашке, а устройства и кучность входов — в строках таблицы «Из чего риск»; здесь — смысл, оговорка и что проверить.

## Сценарий `shared_address`

Сценарий: [`backend/graph-admin-api/scenarios/shared_address.json`](../../backend/graph-admin-api/scenarios/shared_address.json). После запуска группа должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `address` |
| `risk_score` | `65` |
| `risk_level` | `medium` |
| `risk_parts.address` | `{"scheme": 40, "speed": 10, "clients": 0, "devices": 5, "burst": 10}` |
| `features.span_minutes` | `40` |
| `features.accounts_count` | `5` |
| `features.total_amount` | `19500000` |
| `features.address.clients_count` | `4` |
| `features.address.devices_count` | `3` |
| `features.address.burst_minutes` | `10` |

Проверка чисел: `40 + 10 + 0 + 5 + 10 = 65`, уровень `medium` — диапазон 60–74. `span_minutes` — 40 минут (18:00–18:40), `total_amount` — 19 500 000 копеек (52 000 + 43 000 + 39 000 + 61 000 ₽). `accounts_count` — 5 счетов, `features.address.clients_count` — 4 различных `client_id` в `logins`, `features.address.devices_count` — 3 различных `device_id` в `logins`, `features.address.burst_minutes` — 10 минут (18:00–18:10).

Ожидаемый текст карточки:

```text
Адрес    65

«Что произошло»
  свёрнуто: С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.
  раскрыто: Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.

счетов: 5   клиентов: 4   за: 40 мин   оборот: 195 000 ₽

Из чего риск
Схема «адрес»                    +40
Скорость, 40 мин                 +10
Клиентов на одном адресе, 4      +0
Устройств на одном адресе, 3     +5
Кучность первых входов, 10 мин   +10
```


## Сценарий `farm_and_address` (группа «адрес»)

Сценарий: [`backend/graph-admin-api/scenarios/farm_and_address.json`](../../backend/graph-admin-api/scenarios/farm_and_address.json). Вторая группа сценария («ферма») описана в [device-farm.md](device-farm.md#сценарий-farm_and_address-группа-ферма).

После запуска группа схемы «адрес» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `address` |
| `risk_score` | `60` |
| `risk_level` | `medium` |
| `risk_parts.address` | `{"scheme": 40, "speed": 10, "clients": 0, "devices": 0, "burst": 10}` |
| `features.span_minutes` | `40` |
| `features.accounts_count` | `5` |
| `features.total_amount` | `19500000` |
| `features.address.clients_count` | `4` |
| `features.address.devices_count` | `2` |
| `features.address.burst_minutes` | `10` |

Проверка чисел: `40 + 10 + 0 + 0 + 10 = 60`, уровень `medium` — диапазон 60–74. `span_minutes` — 40 минут (18:00–18:40), `total_amount` — 19 500 000 копеек (52 000 + 43 000 + 39 000 + 61 000 ₽). `accounts_count` — 5 счетов, `features.address.clients_count` — 4 клиента (`cli-anna`, `cli-boris`, `cli-vera`, `cli-vova`), `features.address.devices_count` — 2 устройства (`dev-common`, `dev-vova`), `features.address.burst_minutes` — 10 минут (18:00–18:10).

Ожидаемый текст карточки:

```text
Адрес    60

«Что произошло»
  свёрнуто: С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.
  раскрыто: Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.

счетов: 5   клиентов: 4   за: 40 мин   оборот: 195 000 ₽

Из чего риск
Схема «адрес»                    +40
Скорость, 40 мин                 +10
Клиентов на одном адресе, 4      +0
Устройств на одном адресе, 2     +0
Кучность первых входов, 10 мин   +10
```


## Сценарий `address_and_ring` (группа «адрес»)

Сценарий: [`backend/graph-admin-api/scenarios/address_and_ring.json`](../../backend/graph-admin-api/scenarios/address_and_ring.json). Вторая группа сценария («кольцо») описана в [ring.md](ring.md#сценарий-address_and_ring-группа-кольцо).

После запуска группа схемы «адрес» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `address` |
| `risk_score` | `65` |
| `risk_level` | `medium` |
| `risk_parts.address` | `{"scheme": 40, "speed": 10, "clients": 0, "devices": 5, "burst": 10}` |
| `features.span_minutes` | `40` |
| `features.accounts_count` | `5` |
| `features.total_amount` | `19500000` |
| `features.address.clients_count` | `4` |
| `features.address.devices_count` | `3` |
| `features.address.burst_minutes` | `10` |

Проверка чисел: `40 + 10 + 0 + 5 + 10 = 65`, уровень `medium` — диапазон 60–74. `span_minutes` — 40 минут (18:00–18:40), `total_amount` — 19 500 000 копеек (52 000 + 43 000 + 39 000 + 61 000 ₽). `accounts_count` — 5 счетов, `features.address.clients_count` — 4 клиента (`cli-anna`, `cli-boris`, `cli-vera`, `cli-vova`), `features.address.devices_count` — 3 устройства (`dev-anna`, `dev-boris`, `dev-vera`), `features.address.burst_minutes` — 10 минут (18:00–18:10).

Ожидаемый текст карточки:

```text
Адрес    65

«Что произошло»
  свёрнуто: С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.
  раскрыто: Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.

счетов: 5   клиентов: 4   за: 40 мин   оборот: 195 000 ₽

Из чего риск
Схема «адрес»                    +40
Скорость, 40 мин                 +10
Клиентов на одном адресе, 4      +0
Устройств на одном адресе, 3     +5
Кучность первых входов, 10 мин   +10
```
