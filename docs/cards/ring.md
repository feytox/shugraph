# Карточка расследования: «Кольцо»

Тексты и правила формирования карточки для [Ф5](../features.md#ф5-карточка-расследования), схема «кольцо» (`scheme: ring`). Общий шаблон карточки, плашки и правила таблицы описаны в [README.md](README.md).

## Специфичные данные схемы

| Что | Откуда в ответе API | Пример |
|---|---|---|
| Слагаемые риска | `risk_parts.ring` | `{"scheme": 65, "speed": 10, "rounds": 0, "accounts": 0, "preserved": 10}` |
| Число кругов | `features.ring.rounds_count` | `2` |
| Счетов в кольце | `features.accounts_count` | `3` |
| Доля возврата | `features.ring.preserved_percent` | `97` |

`risk_parts.ring` содержит баллы: `rounds` — баллы за число кругов, `accounts` — баллы за число счетов в кольце, `preserved` — баллы за долю вернувшейся суммы.

- `features.ring.rounds_count` — число завершённых кругов в кольце.
- `accounts_count` — число счетов в группе, берётся из `features.accounts_count`. По [SRD-6](../schemes/ring.md) круги идут одним составом, поэтому счетов в кольце столько же, сколько счетов в группе.
- `features.ring.preserved_percent` — доля вернувшейся суммы.

Признаки схемы хранятся вместе с `risk_parts` и обновляются вместе с риском; фронт берёт готовые числа.

В схеме кольца входы в кабинет не участвуют — схема выявляется исключительно по переводам.

## Плашки с числами

Порядок: `счетов`, `за`, `оборот`.

- `счетов` — `features.accounts_count`;
- `за` — `features.span_minutes` в формате `{span_minutes} мин`;
- `оборот` — `total_amount_rub` в формате `{total_amount_rub} ₽`.

Число кругов в плашку не выносится — оно видно в строке таблицы «Из чего риск».

## Строки таблицы «Из чего риск»

| Признак | Значение | Баллы |
|---|---|---|
| `Схема «кольцо»` | — | `risk_parts.ring.scheme` |
| `Скорость, {span_minutes} мин` | `features.span_minutes` | `risk_parts.ring.speed` |
| `Кругов в кольце, {rounds_count}` | `features.ring.rounds_count` | `risk_parts.ring.rounds` |
| `Счетов в кольце, {accounts_count}` | `features.accounts_count` | `risk_parts.ring.accounts` |
| `Вернулось на стартовый счёт, {preserved_percent}%` | `features.ring.preserved_percent` | `risk_parts.ring.preserved` |

Строка скорости (`speed_row`) формируется по [общим правилам](README.md#общие-слагаемые-риска).

Состав строк «Из чего риск» для кольца, в порядке сверху вниз:
- `{scheme_row}`
- `{speed_row}`
- `{rounds_row}`
- `{accounts_row}`
- `{preserved_row}`

## Текст «Что произошло»

`summary_lead`:
`Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.`

`summary_details`:
`Это признак циклической схемы: деньги гоняют по кругу между своими, чтобы создать видимость оборота в выписке или запутать след транзакций.`

Раскрытый текст не повторяет плашки и таблицу: число кругов и счетов, а также доля возврата читаются в плашках и строках таблицы.

## Сценарий `ring`

Сценарий: [`backend/graph-admin-api/scenarios/ring.json`](../../backend/graph-admin-api/scenarios/ring.json). После запуска группа должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `ring` |
| `risk_score` | `85` |
| `risk_level` | `high` |
| `risk_parts.ring` | `{"scheme": 65, "speed": 10, "rounds": 0, "accounts": 0, "preserved": 10}` |
| `features.span_minutes` | `57` |
| `features.accounts_count` | `3` |
| `features.total_amount` | `59000000` |
| `features.ring.rounds_count` | `2` |
| `features.ring.preserved_percent` | `97` |

Проверка чисел: `65 + 10 + 0 + 0 + 10 = 85`, уровень `high` — диапазон 75–100. `span_minutes` — 57 минут (20:00–20:57), `total_amount` — 59 000 000 копеек (100 000 + 98 000 + 97 000 + 100 000 + 98 000 + 97 000 ₽). `features.accounts_count` — 3 счёта в группе и в кольце, `features.ring.rounds_count` — 2 круга, `features.ring.preserved_percent` — 97% ((97 000 + 97 000) * 100 / (100 000 + 100 000) = 194 000 / 200 000 = 97%).

Ожидаемый текст карточки:

```text
Кольцо    85

«Что произошло»
  свёрнуто: Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.
  раскрыто: Это признак циклической схемы: деньги гоняют по кругу между своими, чтобы создать видимость оборота в выписке или запутать след транзакций.

счетов: 3   за: 57 мин   оборот: 590 000 ₽

Из чего риск
Схема «кольцо»                          +65
Скорость, 57 мин                        +10
Кругов в кольце, 2                      +0
Счетов в кольце, 3                      +0
Вернулось на стартовый счёт, 97%        +10
```


## Сценарий `address_and_ring` (группа «кольцо»)

Сценарий: [`backend/graph-admin-api/scenarios/address_and_ring.json`](../../backend/graph-admin-api/scenarios/address_and_ring.json). Вторая группа сценария («адрес») описана в [shared-address.md](shared-address.md#сценарий-address_and_ring-группа-адрес).

После запуска группа схемы «кольцо» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `ring` |
| `risk_score` | `85` |
| `risk_level` | `high` |
| `risk_parts.ring` | `{"scheme": 65, "speed": 10, "rounds": 0, "accounts": 0, "preserved": 10}` |
| `features.span_minutes` | `56` |
| `features.accounts_count` | `3` |
| `features.total_amount` | `59000000` |
| `features.ring.rounds_count` | `2` |
| `features.ring.preserved_percent` | `97` |

Проверка чисел: `65 + 10 + 0 + 0 + 10 = 85`, уровень `high` — диапазон 75–100. `span_minutes` — 56 минут (20:00–20:56), `total_amount` — 59 000 000 копеек (100 000 + 98 000 + 97 000 + 100 000 + 98 000 + 97 000 ₽). `features.accounts_count` — 3 счёта в группе и в кольце (`acc-vera`, `acc-igor`, `acc-pavel`), `features.ring.rounds_count` — 2 круга, `features.ring.preserved_percent` — 97% ((97 000 + 97 000) * 100 / (100 000 + 100 000) = 194 000 / 200 000 = 97%).

Ожидаемый текст карточки:

```text
Кольцо    85

«Что произошло»
  свёрнуто: Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.
  раскрыто: Это признак циклической схемы: деньги гоняют по кругу между своими, чтобы создать видимость оборота в выписке или запутать след транзакций.

счетов: 3   за: 56 мин   оборот: 590 000 ₽

Из чего риск
Схема «кольцо»                          +65
Скорость, 56 мин                        +10
Кругов в кольце, 2                      +0
Счетов в кольце, 3                      +0
Вернулось на стартовый счёт, 97%        +10
```


## Сценарий `chain_and_ring` (группа «кольцо»)

Сценарий: [`backend/graph-admin-api/scenarios/chain_and_ring.json`](../../backend/graph-admin-api/scenarios/chain_and_ring.json). Вторая группа сценария («цепочка») описана в [fast-chain.md](fast-chain.md#сценарий-chain_and_ring-группа-цепочка).

После запуска группа схемы «кольцо» должна прийти с такими полями:

| Поле | Значение |
|---|---|
| `scheme` | `ring` |
| `risk_score` | `85` |
| `risk_level` | `high` |
| `risk_parts.ring` | `{"scheme": 65, "speed": 10, "rounds": 0, "accounts": 0, "preserved": 10}` |
| `features.span_minutes` | `58` |
| `features.accounts_count` | `3` |
| `features.total_amount` | `41260000` |
| `features.ring.rounds_count` | `2` |
| `features.ring.preserved_percent` | `96` |

Проверка чисел: `65 + 10 + 0 + 0 + 10 = 85`, уровень `high` — диапазон 75–100. `span_minutes` — 58 минут (16:00–16:58), `total_amount` — 41 260 000 копеек (70 000 + 68 500 + 67 800 + 70 000 + 68 500 + 67 800 ₽). `features.accounts_count` — 3 счёта в группе и в кольце (`acc-sofia`, `acc-timur`, `acc-ulyana`), `features.ring.rounds_count` — 2 круга, `features.ring.preserved_percent` — 96% ((6 780 000 + 6 780 000) * 100 / (7 000 000 + 7 000 000) = 13 560 000 / 14 000 000 = 96.85% -> 96%).

Ожидаемый текст карточки:

```text
Кольцо    85

«Что произошло»
  свёрнуто: Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.
  раскрыто: Это признак циклической схемы: деньги гоняют по кругу между своими, чтобы создать видимость оборота в выписке или запутать след транзакций.

счетов: 3   за: 58 мин   оборот: 412 600 ₽

Из чего риск
Схема «кольцо»                          +65
Скорость, 58 мин                        +10
Кругов в кольце, 2                      +0
Счетов в кольце, 3                      +0
Вернулось на стартовый счёт, 96%        +10
```
