# URL Shortener

Сервис сокращения ссылок на Go.

## API

### Создать короткую ссылку

```http
POST /api/v1/urls
Content-Type: application/json

{"url":"https://example.com"}
```

Ответ:

```json
{
  "url": "https://example.com",
  "code": "AbC123_xYz",
  "short_url": "http://localhost:8080/AbC123_xYz"
}
```

`201 Created` возвращается при создании новой записи, `200 OK` — если URL уже был сокращен ранее.

### Получить оригинальный URL

Публичная короткая ссылка:

```http
GET /{code}
```

Ответ:

```json
{"url":"https://example.com"}
```

## Запуск

In-memory:

```bash
go run ./cmd/url-shortener -storage=memory
```

PostgreSQL в Docker:

```bash
docker compose up --build
```

## Конфигурация

Можно использовать flags или environment variables:

- `HTTP_ADDR`, `-http-addr`
- `BASE_URL`, `-base-url`
- `STORAGE_TYPE`, `-storage`: `memory` или `postgres`
- `POSTGRES_DSN`, `-postgres-dsn`
- `MAX_ATTEMPTS`, `-max-attempts`
- `READ_TIMEOUT_SECONDS`, `-read-timeout`
- `WRITE_TIMEOUT_SECONDS`, `-write-timeout`

## Архитектура

- `cmd/url-shortener` — composition root: конфиг, выбор storage, запуск HTTP server.
- `internal/domain` — доменные ошибки, которыми обмениваются service, HTTP и storage.
- `internal/httpapi` — HTTP handlers и преобразование ошибок в status codes.
- `internal/service` — бизнес-сценарии: создание и получение ссылок, retry при коллизиях.
- `internal/shortcode` — alphabet, длина кода, валидация и random generator.
- `internal/storage/memory` — потокобезопасное in-memory хранилище.
- `internal/storage/postgres` — PostgreSQL реализация.

## Алгоритм генерации

Код генерируется случайно через `crypto/rand`. Длина кода — ровно 10 символов. Alphabet:

```text
abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_
```

Пространство кодов: `63^10`, поэтому вероятность случайной коллизии мала. Коллизии все равно обрабатываются явно: storage возвращает `ErrCodeCollision`, service генерирует новый кандидат и повторяет попытку ограниченное число раз.

Идемпотентность обеспечивается storage-слоем: если original URL уже существует, возвращается ранее сохраненный code.

## Конкурентность и инварианты

Инварианты:

- один `original_url` соответствует одному `short_code`;
- один `short_code` соответствует одному `original_url`.

In-memory storage хранит два индекса (`original -> code` и `code -> original`) и защищает их через `sync.RWMutex`.

PostgreSQL storage защищает инварианты через constraints:

- `UNIQUE(original_url)`;
- `UNIQUE(short_code)`;
- `CHECK(length(short_code) = 10)`.

## Тесты

```bash
go test ./...
go vet ./...
```

PostgreSQL integration test можно запустить отдельно, указав тестовую базу:

```bash
POSTGRES_TEST_DSN="postgres://urlshortener:urlshortener@localhost:5432/urlshortener?sslmode=disable" go test ./internal/storage/postgres
```
