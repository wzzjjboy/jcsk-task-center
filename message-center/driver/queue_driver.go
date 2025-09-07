package driver

import (
	"context"
	"fmt"
	"time"
)

// Message 消息结构
type Message struct {
	ID        string            `json:"id"`
	TopicName string            `json:"topic_name"`
	Content   string            `json:"content"`
	Headers   map[string]string `json:"headers"`
	Timestamp time.Time         `json:"timestamp"`
	TraceID   string            `json:"trace_id"`
}

// MessageHandler 消息处理函数类型
type MessageHandler func(ctx context.Context, message *Message) error

// QueueStatus 队列状态信息
type QueueStatus struct {
	QueueName     string `json:"queue_name"`
	MessageCount  int64  `json:"message_count"`
	ConsumerCount int    `json:"consumer_count"`
	IsHealthy     bool   `json:"is_healthy"`
}

// QueueDriver 队列驱动接口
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

// QueueDriverConfig 队列驱动配置
type QueueDriverConfig struct {
	DriverType string                 `json:"driver_type"` // rabbitmq, kafka, redis
	Config     map[string]interface{} `json:"config"`      // 具体驱动的配置
}

// QueueDriverFactory 队列驱动工厂
type QueueDriverFactory interface {
	// 创建队列驱动
	CreateDriver(config *QueueDriverConfig) (QueueDriver, error)

	// 获取支持的驱动类型
	GetSupportedDrivers() []string
}

// RabbitMQConfig RabbitMQ配置
type RabbitMQConfig struct {
	URL          string `json:"url"`           // amqp://user:pass@host:port/vhost
	Exchange     string `json:"exchange"`      // 交换机名称
	ExchangeType string `json:"exchange_type"` // 交换机类型
	Durable      bool   `json:"durable"`       // 是否持久化
	AutoDelete   bool   `json:"auto_delete"`   // 是否自动删除
}

// KafkaConfig Kafka配置
type KafkaConfig struct {
	Brokers       []string    `json:"brokers"`        // Kafka broker地址列表
	ConsumerGroup string      `json:"consumer_group"` // 消费者组名称
	Version       string      `json:"version"`        // Kafka版本
	SASL          *SASLConfig `json:"sasl,omitempty"` // SASL认证配置
}

// SASLConfig SASL认证配置
type SASLConfig struct {
	Enable    bool   `json:"enable"`
	Mechanism string `json:"mechanism"` // PLAIN, SCRAM-SHA-256, SCRAM-SHA-512
	Username  string `json:"username"`
	Password  string `json:"password"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr     string `json:"addr"`      // Redis地址
	Password string `json:"password"`  // Redis密码
	DB       int    `json:"db"`        // Redis数据库
	PoolSize int    `json:"pool_size"` // 连接池大小
}

// DriverError 驱动错误
type DriverError struct {
	DriverType string
	Operation  string
	Err        error
}

func (e *DriverError) Error() string {
	return fmt.Sprintf("driver %s operation %s failed: %v", e.DriverType, e.Operation, e.Err)
}

// NewDriverError 创建驱动错误
func NewDriverError(driverType, operation string, err error) *DriverError {
	return &DriverError{
		DriverType: driverType,
		Operation:  operation,
		Err:        err,
	}
}
