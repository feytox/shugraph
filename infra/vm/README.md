# ВМ с k3s

Одна ВМ в Яндекс Облаке, на ней single-node k3s. По умолчанию прерываемая, на время защит переключается на обычную без пересоздания.

| Параметр     | Значение                                           |
|--------------|----------------------------------------------------|
| Имя          | `shucluster-vm`                                    |
| Зона         | ru-central1-e                                      |
| Платформа    | standard-v3, прерываемая (переключается в обычную) |
| vCPU         | 2, гарантированная доля 20%                        |
| RAM          | 4 ГБ                                               |
| Диск         | HDD 20 ГБ, Ubuntu 24.04 LTS                        |
| Публичный IP | динамический, меняется при каждом запуске          |
| Порты        | входящие 22, 80 и 443, исходящие все               |
| SSH          | пользователь `shugraph`, ключ `shugraph-ci`        |
| k3s          | v1.36.5+k3s1                                       |
| kubectl      | `ssh shugraph@<ip> sudo k3s kubectl`, 6443 закрыт  |

Спеки упираются в квоты облака на зону: 2 vCPU, 20 ГБ HDD, 10 ГБ SSD (больше - только через поддержку).

## Управление

Локальные команды запускаются из `infra/vm/` (для `up` нужен ключ `shugraph-ci`). ID ВМ скрипт берёт из переменной `VM_ID` окружения `vm` на GitHub, поэтому после пересоздания ВМ код менять не нужно.

| Workflow                  | Локально                   | Что делает                                                           |
|---------------------------|----------------------------|----------------------------------------------------------------------|
| `up`                      | `./vm.sh up`               | Запускает ВМ, ждёт k3s (workflow ещё обновляет DNS)                  |
| `down`                    | `./vm.sh down`             | Останавливает ВМ в любом режиме                                      |
| `vm-mode` (`regular`)     | `./vm.sh mode regular`     | Отключает прерываемость; workflow сразу поднимает ВМ и обновляет DNS |
| `vm-mode` (`preemptible`) | `./vm.sh mode preemptible` | Возвращает прерываемость; ВМ остаётся остановленной                  |
| -                         | `./vm.sh mode`             | Печатает текущий режим: `preemptible` или `regular`                  |

### Автовыключение

Источник истины - флаг `scheduling_policy.preemptible` ВМ в Яндекс Облаке; отдельных настроек в GitHub нет.

- В режиме `preemptible` ВМ выключается сама минимум раз в сутки (данные на диске сохраняются, k3s поднимается при старте). После `up`, `deploy` и `stage-delete` (если дошло до поднятия ВМ, даже при падении шагов ниже) `autodown` выключает ВМ через час (`DELAY_MINUTES` в `autodown.yml`; отмена запуска в Actions продлевает работу), а ночной `down` гасит её в 01:00 по МСК. Локальный `./vm.sh up` таймер не ставит.
- В режиме `regular` `autodown` не запускается, а ночной `down` пропускает остановку. Ручной `down` выключает ВМ в любом режиме.

### IP и DNS

- После включения workflow `up`, `deploy` и `vm-mode` (для `regular`) направляют `shugraph.feytox.ru` и `*.shugraph.feytox.ru` на IP ВМ через `dns.sh` (TTL 60 с). Локальный `./vm.sh up` DNS не трогает; вручную: `CLOUDFLARE_API_TOKEN=<токен> CLOUDFLARE_ZONE_ID=<id> DOMAIN=shugraph.feytox.ru ./dns.sh <ip>`.
- Часть адресов YC снаружи доступна лишь частично: если SSH на новом IP не отвечает стабильно 120 с, `up` перевыпускает one-to-one NAT без перезапуска ВМ (до 7 раз) и пишет об этом в лог.

## Доступ для разработчиков

Все заходят под `shugraph` (sudo без пароля) со своим ключом.

(P.s. сделано для упрощения разработки MVP)

1. Разработчик создаёт отдельный ключ и присылает `~/.ssh/shugraph.pub`:
   ```bash
   ssh-keygen -t ed25519 -C <ник> -f ~/.ssh/shugraph
   ```
