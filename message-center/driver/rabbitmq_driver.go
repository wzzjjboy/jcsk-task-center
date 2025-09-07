package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQDriver RabbitMQ队列驱动实现
type RabbitMQDriver struct {
	config     *RabbitMQConfig
	conn       *amqp.Connection
	channel    *amqp.Channel
	mu         sync.RWMutex
	closed     bool
	reconnectC chan bool
}

// NewRabbitMQDriverFromConfig 从配置创建RabbitMQ驱动
func NewRabbitMQDriverFromConfig(config *QueueDriverConfig) (QueueDriver, error) {
	// 解析RabbitMQ配置
	configBytes, err := json.Marshal(config.Config)
	if err != nil {
		return nil, fmt.Errorf("marshal rabbitmq config failed: %w", err)
	}

	var rabbitConfig RabbitMQConfig
	if err := json.Unmarshal(configBytes, &rabbitConfig); err != nil {
		return nil, fmt.Errorf("unmarshal rabbitmq config failed: %w", err)
	}

	return NewRabbitMQDriverWithConfig(&rabbitConfig)
}

// NewRabbitMQDriverWithConfig 创建RabbitMQ驱动
func NewRabbitMQDriverWithConfig(config *RabbitMQConfig) (QueueDriver, error) {
	driver := &RabbitMQDriver{
		config:     config,
		reconnectC: make(chan bool, 1),
	}

	if err := driver.connect(); err != nil {
		return nil, fmt.Errorf("initial connection failed: %w", err)
	}

	// 启动重连监听
	go driver.handleReconnect()

	return driver, nil
}

// connect 建立连接
func (r *RabbitMQDriver) connect() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return fmt.Errorf("driver is closed")
	}

	// 关闭现有连接
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}

	// 建立新连接
	conn, err := amqp.Dial(r.config.URL)
	if err != nil {
		return NewDriverError("rabbitmq", "connect", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return NewDriverError("rabbitmq", "create_channel", err)
	}

	// 声明交换机
	if r.config.Exchange != "" {
		err = channel.ExchangeDeclare(
			r.config.Exchange,     // name
			r.config.ExchangeType, // type
			r.config.Durable,      // durable
			r.config.AutoDelete,   // auto-deleted
			false,                 // internal
			false,                 // no-wait
			nil,                   // arguments
		)
		if err != nil {
			channel.Close()
			conn.Close()
			return NewDriverError("rabbitmq", "declare_exchange", err)
		}
	}

	r.conn = conn
	r.channel = channel

	// 监听连接关闭事件
	go func() {
		<-conn.NotifyClose(make(chan *amqp.Error))
		if !r.closed {
			select {
			case r.reconnectC <- true:
			default:
			}
		}
	}()

	return nil
}

// handleReconnect 处理重连
func (r *RabbitMQDriver) handleReconnect() {
	for range r.reconnectC {
		if r.closed {
			return
		}

		// 重连逻辑，带指数退避
		backoff := time.Second
		for {
			if r.closed {
				return
			}

			if err := r.connect(); err == nil {
				break
			}

			time.Sleep(backoff)
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
		}
	}
}

// Publish 发送消息到队列
func (r *RabbitMQDriver) Publish(ctx context.Context, topicName string, message *Message) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.closed || r.channel == nil {
		return NewDriverError("rabbitmq", "publish", fmt.Errorf("connection not available"))
	}

	// 声明队列
	_, err := r.channel.QueueDeclare(
		topicName,           // name
		r.config.Durable,    // durable
		r.config.AutoDelete, // delete when unused
		false,               // exclusive
		false,               // no-wait
		nil,                 // arguments
	)
	if err != nil {
		return NewDriverError("rabbitmq", "declare_queue", err)
	}

	// 绑定队列到交换机
	if r.config.Exchange != "" {
		err = r.channel.QueueBind(
			topicName,         // queue name
			topicName,         // routing key
			r.config.Exchange, // exchange
			false,
			nil,
		)
		if err != nil {
			return NewDriverError("rabbitmq", "bind_queue", err)
		}
	}

	// 序列化消息
	body, err := json.Marshal(message)
	if err != nil {
		return NewDriverError("rabbitmq", "marshal_message", err)
	}

	// 发布消息
	exchange := ""
	if r.config.Exchange != "" {
		exchange = r.config.Exchange
	}

	err = r.channel.PublishWithContext(
		ctx,
		exchange,  // exchange
		topicName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			MessageId:    message.ID,
			Timestamp:    message.Timestamp,
			DeliveryMode: amqp.Persistent, // 持久化消息
			Headers:      convertToAMQPTable(message.Headers),
		},
	)

	if err != nil {
		return NewDriverError("rabbitmq", "publish", err)
	}

	return nil
}

