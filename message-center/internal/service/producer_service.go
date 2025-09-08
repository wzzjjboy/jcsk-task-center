package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"message-center/driver"
	"message-center/internal/logger"
	"message-center/internal/model"
	"message-center/internal/monitor"
	"message-center/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// DefaultProducerService 生产者服务默认实现
type DefaultProducerService struct {
	topicsModel      model.TopicsModel
	messagesModel    model.MessagesModel
	driverFactory    driver.QueueDriverFactory
	metricsCollector monitor.MetricsCollector
	alertManager     monitor.AlertManager
	enhancedLogger   *logger.EnhancedLogger
}

// NewProducerService 创建生产者服务
func NewProducerService(topicsModel model.TopicsModel, messagesModel model.MessagesModel, driverFactory driver.QueueDriverFactory) ProducerService {
	return &DefaultProducerService{
		topicsModel:      topicsModel,
		messagesModel:    messagesModel,
		driverFactory:    driverFactory,
		metricsCollector: monitor.NewMetricsCollector(),
		alertManager:     monitor.NewAlertManager(),
		enhancedLogger:   logger.ProducerEnhancedLogger,
	}
}

// NewProducerServiceWithMonitoring 创建带监控的生产者服务
func NewProducerServiceWithMonitoring(
	topicsModel model.TopicsModel,
	messagesModel model.MessagesModel,
	driverFactory driver.QueueDriverFactory,
	metricsCollector monitor.MetricsCollector,
	alertManager monitor.AlertManager,
) ProducerService {
	return &DefaultProducerService{
		topicsModel:      topicsModel,
		messagesModel:    messagesModel,
		driverFactory:    driverFactory,
		metricsCollector: metricsCollector,
		alertManager:     alertManager,
		enhancedLogger:   logger.ProducerEnhancedLogger,
	}
}

