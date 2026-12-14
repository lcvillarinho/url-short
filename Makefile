.PHONY: test cover build vet lint run

test:
	go test -race -count=1 ./...

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

build:
	go build ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

run:
	go run ./cmd/server