// Subscribe 从队列消费消息
func (r *RabbitMQDriver) Subscribe(ctx context.Context, topicName string, handler MessageHandler) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.closed || r.channel == nil {
		return NewDriverError("rabbitmq", "subscribe", fmt.Errorf("connection not available"))
	}

	// 声明队列
	_, err := r.channel.QueueDeclare(
		topicName,           // name
		r.config.Durable,    // durable
		r.config.AutoDelete, // delete when unused
		false,               // exclusive
		false,               // no-wait
		nil,                 // arguments
	)
	if err != nil {
		return NewDriverError("rabbitmq", "declare_queue", err)
	}

	// 绑定队列到交换机
	if r.config.Exchange != "" {
		err = r.channel.QueueBind(
			topicName,         // queue name
			topicName,         // routing key
			r.config.Exchange, // exchange
			false,
			nil,
		)
		if err != nil {
			return NewDriverError("rabbitmq", "bind_queue", err)
		}
	}

	// 设置QoS
	err = r.channel.Qos(
		1,     // prefetch count
		0,     // prefetch size
		false, // global
	)
	if err != nil {
		return NewDriverError("rabbitmq", "set_qos", err)
	}

	// 开始消费
	msgs, err := r.channel.Consume(
		topicName, // queue
		"",        // consumer
		false,     // auto-ack (手动ACK)
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		return NewDriverError("rabbitmq", "consume", err)
	}

	// 处理消息
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case delivery, ok := <-msgs:
				if !ok {
					return
				}

				// 解析消息
				var message Message
				if err := json.Unmarshal(delivery.Body, &message); err != nil {
					delivery.Nack(false, false) // 拒绝消息，不重新入队
					continue
				}

				// 调用处理器
				if err := handler(ctx, &message); err != nil {
					delivery.Nack(false, true) // 拒绝消息，重新入队
				} else {
					delivery.Ack(false) // 确认消息
				}
			}
		}
	}()

	return nil
}

// Ack 手动确认消息处理完成
func (r *RabbitMQDriver) Ack(ctx context.Context, topicName string, messageID string) error {
	// RabbitMQ的ACK是在Subscribe中处理的，这里不需要额外实现
	return nil
}

// Nack 拒绝消息
func (r *RabbitMQDriver) Nack(ctx context.Context, topicName string, messageID string, requeue bool) error {
	// RabbitMQ的Nack是在Subscribe中处理的，这里不需要额外实现
	return nil
}

// GetQueueStatus 获取队列状态
func (r *RabbitMQDriver) GetQueueStatus(ctx context.Context, topicName string) (*QueueStatus, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.closed || r.channel == nil {
		return nil, NewDriverError("rabbitmq", "get_queue_status", fmt.Errorf("connection not available"))
	}

	queue, err := r.channel.QueueInspect(topicName)
	if err != nil {
		return nil, NewDriverError("rabbitmq", "inspect_queue", err)
	}

	return &QueueStatus{
		QueueName:     topicName,
		MessageCount:  int64(queue.Messages),
		ConsumerCount: queue.Consumers,
		IsHealthy:     true,
	}, nil
}

// Close 关闭连接
func (r *RabbitMQDriver) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.closed = true
	close(r.reconnectC)

	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}

	return nil
}

// GetDriverType 获取驱动类型
func (r *RabbitMQDriver) GetDriverType() string {
	return "rabbitmq"
}

// convertToAMQPTable 将map[string]string转换为amqp.Table
func convertToAMQPTable(headers map[string]string) amqp.Table {
	table := make(amqp.Table)
	for k, v := range headers {
		table[k] = v
	}
	return table
}
