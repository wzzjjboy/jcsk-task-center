package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"message-center/driver"
	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTopicsModel Topic模型的Mock
type MockTopicsModel struct {
	mock.Mock
}

func (m *MockTopicsModel) Insert(ctx context.Context, data *model.Topics) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockTopicsModel) FindOne(ctx context.Context, id string) (*model.Topics, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Topics), args.Error(1)
}

func (m *MockTopicsModel) FindOneByName(ctx context.Context, name string) (*model.Topics, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Topics), args.Error(1)
}

func (m *MockTopicsModel) Update(ctx context.Context, data *model.Topics) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockTopicsModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTopicsModel) FindWithPagination(ctx context.Context, offset, limit int) ([]*model.Topics, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*model.Topics), args.Get(1).(int64), args.Error(2)
}

// MockConsumersModel Consumer模型的Mock
type MockConsumersModel struct {
	mock.Mock
}

func (m *MockConsumersModel) Insert(ctx context.Context, data *model.Consumers) (sql.Result, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(sql.Result), args.Error(1)
}

func (m *MockConsumersModel) FindOne(ctx context.Context, id string) (*model.Consumers, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Consumers), args.Error(1)
}

func (m *MockConsumersModel) Update(ctx context.Context, data *model.Consumers) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

func (m *MockConsumersModel) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockConsumersModel) FindByTopicId(ctx context.Context, topicId string) ([]*model.Consumers, error) {
	args := m.Called(ctx, topicId)
	return args.Get(0).([]*model.Consumers), args.Error(1)
}

func (m *MockConsumersModel) FindWithPagination(ctx context.Context, offset, limit int) ([]*model.Consumers, int64, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*model.Consumers), args.Get(1).(int64), args.Error(2)
}

func (m *MockConsumersModel) FindByTopicIdWithPagination(ctx context.Context, topicId string, offset, limit int) ([]*model.Consumers, int64, error) {
	args := m.Called(ctx, topicId, offset, limit)
	return args.Get(0).([]*model.Consumers), args.Get(1).(int64), args.Error(2)
}

// MockQueueDriverFactory 队列驱动工厂的Mock
type MockQueueDriverFactory struct {
	mock.Mock
}

func (m *MockQueueDriverFactory) CreateDriver(config *driver.QueueDriverConfig) (driver.QueueDriver, error) {
	args := m.Called(config)
	return args.Get(0).(driver.QueueDriver), args.Error(1)
}

func (m *MockQueueDriverFactory) GetSupportedDrivers() []string {
	args := m.Called()
	return args.Get(0).([]string)
}

// MockSqlResult SQL结果的Mock
type MockSqlResult struct {
	mock.Mock
}

func (m *MockSqlResult) LastInsertId() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockSqlResult) RowsAffected() (int64, error) {
	args := m.Called()
	return args.Get(0).(int64), args.Error(1)
}

// TestCreateTopic 测试创建Topic
func TestCreateTopic(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.CreateTopicRequest{
		Name:           "test-topic",
		QueueDriver:    "rabbitmq",
		MaxRetryCount:  3,
		RetryIntervals: []int{30, 60, 300},
		Description:    "Test topic",
	}

	// 设置Mock期望
	mockDriverFactory.On("GetSupportedDrivers").Return([]string{"rabbitmq", "kafka", "redis"})
	mockTopicsModel.On("FindOneByName", ctx, "test-topic").Return(nil, model.ErrNotFound)
	mockTopicsModel.On("Insert", ctx, mock.AnythingOfType("*model.Topics")).Return(mockResult, nil)
	mockResult.On("LastInsertId").Return(int64(1), nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	// 执行测试
	resp, err := service.CreateTopic(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "test-topic", resp.Name)
	assert.Equal(t, "rabbitmq", resp.QueueDriver)
	assert.Equal(t, 3, resp.MaxRetryCount)
	assert.Equal(t, []int{30, 60, 300}, resp.RetryIntervals)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, "Test topic", resp.Description)

	// 验证Mock调用
	mockDriverFactory.AssertExpectations(t)
	mockTopicsModel.AssertExpectations(t)
}

