package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"message-center/driver"
	"message-center/internal/errors"
	"message-center/internal/logger"
	"message-center/internal/model"
	"message-center/internal/monitor"
	"message-center/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// DefaultMessageConsumerService 消息消费服务默认实现
type DefaultMessageConsumerService struct {
	topicsModel               model.TopicsModel
	consumersModel            model.ConsumersModel
	messagesModel             model.MessagesModel
	messageProcessStatusModel model.MessageProcessStatusModel
	messageLogsModel          model.MessageLogsModel
	driverFactory             driver.QueueDriverFactory
	metricsCollector          monitor.MetricsCollector
	alertManager              monitor.AlertManager
	httpCallbackService       *HTTPCallbackService
	ackControlService         AckControlService
	enhancedLogger            *logger.EnhancedLogger

	// 运行中的消费者
	runningConsumers map[string]context.CancelFunc
	mu               sync.RWMutex
}

// NewMessageConsumerService 创建消息消费服务
func NewMessageConsumerService(
	topicsModel model.TopicsModel,
	consumersModel model.ConsumersModel,
	messagesModel model.MessagesModel,
	messageProcessStatusModel model.MessageProcessStatusModel,
	messageLogsModel model.MessageLogsModel,
	driverFactory driver.QueueDriverFactory,
) ConsumerService {
	ackControlService := NewAckControlService(topicsModel, messageProcessStatusModel, messageLogsModel, driverFactory)

	return &DefaultMessageConsumerService{
		topicsModel:               topicsModel,
		consumersModel:            consumersModel,
		messagesModel:             messagesModel,
		messageProcessStatusModel: messageProcessStatusModel,
		messageLogsModel:          messageLogsModel,
		driverFactory:             driverFactory,
		metricsCollector:          monitor.NewMetricsCollector(),
		alertManager:              monitor.NewAlertManager(),
		httpCallbackService:       NewHTTPCallbackService(),
		ackControlService:         ackControlService,
		runningConsumers:          make(map[string]context.CancelFunc),
		enhancedLogger:            logger.MessageEnhancedLogger,
	}
}

// NewMessageConsumerServiceWithMonitoring 创建带监控的消息消费服务
func NewMessageConsumerServiceWithMonitoring(
	topicsModel model.TopicsModel,
	consumersModel model.ConsumersModel,
	messagesModel model.MessagesModel,
	messageProcessStatusModel model.MessageProcessStatusModel,
	messageLogsModel model.MessageLogsModel,
	driverFactory driver.QueueDriverFactory,
	metricsCollector monitor.MetricsCollector,
	alertManager monitor.AlertManager,
) ConsumerService {
	ackControlService := NewAckControlService(topicsModel, messageProcessStatusModel, messageLogsModel, driverFactory)

	return &DefaultMessageConsumerService{
		topicsModel:               topicsModel,
		consumersModel:            consumersModel,
		messagesModel:             messagesModel,
		messageProcessStatusModel: messageProcessStatusModel,
		messageLogsModel:          messageLogsModel,
		driverFactory:             driverFactory,
		metricsCollector:          metricsCollector,
		alertManager:              alertManager,
		httpCallbackService:       NewHTTPCallbackService(),
		ackControlService:         ackControlService,
		runningConsumers:          make(map[string]context.CancelFunc),
		enhancedLogger:            logger.MessageEnhancedLogger,
	}
}

