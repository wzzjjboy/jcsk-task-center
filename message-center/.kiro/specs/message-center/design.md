# 设计文档

## 概述

通用消息中心基于go-zero微服务框架构建，采用分层架构设计，提供高性能的消息生产、消费和重试机制。系统通过插件化的队列驱动支持多种消息队列，通过配置化的Topic管理实现灵活的消息路由，并集成第三方延时任务系统实现可靠的重试机制。

### 核心特性
- 基于go-zero框架的HTTP RESTful API
- 插件化队列驱动架构（RabbitMQ、Kafka、Redis）
- 1:N的Topic-消费者关系管理
- 智能重试机制与第三方延时任务集成
- 完善的监控指标和告警系统
- 自动化数据清理机制

## 架构

### 整体架构图

```mermaid
graph TB
    subgraph "业务系统"
        BS1[业务系统1]
        BS2[业务系统2]
        BSN[业务系统N]
    end
    
    subgraph "消息中心"
        subgraph "API层"
            API[HTTP API Gateway]
        end
        
        subgraph "服务层"
            PS[生产者服务]
            CS[消费者服务]
            TS[Topic管理服务]
            MS[监控服务]
            DS[数据清理服务]
        end
        
        subgraph "队列驱动层"
            QDF[队列驱动工厂]
            RMQ[RabbitMQ驱动]
            KFK[Kafka驱动]
            RDS[Redis驱动]
        end
        
        subgraph "存储层"
            DB[(MySQL数据库)]
            CACHE[(Redis缓存)]
        end
    end
    
    subgraph "外部系统"
        DTS[第三方延时任务系统]
        ALERT[告警系统]
        MONITOR[监控系统]
    end
    
    subgraph "消息队列"
        MQ1[(RabbitMQ)]
        MQ2[(Kafka)]
        MQ3[(Redis)]
    end
    
    BS1 --> API
    BS2 --> API
    BSN --> API
    
    API --> PS
    API --> CS
    API --> TS
    API --> MS
    
    %% 服务层内部关联关系
    PS -.-> TS
    CS -.-> TS
    PS --> |验证Topic配置| TS
    CS --> |获取Topic和消费者信息| TS
    
    PS --> QDF
    CS --> QDF
    
    QDF --> RMQ
    QDF --> KFK
    QDF --> RDS
    
    RMQ --> MQ1
    KFK --> MQ2
    RDS --> MQ3
    
    CS --> DTS
    DTS --> CS
    
    TS --> DB
    CS --> DB
    PS --> DB
    DS --> DB
    
    MS --> CACHE
    MS --> MONITOR
    
    CS --> ALERT
    DS --> ALERT
    
    %% 业务消费者回调
    CS -.-> |HTTP回调| BS1
    CS -.-> |HTTP回调| BS2
    CS -.-> |HTTP回调| BSN
```

### 消息处理流程

#### 生产流程
1. 业务系统调用生产接口，**必须指定topic名称**
2. 系统验证topic是否存在和有效
3. 将消息发送到topic对应的队列驱动
4. 记录消息生产日志
5. 返回消息ID给业务系统

#### 消费流程
1. 系统消费者**按topic启动**，从指定topic的队列中获取消息
2. 获取该topic下所有**活跃的业务消费者列表**
3. 创建消息处理状态记录，记录总消费者数量
4. **并发调用**该topic下的所有业务消费者
5. 根据每个业务消费者的响应更新处理状态：
   - 成功：标记为success
   - 失败但需要重试：标记为failed，安排延时重试
   - 失败但不需要重试：标记为no_retry_needed
6. **只有当所有业务消费者都成功处理或明确不需要重试时，才向底层队列发送ACK**

#### 重试流程
1. 延时任务系统回调重试接口
2. 系统根据回调信息找到**特定的业务消费者**和消息
3. **只重试失败的特定业务消费者**，不重试已成功的消费者
4. 更新该消费者的处理状态
5. 重新检查整个消息是否可以ACK

#### ACK条件判断
消息可以ACK的条件：
- 所有业务消费者状态为success，或
- 所有业务消费者状态为success或no_retry_needed，或  
- 部分消费者success，部分no_retry_needed，没有pending或failed状态

### 分层架构

#### 1. API层 (api)
- **职责**: 处理HTTP请求，参数验证，响应格式化
- **组件**: 
  - HTTP路由器
  - 中间件（认证、限流、日志）
  - 请求/响应处理器

#### 2. 服务层 (service)
- **职责**: 业务逻辑处理，服务编排
- **组件**:
  - 生产者服务 (ProducerService)
  - 消费者服务 (ConsumerService)  
  - Topic管理服务 (TopicService)
  - 监控服务 (MonitorService)
  - 数据清理服务 (CleanupService)

#### 3. 队列驱动层 (driver)
- **职责**: 抽象不同消息队列的操作接口
- **组件**:
  - 队列驱动接口 (QueueDriver)
  - RabbitMQ驱动实现
  - Kafka驱动实现
  - Redis驱动实现

#### 4. 数据访问层 (repository)
- **职责**: 数据持久化操作
- **组件**:
  - Topic仓储 (TopicRepository)
  - 消费者仓储 (ConsumerRepository)
  - 消息日志仓储 (MessageLogRepository)

## 组件和接口

### 核心接口定义

#### 队列驱动接口

**技术方案：直接使用队列客户端库**

基于业务需求分析，我们需要精确控制消息的ACK时机和重试逻辑，因此选择直接使用成熟的队列客户端库，而不是使用封装层。

**具体技术选型**：

**RabbitMQ**: `github.com/rabbitmq/amqp091-go`
```go
// RabbitMQ适配器实现
type RabbitMQDriver struct {
    conn    *amqp.Connection
    channel *amqp.Channel
}

func (r *RabbitMQDriver) Publish(ctx context.Context, topic string, message *Message) error {
    return r.channel.PublishWithContext(ctx, "", topic, false, false, amqp.Publishing{
        ContentType: "application/json",
        Body:        message.Content,
        MessageId:   message.ID,
    })
}

func (r *RabbitMQDriver) Subscribe(ctx context.Context, topic string, handler MessageHandler) error {
    msgs, err := r.channel.Consume(topic, "", false, false, false, false, nil) // manual ACK
    if err != nil {
        return err
    }
    
    for msg := range msgs {
        message := parseMessage(msg.Body)
        if err := handler(ctx, message); err == nil {
            msg.Ack(false) // 手动ACK
        } else {
            msg.Nack(false, true) // 重新入队
        }
    }
    return nil
}
```

