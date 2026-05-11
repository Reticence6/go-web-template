package v1

import (
	"github.com/gin-gonic/gin"
)

// Register 注册 v1 版本的所有路由
func Register(v1Group *gin.RouterGroup) {
	InitUserRouter(v1Group)
}
