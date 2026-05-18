APP_NAME := grpc-service
PROTO_DIR := api/proto
GEN_DIR := api/gen/v1
GO := go
PROTOC := protoc

.PHONY: all build server client proto test clean lint certs docker

all: proto build

build: build-server build-client

build-server:
	$(GO) build -o bin/server ./cmd/server

build-client:
	$(GO) build -o bin/client ./cmd/client

server: build-server
	./bin/server

client: build-client
	./bin/client

proto:
	@mkdir -p $(GEN_DIR)
	$(PROTOC) --go_out=$(GEN_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(GEN_DIR) --go-grpc_opt=paths=source_relative \
		--proto_path=$(PROTO_DIR) user.proto

test:
	$(GO) test -v -race ./...

lint:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

deps:
	$(GO) mod download
	$(GO) mod tidy

certs:
	./scripts/gen-certs.sh

docker:
	docker build -t $(APP_NAME):latest .

clean:
	rm -rf bin/ $(GEN_DIR)
