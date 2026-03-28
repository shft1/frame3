# frame3 (Golang, net/http)

Учебный HTTP-сервис для задания по конфигурации и базовой защите:
- конфигурация из трех источников (файл, переменные окружения, аргументы CLI);
- ранняя валидация настроек с остановкой запуска при ошибке;
- CORS только для доверенных origin;
- rate limiting по IP (в том числе отдельные лимиты для `/api/items`);
- защитные заголовки ответа;
- режимы `учебный` и `боевой` с разной детализацией ошибок.

## Требования
- Go 1.22+

## Структура конфигурации
Базовый файл: `config/appsettings.json`

```json
{
  "app": {
    "mode": "учебный",
    "port": 3000,
    "trustedOrigins": ["http://localhost:5173"],
    "rateLimits": {
      "readPerMinute": 60,
      "writePerMinute": 20
    },
    "routeLimits": {
      "itemsReadPerMinute": 40,
      "itemsWritePerMinute": 15
    }
  }
}
```

## Приоритет источников
Применяется строго в порядке:
1. файл конфигурации;
2. переменные окружения;
3. аргументы командной строки.

То есть `CLI` переопределяет `env`, а `env` переопределяет файл.

## Поддерживаемые env-переменные
- `APP_MODE`
- `APP_PORT`
- `APP_TRUSTED_ORIGINS` (через запятую)
- `APP_READ_PER_MINUTE`
- `APP_WRITE_PER_MINUTE`
- `APP_READ_PER_MINUTE_ITEMS`
- `APP_WRITE_PER_MINUTE_ITEMS`

## Поддерживаемые CLI-аргументы
- `--mode=...`
- `--port=...`
- `--trusted-origins=...`
- `--read-per-minute=...`
- `--write-per-minute=...`
- `--read-per-minute-items=...`
- `--write-per-minute-items=...`

## Запуск
Из корня `frame3`:

```bash
go run ./cmd/server
```

### Запуск в учебном режиме
```bash
APP_MODE=учебный go run ./cmd/server
```

### Запуск в боевом режиме
```bash
APP_MODE=боевой go run ./cmd/server
```

### Пример с переопределением через CLI
```bash
go run ./cmd/server \
  --mode=боевой \
  --port=8080 \
  --trusted-origins=http://localhost:5173,https://example.com \
  --read-per-minute=120 \
  --write-per-minute=40 \
  --read-per-minute-items=70 \
  --write-per-minute-items=25
```

## API
- `GET /api/items` - список элементов;
- `GET /api/items/by-id/{id}` - получить элемент по id;
- `POST /api/items` - создать элемент;
- `GET /api/mode` - текущий режим.

Пример тела для `POST /api/items`:
```json
{
  "name": "Notebook",
  "price": 199.9
}
```

## Тесты
```bash
go test ./...
```

## Набор проверок (для сдачи)
1. Проверить приоритет источников (покрыто тестом `config_priority_test.go`).
2. Проверить остановку запуска при невалидной конфигурации.
3. Проверить CORS:
   - trusted origin -> доступ разрешен;
   - untrusted origin -> `403`.
4. Проверить лимиты:
   - после превышения лимита -> `429`.
5. Проверить наличие security headers.
6. Проверить различие режимов:
   - `учебный` -> детальные ошибки;
   - `боевой` -> обобщенные ошибки.

## Критичные настройки и снижение рисков
- `trustedOrigins`: предотвращает доступ из недоверенных браузерных источников.
- `rateLimits` и `routeLimits`: уменьшают риск перегрузки сервиса одним источником.
- `mode`: в боевом режиме снижает утечку внутренних деталей через сообщения об ошибках.
- Ранняя валидация: некорректные настройки обнаруживаются до старта сервиса, что снижает риск запуска в небезопасной конфигурации.