// StartTopicConsumer 启动Topic消费者
func (s *DefaultMessageConsumerService) StartTopicConsumer(ctx context.Context, topicName string) error {
	// 检查Topic是否存在且活跃
	topic, err := s.topicsModel.FindOneByName(ctx, topicName)
	if err != nil {
		if err == model.ErrNotFound {
			return errors.TopicNotFoundError(topicName)
		}
		logx.Errorf("find topic failed: %v", err)
		return errors.WrapError(err, errors.ErrCodeTopicNotFound, "find topic failed")
	}

	if topic.Status != "active" {
		return errors.NewBusinessError(errors.ErrCodeTopicInactive, "topic is not active", "status: "+topic.Status)
	}

	// 检查是否已经在运行
	s.mu.RLock()
	if _, exists := s.runningConsumers[topicName]; exists {
		s.mu.RUnlock()
		return errors.NewBusinessError(errors.ErrCodeConsumerAlreadyRunning, "topic consumer already running", "topic: "+topicName)
	}
	s.mu.RUnlock()

	// 创建队列驱动
	driverConfig := &driver.QueueDriverConfig{
		DriverType: topic.QueueDriver,
		Config:     s.buildDriverConfig(topic),
	}

	queueDriver, err := s.driverFactory.CreateDriver(driverConfig)
	if err != nil {
		logx.Errorf("create queue driver failed: %v", err)
		return errors.WrapError(err, errors.ErrCodeQueueDriverNotFound, "create queue driver failed")
	}

	// 创建消费者上下文
	consumerCtx, cancel := context.WithCancel(ctx)

	// 保存取消函数
	s.mu.Lock()
	s.runningConsumers[topicName] = cancel
	s.mu.Unlock()

	// 启动消费者
	go func() {
		defer func() {
			queueDriver.Close()
			s.mu.Lock()
			delete(s.runningConsumers, topicName)
			s.mu.Unlock()
			logx.Infof("topic consumer stopped: %s", topicName)
		}()

		logx.Infof("starting topic consumer: %s", topicName)

		// 订阅消息
		err := queueDriver.Subscribe(consumerCtx, topicName, func(ctx context.Context, message *driver.Message) error {
			return s.HandleTopicMessage(ctx, topicName, message)
		})

		if err != nil {
			logx.Errorf("subscribe to topic failed: %s, error: %v", topicName, err)
			s.recordError("subscribe_failed", topicName, err.Error())
		}
	}()

	logx.Infof("topic consumer started: %s", topicName)
	return nil
}

