package v1

import (
	"web_template/internal/app/middleware"
	"web_template/internal/controller"

	"github.com/gin-gonic/gin"
)

// InitUserRouter 注册用户相关的路由
func InitUserRouter(v1 *gin.RouterGroup) {
	// 用户注册与登录
	v1.POST("/signup", controller.SignUpHandler)
	v1.POST("/login", controller.LoginHandler)

	// 需要认证的路由可以放在一个组里
	authGroup := v1.Group("/user")
	authGroup.Use(middleware.JWTAuthMiddleware())
	{
		// 测试接口
		authGroup.GET("/ping", func(c *gin.Context) {
			c.String(200, "pong")
		})
	}
}
