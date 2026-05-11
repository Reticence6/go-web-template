package router

import (
	// 千万不要忘了导入把你上一步生成的docs

	"net/http"
	"time"
	"web_template/internal/app/middleware"
	v1 "web_template/internal/app/router/v1"
	"web_template/internal/bootstrap/logger"
	"web_template/internal/config"

	"github.com/gin-gonic/gin"

	_ "web_template/docs" // 千万不要忘了导入把你上一步生成的docs

	files "github.com/swaggo/files"
	gs "github.com/swaggo/gin-swagger"
)

func Setup(mode string) *gin.Engine {
	//gin.SetMode(gin.ReleaseMode) // gin设置为发布模式
	if mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	// 如果配置了限流，则应用限流中间件
	if config.Conf.RateLimitConfig != nil && config.Conf.RateLimitConfig.Capacity > 0 {
		fillInterval := time.Duration(config.Conf.RateLimitConfig.FillInterval) * time.Second
		capacity := config.Conf.RateLimitConfig.Capacity
		r.Use(middleware.RateLimitMiddleware(fillInterval, capacity))
	}

	v1Group := r.Group("/api/v1")
	// 注册各个业务模块的路由
	v1.InitUserRouter(v1Group)

	// 其他不需要版本控制或者全局的路由
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, config.Conf.Version)
	})

	r.GET("/swagger/*any", gs.WrapHandler(files.Handler))

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})

	return r
}
