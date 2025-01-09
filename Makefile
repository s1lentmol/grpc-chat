# Project variables
BINARY_NAME = grpc-chat
BUILD_DIR = bin
PROTO_DIR = proto
DOCKER_IMAGE = grpc-chat
DOCKER_USERNAME = s1lentmol
CONFIG_FILE = ./configs/default_config.env

# Go parameters
GOCMD = go
GOBUILD = $(GOCMD) build
GOTEST = $(GOCMD) test
GOGET = $(GOCMD) get
GOMOD = $(GOCMD) mod
GOFMT = $(GOCMD) fmt
GOVET = $(GOCMD) vet

# Build flags
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 'dev')
LDFLAGS = -ldflags="-w -s -X main.Version=$(VERSION)"

.PHONY: help
help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the application
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/chat

.PHONY: run
run: build ## Build and run the application
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME) --config $(CONFIG_FILE)

.PHONY: dev
dev: ## Run the application with hot reload (requires air)
	@command -v air > /dev/null || (echo "air not found, install with: go install github.com/air-verse/air@latest" && exit 1)
	air

.PHONY: test
test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

.PHONY: test-coverage
test-coverage: test ## Run tests with coverage report
	@echo "Generating coverage report..."
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: lint
lint: ## Run linters
	@echo "Running linters..."
	@command -v golangci-lint > /dev/null || (echo "golangci-lint not found, install from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) ./...
	@command -v goimports > /dev/null && goimports -w . || echo "goimports not found, skipping"

.PHONY: vet
vet: ## Run go vet
	@echo "Running go vet..."
	$(GOVET) ./...

.PHONY: tidy
tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	$(GOMOD) tidy
	$(GOMOD) verify

.PHONY: clean
clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

.PHONY: proto
proto: ## Generate protobuf code
	@echo "Generating protobuf code..."
	@command -v protoc > /dev/null || (echo "protoc not found, install from https://grpc.io/docs/protoc-installation/" && exit 1)
	protoc \
		--go_out=./$(PROTO_DIR)/gen \
		--go_opt=paths=source_relative \
		--go-grpc_out=require_unimplemented_servers=false:./$(PROTO_DIR)/gen \
		--go-grpc_opt=paths=source_relative \
		./$(PROTO_DIR)/grpcchatter.proto

.PHONY: docker-build
docker-build: ## Build docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest -f Dockerfile .

.PHONY: docker-run
docker-run: ## Run docker container
	@echo "Running Docker container..."
	docker run --rm -p 8080:8080 -p 5050:5050 $(DOCKER_IMAGE):latest

.PHONY: docker-push
docker-push: docker-build ## Build and push docker image
	@echo "Pushing Docker image..."
	docker tag $(DOCKER_IMAGE):latest $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)
	docker tag $(DOCKER_IMAGE):latest $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest
	docker push $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)
	docker push $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest

.PHONY: compose-up
compose-up: ## Start docker-compose services
	@echo "Starting docker-compose services..."
	docker-compose up -d

.PHONY: compose-down
compose-down: ## Stop docker-compose services
	@echo "Stopping docker-compose services..."
	docker-compose down

.PHONY: compose-logs
compose-logs: ## Show docker-compose logs
	docker-compose logs -f

.PHONY: compose-rebuild
compose-rebuild: ## Rebuild and restart docker-compose services
	@echo "Rebuilding docker-compose services..."
	docker-compose up -d --build

.PHONY: db-migrate
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	@command -v migrate > /dev/null || (echo "golang-migrate not found, install from https://github.com/golang-migrate/migrate" && exit 1)
	# Add your migration command here

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/air-verse/air@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

.PHONY: deps
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOGET) -v ./...
	$(GOMOD) download

.PHONY: check
check: fmt vet lint test ## Run all checks (fmt, vet, lint, test)

.PHONY: all
all: clean deps check build ## Run clean, deps, check and build

.DEFAULT_GOAL := help
