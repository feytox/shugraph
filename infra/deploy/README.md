# Деплой

Здесь лежат Helm chart'ы и helmfile, по которым workflow `deploy` выкатывает сервисы в k3s на нашей ВМ. Про саму ВМ: [../vm/README.md](../vm/README.md). Какие есть площадки и когда выкатываться: [ci.md](../../docs/rfc/01-zeroth-rfc/ci.md).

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

## Как выкатить

1. На GitHub: Actions -> `deploy` -> Run workflow.
2. В "Use workflow from" выбрать ветку, из которой собирать образы.
3. Выбрать площадку и отметить сервисы, которые нужно обновить. По умолчанию отмечены все.
4. Дождаться конца запуска. Workflow сам включит ВМ, соберёт образы с тегом по хешу коммита и обновит сервисы. Проверки он прогонит, только если у коммита ещё нет успешных. Адрес площадки будет в summary запуска и в блоке Deployments у PR.
5. Если ВМ больше не нужна, выключить её workflow `down`.

То же из терминала, эта команда выкатит всё, кроме `graph-frontapp`:

```bash
gh workflow run deploy.yml --ref GSD-42 -f environment=prod -f graph-frontapp=false
```

### Stage-площадка

У каждого PR может быть своя площадка: namespace `stage-pr-<номер>` с отдельной базой и адресом `http://pr-<номер>.shugraph.feytox.ru/`. Её выкатывают тем же workflow с площадкой `stage`.

- Нужен открытый PR ветки, подойдёт draft. Без него деплой падает с подсказкой.
- Первый деплой поднимает все сервисы и пустую базу, даже если отмечены не все. Следующие обновляют только отмеченные сервисы, данные сохраняются.
- Площадок не больше `MAX_STAGES` из `deploy.yml`. Новая сверх лимита не создаётся: деплой падает и показывает список площадок со ссылками на их PR.
- Площадка удаляется вместе с базой, когда PR закрывают или мержат. Вручную: `gh workflow run stage-delete.yml -f pr=<номер>`. Если PR закрыл сам Dependabot, автоматически удалить её не выйдет, в логе `stage-delete` будет подсказка.
- Удалять площадку только через `stage-delete`, не `kubectl delete namespace`: workflow узнаёт о живых площадках по записям деплоев на GitHub, а не по кластеру.

```bash
gh workflow run deploy.yml --ref GSD-42 -f environment=stage
```

### Деплой перед мержем

PR, который меняет сервисы, `infra/` или деплой, можно смержить только после деплоя на prod: до этого статус `deploy/prod` у PR висит в pending. Чтобы его закрыть:

1. Подлить в ветку свежий `main`. Если ветка отстаёт, деплой на prod упадёт.
2. Выкатить ветку на prod со всеми сервисами. Деплой части сервисов статус не меняет.
3. Проверить изменения на prod и смержить PR.

Если после этого в `main` смержат другой PR, шаги придётся повторить.

У PR от Dependabot статуса `deploy/prod` нет до первого деплоя: его токену запрещено писать статусы. Такой PR выкатывают на prod так же.

### Если упала миграция

Перед обновлением бэкенда Job применяет его миграции к базе. Если миграция упала, деплой завершается с ошибкой, а сервис продолжает работать на прошлой версии. Причину видно в логах Job (`<ip>` из summary запуска):

```bash
ssh -i ~/.ssh/shugraph shugraph@<ip> sudo k3s kubectl -n prod logs job/graph-api-migrate
```

## Сертификат HTTPS

Один сертификат Let's Encrypt покрывает `shugraph.feytox.ru` и `*.shugraph.feytox.ru`. cert-manager выпускает и продлевает его через временные TXT-записи в Cloudflare, результат хранится в Secret `shugraph-tls` в `kube-system`.

1. В Cloudflare создай отдельный API Token с правами `Zone / DNS / Edit` и `Zone / Zone / Read` для зоны `feytox.ru`.
2. Открой Bash на компьютере с `kubectl` и доступом к ВМ. Введи IP из summary запуска `up` и токен. Bash скрывает ввод токена.

   ```bash
   read -rp 'IP ВМ: ' IP
   read -rsp 'Cloudflare API token: ' shugraph_cf_token
   ```

