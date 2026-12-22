# Мониторинг

Стек мониторинга живет в отдельном namespace `monitoring`, не зависит от `prod` и `stage` и запускается с `priorityClassName: prod`. Конфигурация и Helmfile: [infra/k3s/monitoring/](../../k3s/monitoring/helmfile.yaml.gotmpl).

## Компоненты

- **VictoriaMetrics** (`victoriametrics.monitoring.svc.cluster.local:8428`) - хранение метрик, ретеншн 14 дней, PVC 2 GiB. Раз в 15 секунд сама скрейпит Blackbox Exporter по `/probe` и пишет `probe_success`.
- **VictoriaLogs** (`victorialogs.monitoring.svc.cluster.local:9428`) - хранение логов, ретеншн 7 дней, PVC 2 GiB.
- **OpenTelemetry Collector** (`otel-collector.monitoring.svc.cluster.local`, DaemonSet):
  - читает логи подов `prod` (`/var/log/pods/prod_*/*/*.log`), парсит CRI и JSON-поля сервисов (`timestamp`, `level`, `message`, `service.name`, `request_id` и др.), добавляет k8s-метаданные и отправляет в VictoriaLogs;
  - принимает OTLP от сервисов по gRPC (`4317`) и HTTP (`4318`) и отправляет метрики в VictoriaMetrics;
  - собирает метрики узла (`host_metrics`), подов/контейнеров (`kubelet_stats`) и лимитов/состояния объектов кластера (`k8s_cluster`).
- **Grafana** (`https://grafana.shugraph.feytox.ru`) - преднастроенные datasource VictoriaMetrics и VictoriaLogs (плагин `victoriametrics-logs-datasource`). Дашборды и алерты хранятся в git (values и JSON дашбордов в `infra/k3s/monitoring/`).
- **VMAlert** - считает правила алертов из `infra/k3s/monitoring/values/vmalert.yaml.gotmpl` по метрикам VictoriaMetrics и передает срабатывания в Alertmanager.
- **Alertmanager** (входит в релиз `vmalert`) - отправляет алерты в Telegram-чат команды. Токен бота лежит в k8s Secret `alertmanager-telegram` (ключ `bot-token`), chat_id берется из GitHub variable `TELEGRAM_CHAT_ID`.
- **Blackbox Exporter** - проверяет `http://graph-api.prod.svc.cluster.local:8080/readyz` и `http://graph-admin-api.prod.svc.cluster.local:8081/readyz` раз в 15 секунд через модуль `http_2xx`.

## Дашборды

Дашборды лежат в `infra/k3s/monitoring/dashboards/` и подставляются в values Grafana при деплое:

- **Продукт**: принятые события в минуту, найденные группы по схемам, решения аналитика, p95 времени сборки групп по схемам.
- **Сервисы**: доступность сервисов по `probe_success`, запросы, доля ошибок 5xx и p95 длительности по ручкам, память и CPU подов относительно лимитов, последние ошибки из логов `prod`.

### Доменные метрики

Дашборд «Продукт» построен на метриках OpenTelemetry, которые отправляет `graph-api`. Таблица - контракт для инструментов: имена, типы, единицы и атрибуты в коде должны с ней совпадать. При `opentelemetry.usePrometheusNaming=true` в VictoriaMetrics они придут под именами из последнего столбца.

| Метрика OpenTelemetry | Тип | Единица | Атрибуты | Метрика в VictoriaMetrics |
|---|---|---|---|---|
| `shugraph.events.accepted` | Counter | `1` | `event_type` (`login`, `transfer`), `result` (`201`, `204`, `409`) | `shugraph_events_accepted_total` |
| `shugraph.groups.found` | Counter | `1` | `scheme` (`farm`, `address`, `chain`, `ring`) | `shugraph_groups_found_total` |
| `shugraph.group.decisions` | Counter | `1` | `scheme`, `decision` (`approved`, `declined`) | `shugraph_group_decisions_total` |
| `shugraph.group.assembly.duration` | Histogram | `s` | `scheme`, `event_type` (`login`, `transfer`) | `shugraph_group_assembly_duration_seconds_bucket` |

## Алерты

Правила лежат в `infra/k3s/monitoring/values/vmalert.yaml.gotmpl`; в описании каждого алерта написано, что проверить:

- `ServiceDown` - за 2 минуты успешна меньше половины проверок Blackbox Exporter (`probe_success`).
- `HighErrorRate` - за 5 минут больше 10% ответов сервиса 5xx, запросов не меньше 10.
- `PodHighMemory` - под использует больше 80% лимита памяти дольше 5 минут.

## Telegram

Для деплоя мониторинга в GitHub environment `vm` должны быть заданы:

- secret `TELEGRAM_BOT_TOKEN` - токен бота;
- variable `TELEGRAM_CHAT_ID` - id чата команды;
- optional variable `TELEGRAM_MESSAGE_THREAD_ID` - id темы (message thread) в группе с темами, если алерты должны идти в конкретную тему.

Как получить `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID` и id темы:

1. В Telegram открой `@BotFather`, выполни `/newbot` (если бота ещё нет) и сохрани токен вида `123456:AA...`.
2. Добавь бота в группу команды и отправь в нужную тему сообщение с упоминанием бота, например `/start@<username_бота>`.
3. Открой `https://api.telegram.org/bot<TELEGRAM_BOT_TOKEN>/getUpdates` и возьми `result[].message.chat.id` — у группы он отрицательный, обычно начинается с `-100...`. Если группа с темами, там же будет `result[].message.message_thread_id` — это id темы для `TELEGRAM_MESSAGE_THREAD_ID`. Если апдейтов нет, отправь сообщение с упоминанием бота ещё раз или используй в группе бота вроде `@getidsbot`.

