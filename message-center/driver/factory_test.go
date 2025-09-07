package driver

import (
	"context"
	"testing"
	"time"
)

// TestDefaultQueueDriverFactory_NewFactory 测试创建工厂
func TestDefaultQueueDriverFactory_NewFactory(t *testing.T) {
	factory := NewQueueDriverFactory()

	if factory == nil {
		t.Fatal("Factory should not be nil")
	}

	// 检查支持的驱动类型
	supportedDrivers := factory.GetSupportedDrivers()
	expectedDrivers := []string{"rabbitmq", "kafka", "redis"}

	if len(supportedDrivers) != len(expectedDrivers) {
		t.Errorf("Expected %d supported drivers, got %d", len(expectedDrivers), len(supportedDrivers))
	}

	// 检查是否包含所有预期的驱动
	driverMap := make(map[string]bool)
	for _, driver := range supportedDrivers {
		driverMap[driver] = true
	}

	for _, expected := range expectedDrivers {
		if !driverMap[expected] {
			t.Errorf("Expected driver '%s' not found in supported drivers", expected)
		}
	}
}

// TestDefaultQueueDriverFactory_RegisterDriver 测试注册驱动
func TestDefaultQueueDriverFactory_RegisterDriver(t *testing.T) {
	factory := NewQueueDriverFactory().(*DefaultQueueDriverFactory)

	// 注册自定义驱动
	customDriverFunc := func(config *QueueDriverConfig) (QueueDriver, error) {
		return &mockDriver{driverType: "custom"}, nil
	}

	factory.RegisterDriver("custom", customDriverFunc)

	// 检查是否注册成功
	supportedDrivers := factory.GetSupportedDrivers()
	found := false
	for _, driver := range supportedDrivers {
		if driver == "custom" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Custom driver not found in supported drivers")
	}
}

// TestDefaultQueueDriverFactory_CreateDriver 测试创建驱动
func TestDefaultQueueDriverFactory_CreateDriver(t *testing.T) {
	factory := NewQueueDriverFactory()

	// 测试创建RabbitMQ驱动
	rabbitConfig := &QueueDriverConfig{
		DriverType: "rabbitmq",
		Config: map[string]interface{}{
			"url":           "amqp://jcsk_user:jcsk_pass@localhost:5672/",
			"exchange":      "test_factory_exchange",
			"exchange_type": "direct",
			"durable":       true,
			"auto_delete":   false,
		},
	}

	driver, err := factory.CreateDriver(rabbitConfig)
	if err != nil {
		t.Skipf("RabbitMQ server not available: %v", err)
		return
	}
	defer driver.Close()

	if driver.GetDriverType() != "rabbitmq" {
		t.Errorf("Expected driver type 'rabbitmq', got '%s'", driver.GetDriverType())
	}

	// 测试创建Redis驱动
	redisConfig := &QueueDriverConfig{
		DriverType: "redis",
		Config: map[string]interface{}{
			"addr":      "localhost:6379",
			"password":  "",
			"db":        0,
			"pool_size": 10,
		},
	}

	redisDriver, err := factory.CreateDriver(redisConfig)
	if err != nil {
		t.Skipf("Redis server not available: %v", err)
		return
	}
	defer redisDriver.Close()

	if redisDriver.GetDriverType() != "redis" {
		t.Errorf("Expected driver type 'redis', got '%s'", redisDriver.GetDriverType())
	}
}

