APP_NAME=bookstore-api

.PHONY: run test lint build clean

run:
	go run ./cmd/api

test:
	go test ./internal/... -v

test-coverage:
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

build:
	go build -o $(APP_NAME) ./cmd/api

clean:
	rm -f $(APP_NAME) coverage.out coverage.html

# placeholder lint target – có thể thay bằng golangci-lint nếu cần
lint:
	go vet ./...
	go fmt ./...


