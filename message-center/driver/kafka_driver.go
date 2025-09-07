package driver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/IBM/sarama"
)

// KafkaDriver Kafka队列驱动实现
type KafkaDriver struct {
	config        *KafkaConfig
	producer      sarama.SyncProducer
	consumerGroup sarama.ConsumerGroup
	client        sarama.Client
	mu            sync.RWMutex
	closed        bool
}

// NewKafkaDriverFromConfig 从配置创建Kafka驱动
func NewKafkaDriverFromConfig(config *QueueDriverConfig) (QueueDriver, error) {
	// 解析Kafka配置
	configBytes, err := json.Marshal(config.Config)
	if err != nil {
		return nil, fmt.Errorf("marshal kafka config failed: %w", err)
	}
	
	var kafkaConfig KafkaConfig
	if err := json.Unmarshal(configBytes, &kafkaConfig); err != nil {
		return nil, fmt.Errorf("unmarshal kafka config failed: %w", err)
	}
	
	return NewKafkaDriverWithConfig(&kafkaConfig)
}

// NewKafkaDriverWithConfig 创建Kafka驱动
func NewKafkaDriverWithConfig(config *KafkaConfig) (QueueDriver, error) {
	driver := &KafkaDriver{
		config: config,
	}
	
	if err := driver.connect(); err != nil {
		return nil, fmt.Errorf("initial connection failed: %w", err)
	}
	
	return driver, nil
}

// connect 建立连接
func (k *KafkaDriver) connect() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	
	if k.closed {
		return fmt.Errorf("driver is closed")
	}
	
	// 创建Kafka配置
	saramaConfig := sarama.NewConfig()
	
	// 设置版本
	if k.config.Version != "" {
		version, err := sarama.ParseKafkaVersion(k.config.Version)
		if err != nil {
			return NewDriverError("kafka", "parse_version", err)
		}
		saramaConfig.Version = version
	}
	
	// 配置生产者
	saramaConfig.Producer.RequiredAcks = sarama.WaitForAll // 等待所有副本确认
	saramaConfig.Producer.Retry.Max = 3
	saramaConfig.Producer.Return.Successes = true
	saramaConfig.Producer.Return.Errors = true
	
	// 配置消费者
	saramaConfig.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	saramaConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	saramaConfig.Consumer.Group.Session.Timeout = 10 * time.Second
	saramaConfig.Consumer.Group.Heartbeat.Interval = 3 * time.Second
	saramaConfig.Consumer.Return.Errors = true
	
	// 配置SASL认证
	if k.config.SASL != nil && k.config.SASL.Enable {
		saramaConfig.Net.SASL.Enable = true
		saramaConfig.Net.SASL.User = k.config.SASL.Username
		saramaConfig.Net.SASL.Password = k.config.SASL.Password
		
		switch strings.ToUpper(k.config.SASL.Mechanism) {
		case "PLAIN":
			saramaConfig.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		case "SCRAM-SHA-256":
			saramaConfig.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
		case "SCRAM-SHA-512":
			saramaConfig.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA512
		default:
			return NewDriverError("kafka", "sasl_config", fmt.Errorf("unsupported SASL mechanism: %s", k.config.SASL.Mechanism))
		}
	}
	
	// 创建客户端
	client, err := sarama.NewClient(k.config.Brokers, saramaConfig)
	if err != nil {
		return NewDriverError("kafka", "create_client", err)
	}
	
	// 创建生产者
	producer, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		client.Close()
		return NewDriverError("kafka", "create_producer", err)
	}
	
	// 创建消费者组
	consumerGroup, err := sarama.NewConsumerGroupFromClient(k.config.ConsumerGroup, client)
	if err != nil {
		producer.Close()
		client.Close()
		return NewDriverError("kafka", "create_consumer_group", err)
	}
	
	// 关闭旧连接
	if k.producer != nil {
		k.producer.Close()
	}
	if k.consumerGroup != nil {
		k.consumerGroup.Close()
	}
	if k.client != nil {
		k.client.Close()
	}
	
	k.client = client
	k.producer = producer
	k.consumerGroup = consumerGroup
	
	return nil
}

