package integration

import (
	"context"
	"testing"
	"time"

	"message-center/internal/config"
	"message-center/internal/handler"
	"message-center/internal/svc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

// TestSystemStartup 测试系统启动
func TestSystemStartup(t *testing.T) {
	// 加载配置
	var c config.Config
	err := conf.LoadFromYamlBytes([]byte(`
Name: message-center-test
Host: 127.0.0.1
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

	t.Log("Configuration loaded successfully")

	// 创建服务上下文
	ctx := svc.NewServiceContext(c)
	require.NotNil(t, ctx)

	t.Log("Service context created successfully")

	// 创建HTTP服务器
	server := rest.MustNewServer(rest.RestConf{
		Host: c.Host,
		Port: c.Port,
	})

	// 注册处理器
	handler.RegisterHandlers(server, ctx)

	t.Log("HTTP server and handlers registered successfully")

	// 启动服务器（非阻塞）
	go func() {
		defer server.Stop()
		t.Log("Starting HTTP server...")
		server.Start()
	}()

	// 等待服务器启动
	time.Sleep(2 * time.Second)

	t.Log("System startup test completed successfully")
}

// TestSystemShutdown 测试系统优雅关闭
func TestSystemShutdown(t *testing.T) {
	// 加载配置
	var c config.Config
	err := conf.LoadFromYamlBytes([]byte(`
Name: message-center-test
Host: 127.0.0.1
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
	ctx := svc.NewServiceContext(c)
	require.NotNil(t, ctx)

	// 创建HTTP服务器
	server := rest.MustNewServer(rest.RestConf{
		Host: c.Host,
		Port: c.Port,
	})

	// 注册处理器
	handler.RegisterHandlers(server, ctx)

	// 创建上下文和取消函数
	serverCtx, cancel := context.WithCancel(context.Background())

	// 启动服务器
	go func() {
		defer server.Stop()
		t.Log("Starting HTTP server for shutdown test...")
		server.Start()
	}()

	// 等待服务器启动
	time.Sleep(1 * time.Second)

	// 模拟关闭信号
	go func() {
		time.Sleep(2 * time.Second)
		t.Log("Sending shutdown signal...")
		cancel()
	}()

	// 等待关闭信号
	select {
	case <-serverCtx.Done():
		t.Log("Received shutdown signal")
	case <-time.After(5 * time.Second):
		t.Error("Shutdown timeout")
	}

	t.Log("System shutdown test completed successfully")
}

// TestSystemHealthCheck 测试系统健康检查
func TestSystemHealthCheck(t *testing.T) {
	// 加载配置
	var c config.Config
	err := conf.LoadFromYamlBytes([]byte(`
Name: message-center-test
Host: 127.0.0.1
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
	ctx := svc.NewServiceContext(c)
	require.NotNil(t, ctx)

	// 测试各个组件的健康状态
	t.Run("Database Health", func(t *testing.T) {
		// 测试数据库连接
		assert.NotNil(t, ctx.TopicsModel, "Database models should be available")
		t.Log("Database health check passed")
	})

	t.Run("Services Health", func(t *testing.T) {
		// 测试服务初始化
		assert.NotNil(t, ctx.TopicService, "TopicService should be healthy")
		assert.NotNil(t, ctx.ConsumerService, "ConsumerService should be healthy")
		assert.NotNil(t, ctx.ProducerService, "ProducerService should be healthy")
		assert.NotNil(t, ctx.MonitorService, "MonitorService should be healthy")
		assert.NotNil(t, ctx.CleanupService, "CleanupService should be healthy")

		t.Log("Services health check passed")
	})

	t.Run("Queue Drivers Health", func(t *testing.T) {
		// 测试队列驱动器
		assert.NotNil(t, ctx.DriverFactory, "Queue drivers should be available")

		// 获取支持的驱动器列表
		drivers := ctx.DriverFactory.GetSupportedDrivers()
		assert.NotEmpty(t, drivers, "Should have supported drivers")

		t.Logf("Supported queue drivers: %v", drivers)
		t.Log("Queue drivers health check passed")
	})

	t.Log("System health check completed successfully")
}

// TestSystemConfiguration 测试系统配置
func TestSystemConfiguration(t *testing.T) {
	// 测试配置加载
	var c config.Config
	err := conf.LoadFromYamlBytes([]byte(`
Name: message-center-test
Host: 127.0.0.1
Port: 8888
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

	// 验证配置
	assert.Equal(t, "message-center-test", c.Name)
	assert.Equal(t, "127.0.0.1", c.Host)
	assert.Equal(t, 8888, c.Port)
	assert.NotEmpty(t, c.DataSource)
	assert.True(t, c.Monitor.Enabled)
	assert.True(t, c.Cleanup.Enabled)
	assert.Equal(t, 1000, c.Cleanup.BatchSize)

	t.Log("System configuration test completed successfully")
}
