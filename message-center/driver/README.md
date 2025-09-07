# 队列驱动层实现

消息中心系统的队列驱动层，提供统一的队列操作接口，支持多种消息队列后端。

## 概述

队列驱动层采用插件化设计，通过统一的接口支持不同类型的消息队列，包括RabbitMQ、Kafka和Redis Stream。每个驱动都实现了相同的`QueueDriver`接口，确保上层业务逻辑的一致性。

## 核心组件

### 1. QueueDriver 接口

定义了所有队列驱动必须实现的标准接口：

```go
type QueueDriver interface {
    // 发送消息到队列
    Publish(ctx context.Context, topicName string, message *Message) error
    
    // 从队列消费消息（支持手动ACK）
    Subscribe(ctx context.Context, topicName string, handler MessageHandler) error
    
    // 手动确认消息处理完成
    Ack(ctx context.Context, topicName string, messageID string) error
    
    // 拒绝消息（可选择是否重新入队）
    Nack(ctx context.Context, topicName string, messageID string, requeue bool) error
    
    // 获取队列状态
    GetQueueStatus(ctx context.Context, topicName string) (*QueueStatus, error)
    
    // 关闭连接
    Close() error
    
    // 获取驱动类型
    GetDriverType() string
}
```

### 2. 已实现的驱动

#### RabbitMQ 驱动 (`rabbitmq_driver.go`)

- **库依赖**: `github.com/rabbitmq/amqp091-go`
- **特性**:
  - 支持交换机和队列的自动声明
  - 手动ACK模式确保消息可靠性
  - 自动重连机制
  - 支持消息持久化
  - 完整的错误处理

- **配置示例**:
```go
config := &RabbitMQConfig{
    URL:          "amqp://user:pass@localhost:5672/",
    Exchange:     "message_exchange",
    ExchangeType: "direct",
    Durable:      true,
    AutoDelete:   false,
}
```

#### Kafka 驱动 (`kafka_driver.go`)

- **库依赖**: `github.com/IBM/sarama`
- **特性**:
  - 支持消费者组管理
  - 手动offset提交
  - SASL认证支持
  - 多分区消息分发
  - 生产者确认机制

- **配置示例**:
```go
config := &KafkaConfig{
    Brokers:       []string{"localhost:9092"},
    ConsumerGroup: "message_center_group",
    Version:       "2.8.0",
    SASL: &SASLConfig{
        Enable:    true,
        Mechanism: "PLAIN",
        Username:  "user",
        Password:  "pass",
    },
}
```

#### Redis 驱动 (`redis_driver.go`)

- **库依赖**: `github.com/redis/go-redis/v9`
- **特性**:
  - 基于Redis Stream实现
  - 支持消费者组
  - 手动ACK确认
  - 连接池管理
  - 高性能读写

- **配置示例**:
```go
config := &RedisConfig{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
    PoolSize: 10,
}
```

### 3. 驱动工厂 (`factory.go`)

提供驱动的创建和管理功能：

- **动态驱动创建**: 根据配置动态创建不同类型的驱动
- **连接池管理**: 支持驱动实例的复用和池化管理
- **插件注册**: 支持注册自定义驱动实现
- **资源管理**: 统一的连接池关闭和清理

#### 主要功能

```go
// 创建工厂
factory := NewQueueDriverFactory()

// 创建驱动
driver, err := factory.CreateDriver(config)

// 使用连接池创建驱动
driver, err := factory.CreateDriverWithPool(config, "pool_key")

// 关闭连接池
err := factory.ClosePool("pool_key")
```

## 测试覆盖

每个驱动都包含完整的单元测试：

### RabbitMQ 驱动测试 (`rabbitmq_driver_test.go`)
- ✅ 驱动创建和配置解析
- ✅ 消息发布和订阅
- ✅ 队列状态查询
- ✅ 连接恢复机制
- ✅ 错误处理和无效配置
- ✅ 性能基准测试

### Kafka 驱动测试 (`kafka_driver_test.go`)
- ✅ 驱动创建和配置解析
- ✅ 消息生产和消费
- ✅ SASL认证配置
- ✅ 多分区支持
- ✅ 错误处理和无效配置
- ✅ 性能基准测试

### Redis 驱动测试 (`redis_driver_test.go`)
- ✅ 驱动创建和配置解析
- ✅ Stream消息发布和订阅
- ✅ ACK/NACK操作
- ✅ 多消息处理
- ✅ 错误处理和无效配置
- ✅ 性能基准测试

### 工厂测试 (`factory_test.go`)
- ✅ 工厂创建和驱动注册
- ✅ 动态驱动创建
- ✅ 连接池管理
- ✅ 资源清理
- ✅ 错误处理

## 使用示例

### 基本使用

```go
// 创建工厂
factory := NewQueueDriverFactory()

// 配置RabbitMQ驱动
config := &QueueDriverConfig{
    DriverType: "rabbitmq",
    Config: map[string]interface{}{
        "url":           "amqp://user:pass@localhost:5672/",
        "exchange":      "message_exchange",
        "exchange_type": "direct",
        "durable":       true,
    },
}

// 创建驱动
driver, err := factory.CreateDriver(config)
if err != nil {
    log.Fatal(err)
}
defer driver.Close()

// 发布消息
message := &Message{
    ID:        "msg_001",
    TopicName: "test_topic",
    Content:   "Hello, World!",
    Headers:   map[string]string{"source": "test"},
    Timestamp: time.Now(),
}

err = driver.Publish(context.Background(), "test_topic", message)
if err != nil {
    log.Printf("Publish failed: %v", err)
}

// 订阅消息
handler := func(ctx context.Context, msg *Message) error {
    log.Printf("Received message: %s", msg.Content)
    return nil
}

err = driver.Subscribe(context.Background(), "test_topic", handler)
if err != nil {
    log.Printf("Subscribe failed: %v", err)
}
```

### 使用连接池

```go
factory := NewQueueDriverFactory().(*DefaultQueueDriverFactory)

// 使用连接池创建驱动
driver1, err := factory.CreateDriverWithPool(config, "app_pool")
driver2, err := factory.CreateDriverWithPool(config, "app_pool") // 复用连接

// 关闭连接池
defer factory.ClosePool("app_pool")
```

## 性能特性

- **RabbitMQ**: 高可靠性，支持事务和确认机制
- **Kafka**: 高吞吐量，适合大规模消息处理
- **Redis**: 低延迟，适合实时消息场景

## 扩展性

驱动层设计支持轻松扩展：

1. **添加新驱动**: 实现`QueueDriver`接口
2. **注册驱动**: 使用`RegisterDriver`方法注册
3. **配置管理**: 定义驱动特定的配置结构

```go
// 自定义驱动示例
type CustomDriver struct {
    // 驱动实现
}

func (c *CustomDriver) Publish(ctx context.Context, topicName string, message *Message) error {
    // 实现发布逻辑
    return nil
}

// 注册自定义驱动
factory.RegisterDriver("custom", func(config *QueueDriverConfig) (QueueDriver, error) {
    return &CustomDriver{}, nil
})
```

## 错误处理

所有驱动都使用统一的错误类型`DriverError`，包含：
- 驱动类型
- 操作名称
- 原始错误信息

这确保了错误信息的一致性和可追踪性。

## 下一步

队列驱动层已经完成，接下来可以：

1. 实现Topic管理服务
2. 实现消息生产服务
3. 实现消息消费服务
4. 集成监控和告警
5. 实现数据清理服务
