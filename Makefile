APP_NAME := api-golang
IMAGE    := $(APP_NAME):local

VERSION  ?= dev
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILT_AT ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X github.com/henvisi-1994/api-golang/internal/version.Version=$(VERSION) \
	-X github.com/henvisi-1994/api-golang/internal/version.Commit=$(COMMIT) \
	-X github.com/henvisi-1994/api-golang/internal/version.BuiltAt=$(BUILT_AT)

.PHONY: help run build test tidy fmt vet docker-build docker-up docker-down docker-logs clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

run: ## Run the API locally with go run
	go run ./cmd/api

build: ## Build the binary into ./bin
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME) ./cmd/api

test: ## Run the test suite with the race detector
	go test -race -cover ./...

tidy: ## Sync go.mod and go.sum
	go mod tidy

fmt: ## Format the code with gofmt
	gofmt -l -w .

vet: ## Run go vet
	go vet ./...

docker-build: ## Build the Docker image
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg BUILT_AT=$(BUILT_AT) \
		-t $(IMAGE) .

docker-up: ## Start the stack with docker compose
	docker compose up --build -d

docker-down: ## Stop the stack
	docker compose down

docker-logs: ## Follow the API logs
	docker compose logs -f api

clean: ## Remove build artifacts
	rm -rf bin
