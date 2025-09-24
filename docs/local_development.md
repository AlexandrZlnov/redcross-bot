## Локальный запуск в режиме разработки
#### 1. Клонировать репозиторий:  
`git clone https://github.com/RedCross-TGchatbot/rrc-bot.git`  
`cd rrc-bot` 
`go mod tidy` 

#### 2. Настройки
**Задать переменные окружения в соответствии с примером rrc-bot/.env.example**
`app/.env.local`:  
```
APP_MODE=local
#POSTGRES_USERNAME=username
#POSTGRES_PASSWORD=password
#TELEGRAM_BOT_TOKEN=123456789:AAFgS2iBoKRvOM8V9xBDQ0CQxpUmA5rzTJM
#TELEGRAM_ADMIN_CHAT_ID=123456789
#AUTH_JWT_SECRET=your_secret_key
```
**Настройка Prometheus**
`prometheus/prometheus.yml`:
```
static_configs:
    targets: ['host.docker.internal:8080']
```

#### 3. Собрать Docker-образы запустить сервисы
`docker compose --env-file .env.local -f compose.local.yaml up -d --build`
Остановить все контейнеры:
`docker compose --env-file .env.local -f compose.local.yaml down`
Остановить выборочные контейнеры
`docker compose --env-file .env.local -f compose.local.yaml stop app`

#### 4. Goose миграции
Миграции запускаются автоматически в docker compose

#### 5. Запуск приложения 
Открыть приложение телеграм. Подключиться к боту и ввести команду `/registration`
Админ-панель доступна по адресу [http://localhost:5173/login](http://localhost:5173/login)

#### 5.1. Запуск в режиме разработки
После запуска сервисов командой `docker compose --env-file .env.local -f compose.local.yaml up -d --build` см. пункт 3. 
**Остановить контейнеры:**
- `docker compose --env-file .env.local -f compose.local.yaml stop app`
- `docker compose --env-file .env.local -f compose.local.yaml stop frontend`
**В app/config.local.yaml изменить:**
```
postgres:
  host: localhost
```
_Примечание: для запуска через Compose хост остаётся `postgres`_
**Запуск Backend:**
    `go run cmd/rrc-bot/main.go`
**Запуск Frontend:**
    `cd frontend`
    `npm install`
    `npm run dev`
_Примечание: для запуска Frontend должен быть установлен Node.js_

#### 6. Prometheus  
Endpoint сбора метрик:  
    `http://localhost:8080/metrics`  
Панель управления:  
    `http://localhost:9090/targets`  

#### 7. Grafana  
   - `http://localhost:3000`  
   - перейти 
        `Grafana → Dashboards → New → Import`  
   - вставь JSON или загрузи файл:
        [`docs/grafana_rrc_bot_metrics_dashboard.json`](docs/grafana_rrc_bot_metrics_dashboard.json)  
   - выбрать свой Prometheus datasource   
  
    _Примечание: для работы сервиса Grafana должна быть запущена `brew services start grafana`_