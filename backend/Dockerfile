# syntax=docker/dockerfile:1.7

FROM golang:1.26.4-alpine3.24 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.24.1
RUN addgroup -S app && adduser -S -G app -u 10001 app \
    && apk add --no-cache ca-certificates \
    && mkdir -p /app/db \
    && chown -R app:app /app
WORKDIR /app

COPY --from=build /out/api /app/api
COPY --from=build /out/migrate /app/migrate
COPY --chown=app:app db /app/db
COPY --chown=app:app openapi /app/openapi

USER app
EXPOSE 8080
CMD ["/app/api"]
