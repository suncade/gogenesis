package handler

import (
	"practice/week4/entity"
	"practice/week4/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetUserHandler 返回一个 Gin handler，通过闭包注入数据库连接
// 这是 Gin 框架中推荐的依赖注入方式
func GetUserHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Gin 路径参数绑定
		userName := c.Param("name")

		// 2. 查询数据库
		var user entity.User
		if err := db.Where("name = ?", userName).First(&user).Error; err != nil {
			response.NotFound(c, "user not found")
			return
		}

		// 3. Gin 响应（使用统一响应格式）
		response.Success(c, gin.H{
			"uuid":       user.UUID,
			"name":       user.Name,
			"email":      user.Email,
			"created_at": user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
}
