# 第 2 周实践练习

## 练习内容
练习演示了如何使用 Protocol Buffers 定义接口，生成代码，实现 gRPC 服务，并通过 Gateway 暴露 HTTP 接口。

### 包含内容
1. **Proto 文件定义**（`proto/user.proto`）
   - 定义 User 消息结构
   - 定义 UserService 服务
   - 配置 HTTP/Gateway 映射

2. **gRPC 服务实现**（`main.go`）
   - 实现 UserService 接口
   - 创建和获取用户的方法
   - 启动 gRPC 服务器

3. **gRPC Gateway 配置**
   - 将 HTTP 请求转换为 gRPC 请求
   - 暴露 REST API 接口

## 运行方式

### 1. 进入目录
```bash
cd practice/week2
```

### 2. 生成 proto 代码
```bash
make proto-gen-all
```
这会生成以下文件：
- `proto/user.pb.go` - Proto 消息的 Go 代码
- `proto/user_grpc.pb.go` - gRPC 服务的 Go 代码
- `proto/user.pb.gw.go` - Gateway 的 Go 代码

### 3. 运行程序
```bash
go mod tidy
go run main.go
```

### 4. 测试服务

#### 使用 curl 测试 HTTP 接口

**创建用户：**
```bash
curl -X POST http://localhost:8080/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"王五","email":"wangwu@example.com"}'
```

**获取用户：**
```bash
curl http://localhost:8080/v1/users/1
```

#### 使用 grpcurl 测试 gRPC 接口（需要安装 grpcurl grpcurl --version brew install grpcurl or go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest）

**列出所有服务：**
```bash
grpcurl -plaintext localhost:9090 list
```

**列出 UserService 的方法：**
```bash
grpcurl -plaintext localhost:9090 list UserService
```

**获取用户：**
```bash
grpcurl -plaintext -d '{"id":1}' localhost:9090 UserService/GetUser
```

### 5. 停止服务器
按 `Ctrl + C` 停止服务器

## 代码说明

### Proto 文件（`proto/user.proto`）

**消息定义：**
- `User` - 用户信息（ID、姓名、邮箱）
- `CreateUserRequest` - 创建用户的请求
- `GetUserRequest` - 获取用户的请求

**服务定义：**
- `CreateUser` - 创建新用户，映射到 POST /v1/users
- `GetUser` - 获取用户信息，映射到 GET /v1/users/{id}

### 主程序（`main.go`）

**userService 结构体：**
- 实现了 `UserServiceServer` 接口
- 使用 map 模拟数据库存储用户
- 包含 `CreateUser` 和 `GetUser` 方法

**CreateUser 方法：**
- 接收创建用户的请求
- 分配新的 ID
- 存储用户并返回

**GetUser 方法：**
- 根据 ID 查找用户
- 找到则返回，未找到则返回错误

**服务器启动：**
- gRPC 服务器监听 9090 端口
- Gateway 服务器监听 8080 端口
- Gateway 将 HTTP 请求转发到 gRPC 服务器

## 学习要点

### 1. Proto 语法
- `syntax = "proto3"` - 指定 proto 版本
- `message` - 定义消息结构
- `service` - 定义服务接口
- `rpc` - 定义 RPC 方法

### 2. HTTP 注解
```protobuf
option (google.api.http) = {
  post: "/v1/users"    // HTTP 方法和路径
  body: "*"             // 请求体
};
```

### 3. gRPC 服务实现
```go
type userService struct {
  pb.UnimplementedUserServiceServer
  users map[int32]*pb.User
}

func (s *userService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
  // 实现逻辑
}
```

### 4. Gateway 配置
```go
mux := runtime.NewServeMux()
pb.RegisterUserServiceHandlerFromEndpoint(ctx, mux, "localhost:9090", opts)
```

### 5. 服务器启动
- gRPC 服务器：`grpc.NewServer()`
- Gateway 服务器：`http.Server{Addr: ":8080", Handler: mux}`

## 工作流程

```
HTTP 请求
    ↓
Gateway (localhost:8080)
    ↓
转换为 gRPC 请求
    ↓
gRPC 服务器 (localhost:9090)
    ↓
调用服务方法
    ↓
返回响应
```

## 注意事项

1. **依赖安装**：确保已安装 protoc 和相关插件
2. **端口占用**：确保 8080 和 9090 端口未被占用
3. **代码生成**：修改 proto 文件后必须重新生成代码
4. **开发环境**：当前配置使用 insecure 凭据，仅适合开发环境