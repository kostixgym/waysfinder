# Waysfinder

Telegram-бот для поиска маршрутов через Яндекс.Расписания.

## Что делает

Пользователь пишет `/start`, бот по шагам спрашивает откуда, куда и когда и возвращает варианты маршрутов


## Запуск

### 1. Получить токены

- **Telegram bot token** — создай бота тг
- **Yandex Rasp API key** — получи yandex rasp api code 

### 2. Заполнить `.env`


Открой `.env` и впиши:
```
TELEGRAM_TOKEN=...   # от BotFather
YANDEX_API_KEY=...   # от Яндекса
```

### 3. Поднять

```bash
make up
```


### 4. Залить справочник городов

При первом запуске таблица `stations` пустая. Запусти:

```bash
make refresh-stations
```


### 5. Использовать бота

В Telegram найди своего бота по нику → `/start` → следуй подсказкам.

![Bot screenshot](docs/screenshot.png)