package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisDriver Redis队列驱动实现
type RedisDriver struct {
	config       *RedisConfig
	client       *redis.Client
	mu           sync.RWMutex
	closed       bool
	consumerName string
}

// NewRedisDriverFromConfig 从配置创建Redis驱动
func NewRedisDriverFromConfig(config *QueueDriverConfig) (QueueDriver, error) {
	// 解析Redis配置
	configBytes, err := json.Marshal(config.Config)
	if err != nil {
		return nil, fmt.Errorf("marshal redis config failed: %w", err)
	}
	
	var redisConfig RedisConfig
	if err := json.Unmarshal(configBytes, &redisConfig); err != nil {
		return nil, fmt.Errorf("unmarshal redis config failed: %w", err)
	}
	
	return NewRedisDriverWithConfig(&redisConfig)
}

// NewRedisDriverWithConfig 创建Redis驱动
func NewRedisDriverWithConfig(config *RedisConfig) (QueueDriver, error) {
	driver := &RedisDriver{
		config:       config,
		consumerName: fmt.Sprintf("consumer_%d", time.Now().UnixNano()),
	}
	
	if err := driver.connect(); err != nil {
		return nil, fmt.Errorf("initial connection failed: %w", err)
	}
	
	return driver, nil
}

// connect 建立连接
func (r *RedisDriver) connect() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.closed {
		return fmt.Errorf("driver is closed")
	}
	
	// 创建Redis客户端
	options := &redis.Options{
		Addr:     r.config.Addr,
		Password: r.config.Password,
		DB:       r.config.DB,
	}
	
	if r.config.PoolSize > 0 {
		options.PoolSize = r.config.PoolSize
	}
	
	client := redis.NewClient(options)
	
	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return NewDriverError("redis", "ping", err)
	}
	
	// 关闭旧连接
	if r.client != nil {
		r.client.Close()
	}
	
	r.client = client
	return nil
}

// Publish 发送消息到队列
func (r *RedisDriver) Publish(ctx context.Context, topicName string, message *Message) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if r.closed || r.client == nil {
		return NewDriverError("redis", "publish", fmt.Errorf("connection not available"))
	}
	
	// 序列化消息
	body, err := json.Marshal(message)
	if err != nil {
		return NewDriverError("redis", "marshal_message", err)
	}
	
	// 构建Redis Stream消息
	values := map[string]interface{}{
		"id":         message.ID,
		"topic_name": message.TopicName,
		"content":    message.Content,
		"body":       string(body),
		"trace_id":   message.TraceID,
		"timestamp":  message.Timestamp.Unix(),
	}
	
	// 添加自定义头部
	for k, v := range message.Headers {
		values["header_"+k] = v
	}
	
	// 发送到Redis Stream
	streamKey := fmt.Sprintf("stream:%s", topicName)
	_, err = r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: streamKey,
		ID:     "*", // 自动生成ID
		Values: values,
	}).Result()
	
	if err != nil {
		return NewDriverError("redis", "xadd", err)
	}
	
	return nil
}

// Subscribe 从队列消费消息
func (r *RedisDriver) Subscribe(ctx context.Context, topicName string, handler MessageHandler) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if r.closed || r.client == nil {
		return NewDriverError("redis", "subscribe", fmt.Errorf("connection not available"))
	}
	
	streamKey := fmt.Sprintf("stream:%s", topicName)
	groupName := fmt.Sprintf("group:%s", topicName)
	
	// 创建消费者组（如果不存在）
	err := r.client.XGroupCreateMkStream(ctx, streamKey, groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return NewDriverError("redis", "create_group", err)
	}
	
	// 启动消费者
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				r.consumeMessages(ctx, streamKey, groupName, handler)
			}
		}
	}()
	
	return nil
}

