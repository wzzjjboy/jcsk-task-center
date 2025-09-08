package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// DefaultTopicService Topic管理服务默认实现
type DefaultTopicService struct {
	topicsModel    model.TopicsModel
	consumersModel model.ConsumersModel
	driverFactory  driver.QueueDriverFactory
}

// NewTopicService 创建Topic服务
func NewTopicService(topicsModel model.TopicsModel, consumersModel model.ConsumersModel, driverFactory driver.QueueDriverFactory) TopicService {
	return &DefaultTopicService{
		topicsModel:    topicsModel,
		consumersModel: consumersModel,
		driverFactory:  driverFactory,
	}
}

// CreateTopic 创建Topic
func (s *DefaultTopicService) CreateTopic(ctx context.Context, req *types.CreateTopicRequest) (*types.TopicResponse, error) {
	// 验证队列驱动类型
	supportedDrivers := s.driverFactory.GetSupportedDrivers()
	if !contains(supportedDrivers, req.QueueDriver) {
		return nil, fmt.Errorf("unsupported queue driver: %s", req.QueueDriver)
	}

	// 检查Topic名称是否已存在
	existing, err := s.topicsModel.FindOneByName(ctx, req.Name)
	if err != nil && err != model.ErrNotFound {
		logx.Errorf("check topic name failed: %v", err)
		return nil, fmt.Errorf("check topic name failed: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("topic name already exists: %s", req.Name)
	}

	// 验证重试间隔配置
	if err := validateRetryIntervals(req.RetryIntervals); err != nil {
		return nil, fmt.Errorf("invalid retry intervals: %w", err)
	}

	// 序列化重试间隔
	retryIntervalsJSON, err := json.Marshal(req.RetryIntervals)
	if err != nil {
		return nil, fmt.Errorf("marshal retry intervals failed: %w", err)
	}

	// 创建Topic记录
	topicID := uuid.New().String()
	topic := &model.Topics{
		Id:             topicID,
		Name:           req.Name,
		QueueDriver:    req.QueueDriver,
		MaxRetryCount:  int64(req.MaxRetryCount),
		RetryIntervals: sql.NullString{String: string(retryIntervalsJSON), Valid: true},
		Status:         "active",
		Description:    sql.NullString{String: req.Description, Valid: req.Description != ""},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	_, err = s.topicsModel.Insert(ctx, topic)
	if err != nil {
		logx.Errorf("insert topic failed: %v", err)
		return nil, fmt.Errorf("create topic failed: %w", err)
	}

	// 转换为响应格式
	return s.convertToTopicResponse(topic)
}

// UpdateTopic 更新Topic
func (s *DefaultTopicService) UpdateTopic(ctx context.Context, id string, req *types.UpdateTopicRequest) (*types.TopicResponse, error) {
	// 查找现有Topic
	existing, err := s.topicsModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("topic not found: %s", id)
		}
		logx.Errorf("find topic failed: %v", err)
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	// 验证重试间隔配置
	if err := validateRetryIntervals(req.RetryIntervals); err != nil {
		return nil, fmt.Errorf("invalid retry intervals: %w", err)
	}

	// 序列化重试间隔
	retryIntervalsJSON, err := json.Marshal(req.RetryIntervals)
	if err != nil {
		return nil, fmt.Errorf("marshal retry intervals failed: %w", err)
	}

	// 更新Topic记录
	existing.MaxRetryCount = int64(req.MaxRetryCount)
	existing.RetryIntervals = sql.NullString{String: string(retryIntervalsJSON), Valid: true}
	existing.Status = req.Status
	existing.Description = sql.NullString{String: req.Description, Valid: req.Description != ""}
	existing.UpdatedAt = time.Now()

	err = s.topicsModel.Update(ctx, existing)
	if err != nil {
		logx.Errorf("update topic failed: %v", err)
		return nil, fmt.Errorf("update topic failed: %w", err)
	}

	// 转换为响应格式
	return s.convertToTopicResponse(existing)
}

// GetTopic 获取Topic详情
func (s *DefaultTopicService) GetTopic(ctx context.Context, id string) (*types.TopicResponse, error) {
	topic, err := s.topicsModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("topic not found: %s", id)
		}
		logx.Errorf("find topic failed: %v", err)
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	return s.convertToTopicResponse(topic)
}

// ListTopics 获取Topic列表
func (s *DefaultTopicService) ListTopics(ctx context.Context, req *types.PageRequest) (*types.ListTopicsResponse, error) {
	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询Topic列表
	topics, total, err := s.topicsModel.FindWithPagination(ctx, offset, pageSize)
	if err != nil {
		logx.Errorf("list topics failed: %v", err)
		return nil, fmt.Errorf("list topics failed: %w", err)
	}

	// 转换为响应格式
	items := make([]types.TopicResponse, 0, len(topics))
	for _, topic := range topics {
		resp, err := s.convertToTopicResponse(topic)
		if err != nil {
			logx.Errorf("convert topic response failed: %v", err)
			continue
		}
		items = append(items, *resp)
	}

	// 计算总页数
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}

	return &types.ListTopicsResponse{
		PageResponse: types.PageResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			Pages:    pages,
		},
		Items: items,
	}, nil
}

