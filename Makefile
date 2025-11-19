BINARY_NAME=order-service

.PHONY: all build test lint run docker-build docker-run

all: test lint build

build:
	@echo "Building..."
	go build -o bin/$(BINARY_NAME) ./cmd

test:
	@echo "Running tests..."
	go test -v ./...

lint:
	@echo "Linting..."
	golangci-lint run

run:
	@echo "Starting server..."
	go run ./cmd

docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):latest -f build/Dockerfile .

docker-run:
	@echo "Running in Docker..."
	docker run -p 8080:8080 $(BINARY_NAME):latest
