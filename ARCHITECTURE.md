# Gogenesis 项目架构与目录结构

## 一、标准 Go 项目目录结构

```
gogenesis/
├── api/                           # API 定义层
│   ├── proto/                     # Protocol Buffers 定义
│   │   ├── user/
│   │   │   ├── user.proto         # 用户服务定义
│   │   │   └── user_grpc.pb.go    # 自动生成（gRPC）
│   │   │   └── user.pb.gw.go      # 自动生成（Gateway）
│   │   │   └── user.pb.validate.go # 自动生成（验证）
│   │   └── order/
│   │       └── order.proto
│   └── openapi/                   # 生成的 OpenAPI 文档
│       └── openapi.yaml           # 自动生成（OpenAPI 3.0，YAML格式，运行时转换为JSON）
│
├── cmd/                           # 应用程序入口点
│   ├── server/
│   │   ├── gateway.go             # gRPC Gateway 服务器
│   │   ├── grpc.go                # 纯 gRPC 服务器
│   │   └── worker.go              # 后台任务服务器
│   └── migrate.go                 # 数据库迁移工具
│
├── internal/                      # 私有应用代码
│   ├── config/                    # 配置管理
│   │   └── config.go              # 配置加载和结构
│   │
│   ├── container/                 # 依赖注入容器
│   │   └── container.go           # 依赖组装
│   │
│   ├── domain/                    # 领域层（业务核心）
│   │   ├── entity/                # 领域实体
│   │   │   ├── user.go
│   │   │   └── order.go
│   │   └── repository/            # 仓储接口
│   │       ├── user.go
│   │       └── order.go
│   │
│   ├── infrastructure/            # 基础设施层
│   │   ├── database/              # 数据库驱动
│   │   │   └── postgres.go
│   │   ├── cache/                 # 缓存驱动
│   │   │   └── redis.go
│   │   └── messaging/             # 消息队列
│   │       └── asynq.go
│   │
│   ├── application/               # 应用层（UseCase）
│   │   ├── user/
│   │   │   ├── usecase.go         # UseCase 接口
│   │   │   ├── create.go          # 创建用户
│   │   │   ├── get_detail.go      # 获取详情
│   │   │   └── ...
│   │   └── order/
│   │       └── ...
│   │
│   ├── interface/                 # 接口层（适配器）
│   │   ├── grpc/                  # gRPC 处理器
│   │   │   ├── user/
│   │   │   │   ├── handler.go     # Handler 实现
│   │   │   │   └── converter.go   # Proto ↔ Domain 转换
│   │   │   └── order/
│   │   │
│   │   ├── gateway/               # Gateway 中间件和配置
│   │   │   ├── server.go          # Gateway 服务器启动
│   │   │   ├── middleware.go      # HTTP 中间件
│   │   │   └── router.go          # 路由注册
│   │   │
│   │   └── worker/                # 后台任务处理器
│   │       └── user/
│   │
│   └── pkg/                       # 内部共享包
│       ├── errors/                # 错误处理
│       │   └── errors.go
│       ├── logger/                # 日志工具（包装）
│       └── validator/             # 验证工具（包装）
│
├── migrations/                    # 数据库迁移
│   └── ...
│
├── scripts/                       # 脚本文件
│   └── ...
│
├── third_party/                   # 第三方 Proto 依赖
│   ├── googleapis/                # Google API 注解
│   │   └── google/
│   │       └── api/
│   │           ├── annotations.proto
│   │           └── field_behavior.proto
│   └── validate/                  # protoc-gen-validate
│       └── validate/
│           └── validate.proto
│
├── docs/                          # 项目文档
│   └── ...
│
├── .env.example                   # 环境变量示例
├── .gitignore
├── Makefile                       # 构建和开发命令
├── go.mod
├── go.sum
└── main.go                        # 程序入口
```

## 二、项目信息

- **项目名称**: gogenesis
- **Module 路径**: `github.com/suncade/gogenesis`
- **技术栈**:
  - **核心框架**: Protocol Buffers, gRPC, gRPC Gateway, protoc-gen-validate, protoc-gen-openapi (solo-io)
  - **基础设施**: GORM, PostgreSQL, Redis, Asynq, OpenTelemetry, Zap

## 三、核心组件说明

### 3.1 API 层（`api/`）

**职责**: 接口定义和契约
- `proto/`: 所有 `.proto` 文件，包含 gRPC 服务和 Gateway 注解
- `openapi/`: 自动生成的 OpenAPI 3.0 文档

### 3.2 接口层（`internal/interface/`）

**职责**: 外部接口适配
- `grpc/`: gRPC handler 实现，调用 application 层
- `gateway/`: gRPC Gateway 服务器配置（自动路由，无需手动编写）
- `worker/`: 异步任务处理器

### 3.3 应用层（`internal/application/`）

**职责**: 业务逻辑实现
- UseCase 模式，封装业务规则和用例流程
- 独立于接口层，可被 gRPC、Gateway、Worker 复用
- 每个业务域（如 user、order）包含独立的 UseCase 实现