**Kafka**: `github.com/IBM/sarama`
```go
// Kafka适配器实现
type KafkaDriver struct {
    producer sarama.SyncProducer
    consumer sarama.ConsumerGroup
}

func (k *KafkaDriver) Publish(ctx context.Context, topic string, message *Message) error {
    msg := &sarama.ProducerMessage{
        Topic: topic,
        Key:   sarama.StringEncoder(message.ID),
        Value: sarama.StringEncoder(message.Content),
    }
    _, _, err := k.producer.SendMessage(msg)
    return err
}

// 实现ConsumerGroupHandler接口，支持手动提交offset
func (k *KafkaDriver) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for msg := range claim.Messages() {
        message := parseMessage(msg.Value)
        if err := k.handler(session.Context(), message); err == nil {
            session.MarkMessage(msg, "") // 手动标记消息
            session.Commit() // 手动提交offset
        }
        // 不提交offset表示消息未处理完成
    }
    return nil
}
```

**Redis**: `github.com/redis/go-redis/v9`
```go
// Redis Stream适配器实现
type RedisDriver struct {
    client *redis.Client
}

func (r *RedisDriver) Publish(ctx context.Context, topic string, message *Message) error {
    return r.client.XAdd(ctx, &redis.XAddArgs{
        Stream: topic,
        ID:     "*",
        Values: map[string]interface{}{
            "id":      message.ID,
            "content": message.Content,
            "headers": message.Headers,
        },
    }).Err()
}

func (r *RedisDriver) Subscribe(ctx context.Context, topic string, handler MessageHandler) error {
    for {
        streams, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    "message-center",
            Consumer: "consumer-1",
            Streams:  []string{topic, ">"},
            Count:    1,
            Block:    0,
        }).Result()
        
        if err != nil {
            continue
        }
        
        for _, stream := range streams {
            for _, msg := range stream.Messages {
                message := parseRedisMessage(msg)
                if err := handler(ctx, message); err == nil {
                    // 手动ACK
                    r.client.XAck(ctx, topic, "message-center", msg.ID)
                }
            }
        }
    }
}
```

**方案优势**：

1. **完全控制ACK时机**：只有所有业务消费者都处理完成才ACK
2. **灵活的重试机制**：与第三方延时任务系统完美集成
3. **成熟稳定**：这些客户端库都是官方或社区维护的成熟方案
4. **性能优异**：直接使用原生协议，性能最佳

**统一队列驱动接口**：
```go
// 统一的队列驱动接口
type QueueDriver interface {
    // 发送消息到队列
    Publish(ctx context.Context, topic string, message *Message) error
    
    // 从队列消费消息（支持手动ACK）
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
    
    // 手动确认消息处理完成
    Ack(ctx context.Context, messageID string) error
    
    // 拒绝消息（可选择是否重新入队）
    Nack(ctx context.Context, messageID string, requeue bool) error
    
    // 获取队列状态
    GetQueueStatus(ctx context.Context, topic string) (*QueueStatus, error)
    
    // 关闭连接
    Close() error
}

// 队列驱动工厂
type QueueDriverFactory struct {
    drivers map[string]QueueDriver
}

func (f *QueueDriverFactory) CreateDriver(driverType string, config map[string]interface{}) (QueueDriver, error) {
    switch driverType {
    case "rabbitmq":
        return NewRabbitMQDriver(config)
    case "kafka":
        return NewKafkaDriver(config)
    case "redis":
        return NewRedisDriver(config)
    default:
        return nil, fmt.Errorf("unsupported driver type: %s", driverType)
    }
}

// 消息中心队列服务
type MessageCenterQueue struct {
    drivers         map[string]QueueDriver
    topicService    *TopicService
    consumerService *ConsumerService
}

// 实现精确的消息处理逻辑
func (q *MessageCenterQueue) HandleMessage(ctx context.Context, topicName string, message *Message) error {
    // 1. 获取Topic配置和业务消费者列表
    topic, consumers := q.topicService.GetTopicConsumers(topicName)
    
    // 2. 分发给所有业务消费者，记录处理状态
    allSuccess := q.consumerService.DistributeMessage(ctx, message, consumers)
    
    // 3. 只有所有消费者都成功处理或明确不需要重试时才ACK
    if allSuccess {
        driver := q.drivers[topic.QueueDriver]
        return driver.Ack(ctx, message.ID)
    }
    
    return nil // 不ACK，等待重试
}
```

**第三方库版本推荐**：
- **RabbitMQ**: `github.com/rabbitmq/amqp091-go v1.9.0+`
- **Kafka**: `github.com/IBM/sarama v1.42.0+`  
- **Redis**: `github.com/redis/go-redis/v9 v9.3.0+`

这些都是官方或社区维护的成熟稳定版本，在生产环境中广泛使用。

#### 延时任务接口
```go
type DelayTaskClient interface {
    // 创建延时任务
    CreateDelayTask(ctx context.Context, task *DelayTask) error
    
    // 取消延时任务
    CancelDelayTask(ctx context.Context, taskID string) error
    
    // 处理延时任务回调
    HandleCallback(ctx context.Context, callback *TaskCallback) error
}
```

#### 业务消费者回调接口
```go
type ConsumerCallback interface {
    // 处理消息
    HandleMessage(ctx context.Context, message *Message) (*CallbackResponse, error)
}

// 业务消费者回调响应
type CallbackResponse struct {
    Success     bool   `json:"success"`
    NeedRetry   bool   `json:"need_retry"`   // 当success=false时，是否需要重试
    Message     string `json:"message"`      // 响应消息
    RetryAfter  int    `json:"retry_after"`  // 建议重试间隔(秒)，可选
}
```

### 服务组件详细设计

#### 生产者服务 (ProducerService)
```go
type ProducerService struct {
    queueDrivers map[string]QueueDriver
    topicRepo    TopicRepository
    messageRepo  MessageLogRepository
    monitor      MonitorService
}

// 主要方法
// 生产消息时必须指定topic
func (s *ProducerService) PublishMessage(ctx context.Context, topicName string, req *PublishRequest) (*PublishResponse, error)
func (s *ProducerService) GetQueueStatus(ctx context.Context, topicName string) (*QueueStatusResponse, error)
```

#### 消费者服务 (ConsumerService)
```go
type ConsumerService struct {
    queueDrivers    map[string]QueueDriver
    delayTaskClient DelayTaskClient
    topicRepo       TopicRepository
    consumerRepo    ConsumerRepository
    messageRepo     MessageLogRepository
    monitor         MonitorService
    alerter         AlertService
}

// 主要方法
// 系统消费者按topic启动，从指定topic获取消息
func (s *ConsumerService) StartTopicConsumer(ctx context.Context, topicName string) error
// 处理从topic获取的消息，并分发给该topic下的所有业务消费者
func (s *ConsumerService) HandleTopicMessage(ctx context.Context, topicName string, message *Message) error
// 处理延时任务回调，只重试特定的业务消费者
func (s *ConsumerService) HandleRetryCallback(ctx context.Context, callback *RetryCallback) error
// 调用特定的业务消费者
func (s *ConsumerService) CallBusinessConsumer(ctx context.Context, consumer *Consumer, message *Message) (*CallbackResponse, error)
// 检查消息是否可以ACK（所有业务消费者都成功处理或明确不需要重试）
func (s *ConsumerService) CheckMessageAckable(ctx context.Context, messageID string) (bool, error)
// 向底层队列发送ACK确认
func (s *ConsumerService) AckMessage(ctx context.Context, topicName string, messageID string) error
```