// HandleTopicMessage 处理Topic消息
func (s *DefaultMessageConsumerService) HandleTopicMessage(ctx context.Context, topicName string, message *driver.Message) error {
	startTime := time.Now()
	var success bool
	defer func() {
		duration := time.Since(startTime)
		if s.metricsCollector != nil {
			s.metricsCollector.RecordMessageConsumed(topicName, "system", success, duration)
		}

		// 记录性能日志
		perfLog := &logger.PerformanceLog{
			Operation: "handle_topic_message",
			Duration:  duration,
			Status:    "success",
			Metadata: map[string]interface{}{
				"topic_name": topicName,
				"message_id": message.ID,
				"success":    success,
			},
			Threshold: logger.GetPerformanceThreshold("message"),
		}
		if !success {
			perfLog.Status = "failed"
		}
		s.enhancedLogger.LogPerformance(ctx, perfLog)
	}()

	// 记录消息流转日志
	flowLog := &logger.MessageFlowLog{
		MessageID: message.ID,
		TopicName: topicName,
		Stage:     "consume",
		Status:    "pending",
		Duration:  0,
		Metadata: map[string]interface{}{
			"content_size": len(message.Content),
			"headers":      message.Headers,
		},
	}
	s.enhancedLogger.LogMessageFlow(ctx, flowLog)

	s.enhancedLogger.Info(ctx, "Handling message started", "message_id", message.ID, "topic_name", topicName)

	// 查找Topic
	topic, err := s.topicsModel.FindOneByName(ctx, topicName)
	if err != nil {
		logx.Errorf("find topic failed: %v", err)
		s.recordError("topic_not_found", topicName, err.Error())
		s.enhancedLogger.Error(ctx, "Find topic failed", err, "topic_name", topicName, "message_id", message.ID)

		// 更新流转日志
		flowLog.Status = "failed"
		flowLog.Duration = time.Since(startTime)
		flowLog.ErrorMsg = err.Error()
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		return fmt.Errorf("find topic failed: %w", err)
	}

	// 获取Topic的所有活跃消费者
	consumers, err := s.consumersModel.FindByTopicId(ctx, topic.Id)
	if err != nil {
		logx.Errorf("find consumers failed: %v", err)
		s.recordError("find_consumers_failed", topicName, err.Error())
		s.enhancedLogger.Error(ctx, "Find consumers failed", err, "topic_id", topic.Id, "message_id", message.ID)

		// 更新流转日志
		flowLog.Status = "failed"
		flowLog.Duration = time.Since(startTime)
		flowLog.ErrorMsg = err.Error()
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		return fmt.Errorf("find consumers failed: %w", err)
	}

	// 过滤活跃的消费者
	activeConsumers := make([]*model.Consumers, 0)
	for _, consumer := range consumers {
		if consumer.Status == "active" {
			activeConsumers = append(activeConsumers, consumer)
		}
	}

	if len(activeConsumers) == 0 {
		s.enhancedLogger.Info(ctx, "No active consumers for topic", "topic_name", topicName, "message_id", message.ID)
		// 没有活跃消费者，直接ACK
		success = true

		// 更新流转日志
		flowLog.Status = "success"
		flowLog.Duration = time.Since(startTime)
		flowLog.Metadata["no_consumers"] = true
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		return nil
	}

	s.enhancedLogger.Info(ctx, "Found active consumers", "count", len(activeConsumers), "topic_name", topicName, "message_id", message.ID)

	// 创建或更新消息处理状态
	err = s.createOrUpdateMessageProcessStatus(ctx, message.ID, topic.Id, int64(len(activeConsumers)))
	if err != nil {
		logx.Errorf("create message process status failed: %v", err)
		s.recordError("create_status_failed", topicName, err.Error())
		s.enhancedLogger.Error(ctx, "Create message process status failed", err, "message_id", message.ID)

		// 更新流转日志
		flowLog.Status = "failed"
		flowLog.Duration = time.Since(startTime)
		flowLog.ErrorMsg = err.Error()
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		return fmt.Errorf("create message process status failed: %w", err)
	}

	// 并发调用所有消费者
	err = s.callAllConsumers(ctx, activeConsumers, message)
	if err != nil {
		logx.Errorf("call consumers failed: %v", err)
		s.recordError("call_consumers_failed", topicName, err.Error())
		s.enhancedLogger.Error(ctx, "Call consumers failed", err, "message_id", message.ID, "consumer_count", len(activeConsumers))

		// 更新流转日志
		flowLog.Status = "failed"
		flowLog.Duration = time.Since(startTime)
		flowLog.ErrorMsg = err.Error()
		s.enhancedLogger.LogMessageFlow(ctx, flowLog)

		return fmt.Errorf("call consumers failed: %w", err)
	}

	// 检查是否可以ACK
	canAck, err := s.CheckMessageAckable(ctx, message.ID)
	if err != nil {
		logx.Errorf("check message ackable failed: %v", err)
		s.recordError("check_ack_failed", topicName, err.Error())
		s.enhancedLogger.Error(ctx, "Check message ackable failed", err, "message_id", message.ID)
		return fmt.Errorf("check message ackable failed: %w", err)
	}

	if canAck {
		err = s.AckMessage(ctx, topicName, message.ID)
		if err != nil {
			logx.Errorf("ack message failed: %v", err)
			s.recordError("ack_failed", topicName, err.Error())
			s.enhancedLogger.Error(ctx, "ACK message failed", err, "message_id", message.ID)
			return fmt.Errorf("ack message failed: %w", err)
		}
		s.enhancedLogger.Info(ctx, "Message ACKed successfully", "message_id", message.ID)
	}

	success = true

	// 更新流转日志
	flowLog.Status = "success"
	flowLog.Duration = time.Since(startTime)
	flowLog.Metadata["can_ack"] = canAck
	flowLog.Metadata["consumer_count"] = len(activeConsumers)
	s.enhancedLogger.LogMessageFlow(ctx, flowLog)

	s.enhancedLogger.Info(ctx, "Message handled successfully", "message_id", message.ID, "topic_name", topicName, "can_ack", canAck)
	return nil
}

