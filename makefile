
server-start:
	go run ./cmd/api/main.go

build:
	go build -o fiber-short-url ./cmd/api

install:
	go mod tidy

test:
	go test ./...

test-cov:
	go test ./... -cover
