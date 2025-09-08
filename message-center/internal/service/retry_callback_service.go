package service

import (
	"context"
	"fmt"
	"time"

	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// RetryCallbackService 重试回调服务接口
type RetryCallbackService interface {
	// 处理重试回调
	HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error

	// 重试特定消费者
	RetrySpecificConsumer(ctx context.Context, req *RetryConsumerRequest) error

	// 获取重试统计
	GetRetryStatistics(ctx context.Context, messageID string) (*RetryStatistics, error)

	// 检查重试限制
	CheckRetryLimit(ctx context.Context, messageID, consumerID string) (bool, error)
}

// RetryConsumerRequest 重试消费者请求
type RetryConsumerRequest struct {
	MessageID    string `json:"message_id"`
	ConsumerID   string `json:"consumer_id"`
	RetryReason  string `json:"retry_reason,omitempty"`
	DelayMinutes int    `json:"delay_minutes,default=5"` // 延时分钟数
}

// RetryStatistics 重试统计
type RetryStatistics struct {
	MessageID       string                `json:"message_id"`
	TotalConsumers  int                   `json:"total_consumers"`
	SuccessCount    int                   `json:"success_count"`
	FailedCount     int                   `json:"failed_count"`
	RetryCount      int                   `json:"retry_count"`
	ConsumerDetails []ConsumerRetryDetail `json:"consumer_details"`
}

// ConsumerRetryDetail 消费者重试详情
type ConsumerRetryDetail struct {
	ConsumerID   string     `json:"consumer_id"`
	ConsumerName string     `json:"consumer_name"`
	Status       string     `json:"status"` // success, failed, retrying
	RetryCount   int        `json:"retry_count"`
	LastRetryAt  *time.Time `json:"last_retry_at,omitempty"`
	NextRetryAt  *time.Time `json:"next_retry_at,omitempty"`
}

// DefaultRetryCallbackService 默认重试回调服务实现
type DefaultRetryCallbackService struct {
	delayTaskService          DelayTaskService
	consumerService           ConsumerService
	messageProcessStatusModel model.MessageProcessStatusModel
	messageLogsModel          model.MessageLogsModel
	consumersModel            model.ConsumersModel
	messagesModel             model.MessagesModel
	topicsModel               model.TopicsModel

	// 重试配置
	maxRetryCount    int
	defaultDelayMins int
}

// NewRetryCallbackService 创建重试回调服务
func NewRetryCallbackService(
	delayTaskService DelayTaskService,
	consumerService ConsumerService,
	messageProcessStatusModel model.MessageProcessStatusModel,
	messageLogsModel model.MessageLogsModel,
	consumersModel model.ConsumersModel,
	messagesModel model.MessagesModel,
	topicsModel model.TopicsModel,
) RetryCallbackService {
	return &DefaultRetryCallbackService{
		delayTaskService:          delayTaskService,
		consumerService:           consumerService,
		messageProcessStatusModel: messageProcessStatusModel,
		messageLogsModel:          messageLogsModel,
		consumersModel:            consumersModel,
		messagesModel:             messagesModel,
		topicsModel:               topicsModel,
		maxRetryCount:             3, // 默认最大重试3次
		defaultDelayMins:          5, // 默认延时5分钟
	}
}

// HandleRetryCallback 处理重试回调
func (s *DefaultRetryCallbackService) HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error {
	logx.Infof("handling retry callback: message_id=%s", callback.MessageId)

	// 查找消息
	message, err := s.messagesModel.FindOne(ctx, callback.MessageId)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("message not found: %s", callback.MessageId)
		}
		return fmt.Errorf("find message failed: %w", err)
	}

	// 查找Topic
	_, err = s.topicsModel.FindOne(ctx, message.TopicId)
	if err != nil {
		return fmt.Errorf("find topic failed: %w", err)
	}

	// 获取消息处理状态
	processStatus, err := s.messageProcessStatusModel.FindOneByMessageId(ctx, callback.MessageId)
	if err != nil {
		return fmt.Errorf("find message process status failed: %w", err)
	}

	// 检查是否已经ACK
	if processStatus.IsAcked {
		logx.Infof("message already acked, skip retry: message_id=%s", callback.MessageId)
		return nil
	}

	// 获取所有失败的消费者
	failedConsumers, err := s.getFailedConsumers(ctx, callback.MessageId)
	if err != nil {
		return fmt.Errorf("get failed consumers failed: %w", err)
	}

	if len(failedConsumers) == 0 {
		logx.Infof("no failed consumers found for retry: message_id=%s", callback.MessageId)
		return nil
	}

	// 重试每个失败的消费者
	for _, consumerID := range failedConsumers {
		// 检查重试限制
		canRetry, err := s.CheckRetryLimit(ctx, callback.MessageId, consumerID)
		if err != nil {
			logx.Errorf("check retry limit failed: message_id=%s, consumer_id=%s, error=%v",
				callback.MessageId, consumerID, err)
			continue
		}

		if !canRetry {
			logx.Infof("retry limit exceeded: message_id=%s, consumer_id=%s",
				callback.MessageId, consumerID)
			continue
		}

		// 重试消费者
		retryReq := &RetryConsumerRequest{
			MessageID:    callback.MessageId,
			ConsumerID:   consumerID,
			RetryReason:  "scheduled_retry",
			DelayMinutes: s.defaultDelayMins,
		}

		err = s.RetrySpecificConsumer(ctx, retryReq)
		if err != nil {
			logx.Errorf("retry consumer failed: message_id=%s, consumer_id=%s, error=%v",
				callback.MessageId, consumerID, err)
			continue
		}

		logx.Infof("consumer retry scheduled: message_id=%s, consumer_id=%s",
			callback.MessageId, consumerID)
	}

	return nil
}

