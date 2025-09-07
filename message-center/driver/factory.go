package driver

import (
	"fmt"
	"sync"
	"time"
)

// DriverPool 驱动连接池
type DriverPool struct {
	drivers   map[string]QueueDriver
	configs   map[string]*QueueDriverConfig
	mu        sync.RWMutex
	maxIdle   int
	maxActive int
	idleTime  time.Duration
}

// DefaultQueueDriverFactory 默认队列驱动工厂实现
type DefaultQueueDriverFactory struct {
	drivers map[string]func(*QueueDriverConfig) (QueueDriver, error)
	pools   map[string]*DriverPool
	mu      sync.RWMutex
}

// NewQueueDriverFactory 创建队列驱动工厂
func NewQueueDriverFactory() QueueDriverFactory {
	factory := &DefaultQueueDriverFactory{
		drivers: make(map[string]func(*QueueDriverConfig) (QueueDriver, error)),
		pools:   make(map[string]*DriverPool),
	}

	// 注册默认驱动
	factory.RegisterDriver("rabbitmq", NewRabbitMQDriver)
	factory.RegisterDriver("kafka", NewKafkaDriver)
	factory.RegisterDriver("redis", NewRedisDriver)

	return factory
}

// NewDriverPool 创建驱动连接池
func NewDriverPool(maxIdle, maxActive int, idleTime time.Duration) *DriverPool {
	return &DriverPool{
		drivers:   make(map[string]QueueDriver),
		configs:   make(map[string]*QueueDriverConfig),
		maxIdle:   maxIdle,
		maxActive: maxActive,
		idleTime:  idleTime,
	}
}

// RegisterDriver 注册驱动创建函数
func (f *DefaultQueueDriverFactory) RegisterDriver(driverType string, createFunc func(*QueueDriverConfig) (QueueDriver, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.drivers[driverType] = createFunc
}

// CreateDriver 创建队列驱动
func (f *DefaultQueueDriverFactory) CreateDriver(config *QueueDriverConfig) (QueueDriver, error) {
	f.mu.RLock()
	createFunc, exists := f.drivers[config.DriverType]
	f.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("unsupported driver type: %s", config.DriverType)
	}

	return createFunc(config)
}

// GetSupportedDrivers 获取支持的驱动类型
func (f *DefaultQueueDriverFactory) GetSupportedDrivers() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	drivers := make([]string, 0, len(f.drivers))
	for driverType := range f.drivers {
		drivers = append(drivers, driverType)
	}
	return drivers
}

// CreateDriverWithPool 使用连接池创建驱动
func (f *DefaultQueueDriverFactory) CreateDriverWithPool(config *QueueDriverConfig, poolKey string) (QueueDriver, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	// 检查是否已有连接池
	pool, exists := f.pools[poolKey]
	if !exists {
		// 创建新的连接池
		pool = NewDriverPool(5, 10, 5*time.Minute)
		f.pools[poolKey] = pool
	}

	return pool.GetDriver(config, f.drivers[config.DriverType])
}

// ClosePool 关闭指定的连接池
func (f *DefaultQueueDriverFactory) ClosePool(poolKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	pool, exists := f.pools[poolKey]
	if !exists {
		return fmt.Errorf("pool not found: %s", poolKey)
	}

	err := pool.Close()
	delete(f.pools, poolKey)
	return err
}

// CloseAllPools 关闭所有连接池
func (f *DefaultQueueDriverFactory) CloseAllPools() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	var lastErr error
	for poolKey, pool := range f.pools {
		if err := pool.Close(); err != nil {
			lastErr = err
		}
		delete(f.pools, poolKey)
	}

	return lastErr
}

// 驱动创建函数（这些函数将在具体的驱动实现文件中定义）

// NewRabbitMQDriver 创建RabbitMQ驱动
func NewRabbitMQDriver(config *QueueDriverConfig) (QueueDriver, error) {
	return NewRabbitMQDriverFromConfig(config)
}

// NewKafkaDriver 创建Kafka驱动
func NewKafkaDriver(config *QueueDriverConfig) (QueueDriver, error) {
	return NewKafkaDriverFromConfig(config)
}

// NewRedisDriver 创建Redis驱动
func NewRedisDriver(config *QueueDriverConfig) (QueueDriver, error) {
	return NewRedisDriverFromConfig(config)
}

// GetDriver 从连接池获取驱动
func (p *DriverPool) GetDriver(config *QueueDriverConfig, createFunc func(*QueueDriverConfig) (QueueDriver, error)) (QueueDriver, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	configKey := p.getConfigKey(config)

	// 检查是否已有可用的驱动
	if driver, exists := p.drivers[configKey]; exists {
		return driver, nil
	}

	// 检查连接池是否已满
	if len(p.drivers) >= p.maxActive {
		return nil, fmt.Errorf("connection pool is full (max: %d)", p.maxActive)
	}

	// 创建新的驱动
	driver, err := createFunc(config)
	if err != nil {
		return nil, err
	}

	// 存储到连接池
	p.drivers[configKey] = driver
	p.configs[configKey] = config

	return driver, nil
}

// getConfigKey 生成配置的唯一键
func (p *DriverPool) getConfigKey(config *QueueDriverConfig) string {
	return fmt.Sprintf("%s_%v", config.DriverType, config.Config)
}

// Close 关闭连接池中的所有驱动
func (p *DriverPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	var lastErr error
	for key, driver := range p.drivers {
		if err := driver.Close(); err != nil {
			lastErr = err
		}
		delete(p.drivers, key)
		delete(p.configs, key)
	}

	return lastErr
}

// GetPoolStats 获取连接池统计信息
func (p *DriverPool) GetPoolStats() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return map[string]interface{}{
		"active_connections": len(p.drivers),
		"max_active":         p.maxActive,
		"max_idle":           p.maxIdle,
		"idle_timeout":       p.idleTime.String(),
	}
}

// RemoveDriver 从连接池中移除指定的驱动
func (p *DriverPool) RemoveDriver(configKey string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	driver, exists := p.drivers[configKey]
	if !exists {
		return fmt.Errorf("driver not found: %s", configKey)
	}

	err := driver.Close()
	delete(p.drivers, configKey)
	delete(p.configs, configKey)

	return err
}
