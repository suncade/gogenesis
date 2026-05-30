# 第 4 周实践练习

## 练习内容
练习如何使用 Gin 框架进行 Web 开发，包括：

1. **Gin 基础**
   - 路由定义（GET、POST 等）
   - 路径参数和查询参数
   - JSON 绑定与校验

2. **中间件**
   - Logger（日志中间件）
   - Recovery（异常恢复中间件）
   - CORS（跨域中间件）
   - 自定义中间件（请求耗时统计）

3. **路由分组**
   - 按版本组织 API
   - 路由前缀

4. **统一响应格式**
   - 统一的 JSON 响应结构
   - 成功/失败响应封装
   - 分页数据响应

## 运行方式

### 1. 进入目录
```bash
cd practice/week4
```

### 2. 配置环境变量
在项目根目录（`gogenesis/`）下创建 `.env` 文件：
```env
# 数据库配置
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USERNAME=your_username
DB_PASSWORD=your_password
DB_NAME=gogenesis
DB_SSL_MODE=disable
DB_ENABLE_DEBUG=true
DB_MAX_IDLE_CONN=10
DB_MAX_OPEN_CONN=100
DB_MAX_CONN_LIFETIME=3600
```

### 3. 下载依赖
```bash
go mod download
go mod tidy
```

### 4. 运行程序
```bash
go run main.go
```

服务将在 `:9100` 端口启动。

## API 接口

### 1. Ping 测试
```bash
curl http://localhost:9100/api/v1/ping
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "message": "pong"
  }
}
```

### 2. 路径参数示例
```bash
curl http://localhost:9100/api/v1/users/by-id/123
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "123",
    "name": "User123",
    "email": "user123@example.com"
  }
}
```

### 3. 查询参数示例
```bash
curl "http://localhost:9100/api/v1/search?q=golang&page=2"
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "query": "golang",
    "page": "2"
  }
}
```

### 4. JSON 绑定与校验
```bash
curl -X POST http://localhost:9100/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "张三", "email": "zhangsan@example.com"}'
```

响应：
```json
{
  "code": 0,
  "message": "created",
  "data": {
    "id": 1,
    "name": "张三",
    "email": "zhangsan@example.com"
  }
}
```

### 5. 数据库查询示例
```bash
curl http://localhost:9100/api/v1/users/by-name/admin
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "uuid": "550e8400-e29b-41d4-a716-446655440000",
    "name": "admin",
    "email": "admin@test.com",
    "created_at": "2026-01-18 10:00:00"
  }
}
```

### 6. 健康检查
```bash
curl http://localhost:9100/api/v1/health
```

响应：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "ok"
  }
}
```

## 代码结构

```
practice/week4/
├── main.go                 # 主程序入口
├── config/
│   └── config.go           # 配置加载
├── database/
│   └── postgres.go         # 数据库连接
├── entity/
│   └── user.go             # User 实体定义
├── handler/
│   └── gin_handler.go      # Gin handler（数据库查询示例）
├── response/
│   └── response.go         # 统一响应格式
├── go.mod
└── go.sum
```

## 学习要点

### 1. Gin 路由

```go
// 基本路由
r.GET("/ping", pingHandler)
r.POST("/users", createUserHandler)

// 路由分组
api := r.Group("/api/v1")
{
    api.GET("/users", listUsers)
    api.POST("/users", createUser)
}

// 路径参数
api.GET("/users/:id", getUser)        // c.Param("id")
api.GET("/users/:name/profile", ...)  // c.Param("name")
```

### 2. 参数获取

```go
// 路径参数
id := c.Param("id")

// 查询参数
q := c.Query("q")                    // 不存在返回空字符串
page := c.DefaultQuery("page", "1")  // 不存在返回默认值

// JSON 绑定
var input CreateUserInput
if err := c.ShouldBindJSON(&input); err != nil {
    // 处理错误
}
```

### 3. 中间件

```go
// 内置中间件
r := gin.Default()  // 包含 Logger + Recovery

// 第三方中间件
r.Use(cors.Default())

// 自定义中间件
func requestTimingMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()  // 继续执行后续处理
        latency := time.Since(start)
        c.Writer.Header().Set("X-Response-Time", latency.String())
    }
}
r.Use(requestTimingMiddleware())
```

### 4. 统一响应格式

```go
// 成功响应
response.Success(c, gin.H{"id": 1, "name": "张三"})

// 创建成功
response.Created(c, user)

// 失败响应
response.Fail(c, 400, "参数错误")

// 未找到
response.NotFound(c, "用户不存在")

// 分页响应
response.SuccessWithPage(c, users, total, page, pageSize)
```

### 5. 依赖注入（闭包工厂模式）

```go
// 通过闭包注入数据库连接
func GetUserHandler(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var user entity.User
        db.Where("name = ?", c.Param("name")).First(&user)
        response.Success(c, user)
    }
}

// 使用
api.GET("/users/:name", GetUserHandler(db))
```

### 6. JSON 绑定校验标签

```go
type CreateUserInput struct {
    Name     string `json:"name" binding:"required"`              // 必填
    Email    string `json:"email" binding:"required,email"`       // 必填 + 邮箱格式
    Age      int    `json:"age" binding:"gte=0,lte=150"`          // 范围校验
    Password string `json:"password" binding:"required,min=6"`    // 最小长度
}
```

## Gin 运行原理

### 启动流程

```
main()
  ├── config.Load()                    // 加载配置
  ├── database.NewPostgresDatabase()   // 初始化数据库连接
  ├── gin.Default()                    // 创建 Engine（含 Logger + Recovery）
  ├── r.Use(cors.Default())            // 注册 CORS 中间件
  ├── r.Use(requestTimingMiddleware()) // 注册自定义中间件
  ├── r.Group("/api/v1")               // 创建路由组
  │   ├── api.GET("/ping", ...)        // 注册路由
  │   └── ...
  └── r.Run(":9100")                   // 启动 HTTP 服务器
```

### 请求处理流程

```
HTTP Request
    │
    ▼
┌─────────────────────────────────────────┐
│           Gin Engine (HTTP Server)       │
│              Listening on :9100          │
└─────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────┐
│         路由匹配 (Radix Tree)            │
│    匹配路由: /api/v1/users/:name         │
│    找到 handler 链: 5 handlers           │
└─────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────┐
│         Middleware Chain (中间件链)      │
├─────────────────────────────────────────┤
│  1. gin.Logger()       → 记录请求开始   │
│  2. gin.Recovery()     → 设置 panic 恢复│
│  3. cors.Default()     → 处理 CORS 头   │
│  4. requestTimingMiddleware()           │
│                        → 记录开始时间    │
└─────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────┐
│              Handler 执行                │
│  1. c.Param("name") → 获取路径参数      │
│  2. db.Where(...).First(&user)          │
│  3. response.Success(c, user)           │
└─────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────┐
│         Middleware Chain (后置处理)      │
│  4. requestTimingMiddleware()           │
│     → 计算耗时，设置响应头              │
│  1. gin.Logger()       → 输出请求日志   │
└─────────────────────────────────────────┘
    │
    ▼
HTTP Response
```

## 注意事项

1. **数据库连接**：在应用启动时创建一次，所有请求复用，不要在每个 handler 中创建新连接
2. **中间件顺序**：中间件按注册顺序执行，请求时正序，响应时逆序
3. **统一响应格式**：使用统一的响应结构，方便前端处理
4. **错误处理**：使用 `ShouldBindJSON` 等方法时，需要检查错误并返回适当的响应
5. **生产模式**：生产环境应设置 `gin.SetMode(gin.ReleaseMode)` 减少日志输出