// DeleteTopic 删除Topic
func (s *DefaultTopicService) DeleteTopic(ctx context.Context, id string) error {
	// 检查Topic是否存在
	topic, err := s.topicsModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("topic not found: %s", id)
		}
		logx.Errorf("find topic failed: %v", err)
		return fmt.Errorf("find topic failed: %w", err)
	}

	// 检查是否有关联的消费者
	consumers, err := s.consumersModel.FindByTopicId(ctx, id)
	if err != nil {
		logx.Errorf("check topic consumers failed: %v", err)
		return fmt.Errorf("check topic consumers failed: %w", err)
	}

	if len(consumers) > 0 {
		return fmt.Errorf("cannot delete topic with active consumers, found %d consumers", len(consumers))
	}

	// 删除Topic
	err = s.topicsModel.Delete(ctx, id)
	if err != nil {
		logx.Errorf("delete topic failed: %v", err)
		return fmt.Errorf("delete topic failed: %w", err)
	}

	logx.Infof("topic deleted successfully: %s (%s)", topic.Name, id)
	return nil
}

// convertToTopicResponse 转换为Topic响应格式
func (s *DefaultTopicService) convertToTopicResponse(topic *model.Topics) (*types.TopicResponse, error) {
	// 解析重试间隔
	var retryIntervals []int
	if topic.RetryIntervals.Valid && topic.RetryIntervals.String != "" {
		if err := json.Unmarshal([]byte(topic.RetryIntervals.String), &retryIntervals); err != nil {
			logx.Errorf("unmarshal retry intervals failed: %v", err)
			return nil, fmt.Errorf("unmarshal retry intervals failed: %w", err)
		}
	}

	return &types.TopicResponse{
		Id:             topic.Id,
		Name:           topic.Name,
		QueueDriver:    topic.QueueDriver,
		MaxRetryCount:  int(topic.MaxRetryCount),
		RetryIntervals: retryIntervals,
		Status:         topic.Status,
		Description:    topic.Description.String,
		CreatedAt:      topic.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      topic.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// validateRetryIntervals 验证重试间隔配置
func validateRetryIntervals(intervals []int) error {
	if len(intervals) == 0 {
		return fmt.Errorf("retry intervals cannot be empty")
	}

	for i, interval := range intervals {
		if interval <= 0 {
			return fmt.Errorf("retry interval at index %d must be positive, got %d", i, interval)
		}
		if interval > 3600 {
			return fmt.Errorf("retry interval at index %d too large, max 3600 seconds, got %d", i, interval)
		}
	}

	return nil
}

// RegisterConsumer 注册消费者
func (s *DefaultTopicService) RegisterConsumer(ctx context.Context, req *types.RegisterConsumerRequest) (*types.ConsumerResponse, error) {
	// 检查Topic是否存在
	topic, err := s.topicsModel.FindOne(ctx, req.TopicId)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("topic not found: %s", req.TopicId)
		}
		logx.Errorf("find topic failed: %v", err)
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	// 检查Topic状态
	if topic.Status != "active" {
		return nil, fmt.Errorf("topic is not active: %s", topic.Status)
	}

	// 验证回调URL格式（这里可以添加更详细的URL验证）
	if req.CallbackUrl == "" {
		return nil, fmt.Errorf("callback URL is required")
	}

	// 序列化Headers
	var headersJSON sql.NullString
	if len(req.Headers) > 0 {
		headersBytes, err := json.Marshal(req.Headers)
		if err != nil {
			return nil, fmt.Errorf("marshal headers failed: %w", err)
		}
		headersJSON = sql.NullString{String: string(headersBytes), Valid: true}
	}

	// 创建Consumer记录
	consumerID := uuid.New().String()
	consumer := &model.Consumers{
		Id:          consumerID,
		TopicId:     req.TopicId,
		Name:        req.Name,
		CallbackUrl: req.CallbackUrl,
		Headers:     headersJSON,
		Timeout:     int64(req.Timeout),
		Status:      "active",
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = s.consumersModel.Insert(ctx, consumer)
	if err != nil {
		logx.Errorf("insert consumer failed: %v", err)
		return nil, fmt.Errorf("register consumer failed: %w", err)
	}

	// 转换为响应格式
	return s.convertToConsumerResponse(consumer)
}

// UpdateConsumer 更新消费者
func (s *DefaultTopicService) UpdateConsumer(ctx context.Context, id string, req *types.UpdateConsumerRequest) (*types.ConsumerResponse, error) {
	// 查找现有Consumer
	existing, err := s.consumersModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("consumer not found: %s", id)
		}
		logx.Errorf("find consumer failed: %v", err)
		return nil, fmt.Errorf("find consumer failed: %w", err)
	}

	// 验证回调URL格式
	if req.CallbackUrl == "" {
		return nil, fmt.Errorf("callback URL is required")
	}

	// 序列化Headers
	var headersJSON sql.NullString
	if len(req.Headers) > 0 {
		headersBytes, err := json.Marshal(req.Headers)
		if err != nil {
			return nil, fmt.Errorf("marshal headers failed: %w", err)
		}
		headersJSON = sql.NullString{String: string(headersBytes), Valid: true}
	}

	// 更新Consumer记录
	existing.CallbackUrl = req.CallbackUrl
	existing.Headers = headersJSON
	existing.Timeout = int64(req.Timeout)
	existing.Status = req.Status
	existing.Description = sql.NullString{String: req.Description, Valid: req.Description != ""}
	existing.UpdatedAt = time.Now()

	err = s.consumersModel.Update(ctx, existing)
	if err != nil {
		logx.Errorf("update consumer failed: %v", err)
		return nil, fmt.Errorf("update consumer failed: %w", err)
	}

	// 转换为响应格式
	return s.convertToConsumerResponse(existing)
}

