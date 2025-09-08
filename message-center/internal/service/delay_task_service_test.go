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

// MockDelayTasksModel DelayTasks模型的Mock
type MockDelayTasksModel struct {
	mock.Mock
}

func (m *MockDelayTasksModel) Insert(ctx context.Context, data *model.DelayTasks) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockDelayTasksModel) FindOne(ctx context.Context, id string) (*model.DelayTasks, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.DelayTasks), args.Error(1)
}

func (m *MockDelayTasksModel) Update(ctx context.Context, data *model.DelayTasks) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockDelayTasksModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockDelayTasksModel) FindOneByExternalTaskId(ctx context.Context, externalTaskId string) (*model.DelayTasks, error) {
	args := m.Called(ctx, externalTaskId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.DelayTasks), args.Error(1)
}

func (m *MockDelayTasksModel) FindWithConditions(ctx context.Context, conditions map[string]interface{}, offset, limit int) ([]*model.DelayTasks, int64, error) {
	args := m.Called(ctx, conditions, offset, limit)
	return args.Get(0).([]*model.DelayTasks), args.Get(1).(int64), args.Error(2)
}

func (m *MockDelayTasksModel) DeleteExpiredTasks(ctx context.Context, cutoffTime time.Time, batchSize int) (int64, error) {
	args := m.Called(ctx, cutoffTime, batchSize)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockDelayTasksModel) FindByMessageAndConsumer(ctx context.Context, messageId, consumerId string) ([]*model.DelayTasks, error) {
	args := m.Called(ctx, messageId, consumerId)
	return args.Get(0).([]*model.DelayTasks), args.Error(1)
}

// MockDelayTaskClient DelayTaskClient的Mock
type MockDelayTaskClientForTest struct {
	mock.Mock
}

func (m *MockDelayTaskClientForTest) CreateTask(ctx context.Context, task *ExternalDelayTask) (*ExternalTaskResponse, error) {
	args := m.Called(ctx, task)
	return args.Get(0).(*ExternalTaskResponse), args.Error(1)
}

func (m *MockDelayTaskClientForTest) CancelTask(ctx context.Context, taskID string) error {
	args := m.Called(ctx, taskID)
	return args.Error(0)
}

func (m *MockDelayTaskClientForTest) GetTaskStatus(ctx context.Context, taskID string) (*ExternalTaskStatus, error) {
	args := m.Called(ctx, taskID)
	return args.Get(0).(*ExternalTaskStatus), args.Error(1)
}

