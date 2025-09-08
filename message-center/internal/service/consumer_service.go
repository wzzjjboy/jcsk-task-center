package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"message-center/internal/logger"
	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// DefaultConsumerService Consumer管理服务默认实现
type DefaultConsumerService struct {
	topicsModel    model.TopicsModel
	consumersModel model.ConsumersModel
	enhancedLogger *logger.EnhancedLogger
}

// NewConsumerService 创建Consumer服务
func NewConsumerService(topicsModel model.TopicsModel, consumersModel model.ConsumersModel) *DefaultConsumerService {
	return &DefaultConsumerService{
		topicsModel:    topicsModel,
		consumersModel: consumersModel,
		enhancedLogger: logger.ConsumerEnhancedLogger,
	}
}

// RegisterConsumer 注册消费者
func (s *DefaultConsumerService) RegisterConsumer(ctx context.Context, req *types.RegisterConsumerRequest) (*types.ConsumerResponse, error) {
	startTime := time.Now()
	s.enhancedLogger.Info(ctx, "RegisterConsumer started", "topic_id", req.TopicId, "consumer_name", req.Name)

	// 验证请求参数
	if err := s.validateRegisterRequest(req); err != nil {
		s.enhancedLogger.Error(ctx, "Validation failed", err, "topic_id", req.TopicId, "consumer_name", req.Name)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 检查Topic是否存在且活跃
	topic, err := s.topicsModel.FindOne(ctx, req.TopicId)
	if err != nil {
		if err == model.ErrNotFound {
			s.enhancedLogger.Error(ctx, "Topic not found", err, "topic_id", req.TopicId)
			return nil, fmt.Errorf("topic not found: %s", req.TopicId)
		}
		logx.Errorf("find topic failed: %v", err)
		s.enhancedLogger.Error(ctx, "Database error", err, "topic_id", req.TopicId, "operation", "find_topic")
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	if topic.Status != "active" {
		s.enhancedLogger.Warn(ctx, "Topic is not active", "topic_id", req.TopicId, "status", topic.Status)
		return nil, fmt.Errorf("topic is not active: %s", topic.Status)
	}

	// 检查消费者名称在该Topic下是否唯一
	if err := s.checkConsumerNameUnique(ctx, req.TopicId, req.Name); err != nil {
		s.enhancedLogger.Error(ctx, "Consumer name not unique", err, "topic_id", req.TopicId, "consumer_name", req.Name)
		return nil, err
	}

	// 序列化Headers
	var headersJSON sql.NullString
	if len(req.Headers) > 0 {
		headersBytes, err := json.Marshal(req.Headers)
		if err != nil {
			s.enhancedLogger.Error(ctx, "Marshal headers failed", err, "topic_id", req.TopicId, "consumer_name", req.Name)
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
		s.enhancedLogger.Error(ctx, "Insert consumer failed", err, "consumer_id", consumerID, "topic_id", req.TopicId)
		return nil, fmt.Errorf("register consumer failed: %w", err)
	}

	// 记录审计日志
	auditLog := &logger.AuditLog{
		UserID:     "system", // 可以从上下文中获取实际用户ID
		Action:     "register_consumer",
		Resource:   "consumer",
		ResourceID: consumerID,
		Result:     "success",
		Changes: map[string]interface{}{
			"consumer_id":   consumerID,
			"topic_id":      req.TopicId,
			"consumer_name": req.Name,
			"callback_url":  req.CallbackUrl,
			"timeout":       req.Timeout,
		},
	}
	s.enhancedLogger.LogAudit(ctx, auditLog)

	// 记录性能日志
	duration := time.Since(startTime)
	perfLog := &logger.PerformanceLog{
		Operation: "register_consumer",
		Duration:  duration,
		Status:    "success",
		Metadata: map[string]interface{}{
			"consumer_id": consumerID,
			"topic_id":    req.TopicId,
		},
		Threshold: logger.GetPerformanceThreshold("database"),
	}
	s.enhancedLogger.LogPerformance(ctx, perfLog)

	s.enhancedLogger.Info(ctx, "Consumer registered successfully", "consumer_id", consumerID, "consumer_name", consumer.Name, "topic_id", req.TopicId)

	// 转换为响应格式
	return s.convertToConsumerResponse(consumer)
}

// UpdateConsumer 更新消费者
func (s *DefaultConsumerService) UpdateConsumer(ctx context.Context, id string, req *types.UpdateConsumerRequest) (*types.ConsumerResponse, error) {
	// 验证请求参数
	if err := s.validateUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 查找现有Consumer
	existing, err := s.consumersModel.FindOne(ctx, id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("consumer not found: %s", id)
		}
		logx.Errorf("find consumer failed: %v", err)
		return nil, fmt.Errorf("find consumer failed: %w", err)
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

	logx.Infof("consumer updated successfully: %s (%s)", existing.Name, id)

	// 转换为响应格式
	return s.convertToConsumerResponse(existing)
}

// GetConsumer 获取消费者详情
func (s *DefaultConsumerService) GetConsumer(ctx context.Context, id string) (*types.ConsumerResponse, error) {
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
func (s *DefaultConsumerService) ListConsumers(ctx context.Context, req *types.PageRequest) (*types.ListConsumersResponse, error) {
	// 设置默认分页参数
	page, pageSize, offset := s.normalizePagination(req.Page, req.PageSize)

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
func (s *DefaultConsumerService) UnregisterConsumer(ctx context.Context, id string) error {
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
func (s *DefaultConsumerService) GetTopicConsumers(ctx context.Context, topicID string, req *types.PageRequest) (*types.ListConsumersResponse, error) {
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
	page, pageSize, offset := s.normalizePagination(req.Page, req.PageSize)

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

// validateRegisterRequest 验证注册请求
func (s *DefaultConsumerService) validateRegisterRequest(req *types.RegisterConsumerRequest) error {
	if req.TopicId == "" {
		return fmt.Errorf("topic_id is required")
	}
	if req.Name == "" {
		return fmt.Errorf("name is required")
	}
	if req.CallbackUrl == "" {
		return fmt.Errorf("callback_url is required")
	}
	if req.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if req.Timeout > 300 {
		return fmt.Errorf("timeout too large, max 300 seconds")
	}

	// 验证URL格式
	if err := s.validateURL(req.CallbackUrl); err != nil {
		return fmt.Errorf("invalid callback_url: %w", err)
	}

	return nil
}

// validateUpdateRequest 验证更新请求
func (s *DefaultConsumerService) validateUpdateRequest(req *types.UpdateConsumerRequest) error {
	if req.CallbackUrl == "" {
		return fmt.Errorf("callback_url is required")
	}
	if req.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if req.Timeout > 300 {
		return fmt.Errorf("timeout too large, max 300 seconds")
	}
	if req.Status != "active" && req.Status != "inactive" {
		return fmt.Errorf("status must be 'active' or 'inactive'")
	}

	// 验证URL格式
	if err := s.validateURL(req.CallbackUrl); err != nil {
		return fmt.Errorf("invalid callback_url: %w", err)
	}

	return nil
}

// validateURL 验证URL格式
func (s *DefaultConsumerService) validateURL(urlStr string) error {
	u, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("parse URL failed: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https")
	}

	if u.Host == "" {
		return fmt.Errorf("URL host is required")
	}

	return nil
}

// checkConsumerNameUnique 检查消费者名称在Topic下是否唯一
func (s *DefaultConsumerService) checkConsumerNameUnique(ctx context.Context, topicID, name string) error {
	consumers, err := s.consumersModel.FindByTopicId(ctx, topicID)
	if err != nil {
		logx.Errorf("find consumers by topic_id failed: %v", err)
		return fmt.Errorf("check consumer name uniqueness failed: %w", err)
	}

	for _, consumer := range consumers {
		if strings.EqualFold(consumer.Name, name) {
			return fmt.Errorf("consumer name already exists in topic: %s", name)
		}
	}

	return nil
}

// normalizePagination 标准化分页参数
func (s *DefaultConsumerService) normalizePagination(page, pageSize int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	return page, pageSize, offset
}

// convertToConsumerResponse 转换为Consumer响应格式
func (s *DefaultConsumerService) convertToConsumerResponse(consumer *model.Consumers) (*types.ConsumerResponse, error) {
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
