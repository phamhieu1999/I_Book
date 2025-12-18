APP_NAME=bookstore-api

.PHONY: run test lint

run:
	go run ./cmd/api

test:
	go test ./internal/...

# placeholder lint target – có thể thay bằng golangci-lint nếu cần
lint:
	go vet ./...


