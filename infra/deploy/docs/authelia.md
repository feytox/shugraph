# Учетки и пароли Authelia

Файл пользователей хранится целиком в секрете `AUTHELIA_USERS` окружения GitHub `vm` и применяется через `deploy` без ручных команд на ВМ. Экземпляр Authelia один на кластер, поэтому обновление учеток и паролей затрагивает и `stage`, и `prod`.

1. Сгенерируй Argon2-хеш пароля (команда запросит пароль без вывода на экран; для случайного пароля добавь `--random`):

   ```bash
   docker run --rm -it authelia/authelia:4.39.28 authelia crypto hash generate argon2
   ```

2. Обнови свою копию `users.yml` (актуальный файл стоит хранить у себя, например в менеджере паролей: прочитать значение секрета обратно из GitHub нельзя). Для новой учетки добавь блок с `displayname` и `password`; для доступа к `/admin`, `/admin-api` и `/api/v1/admin` укажи группу `admins`, для доступа к Grafana (`grafana.<домен>`) - группу `monitoring`. Для смены пароля замени только строку `password`:

   ```yaml
   users:
     alice:
       displayname: Alice
       password: "$argon2id$v=19$m=65536,t=3,p=4$..."
       groups:
         - admins
         - monitoring
     analyst:
       displayname: Analyst
       password: "$argon2id$v=19$m=65536,t=3,p=4$..."
   ```

3. Запиши обновленный файл в секрет `AUTHELIA_USERS` окружения `vm` (через Settings -> Environments -> `vm` на GitHub или командой):

   ```bash
   gh secret set AUTHELIA_USERS --env vm < users.yml
   ```

4. Примени секрет через workflow `deploy`. На `prod` Authelia обновляется при каждом запуске; на `stage` включи галочку `Обновить Authelia (stage)` или передай `-f update-authelia=true`:

   ```bash
   gh workflow run deploy.yml --ref <ветка> -f environment=stage -f update-authelia=true
   ```

   При изменении `AUTHELIA_USERS` под Authelia перезапускается, чтобы перечитать файл: вход на пару секунд станет недоступен, открытые сессии сохраняются. Если секрет не менялся, перезапуска нет.
