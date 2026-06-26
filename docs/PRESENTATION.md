# Презентация: план слайдов

## 1. Проблема

Авторам IfBest нужны быстрые метрики по своим видео: просмотры, лайки и динамика просмотров за неделю.

## 2. Цель v1

Мини-дашборд автора с выбором видео, метриками и графиком последних 7 дней.

## 3. Scope v1

Без авторизации, загрузки видео, live updates, произвольных фильтров и сложной аналитики событий.

## 4. Архитектура

Caddy как единый вход, static frontend container, Go backend, PostgreSQL, migrate service.

## 5. Backend API

Health/readiness endpoints, Swagger UI на `/docs`, OpenAPI YAML на `/docs/openapi.yaml`, `/api/v1/videos`, `/api/v1/videos/{id}/statistics`.

## 6. Данные

Таблицы `videos` и `video_statistics`, seed на 4 видео одного автора, `views_by_day` в порядке `Пн..Вс`.

## 7. Local Deploy

`docker compose -f deployment/docker/compose.yaml up -d --build` поднимает весь stack. Caddy доступен на `http://localhost`, backend direct на `http://localhost:8080`.

## 8. Проверка качества

GitHub Actions: frontend lint, Go tidy/fmt/test, compose smoke с проверкой health, readiness, API и 404.

## 9. Frontend/Figma

Слайд заполняется frontend/design командой: ссылка на Figma, основной экран, loading/error states.
