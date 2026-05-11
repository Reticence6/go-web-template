package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"web_template/internal/app/router"
	"web_template/internal/bootstrap"
	"web_template/internal/config"

	"go.uber.org/zap"
)

// Go Web开发较通用的脚手架模版

// @title web_template项目接口文档
// @version 1.0
// @description Go web开发进阶项目实战脚手架

// @contact.name wjk
// @contact.url wjk

// @host 127.0.0.1:8080
// @BasePath /api/v1
func main() {
	var filepath string
	flag.StringVar(&filepath, "config", "./configs/config.yaml", "配置文件路径")
	flag.Parse()

	// 1. 统一初始化所有的依赖资源 (配置、日志、数据库、Redis等)
	bootstrap.MustInit(filepath)
	defer bootstrap.Close() // 程序退出时清理资源

	// 2. 注册路由
	r := router.Setup(config.Conf.Mode)

	// 3. 启动服务（优雅关机）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Conf.Port),
		Handler: r,
	}

	go func() {
		// 开启一个goroutine启动服务
		zap.L().Debug(fmt.Sprintf("Listening and serving HTTP on %s", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 等待中断信号来优雅地关闭服务器，为关闭服务器操作设置一个5秒的超时
	quit := make(chan os.Signal, 1) // 创建一个接收信号的通道
	// kill 默认会发送 syscall.SIGTERM 信号
	// kill -2 发送 syscall.SIGINT 信号，我们常用的Ctrl+C就是触发系统SIGINT信号
	// kill -9 发送 syscall.SIGKILL 信号，但是不能被捕获，所以不需要添加它
	// signal.Notify把收到的 syscall.SIGINT或syscall.SIGTERM 信号转发给quit
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 此处不会阻塞
	<-quit                                               // 阻塞在此，当接收到上述两种信号时才会往下执行
	zap.L().Info("Shutdown Server ...")

	// 创建一个5秒超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 5秒内优雅关闭服务（将未处理完的请求处理完再关闭服务），超过5秒就超时退出
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Fatal("Server Shutdown", zap.Error(err))
	}

	zap.L().Info("Server exiting")
}
