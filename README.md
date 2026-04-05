# SafeCracker Bot

Минимальный Twitch-бот на Go для перебора кодов safe-команды с хранением отклоненных кодов в Redis.

## Быстрый запуск (Windows / PowerShell)

### Вариант A (самый быстрый, через Makefile)

Если у тебя установлен `make`:

```powershell
make dev
```

Эта команда поднимет Redis и сразу запустит бота.

Полезные команды:

- `make up` — поднять Redis
- `make run` — запустить бота
- `make logs` — смотреть логи Redis
- `make down` — остановить Redis
- `make down-v` — остановить Redis и удалить volume
- `make test` — проверить сборку

### Вариант B (без make)

### 1) Подними Redis через Docker

```powershell
docker compose up -d
```

Проверка, что Redis жив:

```powershell
docker compose ps
```

### 2) Заполни `.env`

В проекте уже есть шаблон `.env`. Обязательно проверь значения:

- `TWITCH_USERNAME` — логин бота
- `TWITCH_OAUTH_TOKEN` — токен вида `oauth:...`
- `TWITCH_CHANNEL` — канал, куда подключается бот
- `ADMIN_USERNAME` — твой ник (кто может слать `!bot_*`)
- `REDIS_ADDR=127.0.0.1:6379`
- `REDIS_PASSWORD=` (если без пароля)
- `REDIS_DB=0`
- `BOT_PREFIX=!safe`
- `CODE_LENGTH=4`
- `REQUIRED_DIGIT=7` — в коде должна быть хотя бы одна цифра (генератор и учет отклонений работают только под это условие)
- `AUTO_START_GENERATOR` — `true` / `false`: сразу включить генератор после входа в IRC (без `!bot_start` и без HTTP)
- `SEED_FROM_LEGACY_KEY=true` — если включено, бот один раз перенесет подходящие варианты из legacy-key `safe:codes:<length>` в digit-specific key `safe:codes:<length>:must_digit:<digit>` (ничего не удаляет)
- `LOCAL_CONTROL_ADDR` и `LOCAL_CONTROL_TOKEN` — локальная панель управления **только на твоём ПК** (см. ниже). Оба пустые = выключено. Если задаёшь адрес — обязателен секрет.

### 3) Запусти бота

```powershell
go mod tidy
go run .
```

Если всё ок, увидишь лог старта в консоли.

## Управление без чата (ничего не светится зрителям)

Чтобы не писать `!bot_*` в публичном чате, включи локальный HTTP API (слушает только `127.0.0.1`, наружу не торчит).

1. В `.env` задай оба значения, например:

   - `LOCAL_CONTROL_ADDR=127.0.0.1:8765`
   - `LOCAL_CONTROL_TOKEN=случайная-длинная-строка-никому-не-давай`

2. Перезапуск бота. В логах появится строка про local control.

3. Из PowerShell (подставь свой токен):

```powershell
$tok = "случайная-длинная-строка-никому-не-давай"
$h = @{ "X-Control-Token" = $tok }
Invoke-RestMethod -Method POST -Uri "http://127.0.0.1:8765/v1/start" -Headers $h
Invoke-RestMethod -Method GET  -Uri "http://127.0.0.1:8765/v1/status" -Headers $h
```

Другие методы:

- `POST /v1/stop`
- `POST /v1/clear`
- `POST /v1/len?length=4`
- `POST /v1/prefix?prefix=!safe`

Альтернатива без HTTP: `AUTO_START_GENERATOR=true` — генератор стартует сам после строки `Connected to Twitch IRC` (остановка по-прежнему через `Ctrl+C`, локальный `stop`, или команды в чате).

## Управление ботом (из Twitch-чата)

Команды работают **только** от `ADMIN_USERNAME`:

- `!bot_start` — старт генератора
- `!bot_stop` — остановка генератора
- `!bot_clear` — очистка Redis set по активной длине и `REQUIRED_DIGIT`
- `!bot_len 3|4|5` — смена длины кода
- `!bot_prefix !safe` — смена префикса
- `!bot_status` — текущий статус в консоли

## Остановка

### Остановить бота

В консоли бота: `Ctrl + C`  
Сработает graceful shutdown (Twitch + Redis-клиент корректно закроются).

### Остановить Redis контейнер

```powershell
docker compose down
```

Чтобы удалить и volume с данными Redis:

```powershell
docker compose down -v
```