#### Topic管理服务 (TopicService)
```go
type TopicService struct {
    topicRepo    TopicRepository
    consumerRepo ConsumerRepository
    queueDrivers map[string]QueueDriver
}

// 主要方法
func (s *TopicService) CreateTopic(ctx context.Context, req *CreateTopicRequest) (*Topic, error)
func (s *TopicService) UpdateTopic(ctx context.Context, req *UpdateTopicRequest) (*Topic, error)
func (s *TopicService) DeleteTopic(ctx context.Context, topicID string) error
func (s *TopicService) RegisterConsumer(ctx context.Context, req *RegisterConsumerRequest) (*Consumer, error)
func (s *TopicService) UnregisterConsumer(ctx context.Context, consumerID string) error
```

## 数据模型

### 核心数据结构

#### Topic模型
```go
type Topic struct {
    ID              string    `json:"id" db:"id"`
    Name            string    `json:"name" db:"name"`
    QueueDriver     string    `json:"queue_driver" db:"queue_driver"`
    MaxRetryCount   int       `json:"max_retry_count" db:"max_retry_count"`
    RetryIntervals  []int     `json:"retry_intervals" db:"retry_intervals"` // 秒为单位
    Status          string    `json:"status" db:"status"` // active, inactive
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
```

#### Consumer模型
```go
type Consumer struct {
    ID          string    `json:"id" db:"id"`
    TopicID     string    `json:"topic_id" db:"topic_id"`
    Name        string    `json:"name" db:"name"`
    CallbackURL string    `json:"callback_url" db:"callback_url"`
    Headers     string    `json:"headers" db:"headers"` // JSON格式存储HTTP头
    Timeout     int       `json:"timeout" db:"timeout"` // 超时时间(秒)
    Status      string    `json:"status" db:"status"` // active, inactive
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
```

#### Message模型
```go
type Message struct {
    ID        string            `json:"id"`
    TopicID   string            `json:"topic_id"`
    Content   string            `json:"content"`
    Headers   map[string]string `json:"headers"`
    Timestamp time.Time         `json:"timestamp"`
    TraceID   string            `json:"trace_id"`
}
```

#### MessageLog模型
```go
type MessageLog struct {
    ID           string    `json:"id" db:"id"`
    MessageID    string    `json:"message_id" db:"message_id"`
    TopicID      string    `json:"topic_id" db:"topic_id"`
    ConsumerID   string    `json:"consumer_id" db:"consumer_id"`
    Status       string    `json:"status" db:"status"` // pending, success, failed, retry, no_retry_needed
    RetryCount   int       `json:"retry_count" db:"retry_count"`
    ErrorMessage string    `json:"error_message" db:"error_message"`
    ProcessedAt  time.Time `json:"processed_at" db:"processed_at"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// 消息处理状态跟踪模型
type MessageProcessStatus struct {
    ID                string    `json:"id" db:"id"`
    MessageID         string    `json:"message_id" db:"message_id"`
    TopicID           string    `json:"topic_id" db:"topic_id"`
    TotalConsumers    int       `json:"total_consumers" db:"total_consumers"`
    SuccessConsumers  int       `json:"success_consumers" db:"success_consumers"`
    FailedConsumers   int       `json:"failed_consumers" db:"failed_consumers"`
    NoRetryConsumers  int       `json:"no_retry_consumers" db:"no_retry_consumers"`
    IsAcked          bool      `json:"is_acked" db:"is_acked"`
    CreatedAt        time.Time `json:"created_at" db:"created_at"`
    UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}
```

### 数据库设计

#### 表结构详细设计

```sql
-- 1. Topic表 - 消息主题配置
CREATE TABLE topics (
    id VARCHAR(64) PRIMARY KEY COMMENT '主题ID',
    name VARCHAR(255) NOT NULL UNIQUE COMMENT '主题名称',
    queue_driver VARCHAR(50) NOT NULL COMMENT '队列驱动类型(rabbitmq/kafka/redis)',
    max_retry_count INT DEFAULT 3 COMMENT '最大重试次数',
    retry_intervals JSON COMMENT '重试间隔配置(秒)，如[30,60,300,600]',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态(active/inactive)',
    description TEXT COMMENT '主题描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_name (name),
    INDEX idx_status (status),
    INDEX idx_queue_driver (queue_driver)
) COMMENT='消息主题配置表';

-- 2. Consumer表 - 业务消费者配置
CREATE TABLE consumers (
    id VARCHAR(64) PRIMARY KEY COMMENT '消费者ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '关联的主题ID',
    name VARCHAR(255) NOT NULL COMMENT '消费者名称',
    callback_url VARCHAR(500) NOT NULL COMMENT '回调URL',
    headers JSON COMMENT 'HTTP请求头配置',
    timeout INT DEFAULT 30 COMMENT '回调超时时间(秒)',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态(active/inactive)',
    description TEXT COMMENT '消费者描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (topic_id) REFERENCES topics(id) ON DELETE CASCADE,
    INDEX idx_topic_id (topic_id),
    INDEX idx_status (status),
    INDEX idx_name (name)
) COMMENT='业务消费者配置表';

-- 3. Messages表 - 消息主体信息
CREATE TABLE messages (
    id VARCHAR(64) PRIMARY KEY COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    content LONGTEXT NOT NULL COMMENT '消息内容',
    headers JSON COMMENT '消息头信息',
    trace_id VARCHAR(64) COMMENT '链路追踪ID',
    source VARCHAR(255) COMMENT '消息来源',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_topic_id (topic_id),
    INDEX idx_trace_id (trace_id),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (topic_id) REFERENCES topics(id)
) COMMENT='消息主体信息表';

