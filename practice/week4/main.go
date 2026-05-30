package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"practice/week4/config"
	"practice/week4/database"
	"practice/week4/handler"
	"practice/week4/response"
)

// Week4: Gin 框架基础使用示例
// 目标：了解 Gin 的核心优势：高性能路由、中间件、路由分组、JSON 绑定与校验。
func main() {
	// 1. 加载配置
	cfg := config.Load()

	// 2. 初始化数据库连接（应用启动时只创建一次）
	db, err := database.NewPostgresDatabase(cfg)
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	// gin.Default() = Logger + Recovery 两个常用中间件
	r := gin.Default()

	// 3. 跨域中间件（演示第三方中间件使用方式）
	r.Use(cors.Default())

	// 4. 自定义简单中间件：记录请求耗时
	r.Use(requestTimingMiddleware())

	// 5. 路由分组：按版本组织 API
	api := r.Group("/api/v1")
	{
		api.GET("/ping", pingHandler)
		api.GET("/users/by-id/:id", getUserHandler)                 // 路径参数
		api.GET("/search", searchHandler)                           // 查询参数
		api.POST("/users", createUserHandler)                       // JSON 绑定 + 校验
		api.GET("/health", healthHandler)                           // 健康检查
		api.GET("/users/by-name/:name", handler.GetUserHandler(db)) // 注入数据库连接
	}

	// 6. 启动服务（使用 gin 内置的 Run 即可，简单易用）
	if err := r.Run(":9100"); err != nil {
		panic(err)
	}
}

// requestTimingMiddleware 统计每个请求的耗时
func requestTimingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		// 继续执行后续中间件和最终的 handler
		c.Next()
		latency := time.Since(start)
		// 简单演示：把耗时放到响应头中
		c.Writer.Header().Set("X-Response-Time", latency.String())
	}
}

// pingHandler: 最小示例，用于验证服务是否正常
func pingHandler(c *gin.Context) {
	response.Success(c, gin.H{"message": "pong"})
}

// getUserHandler: 演示从路径中获取参数（/users/:id）
func getUserHandler(c *gin.Context) {
	id := c.Param("id")
	// 这里不访问真实数据库，用假数据演示
	response.Success(c, gin.H{
		"id":    id,
		"name":  "User" + id,
		"email": "user" + id + "@example.com",
	})
}

// searchHandler: 演示获取查询参数（/search?q=xxx&page=1）
func searchHandler(c *gin.Context) {
	q := c.Query("q")                   // 若不存在返回空字符串
	page := c.DefaultQuery("page", "1") // 不传时使用默认值

	response.Success(c, gin.H{
		"query": q,
		"page":  page,
	})
}

// createUserHandler: 演示 JSON 绑定与校验
// 使用 binding 标签，让 Gin 自动校验必填字段和格式
func createUserHandler(c *gin.Context) {
	type CreateUserInput struct {
		Name  string `json:"name" binding:"required"`
		Email string `json:"email" binding:"required,email"`
	}

	var in CreateUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// 正常业务逻辑（这里只是回显输入）
	response.Created(c, gin.H{
		"id":    1,
		"name":  in.Name,
		"email": in.Email,
	})
}

// healthHandler: 简单健康检查
func healthHandler(c *gin.Context) {
	response.Success(c, gin.H{"status": "ok"})
}
