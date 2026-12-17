# Деплой

Workflow `deploy` выкатывает сервисы через Helmfile в k3s на нашей ВМ. Чтобы выкатить ветку, открой PR и запусти workflow для stage. Ссылка на площадку появится в summary запуска и в Deployments у PR.

```bash
gh workflow run deploy.yml --ref GSD-42 -f environment=stage
```

Перед мёржем подлей свежий `main`, выкати все сервисы на prod и проверь, что `deploy/prod` у коммита прошёл.

- [Работа с площадками](docs/deploy.md) - запуск деплоя, удаление stage, диагностика миграций.
- [Сертификат HTTPS](docs/https.md) - установка cert-manager, выпуск сертификата и замена токена Cloudflare.
- [Учетки Authelia](docs/authelia.md) - создание учетки, смена пароля и обновление секрета.
- [Мониторинг](docs/monitoring.md) - VictoriaMetrics, VictoriaLogs, OpenTelemetry Collector и Grafana.
- [Подключение сервисов](docs/services.md) - схема деплоя, Helm-чарты, Postgres и реестр образов.
- [Виртуальная машина](../vm/README.md) и [решения по CI и деплою](../../docs/rfc/01-zeroth-rfc/ci.md).
