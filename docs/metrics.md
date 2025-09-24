### Prometheus

**Prometheus собирает метрики с HTTP-эндпоинта /metrics. Среди собранных метрик:**
**Go runtime**
- go_gc_duration_seconds — время остановки приложения на сборку мусора (GC), в секундах.
- go_goroutines — количество активных горутин.
- go_memstats_heap_alloc_bytes — количество байт в heap, используемых в текущий момент.
- go_memstats_heap_sys_bytes — общий объем heap, выделенный из системы.
- go_threads — количество потоков ОС.
- go_info — информация о версии Go и окружении.

**Процесс приложения**
- process_cpu_seconds_total — общее время использования CPU (user + system).
- process_resident_memory_bytes — текущий размер занимаемой памяти.
- process_open_fds — количество открытых файловых дескрипторов.
- process_start_time_seconds — время старта процесса.

**Метрики Telegram-бота**
- telegram_updates_total — количество обновлений, полученных ботом.
- telegram_update_errors_total — количество ошибок при обработке обновлений.
- telegram_update_duration_seconds_bucket — гистограмма времени обработки обновлений.
- telegram_commands_total — количество выполненных команд бота по типу.
- telegram_buttons_total — количество нажатий кнопок в интерфейсе бота.

### Grafana

**В проекте подключена Grafana с готовым дашбордом для визуализации метрик Telegram-бота и состояния приложения. Дашборд включает:**
- Total Updates — общее количество обновлений бота.
- Update Errors — количество ошибок обработки обновлений.
- Updates by Type — распределение обновлений по типу.
- Update Duration — время обработки обновлений (p95).
- Commands Executed — статистика по выполненным командам бота.
- Buttons Clicked — статистика нажатий inline-кнопок.