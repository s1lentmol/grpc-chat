# grpc-chat

Real-time chat application with gRPC bidirectional streaming, JWT authentication, and Clean Architecture.

## Description

Chat server with dual-server architecture: REST API for user management and authentication, gRPC server for real-time messaging. Chat rooms are managed in-memory with short access codes. Users authenticate via REST endpoints and communicate through gRPC streams.

## Technologies

**Core**
- Go 1.23
- gRPC with Protocol Buffers
- PostgreSQL 16

**Libraries**
- github.com/jackc/pgx/v5 - PostgreSQL driver and connection pooling
- google.golang.org/grpc - gRPC framework
- github.com/golang-jwt/jwt - JWT authentication
- github.com/gorilla/mux - HTTP routing
- go.uber.org/zap - Structured logging
- github.com/spf13/viper - Configuration management
- golang.org/x/crypto/bcrypt - Password hashing

**Infrastructure**
- Docker and Docker Compose

## Running

```bash
docker compose up
```

Or locally:

```bash
go run ./cmd/grpcchatter/main.go
```