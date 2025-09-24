# Roadmap Deploy

## Этап 1. Подготовка сервера
1. Подключиться к серверу:
   ```bash
   ssh developers@<SERVER_IP> -p 22
   ```

   _Если используется SSH-ключ:_
   ```bash
   ssh -i ~/.ssh/id_rsa developers@<SERVER_IP> -p 22
   ```

2. Обновить систему:
   ```bash
   sudo apt update && sudo apt upgrade -y
   ```

3. Установить Docker и Docker Compose:
   ```bash
   sudo apt install -y git docker.io docker-compose-plugin
   ```

4. Включить автозапуск Docker и запустить сервис:
   ```bash
   sudo systemctl enable docker
   sudo systemctl start docker
   ```

5. Проверить версии:
   ```bash
   docker --version
   docker compose version
   ```

## Этап 2. Настройка окружения
1. Клонировать репозиторий:
   ```bash
   git clone https://github.com/RedCross-TGchatbot/rrc-bot.git
   cd rrc-bot
   ```

2. Создать и заполнить файл переменных окружения .env.prod на основе примера `.env.examle.prod`:
Пример содержимого:
   ```bash
   APP_MODE=prod
   POSTGRES_USERNAME=<username>
   POSTGRES_PASSWORD=<password>
   POSTGRES_DBNAME=<name>
   TELEGRAM_BOT_TOKEN=<ТОКЕН_БОТА>
   TELEGRAM_ADMIN_CHAT_ID=<ID_АДМИНИСТРАТОРА>
   AUTH_JWT_SECRET=<your_secret_key>
   ```

## Этап 3. Сборка и запуск
1. Собрать Docker-образы:
   ```bash
   docker compose --env-file .env.prod -f compose.prod.yaml build
   ```

2. Запустить сервисы:
   ```bash
   docker compose --env-file .env.prod -f compose.prod.yaml up -d
   ```

3. Проверить логи приложения:
   ```bash
   docker compose --env-file .env.prod -f compose.prod.yaml logs -f app
   ```
4. Проверить доступ к PostgreSQL:
   ```bash
   docker compose --env-file .env.prod -f compose.prod.yaml run --rm app pg_isready -h <host> -p <port> -U <user>
   ```

## Этап 4. База данных
1. Миграции запускаются автоматически при старте контейнеров.

2. Проверить применение миграций:
   ```bash
   docker compose --env-file .env.prod -f compose.prod.yaml logs migrations
   ```
3. Убедиться, что созданы таблицы: [Схема базы данных](.db_scheme.md)

## Этап 5. Проверка работы бота
- Запустить Telegram-приложение.
- Найти бота по username. 
- Отправить команду `/registration`.
- Отправить команду `/start`.
- Проверить, что действия сохраняются в базе.

## Этап 6. Доступ к админ-панели
1. В браузере открыть:
   ```
   https://<SERVER_IP>:5173
   ```

2. Ввести логин и пароль администратора.

3. Нажать «Войти» и проверить доступность панели.

## Этап 7. Метрики и мониторинг
1. Prometheus:
   ```
   http://<SERVER_IP>:9090/targets
   http://<SERVER_IP>:8080/metrics
   ```

2. Grafana:
   ```
   http://<SERVER_IP>:3000
   ```

3. Импортировать дашборд `Telegram Bot Metrics`.
   Процесс описан в разделе [`Локальный запуск в режиме разработки. Пункт 7 Grafana.`](local_development.md#7-grafana)

## Этап 8. Поддержка и обновления
* **Для обновления кода:**
  ```bash
   git pull origin main
   docker compose --env-file .env.prod -f compose.prod.yaml build
   docker compose --env-file .env.prod -f compose.prod.yaml up -d
  ```

* **Для просмотра логов:**
  ```bash
  docker compose --env-file .env.prod -f compose.prod.yaml logs -f app
  ```

* **Для перезапуска:**
  ```bash
  docker compose --env-file .env.prod -f compose.prod.yaml restart app
  ```