// createOrUpdateMessageProcessStatus 创建或更新消息处理状态
func (s *DefaultMessageConsumerService) createOrUpdateMessageProcessStatus(ctx context.Context, messageID, topicID string, totalConsumers int64) error {
	// 检查是否已存在
	existing, err := s.messageProcessStatusModel.FindOneByMessageId(ctx, messageID)
	if err != nil && err != model.ErrNotFound {
		return fmt.Errorf("find message process status failed: %w", err)
	}

	if existing != nil {
		// 已存在，更新总消费者数量
		if existing.TotalConsumers != totalConsumers {
			// 这里可以根据需要更新总数，但通常不应该变化
			logx.Infof("total consumers changed for message %s: %d -> %d", messageID, existing.TotalConsumers, totalConsumers)
		}
		return nil
	}

	// 创建新的状态记录
	status := &model.MessageProcessStatus{
		Id:               uuid.New().String(),
		MessageId:        messageID,
		TopicId:          topicID,
		TotalConsumers:   totalConsumers,
		SuccessConsumers: 0,
		FailedConsumers:  0,
		NoRetryConsumers: 0,
		PendingConsumers: totalConsumers,
		IsAcked:          false,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	_, err = s.messageProcessStatusModel.Insert(ctx, status)
	if err != nil {
		return fmt.Errorf("insert message process status failed: %w", err)
	}

	logx.Infof("message process status created: %s, total consumers: %d", messageID, totalConsumers)
	return nil
}

// buildDriverConfig 构建驱动配置
func (s *DefaultMessageConsumerService) buildDriverConfig(topic *model.Topics) map[string]interface{} {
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

// callAllConsumers 并发调用所有消费者
func (s *DefaultMessageConsumerService) callAllConsumers(ctx context.Context, consumers []*model.Consumers, message *driver.Message) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(consumers))

	for _, consumer := range consumers {
		wg.Add(1)
		go func(c *model.Consumers) {
			defer wg.Done()

			startTime := time.Now()
			resp, err := s.CallBusinessConsumer(ctx, c, message)
			duration := time.Since(startTime)

			// 记录消费指标
			if s.metricsCollector != nil {
				s.metricsCollector.RecordMessageConsumed(message.TopicName, c.Name, err == nil && resp != nil && resp.Success, duration)
			}

			if err != nil {
				logx.Errorf("call business consumer failed: %s, error: %v", c.Name, err)
				errChan <- err
				return
			}

			// 更新消息处理状态
			err = s.updateConsumerResult(ctx, message.ID, c, resp)
			if err != nil {
				logx.Errorf("update consumer result failed: %s, error: %v", c.Name, err)
				errChan <- err
			}
		}(consumer)
	}

	wg.Wait()
	close(errChan)

	// 收集错误
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("some consumers failed: %d errors", len(errors))
	}

	return nil
}

// updateConsumerResult 更新消费者处理结果
func (s *DefaultMessageConsumerService) updateConsumerResult(ctx context.Context, messageID string, consumer *model.Consumers, resp *CallbackResponse) error {
	// 使用ACK控制服务更新消费者结果
	err := s.ackControlService.UpdateConsumerResult(ctx, messageID, consumer.Id, resp)
	if err != nil {
		return fmt.Errorf("update consumer result failed: %w", err)
	}

	// 记录消息日志
	err = s.recordMessageLog(ctx, messageID, consumer.Id, resp)
	if err != nil {
		logx.Errorf("record message log failed: %v", err)
		// 不返回错误，只记录日志
	}

	return nil
}

