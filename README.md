# API task management

Простое веб-приложение для планирования и управления задачами с поддержкой повторяющихся событий.

# Functional

- **Создание задач** - добавление новых задач с заголовком, датой и комментарием
- **Управление задачами** - просмотр, редактирование и удаление задач
- **Повторяющиеся задачи** - поддержка обновления задач
- **Отметка выполнения** - отметка выполнения задач с переносом даты
- **Расчет следующей даты** - автоматический расчет даты следующего выполнения

## Technologies

- **Backend**: Go 1.24
- **База данных**: SQLite
- **Frontend**: HTML, CSS, JavaScript
- **API**: REST API с JSON

## Выполненные задания с *

- Приступаем к дипломному проекту
- Проектируем и создаём БД

## Быстрый старт (локально)

### Переменные окружения (основные)
- `TODO_PORT` — порт сервера, по умолчанию `7540`
- `TODO_DBFILE` — путь к файлу БД, по умолчанию `./data/scheduler.db`
- `WEB_DIR` — директория статических файлов, по умолчанию `./web`
- `TODO_PASSWORD` — опционально, пароль (если реализовано)

### Пример `.env`
```env
TODO_PORT=8080
TODO_DBFILE=./data/scheduler.db
WEB_DIR=./web
TODO_PASSWORD=
```

### Запуск приложения
```bash
go mod download
go run .
```

Альтернатива (Linux/macOS, одноразово без .env):
```bash
TODO_PORT=8080 TODO_DBFILE=./data/scheduler.db go run .
```

Windows PowerShell:
```powershell
$env:TODO_PORT=8080; $env:TODO_DBFILE=".\data\scheduler.db"; go run .
```

### Открыть в браузере
- UI: http://localhost:8080
- API (пример): http://localhost:8080/api/tasks
Если меняли порт, подставьте свой: `http://localhost:<TODO_PORT>`.

### Проверка работы

1. Откройте браузер и перейдите по адресу http://localhost:8080
2. Вы должны увидеть интерфейс планировщика задач
3. Для проверки API выполните: `curl http://localhost:8080/api/tasks`

### Структура данных

При первом запуске автоматически создается файл базы данных SQLite с таблицей `scheduler`. Файл создается по пути, указанному в переменной `TODO_DBFILE`.

---

## Примеры конфигураций

- Dev (`.env`): порт 8080, БД `./data/scheduler.db`, `WEB_DIR=./web`.
- Prod (пример): `TODO_PORT=9000`, `TODO_DBFILE=/var/lib/myapp/scheduler.db`.

## Запуск тестов

Проверьте `tests/settings.go` и при необходимости синхронизируйте с локальным запуском:
```go
var Port = 8080
var DBFile = "../scheduler.db"
var FullNextDate = false
var Search = false
var Token = ``
```

Команды:
```bash
# В одном терминале запустите сервер
TODO_PORT=8080 TODO_DBFILE=./scheduler.db go run .

# В другом выполните тесты
go test ./tests -v
```