// Publish 发送消息到队列
func (k *KafkaDriver) Publish(ctx context.Context, topicName string, message *Message) error {
	k.mu.RLock()
	defer k.mu.RUnlock()
	
	if k.closed || k.producer == nil {
		return NewDriverError("kafka", "publish", fmt.Errorf("connection not available"))
	}
	
	// 序列化消息
	body, err := json.Marshal(message)
	if err != nil {
		return NewDriverError("kafka", "marshal_message", err)
	}
	
	// 创建Kafka消息
	kafkaMessage := &sarama.ProducerMessage{
		Topic: topicName,
		Key:   sarama.StringEncoder(message.ID),
		Value: sarama.ByteEncoder(body),
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte("message_id"),
				Value: []byte(message.ID),
			},
			{
				Key:   []byte("trace_id"),
				Value: []byte(message.TraceID),
			},
		},
		Timestamp: message.Timestamp,
	}
	
	// 添加自定义头部
	for k, v := range message.Headers {
		kafkaMessage.Headers = append(kafkaMessage.Headers, sarama.RecordHeader{
			Key:   []byte(k),
			Value: []byte(v),
		})
	}
	
	// 发送消息
	partition, offset, err := k.producer.SendMessage(kafkaMessage)
	if err != nil {
		return NewDriverError("kafka", "send_message", err)
	}
	
	// 记录发送成功的信息（可选）
	_ = partition
	_ = offset
	
	return nil
}

// Subscribe 从队列消费消息
func (k *KafkaDriver) Subscribe(ctx context.Context, topicName string, handler MessageHandler) error {
	k.mu.RLock()
	defer k.mu.RUnlock()
	
	if k.closed || k.consumerGroup == nil {
		return NewDriverError("kafka", "subscribe", fmt.Errorf("connection not available"))
	}
	
	// 创建消费者处理器
	consumerHandler := &kafkaConsumerHandler{
		handler: handler,
		ready:   make(chan bool),
	}
	
	// 启动消费者
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				if err := k.consumerGroup.Consume(ctx, []string{topicName}, consumerHandler); err != nil {
					// 记录错误但继续尝试
					time.Sleep(time.Second)
				}
			}
		}
	}()
	
	// 等待消费者准备就绪
	<-consumerHandler.ready
	
	return nil
}

// kafkaConsumerHandler Kafka消费者处理器
type kafkaConsumerHandler struct {
	handler MessageHandler
	ready   chan bool
}

// Setup 消费者组设置
func (h *kafkaConsumerHandler) Setup(sarama.ConsumerGroupSession) error {
	close(h.ready)
	return nil
}

// Cleanup 消费者组清理
func (h *kafkaConsumerHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim 消费消息
func (h *kafkaConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case kafkaMessage := <-claim.Messages():
			if kafkaMessage == nil {
				return nil
			}
			
			// 解析消息
			var message Message
			if err := json.Unmarshal(kafkaMessage.Value, &message); err != nil {
				// 标记消息但不重试
				session.MarkMessage(kafkaMessage, "")
				continue
			}
			
			// 调用处理器
			if err := h.handler(session.Context(), &message); err != nil {
				// 处理失败，不标记消息，等待重新消费
				continue
			}
			
			// 处理成功，标记消息
			session.MarkMessage(kafkaMessage, "")
			
		case <-session.Context().Done():
			return nil
		}
	}
}

// Ack 手动确认消息处理完成
func (k *KafkaDriver) Ack(ctx context.Context, topicName string, messageID string) error {
	// Kafka的ACK是在ConsumeClaim中通过MarkMessage处理的
	return nil
}

// Nack 拒绝消息
func (k *KafkaDriver) Nack(ctx context.Context, topicName string, messageID string, requeue bool) error {
	// Kafka的Nack是通过不调用MarkMessage来实现的
	return nil
}

// GetQueueStatus 获取队列状态
func (k *KafkaDriver) GetQueueStatus(ctx context.Context, topicName string) (*QueueStatus, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	
	if k.closed || k.client == nil {
		return nil, NewDriverError("kafka", "get_queue_status", fmt.Errorf("connection not available"))
	}
	
	// 获取主题分区信息
	partitions, err := k.client.Partitions(topicName)
	if err != nil {
		return nil, NewDriverError("kafka", "get_partitions", err)
	}
	
	var totalMessages int64
	for _, partition := range partitions {
		// 获取最新偏移量
		latest, err := k.client.GetOffset(topicName, partition, sarama.OffsetNewest)
		if err != nil {
			continue
		}
		
		// 获取最早偏移量
		earliest, err := k.client.GetOffset(topicName, partition, sarama.OffsetOldest)
		if err != nil {
			continue
		}
		
		totalMessages += latest - earliest
	}
	
	return &QueueStatus{
		QueueName:     topicName,
		MessageCount:  totalMessages,
		ConsumerCount: 1, // Kafka消费者组中的消费者数量难以直接获取
		IsHealthy:     true,
	}, nil
}

// Close 关闭连接
func (k *KafkaDriver) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	
	k.closed = true
	
	if k.producer != nil {
		k.producer.Close()
	}
	if k.consumerGroup != nil {
		k.consumerGroup.Close()
	}
	if k.client != nil {
		k.client.Close()
	}
	
	return nil
}

// GetDriverType 获取驱动类型
func (k *KafkaDriver) GetDriverType() string {
	return "kafka"
}