// GetConsumer 获取消费者详情
func (s *DefaultTopicService) GetConsumer(ctx context.Context, id string) (*types.ConsumerResponse, error) {
	consumer, err := s.consumersModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("consumer not found: %s", id)
		}
		logx.Errorf("find consumer failed: %v", err)
		return nil, fmt.Errorf("find consumer failed: %w", err)
	}

	return s.convertToConsumerResponse(consumer)
}

// ListConsumers 获取消费者列表
func (s *DefaultTopicService) ListConsumers(ctx context.Context, req *types.PageRequest) (*types.ListConsumersResponse, error) {
	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询Consumer列表
	consumers, total, err := s.consumersModel.FindWithPagination(ctx, offset, pageSize)
	if err != nil {
		logx.Errorf("list consumers failed: %v", err)
		return nil, fmt.Errorf("list consumers failed: %w", err)
	}

	// 转换为响应格式
	items := make([]types.ConsumerResponse, 0, len(consumers))
	for _, consumer := range consumers {
		resp, err := s.convertToConsumerResponse(consumer)
		if err != nil {
			logx.Errorf("convert consumer response failed: %v", err)
			continue
		}
		items = append(items, *resp)
	}

	// 计算总页数
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}

	return &types.ListConsumersResponse{
		PageResponse: types.PageResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			Pages:    pages,
		},
		Items: items,
	}, nil
}

// UnregisterConsumer 注销消费者
func (s *DefaultTopicService) UnregisterConsumer(ctx context.Context, id string) error {
	// 检查Consumer是否存在
	consumer, err := s.consumersModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("consumer not found: %s", id)
		}
		logx.Errorf("find consumer failed: %v", err)
		return fmt.Errorf("find consumer failed: %w", err)
	}

	// 删除Consumer
	err = s.consumersModel.Delete(ctx, id)
	if err != nil {
		logx.Errorf("delete consumer failed: %v", err)
		return fmt.Errorf("unregister consumer failed: %w", err)
	}

	logx.Infof("consumer unregistered successfully: %s (%s)", consumer.Name, id)
	return nil
}

// GetTopicConsumers 获取Topic的消费者列表
func (s *DefaultTopicService) GetTopicConsumers(ctx context.Context, topicID string, req *types.PageRequest) (*types.ListConsumersResponse, error) {
	// 检查Topic是否存在
	_, err := s.topicsModel.FindOne(ctx, topicID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("topic not found: %s", topicID)
		}
		logx.Errorf("find topic failed: %v", err)
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询Topic的Consumer列表
	consumers, total, err := s.consumersModel.FindByTopicIdWithPagination(ctx, topicID, offset, pageSize)
	if err != nil {
		logx.Errorf("list topic consumers failed: %v", err)
		return nil, fmt.Errorf("list topic consumers failed: %w", err)
	}

	// 转换为响应格式
	items := make([]types.ConsumerResponse, 0, len(consumers))
	for _, consumer := range consumers {
		resp, err := s.convertToConsumerResponse(consumer)
		if err != nil {
			logx.Errorf("convert consumer response failed: %v", err)
			continue
		}
		items = append(items, *resp)
	}

	// 计算总页数
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}

	return &types.ListConsumersResponse{
		PageResponse: types.PageResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
			Pages:    pages,
		},
		Items: items,
	}, nil
}

// convertToConsumerResponse 转换为Consumer响应格式
func (s *DefaultTopicService) convertToConsumerResponse(consumer *model.Consumers) (*types.ConsumerResponse, error) {
	// 解析Headers
	var headers map[string]string
	if consumer.Headers.Valid && consumer.Headers.String != "" {
		if err := json.Unmarshal([]byte(consumer.Headers.String), &headers); err != nil {
			logx.Errorf("unmarshal headers failed: %v", err)
			return nil, fmt.Errorf("unmarshal headers failed: %w", err)
		}
	}

	return &types.ConsumerResponse{
		Id:          consumer.Id,
		TopicId:     consumer.TopicId,
		Name:        consumer.Name,
		CallbackUrl: consumer.CallbackUrl,
		Headers:     headers,
		Timeout:     int(consumer.Timeout),
		Status:      consumer.Status,
		Description: consumer.Description.String,
		CreatedAt:   consumer.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   consumer.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// contains 检查切片是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
