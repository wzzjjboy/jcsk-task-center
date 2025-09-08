package svc

import (
	"database/sql"
	"fmt"
	"log"

	"message-center/driver"
	"message-center/internal/cleanup"
	"message-center/internal/config"
	"message-center/internal/middleware"
	"message-center/internal/model"
	"message-center/internal/monitor"
	"message-center/internal/service"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config              config.Config
	AuthMiddleware      rest.Middleware
	AdminAuthMiddleware rest.Middleware
	RateLimitMiddleware rest.Middleware

	// 数据库模型
	TopicsModel               model.TopicsModel
	ConsumersModel            model.ConsumersModel
	MessagesModel             model.MessagesModel
	MessageLogsModel          model.MessageLogsModel
	MessageProcessStatusModel model.MessageProcessStatusModel
	DelayTasksModel           model.DelayTasksModel
	CleanupConfigsModel       model.CleanupConfigsModel
	CleanupStatsModel         model.CleanupStatsModel

	// 队列驱动工厂
	DriverFactory driver.QueueDriverFactory

	// 业务服务
	ProducerService       service.ProducerService
	TopicService          service.TopicService
	MonitorService        service.MonitorService
	CleanupService        service.CleanupService
	CleanupMonitorService service.CleanupMonitorService
	RetryCallbackService  service.RetryCallbackService
	DelayTaskService      service.DelayTaskService
	ConsumerService       service.ConsumerService
	RetryStrategyService  service.RetryStrategyService
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化数据库连接
	conn := sqlx.NewMysql(c.DataSource)

	// 获取底层的*sql.DB用于清理服务
	db, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		panic(fmt.Sprintf("failed to open database: %v", err))
	}

	// 初始化缓存
	cacheConf := cache.CacheConf(c.CacheConf)

	// 初始化数据库模型
	topicsModel := model.NewTopicsModel(conn, cacheConf)
	consumersModel := model.NewConsumersModel(conn, cacheConf)
	messagesModel := model.NewMessagesModel(conn, cacheConf)
	messageLogsModel := model.NewMessageLogsModel(conn, cacheConf)
	messageProcessStatusModel := model.NewMessageProcessStatusModel(conn, cacheConf)
	delayTasksModel := model.NewDelayTasksModel(conn, cacheConf)
	cleanupConfigsModel := model.NewCleanupConfigsModel(conn, cacheConf)
	cleanupStatsModel := model.NewCleanupStatsModel(conn, cacheConf)

	// 初始化队列驱动工厂
	driverFactory := driver.NewQueueDriverFactory()

	// 注册队列驱动
	if err := registerQueueDrivers(driverFactory, c.QueueDrivers); err != nil {
		log.Fatalf("Failed to register queue drivers: %v", err)
	}

	// 初始化业务服务
	producerService := service.NewProducerService(topicsModel, messagesModel, driverFactory)
	topicService := service.NewTopicService(topicsModel, consumersModel, driverFactory)

	// 创建模拟的延时任务客户端或真实的HTTP客户端
	var delayTaskClient service.DelayTaskClient
	if c.DelayTasks.Provider == "http" {
		delayTaskClient = service.NewHTTPDelayTaskClient(
			c.DelayTasks.HTTP.BaseURL,
			c.DelayTasks.HTTP.APIKey,
		)
	} else {
		// 默认使用Mock客户端
		delayTaskClient = service.NewMockDelayTaskClient()
	}

	// 初始化延时任务服务
	delayTaskService := service.NewDelayTaskService(
		delayTasksModel, topicsModel, consumersModel, messagesModel,
		delayTaskClient, "http://localhost:8888/api/v1/retry/callback")

	// 初始化重试策略服务
	retryStrategyService := service.NewRetryStrategyService(
		c.Retry, topicsModel, delayTaskService)

	// 初始化监控和告警组件
	metricsCollector := monitor.NewMetricsCollector()
	alertManager := monitor.NewAlertManager()

	// 初始化业务指标收集器
	businessMetricsCollector := monitor.NewBusinessMetricsCollector(
		topicsModel, consumersModel, messagesModel,
		messageProcessStatusModel, messageLogsModel, delayTasksModel,
	)

	// 初始化消费者服务
	consumerService := service.NewMessageConsumerServiceWithMonitoring(
		topicsModel, consumersModel, messagesModel,
		messageProcessStatusModel, messageLogsModel, driverFactory,
		metricsCollector, alertManager)

	// 初始化重试回调服务
	retryCallbackService := service.NewRetryCallbackService(
		delayTaskService, consumerService, messageProcessStatusModel,
		messageLogsModel, consumersModel, messagesModel, topicsModel)

	// 初始化监控服务
	monitorService := service.NewMonitorServiceWithBusiness(metricsCollector, businessMetricsCollector)

	// 初始化底层清理服务
	cleanupCoreService := cleanup.NewCleanupService(db)

	// 初始化告警服务
	alertService := service.NewAlertService(alertManager)

	// 初始化清理服务
	cleanupService := service.NewCleanupService(cleanupCoreService, alertService, monitorService)

	// 初始化清理监控服务
	cleanupMonitorService := service.NewCleanupMonitorService(alertService, monitorService)

	return &ServiceContext{
		Config:              c,
		AuthMiddleware:      middleware.AuthMiddleware(),
		AdminAuthMiddleware: middleware.AdminAuthMiddleware(),
		RateLimitMiddleware: middleware.RateLimitMiddleware(middleware.NewTokenBucketLimiter(100, 200)),

		// 数据库模型
		TopicsModel:               topicsModel,
		ConsumersModel:            consumersModel,
		MessagesModel:             messagesModel,
		MessageLogsModel:          messageLogsModel,
		MessageProcessStatusModel: messageProcessStatusModel,
		DelayTasksModel:           delayTasksModel,
		CleanupConfigsModel:       cleanupConfigsModel,
		CleanupStatsModel:         cleanupStatsModel,

		// 队列驱动工厂
		DriverFactory: driverFactory,

		// 业务服务
		ProducerService:       producerService,
		TopicService:          topicService,
		MonitorService:        monitorService,
		CleanupService:        cleanupService,
		CleanupMonitorService: cleanupMonitorService,
		RetryCallbackService:  retryCallbackService,
		DelayTaskService:      delayTaskService,
		ConsumerService:       consumerService,
		RetryStrategyService:  retryStrategyService, // 添加RetryStrategyService
	}
}