// consumeMessages 消费消息
func (r *RedisDriver) consumeMessages(ctx context.Context, streamKey, groupName string, handler MessageHandler) {
	// 读取消息
	streams, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    groupName,
		Consumer: r.consumerName,
		Streams:  []string{streamKey, ">"},
		Count:    1,
		Block:    time.Second,
	}).Result()
	
	if err != nil {
		if err != redis.Nil {
			// 记录错误但继续尝试
			time.Sleep(time.Second)
		}
		return
	}
	
	for _, stream := range streams {
		for _, msg := range stream.Messages {
			// 解析消息
			message, err := r.parseRedisMessage(msg)
			if err != nil {
				// 确认消息但不处理
				r.client.XAck(ctx, streamKey, groupName, msg.ID)
				continue
			}
			
			// 调用处理器
			if err := handler(ctx, message); err != nil {
				// 处理失败，不确认消息，等待重新消费
				continue
			}
			
			// 处理成功，确认消息
			r.client.XAck(ctx, streamKey, groupName, msg.ID)
		}
	}
}

// parseRedisMessage 解析Redis消息
func (r *RedisDriver) parseRedisMessage(msg redis.XMessage) (*Message, error) {
	// 从body字段反序列化完整消息
	bodyStr, ok := msg.Values["body"].(string)
	if !ok {
		return nil, fmt.Errorf("missing body field")
	}
	
	var message Message
	if err := json.Unmarshal([]byte(bodyStr), &message); err != nil {
		return nil, fmt.Errorf("unmarshal message failed: %w", err)
	}
	
	return &message, nil
}

// Ack 手动确认消息处理完成
func (r *RedisDriver) Ack(ctx context.Context, topicName string, messageID string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if r.closed || r.client == nil {
		return NewDriverError("redis", "ack", fmt.Errorf("connection not available"))
	}
	
	streamKey := fmt.Sprintf("stream:%s", topicName)
	groupName := fmt.Sprintf("group:%s", topicName)
	
	err := r.client.XAck(ctx, streamKey, groupName, messageID).Err()
	if err != nil {
		return NewDriverError("redis", "xack", err)
	}
	
	return nil
}

// Nack 拒绝消息
func (r *RedisDriver) Nack(ctx context.Context, topicName string, messageID string, requeue bool) error {
	// Redis Stream没有直接的Nack操作
	// 如果需要重新入队，可以不调用XAck，消息会保持在pending状态
	// 如果不需要重新入队，可以调用XAck确认消息
	if !requeue {
		return r.Ack(ctx, topicName, messageID)
	}
	return nil
}

// GetQueueStatus 获取队列状态
func (r *RedisDriver) GetQueueStatus(ctx context.Context, topicName string) (*QueueStatus, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	if r.closed || r.client == nil {
		return nil, NewDriverError("redis", "get_queue_status", fmt.Errorf("connection not available"))
	}
	
	streamKey := fmt.Sprintf("stream:%s", topicName)
	groupName := fmt.Sprintf("group:%s", topicName)
	
	// 获取Stream长度
	length, err := r.client.XLen(ctx, streamKey).Result()
	if err != nil {
		return nil, NewDriverError("redis", "xlen", err)
	}
	
	// 获取消费者组信息
	groups, err := r.client.XInfoGroups(ctx, streamKey).Result()
	if err != nil {
		// 如果Stream不存在或没有消费者组，返回基本信息
		return &QueueStatus{
			QueueName:     topicName,
			MessageCount:  length,
			ConsumerCount: 0,
			IsHealthy:     true,
		}, nil
	}
	
	var consumerCount int
	for _, group := range groups {
		if group.Name == groupName {
			consumerCount = int(group.Consumers)
			break
		}
	}
	
	return &QueueStatus{
		QueueName:     topicName,
		MessageCount:  length,
		ConsumerCount: consumerCount,
		IsHealthy:     true,
	}, nil
}

// Close 关闭连接
func (r *RedisDriver) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.closed = true
	
	if r.client != nil {
		return r.client.Close()
	}
	
	return nil
}

// GetDriverType 获取驱动类型
func (r *RedisDriver) GetDriverType() string {
	return "redis"
}