-- 4. MessageLog表 - 每个业务消费者的处理记录
CREATE TABLE message_logs (
    id VARCHAR(64) PRIMARY KEY COMMENT '日志ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    status VARCHAR(20) NOT NULL COMMENT '处理状态(pending/success/failed/retry/no_retry_needed)',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    error_message TEXT COMMENT '错误信息',
    response_data TEXT COMMENT '回调响应数据',
    processed_at TIMESTAMP COMMENT '处理完成时间',
    next_retry_at TIMESTAMP COMMENT '下次重试时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_topic_id (topic_id),
    INDEX idx_consumer_id (consumer_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_next_retry_at (next_retry_at),
    UNIQUE KEY uk_message_consumer (message_id, consumer_id),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (topic_id) REFERENCES topics(id),
    FOREIGN KEY (consumer_id) REFERENCES consumers(id)
) COMMENT='消息处理日志表';

-- 5. MessageProcessStatus表 - 消息整体处理状态跟踪
CREATE TABLE message_process_status (
    id VARCHAR(64) PRIMARY KEY COMMENT '状态ID',
    message_id VARCHAR(64) NOT NULL UNIQUE COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    total_consumers INT NOT NULL COMMENT '总消费者数量',
    success_consumers INT DEFAULT 0 COMMENT '成功处理的消费者数量',
    failed_consumers INT DEFAULT 0 COMMENT '失败的消费者数量',
    no_retry_consumers INT DEFAULT 0 COMMENT '不需要重试的消费者数量',
    pending_consumers INT DEFAULT 0 COMMENT '待处理的消费者数量',
    is_acked BOOLEAN DEFAULT FALSE COMMENT '是否已向队列发送ACK',
    acked_at TIMESTAMP COMMENT 'ACK时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_topic_id (topic_id),
    INDEX idx_is_acked (is_acked),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (topic_id) REFERENCES topics(id)
) COMMENT='消息处理状态跟踪表';

-- 6. DelayTasks表 - 延时重试任务记录
CREATE TABLE delay_tasks (
    id VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    task_type VARCHAR(50) DEFAULT 'retry' COMMENT '任务类型(retry)',
    scheduled_at TIMESTAMP NOT NULL COMMENT '计划执行时间',
    executed_at TIMESTAMP COMMENT '实际执行时间',
    status VARCHAR(20) DEFAULT 'pending' COMMENT '任务状态(pending/executed/cancelled)',
    external_task_id VARCHAR(255) COMMENT '第三方延时任务系统的任务ID',
    retry_count INT DEFAULT 0 COMMENT '当前重试次数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_consumer_id (consumer_id),
    INDEX idx_scheduled_at (scheduled_at),
    INDEX idx_status (status),
    INDEX idx_external_task_id (external_task_id),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (consumer_id) REFERENCES consumers(id)
) COMMENT='延时重试任务记录表';

-- 7. 数据清理配置表
CREATE TABLE cleanup_configs (
    id VARCHAR(64) PRIMARY KEY COMMENT '配置ID',
    data_type VARCHAR(50) NOT NULL COMMENT '数据类型(messages/message_logs/delay_tasks等)',
    retention_days INT NOT NULL COMMENT '保留天数',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    last_cleanup_at TIMESTAMP COMMENT '上次清理时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_data_type (data_type)
) COMMENT='数据清理配置表';
```

#### 表关系图

```mermaid
erDiagram
    TOPICS ||--o{ CONSUMERS : "1:N"
    TOPICS ||--o{ MESSAGES : "1:N"
    MESSAGES ||--o{ MESSAGE_LOGS : "1:N"
    CONSUMERS ||--o{ MESSAGE_LOGS : "1:N"
    MESSAGES ||--|| MESSAGE_PROCESS_STATUS : "1:1"
    MESSAGES ||--o{ DELAY_TASKS : "1:N"
    CONSUMERS ||--o{ DELAY_TASKS : "1:N"
    
    TOPICS {
        varchar id PK
        varchar name UK
        varchar queue_driver
        int max_retry_count
        json retry_intervals
        varchar status
    }
    
    CONSUMERS {
        varchar id PK
        varchar topic_id FK
        varchar name
        varchar callback_url
        json headers
        int timeout
        varchar status
    }
    
    MESSAGES {
        varchar id PK
        varchar topic_id FK
        longtext content
        json headers
        varchar trace_id
        varchar source
    }
    
    MESSAGE_LOGS {
        varchar id PK
        varchar message_id FK
        varchar topic_id FK
        varchar consumer_id FK
        varchar status
        int retry_count
        text error_message
    }
    
    MESSAGE_PROCESS_STATUS {
        varchar id PK
        varchar message_id FK
        varchar topic_id FK
        int total_consumers
        int success_consumers
        int failed_consumers
        boolean is_acked
    }
    
    DELAY_TASKS {
        varchar id PK
        varchar message_id FK
        varchar consumer_id FK
        varchar task_type
        timestamp scheduled_at
        varchar status
        varchar external_task_id
    }
```

#### 表关系说明

**1. 核心关系**：
- `topics` (1) : `consumers` (N) - 一个主题可以有多个业务消费者
- `topics` (1) : `messages` (N) - 一个主题可以有多条消息
- `messages` (1) : `message_logs` (N) - 一条消息对应多个消费者处理记录
- `consumers` (1) : `message_logs` (N) - 一个消费者可以处理多条消息

**2. 状态跟踪关系**：
- `messages` (1) : `message_process_status` (1) - 每条消息有一个整体状态记录
- `message_logs` 通过 `message_id` 聚合计算 `message_process_status` 的统计字段

**3. 重试任务关系**：
- `messages` (1) : `delay_tasks` (N) - 一条消息可能有多个重试任务
- `consumers` (1) : `delay_tasks` (N) - 一个消费者可能有多个重试任务
- `delay_tasks` 记录了具体哪个消费者需要重试哪条消息

**4. 数据流转过程**：
1. 消息生产 → `messages` 表
2. 消费开始 → `message_process_status` 表 + `message_logs` 表(pending状态)
3. 消费处理 → 更新 `message_logs` 状态 + 更新 `message_process_status` 统计
4. 需要重试 → `delay_tasks` 表
5. 重试执行 → 更新 `message_logs` + `delay_tasks` 状态
6. 全部完成 → `message_process_status.is_acked = true`

## 错误处理

### 错误分类和处理策略

#### 1. 队列连接错误
- **错误类型**: 网络连接失败、认证失败、队列不存在
- **处理策略**: 
  - 实现连接重试机制
  - 记录错误日志并发送告警
  - 提供降级方案（如切换到备用队列）

#### 2. 消息处理错误
- **错误类型**: 消息格式错误、业务逻辑错误、超时错误
- **处理策略**:
  - 根据错误类型决定是否重试
  - 记录详细的错误信息和上下文
  - 超过重试次数后转入死信队列

#### 3. 业务消费者回调错误
- **错误类型**: HTTP调用失败、响应格式错误、业务处理失败
- **处理策略**:
  - 解析回调响应判断是否需要重试
  - 实现指数退避重试策略
  - 记录回调失败的详细信息

#### 4. 系统级错误
- **错误类型**: 数据库连接失败、内存不足、磁盘空间不足
- **处理策略**:
  - 实现熔断机制保护系统
  - 发送紧急告警通知
  - 提供系统健康检查接口

### 错误码定义
```go
const (
    // 通用错误码
    ErrCodeSuccess           = 0
    ErrCodeInternalError     = 1000
    ErrCodeInvalidParams     = 1001
    ErrCodeResourceNotFound  = 1002
    
    // 队列相关错误码
    ErrCodeQueueConnFailed   = 2001
    ErrCodeQueuePublishFailed = 2002
    ErrCodeQueueConsumeFailed = 2003
    
    // 消息相关错误码
    ErrCodeMessageInvalid    = 3001
    ErrCodeMessageTimeout    = 3002
    ErrCodeMessageRetryExceeded = 3003
    
    // 业务消费者相关错误码
    ErrCodeConsumerCallFailed = 4001
    ErrCodeConsumerTimeout    = 4002
    ErrCodeConsumerNotFound   = 4003
)
```

## 测试策略

### 详细测试用例设计

#### 1. 消息生产功能测试用例

**TC001: 正常消息生产**
```go
func TestProduceMessage_Success(t *testing.T) {
    // 测试场景：业务系统成功发送消息到指定Topic
    // 验收标准：需求1.1, 1.2
    req := &PublishRequest{
        TopicName: "test-topic",
        Content:   "test message",
        Headers:   map[string]string{"source": "test-system"},
    }
    
    resp, err := producerService.PublishMessage(ctx, req)
    
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.MessageID)
    assert.Equal(t, "success", resp.Status)
    // 验证消息已存储到数据库
    // 验证消息已发送到队列
}
```

**TC002: Topic不存在的错误处理**
```go
func TestProduceMessage_TopicNotFound(t *testing.T) {
    // 测试场景：发送消息到不存在的Topic
    // 验收标准：需求1.3
    req := &PublishRequest{
        TopicName: "non-existent-topic",
        Content:   "test message",
    }
    
    resp, err := producerService.PublishMessage(ctx, req)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "topic not found")
}
```

**TC003: 队列驱动不可用**
```go
func TestProduceMessage_QueueUnavailable(t *testing.T) {
    // 测试场景：队列驱动连接失败
    // 验收标准：需求1.3
    // Mock队列驱动返回连接错误
    mockQueue.EXPECT().Publish(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("connection failed"))
    
    req := &PublishRequest{TopicName: "test-topic", Content: "test"}
    resp, err := producerService.PublishMessage(ctx, req)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "queue unavailable")
}
```

**TC004: 消息格式验证**
```go
func TestProduceMessage_InvalidFormat(t *testing.T) {
    // 测试场景：消息格式不正确
    // 验收标准：需求1.5
    req := &PublishRequest{
        TopicName: "", // 空Topic名称
        Content:   "",  // 空内容
    }
    
    resp, err := producerService.PublishMessage(ctx, req)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "invalid message format")
}
```

#### 2. 消息消费功能测试用例

**TC005: 正常消息消费**
```go
func TestConsumeMessage_Success(t *testing.T) {
    // 测试场景：从队列获取消息并成功分发给所有业务消费者
    // 验收标准：需求2.1, 2.2, 2.3
    
    // 准备测试数据
    topic := createTestTopic("test-topic", 2) // 2个消费者
    message := createTestMessage(topic.ID)
    
    // Mock业务消费者响应成功
    mockConsumer1.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    mockConsumer2.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    
    err := consumerService.HandleTopicMessage(ctx, topic.Name, message)
    
    assert.NoError(t, err)
    // 验证消息状态为已处理
    // 验证所有消费者都被调用
    // 验证消息已ACK
}
```

**TC006: 部分消费者失败需要重试**
```go
func TestConsumeMessage_PartialFailureWithRetry(t *testing.T) {
    // 测试场景：部分业务消费者处理失败，需要重试
    // 验收标准：需求2.4, 2.5
    
    topic := createTestTopic("test-topic", 2)
    message := createTestMessage(topic.ID)
    
    // Mock消费者响应：一个成功，一个失败需要重试
    mockConsumer1.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    mockConsumer2.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{
        Success: false, 
        NeedRetry: true,
    }, nil)
    
    err := consumerService.HandleTopicMessage(ctx, topic.Name, message)
    
    assert.NoError(t, err)
    // 验证消息未ACK
    // 验证延时任务已创建
    // 验证只有失败的消费者会重试
}
```

**TC007: 消费者明确不需要重试**
```go
func TestConsumeMessage_NoRetryNeeded(t *testing.T) {
    // 测试场景：业务消费者明确返回不需要重试
    // 验收标准：需求4.2
    
    topic := createTestTopic("test-topic", 1)
    message := createTestMessage(topic.ID)
    
    mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{
        Success: false,
        NeedRetry: false,
        Message: "business logic decided no retry needed",
    }, nil)
    
    err := consumerService.HandleTopicMessage(ctx, topic.Name, message)
    
    assert.NoError(t, err)
    // 验证消息已ACK（因为不需要重试）
    // 验证没有创建延时任务
}
```

#### 3. Topic和消费者管理测试用例

**TC008: 创建Topic**
```go
func TestCreateTopic_Success(t *testing.T) {
    // 测试场景：成功创建Topic配置
    // 验收标准：需求3.1
    
    req := &CreateTopicRequest{
        Name: "new-topic",
        QueueDriver: "rabbitmq",
        MaxRetryCount: 3,
        RetryIntervals: []int{30, 60, 300},
    }
    
    topic, err := topicService.CreateTopic(ctx, req)
    
    assert.NoError(t, err)
    assert.Equal(t, req.Name, topic.Name)
    assert.Equal(t, req.MaxRetryCount, topic.MaxRetryCount)
}
```

**TC009: 注册业务消费者**
```go
func TestRegisterConsumer_Success(t *testing.T) {
    // 测试场景：为Topic注册多个业务消费者（1:N关系）
    // 验收标准：需求3.2
    
    topic := createTestTopic("test-topic", 0)
    
    // 注册第一个消费者
    req1 := &RegisterConsumerRequest{
        TopicID: topic.ID,
        Name: "consumer-1",
        CallbackURL: "http://service1.com/callback",
        Timeout: 30,
    }
    consumer1, err := topicService.RegisterConsumer(ctx, req1)
    assert.NoError(t, err)
    
    // 注册第二个消费者
    req2 := &RegisterConsumerRequest{
        TopicID: topic.ID,
        Name: "consumer-2", 
        CallbackURL: "http://service2.com/callback",
        Timeout: 60,
    }
    consumer2, err := topicService.RegisterConsumer(ctx, req2)
    assert.NoError(t, err)
    
    // 验证Topic有2个消费者
    consumers := topicService.GetTopicConsumers(topic.ID)
    assert.Len(t, consumers, 2)
}
```

**TC010: 更新Topic配置验证**
```go
func TestUpdateTopic_Validation(t *testing.T) {
    // 测试场景：更新Topic配置时验证有效性
    // 验收标准：需求3.4
    
    topic := createTestTopic("test-topic", 0)
    
    // 测试无效的重试间隔配置
    req := &UpdateTopicRequest{
        ID: topic.ID,
        MaxRetryCount: -1, // 无效值
        RetryIntervals: []int{}, // 空配置
    }
    
    _, err := topicService.UpdateTopic(ctx, req)
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "invalid configuration")
}
```

#### 4. 消息重试机制测试用例

**TC011: 延时重试任务创建**
```go
func TestCreateDelayTask_Success(t *testing.T) {
    // 测试场景：创建延时重试任务
    // 验收标准：需求4.3
    
    message := createTestMessage("topic-1")
    consumer := createTestConsumer("topic-1", "consumer-1")
    
    task := &DelayTask{
        MessageID: message.ID,
        ConsumerID: consumer.ID,
        ScheduledAt: time.Now().Add(30 * time.Second),
        RetryCount: 1,
    }
    
    err := consumerService.CreateDelayTask(ctx, task)
    
    assert.NoError(t, err)
    // 验证任务已存储
    // 验证第三方延时任务系统已调用
}
```

**TC012: 重试回调处理**
```go
func TestHandleRetryCallback_Success(t *testing.T) {
    // 测试场景：第三方延时任务系统回调重试接口
    // 验收标准：需求4.4
    
    // 准备重试数据
    message := createTestMessage("topic-1")
    consumer := createTestConsumer("topic-1", "consumer-1")
    createFailedMessageLog(message.ID, consumer.ID)
    
    callback := &RetryCallback{
        MessageID: message.ID,
        ConsumerID: consumer.ID,
        TaskID: "external-task-123",
    }
    
    // Mock业务消费者这次成功
    mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    
    err := consumerService.HandleRetryCallback(ctx, callback)
    
    assert.NoError(t, err)
    // 验证只重试了指定的消费者
    // 验证消息状态已更新
}
```

**TC013: 重试次数达到上限**
```go
func TestRetry_MaxAttemptsReached(t *testing.T) {
    // 测试场景：重试次数达到Topic配置的上限
    // 验收标准：需求4.5
    
    topic := createTestTopic("test-topic", 1)
    topic.MaxRetryCount = 3
    message := createTestMessage(topic.ID)
    consumer := createTestConsumer(topic.ID, "consumer-1")
    
    // 创建已重试3次的消息日志
    createMessageLogWithRetryCount(message.ID, consumer.ID, 3)
    
    callback := &RetryCallback{
        MessageID: message.ID,
        ConsumerID: consumer.ID,
    }
    
    err := consumerService.HandleRetryCallback(ctx, callback)
    
    assert.NoError(t, err)
    // 验证消息标记为最终失败
    // 验证不再创建新的延时任务
    // 验证错误日志已记录
}
```

#### 5. 监控指标测试用例

**TC014: 生产消息监控指标**
```go
func TestMonitoringMetrics_ProduceMessage(t *testing.T) {
    // 测试场景：记录消息生产的监控指标
    // 验收标准：需求5.1
    
    initialCount := monitorService.GetProducedMessageCount("test-topic")
    
    req := &PublishRequest{TopicName: "test-topic", Content: "test"}
    producerService.PublishMessage(ctx, req)
    
    finalCount := monitorService.GetProducedMessageCount("test-topic")
    assert.Equal(t, initialCount+1, finalCount)
    
    // 验证生产速率指标
    rate := monitorService.GetProduceRate("test-topic")
    assert.Greater(t, rate, 0.0)
}
```

**TC015: 消费处理时间监控**
```go
func TestMonitoringMetrics_ConsumeTime(t *testing.T) {
    // 测试场景：记录消息消费处理时间
    // 验收标准：需求5.2
    
    topic := createTestTopic("test-topic", 1)
    message := createTestMessage(topic.ID)
    
    // Mock消费者处理时间
    mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msg *Message) (*CallbackResponse, error) {
        time.Sleep(100 * time.Millisecond) // 模拟处理时间
        return &CallbackResponse{Success: true}, nil
    })
    
    start := time.Now()
    consumerService.HandleTopicMessage(ctx, topic.Name, message)
    
    // 验证处理时间被记录
    avgTime := monitorService.GetAverageProcessTime("test-topic")
    assert.GreaterOrEqual(t, avgTime, 100*time.Millisecond)
}
```

**TC016: 失败率监控**
```go
func TestMonitoringMetrics_FailureRate(t *testing.T) {
    // 测试场景：记录消息处理失败率
    // 验收标准：需求5.3
    
    topic := createTestTopic("test-topic", 1)
    
    // 发送10条消息，其中3条失败
    for i := 0; i < 10; i++ {
        message := createTestMessage(topic.ID)
        if i < 3 {
            mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: false, NeedRetry: true}, nil)
        } else {
            mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
        }
        consumerService.HandleTopicMessage(ctx, topic.Name, message)
    }
    
    failureRate := monitorService.GetFailureRate("test-topic")
    assert.InDelta(t, 0.3, failureRate, 0.01) // 30%失败率
}
```

#### 6. 服务异常告警测试用例

**TC017: 队列连接失败告警**
```go
func TestAlert_QueueConnectionFailed(t *testing.T) {
    // 测试场景：队列连接失败时发送告警
    // 验收标准：需求6.1
    
    mockQueue.EXPECT().Publish(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("connection failed")).Times(3)
    
    req := &PublishRequest{TopicName: "test-topic", Content: "test"}
    producerService.PublishMessage(ctx, req)
    
    // 验证告警已发送
    alerts := mockAlertService.GetSentAlerts()
    assert.Len(t, alerts, 1)
    assert.Contains(t, alerts[0].Message, "queue connection failed")
}
```

**TC018: 消息处理失败率告警**
```go
func TestAlert_HighFailureRate(t *testing.T) {
    // 测试场景：消息处理失败率超过阈值时告警
    // 验收标准：需求6.2
    
    topic := createTestTopic("test-topic", 1)
    
    // 模拟高失败率场景（90%失败）
    for i := 0; i < 10; i++ {
        message := createTestMessage(topic.ID)
        if i < 9 {
            mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: false, NeedRetry: true}, nil)
        } else {
            mockConsumer.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
        }
        consumerService.HandleTopicMessage(ctx, topic.Name, message)
    }
    
    // 验证高失败率告警
    alerts := mockAlertService.GetSentAlerts()
    assert.True(t, len(alerts) > 0)
    assert.Contains(t, alerts[0].Message, "high failure rate")
}
```

#### 7. 数据清理功能测试用例

**TC019: 自动数据清理**
```go
func TestDataCleanup_AutoCleanup(t *testing.T) {
    // 测试场景：定时自动清理过期数据
    // 验收标准：需求7.2, 7.3
    
    // 创建过期数据（31天前）
    oldMessage := createTestMessageWithTime("test-topic", time.Now().AddDate(0, 0, -31))
    recentMessage := createTestMessageWithTime("test-topic", time.Now().AddDate(0, 0, -1))
    
    // 配置保留30天
    config := &CleanupConfig{
        DataType: "messages",
        RetentionDays: 30,
        BatchSize: 1000,
        Enabled: true,
    }
    
    cleanupService.UpdateConfig(config)
    cleanupService.ExecuteCleanup()
    
    // 验证过期数据被清理
    _, err := messageRepo.GetByID(oldMessage.ID)
    assert.Error(t, err) // 应该找不到
    
    // 验证最近数据保留
    _, err = messageRepo.GetByID(recentMessage.ID)
    assert.NoError(t, err) // 应该还存在
}
```

**TC020: 手动触发数据清理**
```go
func TestDataCleanup_ManualTrigger(t *testing.T) {
    // 测试场景：通过API手动触发数据清理
    // 验收标准：需求7.6
    
    // 创建测试数据
    createTestMessagesWithAge(100, 35) // 35天前的数据
    
    // 调用手动清理API
    req := httptest.NewRequest("POST", "/api/v1/cleanup/trigger?data_type=messages", nil)
    w := httptest.NewRecorder()
    
    cleanupHandler.TriggerCleanup(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    // 等待异步清理完成
    time.Sleep(1 * time.Second)
    
    // 验证数据已清理
    count := messageRepo.CountByAge(35)
    assert.Equal(t, 0, count)
}
```

#### 8. API接口测试用例

**TC021: 生产消息API**
```go
func TestAPI_ProduceMessage(t *testing.T) {
    // 测试场景：通过HTTP API生产消息
    // 验收标准：需求8.1
    
    reqBody := `{
        "topic_name": "test-topic",
        "content": "test message",
        "headers": {"source": "test-system"}
    }`
    
    req := httptest.NewRequest("POST", "/api/v1/messages", strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    
    messageHandler.ProduceMessage(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    var resp PublishResponse
    json.Unmarshal(w.Body.Bytes(), &resp)
    assert.NotEmpty(t, resp.MessageID)
    assert.Equal(t, "success", resp.Status)
}
```

**TC022: 监控指标API**
```go
func TestAPI_Metrics(t *testing.T) {
    // 测试场景：获取Prometheus格式的监控指标
    // 验收标准：需求8.4
    
    req := httptest.NewRequest("GET", "/metrics", nil)
    w := httptest.NewRecorder()
    
    metricsHandler.GetMetrics(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Header().Get("Content-Type"), "text/plain")
    
    body := w.Body.String()
    assert.Contains(t, body, "message_center_produced_total")
    assert.Contains(t, body, "message_center_consumed_total")
    assert.Contains(t, body, "message_center_failed_total")
}
```

#### 9. 性能测试用例

**TC023: 高并发消息生产**
```go
func TestPerformance_ConcurrentProduce(t *testing.T) {
    // 测试场景：高并发消息生产性能
    // 验收标准：TPS >= 1000
    
    concurrency := 100
    messagesPerGoroutine := 100
    
    var wg sync.WaitGroup
    start := time.Now()
    
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := 0; j < messagesPerGoroutine; j++ {
                req := &PublishRequest{
                    TopicName: "perf-topic",
                    Content: fmt.Sprintf("message-%d", j),
                }
                producerService.PublishMessage(ctx, req)
            }
        }()
    }
    
    wg.Wait()
    duration := time.Since(start)
    
    totalMessages := concurrency * messagesPerGoroutine
    tps := float64(totalMessages) / duration.Seconds()
    
    assert.Greater(t, tps, 1000.0, "TPS should be greater than 1000")
}
```

#### 10. 端到端测试用例

**TC024: 完整消息流程**
```go
func TestE2E_CompleteMessageFlow(t *testing.T) {
    // 测试场景：完整的消息生产-消费-重试流程
    // 验收标准：所有需求的综合验证
    
    // 1. 创建Topic和消费者
    topic := createTestTopic("e2e-topic", 2)
    consumer1 := createTestConsumer(topic.ID, "consumer-1")
    consumer2 := createTestConsumer(topic.ID, "consumer-2")
    
    // 2. 生产消息
    req := &PublishRequest{
        TopicName: topic.Name,
        Content: "e2e test message",
    }
    resp, err := producerService.PublishMessage(ctx, req)
    assert.NoError(t, err)
    
    // 3. 模拟消费：一个成功，一个失败需要重试
    mockConsumer1.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    mockConsumer2.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: false, NeedRetry: true}, nil)
    
    // 4. 消费消息
    message := getMessageByID(resp.MessageID)
    err = consumerService.HandleTopicMessage(ctx, topic.Name, message)
    assert.NoError(t, err)
    
    // 5. 验证消息未ACK（因为有失败的消费者）
    status := getMessageProcessStatus(message.ID)
    assert.False(t, status.IsAcked)
    
    // 6. 模拟延时任务回调重试
    mockConsumer2.EXPECT().HandleMessage(gomock.Any(), gomock.Any()).Return(&CallbackResponse{Success: true}, nil)
    
    callback := &RetryCallback{
        MessageID: message.ID,
        ConsumerID: consumer2.ID,
    }
    err = consumerService.HandleRetryCallback(ctx, callback)
    assert.NoError(t, err)
    
    // 7. 验证消息最终ACK
    status = getMessageProcessStatus(message.ID)
    assert.True(t, status.IsAcked)
    
    // 8. 验证监控指标
    producedCount := monitorService.GetProducedMessageCount(topic.Name)
    consumedCount := monitorService.GetConsumedMessageCount(topic.Name)
    assert.Equal(t, 1, producedCount)
    assert.Equal(t, 1, consumedCount)
}
```

### 测试覆盖率要求
- 单元测试覆盖率 >= 80%
- 集成测试覆盖核心业务流程
- 关键路径的端到端测试覆盖率 = 100%
- 性能测试覆盖高并发场景
- 所有需求文档中的验收标准都有对应的测试用例

### 测试数据管理
- 使用Docker容器提供测试环境
- 实现测试数据的自动创建和清理
- 提供测试用的Mock对象和Stub服务

### 测试覆盖率要求
- 单元测试覆盖率 >= 80%
- 集成测试覆盖核心业务流程
- 关键路径的端到端测试覆盖率 = 100%

## 数据清理技术方案

### 清理策略设计

#### 1. 清理范围和规则
```go
// 数据清理配置
type CleanupConfig struct {
    DataType      string `json:"data_type"`      // messages, message_logs, delay_tasks
    RetentionDays int    `json:"retention_days"` // 保留天数
    BatchSize     int    `json:"batch_size"`     // 批量删除大小
    Enabled       bool   `json:"enabled"`        // 是否启用
}

