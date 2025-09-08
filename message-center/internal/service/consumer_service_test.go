package service

import (
	"context"
	"testing"
	"time"

	"message-center/internal/model"
	"message-center/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestConsumerService_RegisterConsumer 测试注册消费者
func TestConsumerService_RegisterConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}
	mockResult := &MockSqlResult{}

	// 创建服务
	service := NewConsumerService(mockTopicsModel, mockConsumersModel)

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
	mockConsumersModel.On("FindByTopicId", ctx, "test-topic-id").Return([]*model.Consumers{}, nil)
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

// TestConsumerService_RegisterConsumer_InvalidRequest 测试注册消费者时请求无效
func TestConsumerService_RegisterConsumer_InvalidRequest(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}

	// 创建服务
	service := NewConsumerService(mockTopicsModel, mockConsumersModel)

	ctx := context.Background()

	// 测试用例
	testCases := []struct {
		name string
		req  *types.RegisterConsumerRequest
		err  string
	}{
		{
			name: "empty topic_id",
			req: &types.RegisterConsumerRequest{
				Name:        "test-consumer",
				CallbackUrl: "http://localhost:8080/callback",
				Timeout:     30,
			},
			err: "topic_id is required",
		},
		{
			name: "empty name",
			req: &types.RegisterConsumerRequest{
				TopicId:     "test-topic-id",
				CallbackUrl: "http://localhost:8080/callback",
				Timeout:     30,
			},
			err: "name is required",
		},
		{
			name: "empty callback_url",
			req: &types.RegisterConsumerRequest{
				TopicId: "test-topic-id",
				Name:    "test-consumer",
				Timeout: 30,
			},
			err: "callback_url is required",
		},
		{
			name: "invalid timeout",
			req: &types.RegisterConsumerRequest{
				TopicId:     "test-topic-id",
				Name:        "test-consumer",
				CallbackUrl: "http://localhost:8080/callback",
				Timeout:     0,
			},
			err: "timeout must be positive",
		},
		{
			name: "timeout too large",
			req: &types.RegisterConsumerRequest{
				TopicId:     "test-topic-id",
				Name:        "test-consumer",
				CallbackUrl: "http://localhost:8080/callback",
				Timeout:     400,
			},
			err: "timeout too large",
		},
		{
			name: "invalid URL",
			req: &types.RegisterConsumerRequest{
				TopicId:     "test-topic-id",
				Name:        "test-consumer",
				CallbackUrl: "invalid-url",
				Timeout:     30,
			},
			err: "invalid callback_url",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 执行测试
			resp, err := service.RegisterConsumer(ctx, tc.req)

			// 验证结果
			assert.Error(t, err)
			assert.Nil(t, resp)
			assert.Contains(t, err.Error(), tc.err)
		})
	}
}

// TestConsumerService_RegisterConsumer_DuplicateName 测试注册重复名称的消费者
func TestConsumerService_RegisterConsumer_DuplicateName(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}

	// 创建服务
	service := NewConsumerService(mockTopicsModel, mockConsumersModel)

	ctx := context.Background()
	req := &types.RegisterConsumerRequest{
		TopicId:     "test-topic-id",
		Name:        "test-consumer",
		CallbackUrl: "http://localhost:8080/callback",
		Timeout:     30,
	}

	// 创建测试Topic
	topic := &model.Topics{
		Id:     "test-topic-id",
		Name:   "test-topic",
		Status: "active",
	}

	// 创建已存在的Consumer
	existingConsumers := []*model.Consumers{
		{
			Id:      "existing-id",
			TopicId: "test-topic-id",
			Name:    "test-consumer",
		},
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, "test-topic-id").Return(topic, nil)
	mockConsumersModel.On("FindByTopicId", ctx, "test-topic-id").Return(existingConsumers, nil)

	// 执行测试
	resp, err := service.RegisterConsumer(ctx, req)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "consumer name already exists")

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
}

// TestConsumerService_UpdateConsumer 测试更新消费者
func TestConsumerService_UpdateConsumer(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}

	// 创建服务
	service := NewConsumerService(mockTopicsModel, mockConsumersModel)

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

// TestConsumerService_GetTopicConsumers 测试获取Topic的消费者列表
func TestConsumerService_GetTopicConsumers(t *testing.T) {
	// 准备Mock
	mockTopicsModel := &MockTopicsModel{}
	mockConsumersModel := &MockConsumersModel{}

	// 创建服务
	service := NewConsumerService(mockTopicsModel, mockConsumersModel)

	ctx := context.Background()
	topicID := "test-topic-id"
	req := &types.PageRequest{
		Page:     1,
		PageSize: 10,
	}

	// 创建测试Topic
	topic := &model.Topics{
		Id:   topicID,
		Name: "test-topic",
	}

	// 创建测试Consumers
	consumers := []*model.Consumers{
		{
			Id:          "consumer-1",
			TopicId:     topicID,
			Name:        "consumer-1",
			CallbackUrl: "http://localhost:8080/callback1",
			Timeout:     30,
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Id:          "consumer-2",
			TopicId:     topicID,
			Name:        "consumer-2",
			CallbackUrl: "http://localhost:8080/callback2",
			Timeout:     30,
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	// 设置Mock期望
	mockTopicsModel.On("FindOne", ctx, topicID).Return(topic, nil)
	mockConsumersModel.On("FindByTopicIdWithPagination", ctx, topicID, 0, 10).Return(consumers, int64(2), nil)

	// 执行测试
	resp, err := service.GetTopicConsumers(ctx, topicID, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(2), resp.Total)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 10, resp.PageSize)
	assert.Equal(t, 1, resp.Pages)
	assert.Len(t, resp.Items, 2)
	assert.Equal(t, "consumer-1", resp.Items[0].Name)
	assert.Equal(t, "consumer-2", resp.Items[1].Name)

	// 验证Mock调用
	mockTopicsModel.AssertExpectations(t)
	mockConsumersModel.AssertExpectations(t)
}

// TestConsumerService_ValidateURL 测试URL验证
func TestConsumerService_ValidateURL(t *testing.T) {
	service := &DefaultConsumerService{}

	testCases := []struct {
		name    string
		url     string
		isValid bool
	}{
		{"valid http URL", "http://localhost:8080/callback", true},
		{"valid https URL", "https://api.example.com/webhook", true},
		{"invalid scheme", "ftp://example.com/callback", false},
		{"no scheme", "localhost:8080/callback", false},
		{"no host", "http:///callback", false},
		{"invalid URL", "not-a-url", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := service.validateURL(tc.url)
			if tc.isValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
