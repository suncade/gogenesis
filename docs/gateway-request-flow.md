# Gateway 请求链路：时序图与文件级调用说明

本文档描述从浏览器/前端发起 HTTP 请求，到 gRPC Handler 调用 Usecase/Repository 的完整流程，以及**每个环节对应的具体文件和函数**。

---

## 一、整体时序图（HTTP → 中间件 → gRPC-Gateway → gRPC → Handler → Usecase → Repository）

```mermaid
sequenceDiagram
    autonumber
    participant Browser as 浏览器/前端
    participant HTTP as http.Server
    participant Recovery as RecoveryMiddleware
    participant CORS as CORSMiddleware
    participant Log as HTTPLoggingMiddleware
    participant RootMux as rootMux (ServeMux)
    participant GW as gRPC-Gateway mux (runtime.ServeMux)
    participant Conn as gRPC Client Conn
    participant GrpcSrv as gRPC Server
    participant Trace as TracingMiddleware
    participant GrpcLog as GRPCLoggingMiddleware
    participant Handler as User/HealthCheck Handler
    participant Usecase as UserUsecase
    participant Repo as UserRepository
    participant DB as PostgreSQL

    Browser->>HTTP: HTTP 请求 (e.g. POST /api/v1/users)
    HTTP->>Recovery: ServeHTTP(w, r)
    Recovery->>CORS: next.ServeHTTP (defer recover)
    CORS->>Log: next.ServeHTTP (OPTIONS 则直接 204 返回)
    Log->>RootMux: 记录开始时间、注入 logger 上下文，next.ServeHTTP
    RootMux->>GW: 匹配到 / 交给 Gateway mux
    GW->>GW: JSON 反序列化 → proto 消息
    GW->>Conn: gRPC 调用 (e.g. UserService.Create)
    Conn->>GrpcSrv: 同进程 TCP 到 gRPC Server
    GrpcSrv->>Trace: UnaryInterceptor: 创建 span
    Trace->>GrpcLog: handler(ctx, req)
    GrpcLog->>Handler: 记录请求、handler(ctx, req)
    Handler->>Handler: 校验 req (validator)
    Handler->>Usecase: h.userUsecase.Create(ctx, in)
    Usecase->>Repo: repository.Create(...)
    Repo->>DB: SQL 执行
    DB-->>Repo: 结果
    Repo-->>Usecase: 返回
    Usecase-->>Handler: 返回
    Handler-->>GrpcLog: proto 响应 (或 error)
    GrpcLog-->>Trace: 记录响应、TDR 日志
    Trace-->>GrpcSrv: span.End()
    GrpcSrv-->>Conn: gRPC 响应
    Conn-->>GW: 响应
    GW->>GW: proto 序列化 → JSON，Write 到 w
    GW-->>RootMux: 写响应完成
    RootMux-->>Log: 返回
    Log-->>CORS: 记录 statusCode、耗时、TDR 日志
    CORS-->>Recovery: 返回
    Recovery-->>HTTP: 返回
    HTTP-->>Browser: HTTP 响应 (JSON)
```

**说明：**

- **实际中间件执行顺序**（从外到内）：`Recovery → CORS → HTTPLogging → RootMux`。即请求先经过 Recovery，再 CORS，再 Logging，再进路由。
- **gRPC 侧**：请求经 `TracingMiddleware` 再经 `GRPCLoggingMiddleware`，然后进入具体 Handler；Handler 内先校验再调 Usecase，Usecase 再调 Repository/DB。
- 若 Handler 或 Usecase 返回 gRPC 错误，gRPC-Gateway 会通过 **ErrorHandler** 将 gRPC status 转成 HTTP 状态码和 JSON body 写回。

---

## 二、HTTP 请求链路（按文件/函数的调用顺序）

下面按「请求进入后实际经过的代码路径」列出**每个步骤所在的文件与函数**，便于对照源码。

### 2.1 请求入口与 HTTP 中间件链