// 默认清理配置
var DefaultCleanupConfigs = []CleanupConfig{
    {DataType: "messages", RetentionDays: 30, BatchSize: 1000, Enabled: true},
    {DataType: "message_logs", RetentionDays: 30, BatchSize: 1000, Enabled: true},
    {DataType: "delay_tasks", RetentionDays: 7, BatchSize: 1000, Enabled: true},
    {DataType: "message_process_status", RetentionDays: 30, BatchSize: 1000, Enabled: true},
}
```

#### 2. 清理执行方案

**方案A：定时任务清理（推荐）**
```go
type CleanupService struct {
    db           *sql.DB
    configRepo   CleanupConfigRepository
    cron         *cron.Cron
    logger       logx.Logger
    alertService AlertService
}

// 启动定时清理任务
func (s *CleanupService) StartScheduledCleanup() error {
    // 每天凌晨2点执行清理
    s.cron.AddFunc("0 2 * * *", s.executeCleanup)
    s.cron.Start()
    return nil
}

// 执行清理任务
func (s *CleanupService) executeCleanup() {
    configs := s.configRepo.GetEnabledConfigs()
    for _, config := range configs {
        if err := s.cleanupByType(config); err != nil {
            s.logger.Errorf("清理失败: %s, error: %v", config.DataType, err)
            s.alertService.SendAlert("数据清理失败", err.Error())
        }
    }
}
```

**方案B：基于消息队列的异步清理**
```go
// 通过消息队列异步执行清理任务
func (s *CleanupService) ScheduleAsyncCleanup(dataType string) error {
    task := CleanupTask{
        DataType:  dataType,
        Timestamp: time.Now(),
    }
    return s.queueService.PublishCleanupTask(task)
}
```

#### 3. 分批清理实现

```go
// 分批删除，避免长时间锁表
func (s *CleanupService) cleanupByType(config CleanupConfig) error {
    cutoffTime := time.Now().AddDate(0, 0, -config.RetentionDays)
    
    switch config.DataType {
    case "messages":
        return s.cleanupMessages(cutoffTime, config.BatchSize)
    case "message_logs":
        return s.cleanupMessageLogs(cutoffTime, config.BatchSize)
    case "delay_tasks":
        return s.cleanupDelayTasks(cutoffTime, config.BatchSize)
    case "message_process_status":
        return s.cleanupMessageProcessStatus(cutoffTime, config.BatchSize)
    }
    return nil
}

