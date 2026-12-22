# Мониторинг

Стек мониторинга живет в отдельном namespace `monitoring`, не зависит от `prod` и `stage` и запускается с `priorityClassName: prod`. Конфигурация и Helmfile: [infra/k3s/monitoring/](../../k3s/monitoring/helmfile.yaml.gotmpl).

## Компоненты

- **VictoriaMetrics** (`victoriametrics.monitoring.svc.cluster.local:8428`) - хранение метрик, ретеншн 14 дней, PVC 2 GiB.
- **VictoriaLogs** (`victorialogs.monitoring.svc.cluster.local:9428`) - хранение логов, ретеншн 7 дней, PVC 2 GiB.
- **OpenTelemetry Collector** (`otel-collector.monitoring.svc.cluster.local`, DaemonSet):
  - читает логи подов `prod` (`/var/log/pods/prod_*/*/*.log`), парсит CRI и JSON-поля сервисов (`timestamp`, `level`, `message`, `service.name`, `request_id` и др.), добавляет k8s-метаданные и отправляет в VictoriaLogs;
  - принимает OTLP от сервисов по gRPC (`4317`) и HTTP (`4318`) и отправляет метрики в VictoriaMetrics;
  - собирает метрики узла (`host_metrics`), подов/контейнеров (`kubelet_stats`) и лимитов/состояния объектов кластера (`k8s_cluster`).
- **Grafana** (`https://grafana.shugraph.feytox.ru`) - преднастроенные datasource VictoriaMetrics и VictoriaLogs (плагин `victoriametrics-logs-datasource`). Дашборды и алерты хранятся в git (см. values в `infra/k3s/monitoring/values/grafana.yaml`).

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

Локальные адреса:
- Grafana (без логина): `http://127.0.0.1:3001`
- OTel Collector OTLP HTTP / gRPC: `http://127.0.0.1:4318` / `127.0.0.1:4317`
- VictoriaMetrics: `http://127.0.0.1:8428`
- VictoriaLogs: `http://127.0.0.1:9428`