// RetrySpecificConsumer 重试特定消费者
func (s *DefaultRetryCallbackService) RetrySpecificConsumer(ctx context.Context, req *RetryConsumerRequest) error {
	// 验证消费者是否存在
	_, err := s.consumersModel.FindOne(ctx, req.ConsumerID)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("consumer not found: %s", req.ConsumerID)
		}
		return fmt.Errorf("find consumer failed: %w", err)
	}

	// 验证消息是否存在
	message, err := s.messagesModel.FindOne(ctx, req.MessageID)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("message not found: %s", req.MessageID)
		}
		return fmt.Errorf("find message failed: %w", err)
	}

	// 获取当前重试次数
	retryCount, err := s.getCurrentRetryCount(ctx, req.MessageID, req.ConsumerID)
	if err != nil {
		return fmt.Errorf("get current retry count failed: %w", err)
	}

	// 检查重试限制
	if retryCount >= s.maxRetryCount {
		return fmt.Errorf("retry limit exceeded: current=%d, max=%d", retryCount, s.maxRetryCount)
	}

	// 计算延时时间（指数退避）
	delayMinutes := s.calculateRetryDelay(retryCount, req.DelayMinutes)
	scheduledAt := time.Now().Add(time.Duration(delayMinutes) * time.Minute)

	// 创建延时重试任务
	createTaskReq := &CreateRetryTaskRequest{
		MessageID:   req.MessageID,
		ConsumerID:  req.ConsumerID,
		TopicID:     message.TopicId,
		RetryCount:  retryCount + 1,
		ScheduledAt: scheduledAt,
		TaskData: map[string]string{
			"retry_reason":          req.RetryReason,
			"original_failure_time": time.Now().Format(time.RFC3339),
		},
	}

	_, err = s.delayTaskService.CreateRetryTask(ctx, createTaskReq)
	if err != nil {
		return fmt.Errorf("create retry task failed: %w", err)
	}

	logx.Infof("retry task created: message_id=%s, consumer_id=%s, retry_count=%d, scheduled_at=%v",
		req.MessageID, req.ConsumerID, retryCount+1, scheduledAt)

	return nil
}

