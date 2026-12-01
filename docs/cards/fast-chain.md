# Карточка расследования: «Быстрая цепочка»

Тексты и правила формирования карточки для [Ф5](../features.md#ф5-карточка-расследования), схема «цепочка» (`scheme: chain`). Общий шаблон карточки, плашки и правила таблицы описаны в [README.md](README.md).

## Специфичные данные схемы

| Что | Откуда в ответе API | Пример |
|---|---|---|
| Слагаемые риска | `risk_parts.chain` | `{"scheme": 55, "speed": 15, "hops": 10, "preserved": 5}` |
| Число переводов | `features.chain.hops_count` | `4` |
| Дошедшая сумма | `features.chain.preserved_percent` | `94` |

`risk_parts.chain` содержит баллы: `hops` — баллы за число переводов (хопов), `preserved` — баллы за процент дошедшей суммы.

- `features.chain.hops_count` — число переводов между счетами цепочки.
- `features.chain.preserved_percent` — процент дошедшей суммы.

Признаки схемы хранятся вместе с `risk_parts` и обновляются вместе с риском; фронт берёт готовые числа.

В схеме цепочки входы в кабинет не участвуют — схема выявляется исключительно по переводам.

## Плашки с числами

Порядок: `счетов`, `за`, `оборот`.

- `счетов` — `features.accounts_count`;
- `за` — `features.span_minutes` в формате `{span_minutes} мин`;
- `оборот` — `total_amount_rub` в формате `{total_amount_rub} ₽`.

Число переводов в плашку не выносится — оно видно в строке таблицы «Из чего риск».

## Строки таблицы «Из чего риск»

| Признак | Значение | Баллы |
|---|---|---|
| `Схема «цепочка»` | — | `risk_parts.chain.scheme` |
| `Скорость, {span_minutes} мин` | `features.span_minutes` | `risk_parts.chain.speed` |
| `Переводов в цепочке, {hops_count}` | `features.chain.hops_count` | `risk_parts.chain.hops` |
| `Дошло до конца цепочки, {preserved_percent}%` | `features.chain.preserved_percent` | `risk_parts.chain.preserved` |

Строка скорости (`speed_row`) формируется по [общим правилам](README.md#общие-слагаемые-риска).

Состав строк «Из чего риск» для цепочки, в порядке сверху вниз:
- `{scheme_row}`
- `{speed_row}`
- `{hops_row}`
- `{preserved_row}`

## Текст «Что произошло»

`summary_lead`:
`Деньги быстро прошли через цепочку посредников.`

`summary_details`:
`Это признак транзитной цепочки: средства быстро прогоняют через промежуточные счета, чтобы замести след и затруднить блокировку.`

Раскрытый текст не повторяет плашки и таблицу: число переводов и доля дошедшей суммы читаются в плашках и строках таблицы.

## Сценарий `fast_chain`

Сценарий: [`backend/graph-admin-api/scenarios/fast_chain.json`](../../backend/graph-admin-api/scenarios/fast_chain.json). После запуска группа должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `chain` |
| `risk_score` | `85` |
| `risk_level` | `high` |
| `risk_parts.chain` | `{"scheme": 55, "speed": 15, "hops": 10, "preserved": 5}` |
| `features.span_minutes` | `11` |
| `features.accounts_count` | `5` |
| `features.total_amount` | `32450000` |
| `features.chain.hops_count` | `4` |
| `features.chain.preserved_percent` | `94` |

Проверка чисел: `55 + 15 + 10 + 5 = 85`, уровень `high` — диапазон 75–100. `span_minutes` — 11 минут (18:03–18:14), `total_amount` — 32 450 000 копеек (83 500 + 82 000 + 80 000 + 79 000 ₽). `accounts_count` — 5 счетов, `features.chain.hops_count` — 4 перевода, `features.chain.preserved_percent` — 94% (79 000 * 100 / 83 500 = 94.61%).

Ожидаемый текст карточки:

```text
Цепочка    85

«Что произошло»
  свёрнуто: Деньги быстро прошли через цепочку посредников.
  раскрыто: Это признак транзитной цепочки: средства быстро прогоняют через промежуточные счета, чтобы замести след и затруднить блокировку.

счетов: 5   за: 11 мин   оборот: 324 500 ₽

Из чего риск
Схема «цепочка»                       +55
Скорость, 11 мин                      +15
Переводов в цепочке, 4                +10
Дошло до конца цепочки, 94%           +5
```


## Сценарий `farm_and_chain` (группа «цепочка»)

Сценарий: [`backend/graph-admin-api/scenarios/farm_and_chain.json`](../../backend/graph-admin-api/scenarios/farm_and_chain.json). Вторая группа сценария («ферма») описана в [device-farm.md](device-farm.md#сценарий-farm_and_chain-группа-ферма).

После запуска группа схемы «цепочка» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `chain` |
| `risk_score` | `75` |
| `risk_level` | `high` |
| `risk_parts.chain` | `{"scheme": 55, "speed": 15, "hops": 0, "preserved": 5}` |
| `features.span_minutes` | `14` |
| `features.accounts_count` | `4` |
| `features.total_amount` | `5850000` |
| `features.chain.hops_count` | `3` |
| `features.chain.preserved_percent` | `95` |

Проверка чисел: `55 + 15 + 0 + 5 = 75`, уровень `high` — диапазон 75–100. `span_minutes` — 14 минут (18:40–18:54), `total_amount` — 5 850 000 копеек (20 000 + 19 500 + 19 000 ₽). `accounts_count` — 4 счёта (`acc-anna`, `acc-petr`, `acc-sveta`, `acc-timur`), `features.chain.hops_count` — 3 перевода, `features.chain.preserved_percent` — 95% (1 900 000 * 100 / 2 000 000 = 95%).

Ожидаемый текст карточки:

```text
Цепочка    75

«Что произошло»
  свёрнуто: Деньги быстро прошли через цепочку посредников.
  раскрыто: Это признак транзитной цепочки: средства быстро прогоняют через промежуточные счета, чтобы замести след и затруднить блокировку.

счетов: 4   за: 14 мин   оборот: 58 500 ₽

Из чего риск
Схема «цепочка»                       +55
Скорость, 14 мин                      +15
Переводов в цепочке, 3                +0
Дошло до конца цепочки, 95%           +5
```


## Сценарий `chain_and_ring` (группа «цепочка»)

Сценарий: [`backend/graph-admin-api/scenarios/chain_and_ring.json`](../../backend/graph-admin-api/scenarios/chain_and_ring.json). Вторая группа сценария («кольцо») описана в [ring.md](ring.md#сценарий-chain_and_ring-группа-кольцо).

После запуска группа схемы «цепочка» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `chain` |
| `risk_score` | `80` |
| `risk_level` | `high` |
| `risk_parts.chain` | `{"scheme": 55, "speed": 15, "hops": 0, "preserved": 10}` |
| `features.span_minutes` | `14` |
| `features.accounts_count` | `4` |
| `features.total_amount` | `26450000` |
| `features.chain.hops_count` | `3` |
| `features.chain.preserved_percent` | `96` |

Проверка чисел: `55 + 15 + 0 + 10 = 80`, уровень `high` — диапазон 75–100. `span_minutes` — 14 минут (14:00–14:14), `total_amount` — 26 450 000 копеек (90 000 + 88 000 + 86 500 ₽). `accounts_count` — 4 счёта (`acc-kirill`, `acc-lada`, `acc-marat`, `acc-nika`), `features.chain.hops_count` — 3 перевода, `features.chain.preserved_percent` — 96% (8 650 000 * 100 / 9 000 000 = 96.11%).

Ожидаемый текст карточки:

```text
Цепочка    80

«Что произошло»
  свёрнуто: Деньги быстро прошли через цепочку посредников.
  раскрыто: Это признак транзитной цепочки: средства быстро прогоняют через промежуточные счета, чтобы замести след и затруднить блокировку.

счетов: 4   за: 14 мин   оборот: 264 500 ₽

Из чего риск
Схема «цепочка»                       +55
Скорость, 14 мин                      +15
Переводов в цепочке, 3                +0
Дошло до конца цепочки, 96%           +10
```