### 3.4 领域层（`internal/domain/`）

**职责**: 核心业务模型
- `entity/`: 领域实体，纯业务对象，不依赖基础设施
- `repository/`: 仓储接口定义，遵循依赖倒置原则

### 3.5 基础设施层（`internal/infrastructure/`）

**职责**: 外部依赖实现
- `database/`: 数据库连接和驱动
- `cache/`: Redis 缓存
- `messaging/`: 消息队列客户端

## 四、核心特性

1. **Proto-First**: 所有接口定义在 proto 文件中
2. **自动生成**: Gateway、验证、OpenAPI 文档自动生成
3. **契约优先**: 前后端基于 OpenAPI 契约开发
4. **Clean Architecture**: 清晰的分层架构
5. **类型安全**: 自动生成类型和验证代码

## 五、工作流程

### 5.1 开发流程

```mermaid
graph LR
    A[编写 Proto] --> B[生成代码]
    B --> C[实现 Handler]
    C --> D[实现 UseCase]
    D --> E[测试]
```

### 5.2 代码生成流程

#### 生成所有文件（推荐用于提交和部署前）

```bash
# 生成所有 proto 文件的 Go 代码和统一的 OpenAPI 3.0 文档
make proto-gen-all

# 生成内容：
# - api/proto/user/user_grpc.pb.go (gRPC 客户端/服务端)
# - api/proto/user/user.pb.gw.go (HTTP Gateway 路由)
# - api/proto/user/user.pb.validate.go (验证规则)
# - api/openapi/openapi.yaml (OpenAPI 3.0 文档，YAML格式，包含所有模块的 API 定义)
```

**使用场景**：
- 首次生成代码
- 提交代码前（确保 OpenAPI 文档同步）
- 部署前（确保文档完整）
- CI/CD 流程中

#### 生成单个文件（仅用于快速开发迭代）

```bash
# 仅生成单个 proto 文件的 Go 代码（不更新 OpenAPI 文档）
make proto-gen-all FILE=api/proto/user/user.proto

# 生成内容：
# - api/proto/user/user_grpc.pb.go
# - api/proto/user/user.pb.gw.go
# - api/proto/user/user.pb.validate.go
# 注意：OpenAPI 文档不会被更新
```

**使用场景**：
- 快速开发迭代（修改单个 proto 文件后快速生成）
- 本地测试单个模块
- **注意**：使用后需要在提交前运行 `make proto-gen-all` 更新 OpenAPI 文档

#### OpenAPI 文档说明

- **固定路径**：`api/openapi/openapi.yaml`（YAML格式）
- **生成时机**：仅在 `make proto-gen-all`（不带 FILE 参数）时生成
- **包含内容**：所有模块（user、order 等）的 API 定义
- **格式说明**：工具默认生成 YAML 格式，通过 `/openapi.json` 端点运行时转换为 JSON 格式提供服务
- **用途**：
  - Swagger UI 展示（`http://localhost:9000/api/docs`）
  - 前端代码生成（`openapi-generator` 等工具）
  - API 文档查看（`http://localhost:9000/openapi.json`）

### 5.3 请求流程

```
HTTP Request
    ↓
Gateway (自动路由转换)
    ↓
gRPC Request
    ↓
gRPC Handler (internal/interface/grpc/)
    ↓
UseCase (internal/application/)
    ↓
Repository (internal/infrastructure/)
    ↓
Database
```

## 六、数据库迁移

### 6.1 迁移系统概述

项目使用基于 GORM 的自定义迁移系统，迁移文件位于 `migrations/` 目录。每个迁移文件包含 `Up` 和 `Down` 函数，用于应用和回滚数据库变更。

### 6.2 迁移命令

**创建新迁移**
```bash
go run main.go migrate create --name create_users_table
```

这将生成一个新文件：`migrations/YYYYMMDDHHMMSS_create_users_table.go`

**执行迁移（应用所有待执行的迁移）**
```bash
go run main.go migrate up
```

**回滚迁移（回滚最后一批迁移）**
```bash
go run main.go migrate down
```

**查看迁移状态**
```bash
go run main.go migrate status
```

### 6.3 迁移文件结构

每个迁移文件遵循以下结构：

```go
package migrations

import (
	"time"
	"gorm.io/gorm"
)

func init() {
	migrator.AddMigration(&Migration{
		Name:      "20250227233650_create_users_table",
		Up:        mig_20250227233650_create_users_table_up,
		Down:      mig_20250227233650_create_users_table_down,
	})
}

func mig_20250227233650_create_users_table_up(tx *gorm.DB) error {
	// 执行创建表的 SQL
	return tx.Exec(`CREATE TABLE IF NOT EXISTS users (...)`).Error
}

func mig_20250227233650_create_users_table_down(tx *gorm.DB) error {
	// 回滚操作
	return tx.Exec(`DROP TABLE IF EXISTS users`).Error
}
```

### 6.4 数据库初始化

首次部署时，迁移系统会自动创建 `schema_migrations` 表来跟踪已执行的迁移。运行 `migrate up` 会自动处理所有待执行的迁移。

