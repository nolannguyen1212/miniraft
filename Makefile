BINARY := miniraft
BIN_DIR := bin

.DEFAULT_GOAL := help
.PHONY: help build run proto diagram lint fmt test


help: ## show targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "%-10s %s\n", $$1, $$2}'

build: ## build BINARY
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/miniraft

run: ## run server
	go run ./cmd/miniraft

proto: ## run protobuf gen
	buf generate

diagram: ## render d2 diagram
	d2 --layout dagre --theme 200 --pad 24 assets/architecture.d2 assets/architecture.svg

lint: ## golangci-lint
	golangci-lint run ./...

test: ## run tests
	go test -race ./...