// 清理消息数据（级联清理相关表）
func (s *CleanupService) cleanupMessages(cutoffTime time.Time, batchSize int) error {
    for {
        // 1. 先清理关联的message_logs
        deletedLogs, err := s.cleanupMessageLogsBatch(cutoffTime, batchSize)
        if err != nil {
            return err
        }
        
        // 2. 清理message_process_status
        deletedStatus, err := s.cleanupMessageProcessStatusBatch(cutoffTime, batchSize)
        if err != nil {
            return err
        }
        
        // 3. 清理delay_tasks
        deletedTasks, err := s.cleanupDelayTasksBatch(cutoffTime, batchSize)
        if err != nil {
            return err
        }
        
        // 4. 最后清理messages主表
        deletedMessages, err := s.cleanupMessagesBatch(cutoffTime, batchSize)
        if err != nil {
            return err
        }
        
        // 记录清理统计
        s.logger.Infof("清理完成: messages=%d, logs=%d, status=%d, tasks=%d", 
            deletedMessages, deletedLogs, deletedStatus, deletedTasks)
        
        // 如果删除数量小于批次大小，说明清理完成
        if deletedMessages < batchSize {
            break
        }
        
        // 短暂休息，避免对数据库造成过大压力
        time.Sleep(100 * time.Millisecond)
    }
    return nil
}