// registerQueueDrivers 注册队列驱动
func registerQueueDrivers(factory driver.QueueDriverFactory, config config.QueueDriversConfig) error {
	// QueueDriverFactory 已经在 NewQueueDriverFactory() 中注册了默认驱动
	// 这里只需要验证配置是否有效

	// 验证 RabbitMQ 配置
	if config.RabbitMQ.URL != "" {
		rabbitMQConfig := &driver.QueueDriverConfig{
			DriverType: "rabbitmq",
			Config: map[string]interface{}{
				"url":           config.RabbitMQ.URL,
				"exchange":      config.RabbitMQ.Exchange,
				"exchange_type": config.RabbitMQ.ExchangeType,
				"durable":       config.RabbitMQ.Durable,
			},
		}
		// 测试创建驱动以验证配置
		testDriver, err := factory.CreateDriver(rabbitMQConfig)
		if err != nil {
			log.Printf("Warning: RabbitMQ configuration test failed: %v", err)
		} else {
			testDriver.Close()
		}
	}

	// 验证 Kafka 配置
	if len(config.Kafka.Brokers) > 0 {
		kafkaConfig := &driver.QueueDriverConfig{
			DriverType: "kafka",
			Config: map[string]interface{}{
				"brokers":        config.Kafka.Brokers,
				"consumer_group": config.Kafka.ConsumerGroup,
				"version":        config.Kafka.Version,
			},
		}
		// 测试创建驱动以验证配置
		testDriver, err := factory.CreateDriver(kafkaConfig)
		if err != nil {
			log.Printf("Warning: Kafka configuration test failed: %v", err)
		} else {
			testDriver.Close()
		}
	}

	// 验证 Redis 配置
	if config.Redis.Addr != "" {
		redisConfig := &driver.QueueDriverConfig{
			DriverType: "redis",
			Config: map[string]interface{}{
				"addr":      config.Redis.Addr,
				"password":  config.Redis.Password,
				"db":        config.Redis.DB,
				"pool_size": config.Redis.PoolSize,
			},
		}
		// 测试创建驱动以验证配置
		testDriver, err := factory.CreateDriver(redisConfig)
		if err != nil {
			log.Printf("Warning: Redis configuration test failed: %v", err)
		} else {
			testDriver.Close()
		}
	}

	return nil
}