// PublishMessage 发布消息
func (s *DefaultProducerService) PublishMessage(ctx context.Context, req *types.PublishMessageRequest) (*types.PublishMessageResponse, error) {
	startTime := time.Now()
	var success bool
	defer func() {
		duration := time.Since(startTime)
		if s.metricsCollector != nil {
			s.metricsCollector.RecordMessageProduced(req.TopicName, success, duration)
		}

		// 记录性能日志
		perfLog := &logger.PerformanceLog{
			Operation: "publish_message",
			Duration:  duration,
			Status:    "success",
			Metadata: map[string]interface{}{
				"topic_name": req.TopicName,
				"success":    success,
			},
			Threshold: logger.GetPerformanceThreshold("message"),
		}
		if !success {
			perfLog.Status = "failed"
		}
		s.enhancedLogger.LogPerformance(ctx, perfLog)
	}()

	s.enhancedLogger.Info(ctx, "PublishMessage started", "topic_name", req.TopicName, "trace_id", req.TraceId)

	// 验证请求参数
	if err := s.validatePublishRequest(req); err != nil {
		s.recordError("validation_error", req.TopicName, err.Error())
		s.enhancedLogger.Error(ctx, "Validation failed", err, "topic_name", req.TopicName)
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 查找Topic
	topic, err := s.topicsModel.FindOneByName(ctx, req.TopicName)
	if err != nil {
		if err == model.ErrNotFound {
			s.recordError("topic_not_found", req.TopicName, err.Error())
			s.enhancedLogger.Error(ctx, "Topic not found", err, "topic_name", req.TopicName)
			return nil, fmt.Errorf("topic not found: %s", req.TopicName)
		}
		logx.Errorf("find topic failed: %v", err)
		s.recordError("database_error", req.TopicName, err.Error())
		s.enhancedLogger.Error(ctx, "Database error", err, "topic_name", req.TopicName, "operation", "find_topic")
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	// 检查Topic状态
	if topic.Status != "active" {
		s.recordError("topic_inactive", req.TopicName, fmt.Sprintf("status: %s", topic.Status))
		s.enhancedLogger.Warn(ctx, "Topic is not active", "topic_name", req.TopicName, "status", topic.Status)
		return nil, fmt.Errorf("topic is not active: %s", topic.Status)
	}

	// 生成消息ID
	messageID := uuid.New().String()

	// 生成TraceID（如果没有提供）
	traceID := req.TraceId
	if traceID == "" {
		traceID = uuid.New().String()
	}

	// 创建消息对象
	message := &driver.Message{
		ID:        messageID,
		TopicName: req.TopicName,
		Content:   req.Content,
		Headers:   req.Headers,
		Timestamp: time.Now(),
	}

	// 添加系统Headers
	if message.Headers == nil {
		message.Headers = make(map[string]string)
	}
	message.Headers["trace_id"] = traceID
	message.Headers["message_id"] = messageID
	message.Headers["topic_name"] = req.TopicName
	message.Headers["timestamp"] = message.Timestamp.Format(time.RFC3339)

	// 记录消息流转日志
	flowLog := &logger.MessageFlowLog{
		MessageID: messageID,
		TopicName: req.TopicName,
		Stage:     "produce",
		Status:    "pending",
		Duration:  0,
		Metadata: map[string]interface{}{
			"content_size":  len(req.Content),
			"headers_count": len(req.Headers),
		},
	}
	s.enhancedLogger.LogMessageFlow(ctx, flowLog)

	// 使用重试机制发布消息
	err = s.publishWithRetry(ctx, topic, message, 3)
	if err != nil {
		s.recordError("publish_failed", req.TopicName, err.Error())
		s.triggerAlert("publish_failure", req.TopicName, err.Error())

		// 更新消息流转日志
		flowLog.Status = "failed"
		flowLog.Duration = time.Since(startTime)
		flowLog.ErrorMsg = err.Error()
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		s.enhancedLogger.Error(ctx, "Publish message failed", err, "message_id", messageID, "topic_name", req.TopicName)
		return nil, fmt.Errorf("publish message failed: %w", err)
	}

	// 记录消息到数据库
	err = s.recordMessage(ctx, topic, message, traceID)
	if err != nil {
		logx.Errorf("record message to database failed: %v", err)
		s.recordError("database_record_failed", req.TopicName, err.Error())
		s.enhancedLogger.Error(ctx, "Record message to database failed", err, "message_id", messageID, "topic_name", req.TopicName)
		// 这里不返回错误，因为消息已经发送到队列
		// 只记录日志，后续可以通过监控发现问题
	}

	success = true

	// 更新消息流转日志
	flowLog.Status = "success"
	flowLog.Duration = time.Since(startTime)
	s.enhancedLogger.LogMessageFlow(ctx, flowLog)

	s.enhancedLogger.Info(ctx, "Message published successfully", "message_id", messageID, "topic_name", req.TopicName, "trace_id", traceID)

	return &types.PublishMessageResponse{
		MessageId: messageID,
		Status:    "success",
		Message:   "Message published successfully",
	}, nil
}

// GetQueueStatus 获取队列状态
func (s *DefaultProducerService) GetQueueStatus(ctx context.Context, topicName string) (*driver.QueueStatus, error) {
	// 查找Topic
	topic, err := s.topicsModel.FindOneByName(ctx, topicName)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, fmt.Errorf("topic not found: %s", topicName)
		}
		logx.Errorf("find topic failed: %v", err)
		return nil, fmt.Errorf("find topic failed: %w", err)
	}

	// 创建队列驱动配置
	driverConfig := &driver.QueueDriverConfig{
		DriverType: topic.QueueDriver,
		Config:     s.buildDriverConfig(topic),
	}

	// 创建队列驱动
	queueDriver, err := s.driverFactory.CreateDriver(driverConfig)
	if err != nil {
		logx.Errorf("create queue driver failed: %v", err)
		return nil, fmt.Errorf("create queue driver failed: %w", err)
	}
	defer queueDriver.Close()

	// 获取队列状态
	status, err := queueDriver.GetQueueStatus(ctx, topicName)
	if err != nil {
		logx.Errorf("get queue status failed: %v", err)
		return nil, fmt.Errorf("get queue status failed: %w", err)
	}

	return status, nil
}

// validatePublishRequest 验证发布请求
func (s *DefaultProducerService) validatePublishRequest(req *types.PublishMessageRequest) error {
	if req.TopicName == "" {
		return fmt.Errorf("topic_name is required")
	}
	if req.Content == "" {
		return fmt.Errorf("content is required")
	}

	// 验证Topic名称格式
	if err := s.validateTopicName(req.TopicName); err != nil {
		return fmt.Errorf("invalid topic_name: %w", err)
	}

	// 验证消息内容长度
	if len(req.Content) > 1024*1024 { // 1MB限制
		return fmt.Errorf("content too large, max 1MB allowed")
	}

	// 验证Headers
	if err := s.validateHeaders(req.Headers); err != nil {
		return fmt.Errorf("invalid headers: %w", err)
	}

	return nil
}

// validateTopicName 验证Topic名称格式
func (s *DefaultProducerService) validateTopicName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("topic name cannot be empty")
	}
	if len(name) > 100 {
		return fmt.Errorf("topic name too long, max 100 characters")
	}

	// 检查字符是否合法（字母、数字、下划线、连字符）
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '-') {
			return fmt.Errorf("topic name contains invalid character: %c", char)
		}
	}

	// 不能以数字开头
	if name[0] >= '0' && name[0] <= '9' {
		return fmt.Errorf("topic name cannot start with a number")
	}

	return nil
}

// validateHeaders 验证Headers
func (s *DefaultProducerService) validateHeaders(headers map[string]string) error {
	if len(headers) > 50 {
		return fmt.Errorf("too many headers, max 50 allowed")
	}

	for key, value := range headers {
		if len(key) == 0 {
			return fmt.Errorf("header key cannot be empty")
		}
		if len(key) > 100 {
			return fmt.Errorf("header key too long, max 100 characters: %s", key)
		}
		if len(value) > 1000 {
			return fmt.Errorf("header value too long, max 1000 characters: %s", key)
		}

		// 检查是否是系统保留的Header
		if s.isSystemHeader(key) {
			return fmt.Errorf("header key is reserved by system: %s", key)
		}
	}

	return nil
}

