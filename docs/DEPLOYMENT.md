# Gogenesis 部署指南

## 启动方式说明

### 开发模式 vs 正式启动

| 方式 | 命令 | 特点 | 适用场景 |
|------|------|------|---------|
| **开发模式** | `make dev-*` | 热重载，自动重启 | 本地开发 |
| **正式启动** | `make run-*` 或编译后运行 | 手动重启 | 生产环境 |

### 开发模式（热重载）

**安装 air（如果还没有）**：
```bash
go install github.com/air-verse/air@latest
```

**启动服务器**：
```bash
make dev-gateway  # Gateway 服务器（HTTP + gRPC）
make dev-grpc     # gRPC 服务器
make dev-worker   # Worker 服务器
```

**特点**：
- ✅ 自动检测代码变化
- ✅ 自动重新编译和重启
- ❌ 不适合生产环境（性能开销）
- ❌ 需要 air 工具支持

### 正式启动（生产环境）

#### 方式1: 直接运行（适合快速测试）

```bash
make run-gateway  # 启动 Gateway 服务器
make run-grpc     # 启动 gRPC 服务器
make run-worker   # 启动 Worker 服务器
```

#### 方式2: 编译后运行（推荐生产环境）

```bash
# 1. 编译二进制文件
make build
# 或
go build -o bin/gogenesis main.go

# 2. 运行编译后的二进制文件
./bin/gogenesis server gateway  # Gateway 服务器
./bin/gogenesis server grpc     # gRPC 服务器
./bin/gogenesis server worker   # Worker 服务器
```

**特点**：
- ✅ 性能最优
- ✅ 不需要额外工具
- ✅ 适合生产环境
- ❌ 代码修改需要重新编译

## 生产环境部署

### 使用 systemd（Linux）

创建 systemd 服务文件 `/etc/systemd/system/gogenesis-gateway.service`：

```ini
[Unit]
Description=Gogenesis Gateway Server
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/gogenesis
ExecStart=/opt/gogenesis/bin/gogenesis server gateway
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

启动服务：
```bash
sudo systemctl daemon-reload
sudo systemctl enable gogenesis-gateway
sudo systemctl start gogenesis-gateway
sudo systemctl status gogenesis-gateway
```

### 使用 Docker

创建 `Dockerfile`：

```dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o bin/gogenesis main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/gogenesis .
COPY --from=builder /app/.env.example .env

CMD ["./gogenesis", "server", "gateway"]
```

构建和运行：
```bash
docker build -t gogenesis .
docker run -d -p 8080:8080 -p 9090:9090 --env-file .env gogenesis
```

### 使用 Supervisor

创建 supervisor 配置 `/etc/supervisor/conf.d/gogenesis-gateway.conf`：

```ini
[program:gogenesis-gateway]
command=/opt/gogenesis/bin/gogenesis server gateway
directory=/opt/gogenesis
user=www-data
autostart=true
autorestart=true
redirect_stderr=true
stdout_logfile=/var/log/gogenesis-gateway.log
```

启动服务：
```bash
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start gogenesis-gateway
```

## 默认管理员账号

首次执行数据库迁移（`go run main.go migrate up`）后，会自动插入一个具备 **admin** 权限的默认用户，用于首次登录和调试：

| 字段     | 值              |
|----------|-----------------|
| 用户名   | `admin`         |
| 姓名     | `admin`         |
| 邮箱     | `admin@test.com` |
| 初始密码 | `Admin@123`     |

**安全提醒**：首次登录后请务必在系统中修改该账号密码；生产环境部署后建议立即修改或禁用该账号。

## 启动前检查清单

- [ ] `.env` 文件已配置并检查
- [ ] 数据库已启动并可连接
- [ ] Redis 已启动（Worker 服务器需要）
- [ ] Proto 代码已生成（`make proto-gen-all`）
- [ ] 数据库迁移已执行（`go run main.go migrate up`）
- [ ] 端口未被占用（HTTP: 8080, gRPC: 9090）
- [ ] 日志目录有写权限
- [ ] 环境变量中的路径配置正确

## 健康检查

### Gateway 健康检查

```bash
curl http://localhost:8080/health
```

### gRPC 健康检查

使用 grpcurl 或 grpc 客户端：

```bash
grpcurl -plaintext localhost:9090 list
```

## 监控建议

### 日志监控

- 使用日志聚合工具（ELK Stack、Loki、Grafana）
- 配置日志轮转（logrotate）
- 结构化日志输出便于分析

### 指标监控（可选）

可以添加简单的 Prometheus metrics：

```go
// 示例：在 Gateway 中间件中添加请求计数
requestCounter := prometheus.NewCounterVec(...)
responseTime := prometheus.NewHistogramVec(...)
```

### 性能监控

- CPU 和内存使用率
- 数据库连接池状态
- Redis 连接状态
- 请求响应时间
- 错误率

## 故障排查

### 常见问题

1. **日志出现 `traces export: Post "http:///v1/traces": http: no Host in request URL`**
   - **原因**：配置了链路追踪（OpenTelemetry/Jaeger）但 `JAEGER_ENDPOINT` 为空或格式错误，导出 URL 变成 `http:///v1/traces`（缺少 host）。
   - **处理**：若不使用 Jaeger，请将 `.env` 中的 `JAEGER_ENDPOINT` 留空或删除，程序会跳过 tracer 初始化，不再尝试导出。若使用 Jaeger，请配置为**完整 URL**，例如：`JAEGER_ENDPOINT=http://localhost:4318`（按实际采集器地址填写）。

2. **端口被占用**
   ```bash
   # 检查端口占用
   lsof -i :8080
   netstat -tulpn | grep :8080
   ```

2. **数据库连接失败**
   - 检查 `.env` 中的数据库配置
   - 确认数据库服务已启动
   - 检查网络连接和防火墙

3. **Redis 连接失败**
   - 检查 `.env` 中的 Redis 配置
   - 确认 Redis 服务已启动
   - Worker 服务器必须连接 Redis

4. **Proto 代码未生成**
   ```bash
   make proto-gen-all  # 重新生成代码
   ```

5. **迁移失败**
   ```bash
   go run main.go migrate status  # 查看迁移状态
   ```

## 性能优化建议

1. **编译优化**：使用 `-ldflags` 减小二进制文件大小
2. **连接池**：合理配置数据库和 Redis 连接池大小
3. **并发控制**：调整 Worker 服务器的并发数
4. **资源限制**：设置适当的 CPU 和内存限制
5. **缓存策略**：合理使用 Redis 缓存

## 安全建议

1. **环境变量**：不要将 `.env` 文件提交到版本控制
2. **TLS/SSL**：生产环境使用 HTTPS 和 gRPC over TLS
3. **防火墙**：限制端口访问
4. **认证授权**：实现适当的认证和授权机制
5. **敏感信息**：使用密钥管理服务（Vault、AWS Secrets Manager等）
