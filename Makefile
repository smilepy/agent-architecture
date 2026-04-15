.PHONY: build test lint clean docker

BINARY_DIR := bin
LDFLAGS := -ldflags="-s -w"

build:
	mkdir -p $(BINARY_DIR)
	go build $(LDFLAGS) -o $(BINARY_DIR)/claw ./cmd/claw
	go build $(LDFLAGS) -o $(BINARY_DIR)/claw-server ./cmd/claw-server
	go build $(LDFLAGS) -o $(BINARY_DIR)/claw-worker ./cmd/claw-worker

test:
	go test -race -timeout 120s ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf $(BINARY_DIR)

docker:
	docker build -t claw:latest .

tidy:
	go mod tidy
