package router

import (
	"net/http"
	v1 "web_template/internal/app/router/api/v1"
	"web_template/internal/config"
	"web_template/internal/repository/mysql"
	"web_template/internal/repository/redis"
	"web_template/pkg/response"

	"github.com/gin-gonic/gin"

	_ "web_template/docs" // 千万不要忘了导入把你上一步生成的docs

	files "github.com/swaggo/files"
	gs "github.com/swaggo/gin-swagger"
)

// Register 注册所有路由
func Register(r *gin.Engine) {
	// api/v1 业务路由分组
	v1Group := r.Group("/api/v1")
	v1.Register(v1Group)

	// 其他不需要版本控制的全局路由
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, config.Conf.Version)
	})

	// 健康检查
	r.GET("/healthz", func(c *gin.Context) {
		if err := mysql.CheckHealth(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "component": "mysql", "err": err.Error()})
			return
		}
		if err := redis.CheckHealth(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "component": "redis", "err": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Swagger 接口文档
	r.GET("/swagger/*any", gs.WrapHandler(files.Handler))

	// 404 处理
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, response.CodeNotFound)
	})
}