// recordMessageLog 记录消息处理日志
func (s *DefaultMessageConsumerService) recordMessageLog(ctx context.Context, messageID, consumerID string, resp *CallbackResponse) error {
	status := "success"
	errorMsg := sql.NullString{}

	if !resp.Success {
		if resp.NeedRetry {
			status = "failed"
		} else {
			status = "no_retry"
		}
		errorMsg = sql.NullString{String: resp.Message, Valid: resp.Message != ""}
	}

	// 获取TopicId
	processStatus, err := s.messageProcessStatusModel.FindOneByMessageId(context.Background(), messageID)
	if err != nil {
		return fmt.Errorf("find message process status failed: %w", err)
	}

	log := &model.MessageLogs{
		Id:           uuid.New().String(),
		MessageId:    messageID,
		TopicId:      processStatus.TopicId,
		ConsumerId:   consumerID,
		Status:       status,
		RetryCount:   0,
		ErrorMessage: errorMsg,
		ResponseData: sql.NullString{String: resp.Message, Valid: resp.Message != ""},
		ProcessedAt:  sql.NullTime{Time: time.Now(), Valid: true},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = s.messageLogsModel.Insert(ctx, log)
	return err
}

// CheckMessageAckable 检查消息是否可以ACK
func (s *DefaultMessageConsumerService) CheckMessageAckable(ctx context.Context, messageID string) (bool, error) {
	return s.ackControlService.CheckMessageAckable(ctx, messageID)
}

// AckMessage 向底层队列发送ACK确认
func (s *DefaultMessageConsumerService) AckMessage(ctx context.Context, topicName string, messageID string) error {
	return s.ackControlService.ExecuteAck(ctx, topicName, messageID)
}

// CallBusinessConsumer 调用业务消费者
func (s *DefaultMessageConsumerService) CallBusinessConsumer(ctx context.Context, consumer *model.Consumers, message *driver.Message) (*CallbackResponse, error) {
	logx.Infof("calling business consumer: %s for message: %s", consumer.Name, message.ID)

	// 使用HTTP回调服务调用业务消费者
	return s.httpCallbackService.CallConsumerWithRetry(ctx, consumer, message, 2)
}

// HandleRetryCallback 处理重试回调
func (s *DefaultMessageConsumerService) HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error {
	logx.Infof("handling retry callback for message: %s", callback.MessageId)

	// 查找消息
	message, err := s.messagesModel.FindOne(ctx, callback.MessageId)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("message not found: %s", callback.MessageId)
		}
		return fmt.Errorf("find message failed: %w", err)
	}

	// 查找指定的消费者
	consumer, err := s.consumersModel.FindOne(ctx, callback.ConsumerId)
	if err != nil {
		if err == model.ErrNotFound {
			return fmt.Errorf("consumer not found: %s", callback.ConsumerId)
		}
		return fmt.Errorf("find consumer failed: %w", err)
	}

	// 验证消费者是否属于该消息的Topic
	if consumer.TopicId != message.TopicId {
		return fmt.Errorf("consumer %s does not belong to message topic %s", callback.ConsumerId, message.TopicId)
	}

	// 重新构建消息对象
	driverMessage := &driver.Message{
		ID:        message.Id,
		TopicName: "", // 需要查询Topic名称
		Content:   message.Content,
		Headers:   make(map[string]string),
		Timestamp: message.CreatedAt,
	}

	// 查询Topic名称
	topic, err := s.topicsModel.FindOne(ctx, message.TopicId)
	if err != nil {
		return fmt.Errorf("find topic failed: %w", err)
	}
	driverMessage.TopicName = topic.Name

	// 解析Headers
	if message.Headers.Valid && message.Headers.String != "" {
		if err := json.Unmarshal([]byte(message.Headers.String), &driverMessage.Headers); err != nil {
			logx.Errorf("parse message headers failed: %v", err)
		}
	}

	// 调用业务消费者
	startTime := time.Now()
	resp, err := s.CallBusinessConsumer(ctx, consumer, driverMessage)
	duration := time.Since(startTime)

	// 记录消费指标
	if s.metricsCollector != nil {
		s.metricsCollector.RecordMessageConsumed(driverMessage.TopicName, consumer.Name, err == nil && resp != nil && resp.Success, duration)
	}

	if err != nil {
		logx.Errorf("retry callback failed: message_id=%s, consumer_id=%s, error=%v",
			callback.MessageId, callback.ConsumerId, err)
		return fmt.Errorf("call business consumer failed: %w", err)
	}

	// 更新消费者结果
	err = s.updateConsumerResult(ctx, message.Id, consumer, resp)
	if err != nil {
		logx.Errorf("update consumer result failed: message_id=%s, consumer_id=%s, error=%v",
			callback.MessageId, callback.ConsumerId, err)
		return fmt.Errorf("update consumer result failed: %w", err)
	}

	// 检查是否可以ACK
	canAck, err := s.CheckMessageAckable(ctx, message.Id)
	if err != nil {
		logx.Errorf("check message ackable failed: message_id=%s, error=%v", callback.MessageId, err)
		return fmt.Errorf("check message ackable failed: %w", err)
	}

	if canAck {
		err = s.AckMessage(ctx, topic.Name, message.Id)
		if err != nil {
			logx.Errorf("ack message failed: message_id=%s, error=%v", callback.MessageId, err)
			return fmt.Errorf("ack message failed: %w", err)
		}
		logx.Infof("message acked after retry: message_id=%s", callback.MessageId)
	}

	logx.Infof("retry callback completed: message_id=%s, consumer_id=%s, success=%v",
		callback.MessageId, callback.ConsumerId, resp.Success)

	return nil
}

// recordError 记录错误指标
func (s *DefaultMessageConsumerService) recordError(errorType string, topicName string, details string) {
	if s.metricsCollector != nil {
		s.metricsCollector.RecordError(errorType, topicName, details)
	}
}
