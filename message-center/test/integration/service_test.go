package integration

import (
	"testing"

	"message-center/internal/config"
	"message-center/internal/svc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestServiceIntegration 测试服务集成
func TestServiceIntegration(t *testing.T) {
	// 创建测试服务上下文
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	t.Log("Service context created successfully")

	// 测试各个服务的初始化
	t.Run("Service Initialization", func(t *testing.T) {
		assert.NotNil(t, ctx.TopicService, "TopicService should be initialized")
		assert.NotNil(t, ctx.ConsumerService, "ConsumerService should be initialized")
		assert.NotNil(t, ctx.ProducerService, "ProducerService should be initialized")
		assert.NotNil(t, ctx.RetryCallbackService, "RetryCallbackService should be initialized")
		assert.NotNil(t, ctx.DelayTaskService, "DelayTaskService should be initialized")
		assert.NotNil(t, ctx.CleanupService, "CleanupService should be initialized")
		assert.NotNil(t, ctx.MonitorService, "MonitorService should be initialized")

		t.Log("All services initialized successfully")
	})
}

// TestTopicService 测试Topic服务
func TestTopicService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	topicService := ctx.TopicService
	require.NotNil(t, topicService)

	t.Log("TopicService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		// 这里只测试服务是否正确初始化，不调用具体方法
		// 因为具体方法可能需要外部依赖（如队列服务）
		assert.NotNil(t, topicService, "TopicService should be available")
		t.Log("TopicService methods are available")
	})
}

// TestConsumerService 测试Consumer服务
func TestConsumerService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	consumerService := ctx.ConsumerService
	require.NotNil(t, consumerService)

	t.Log("ConsumerService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		assert.NotNil(t, consumerService, "ConsumerService should be available")
		t.Log("ConsumerService methods are available")
	})
}

// TestProducerService 测试Producer服务
func TestProducerService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	producerService := ctx.ProducerService
	require.NotNil(t, producerService)

	t.Log("ProducerService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		assert.NotNil(t, producerService, "ProducerService should be available")
		t.Log("ProducerService methods are available")
	})
}

// TestRetryCallbackService 测试重试回调服务
func TestRetryCallbackService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	retryService := ctx.RetryCallbackService
	require.NotNil(t, retryService)

	t.Log("RetryCallbackService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		assert.NotNil(t, retryService, "RetryCallbackService should be available")
		t.Log("RetryCallbackService methods are available")
	})
}

// TestCleanupService 测试清理服务
func TestCleanupService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	cleanupService := ctx.CleanupService
	require.NotNil(t, cleanupService)

	t.Log("CleanupService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		assert.NotNil(t, cleanupService, "CleanupService should be available")
		t.Log("CleanupService methods are available")
	})
}

// TestMonitorService 测试监控服务
func TestMonitorService(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	monitorService := ctx.MonitorService
	require.NotNil(t, monitorService)

	t.Log("MonitorService initialized successfully")

	// 测试基本的服务方法存在性
	t.Run("Service Methods Available", func(t *testing.T) {
		assert.NotNil(t, monitorService, "MonitorService should be available")
		t.Log("MonitorService methods are available")
	})
}

// TestServiceDependencies 测试服务依赖关系
func TestServiceDependencies(t *testing.T) {
	ctx := createTestServiceContext(t)
	require.NotNil(t, ctx)

	t.Run("Database Dependencies", func(t *testing.T) {
		// 测试数据库连接
		assert.NotNil(t, ctx.TopicsModel, "TopicsModel should be available")
		assert.NotNil(t, ctx.ConsumersModel, "ConsumersModel should be available")
		assert.NotNil(t, ctx.MessagesModel, "MessagesModel should be available")

		t.Log("Database dependencies verified")
	})

	t.Run("Queue Driver Dependencies", func(t *testing.T) {
		// 测试队列驱动器
		assert.NotNil(t, ctx.DriverFactory, "DriverFactory should be available")

		t.Log("Queue driver dependencies verified")
	})

	t.Run("External Service Dependencies", func(t *testing.T) {
		// 测试外部服务依赖
		assert.NotNil(t, ctx.DelayTaskService, "DelayTaskService should be available")

		t.Log("External service dependencies verified")
	})
}

// createTestServiceContext 创建测试服务上下文
func createTestServiceContext(t *testing.T) *svc.ServiceContext {
	// 加载配置
	var c config.Config
	err := conf.LoadFromYamlBytes([]byte(`
Name: message-center-test
Host: 0.0.0.0
Port: 0
DataSource: root:root123@tcp(localhost:3306)/message_center?charset=utf8mb4&parseTime=true&loc=Local
CacheConf:
  - Host: localhost:6379
QueueDrivers:
  RabbitMQ:
    URL: amqp://guest:guest@localhost:5672/
    Exchange: message_exchange
    ExchangeType: direct
    Durable: true
  Redis:
    Addr: localhost:6379
    Password: ""
    DB: 0
    PoolSize: 10
  Kafka:
    Brokers:
      - localhost:9092
    ConsumerGroup: message_group
    Version: "2.6.0"
Monitor:
  Enabled: true
  MetricsPath: /metrics
  AlertRules:
    - Name: error_rate_alert
      Type: error_rate
      Threshold: 0.05
      Duration: "5m"
      Enabled: true
Cleanup:
  Enabled: true
  Schedule: "0 2 * * *"
  BatchSize: 1000
  MessageRetentionDays: 30
  MessageLogRetentionDays: 7
  DelayTaskRetentionDays: 30
  ProcessStatusRetentionDays: 7
`), &c)
	require.NoError(t, err)

	// 创建服务上下文
	return svc.NewServiceContext(c)
}