// TestDefaultQueueDriverFactory_UnsupportedDriver 测试不支持的驱动
func TestDefaultQueueDriverFactory_UnsupportedDriver(t *testing.T) {
	factory := NewQueueDriverFactory()

	config := &QueueDriverConfig{
		DriverType: "unsupported",
		Config:     map[string]interface{}{},
	}

	_, err := factory.CreateDriver(config)
	if err == nil {
		t.Error("Expected error for unsupported driver, got nil")
	}

	expectedError := "unsupported driver type: unsupported"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

// TestDriverPool_NewPool 测试创建连接池
func TestDriverPool_NewPool(t *testing.T) {
	pool := NewDriverPool(5, 10, 5*time.Minute)

	if pool == nil {
		t.Fatal("Pool should not be nil")
	}

	stats := pool.GetPoolStats()
	if stats["max_active"] != 10 {
		t.Errorf("Expected max_active 10, got %v", stats["max_active"])
	}

	if stats["max_idle"] != 5 {
		t.Errorf("Expected max_idle 5, got %v", stats["max_idle"])
	}

	if stats["active_connections"] != 0 {
		t.Errorf("Expected active_connections 0, got %v", stats["active_connections"])
	}
}

// TestDriverPool_GetDriver 测试从连接池获取驱动
func TestDriverPool_GetDriver(t *testing.T) {
	pool := NewDriverPool(5, 10, 5*time.Minute)

	config := &QueueDriverConfig{
		DriverType: "mock",
		Config:     map[string]interface{}{"test": "value"},
	}

	createFunc := func(config *QueueDriverConfig) (QueueDriver, error) {
		return &mockDriver{driverType: "mock"}, nil
	}

	// 第一次获取驱动
	driver1, err := pool.GetDriver(config, createFunc)
	if err != nil {
		t.Fatalf("GetDriver failed: %v", err)
	}

	if driver1.GetDriverType() != "mock" {
		t.Errorf("Expected driver type 'mock', got '%s'", driver1.GetDriverType())
	}

	// 第二次获取相同配置的驱动，应该返回同一个实例
	driver2, err := pool.GetDriver(config, createFunc)
	if err != nil {
		t.Fatalf("GetDriver failed: %v", err)
	}

	if driver1 != driver2 {
		t.Error("Expected same driver instance for same config")
	}

	// 检查连接池统计
	stats := pool.GetPoolStats()
	if stats["active_connections"] != 1 {
		t.Errorf("Expected active_connections 1, got %v", stats["active_connections"])
	}
}

// TestDriverPool_Close 测试关闭连接池
func TestDriverPool_Close(t *testing.T) {
	pool := NewDriverPool(5, 10, 5*time.Minute)

	config := &QueueDriverConfig{
		DriverType: "mock",
		Config:     map[string]interface{}{"test": "value"},
	}

	createFunc := func(config *QueueDriverConfig) (QueueDriver, error) {
		return &mockDriver{driverType: "mock"}, nil
	}

	// 添加一些驱动到连接池
	_, err := pool.GetDriver(config, createFunc)
	if err != nil {
		t.Fatalf("GetDriver failed: %v", err)
	}

	// 关闭连接池
	err = pool.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// 检查连接池是否为空
	stats := pool.GetPoolStats()
	if stats["active_connections"] != 0 {
		t.Errorf("Expected active_connections 0 after close, got %v", stats["active_connections"])
	}
}

// TestDefaultQueueDriverFactory_CreateDriverWithPool 测试使用连接池创建驱动
func TestDefaultQueueDriverFactory_CreateDriverWithPool(t *testing.T) {
	factory := NewQueueDriverFactory().(*DefaultQueueDriverFactory)

	// 注册mock驱动
	factory.RegisterDriver("mock", func(config *QueueDriverConfig) (QueueDriver, error) {
		return &mockDriver{driverType: "mock"}, nil
	})

	config := &QueueDriverConfig{
		DriverType: "mock",
		Config:     map[string]interface{}{"test": "value"},
	}

	// 使用连接池创建驱动
	driver1, err := factory.CreateDriverWithPool(config, "test_pool")
	if err != nil {
		t.Fatalf("CreateDriverWithPool failed: %v", err)
	}

	// 再次使用相同的池创建驱动
	driver2, err := factory.CreateDriverWithPool(config, "test_pool")
	if err != nil {
		t.Fatalf("CreateDriverWithPool failed: %v", err)
	}

	if driver1 != driver2 {
		t.Error("Expected same driver instance from pool")
	}

	// 关闭连接池
	err = factory.ClosePool("test_pool")
	if err != nil {
		t.Errorf("ClosePool failed: %v", err)
	}
}

// TestDefaultQueueDriverFactory_CloseAllPools 测试关闭所有连接池
func TestDefaultQueueDriverFactory_CloseAllPools(t *testing.T) {
	factory := NewQueueDriverFactory().(*DefaultQueueDriverFactory)

	// 注册mock驱动
	factory.RegisterDriver("mock", func(config *QueueDriverConfig) (QueueDriver, error) {
		return &mockDriver{driverType: "mock"}, nil
	})

	config := &QueueDriverConfig{
		DriverType: "mock",
		Config:     map[string]interface{}{"test": "value"},
	}

	// 创建多个连接池
	_, err := factory.CreateDriverWithPool(config, "pool1")
	if err != nil {
		t.Fatalf("CreateDriverWithPool failed: %v", err)
	}

	_, err = factory.CreateDriverWithPool(config, "pool2")
	if err != nil {
		t.Fatalf("CreateDriverWithPool failed: %v", err)
	}

	// 关闭所有连接池
	err = factory.CloseAllPools()
	if err != nil {
		t.Errorf("CloseAllPools failed: %v", err)
	}

	// 验证连接池已被清空
	if len(factory.pools) != 0 {
		t.Errorf("Expected 0 pools after CloseAllPools, got %d", len(factory.pools))
	}
}

// mockDriver 用于测试的模拟驱动
type mockDriver struct {
	driverType string
	closed     bool
}

func (m *mockDriver) Publish(ctx context.Context, topicName string, message *Message) error {
	return nil
}

func (m *mockDriver) Subscribe(ctx context.Context, topicName string, handler MessageHandler) error {
	return nil
}

func (m *mockDriver) Ack(ctx context.Context, topicName string, messageID string) error {
	return nil
}

func (m *mockDriver) Nack(ctx context.Context, topicName string, messageID string, requeue bool) error {
	return nil
}

func (m *mockDriver) GetQueueStatus(ctx context.Context, topicName string) (*QueueStatus, error) {
	return &QueueStatus{
		QueueName:     topicName,
		MessageCount:  0,
		ConsumerCount: 0,
		IsHealthy:     true,
	}, nil
}

func (m *mockDriver) Close() error {
	m.closed = true
	return nil
}

func (m *mockDriver) GetDriverType() string {
	return m.driverType
}
