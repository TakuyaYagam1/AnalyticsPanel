# IfBest Analytics Panel

Frontend, backend и локальная devops-сборка для v1 панели аналитики автора видео.

## Стек

- Go + chi API.
- PostgreSQL.
- `pgx` pool.
- `sqlc` для SQL-запросов.
- `goose` для миграций.
- `ogen` для OpenAPI/Swagger контракта и generated API-типов.
- Docker Compose.
- Caddy reverse proxy.
- Static frontend на HTML/CSS/JavaScript modules.
- Chart.js `4.5.1` для графика просмотров.

## Локальный запуск

```bash
docker compose -f deployment/docker/compose.yaml up -d --build
```

Локальные URL:

- Frontend через Caddy: <http://localhost>
- API через Caddy: <http://localhost/api/v1>
- Swagger UI: <http://localhost/docs>
- OpenAPI YAML: <http://localhost/docs/openapi.yaml>
- Backend напрямую: <http://localhost:8080>
- Health: <http://localhost/healthz>
- Readiness: <http://localhost/readyz>

Проверка:

```bash
curl -fsS http://localhost/healthz
curl -fsS http://localhost/readyz
curl -fsS http://localhost/docs/openapi.yaml
curl -fsS http://localhost/api/v1/videos
curl -fsS http://localhost/api/v1/videos/1/statistics
curl -sS -o /tmp/not-found.json -w "%{http_code}\n" \
  http://localhost/api/v1/videos/999999/statistics
```

Остановка:

```bash
docker compose -f deployment/docker/compose.yaml down -v
```

Если локальный порт `8080` уже занят, Caddy можно оставить на `80`, а поменять только прямой порт backend:

```bash
BACKEND_PORT=18080 docker compose -f deployment/docker/compose.yaml up -d --build
```

Тогда прямой backend будет доступен по адресу <http://localhost:18080>.

## Backend

```bash
cd backend
go mod tidy
make generate
gofmt -w ./cmd ./internal
go test ./...
```

Переменные окружения:

| Имя | Значение по умолчанию | Описание |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | Адрес, на котором слушает backend |
| `DATABASE_URL` | `postgres://ifbest:ifbest@postgres:5432/ifbest_analytics?sslmode=disable` | Строка подключения к PostgreSQL |
| `OPENAPI_SPEC_PATH` | `openapi/openapi.yaml` | Путь к OpenAPI YAML для `/docs/openapi.yaml` |
| `READINESS_TIMEOUT` | `2s` | Таймаут проверки PostgreSQL в `/readyz` |
| `SHUTDOWN_TIMEOUT` | `10s` | Таймаут graceful shutdown |

## API

```text
GET /healthz
GET /readyz
GET /docs
GET /docs/openapi.yaml
GET /api/v1/videos
GET /api/v1/videos/{id}/statistics
```

`GET /api/v1/videos/{id}/statistics` возвращает `404` и `{"error":"Video not found"}` для неизвестного видео.

OpenAPI контракт лежит в [backend/openapi/openapi.yaml](/home/takuya/Desktop/AnalyticsPanel/backend/openapi/openapi.yaml). Пакет [backend/internal/openapi](/home/takuya/Desktop/AnalyticsPanel/backend/internal/openapi) генерируется через `ogen` и используется в HTTP handlers.

## DevOps

[deployment/docker/compose.yaml](/home/takuya/Desktop/AnalyticsPanel/deployment/docker/compose.yaml) поднимает:

- `postgres`;
- `migrate`;
- `backend`;
- `frontend`;
- `caddy`.

Caddy является единой точкой входа на порту `80`: проксирует API, health/readiness и Swagger docs в backend, отдает frontend через static container, включает gzip/zstd compression, базовые security headers и явные upstream timeouts.

## Frontend

```bash
cd frontend
npm ci
npm run lint
```

Фронтенд лежит в [frontend](/home/takuya/Desktop/AnalyticsPanel/frontend): `index.html`, общий API-клиент, страница дашборда, отдельный модуль Chart.js-графика и CSS-файлы под основной и загрузочный экраны из Figma.
