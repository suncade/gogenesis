# Go 语言学习与实践

## 总体目标
掌握Go 语言的基础语法、gRPC 开发、数据库操作以及 常用组件集成，通过实战项目巩固所学知识。

- Go 语言基础语法
- gRPC 和 Gateway 集成
- 数据库操作（GORM）
- 常用组件集成（可选）
- 实践项目

---

## 第 1 周：Go 语言基础

### 学习目标
学会 Go 的基本语法，能看懂简单的 Go 代码，会写小程序。

### 学习内容
- 变量、常量、数据类型
- 条件判断、循环、函数
- 指针、结构体、接口
- 错误处理
- goroutine 和 channel（并发基础）
- go mod 依赖管理

### 学习资源
- Go 语言官方之旅（中文）：https://tour.go-zh.org/
- Go by Example（中文）：https://gobyexample-cn.github.io/

### 实践练习
代码位置：`practice/week1/`

练习内容：
1. 基本语法练习（变量、函数、结构体、指针、数组切片）
2. 简单的命令行工具（todo list）
3. goroutine 和 channel（并发编程）
4. HTTP 服务器（简单的接口）

---

## 第 2 周：gRPC 与 Gateway

### 学习目标
学会用 proto 定义接口，生成代码，实现 gRPC 服务，通过 Gateway 暴露 HTTP 接口。

### 学习内容
- Proto 语法（message、service、enum）
- 代码生成（protoc、protoc-gen-go）
- gRPC 服务实现
- gRPC Gateway 配置
- OpenAPI 文档生成

### 学习资源
- Protocol Buffers 指南：https://protobuf.com.cn/reference/go/go-generated/
- gRPC-Gateway 文档：https://grpc-ecosystem.github.io/grpc-gateway/

### 实践练习
代码位置：`practice/week2/`

练习内容：
1. 定义简单的 proto 文件
2. 实现 gRPC 服务
3. 配置 Gateway
4. 生成 OpenAPI 文档

---

## 第 3 周：数据库操作

### 学习目标
学会用 GORM 操作数据库，能定义模型、实现 CRUD、处理事务。

### 学习内容
- GORM 模型定义
- CRUD 操作
- 事务处理
- 数据库迁移
- Repository 模式

### 学习资源
- GORM 官方文档：https://gorm.io/docs/
- GORM 中文文档：https://gorm.io/zh_CN/docs/

### 实践练习
代码位置：`practice/week3/`

练习内容：
1. 定义 User 模型
2. 实现 CRUD 操作
3. 事务处理
4. 数据库迁移

运行方式：
```bash
cd practice/week3
go run main.go
```

---

## 第 4 周：Web 框架（可选）

### 学习目标
了解 Gin 框架，会用常用中间件，实现统一响应格式。

### 学习内容
- Gin 基础（路由、路径参数、查询参数）
- 中间件（Logger、Recovery、CORS、自定义中间件）
- 路由分组
- JSON 绑定与校验
- 统一响应格式
- 依赖注入（闭包工厂模式）

### 学习资源
- Gin 官方文档：https://gin-gonic.com/docs/
- Gin 中文文档：https://gin-gonic.com/zh-cn/docs/

### 实践练习
代码位置：`practice/week4/`

练习内容：
1. 路由定义和路由分组
2. 路径参数和查询参数获取
3. JSON 绑定与校验
4. 中间件使用（内置、第三方、自定义）
5. 统一响应格式封装
6. 数据库连接注入

运行方式：
```bash
cd practice/week4
go run main.go
```

---

## 第 5 周：高级特性（可选）

### 学习目标
了解配置管理、日志、监控等生产环境技能。

### 学习内容
- Viper 配置管理
- Zap 日志
- Prometheus 监控
- 健康检查

### 学习资源
- Viper 文档：https://github.com/spf13/viper
- Zap 文档：https://github.com/uber-go/zap

### 学习方式

**实践练习**：
在实践 Gogenesis 项目中增加相关学习内容，相关笔记已整理在 `practice/学习笔记.md` 的「Gogenesis 实战」章节中。

---

## 实践项目：Gogenesis

最终实践项目，基于前面的学习内容逐步完成的一个完整项目。

### 项目简介
Gogenesis 是一个基于 Clean Architecture 的 Go 微服务样板项目。

### 技术栈
- Protocol Buffers：接口定义
- gRPC：服务间通信
- gRPC Gateway：HTTP/gRPC 转换
- OpenAPI 3.0：API 文档
- GORM：ORM 框架
- PostgreSQL：数据库
- Redis：缓存
- Asynq：任务队列

### 项目地址
GitHub: https://github.com/suncade/gogenesis

---