// 批量删除消息记录
func (s *CleanupService) cleanupMessagesBatch(cutoffTime time.Time, batchSize int) (int, error) {
    query := `
        DELETE FROM messages 
        WHERE created_at < ? 
        AND id IN (
            SELECT id FROM (
                SELECT id FROM messages 
                WHERE created_at < ? 
                ORDER BY created_at 
                LIMIT ?
            ) tmp
        )`
    
    result, err := s.db.Exec(query, cutoffTime, cutoffTime, batchSize)
    if err != nil {
        return 0, err
    }
    
    affected, _ := result.RowsAffected()
    return int(affected), nil
}
```

#### 4. 清理监控和告警

```go
// 清理统计信息
type CleanupStats struct {
    DataType      string    `json:"data_type"`
    DeletedCount  int       `json:"deleted_count"`
    Duration      time.Duration `json:"duration"`
    StartTime     time.Time `json:"start_time"`
    EndTime       time.Time `json:"end_time"`
    Success       bool      `json:"success"`
    ErrorMessage  string    `json:"error_message,omitempty"`
}

// 清理监控
func (s *CleanupService) monitorCleanup(dataType string, fn func() (int, error)) error {
    stats := CleanupStats{
        DataType:  dataType,
        StartTime: time.Now(),
    }
    
    deletedCount, err := fn()
    stats.EndTime = time.Now()
    stats.Duration = stats.EndTime.Sub(stats.StartTime)
    stats.DeletedCount = deletedCount
    stats.Success = err == nil
    
    if err != nil {
        stats.ErrorMessage = err.Error()
        s.alertService.SendAlert("数据清理失败", fmt.Sprintf("清理%s失败: %v", dataType, err))
    }
    
    // 记录清理统计
    s.recordCleanupStats(stats)
    
    // 更新配置表的最后清理时间
    s.configRepo.UpdateLastCleanupTime(dataType, stats.EndTime)
    
    return err
}
```

#### 5. 清理配置管理

```sql
-- 清理统计表
CREATE TABLE cleanup_stats (
    id VARCHAR(64) PRIMARY KEY,
    data_type VARCHAR(50) NOT NULL,
    deleted_count INT NOT NULL,
    duration_ms INT NOT NULL,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_data_type (data_type),
    INDEX idx_start_time (start_time),
    INDEX idx_success (success)
) COMMENT='数据清理统计表';
```

#### 6. API接口设计

```go
// 清理管理API
type CleanupHandler struct {
    cleanupService *CleanupService
}

