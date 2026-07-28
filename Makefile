BINARY_NAME := api
BINARY_PATH := bin/$(BINARY_NAME)
IMAGE_NAME  := go-api-reference

.PHONY: build
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY_PATH) ./cmd/api

.PHONY: run
run:
	go run ./cmd/api

.PHONY: test
test:
	go test ./... -race -cover

.PHONY: cover
cover:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

.PHONY: fmt
fmt:
	gofmt -l -w .

.PHONY: vet
vet:
	go vet ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: check
check: fmt vet lint test

.PHONY: docker-build
docker-build:
	docker build -t $(IMAGE_NAME):local .

.PHONY: docker-run
docker-run:
	docker run --rm -p 8080:8080 $(IMAGE_NAME):local

.PHONY: clean
clean:
	rm -rf bin coverage.out coverage.html