// isSystemHeader 检查是否是系统保留的Header
func (s *DefaultProducerService) isSystemHeader(key string) bool {
	systemHeaders := []string{
		"trace_id", "message_id", "topic_name", "timestamp",
		"retry_count", "retry_at", "original_message_id",
	}

	lowerKey := strings.ToLower(key)
	for _, sysHeader := range systemHeaders {
		if lowerKey == sysHeader {
			return true
		}
	}

	return false
}

// buildDriverConfig 构建驱动配置
func (s *DefaultProducerService) buildDriverConfig(topic *model.Topics) map[string]interface{} {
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

// recordMessage 记录消息到数据库
func (s *DefaultProducerService) recordMessage(ctx context.Context, topic *model.Topics, message *driver.Message, traceID string) error {
	// 序列化Headers
	var headersJSON sql.NullString
	if len(message.Headers) > 0 {
		headersBytes, err := json.Marshal(message.Headers)
		if err != nil {
			logx.Errorf("marshal message headers failed: %v", err)
			return fmt.Errorf("marshal headers failed: %w", err)
		}
		headersJSON = sql.NullString{String: string(headersBytes), Valid: true}
	}

	// 创建消息记录
	messageRecord := &model.Messages{
		Id:        message.ID,
		TopicId:   topic.Id,
		Content:   message.Content,
		Headers:   headersJSON,
		TraceId:   sql.NullString{String: traceID, Valid: traceID != ""},
		Source:    sql.NullString{String: "producer", Valid: true},
		CreatedAt: time.Now(),
	}

	// 插入数据库
	_, err := s.messagesModel.Insert(ctx, messageRecord)
	if err != nil {
		logx.Errorf("insert message record failed: %v", err)
		return fmt.Errorf("insert message record failed: %w", err)
	}

	logx.Infof("message recorded to database: topic=%s, message_id=%s, trace_id=%s",
		topic.Name, message.ID, traceID)

	return nil
}

// publishWithRetry 使用重试机制发布消息
func (s *DefaultProducerService) publishWithRetry(ctx context.Context, topic *model.Topics, message *driver.Message, maxRetries int) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 创建队列驱动配置
		driverConfig := &driver.QueueDriverConfig{
			DriverType: topic.QueueDriver,
			Config:     s.buildDriverConfig(topic),
		}

		// 记录连接尝试
		connStartTime := time.Now()
		queueDriver, err := s.driverFactory.CreateDriver(driverConfig)
		connDuration := time.Since(connStartTime)

		if s.metricsCollector != nil {
			s.metricsCollector.RecordQueueConnection(topic.QueueDriver, err == nil, connDuration)
		}

		if err != nil {
			lastErr = fmt.Errorf("create queue driver failed (attempt %d/%d): %w", attempt+1, maxRetries+1, err)
			logx.Errorf("%v", lastErr)

			if attempt < maxRetries {
				// 指数退避重试
				backoff := time.Duration(attempt+1) * time.Second
				logx.Infof("retrying in %v...", backoff)
				time.Sleep(backoff)
				continue
			}
			return lastErr
		}

		// 发送消息到队列
		err = queueDriver.Publish(ctx, message.TopicName, message)
		queueDriver.Close()

		if err != nil {
			lastErr = fmt.Errorf("publish message failed (attempt %d/%d): %w", attempt+1, maxRetries+1, err)
			logx.Errorf("%v", lastErr)

			if attempt < maxRetries {
				// 指数退避重试
				backoff := time.Duration(attempt+1) * time.Second
				logx.Infof("retrying in %v...", backoff)
				time.Sleep(backoff)
				continue
			}
			return lastErr
		}

		// 成功发布
		if attempt > 0 {
			logx.Infof("message published successfully after %d retries", attempt)
		}
		return nil
	}

	return lastErr
}

// recordError 记录错误指标
func (s *DefaultProducerService) recordError(errorType string, topicName string, details string) {
	if s.metricsCollector != nil {
		s.metricsCollector.RecordError(errorType, topicName, details)
	}
}

// triggerAlert 触发告警
func (s *DefaultProducerService) triggerAlert(alertType string, topicName string, details string) {
	if s.alertManager != nil {
		alert := &monitor.Alert{
			Level:     monitor.AlertLevelWarning,
			Title:     fmt.Sprintf("Producer %s", alertType),
			Message:   details,
			TopicName: topicName,
			Metadata: map[string]interface{}{
				"alert_type": alertType,
				"service":    "producer",
			},
		}

		if err := s.alertManager.TriggerAlert(alert); err != nil {
			logx.Errorf("trigger alert failed: %v", err)
		}
	}
}