Workflow `deploy` при обновлении мониторинга создает/обновляет Secret `alertmanager-telegram` в namespace `monitoring` и передает `TELEGRAM_CHAT_ID` в helmfile. Kubernetes обновит смонтированный файл, а Alertmanager прочитает новый токен при следующей отправке после обновления файла.

## Доступ в Grafana

Вход работает через Authelia (`auth.proxy` с заголовками `Remote-User` и `Remote-Name`). Доступ открыт пользователям из группы `monitoring` (см. [authelia.md](authelia.md)).

Если Authelia недоступна, интерфейс Grafana можно открыть через `kubectl port-forward` на сервис `grafana` в namespace `monitoring` (сбор метрик и логов от Authelia не зависит). Логин - `admin`, пароль лежит в Secret `grafana` (ключ `admin-password`):

```bash
kubectl -n monitoring get secret grafana -o jsonpath='{.data.admin-password}' | base64 -d
```

## Деплой

Workflow `deploy` синхронизирует `infra/k3s/monitoring/helmfile.yaml.gotmpl` при каждом деплое на `prod`. Чтобы обновить мониторинг с ветки PR без выкладки на `prod`, передай флаг `update-monitoring`:

```bash
gh workflow run deploy.yml --ref <ветка> -f environment=stage -f update-monitoring=true
```

При выкладке на prod workflow проверяет готовность встроенного Alertmanager и успешность Blackbox-проб для обоих API. После этого он удаляет старые отдельные релизы `vmagent` и `alertmanager`, если они ещё установлены, и проверяет список релизов.

## Подключение сервисов (OTLP)

`graph-api` и `graph-admin-api` отправляют метрики по OTLP/HTTP раз в 15 секунд. Адрес и интервал задаёт `telemetryEnv` окружения `prod` в [helmfile](../helmfile.yaml.gotmpl):

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector.monitoring.svc.cluster.local:4318
OTEL_METRIC_EXPORT_INTERVAL=15000
```

- Без `OTEL_EXPORTER_OTLP_ENDPOINT` или `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` сервис метрики не отправляет. Так работают `stage` (сетевая политика Collector пускает только namespace `prod`) и локальный запуск.
- Сервисы шлют только по HTTP: если задан адрес Collector, с `OTEL_EXPORTER_OTLP_PROTOCOL=grpc` сервис не запустится. Без адреса протокол не проверяется. Ошибки отправки пишутся в лог с уровнем `ERROR`.
- В JSON-логах запроса есть `trace_id`. Когда `graph-admin-api` вызывает `graph-api` внутри запроса (например, сброс данных), он передаёт `trace_id` в заголовке `traceparent`, и вызов виден в логах обоих сервисов под одним `trace_id`. События сценария уходят в фоне с `trace_id` запроса, который его запустил, поэтому логи одного запуска находятся в обоих сервисах одним запросом. Трейсы никуда не отправляются.

Как включить отправку локально, описано в разделе [Локальный запуск](#локальный-запуск).

## Основные метрики и логи

Примеры запросов в Grafana Explore:

- **Логи `prod` (VictoriaLogs, LogsQL)**:
  - ошибки сервисов: `k8s.namespace.name:="prod" AND severity_text:="ERROR"`
  - логи `graph-api`: `service.name:="graph-api"`
- **Метрики подов и лимитов (VictoriaMetrics, MetricsQL / PromQL)**:
  - рабочая память контейнеров `prod`: `container_memory_working_set_bytes{k8s_namespace_name="prod"}`
  - лимит памяти контейнеров `prod`: `k8s_container_memory_limit_bytes{k8s_namespace_name="prod"}`
  - доля памяти от лимита: `container_memory_working_set_bytes{k8s_namespace_name="prod"} / on(k8s_namespace_name, k8s_pod_name, k8s_container_name) k8s_container_memory_limit_bytes{k8s_namespace_name="prod"}`
  - CPU контейнеров `prod`: `container_cpu_usage{k8s_namespace_name="prod"}`
  - доля CPU от лимита: `container_cpu_usage{k8s_namespace_name="prod"} / on(k8s_namespace_name, k8s_pod_name, k8s_container_name) k8s_container_cpu_limit{k8s_namespace_name="prod"}`
- **Метрики узла**:
  - CPU узла: `k8s_node_cpu_usage` и `system_cpu_time_seconds_total`
  - память узла: `system_memory_usage_bytes` и `k8s_node_memory_working_set_bytes`
  - диск узла: `system_filesystem_usage_bytes` и `k8s_node_filesystem_usage_bytes`

## Локальный запуск

Для локальной проверки отправки OTLP-метрик и логов (например, при разработке сервисов) есть опциональный файл [compose.monitoring.yaml](../../../compose.monitoring.yaml):

```bash
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318 docker compose -f compose.yaml -f compose.monitoring.yaml up -d
```

Адрес указывает на контейнер Collector: `127.0.0.1` внутри контейнера сервиса - это сам контейнер. Без переменной сервисы в compose метрики не отправляют.

Или отдельно без основных сервисов, а сервис запусти на хосте с `OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4318`:

```bash
docker compose -f compose.monitoring.yaml up -d
```

Локальная Grafana загружает дашборды «Продукт» и «Сервисы» в папку ShuGraph.

Локальные адреса:
- Grafana (без логина): `http://127.0.0.1:3001`
- OTel Collector OTLP HTTP / gRPC: `http://127.0.0.1:4318` / `127.0.0.1:4317`
- VictoriaMetrics: `http://127.0.0.1:8428`
- VictoriaLogs: `http://127.0.0.1:9428`
