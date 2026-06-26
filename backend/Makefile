.PHONY: fmt fmt-check generate test tidy tidy-check run migrate-up check

fmt:
	gofmt -w ./cmd ./internal

fmt-check:
	@test -z "$$(gofmt -l ./cmd ./internal)"

generate:
	go run github.com/ogen-go/ogen/cmd/ogen@v1.22.0 --target internal/openapi --package openapi --clean openapi/openapi.yaml
	sqlc generate

test:
	go test ./...

tidy:
	go mod tidy

tidy-check:
	go mod tidy
	git diff --exit-code -- go.mod go.sum

run:
	go run ./cmd/api

migrate-up:
	go run ./cmd/migrate

check: tidy-check fmt-check test