// TestDelayTaskService_CreateRetryTask 测试创建重试任务
func TestDelayTaskService_CreateRetryTask(t *testing.T) {
	// 准备Mock
	mockDelayTasksModel := &MockDelayTasksModel{}
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDelayTaskClient := &MockDelayTaskClientForTest{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewDelayTaskService(
		mockDelayTasksModel,
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockDelayTaskClient,
		"http://localhost:8888",
	)

	ctx := context.Background()
	scheduledAt := time.Now().Add(5 * time.Minute)

	req := &CreateRetryTaskRequest{
		MessageID:   "msg-123",
		ConsumerID:  "consumer-1",
		TopicID:     "topic-1",
		RetryCount:  1,
		ScheduledAt: scheduledAt,
		TaskData: map[string]string{
			"custom": "data",
		},
	}

	// 创建测试数据
	message := &model.Messages{
		Id:      "msg-123",
		TopicId: "topic-1",
		Content: "test content",
	}

	consumer := &model.Consumers{
		Id:      "consumer-1",
		TopicId: "topic-1",
		Name:    "test-consumer",
	}

	externalTaskResp := &ExternalTaskResponse{
		TaskID:    "external-task-123",
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	// 设置Mock期望
	mockMessagesModel.On("FindOne", ctx, "msg-123").Return(message, nil)
	mockConsumersModel.On("FindOne", ctx, "consumer-1").Return(consumer, nil)
	mockDelayTaskClient.On("CreateTask", ctx, mock.AnythingOfType("*service.ExternalDelayTask")).Return(externalTaskResp, nil)
	mockDelayTasksModel.On("Insert", ctx, mock.AnythingOfType("*model.DelayTasks")).Return(mockResult, nil)
	mockResult.On("LastInsertId").Return(int64(1), nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	// 执行测试
	resp, err := service.CreateRetryTask(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "msg-123", resp.MessageID)
	assert.Equal(t, "consumer-1", resp.ConsumerID)
	assert.Equal(t, "retry", resp.TaskType)
	assert.Equal(t, "pending", resp.Status)
	assert.Equal(t, "external-task-123", resp.ExternalTaskID)
	assert.Equal(t, 1, resp.RetryCount)

	// 验证Mock调用
	mockMessagesModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
	mockDelayTaskClient.AssertExpectations(t)
	mockDelayTasksModel.AssertExpectations(t)
}

// TestDelayTaskService_CreateRetryTask_MessageNotFound 测试消息不存在的情况
func TestDelayTaskService_CreateRetryTask_MessageNotFound(t *testing.T) {
	// 准备Mock
	mockDelayTasksModel := &MockDelayTasksModel{}
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDelayTaskClient := &MockDelayTaskClientForTest{}

	// 创建服务
	service := NewDelayTaskService(
		mockDelayTasksModel,
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockDelayTaskClient,
		"http://localhost:8888",
	)

	ctx := context.Background()
	req := &CreateRetryTaskRequest{
		MessageID:   "non-existent-msg",
		ConsumerID:  "consumer-1",
		TopicID:     "topic-1",
		RetryCount:  1,
		ScheduledAt: time.Now().Add(5 * time.Minute),
	}

	// 设置Mock期望
	mockMessagesModel.On("FindOne", ctx, "non-existent-msg").Return(nil, model.ErrNotFound)

	// 执行测试
	resp, err := service.CreateRetryTask(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "message not found")

	// 验证Mock调用
	mockMessagesModel.AssertExpectations(t)
}

// TestDelayTaskService_CancelDelayTask 测试取消延时任务
func TestDelayTaskService_CancelDelayTask(t *testing.T) {
	// 准备Mock
	mockDelayTasksModel := &MockDelayTasksModel{}
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDelayTaskClient := &MockDelayTaskClientForTest{}

	// 创建服务
	service := NewDelayTaskService(
		mockDelayTasksModel,
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockDelayTaskClient,
		"http://localhost:8888",
	)

	ctx := context.Background()
	taskID := "task-123"

	// 创建测试任务
	task := &model.DelayTasks{
		Id:             taskID,
		MessageId:      "msg-123",
		ConsumerId:     "consumer-1",
		TaskType:       "retry",
		Status:         "pending",
		ExternalTaskId: sql.NullString{String: "external-task-123", Valid: true},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 设置Mock期望
	mockDelayTasksModel.On("FindOne", ctx, taskID).Return(task, nil)
	mockDelayTaskClient.On("CancelTask", ctx, "external-task-123").Return(nil)
	mockDelayTasksModel.On("Update", ctx, mock.AnythingOfType("*model.DelayTasks")).Return(nil)

	// 执行测试
	err := service.CancelDelayTask(ctx, taskID)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockDelayTasksModel.AssertExpectations(t)
	mockDelayTaskClient.AssertExpectations(t)
}

// TestDelayTaskService_GetDelayTask 测试获取延时任务详情
func TestDelayTaskService_GetDelayTask(t *testing.T) {
	// 准备Mock
	mockDelayTasksModel := &MockDelayTasksModel{}
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDelayTaskClient := &MockDelayTaskClientForTest{}

	// 创建服务
	service := NewDelayTaskService(
		mockDelayTasksModel,
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockDelayTaskClient,
		"http://localhost:8888",
	)

	ctx := context.Background()
	taskID := "task-123"

	// 创建测试任务
	task := &model.DelayTasks{
		Id:             taskID,
		MessageId:      "msg-123",
		ConsumerId:     "consumer-1",
		TaskType:       "retry",
		Status:         "pending",
		ExternalTaskId: sql.NullString{String: "external-task-123", Valid: true},
		RetryCount:     1,
		ScheduledAt:    time.Now().Add(5 * time.Minute),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 设置Mock期望
	mockDelayTasksModel.On("FindOne", ctx, taskID).Return(task, nil)

	// 执行测试
	resp, err := service.GetDelayTask(ctx, taskID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, taskID, resp.ID)
	assert.Equal(t, "msg-123", resp.MessageID)
	assert.Equal(t, "consumer-1", resp.ConsumerID)
	assert.Equal(t, "retry", resp.TaskType)
	assert.Equal(t, "pending", resp.Status)
	assert.Equal(t, "external-task-123", resp.ExternalTaskID)
	assert.Equal(t, 1, resp.RetryCount)

	// 验证Mock调用
	mockDelayTasksModel.AssertExpectations(t)
}

// TestDelayTaskService_ListDelayTasks 测试获取延时任务列表
func TestDelayTaskService_ListDelayTasks(t *testing.T) {
	// 准备Mock
	mockDelayTasksModel := &MockDelayTasksModel{}
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockMessagesModel := &MockMessagesModel{}
	mockDelayTaskClient := &MockDelayTaskClientForTest{}

	// 创建服务
	service := NewDelayTaskService(
		mockDelayTasksModel,
		mockTopicsModel,
		mockConsumersModel,
		mockMessagesModel,
		mockDelayTaskClient,
		"http://localhost:8888",
	)

	ctx := context.Background()
	req := &ListDelayTasksRequest{
		MessageID: "msg-123",
		Status:    "pending",
		Page:      1,
		PageSize:  10,
	}

	// 创建测试任务列表
	tasks := []*model.DelayTasks{
		{
			Id:         "task-1",
			MessageId:  "msg-123",
			ConsumerId: "consumer-1",
			TaskType:   "retry",
			Status:     "pending",
			RetryCount: 1,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
		{
			Id:         "task-2",
			MessageId:  "msg-123",
			ConsumerId: "consumer-2",
			TaskType:   "retry",
			Status:     "pending",
			RetryCount: 1,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
	}

	// 设置Mock期望
	expectedConditions := map[string]interface{}{
		"message_id": "msg-123",
		"status":     "pending",
	}
	mockDelayTasksModel.On("FindWithConditions", ctx, expectedConditions, 0, 10).Return(tasks, int64(2), nil)

	// 执行测试
	resp, err := service.ListDelayTasks(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 2, len(resp.Tasks))
	assert.Equal(t, int64(2), resp.Total)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 2, resp.Size)

	// 验证Mock调用
	mockDelayTasksModel.AssertExpectations(t)
}
