# 🚀 Gogenesis

[中文](README.CN.md) | [EN](README.md)

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/license/mit)

## 什么是 Gogenesis？

**Gogenesis** 是我的一个个人学习项目，学习实践 **Clean Architecture（整洁架构）** 原则以及 **Go 社区最佳实践**。主要展示了如何构建现代化的 Go 微服务。

基于 **Protocol Buffers**、**gRPC Gateway** 和 **OpenAPI 3.0** 构建，Gogenesis 提供了一个完整的示例，展示如何遵循行业标准模式来构建 Go 应用程序。方便您学习 Go、探索 Clean Architecture，目前主要展示了：

- **Clean Architecture（整洁架构）**：关注点分离，遵循领域驱动设计原则
- **Proto-First 开发**：一次定义 API，自动生成所有代码
- **现代 Go 实践**：遵循 Go 社区约定和最佳实践
- **生产&开发模式**：便捷的开发和生产模式

## ✨ 特性

- **Proto-First 架构**：在 `.proto` 文件中定义一次 API，自动生成所有代码
- **gRPC + HTTP Gateway**：从 gRPC 服务自动生成 HTTP/REST API
- **OpenAPI 3.0**：自动生成的 API 文档，便于前端集成
- **类型安全**：从 proto 定义自动生成验证和类型
- **Clean Architecture**：清晰的关注点分离，采用领域驱动设计
- **现代工具链**：热重载、代码生成和开发者友好的工作流

## 🏗 架构

```
┌─────────────────┐
│   Proto Files   │ ← 单一数据源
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

## 🛠 技术栈

- **Protocol Buffers**：接口定义
- **gRPC**：内部服务通信
- **gRPC Gateway**：HTTP/gRPC 转换
- **protoc-gen-validate**：自动验证
- **protoc-gen-openapi**：OpenAPI 3.0 生成（solo-io）- 为所有模块生成统一的 OpenAPI 规范
- **GORM**：ORM 框架
- **PostgreSQL**：数据库
- **Redis**：缓存
- **Asynq**：任务队列

## 📦 安装

```bash
# 克隆仓库
git clone https://github.com/suncade/gogenesis.git
cd gogenesis

# 安装依赖
go mod download

# 安装 proto 工具
make proto-tools-install

# 下载 proto 依赖
make proto-deps

# 复制环境配置文件
cp .env.example .env
# 编辑 .env 文件配置您的环境
```

## 🚦 快速开始

```bash
# 生成 protobuf 代码
make proto-gen-all

# 数据库迁移
go run main.go migrate create --name create_users_table  # 创建新迁移
go run main.go migrate up                                # 运行待执行的迁移（会插入默认 admin 用户，见下方）
go run main.go migrate down                              # 回滚最后一批迁移
go run main.go migrate status                            # 检查迁移状态
```

**默认管理员**：执行 `migrate up` 后会自动创建用户 `admin`（邮箱 `admin@test.com`，初始密码 `Admin@123`），首次登录后请修改密码。详见 [部署指南](docs/DEPLOYMENT.md#默认管理员账号)。

### 开发模式（热重载）

用于本地开发，代码更改时自动重新编译：

```bash
# 首先安装 air: go install github.com/air-verse/air@latest
make dev-gateway  # 启动 Gateway 服务器（热重载）
make dev-grpc     # 启动 gRPC 服务器（热重载）
make dev-worker   # 启动 Worker 服务器（热重载）
```

### 生产模式

用于生产部署，需要手动编译和重启：

```bash
# 选项 1：直接运行（用于测试）
make run-gateway  # 启动 Gateway 服务器
make run-grpc     # 启动 gRPC 服务器
make run-worker   # 启动 Worker 服务器

# 选项 2：构建并运行（推荐用于生产）
make build                # 构建二进制文件
./bin/gogenesis gateway   # 启动 Gateway 服务器
./bin/gogenesis grpc      # 启动 gRPC 服务器
./bin/gogenesis worker    # 启动 Worker 服务器
```

## 📚 文档

- API 文档：`http://localhost:9000/api/docs`
- OpenAPI 规范：`api/openapi/openapi.yaml`

## 🧪 测试

```bash
# 运行所有测试
make test

# 运行测试并生成覆盖率报告
go test -v -coverprofile=coverage.cov ./...
go tool cover -func coverage.cov
```

## 🔧 开发

详细架构和开发指南请参阅 `ARCHITECTURE.md`。

## 📝 许可证

本项目采用 MIT 许可证 - 详情请参阅 [LICENSE](LICENSE) 文件。
