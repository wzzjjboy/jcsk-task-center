package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"message-center/driver"
	"message-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// AckControlService ACK控制服务接口
type AckControlService interface {
	// 更新消费者处理结果
	UpdateConsumerResult(ctx context.Context, messageID, consumerID string, result *CallbackResponse) error

	// 检查消息是否可以ACK
	CheckMessageAckable(ctx context.Context, messageID string) (bool, error)

	// 执行ACK操作
	ExecuteAck(ctx context.Context, topicName, messageID string) error

	// 获取消息处理状态
	GetMessageProcessStatus(ctx context.Context, messageID string) (*MessageProcessStatusInfo, error)

	// 强制ACK（用于异常情况）
	ForceAck(ctx context.Context, topicName, messageID string, reason string) error
}

// MessageProcessStatusInfo 消息处理状态信息
type MessageProcessStatusInfo struct {
	MessageID        string     `json:"message_id"`
	TopicID          string     `json:"topic_id"`
	TotalConsumers   int64      `json:"total_consumers"`
	SuccessConsumers int64      `json:"success_consumers"`
	FailedConsumers  int64      `json:"failed_consumers"`
	NoRetryConsumers int64      `json:"no_retry_consumers"`
	PendingConsumers int64      `json:"pending_consumers"`
	IsAcked          bool       `json:"is_acked"`
	AckedAt          *time.Time `json:"acked_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// DefaultAckControlService 默认ACK控制服务实现
type DefaultAckControlService struct {
	topicsModel               model.TopicsModel
	messageProcessStatusModel model.MessageProcessStatusModel
	messageLogsModel          model.MessageLogsModel
	driverFactory             driver.QueueDriverFactory

	// 用于防止并发ACK的锁
	ackMutex      sync.Mutex
	ackedMessages map[string]bool
}

// NewAckControlService 创建ACK控制服务
func NewAckControlService(
	topicsModel model.TopicsModel,
	messageProcessStatusModel model.MessageProcessStatusModel,
	messageLogsModel model.MessageLogsModel,
	driverFactory driver.QueueDriverFactory,
) AckControlService {
	return &DefaultAckControlService{
		topicsModel:               topicsModel,
		messageProcessStatusModel: messageProcessStatusModel,
		messageLogsModel:          messageLogsModel,
		driverFactory:             driverFactory,
		ackedMessages:             make(map[string]bool),
	}
}

// UpdateConsumerResult 更新消费者处理结果
func (s *DefaultAckControlService) UpdateConsumerResult(ctx context.Context, messageID, consumerID string, result *CallbackResponse) error {
	// 计算状态变化
	var successDelta, failedDelta, noRetryDelta, pendingDelta int64

	if result.Success {
		successDelta = 1
		pendingDelta = -1
	} else if !result.NeedRetry {
		noRetryDelta = 1
		pendingDelta = -1
	} else {
		failedDelta = 1
		pendingDelta = -1
	}

	// 原子更新消息处理状态
	err := s.messageProcessStatusModel.UpdateConsumerCounts(ctx, messageID, successDelta, failedDelta, noRetryDelta, pendingDelta)
	if err != nil {
		return fmt.Errorf("update consumer counts failed: %w", err)
	}

	logx.Infof("consumer result updated: message=%s, consumer=%s, success=%v, need_retry=%v",
		messageID, consumerID, result.Success, result.NeedRetry)

	return nil
}

// CheckMessageAckable 检查消息是否可以ACK
func (s *DefaultAckControlService) CheckMessageAckable(ctx context.Context, messageID string) (bool, error) {
	// 防止并发检查
	s.ackMutex.Lock()
	defer s.ackMutex.Unlock()

	// 检查是否已经ACK过
	if s.ackedMessages[messageID] {
		return false, nil
	}

	// 调用模型层检查
	canAck, err := s.messageProcessStatusModel.CheckAckable(ctx, messageID)
	if err != nil {
		return false, fmt.Errorf("check ackable failed: %w", err)
	}

	return canAck, nil
}

// ExecuteAck 执行ACK操作
func (s *DefaultAckControlService) ExecuteAck(ctx context.Context, topicName, messageID string) error {
	// 防止重复ACK
	s.ackMutex.Lock()
	defer s.ackMutex.Unlock()

	// 检查是否已经ACK过
	if s.ackedMessages[messageID] {
		logx.Infof("message already acked: %s", messageID)
		return nil
	}

	// 再次检查是否可以ACK（双重检查）
	canAck, err := s.messageProcessStatusModel.CheckAckable(ctx, messageID)
	if err != nil {
		return fmt.Errorf("check ackable failed: %w", err)
	}

	if !canAck {
		return fmt.Errorf("message not ready for ack: %s", messageID)
	}

	// 查找Topic
	topic, err := s.topicsModel.FindOneByName(ctx, topicName)
	if err != nil {
		return fmt.Errorf("find topic failed: %w", err)
	}

	// 创建队列驱动
	driverConfig := &driver.QueueDriverConfig{
		DriverType: topic.QueueDriver,
		Config:     s.buildDriverConfig(topic),
	}

	queueDriver, err := s.driverFactory.CreateDriver(driverConfig)
	if err != nil {
		return fmt.Errorf("create queue driver failed: %w", err)
	}
	defer queueDriver.Close()

	// 发送ACK到队列
	err = queueDriver.Ack(ctx, topicName, messageID)
	if err != nil {
		return fmt.Errorf("ack message to queue failed: %w", err)
	}

	// 标记为已ACK
	err = s.messageProcessStatusModel.MarkAsAcked(ctx, messageID)
	if err != nil {
		logx.Errorf("mark as acked failed: %v", err)
		// 不返回错误，因为ACK已经发送到队列
	}

	// 记录已ACK状态
	s.ackedMessages[messageID] = true

	logx.Infof("message acked successfully: %s", messageID)
	return nil
}

// GetMessageProcessStatus 获取消息处理状态
func (s *DefaultAckControlService) GetMessageProcessStatus(ctx context.Context, messageID string) (*MessageProcessStatusInfo, error) {
	status, err := s.messageProcessStatusModel.FindOneByMessageId(ctx, messageID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("message process status not found: %s", messageID)
		}
		return nil, fmt.Errorf("find message process status failed: %w", err)
	}

	info := &MessageProcessStatusInfo{
		MessageID:        status.MessageId,
		TopicID:          status.TopicId,
		TotalConsumers:   status.TotalConsumers,
		SuccessConsumers: status.SuccessConsumers,
		FailedConsumers:  status.FailedConsumers,
		NoRetryConsumers: status.NoRetryConsumers,
		PendingConsumers: status.PendingConsumers,
		IsAcked:          status.IsAcked,
		CreatedAt:        status.CreatedAt,
		UpdatedAt:        status.UpdatedAt,
	}

	if status.AckedAt.Valid {
		info.AckedAt = &status.AckedAt.Time
	}

	return info, nil
}

// ForceAck 强制ACK（用于异常情况）
func (s *DefaultAckControlService) ForceAck(ctx context.Context, topicName, messageID string, reason string) error {
	logx.Infof("force acking message: %s, reason: %s", messageID, reason)

	// 查找Topic
	topic, err := s.topicsModel.FindOneByName(ctx, topicName)
	if err != nil {
		return fmt.Errorf("find topic failed: %w", err)
	}

	// 创建队列驱动
	driverConfig := &driver.QueueDriverConfig{
		DriverType: topic.QueueDriver,
		Config:     s.buildDriverConfig(topic),
	}

	queueDriver, err := s.driverFactory.CreateDriver(driverConfig)
	if err != nil {
		return fmt.Errorf("create queue driver failed: %w", err)
	}
	defer queueDriver.Close()

	// 发送ACK到队列
	err = queueDriver.Ack(ctx, topicName, messageID)
	if err != nil {
		return fmt.Errorf("force ack message to queue failed: %w", err)
	}

	// 标记为已ACK
	err = s.messageProcessStatusModel.MarkAsAcked(ctx, messageID)
	if err != nil {
		logx.Errorf("mark as acked failed: %v", err)
	}

	// 防止并发ACK
	s.ackMutex.Lock()
	s.ackedMessages[messageID] = true
	s.ackMutex.Unlock()

	logx.Infof("message force acked: %s, reason: %s", messageID, reason)
	return nil
}

// buildDriverConfig 构建驱动配置
func (s *DefaultAckControlService) buildDriverConfig(topic *model.Topics) map[string]interface{} {
	config := make(map[string]interface{})

	switch topic.QueueDriver {
	case "rabbitmq":
		config["url"] = "amqp://guest:guest@localhost:5672/"
		config["exchange"] = "message_exchange"
		config["exchange_type"] = "direct"
		config["durable"] = true
	case "kafka":
		config["brokers"] = []string{"localhost:9092"}
		config["consumer_group"] = "message_center_group"
		config["version"] = "2.8.0"
	case "redis":
		config["addr"] = "localhost:6379"
		config["password"] = ""
		config["db"] = 0
		config["pool_size"] = 10
	}

	return config
}

// IsAckConditionMet 检查ACK条件是否满足
func (s *DefaultAckControlService) IsAckConditionMet(status *MessageProcessStatusInfo) bool {
	// 如果已经ACK过，返回false
	if status.IsAcked {
		return false
	}

	// 检查是否所有消费者都已处理完成
	processedConsumers := status.SuccessConsumers + status.NoRetryConsumers
	return processedConsumers >= status.TotalConsumers
}

// GetAckStatistics 获取ACK统计信息
func (s *DefaultAckControlService) GetAckStatistics() map[string]interface{} {
	s.ackMutex.Lock()
	defer s.ackMutex.Unlock()

	return map[string]interface{}{
		"total_acked_messages": len(s.ackedMessages),
		"acked_message_ids":    s.getAckedMessageIds(),
	}
}

// getAckedMessageIds 获取已ACK的消息ID列表（最多返回100个）
func (s *DefaultAckControlService) getAckedMessageIds() []string {
	ids := make([]string, 0, len(s.ackedMessages))
	count := 0
	for id := range s.ackedMessages {
		if count >= 100 {
			break
		}
		ids = append(ids, id)
		count++
	}
	return ids
}