2. Ответственный вписывает ключ в `authorized_keys` на ВМ:
   ```bash
   ssh -i ~/.ssh/shugraph-ci shugraph@<ip> 'cat >> ~/.ssh/authorized_keys' < shugraph.pub
   ```
3. Вход: `ssh -i ~/.ssh/shugraph shugraph@<ip>`, IP в summary последнего запуска `up`.

После пересоздания ВМ ключи разработчиков нужно добавить заново, в `cloud-init.yaml` только ключ CI.

## Поднять с нуля

Раздел нужен, только чтобы пересоздать ВМ проекта. Шаг 4 заменяет секреты и переменную, с которыми работают `up` и `down`, поэтому, если проверяешь инструкцию в своём облаке, делай это в своём форке, а у `gh secret set` и `gh variable set` укажи `-R <ник>/shugraph`.

Нужны `yc` (профиль с правами на каталог), `jq` и `gh`. Команды запускаются из `infra/vm/`.

В каталоге должна быть сеть `default` с подсетью `default-ru-central1-e`. Если подсети нет:
```bash
yc vpc subnet create --name default-ru-central1-e --zone ru-central1-e --network-name default --range 10.131.0.0/24
```

1. Создать SSH-ключ и вставить публичную часть в `cloud-init.yaml` вместо текущей:
   ```bash
   ssh-keygen -t ed25519 -N "" -C shugraph-ci -f ~/.ssh/shugraph-ci
   ```
2. Создать группу безопасности (если её ещё нет) и ВМ. ВМ сразу запускается и начинает тратить деньги, k3s поставит cloud-init при первом запуске:
   ```bash
   ./create-vm.sh
   ```
3. Создать сервисный аккаунт для CI с правом управлять этой ВМ (запуск, остановка и смена NAT) и её публичным IP:
   ```bash
   yc iam service-account create --name shugraph-ci
   yc compute instance add-access-binding --name shucluster-vm --role compute.editor --service-account-name shugraph-ci
   yc resource-manager folder add-access-binding --id "$(yc config get folder-id)" --role vpc.publicAdmin --service-account-name shugraph-ci
   yc iam key create --service-account-name shugraph-ci --output key.json > /dev/null
   ```
4. Положить ключи в секреты окружения `vm`, ID ВМ в его переменную `VM_ID` и удалить `key.json`. Это может сделать только владелец репозитория, секреты обычным коллабораторам недоступны:
   ```bash
   gh api -X PUT 'repos/{owner}/{repo}/environments/vm' > /dev/null
   gh secret set YC_SA_KEY --env vm < key.json && rm key.json
   gh secret set SSH_PRIVATE_KEY --env vm < ~/.ssh/shugraph-ci
   gh variable set VM_ID --env vm --body "$(yc compute instance get --name shucluster-vm --format json | jq -r .id)"
   ```
5. Проверить: `./vm.sh up` должен вывести ноду в статусе `Ready` и IP. После проверки выключить ВМ: `./vm.sh down`.

## Удалить

Если `create-vm.sh` упал на середине или ВМ нужно пересоздать, удалить созданное (диск удаляется вместе с ВМ, сервисный аккаунт есть, только если дошли до шага 3):
```bash
yc compute instance delete shucluster-vm
yc vpc security-group delete shucluster-group
yc iam service-account delete shugraph-ci
```

## Стоимость

Если ВМ работает круглосуточно (прерываемая - по калькулятору YC на октябрь 2026; обычная - ориентировочно по базовым ставкам YC для `standard-v3`: ~0,52 руб./ч за 20% vCPU и ~0,33 руб./ч за 1 ГБ RAM):

| Ресурс         | Прерываемая, руб./мес | Обычная, руб./мес |
|----------------|----------------------:|------------------:|
| vCPU (2 x 20%) |                   239 |              ~750 |
| RAM 4 ГБ       |                   239 |              ~950 |
| Публичный IP   |                   190 |               190 |
| HDD 20 ГБ      |                    69 |                69 |
| Итого          |                   737 |             ~1960 |

Включённая прерываемая ВМ стоит около 0,93 руб./ч (~25 руб./сутки), обычная - около 2,6 руб./ч (~65 руб./сутки). Выключенная в любом режиме стоит около 69 руб./мес (только диск).