// GetRetryStatistics 获取重试统计
func (s *DefaultRetryCallbackService) GetRetryStatistics(ctx context.Context, messageID string) (*RetryStatistics, error) {
	// 获取消息处理状态
	processStatus, err := s.messageProcessStatusModel.FindOneByMessageId(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("find message process status failed: %w", err)
	}

	// 获取Topic的所有消费者
	message, err := s.messagesModel.FindOne(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("find message failed: %w", err)
	}

	consumers, err := s.consumersModel.FindByTopicId(ctx, message.TopicId)
	if err != nil {
		return nil, fmt.Errorf("find consumers failed: %w", err)
	}

	// 构建消费者详情
	consumerDetails := make([]ConsumerRetryDetail, 0, len(consumers))
	for _, consumer := range consumers {
		if consumer.Status != "active" {
			continue
		}

		// 获取消费者的重试信息
		retryCount, err := s.getCurrentRetryCount(ctx, messageID, consumer.Id)
		if err != nil {
			logx.Errorf("get retry count failed: consumer_id=%s, error=%v", consumer.Id, err)
			retryCount = 0
		}

		// 获取最后重试时间和下次重试时间
		lastRetryAt, nextRetryAt := s.getRetryTimes(ctx, messageID, consumer.Id)

		// 确定状态
		status := s.determineConsumerStatus(ctx, messageID, consumer.Id)

		detail := ConsumerRetryDetail{
			ConsumerID:   consumer.Id,
			ConsumerName: consumer.Name,
			Status:       status,
			RetryCount:   retryCount,
			LastRetryAt:  lastRetryAt,
			NextRetryAt:  nextRetryAt,
		}

		consumerDetails = append(consumerDetails, detail)
	}

	statistics := &RetryStatistics{
		MessageID:       messageID,
		TotalConsumers:  int(processStatus.TotalConsumers),
		SuccessCount:    int(processStatus.SuccessConsumers),
		FailedCount:     int(processStatus.FailedConsumers),
		RetryCount:      s.calculateTotalRetryCount(consumerDetails),
		ConsumerDetails: consumerDetails,
	}

	return statistics, nil
}

// CheckRetryLimit 检查重试限制
func (s *DefaultRetryCallbackService) CheckRetryLimit(ctx context.Context, messageID, consumerID string) (bool, error) {
	retryCount, err := s.getCurrentRetryCount(ctx, messageID, consumerID)
	if err != nil {
		return false, fmt.Errorf("get current retry count failed: %w", err)
	}

	return retryCount < s.maxRetryCount, nil
}

// getFailedConsumers 获取失败的消费者列表
func (s *DefaultRetryCallbackService) getFailedConsumers(ctx context.Context, messageID string) ([]string, error) {
	// 这里需要查询消息日志，找出状态为failed且need_retry=true的消费者
	// 由于model层没有这个查询方法，这里先返回空列表
	// 实际实现中需要在MessageLogsModel中添加相应的查询方法
	return []string{}, nil
}

// getCurrentRetryCount 获取当前重试次数
func (s *DefaultRetryCallbackService) getCurrentRetryCount(ctx context.Context, messageID, consumerID string) (int, error) {
	// 通过DelayTaskService的接口查询重试次数
	// 这里简化实现，返回0表示没有重试记录
	// 实际实现中可以通过DelayTaskService的ListDelayTasks方法查询
	req := &ListDelayTasksRequest{
		MessageID:  messageID,
		ConsumerID: consumerID,
		Page:       1,
		PageSize:   100,
	}

	resp, err := s.delayTaskService.ListDelayTasks(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("list delay tasks failed: %w", err)
	}

	return len(resp.Tasks), nil
}

// calculateRetryDelay 计算重试延时（指数退避）
func (s *DefaultRetryCallbackService) calculateRetryDelay(retryCount, baseDelayMins int) int {
	// 指数退避：baseDelay * 2^retryCount
	delay := baseDelayMins
	for i := 0; i < retryCount; i++ {
		delay *= 2
	}

	// 最大延时不超过60分钟
	if delay > 60 {
		delay = 60
	}

	return delay
}

// getRetryTimes 获取重试时间信息
func (s *DefaultRetryCallbackService) getRetryTimes(ctx context.Context, messageID, consumerID string) (*time.Time, *time.Time) {
	// 这里需要查询延时任务表，获取最后重试时间和下次重试时间
	// 简化实现，返回nil
	return nil, nil
}

// determineConsumerStatus 确定消费者状态
func (s *DefaultRetryCallbackService) determineConsumerStatus(ctx context.Context, messageID, consumerID string) string {
	// 这里需要根据消息日志和延时任务状态确定消费者状态
	// 简化实现，返回"unknown"
	return "unknown"
}

// calculateTotalRetryCount 计算总重试次数
func (s *DefaultRetryCallbackService) calculateTotalRetryCount(details []ConsumerRetryDetail) int {
	total := 0
	for _, detail := range details {
		total += detail.RetryCount
	}
	return total
}
