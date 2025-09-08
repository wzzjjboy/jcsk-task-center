package service

import (
	"context"
	"database/sql"
	"testing"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockMessagesModel Messages模型的Mock
type MockMessagesModel struct {
	mock.Mock
}

func (m *MockMessagesModel) Insert(ctx context.Context, data *model.Messages) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockMessagesModel) FindOne(ctx context.Context, id string) (*model.Messages, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Messages), args.Error(1)
}

func (m *MockMessagesModel) Update(ctx context.Context, data *model.Messages) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockMessagesModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockQueueDriver 队列驱动的Mock
type MockQueueDriver struct {
	mock.Mock
}

func (m *MockQueueDriver) Publish(ctx context.Context, topicName string, message *driver.Message) error {
	args := m.Called(ctx, topicName, message)
	return args.Error(0)
}

func (m *MockQueueDriver) Subscribe(ctx context.Context, topicName string, handler driver.MessageHandler) error {
	args := m.Called(ctx, topicName, handler)
	return args.Error(0)
}

func (m *MockQueueDriver) Ack(ctx context.Context, topicName string, messageID string) error {
	args := m.Called(ctx, topicName, messageID)
	return args.Error(0)
}

func (m *MockQueueDriver) Nack(ctx context.Context, topicName string, messageID string, requeue bool) error {
	args := m.Called(ctx, topicName, messageID, requeue)
	return args.Error(0)
}

func (m *MockQueueDriver) GetQueueStatus(ctx context.Context, topicName string) (*driver.QueueStatus, error) {
	args := m.Called(ctx, topicName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*driver.QueueStatus), args.Error(1)
}

func (m *MockQueueDriver) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockQueueDriver) GetDriverType() string {
	args := m.Called()
	return args.String(0)
}

// TestProducerService_PublishMessage 测试发布消息
func TestProducerService_PublishMessage(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockQueueDriver := &MockQueueDriver{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewProducerService(mockTopicsModel, mockMessagesModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.PublishMessageRequest{
		TopicName: "test-topic",
		Content:   "Hello, World!",
		Headers:   map[string]string{"source": "test"},
		TraceId:   "trace-123",
	}

	// 创建测试Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        "test-topic",
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, "test-topic").Return(topic, nil)
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("Publish", ctx, "test-topic", mock.AnythingOfType("*driver.Message")).Return(nil)
	mockQueueDriver.On("Close").Return(nil)
	mockMessagesModel.On("Insert", ctx, mock.AnythingOfType("*model.Messages")).Return(mockResult, nil)
	mockResult.On("LastInsertId").Return(int64(1), nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	// 执行测试
	resp, err := service.PublishMessage(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.MessageId)
	assert.Equal(t, "success", resp.Status)
	assert.Equal(t, "Message published successfully", resp.Message)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockDriverFactory.AssertExpectations(t)
	mockQueueDriver.AssertExpectations(t)
	mockMessagesModel.AssertExpectations(t)
}

// TestProducerService_PublishMessage_TopicNotFound 测试发布消息时Topic不存在
func TestProducerService_PublishMessage_TopicNotFound(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewProducerService(mockTopicsModel, mockMessagesModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.PublishMessageRequest{
		TopicName: "non-existent-topic",
		Content:   "Hello, World!",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, "non-existent-topic").Return(nil, model.ErrNotFound)

	// 执行测试
	resp, err := service.PublishMessage(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "topic not found")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestProducerService_PublishMessage_TopicInactive 测试发布消息时Topic不活跃
func TestProducerService_PublishMessage_TopicInactive(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewProducerService(mockTopicsModel, mockMessagesModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.PublishMessageRequest{
		TopicName: "test-topic",
		Content:   "Hello, World!",
	}

	// 创建不活跃的Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        "test-topic",
		QueueDriver: "rabbitmq",
		Status:      "inactive",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, "test-topic").Return(topic, nil)

	// 执行测试
	resp, err := service.PublishMessage(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "topic is not active")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestProducerService_PublishMessage_InvalidRequest 测试发布消息时请求无效
func TestProducerService_PublishMessage_InvalidRequest(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewProducerService(mockTopicsModel, mockMessagesModel, mockDriverFactory)

	ctx := context.Background()

	// 测试用例
	testCases := []struct {
		name string
		req  *types.PublishMessageRequest
		err  string
	}{
		{
			name: "empty topic_name",
			req: &types.PublishMessageRequest{
				Content: "Hello, World!",
			},
			err: "topic_name is required",
		},
		{
			name: "empty content",
			req: &types.PublishMessageRequest{
				TopicName: "test-topic",
			},
			err: "content is required",
		},
		{
			name: "invalid topic name",
			req: &types.PublishMessageRequest{
				TopicName: "123invalid",
				Content:   "Hello, World!",
			},
			err: "topic name cannot start with a number",
		},
		{
			name: "content too large",
			req: &types.PublishMessageRequest{
				TopicName: "test-topic",
				Content:   string(make([]byte, 1024*1024+1)), // 1MB + 1 byte
			},
			err: "content too large",
		},
		{
			name: "system header",
			req: &types.PublishMessageRequest{
				TopicName: "test-topic",
				Content:   "Hello, World!",
				Headers:   map[string]string{"trace_id": "custom-trace"},
			},
			err: "header key is reserved by system",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 执行测试
			resp, err := service.PublishMessage(ctx, tc.req)

			// 验证结果
			assert.Error(t, err)
			assert.Nil(t, resp)
			assert.Contains(t, err.Error(), tc.err)
		})
	}
}

// TestProducerService_GetQueueStatus 测试获取队列状态
func TestProducerService_GetQueueStatus(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockQueueDriver := &MockQueueDriver{}

	// 创建服务
	service := NewProducerService(mockTopicsModel, mockMessagesModel, mockDriverFactory)

	ctx := context.Background()
	topicName := "test-topic"

	// 创建测试Topic
	topic := &model.Topics{
		Id:          "topic-id",
		Name:        "test-topic",
		QueueDriver: "rabbitmq",
		Status:      "active",
	}

	// 创建测试队列状态
	queueStatus := &driver.QueueStatus{
		QueueName:     "test-topic",
		MessageCount:  10,
		ConsumerCount: 2,
		IsHealthy:     true,
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOneByName", ctx, topicName).Return(topic, nil)
	mockDriverFactory.On("CreateDriver", mock.AnythingOfType("*driver.QueueDriverConfig")).Return(mockQueueDriver, nil)
	mockQueueDriver.On("GetQueueStatus", ctx, topicName).Return(queueStatus, nil)
	mockQueueDriver.On("Close").Return(nil)

	// 执行测试
	status, err := service.GetQueueStatus(ctx, topicName)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, status)
	assert.Equal(t, "test-topic", status.QueueName)
	assert.Equal(t, int64(10), status.MessageCount)
	assert.Equal(t, 2, status.ConsumerCount)
	assert.True(t, status.IsHealthy)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockDriverFactory.AssertExpectations(t)
	mockQueueDriver.AssertExpectations(t)
}

// TestProducerService_ValidateTopicName 测试Topic名称验证
func TestProducerService_ValidateTopicName(t *testing.T) {
	service := &DefaultProducerService{}

	testCases := []struct {
		name    string
		topic   string
		isValid bool
	}{
		{"valid name", "test-topic", true},
		{"valid with underscore", "test_topic", true},
		{"valid with numbers", "topic123", true},
		{"empty name", "", false},
		{"starts with number", "123topic", false},
		{"invalid character", "topic@name", false},
		{"too long", string(make([]byte, 101)), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := service.validateTopicName(tc.topic)
			if tc.isValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
