.PHONY: help proto-tools-install proto-deps proto-gen-all dev-gateway dev-grpc dev-worker run-gateway run-grpc run-worker build test

# 默认目标
help:
	@echo "Gogenesis - Proto-First Go Framework"
	@echo ""
	@echo "Available commands:"
	@echo "  make proto-tools-install   - 安装所有 Proto 代码生成工具"
	@echo "  make proto-deps            - 下载 Proto 依赖（Google API）"
	@echo "  make proto-gen-all         - 生成所有 Proto 代码（gRPC + Gateway + Validate + OpenAPI）"
	@echo ""
	@echo "开发模式（热重载，需要安装 air: go install github.com/air-verse/air@latest）"
	@echo "  make dev-gateway           - 启动 Gateway 服务器（HTTP + gRPC）"
	@echo "  make dev-grpc              - 启动 gRPC 服务器"
	@echo "  make dev-worker            - 启动 Worker 服务器"
	@echo ""
	@echo "正式启动（生产环境）"
	@echo "  make run-gateway           - 启动 Gateway 服务器（需要手动重启）"
	@echo "  make run-grpc              - 启动 gRPC 服务器（需要手动重启）"
	@echo "  make run-worker            - 启动 Worker 服务器（需要手动重启）"
	@echo ""
	@echo "  make test                  - 运行测试"

# 工具版本定义（固定版本，确保可重复构建）
PROTOC_GEN_OPENAPI_VERSION ?= v0.4.0

# 安装 Proto 工具
# 设计原则：
# 1. 使用标准 go install 方式安装工具（符合 Go 社区最佳实践）
# 2. 固定工具版本，确保可重复构建
# 3. solo-io/protoc-gen-openapi 需要从源码构建（官方要求），但使用固定版本
proto-tools-install:
	@echo "Installing protobuf tools..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@go install github.com/envoyproxy/protoc-gen-validate@latest
	@echo "Installing protoc-gen-openapi (solo-io) version $(PROTOC_GEN_OPENAPI_VERSION)..."
	@GOBIN_PATH=$$(go env GOPATH)/bin; \
	if [ -n "$$GOBIN" ]; then \
		GOBIN_PATH=$$GOBIN; \
	fi; \
	if ! command -v protoc-gen-openapi >/dev/null 2>&1; then \
		echo "Building protoc-gen-openapi from source (official method)..."; \
		TMP_DIR=$$(mktemp -d); \
		trap "rm -rf $$TMP_DIR" EXIT; \
		git clone --depth 1 --branch $(PROTOC_GEN_OPENAPI_VERSION) https://github.com/solo-io/protoc-gen-openapi.git $$TMP_DIR/protoc-gen-openapi 2>/dev/null || \
		(git clone --depth 1 https://github.com/solo-io/protoc-gen-openapi.git $$TMP_DIR/protoc-gen-openapi && \
		cd $$TMP_DIR/protoc-gen-openapi && git checkout $(PROTOC_GEN_OPENAPI_VERSION) 2>/dev/null || true); \
		cd $$TMP_DIR/protoc-gen-openapi && \
		make build && \
		if [ -f _output/.bin/protoc-gen-openapi ]; then \
			mkdir -p $$GOBIN_PATH && \
			cp _output/.bin/protoc-gen-openapi $$GOBIN_PATH/protoc-gen-openapi && \
			chmod +x $$GOBIN_PATH/protoc-gen-openapi && \
			echo "protoc-gen-openapi installed to $$GOBIN_PATH"; \
		else \
			echo "Error: Failed to build protoc-gen-openapi" && exit 1; \
		fi; \
		rm -rf $$TMP_DIR; \
	else \
		echo "protoc-gen-openapi already installed at $$(which protoc-gen-openapi)"; \
	fi
	@echo "All tools installed!"