// TestCreateTopic_UnsupportedDriver 测试创建Topic时使用不支持的驱动
func TestCreateTopic_UnsupportedDriver(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.CreateTopicRequest{
		Name:           "test-topic",
		QueueDriver:    "unsupported",
		MaxRetryCount:  3,
		RetryIntervals: []int{30, 60, 300},
		Description:    "Test topic",
	}

	// 设置Mock期望
	mockDriverFactory.On("GetSupportedDrivers").Return([]string{"rabbitmq", "kafka", "redis"})

	// 执行测试
	resp, err := service.CreateTopic(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "unsupported queue driver")

	// 验证Mock调用
	mockDriverFactory.AssertExpectations(t)
}

// TestCreateTopic_DuplicateName 测试创建重复名称的Topic
func TestCreateTopic_DuplicateName(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.CreateTopicRequest{
		Name:           "test-topic",
		QueueDriver:    "rabbitmq",
		MaxRetryCount:  3,
		RetryIntervals: []int{30, 60, 300},
		Description:    "Test topic",
	}

	// 创建已存在的Topic
	existingTopic := &model.Topics{
		Id:   "existing-id",
		Name: "test-topic",
	}

	// 设置Mock期望
	mockDriverFactory.On("GetSupportedDrivers").Return([]string{"rabbitmq", "kafka", "redis"})
	mockTopicsModel.On("FindOneByName", ctx, "test-topic").Return(existingTopic, nil)

	// 执行测试
	resp, err := service.CreateTopic(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "topic name already exists")

	// 验证Mock调用
	mockDriverFactory.AssertExpectations(t)
	mockTopicsModel.AssertExpectations(t)
}

// TestGetTopic 测试获取Topic详情
func TestGetTopic(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	topicID := "test-topic-id"

	// 创建测试Topic
	topic := &model.Topics{
		Id:             topicID,
		Name:           "test-topic",
		QueueDriver:    "rabbitmq",
		MaxRetryCount:  3,
		RetryIntervals: sql.NullString{String: "[30,60,300]", Valid: true},
		Status:         "active",
		Description:    sql.NullString{String: "Test topic", Valid: true},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, topicID).Return(topic, nil)

	// 执行测试
	resp, err := service.GetTopic(ctx, topicID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, topicID, resp.Id)
	assert.Equal(t, "test-topic", resp.Name)
	assert.Equal(t, "rabbitmq", resp.QueueDriver)
	assert.Equal(t, 3, resp.MaxRetryCount)
	assert.Equal(t, []int{30, 60, 300}, resp.RetryIntervals)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, "Test topic", resp.Description)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestDeleteTopic_WithConsumers 测试删除有消费者的Topic
func TestDeleteTopic_WithConsumers(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	topicID := "test-topic-id"

	// 创建测试Topic
	topic := &model.Topics{
		Id:   topicID,
		Name: "test-topic",
	}

	// 创建测试Consumer
	consumers := []*model.Consumers{
		{Id: "consumer-1", TopicId: topicID},
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, topicID).Return(topic, nil)
	mockConsumersModel.On("FindByTopicId", ctx, topicID).Return(consumers, nil)

	// 执行测试
	err := service.DeleteTopic(ctx, topicID)

	// 验证结果
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot delete topic with active consumers")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
}

// TestRegisterConsumer 测试注册消费者
func TestRegisterConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.RegisterConsumerRequest{
		TopicId:     "test-topic-id",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Headers:     map[string]string{"Authorization": "Bearer token"},
		Timeout:     30,
		Description: "Test consumer",
	}

	// 创建测试Topic
	topic := &model.Topics{
		Id:     "test-topic-id",
		Name:   "test-topic",
		Status: "active",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, "test-topic-id").Return(topic, nil)
	mockConsumersModel.On("Insert", ctx, mock.AnythingOfType("*model.Consumers")).Return(mockResult, nil)
	mockResult.On("LastInsertId").Return(int64(1), nil)
	mockResult.On("RowsAffected").Return(int64(1), nil)

	// 执行测试
	resp, err := service.RegisterConsumer(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "test-topic-id", resp.TopicId)
	assert.Equal(t, "test-consumer", resp.Name)
	assert.Equal(t, "http://localhost:8080/callback", resp.CallbackUrl)
	assert.Equal(t, map[string]string{"Authorization": "Bearer token"}, resp.Headers)
	assert.Equal(t, 30, resp.Timeout)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, "Test consumer", resp.Description)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
}