// 获取清理配置
func (h *CleanupHandler) GetCleanupConfigs(w http.ResponseWriter, r *http.Request) {
    configs := h.cleanupService.GetConfigs()
    httpx.OkJson(w, configs)
}

// 更新清理配置
func (h *CleanupHandler) UpdateCleanupConfig(w http.ResponseWriter, r *http.Request) {
    var req UpdateCleanupConfigRequest
    if err := httpx.Parse(r, &req); err != nil {
        httpx.Error(w, err)
        return
    }
    
    if err := h.cleanupService.UpdateConfig(req.DataType, req.RetentionDays, req.Enabled); err != nil {
        httpx.Error(w, err)
        return
    }
    
    httpx.Ok(w)
}

// 手动触发清理
func (h *CleanupHandler) TriggerCleanup(w http.ResponseWriter, r *http.Request) {
    dataType := r.URL.Query().Get("data_type")
    
    go func() {
        if err := h.cleanupService.ManualCleanup(dataType); err != nil {
            logx.Errorf("手动清理失败: %v", err)
        }
    }()
    
    httpx.OkJson(w, map[string]string{"message": "清理任务已启动"})
}

// 获取清理统计
func (h *CleanupHandler) GetCleanupStats(w http.ResponseWriter, r *http.Request) {
    stats := h.cleanupService.GetCleanupStats(7) // 最近7天的统计
    httpx.OkJson(w, stats)
}
```

#### 7. 清理策略总结

**优势**：
- **分批处理**：避免长时间锁表，减少对业务的影响
- **级联清理**：按照外键关系顺序清理，保证数据一致性
- **监控告警**：完整的清理监控和异常告警机制
- **灵活配置**：支持不同数据类型的独立配置
- **手动触发**：支持紧急情况下的手动清理

**注意事项**：
- 清理时间选择在业务低峰期（如凌晨2点）
- 清理前建议做数据备份
- 监控清理过程中的数据库性能指标
- 设置合理的批次大小，平衡清理效率和系统影响