# 下载 Proto 依赖
proto-deps:
	@echo "Downloading proto dependencies..."
	@if [ ! -d "third_party/googleapis" ] || [ -z "$$(ls -A third_party/googleapis 2>/dev/null)" ]; then \
		echo "Cloning googleapis..."; \
		rm -rf third_party/googleapis; \
		git clone --depth 1 https://github.com/googleapis/googleapis.git third_party/googleapis; \
	fi
	@if [ ! -d "third_party/validate" ] || [ -z "$$(ls -A third_party/validate 2>/dev/null)" ]; then \
		echo "Cloning protoc-gen-validate..."; \
		rm -rf third_party/validate; \
		git clone --depth 1 https://github.com/bufbuild/protoc-gen-validate.git third_party/validate; \
	fi
	@echo "Dependencies downloaded!"

# 生成 Proto 代码
# 用法:
#   make proto-gen-all                         - 生成所有 proto 文件的 Go 代码和统一的 OpenAPI 3.0 文档
#   make proto-gen-all FILE=path/to.proto      - 仅生成单个 proto 文件的 Go 代码（不更新 OpenAPI，用于快速开发迭代）
#
# 注意事项:
#   - 生成单个文件时，OpenAPI 文档不会被更新，因为 OpenAPI 需要包含所有模块的定义
#   - 在提交代码或部署前，请运行不带 FILE 参数的命令以更新完整的 OpenAPI 文档
#   - OpenAPI 文件固定位置: api/openapi/openapi.yaml (YAML格式，运行时转换为JSON提供服务)
proto-gen-all:
	@echo "Generating protobuf code..."
	@if [ -n "$(FILE)" ]; then \
		echo "Processing: $(FILE)"; \
		protoc -I. \
			-Ithird_party/googleapis \
			-Ithird_party/validate \
			--go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
			--validate_out=lang=go:. --validate_opt=paths=source_relative \
			"$(FILE)"; \
	else \
		echo "Generating Go code for all proto files..."; \
		for proto in $$(find api/proto -name "*.proto"); do \
			echo "Processing: $$proto"; \
			protoc -I. \
				-Ithird_party/googleapis \
				-Ithird_party/validate \
				--go_out=. --go_opt=paths=source_relative \
				--go-grpc_out=. --go-grpc_opt=paths=source_relative \
				--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
				--validate_out=lang=go:. --validate_opt=paths=source_relative \
				"$$proto"; \
		done; \
		echo "Generating unified OpenAPI 3.0 specification..."; \
		mkdir -p api/openapi; \
		protoc -I. \
			-Ithird_party/googleapis \
			-Ithird_party/validate \
			--openapi_out=api/openapi \
			$$(find api/proto -name "*.proto"); \
		if [ -d api/openapi/api/proto ]; then \
			find api/openapi/api/proto -name "*.yaml" -o -name "*.json" | head -1 | xargs -I {} sh -c 'if [ "$${1%.yaml}" != "$$1" ]; then mv "$$1" api/openapi/openapi.yaml 2>/dev/null || true; elif [ "$${1%.json}" != "$$1" ]; then mv "$$1" api/openapi/openapi.json 2>/dev/null || true; fi' _ {}; \
			rm -rf api/openapi/api 2>/dev/null || true; \
		fi; \
	fi
	@echo "Protobuf code generated!"

# 开发模式：热重载启动（需要先安装 air: go install github.com/air-verse/air@latest）
# 注意：开发模式使用 air 自动检测代码变化并重新编译，适合开发调试
dev-gateway:
	@echo "Starting Gateway server with hot reload..."
	@air -c .air-gateway.toml

dev-grpc:
	@echo "Starting gRPC server with hot reload..."
	@air -c .air-grpc.toml

dev-worker:
	@echo "Starting Worker server with hot reload..."
	@air -c .air-worker.toml

# 正式启动：普通启动（生产环境使用）
# 注意：正式启动需要手动编译和重启，适合生产环境部署
# 建议使用 systemd、supervisor 或 Docker 等进程管理工具
run-gateway:
	@echo "Starting Gateway server..."
	@go run main.go gateway

run-grpc:
	@echo "Starting gRPC server..."
	@go run main.go grpc

run-worker:
	@echo "Starting Worker server..."
	@go run main.go worker

# 构建二进制文件（生产环境部署）
build:
	@echo "Building binary..."
	@go build -o bin/gogenesis main.go

# 测试
test:
	@echo "Running tests..."
	@go test -v ./...
