# Устройство деплоя и подключение сервисов

## Ресурсы площадки

- `charts/app` - общий chart для всех сервисов. Он создаёт Deployment, Service и HTTPRoute (маршрут в Traefik по префиксу пути), а для бэкендов с базой ещё Job, который применяет миграции.
- `charts/postgres` - один Postgres на площадку, в нём у каждого бэкенда своя база и свой пользователь.
- `helmfile.yaml.gotmpl` - список release'ов: какой chart ставить для каждого сервиса и с какими настройками (образ, порт, переменные окружения, путь). Namespace и хост площадки он берёт из переменных `NAMESPACE` и `HOST`, их задаёт workflow `deploy`.

Что получается в namespace `prod`:

```mermaid
flowchart LR
    GW["Gateway traefik-gateway<br/>(kube-system)"]

    subgraph prod
        direction LR
        GW -- "/" --> RF["HTTPRoute"] --> SF["Service"] --> DF["Deployment<br/>graph-frontapp"]
        GW -- "/admin" --> RAF["HTTPRoute"] --> SAF["Service"] --> DAF["Deployment<br/>graph-admin-frontapp"]
        GW -- "/api" --> RA["HTTPRoute"] --> SA["Service"] --> DA["Deployment<br/>graph-api"]
        GW -- "/admin-api" --> RAA["HTTPRoute"] --> SAA["Service"] --> DAA["Deployment<br/>graph-admin-api"]
        DAA -- "GRAPH_API_URL" --> SA

        JA["Job graph-api-migrate"] -. "до обновления" .-> DA
        JAA["Job graph-admin-api-migrate"] -. "до обновления" .-> DAA

        DA & DAA & JA & JAA --> SPG["Service postgres<br/>(headless)"] --> PG["StatefulSet postgres"]
        SEC["Secret postgres"] -. "пароли" .-> PG
        SEC -. "DB_PASSWORD" .-> DA & DAA
        CM["ConfigMap postgres-init<br/>(init-databases.sh)"] --> PG
        PG --> PVC["PVC data-postgres-0"]
    end
```

У каждого сервиса Service, Deployment и HTTPRoute называются как release.

## Как добавить новый сервис

1. Добавить release в `helmfile.yaml.gotmpl`, проще всего скопировав похожий сервис.
2. В `deploy.yml` добавить сервис в список в job `plan` и галочку с тем же именем в `inputs`.
3. Если сервису нужна база: пароль в `passwords` в `charts/postgres/values.yaml`, вызов `create_database` в `init-databases.sh` и `DATABASE_URL` в release, как у `graph-api`. На работающей площадке базу ещё нужно создать вручную (см. [Пароли Postgres](#пароли-postgres)).

## Пароли Postgres

При первом деплое площадки chart postgres генерирует пароли и сохраняет их в Secret `postgres`, а при следующих деплоях берёт их оттуда. Пользователей и базы с этими паролями создаёт скрипт [init-databases.sh](../charts/postgres/files/init-databases.sh). Postgres запускает его один раз, когда том ещё пустой, поэтому:

- Secret `postgres` удалять нельзя. Следующий деплой сгенерирует новые пароли, а в базе останутся старые, и бэкенды не смогут подключиться.
- Если новый бэкенд появился на площадке, где Postgres уже работает, его пользователя и базу нужно создать вручную теми же командами, что в `create_database`, с паролем из Secret.

## Реестр образов

Образы лежат в GitHub Container Registry: `ghcr.io/feytox/shugraph/<сервис>`. CI загружает их с `GITHUB_TOKEN`, а кластер скачивает без авторизации, поэтому пакеты должны быть публичными. Пакеты сервисов публичные. Если пакет нового сервиса окажется приватным, деплой упадёт на скачивании образа: тогда открыть пакет на его странице, Package settings -> Change visibility -> Public.
