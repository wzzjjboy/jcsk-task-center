package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"task-center/internal/config"
	"task-center/internal/handler"
	"task-center/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/callbacktasksystemapi.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 创建服务上下文
	ctx := svc.NewServiceContext(c)
	defer ctx.Close()

	// 创建REST服务器
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// 注册路由处理器
	handler.RegisterHandlers(server, ctx)

	// 启动Asynq服务器
	go func() {
		logx.Info("Starting Asynq server...")
		if err := ctx.AsynqServer.Start(); err != nil {
			logx.Errorf("Failed to start Asynq server: %v", err)
		}
	}()

	// 启动后台调度服务
	go func() {
		logx.Info("Starting background scheduler service...")
		if err := ctx.BackgroundService.Start(context.Background()); err != nil {
			logx.Errorf("Failed to start background service: %v", err)
		}
	}()

	// 设置优雅关闭
	go func() {
		fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
		server.Start()
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logx.Info("Shutting down server...")
}
