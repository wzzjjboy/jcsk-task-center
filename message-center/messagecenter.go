package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"message-center/internal/config"
	"message-center/internal/handler"
	"message-center/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/message-center.yaml", "the config file")

// startMessageConsumers 启动消息消费者
func startMessageConsumers(ctx *svc.ServiceContext) error {
	if ctx.ConsumerService == nil {
		log.Println("ConsumerService is not initialized, skipping message consumer startup")
		return nil
	}

	// 获取所有Topic（使用分页查询，获取前100个）
	topics, _, err := ctx.TopicsModel.FindWithPagination(context.Background(), 0, 100)
	if err != nil {
		return fmt.Errorf("failed to get topics: %w", err)
	}

	// 为每个活跃的Topic启动消费者
	for _, topic := range topics {
		if topic.Status == "active" {
			go func(topicName string) {
				if err := ctx.ConsumerService.StartTopicConsumer(context.Background(), topicName); err != nil {
					log.Printf("Failed to start consumer for topic %s: %v", topicName, err)
				}
			}(topic.Name)
			log.Printf("Started consumer for topic: %s", topic.Name)
		}
	}

	return nil
}

// stopMessageConsumers 停止消息消费者
func stopMessageConsumers(ctx *svc.ServiceContext) {
	// 这里可以实现消费者的优雅停止逻辑
	log.Println("Stopping message consumers...")
}

// startCleanupScheduler 启动清理服务定时任务
func startCleanupScheduler(ctx *svc.ServiceContext) error {
	if ctx.CleanupService == nil {
		log.Println("CleanupService is not initialized, skipping cleanup scheduler startup")
		return nil
	}

	if err := ctx.CleanupService.StartScheduledCleanup(context.Background()); err != nil {
		return fmt.Errorf("failed to start cleanup scheduler: %w", err)
	}

	log.Println("Cleanup scheduler started")
	return nil
}

// stopCleanupScheduler 停止清理服务定时任务
func stopCleanupScheduler(ctx *svc.ServiceContext) {
	if ctx.CleanupService == nil {
		return
	}

	if err := ctx.CleanupService.StopScheduledCleanup(); err != nil {
		log.Printf("Failed to stop cleanup scheduler: %v", err)
	} else {
		log.Println("Cleanup scheduler stopped")
	}
}

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// 启动消息消费者
	if err := startMessageConsumers(ctx); err != nil {
		log.Fatalf("Failed to start message consumers: %v", err)
	}

	// 启动清理服务定时任务
	if err := startCleanupScheduler(ctx); err != nil {
		log.Printf("Warning: Failed to start cleanup scheduler: %v", err)
	}

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)

	// 设置优雅关闭
	go func() {
		server.Start()
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	// 停止消息消费者
	stopMessageConsumers(ctx)

	// 停止清理服务
	stopCleanupScheduler(ctx)

	fmt.Println("Server stopped")
}