3. Подготовь Secret во временном каталоге, доступном только тебе.

   ```bash
   secret_dir=$(mktemp -d)
   printf '%s' "$shugraph_cf_token" > "$secret_dir/api-token"
   unset shugraph_cf_token

   kubectl --kubeconfig=/dev/null -n kube-system create secret generic cert-manager-cloudflare \
     --from-file="api-token=$secret_dir/api-token" \
     --dry-run=client -o yaml > "$secret_dir/secret.yaml"
   ```

4. Примени Secret на ВМ. Удали временные файлы и после успешной записи, и если команда завершилась ошибкой.

   ```bash
   ssh -i ~/.ssh/shugraph "shugraph@$IP" 'sudo k3s kubectl apply --server-side -f -' \
     < "$secret_dir/secret.yaml"

   rm -- "$secret_dir/api-token" "$secret_dir/secret.yaml"
   rmdir -- "$secret_dir"
   ```

5. Из корня репозитория запусти установку cert-manager. Дождись, пока задание Helm появится и завершится.

   ```bash
   ssh -i ~/.ssh/shugraph "shugraph@$IP" 'sudo k3s kubectl apply -f -' \
     < infra/k3s/cert-manager/install.yaml

   ssh -i ~/.ssh/shugraph "shugraph@$IP" \
     'sudo k3s kubectl -n kube-system wait job/helm-install-cert-manager --for=create --timeout=1m'

   ssh -i ~/.ssh/shugraph "shugraph@$IP" \
     'sudo k3s kubectl -n kube-system wait job/helm-install-cert-manager --for=condition=Complete --timeout=5m'
   ```

6. Примени конфигурацию выпуска и дождись готовности сертификата.

   ```bash
   ssh -i ~/.ssh/shugraph "shugraph@$IP" 'sudo k3s kubectl apply -f -' \
     < infra/k3s/cert-manager/certificate.yaml

   ssh -i ~/.ssh/shugraph "shugraph@$IP" \
     'sudo k3s kubectl -n kube-system wait certificate/shugraph --for=condition=Ready --timeout=5m'
   ```

Для замены токена повтори шаги 1-4. После обновления Secret отзови старый токен в Cloudflare.

## Как добавить новый сервис

1. Добавить release в `helmfile.yaml.gotmpl`, проще всего скопировав похожий сервис.
2. В `deploy.yml` добавить сервис в список в job `plan` и галочку с тем же именем в `inputs`.
3. Если сервису нужна база: пароль в `passwords` в `charts/postgres/values.yaml`, вызов `create_database` в `init-databases.sh` и `DATABASE_URL` в release, как у `graph-api`. На работающей площадке базу ещё нужно создать вручную (см. "Пароли Postgres").

## Пароли Postgres

При первом деплое площадки chart postgres генерирует пароли и сохраняет их в Secret `postgres`, а при следующих деплоях берёт их оттуда. Пользователей и базы с этими паролями создаёт скрипт [init-databases.sh](charts/postgres/files/init-databases.sh). Postgres запускает его один раз, когда том ещё пустой, поэтому:

- Secret `postgres` удалять нельзя. Следующий деплой сгенерирует новые пароли, а в базе останутся старые, и бэкенды не смогут подключиться.
- Если новый бэкенд появился на площадке, где Postgres уже работает, его пользователя и базу нужно создать вручную теми же командами, что в `create_database`, с паролем из Secret.

## Реестр образов

Образы лежат в GitHub Container Registry: `ghcr.io/feytox/shugraph/<сервис>`. CI загружает их с `GITHUB_TOKEN`, а кластер скачивает без авторизации, поэтому пакеты должны быть публичными. Пакеты сервисов публичные. Если пакет нового сервиса окажется приватным, деплой упадёт на скачивании образа: тогда открыть пакет на его странице, Package settings -> Change visibility -> Public.
