# Краткий отчет: backend и devops

## Роли

- Backend/devops: Go API, PostgreSQL schema, migrations, seed, Docker Compose, Caddy, CI.
- Frontend/design: Figma, dashboard UI, Chart.js график, loading/error states.

## Что реализовано

- REST API на Go + chi:
  - `GET /healthz`;
  - `GET /readyz`;
  - `GET /api/v1/videos`;
  - `GET /api/v1/videos/{id}/statistics`.
- PostgreSQL schema для `videos` и `video_statistics`.
- Goose migration и idempotent seed на 4 тестовых видео одного автора.
- sqlc-generated queries поверх pgx.
- Docker Compose stack: `postgres`, `migrate`, `backend`, `frontend`, `caddy`.
- Caddy reverse proxy с compression, security headers и proxy timeouts.
- Swagger UI на `/docs` и OpenAPI YAML на `/docs/openapi.yaml`.
- GitHub Actions CI: frontend lint, backend checks, compose smoke.

## Что было сложным

- Разделить backend/devops v1 от frontend-работы, чтобы compose уже был проверяемым, но не блокировал коллег по UI.
- Сделать миграции повторяемыми и seed idempotent для локального запуска одной командой.

## Как проверяли

```bash
cd backend
sqlc generate
go test ./...

cd ../frontend
npm ci
npm run lint

cd ..
BACKEND_PORT=18080 docker compose -f deployment/docker/compose.yaml up -d --build
curl -fsS http://localhost/healthz
curl -fsS http://localhost/readyz
curl -fsS http://localhost/docs/openapi.yaml
curl -fsS http://localhost/api/v1/videos
curl -fsS http://localhost/api/v1/videos/1/statistics
curl -sS -o /tmp/not-found.json -w "%{http_code}\n" \
  http://localhost/api/v1/videos/999999/statistics
```

На машине проверки порт `8080` был занят внешним процессом, поэтому direct backend порт проверялся через `BACKEND_PORT=18080`. По умолчанию `deployment/docker/compose.yaml` использует `8080`.
