package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/monitor"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMessageProcessStatusModel MessageProcessStatus模型的Mock
type MockMessageProcessStatusModel struct {
	mock.Mock
}

func (m *MockMessageProcessStatusModel) Insert(ctx context.Context, data *model.MessageProcessStatus) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockMessageProcessStatusModel) FindOne(ctx context.Context, id string) (*model.MessageProcessStatus, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MessageProcessStatus), args.Error(1)
}

func (m *MockMessageProcessStatusModel) Update(ctx context.Context, data *model.MessageProcessStatus) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockMessageProcessStatusModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMessageProcessStatusModel) FindOneByMessageId(ctx context.Context, messageId string) (*model.MessageProcessStatus, error) {
	args := m.Called(ctx, messageId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MessageProcessStatus), args.Error(1)
}

func (m *MockMessageProcessStatusModel) UpdateConsumerCounts(ctx context.Context, messageId string, successDelta, failedDelta, noRetryDelta, pendingDelta int64) error {
	args := m.Called(ctx, messageId, successDelta, failedDelta, noRetryDelta, pendingDelta)
	return args.Error(0)
}

func (m *MockMessageProcessStatusModel) CheckAckable(ctx context.Context, messageId string) (bool, error) {
	args := m.Called(ctx, messageId)
	return args.Bool(0), args.Error(1)
}

func (m *MockMessageProcessStatusModel) MarkAsAcked(ctx context.Context, messageId string) error {
	args := m.Called(ctx, messageId)
	return args.Error(0)
}

// MockMessageLogsModel MessageLogs模型的Mock
type MockMessageLogsModel struct {
	mock.Mock
}

func (m *MockMessageLogsModel) Insert(ctx context.Context, data *model.MessageLogs) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockMessageLogsModel) FindOne(ctx context.Context, id string) (*model.MessageLogs, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MessageLogs), args.Error(1)
}

func (m *MockMessageLogsModel) Update(ctx context.Context, data *model.MessageLogs) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockMessageLogsModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// TestMessageConsumerService_StartTopicConsumer 测试启动Topic消费者
func TestMessageConsumerService_StartTopicConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockQueueDriver := &MockQueueDriver{}

	// 创建服务
	service := NewMessageConsumerService(
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	topicName := "test-topic"

	// 创建测试Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        "test-topic",
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(topic, nil)
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("Subscribe", mock.Anything, topicName, mock.AnythingOfType("driver.MessageHandler")).Return(nil)
	mockQueueDriver.On("Close").Return(nil)

	// 执行测试
	err := service.StartTopicConsumer(ctx, topicName)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockDriverFactory.AssertExpectations(t)
}

// TestMessageConsumerService_StartTopicConsumer_TopicNotFound 测试启动不存在的Topic消费者
func TestMessageConsumerService_StartTopicConsumer_TopicNotFound(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewMessageConsumerService(
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
	)

	ctx := context.Background()
	topicName := "non-existent-topic"

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(nil, model.ErrNotFound)

	// 执行测试
	err := service.StartTopicConsumer(ctx, topicName)

	// 验证结果
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "topic not found")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestMessageConsumerService_HandleTopicMessage 测试处理Topic消息
func TestMessageConsumerService_HandleTopicMessage(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewMessageConsumerServiceWithMonitoring(
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockDriverFactory,
		monitor.NewMetricsCollector(),
		monitor.NewAlertManager(),
	)

	ctx := context.Background()
	topicName := "test-topic"
	message := &driver.Message{
		ID:        "msg-123",
		TopicName: topicName,
		Content:   "test content",
		Headers:   map[string]string{"test": "header"},
		Timestamp: time.Now(),
	}

	// 创建测试数据
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        topicName,
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	consumers := []*model.Consumers{
		{
			Id:          "consumer-1",
			TopicId:     "topic-id",
			Name:        "test-consumer-1",
			CallbackUrl: "http://localhost:8080/callback1",
			Status:      "active",
		},
		{
			Id:          "consumer-2",
			TopicId:     "topic-id",
			Name:        "test-consumer-2",
			CallbackUrl: "http://localhost:8080/callback2",
			Status:      "active",
		},
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(topic, nil).Times(2) // 一次用于HandleTopicMessage，一次用于AckMessage
	mockConsumersModel.On("FindByTopicId", ctx, "topic-id").Return(consumers, nil)

	// 第一次调用FindOneByMessageId返回ErrNotFound（用于创建状态）
	mockMessageProcessStatusModel.On("FindOneByMessageId", ctx, "msg-123").Return(nil, model.ErrNotFound).Once()
	mockMessageProcessStatusModel.On("Insert", ctx, mock.AnythingOfType("*model.MessageProcessStatus")).Return(mockResult, nil)

	// 后续调用FindOneByMessageId返回状态（用于记录日志）
	mockMessageProcessStatusModel.On("FindOneByMessageId", mock.Anything, "msg-123").Return(&model.MessageProcessStatus{
		Id:      "status-id",
		TopicId: "topic-id",
	}, nil).Times(2)

	// 由于HTTP回调会失败（连接被拒绝），所以会调用失败的逻辑
	mockMessageProcessStatusModel.On("UpdateConsumerCounts", ctx, "msg-123", int64(0), int64(1), int64(0), int64(-1)).Return(nil).Times(2)
	mockMessageLogsModel.On("Insert", mock.Anything, mock.AnythingOfType("*model.MessageLogs")).Return(mockResult, nil).Times(2)
	mockMessageProcessStatusModel.On("CheckAckable", ctx, "msg-123").Return(true, nil)
	mockMessageProcessStatusModel.On("MarkAsAcked", ctx, "msg-123").Return(nil)

	// 为AckMessage方法添加Mock
	mockQueueDriver := &MockQueueDriver{}
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("Ack", ctx, topicName, "msg-123").Return(nil)
	mockQueueDriver.On("Close").Return(nil)

	mockResult.On("LastInsertId").Return(int64(1), nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	// 执行测试
	err := service.HandleTopicMessage(ctx, topicName, message)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
	mockMessageProcessStatusModel.AssertExpectations(t)
	mockMessageLogsModel.AssertExpectations(t)
}

// TestMessageConsumerService_CheckMessageAckable 测试检查消息是否可以ACK
func TestMessageConsumerService_CheckMessageAckable(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewMessageConsumerService(
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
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
