package app

import (
	"time"

	"web_template/internal/app/middleware"
	"web_template/internal/app/router"
	"web_template/internal/bootstrap/logger"
	"web_template/internal/config"

	"github.com/gin-gonic/gin"
)

// NewServer 创建并配置 gin 引擎实例
func NewServer() *gin.Engine {
	// 1. 设置运行模式
	if config.Conf.Mode == gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	// 2. 初始化 gin 引擎
	r := gin.New()

	// 3. 挂载全局中间件
	r.Use(logger.GinLogger(), logger.GinRecovery(true))

	// 如果配置了限流，则应用全局限流中间件
	if config.Conf.RateLimitConfig != nil && config.Conf.RateLimitConfig.Capacity > 0 {
		fillInterval := time.Duration(config.Conf.RateLimitConfig.FillInterval) * time.Second
		capacity := config.Conf.RateLimitConfig.Capacity
		r.Use(middleware.RateLimitMiddleware(fillInterval, capacity))
	}

	// 4. 注册所有路由
	router.Register(r)

	return r
}
