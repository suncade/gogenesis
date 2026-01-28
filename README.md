# 🚀 Gogenesis

[中文](README.CN.md) | [EN](README.md)

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/license/mit)

## What is Gogenesis?

**Gogenesis** is my personal learning project for practicing **Clean Architecture** principles and **Go community best practices**. It mainly demonstrates how to build modern Go microservices.

Built on **Protocol Buffers**, **gRPC Gateway**, and **OpenAPI 3.0**, Gogenesis provides a complete example of how to structure a Go application following industry-standard patterns. To help you learn Go and explore Clean Architecture, it currently demonstrates:

- **Clean Architecture**: Separation of concerns with domain-driven design principles
- **Proto-First Development**: Define APIs once, generate everything automatically
- **Modern Go Practices**: Following Go community conventions and best practices
- **Development & Production Modes**: Convenient development and production patterns

## ✨ Features

- **Proto-First Architecture**: Define APIs once in `.proto` files, generate everything automatically
- **gRPC + HTTP Gateway**: Automatic HTTP/REST API generation from gRPC services
- **OpenAPI 3.0**: Auto-generated API documentation for frontend integration
- **Type Safety**: Automatic validation and type generation from proto definitions
- **Clean Architecture**: Clear separation of concerns with domain-driven design
- **Modern Tooling**: Hot reload, code generation, and developer-friendly workflows

## 🏗 Architecture

```
┌─────────────────┐
│   Proto Files   │ ← Single source of truth
│  (api/proto/)   │
└────────┬────────┘
         │
    ┌────┴────┐
    │  protoc │
    └────┬────┘
         │
    ┌────┴─────────────────────────────────┐
    │                                       │
┌───▼──────────┐  ┌─────────────┐  ┌──────▼──────┐
│ gRPC Server  │  │   Gateway   │  │  OpenAPI 3  │
│              │  │  (HTTP/REST)│  │  Document   │
└──────┬───────┘  └──────┬──────┘  └─────────────┘
       │                 │
       └────────┬────────┘
                │
         ┌──────▼──────┐
         │  Handlers   │
         │  (Business) │
         └─────────────┘
```

## 🛠 Tech Stack

- **Protocol Buffers**: Interface definition
- **gRPC**: Internal service communication
- **gRPC Gateway**: HTTP/gRPC translation
- **protoc-gen-validate**: Automatic validation
- **protoc-gen-openapi**: OpenAPI 3.0 generation (solo-io) - generates unified OpenAPI spec for all modules
- **GORM**: ORM framework
- **PostgreSQL**: Database
- **Redis**: Caching
- **Asynq**: Task queue

## 📦 Installation

```bash
# Clone the repository
git clone https://github.com/suncade/gogenesis.git
cd gogenesis

# Install dependencies
go mod download

# Install proto tools
make proto-tools-install

# Download proto dependencies
make proto-deps

# Copy environment file
cp .env.example .env
# Edit .env with your configuration
```

## 🚦 Quick Start

```bash
# Generate protobuf code
make proto-gen-all

# Database migrations
go run main.go migrate create --name create_users_table  # Create new migration
go run main.go migrate up                                # Run pending migrations
go run main.go migrate down                              # Rollback last batch
go run main.go migrate status                            # Check migration status
```

### Development Mode (Hot Reload)

For local development with automatic recompilation on code changes:

```bash
# First install air: go install github.com/air-verse/air@latest
make dev-gateway  # Start Gateway server with hot reload
make dev-grpc     # Start gRPC server with hot reload
make dev-worker   # Start Worker server with hot reload
```

### Production Mode

For production deployment, requires manual compilation and restart:

```bash
# Option 1: Direct run (for testing)
make run-gateway  # Start Gateway server
make run-grpc     # Start gRPC server
make run-worker   # Start Worker server

# Option 2: Build and run (recommended for production)
make build                # Build binary
./bin/gogenesis gateway   # Start Gateway server
./bin/gogenesis grpc      # Start gRPC server
./bin/gogenesis worker    # Start Worker server
```

## 📚 Documentation

- API Documentation: `http://localhost:9000/api/docs`
- OpenAPI Spec: `api/openapi/openapi.yaml`

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
go test -v -coverprofile=coverage.cov ./...
go tool cover -func coverage.cov
```

## 🔧 Development

See `ARCHITECTURE.md` for detailed architecture and development guide.

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
