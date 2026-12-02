# Сертификат HTTPS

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