// TestRegisterConsumer_TopicNotFound 测试注册消费者时Topic不存在
func TestRegisterConsumer_TopicNotFound(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.RegisterConsumerRequest{
		TopicId:     "non-existent-topic",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Timeout:     30,
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, "non-existent-topic").Return(nil, model.ErrNotFound)

	// 执行测试
	resp, err := service.RegisterConsumer(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "topic not found")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestRegisterConsumer_TopicInactive 测试注册消费者时Topic不活跃
func TestRegisterConsumer_TopicInactive(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	req := &types.RegisterConsumerRequest{
		TopicId:     "test-topic-id",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Timeout:     30,
	}

	// 创建不活跃的Topic
	topic := &model.Topics{
		Id:     "test-topic-id",
		Name:   "test-topic",
		Status: "inactive",
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, "test-topic-id").Return(topic, nil)

	// 执行测试
	resp, err := service.RegisterConsumer(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "topic is not active")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
}

// TestUpdateConsumer 测试更新消费者
func TestUpdateConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	consumerID := "test-consumer-id"
	req := &types.UpdateConsumerRequest{
		CallbackUrl: "http://localhost:8081/callback",
		Headers:     map[string]string{"Authorization": "Bearer new-token"},
		Timeout:     60,
		Status:      "active",
		Description: "Updated consumer",
	}

	// 创建现有Consumer
	existingConsumer := &model.Consumers{
		Id:          consumerID,
		TopicId:     "test-topic-id",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Timeout:     30,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 设置Mock期望
	mockConsumersModel.On("FindOne", ctx, consumerID).Return(existingConsumer, nil)
	mockConsumersModel.On("Update", ctx, mock.AnythingOfType("*model.Consumers")).Return(nil)

	// 执行测试
	resp, err := service.UpdateConsumer(ctx, consumerID, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, consumerID, resp.Id)
	assert.Equal(t, "http://localhost:8081/callback", resp.CallbackUrl)
	assert.Equal(t, map[string]string{"Authorization": "Bearer new-token"}, resp.Headers)
	assert.Equal(t, 60, resp.Timeout)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, "Updated consumer", resp.Description)

	// 验证Mock调用
	mockConsumersModel.AssertExpectations(t)
}

// TestGetConsumer 测试获取消费者详情
func TestGetConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	consumerID := "test-consumer-id"

	// 创建测试Consumer
	consumer := &model.Consumers{
		Id:          consumerID,
		TopicId:     "test-topic-id",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Headers:     sql.NullString{String: `{"Authorization":"Bearer token"}`, Valid: true},
		Timeout:     30,
		Status:      "active",
		Description: sql.NullString{String: "Test consumer", Valid: true},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 设置Mock期望
	mockConsumersModel.On("FindOne", ctx, consumerID).Return(consumer, nil)

	// 执行测试
	resp, err := service.GetConsumer(ctx, consumerID)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, consumerID, resp.Id)
	assert.Equal(t, "test-topic-id", resp.TopicId)
	assert.Equal(t, "test-consumer", resp.Name)
	assert.Equal(t, "http://localhost:8080/callback", resp.CallbackUrl)
	assert.Equal(t, map[string]string{"Authorization": "Bearer token"}, resp.Headers)
	assert.Equal(t, 30, resp.Timeout)
	assert.Equal(t, "active", resp.Status)
	assert.Equal(t, "Test consumer", resp.Description)

	// 验证Mock调用
	mockConsumersModel.AssertExpectations(t)
}

// TestUnregisterConsumer 测试注销消费者
func TestUnregisterConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockDriverFactory := &MockQueueDriverFactory{}

	// 创建服务
	service := NewTopicService(mockTopicsModel, mockConsumersModel, mockDriverFactory)

	ctx := context.Background()
	consumerID := "test-consumer-id"

	// 创建测试Consumer
	consumer := &model.Consumers{
		Id:   consumerID,
		Name: "test-consumer",
	}

	// 设置Mock期望
	mockConsumersModel.On("FindOne", ctx, consumerID).Return(consumer, nil)
	mockConsumersModel.On("Delete", ctx, consumerID).Return(nil)

	// 执行测试
	err := service.UnregisterConsumer(ctx, consumerID)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockConsumersModel.AssertExpectations(t)
}
