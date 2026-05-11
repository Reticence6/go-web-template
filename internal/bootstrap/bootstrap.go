package bootstrap

import (
	"fmt"

	"web_template/internal/bootstrap/logger"
	"web_template/internal/config"
	"web_template/internal/controller"
	"web_template/internal/repository/mysql"
	"web_template/internal/repository/redis"
	"web_template/pkg/snowflake"

	"go.uber.org/zap"
)

// MustInit 初始化项目所有依赖资源，如果有任何错误直接 panic 终止启动
func MustInit(configFile string) {
	// 1. 加载配置
	if err := config.Init(configFile); err != nil {
		panic(fmt.Errorf("Init config failed, err: %v", err))
	}

	// 2. 初始化日志
	if err := logger.Init(config.Conf.LogConfig, config.Conf.Mode); err != nil {
		panic(fmt.Errorf("Init logger failed, err: %v", err))
	}
	zap.L().Debug("logger init success...")

	// 3. 初始化MySQL连接
	if err := mysql.Init(config.Conf.MySQLConfig); err != nil {
		panic(fmt.Errorf("Init mysql failed, err: %v", err))
	}

	// 4. 初始化Redis连接
	if err := redis.Init(config.Conf.RedisConfig); err != nil {
		panic(fmt.Errorf("Init redis failed, err: %v", err))
	}

	// 5. 初始化分布式ID生成器 (雪花算法)
	if err := snowflake.Init(config.Conf.StartTime, config.Conf.MachineID); err != nil {
		panic(fmt.Errorf("Init snowflake failed, err: %v", err))
	}

	// 6. 初始化 gin 框架内置的校验器使用的翻译器
	if err := controller.InitTrans("zh"); err != nil {
		panic(fmt.Errorf("Init validator trans failed, err: %v", err))
	}
}

// Close 清理释放所有资源
func Close() {
	zap.L().Sync()
	mysql.Close()
	redis.Close()
}