| 顺序 | 文件 | 函数/位置 | 说明 |
|------|------|-----------|------|
| 1 | `internal/interface/gateway/server.go` | `startGatewayServer()` 内 `http.Server{ Handler: SetupMiddleware(rootMux, container) }` | HTTP 服务入口，所有请求交给 `SetupMiddleware` 返回的 Handler |
| 2 | `internal/interface/gateway/middleware.go` | `SetupMiddleware(handler, container)` | 装配中间件链：Recovery → CORS → HTTPLogging → 传入的 handler |
| 3 | `internal/interface/gateway/middleware.go` | `RecoveryMiddleware(next)` | 最外层，`defer recover()`，panic 时返回 500 |
| 4 | `internal/interface/gateway/middleware.go` | `CORSMiddleware(next)` | 设置 CORS 头；若 `r.Method == "OPTIONS"` 则 204 并 return，否则 `next.ServeHTTP` |
| 5 | `internal/interface/gateway/middleware.go` | `HTTPLoggingMiddleware(next, container)` | 记录开始时间、从 `container.Config` 取服务信息、注入 logger 上下文；包装 `responseWriter` 以捕获 statusCode；调用 `next.ServeHTTP`；结束后写 TDR 日志 |

### 2.2 路由与 gRPC-Gateway

| 顺序 | 文件 | 函数/位置 | 说明 |
|------|------|-----------|------|
| 6 | `internal/interface/gateway/server.go` | `startGatewayServer()` 内 `rootMux := http.NewServeMux()` | 根路由：先挂 `/openapi.json`、`/api/docs`（`setupDocsRoutes`），再 `rootMux.Handle("/", mux)` |
| 7 | `internal/interface/gateway/docs.go` 或 `runtime.ServeMux` | 若路径是 `/openapi.json` 或 `/api/docs` 则由 `setupDocsRoutes` 注册的 Handler 处理；否则进入下面的 mux | 文档请求在此返回；业务 API 进入 gRPC-Gateway mux |
| 8 | `internal/interface/gateway/server.go` | `runtime.NewServeMux(runtime.WithErrorHandler(ErrorHandler))` | gRPC-Gateway 的 mux；错误时调用自定义 `ErrorHandler` |
| 9 | `internal/interface/gateway/error_handler.go` | `ErrorHandler(ctx, mux, marshaler, w, r, err)` | 仅当 gRPC 返回错误时被调用：将 gRPC status 转为 HTTP 状态码和 JSON body |
| 10 | （生成代码）`api/proto/user` 等 | `user.RegisterUserServiceHandler(ctx, mux, conn)` 注册的 Handler | 根据 URL 匹配到对应 RPC（如 `POST /api/v1/users` → `UserService.Create`）；将 HTTP 请求体反序列化为 proto，通过 `conn` 发起 gRPC 调用 |

### 2.3 gRPC 服务端与中间件

| 顺序 | 文件 | 函数/位置 | 说明 |
|------|------|-----------|------|
| 11 | `internal/interface/gateway/server.go` | `startGRPCServer()` 内 `grpc.DialContext(...)` 的 conn 与对端 `s.Serve(lis)` | 客户端 conn 连到本机 gRPC Server；请求进入 gRPC Server |
| 12 | `internal/interface/gateway/server.go` | `grpc.NewServer(grpc.ChainUnaryInterceptor(TracingMiddleware(), GRPCLoggingMiddleware(container)))` | 所有 Unary RPC 先经过拦截器链 |
| 13 | `internal/interface/gateway/grpc_middleware.go` | `TracingMiddleware()` | 为请求创建 OpenTelemetry span（如 `GRPC /user.UserService/Create`），`defer span.End()`，然后 `handler(ctx, req)` |
| 14 | `internal/interface/gateway/grpc_middleware.go` | `GRPCLoggingMiddleware(container)` | 记录 ReqMethod/ReqURI/ReqBody（从 container 取配置），调用 `handler(ctx, req)`，再根据 err 和 resp 写 TDR 日志 |

### 2.4 gRPC Handler → Usecase → Repository

| 顺序 | 文件 | 函数/位置 | 说明 |
|------|------|-----------|------|
| 15 | `internal/interface/grpc/user/handler.go` | `handler` 结构体、`SetUserUsecase`/`SetValidator`/`Validate()` | Handler 由 `startGRPCServer` 中注入 `UserUsecase` 和 `validator` |
| 16 | `internal/interface/grpc/user/create.go` | `(h *handler) Create(ctx, req)` | 示例：Create 请求；其他如 GetDetail/Update/Delete/GetAll 在同目录 `get_detail.go`、`update.go`、`delete.go`、`get_all.go` |
| 17 | `internal/interface/grpc/user/create.go` | `h.validator.Struct(in)` | 校验请求参数（`internal/pkg/validator` 的 validator） |
| 18 | `internal/interface/grpc/user/create.go` | `h.userUsecase.Create(ctx, in)` | 调用应用层 Usecase（来自 `container.UserUsecase`） |
| 19 | `internal/application/user/` | `UserUsecase.Create(ctx, in)` | 业务逻辑层，可能再调 Repository、发消息等（具体实现见 application 包） |
| 20 | `internal/infrastructure/database/user_repository.go` | `UserRepository.Create(...)` | 持久化层，执行 SQL（如 PostgreSQL） |

