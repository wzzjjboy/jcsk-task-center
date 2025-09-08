package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"

	"message-center/internal/config"
	"message-center/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// RetryStrategyService 重试策略服务接口
type RetryStrategyService interface {
	// 计算下次重试时间
	CalculateNextRetryTime(ctx context.Context, topicID string, currentRetryCount int) (time.Time, error)

	// 检查是否应该重试
	ShouldRetry(ctx context.Context, topicID string, currentRetryCount int) (bool, error)

	// 获取最大重试次数
	GetMaxRetryCount(ctx context.Context, topicID string) (int, error)

	// 创建延时重试任务
	CreateRetryTask(ctx context.Context, messageID, consumerID string, retryCount int) error
}

// DefaultRetryStrategyService 默认重试策略服务实现
type DefaultRetryStrategyService struct {
	retryConfig      config.RetryConfig
	topicsModel      model.TopicsModel
	delayTaskService DelayTaskService
	rand             *rand.Rand
}

// NewRetryStrategyService 创建重试策略服务
func NewRetryStrategyService(
	retryConfig config.RetryConfig,
	topicsModel model.TopicsModel,
	delayTaskService DelayTaskService,
) RetryStrategyService {
	return &DefaultRetryStrategyService{
		retryConfig:      retryConfig,
		topicsModel:      topicsModel,
		delayTaskService: delayTaskService,
		rand:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// CalculateNextRetryTime 计算下次重试时间
func (s *DefaultRetryStrategyService) CalculateNextRetryTime(ctx context.Context, topicID string, currentRetryCount int) (time.Time, error) {
	// 获取Topic配置
	topic, err := s.topicsModel.FindOne(ctx, topicID)
	if err != nil {
		return time.Time{}, fmt.Errorf("find topic failed: %w", err)
	}

	// 解析Topic的重试间隔配置
	var retryIntervals []int
	if topic.RetryIntervals.Valid && topic.RetryIntervals.String != "" {
		if err := json.Unmarshal([]byte(topic.RetryIntervals.String), &retryIntervals); err != nil {
			logx.Errorf("parse topic retry intervals failed: %v", err)
			// 使用默认配置
			retryIntervals = s.retryConfig.DefaultIntervals
		}
	} else {
		// 使用默认配置
		retryIntervals = s.retryConfig.DefaultIntervals
	}

	var delaySeconds int

	// 如果当前重试次数小于配置的间隔数组长度，使用配置的间隔
	if currentRetryCount < len(retryIntervals) {
		delaySeconds = retryIntervals[currentRetryCount]
	} else {
		// 超出配置范围，使用指数退避算法
		if s.retryConfig.ExponentialBase > 0 {
			// 计算指数退避延迟
			exponentialDelay := int(math.Pow(s.retryConfig.ExponentialBase, float64(currentRetryCount)))

			// 限制最大间隔
			if exponentialDelay > s.retryConfig.MaxInterval {
				exponentialDelay = s.retryConfig.MaxInterval
			}

			delaySeconds = exponentialDelay
		} else {
			// 使用最后一个配置的间隔
			if len(retryIntervals) > 0 {
				delaySeconds = retryIntervals[len(retryIntervals)-1]
			} else {
				delaySeconds = 60 // 默认1分钟
			}
		}
	}

	// 添加抖动(jitter)以避免雷群效应
	if s.retryConfig.JitterEnabled {
		jitter := s.rand.Intn(delaySeconds/4 + 1) // 最多25%的抖动
		delaySeconds += jitter
	}

	nextRetryTime := time.Now().Add(time.Duration(delaySeconds) * time.Second)
	logx.Infof("calculated next retry time: topic_id=%s, retry_count=%d, delay=%ds, next_time=%v",
		topicID, currentRetryCount, delaySeconds, nextRetryTime)

	return nextRetryTime, nil
}

// ShouldRetry 检查是否应该重试
func (s *DefaultRetryStrategyService) ShouldRetry(ctx context.Context, topicID string, currentRetryCount int) (bool, error) {
	maxRetryCount, err := s.GetMaxRetryCount(ctx, topicID)
	if err != nil {
		return false, fmt.Errorf("get max retry count failed: %w", err)
	}

	shouldRetry := currentRetryCount < maxRetryCount
	logx.Infof("retry check: topic_id=%s, current_count=%d, max_count=%d, should_retry=%v",
		topicID, currentRetryCount, maxRetryCount, shouldRetry)

	return shouldRetry, nil
}

// GetMaxRetryCount 获取最大重试次数
func (s *DefaultRetryStrategyService) GetMaxRetryCount(ctx context.Context, topicID string) (int, error) {
	// 获取Topic配置
	topic, err := s.topicsModel.FindOne(ctx, topicID)
	if err != nil {
		return 0, fmt.Errorf("find topic failed: %w", err)
	}

	// Topic配置的重试次数优先，否则使用全局配置
	if topic.MaxRetryCount > 0 {
		return int(topic.MaxRetryCount), nil
	}

	return s.retryConfig.MaxAttempts, nil
}

// CreateRetryTask 创建延时重试任务
func (s *DefaultRetryStrategyService) CreateRetryTask(ctx context.Context, messageID, consumerID string, retryCount int) error {
	// 获取消息信息以确定topicID
	processStatus, err := s.getMessageProcessStatus(ctx, messageID)
	if err != nil {
		return fmt.Errorf("get message process status failed: %w", err)
	}

	// 检查是否应该重试
	shouldRetry, err := s.ShouldRetry(ctx, processStatus.TopicId, retryCount)
	if err != nil {
		return fmt.Errorf("check should retry failed: %w", err)
	}

	if !shouldRetry {
		logx.Infof("max retry count reached, no more retries: message_id=%s, consumer_id=%s, retry_count=%d",
			messageID, consumerID, retryCount)
		return nil
	}

	// 计算下次重试时间
	nextRetryTime, err := s.CalculateNextRetryTime(ctx, processStatus.TopicId, retryCount)
	if err != nil {
		return fmt.Errorf("calculate next retry time failed: %w", err)
	}

	// 创建延时任务
	req := &CreateRetryTaskRequest{
		MessageID:   messageID,
		ConsumerID:  consumerID,
		TopicID:     processStatus.TopicId,
		RetryCount:  retryCount,
		ScheduledAt: nextRetryTime,
		TaskData: map[string]string{
			"message_id":  messageID,
			"consumer_id": consumerID,
			"retry_count": fmt.Sprintf("%d", retryCount),
		},
	}

	_, err = s.delayTaskService.CreateRetryTask(ctx, req)
	if err != nil {
		return fmt.Errorf("create delay task failed: %w", err)
	}

	logx.Infof("retry task created: message_id=%s, consumer_id=%s, retry_count=%d, scheduled_at=%v",
		messageID, consumerID, retryCount, nextRetryTime)

	return nil
}

// getMessageProcessStatus 获取消息处理状态
func (s *DefaultRetryStrategyService) getMessageProcessStatus(ctx context.Context, messageID string) (*model.MessageProcessStatus, error) {
	// 这里需要注入MessageProcessStatusModel，为了简化暂时先模拟
	// 在实际实现中应该注入这个model
	return &model.MessageProcessStatus{
		MessageId: messageID,
		TopicId:   "mock-topic-id", // 实际应该从数据库查询
	}, nil
}
