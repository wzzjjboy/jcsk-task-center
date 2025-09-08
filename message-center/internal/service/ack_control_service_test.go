package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"message-center/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestAckControlService_UpdateConsumerResult 测试更新消费者结果
func TestAckControlService_UpdateConsumerResult(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	messageID := "msg-123"
	consumerID := "consumer-1"

	// 测试成功结果
	successResult := &CallbackResponse{
		Success:   true,
		NeedRetry: false,
		Message:   "Success",
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("UpdateConsumerCounts", ctx, messageID, int64(1), int64(0), int64(0), int64(-1)).Return(nil)

	// 执行测试
	err := service.UpdateConsumerResult(ctx, messageID, consumerID, successResult)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_UpdateConsumerResult_Failed 测试更新失败结果
func TestAckControlService_UpdateConsumerResult_Failed(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	messageID := "msg-123"
	consumerID := "consumer-1"

	// 测试失败但需要重试的结果
	failedResult := &CallbackResponse{
		Success:   false,
		NeedRetry: true,
		Message:   "Temporary failure",
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("UpdateConsumerCounts", ctx, messageID, int64(0), int64(1), int64(0), int64(-1)).Return(nil)

	// 执行测试
	err := service.UpdateConsumerResult(ctx, messageID, consumerID, failedResult)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_UpdateConsumerResult_NoRetry 测试不重试的失败结果
func TestAckControlService_UpdateConsumerResult_NoRetry(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	messageID := "msg-123"
	consumerID := "consumer-1"

	// 测试失败且不重试的结果
	noRetryResult := &CallbackResponse{
		Success:   false,
		NeedRetry: false,
		Message:   "Permanent failure",
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("UpdateConsumerCounts", ctx, messageID, int64(0), int64(0), int64(1), int64(-1)).Return(nil)

	// 执行测试
	err := service.UpdateConsumerResult(ctx, messageID, consumerID, noRetryResult)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_CheckMessageAckable 测试检查消息是否可以ACK
func TestAckControlService_CheckMessageAckable(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	messageID := "msg-123"

	// 设置Mock期望
	mockMessageProcessStatusModel.On("CheckAckable", ctx, messageID).Return(true, nil)

	// 执行测试
	canAck, err := service.CheckMessageAckable(ctx, messageID)

	// 验证结果
	assert.NoError(t, err)
	assert.True(t, canAck)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_ExecuteAck 测试执行ACK
func TestAckControlService_ExecuteAck(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockQueueDriver := &MockQueueDriver{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	topicName := "test-topic"
	messageID := "msg-123"

	// 创建测试Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        topicName,
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("CheckAckable", ctx, messageID).Return(true, nil)
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(topic, nil)
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("Ack", ctx, topicName, messageID).Return(nil)
	mockQueueDriver.On("Close").Return(nil)
	mockMessageProcessStatusModel.On("MarkAsAcked", ctx, messageID).Return(nil)

	// 执行测试
	err := service.ExecuteAck(ctx, topicName, messageID)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
	mockTopicsModel.AssertExpectations(t)
	mockDriverFactory.AssertExpectations(t)
	mockQueueDriver.AssertExpectations(t)
}

// TestAckControlService_ExecuteAck_NotReady 测试执行ACK时消息未准备好
func TestAckControlService_ExecuteAck_NotReady(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	topicName := "test-topic"
	messageID := "msg-123"

	// 设置Mock期望
	mockMessageProcessStatusModel.On("CheckAckable", ctx, messageID).Return(false, nil)

	// 执行测试
	err := service.ExecuteAck(ctx, topicName, messageID)

	// 验证结果
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "message not ready for ack")

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_GetMessageProcessStatus 测试获取消息处理状态
func TestAckControlService_GetMessageProcessStatus(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	messageID := "msg-123"

	// 创建测试状态
	status := &model.MessageProcessStatus{
		Id:               "status-id",
		MessageId:        messageID,
		TopicId:          "topic-id",
		TotalConsumers:   3,
		SuccessConsumers: 2,
		FailedConsumers:  0,
		NoRetryConsumers: 1,
		PendingConsumers: 0,
		IsAcked:          true,
		AckedAt:          sql.NullTime{Time: time.Now(), Valid: true},
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("FindOneByMessageId", ctx, messageID).Return(status, nil)

	// 执行测试
	info, err := service.GetMessageProcessStatus(ctx, messageID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.Equal(t, messageID, info.MessageID)
	assert.Equal(t, "topic-id", info.TopicID)
	assert.Equal(t, int64(3), info.TotalConsumers)
	assert.Equal(t, int64(2), info.SuccessConsumers)
	assert.Equal(t, int64(0), info.FailedConsumers)
	assert.Equal(t, int64(1), info.NoRetryConsumers)
	assert.Equal(t, int64(0), info.PendingConsumers)
	assert.True(t, info.IsAcked)
	assert.NotNil(t, info.AckedAt)

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
}

// TestAckControlService_ForceAck 测试强制ACK
func TestAckControlService_ForceAck(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockQueueDriver := &MockQueueDriver{}

	// 创建服务
	service := NewAckControlService(
		mockTopicsModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	topicName := "test-topic"
	messageID := "msg-123"
	reason := "manual intervention"

	// 创建测试Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        topicName,
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(topic, nil)
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("Ack", ctx, topicName, messageID).Return(nil)
	mockQueueDriver.On("Close").Return(nil)
	mockMessageProcessStatusModel.On("MarkAsAcked", ctx, messageID).Return(nil)

	// 执行测试
	err := service.ForceAck(ctx, topicName, messageID, reason)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockDriverFactory.AssertExpectations(t)
	mockQueueDriver.AssertExpectations(t)
	mockMessageProcessStatusModel.AssertExpectations(t)
}