### 2.5 依赖注入与容器（启动时）

| 位置 | 文件 | 说明 |
|------|------|------|
| 入口 | `cmd/server/gateway.go` | `NewGatewayServer()` 的 Run：`container := container.Setup()`，`gateway.StartGatewayService(container)` |
| 容器 | `internal/container/container.go` | `Setup()`：加载配置、建 DB、Asynq、Logger、Otel、Repository、Usecase；返回 `*Container`（含 Config、HealthCheckUsecase、OrderUsecase、UserUsecase） |
| 注入到网关 | `internal/interface/gateway/server.go` | `StartGatewayService(container)`；`startGRPCServer(grpcAddr, container)` 里用 `container.UserUsecase`、`container.HealthCheckUsecase` 创建 Handler；`startGatewayServer(..., container)` 里把 `container` 传给 `SetupMiddleware(rootMux, container)` |

---

## 三、结构图：组件与文件归属

```mermaid
flowchart TB
    subgraph Entry["入口"]
        A["cmd/server/gateway.go
        NewGatewayServer().Run"]
    end

    subgraph Container["依赖容器"]
        B["internal/container/container.go
        Setup() → *Container"]
    end

    subgraph Gateway["网关启动与路由"]
        C[internal/interface/gateway/server.go
        StartGatewayService
        startGRPCServer
        startGatewayServer]
        D[internal/interface/gateway/docs.go
        setupDocsRoutes]
        E[internal/interface/gateway/error_handler.go
        ErrorHandler]
    end

    subgraph HTTPMiddleware["HTTP 中间件"]
        F[internal/interface/gateway/middleware.go
        SetupMiddleware
        CORSMiddleware
        HTTPLoggingMiddleware
        RecoveryMiddleware]
    end

    subgraph GRPCMiddleware["gRPC 中间件"]
        G[internal/interface/gateway/grpc_middleware.go
        TracingMiddleware
        GRPCLoggingMiddleware]
    end

    subgraph Handlers["gRPC Handler"]
        H[internal/interface/grpc/user/handler.go
        create.go / get_detail.go / ...]
        I[internal/interface/grpc/health_check/...]
    end

    subgraph Application["应用层"]
        J[internal/application/user
        UserUsecase]
    end

    subgraph Infrastructure["基础设施"]
        K[internal/infrastructure/database
        UserRepository]
    end

    A --> B
    A --> C
    B --> C
    B --> F
    B --> G
    B --> H
    C --> D
    C --> E
    C --> F
    C --> G
    C --> H
    C --> I
    H --> J
    J --> K
```

---

## 四、简化请求路径一览（单行版）

便于快速对照「请求从哪进、经过哪些层、最后到哪」：

```
浏览器
  → http.Server (server.go 里 startGatewayServer 创建)
  → SetupMiddleware 链 (middleware.go)
      → RecoveryMiddleware
      → CORSMiddleware
      → HTTPLoggingMiddleware
  → rootMux (server.go)
      → /openapi.json, /api/docs → docs.go
      → / → runtime.ServeMux (gRPC-Gateway)
            → ErrorHandler (error_handler.go) [仅错误时]
            → 生成代码 RegisterUserServiceHandler → conn.Call
  → gRPC Client Conn → 本机 gRPC Server (server.go startGRPCServer)
  → ChainUnaryInterceptor (grpc_middleware.go)
      → TracingMiddleware
      → GRPCLoggingMiddleware
  → UserService Handler (internal/interface/grpc/user/*.go)
      → validator.Struct
      → userUsecase.Create (application/user)
            → userRepository.Create (infrastructure/database)
  → 原路返回：Handler → 中间件 → Conn → Gateway → 中间件 → 浏览器
```

以上即从浏览器发起的 HTTP 请求的完整时序、以及每个环节对应的文件和函数说明。
