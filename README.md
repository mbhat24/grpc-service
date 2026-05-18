# gRPC Service

Production-grade gRPC service in Go with interceptors, TLS/mTLS, health checks, graceful shutdown, and an interactive CLI client.

## Features

- **Protocol Buffers**: CRUD + streaming API for a `User` resource
- **gRPC Interceptors**: Logging (structured with zap), panic recovery, request ID propagation
- **TLS/mTLS**: Optional server/client certificate support
- **Health Checks**: Built-in gRPC health probe
- **Graceful Shutdown**: 15-second graceful stop with force fallback
- **Reflection**: Enabled for `grpcurl` debugging
- **Interactive CLI**: Create/get/list/update/delete/stream users from the terminal
- **Docker**: Multi-stage build

## Project Structure

```
.
├── api/
│   ├── proto/user.proto      # Protobuf definitions
│   └── gen/v1/               # Generated Go + gRPC code
├── cmd/
│   ├── server/main.go        # Server entry point
│   └── client/main.go        # Interactive CLI client
├── internal/
│   ├── config/               # Viper-based configuration
│   ├── client/               # gRPC client connection helper
│   ├── interceptors/         # Unary & stream interceptors
│   ├── logger/               # Zap structured logger
│   ├── server/               # gRPC server wrapper
│   └── service/              # In-memory user store (business logic)
├── pkg/tls/                  # TLS/mTLS helpers
├── scripts/gen-certs.sh      # Self-signed cert generator
├── certs/                    # TLS certificates (gitignored)
├── config.yaml               # Application configuration
├── Dockerfile
├── Makefile
└── go.mod
```

## Quick Start

### Prerequisites

- Go 1.22+
- `protoc` + `protoc-gen-go` + `protoc-gen-go-grpc`
- Make

### Install Protobuf Plugins

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Build & Run Server

```bash
cd grpc-service
make build-server
make server
```

### Run Client

In another terminal:

```bash
make client
```

Then use interactive commands:

```
> create alice@example.com Alice 30 admin
> list
> get <id>
> update <id> name=Bob
> delete <id>
> stream
> quit
```

## Generate Certificates (Optional TLS)

```bash
make certs
```

Update `config.yaml`:

```yaml
server:
  enable_tls: true
  tls_cert: "certs/server.crt"
  tls_key: "certs/server.key"

client:
  enable_tls: true
  tls_ca: "certs/ca.crt"
```

## Testing

```bash
make test
```

## Docker

```bash
make docker
```

## API

| Method | Type | Description |
|--------|------|-------------|
| `CreateUser` | Unary | Create a new user |
| `GetUser` | Unary | Get user by ID |
| `UpdateUser` | Unary | Update user fields |
| `DeleteUser` | Unary | Delete user by ID |
| `ListUsers` | Unary | List/filter users |
| `StreamUsers` | Server Stream | Stream all users |

## License

MIT
