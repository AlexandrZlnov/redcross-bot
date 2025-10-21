#!/bin/sh
set -e

# Читаем секрет из файла если он есть
load_secret() {
  local var_name="$1"
  local file_path="/run/secrets/$2"

  if [ -f "$file_path" ]; then
    export "$var_name"="$(cat "$file_path")"
  fi
}

# Загружаем нужные секреты
load_secret "POSTGRES_PASSWORD" "postgres_password"
load_secret "AUTH_JWT_SECRET"   "jwt_secret"
load_secret "TELEGRAM_BOT_TOKEN" "telegram_token"
load_secret "GRAFANA_ADMIN_PASSWORD" "grafana_admin_password"

# Запуск основного процесса
exec "$@"