### 6.5 最佳实践

1. **迁移命名**: 使用描述性的名称，如 `create_users_table`、`add_email_to_users`
2. **幂等性**: 迁移应该可以安全地多次执行（使用 `IF NOT EXISTS`、`IF EXISTS` 等）
3. **回滚支持**: 确保 `Down` 函数能正确回滚 `Up` 函数所做的更改
4. **原子性**: 每个迁移在一个事务中执行，失败时会自动回滚
5. **版本控制**: 所有迁移文件应该提交到版本控制系统

## 七、开发工作流

1. **定义 Proto**: 在 `api/proto/` 中定义接口
2. **生成代码**: `make proto-gen-all` 生成所有代码
3. **实现 Handler**: 在 `internal/interface/grpc/` 实现业务逻辑
4. **测试**: Gateway 自动提供 HTTP 端点，可直接测试
5. **文档**: OpenAPI 文档自动更新

## 八、启动方式

### 8.1 开发模式（热重载）

开发模式使用 `air` 工具自动检测代码变化并重新编译，适合本地开发：

```bash
# 需要先安装: go install github.com/air-verse/air@latest
make dev-gateway  # 启动 Gateway 服务器（热重载）
make dev-grpc     # 启动 gRPC 服务器（热重载）
make dev-worker   # 启动 Worker 服务器（热重载）
```

**特点**：
- ✅ 自动检测代码变化
- ✅ 自动重新编译和重启
- ❌ 不适合生产环境（性能开销）
- ❌ 需要手动重启（代码错误时需要）

### 8.2 正式启动（生产环境）

正式启动方式用于生产环境部署：

```bash
# 方式1: 直接运行（适合开发测试）
make run-gateway  # 启动 Gateway 服务器
make run-grpc     # 启动 gRPC 服务器
make run-worker   # 启动 Worker 服务器

# 方式2: 编译后运行（推荐生产环境）
make build                    # 编译二进制文件
./bin/gogenesis gateway       # 启动 Gateway 服务器
./bin/gogenesis grpc          # 启动 gRPC 服务器
./bin/gogenesis worker        # 启动 Worker 服务器
```

**生产环境部署建议**：

1. **使用进程管理工具**
   - systemd（Linux）
   - supervisor
   - Docker / Kubernetes
   - PM2（Node.js 生态）

2. **配置健康检查**
   - Gateway 健康检查端点：`GET /health`（如果实现）
   - gRPC 健康检查：使用 gRPC health check protocol

3. **日志管理**
   - 配置日志轮转
   - 使用日志聚合工具（ELK、Loki等）
   - 结构化日志输出

4. **资源限制**
   - CPU 和内存限制
   - 文件描述符限制
   - 连接数限制

5. **反向代理**
   - 使用 Nginx 或 Traefik 进行负载均衡
   - 配置 SSL/TLS
   - 设置超时和重试策略

### 8.3 启动注意事项

1. **环境变量**：确保 `.env` 文件配置正确
2. **数据库连接**：确保数据库已启动并可连接
3. **Redis 连接**：Worker 服务器需要 Redis 连接
4. **端口冲突**：检查 HTTP 和 gRPC 端口是否被占用
5. **Proto 代码**：确保已运行 `make proto-gen-all` 生成代码
6. **数据库迁移**：确保已运行 `go run main.go migrate up`

## 九、测试

### 9.1 测试框架

项目使用 `testify` 和 `sqlmock` 进行测试：

- **testify/suite**: 测试套件，组织相关测试
- **sqlmock**: 数据库 mock，测试 Repository 层
- **testify/assert**: 断言库

### 9.2 运行测试

```bash
# 运行所有测试
make test

# 运行特定包的测试
go test -v ./internal/infrastructure/database/...

# 运行测试并生成覆盖率报告
go test -v -coverprofile=coverage.cov ./...
go tool cover -func coverage.cov
go tool cover -html=coverage.cov
```

### 9.3 测试最佳实践

1. **Repository 层测试**：使用 `sqlmock` 模拟数据库
2. **UseCase 层测试**：使用 mock 对象模拟 Repository
3. **Handler 层测试**：使用 gRPC 客户端进行集成测试
4. **覆盖率目标**：建议达到 70% 以上的代码覆盖率

## 十、注意事项

1. **模块路径**: 所有 import 使用 `github.com/suncade/gogenesis`
2. **错误处理**: Gateway 需要将 gRPC 错误转换为 HTTP 状态码
3. **中间件**: Gateway 使用标准 HTTP 中间件，支持 CORS、日志、错误恢复等
4. **类型转换**: Proto message ↔ Domain entity 转换在 gRPC handler 中处理
5. **配置管理**: 使用 Viper 从 `.env` 文件加载配置，遵循 12-Factor App 原则
6. **开发 vs 生产**: 开发模式使用热重载，生产环境使用编译后的二进制文件
7. **依赖检查**: 启动前确保数据库、Redis 等依赖服务已启动
8. **端口配置**: 确保 `.env` 中的端口配置正确且未被占用