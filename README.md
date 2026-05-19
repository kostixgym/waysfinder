# Waysfinder

Telegram-бот для поиска маршрутов через Яндекс.Расписания.

## Что делает

Пользователь пишет `/start`, бот по шагам спрашивает откуда, куда и когда — и возвращает варианты маршрутов.

## Запуск

### 1. Получить токены

### 2. Подготовить `.env`

```bash
make init
```

Создаст `.env` из `.env.dist`. Открой его и впиши:

```
TELEGRAM_TOKEN=...   # от BotFather
YANDEX_API_KEY=...   # от Яндекса
```

### 3. Поднять всё одной командой

```bash
make all
```

> Если уже запускал и нужно только перезапустить — `make up`.

### 4. Использовать бота

В Telegram найди своего бота по нику → `/start` → следуй подсказкам.

![Bot screenshot](docs/screenshot.png)

## Команды

| Команда | Что делает |
|---|---|
| `make init` | создать `.env` из `.env.dist` |
| `make all` | полный путь с нуля: init → up → refresh-stations |
| `make up` | пересобрать и поднять стек |
| `make down` | остановить  |
| `make down-clean` | остановить и удалить volume'ы  |
| `make logs` | tail логов |
| `make refresh-stations` | обновить справочник городов |
| `make test` | `go test ./...` |
