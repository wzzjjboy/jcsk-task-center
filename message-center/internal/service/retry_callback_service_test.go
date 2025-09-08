package service

import (
	"context"
	"testing"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRetryCallbackService RetryCallbackService的Mock
type MockRetryCallbackServiceForTest struct {
	mock.Mock
}

func (m *MockRetryCallbackServiceForTest) HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error {
	args := m.Called(ctx, callback)
	return args.Error(0)
}

func (m *MockRetryCallbackServiceForTest) RetrySpecificConsumer(ctx context.Context, req *RetryConsumerRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRetryCallbackServiceForTest) GetRetryStatistics(ctx context.Context, messageID string) (*RetryStatistics, error) {
	args := m.Called(ctx, messageID)
	return args.Get(0).(*RetryStatistics), args.Error(1)
}

func (m *MockRetryCallbackServiceForTest) CheckRetryLimit(ctx context.Context, messageID, consumerID string) (bool, error) {
	args := m.Called(ctx, messageID, consumerID)
	return args.Bool(0), args.Error(1)
}

// TestRetryCallbackService_RetrySpecificConsumer 测试重试特定消费者
func TestRetryCallbackService_RetrySpecificConsumer(t *testing.T) {
	// 准备Mock
	mockDelayTaskService := &MockDelayTaskServiceForTest{}
	mockConsumerService := &MockConsumerServiceForTest{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockTopicsModel := &MockTopicsModel{}

	// 创建服务
	service := NewRetryCallbackService(
		mockDelayTaskService,
		mockConsumerService,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockTopicsModel,
	)

	ctx := context.Background()
	req := &RetryConsumerRequest{
		MessageID:    "msg-123",
		ConsumerID:   "consumer-1",
		RetryReason:  "manual_retry",
		DelayMinutes: 5,
	}

	// 创建测试数据
	consumer := &model.Consumers{
		Id:      "consumer-1",
		TopicId: "topic-1",
		Name:    "test-consumer",
		Status:  "active",
	}

	message := &model.Messages{
		Id:      "msg-123",
		TopicId: "topic-1",
		Content: "test content",
	}

	delayTaskResp := &DelayTaskResponse{
		ID:         "task-123",
		MessageID:  "msg-123",
		ConsumerID: "consumer-1",
		TaskType:   "retry",
		Status:     "pending",
		RetryCount: 1,
	}

	// 设置Mock期望
	mockConsumersModel.On("FindOne", ctx, "consumer-1").Return(consumer, nil)
	mockMessagesModel.On("FindOne", ctx, "msg-123").Return(message, nil)

	// Mock getCurrentRetryCount方法的调用 - ListDelayTasks
	listResp := &ListDelayTasksResponse{
		Tasks: []DelayTaskResponse{}, // 空列表表示没有重试记录
		Total: 0,
		Page:  1,
		Size:  0,
	}
	mockDelayTaskService.On("ListDelayTasks", ctx, mock.AnythingOfType("*service.ListDelayTasksRequest")).Return(listResp, nil)
	mockDelayTaskService.On("CreateRetryTask", ctx, mock.AnythingOfType("*service.CreateRetryTaskRequest")).Return(delayTaskResp, nil)

	// 执行测试
	err := service.RetrySpecificConsumer(ctx, req)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockConsumersModel.AssertExpectations(t)
	mockMessagesModel.AssertExpectations(t)
	mockDelayTaskService.AssertExpectations(t)
}

// TestRetryCallbackService_CheckRetryLimit 测试检查重试限制
func TestRetryCallbackService_CheckRetryLimit(t *testing.T) {
	// 准备Mock
	mockDelayTaskService := &MockDelayTaskServiceForTest{}
	mockConsumerService := &MockConsumerServiceForTest{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockTopicsModel := &MockTopicsModel{}

	// 创建服务
	service := NewRetryCallbackService(
		mockDelayTaskService,
		mockConsumerService,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockTopicsModel,
	)

	ctx := context.Background()
	messageID := "msg-123"
	consumerID := "consumer-1"

	// Mock ListDelayTasks调用
	listResp := &ListDelayTasksResponse{
		Tasks: []DelayTaskResponse{}, // 空列表表示没有重试记录
		Total: 0,
		Page:  1,
		Size:  0,
	}
	mockDelayTaskService.On("ListDelayTasks", ctx, mock.AnythingOfType("*service.ListDelayTasksRequest")).Return(listResp, nil)

	// 执行测试 - 重试次数未超限
	canRetry, err := service.CheckRetryLimit(ctx, messageID, consumerID)

	// 验证结果
	assert.NoError(t, err)
	assert.True(t, canRetry) // 默认情况下应该可以重试
}

// TestRetryCallbackService_GetRetryStatistics 测试获取重试统计
func TestRetryCallbackService_GetRetryStatistics(t *testing.T) {
	// 准备Mock
	mockDelayTaskService := &MockDelayTaskServiceForTest{}
	mockConsumerService := &MockConsumerServiceForTest{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockTopicsModel := &MockTopicsModel{}

	// 创建服务
	service := NewRetryCallbackService(
		mockDelayTaskService,
		mockConsumerService,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockTopicsModel,
	)

	ctx := context.Background()
	messageID := "msg-123"

	// 创建测试数据
	processStatus := &model.MessageProcessStatus{
		Id:               "status-1",
		MessageId:        messageID,
		TopicId:          "topic-1",
		TotalConsumers:   2,
		SuccessConsumers: 1,
		FailedConsumers:  1,
		NoRetryConsumers: 0,
		PendingConsumers: 0,
		IsAcked:          false,
	}

	message := &model.Messages{
		Id:      messageID,
		TopicId: "topic-1",
		Content: "test content",
	}

	consumers := []*model.Consumers{
		{
			Id:      "consumer-1",
			TopicId: "topic-1",
			Name:    "test-consumer-1",
			Status:  "active",
		},
		{
			Id:      "consumer-2",
			TopicId: "topic-1",
			Name:    "test-consumer-2",
			Status:  "active",
		},
	}

	// 设置Mock期望
	mockMessageProcessStatusModel.On("FindOneByMessageId", ctx, messageID).Return(processStatus, nil)
	mockMessagesModel.On("FindOne", ctx, messageID).Return(message, nil)
	mockConsumersModel.On("FindByTopicId", ctx, "topic-1").Return(consumers, nil)

	// Mock getCurrentRetryCount调用 - 为每个消费者返回空的重试记录
	listResp := &ListDelayTasksResponse{
		Tasks: []DelayTaskResponse{},
		Total: 0,
		Page:  1,
		Size:  0,
	}
	mockDelayTaskService.On("ListDelayTasks", ctx, mock.AnythingOfType("*service.ListDelayTasksRequest")).Return(listResp, nil)

	// 执行测试
	stats, err := service.GetRetryStatistics(ctx, messageID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, messageID, stats.MessageID)
	assert.Equal(t, 2, stats.TotalConsumers)
	assert.Equal(t, 1, stats.SuccessCount)
	assert.Equal(t, 1, stats.FailedCount)
	assert.Equal(t, 2, len(stats.ConsumerDetails))

	// 验证Mock调用
	mockMessageProcessStatusModel.AssertExpectations(t)
	mockMessagesModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
}

// MockDelayTaskServiceForTest DelayTaskService的Mock
type MockDelayTaskServiceForTest struct {
	mock.Mock
}

func (m *MockDelayTaskServiceForTest) CreateRetryTask(ctx context.Context, req *CreateRetryTaskRequest) (*DelayTaskResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*DelayTaskResponse), args.Error(1)
}

func (m *MockDelayTaskServiceForTest) CancelDelayTask(ctx context.Context, taskID string) error {
	args := m.Called(ctx, taskID)
	return args.Error(0)
}

func (m *MockDelayTaskServiceForTest) GetDelayTask(ctx context.Context, taskID string) (*DelayTaskResponse, error) {
	args := m.Called(ctx, taskID)
	return args.Get(0).(*DelayTaskResponse), args.Error(1)
}

func (m *MockDelayTaskServiceForTest) ListDelayTasks(ctx context.Context, req *ListDelayTasksRequest) (*ListDelayTasksResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*ListDelayTasksResponse), args.Error(1)
}

func (m *MockDelayTaskServiceForTest) HandleTaskCallback(ctx context.Context, callback *TaskCallbackRequest) error {
	args := m.Called(ctx, callback)
	return args.Error(0)
}

func (m *MockDelayTaskServiceForTest) CleanupExpiredTasks(ctx context.Context, retentionDays int) (int64, error) {
	args := m.Called(ctx, retentionDays)
	return args.Get(0).(int64), args.Error(1)
}

// MockConsumerServiceForTest ConsumerService的Mock
type MockConsumerServiceForTest struct {
	mock.Mock
}

func (m *MockConsumerServiceForTest) StartTopicConsumer(ctx context.Context, topicName string) error {
	args := m.Called(ctx, topicName)
	return args.Error(0)
}

func (m *MockConsumerServiceForTest) HandleTopicMessage(ctx context.Context, topicName string, message *driver.Message) error {
	args := m.Called(ctx, topicName, message)
	return args.Error(0)
}

func (m *MockConsumerServiceForTest) CallBusinessConsumer(ctx context.Context, consumer *model.Consumers, message *driver.Message) (*CallbackResponse, error) {
	args := m.Called(ctx, consumer, message)
	return args.Get(0).(*CallbackResponse), args.Error(1)
}

func (m *MockConsumerServiceForTest) CheckMessageAckable(ctx context.Context, messageID string) (bool, error) {
	args := m.Called(ctx, messageID)
	return args.Bool(0), args.Error(1)
}

func (m *MockConsumerServiceForTest) AckMessage(ctx context.Context, topicName string, messageID string) error {
	args := m.Called(ctx, topicName, messageID)
	return args.Error(0)
}

func (m *MockConsumerServiceForTest) HandleRetryCallback(ctx context.Context, callback *types.RetryCallbackRequest) error {
	args := m.Called(ctx, callback)
	return args.Error(0)
}

// TestRetryCallbackService_CalculateRetryDelay 测试计算重试延时
func TestRetryCallbackService_CalculateRetryDelay(t *testing.T) {
	// 准备Mock
	mockDelayTaskService := &MockDelayTaskServiceForTest{}
	mockConsumerService := &MockConsumerServiceForTest{}
	mockMessageProcessStatusModel := &MockMessageProcessStatusModel{}
	mockMessageLogsModel := &MockMessageLogsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockTopicsModel := &MockTopicsModel{}

	// 创建服务
	service := NewRetryCallbackService(
		mockDelayTaskService,
		mockConsumerService,
		mockMessageProcessStatusModel,
		mockMessageLogsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockTopicsModel,
	).(*DefaultRetryCallbackService)

	// 测试指数退避算法
	testCases := []struct {
		retryCount  int
		baseDelay   int
		expectedMax int
	}{
		{0, 5, 5},  // 第一次重试：5分钟
		{1, 5, 10}, // 第二次重试：10分钟
		{2, 5, 20}, // 第三次重试：20分钟
		{3, 5, 40}, // 第四次重试：40分钟
		{4, 5, 60}, // 第五次重试：60分钟（最大值）
		{5, 5, 60}, // 第六次重试：60分钟（最大值）
	}

	for _, tc := range testCases {
		delay := service.calculateRetryDelay(tc.retryCount, tc.baseDelay)
		assert.LessOrEqual(t, delay, tc.expectedMax,
			"retry count %d should have delay <= %d, got %d", tc.retryCount, tc.expectedMax, delay)

		if tc.retryCount < 4 {
			expectedDelay := tc.baseDelay
			for i := 0; i < tc.retryCount; i++ {
				expectedDelay *= 2
			}
			assert.Equal(t, expectedDelay, delay,
				"retry count %d should have delay %d, got %d", tc.retryCount, expectedDelay, delay)
		}
	}
}
