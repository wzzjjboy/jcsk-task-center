package message

import (
	"context"
	"testing"

	"message-center/driver"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockProducerService ProducerService的Mock
type MockProducerService struct {
	mock.Mock
}

func (m *MockProducerService) PublishMessage(ctx context.Context, req *types.PublishMessageRequest) (*types.PublishMessageResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*types.PublishMessageResponse), args.Error(1)
}

func (m *MockProducerService) GetQueueStatus(ctx context.Context, topicName string) (*driver.QueueStatus, error) {
	args := m.Called(ctx, topicName)
	return args.Get(0).(*driver.QueueStatus), args.Error(1)
}

// TestPublishMessageLogic_PublishMessage 测试发布消息
func TestPublishMessageLogic_PublishMessage(t *testing.T) {
	// 准备Mock
	mockProducerService := &MockProducerService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		ProducerService: mockProducerService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewPublishMessageLogic(ctx, svcCtx)

	// 测试成功发布消息
	t.Run("Success", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "test-topic",
			Content:   "test message content",
			Headers: map[string]string{
				"custom-header": "custom-value",
			},
			TraceId: "trace-123",
		}

		expectedResp := &types.PublishMessageResponse{
			MessageId: "msg-123",
			Status:    "success",
			Message:   "Message published successfully",
		}

		// 设置Mock期望
		mockProducerService.On("PublishMessage", ctx, req).Return(expectedResp, nil)

		// 执行测试
		resp, err := logic.PublishMessage(req)

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "msg-123", resp.MessageId)
		assert.Equal(t, "success", resp.Status)
		assert.Equal(t, "Message published successfully", resp.Message)

		// 验证Mock调用
		mockProducerService.AssertExpectations(t)
	})

	// 重置Mock
	mockProducerService.ExpectedCalls = nil

	// 测试发布失败
	t.Run("Failure", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "non-existent-topic",
			Content:   "test message content",
		}

		// 设置Mock期望
		mockProducerService.On("PublishMessage", ctx, req).Return(
			(*types.PublishMessageResponse)(nil),
			assert.AnError,
		)

		// 执行测试
		resp, err := logic.PublishMessage(req)

		// 验证结果
		assert.NoError(t, err) // logic层不返回错误，而是在响应中包含错误信息
		assert.NotNil(t, resp)
		assert.Equal(t, "failed", resp.Status)
		assert.Contains(t, resp.Message, "assert.AnError")

		// 验证Mock调用
		mockProducerService.AssertExpectations(t)
	})
}

// TestPublishMessageLogic_ValidateRequest 测试请求验证
func TestPublishMessageLogic_ValidateRequest(t *testing.T) {
	// 准备Mock
	mockProducerService := &MockProducerService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		ProducerService: mockProducerService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewPublishMessageLogic(ctx, svcCtx)

	// 测试空TopicName
	t.Run("Empty TopicName", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "",
			Content:   "test message content",
		}

		// 设置Mock期望
		mockProducerService.On("PublishMessage", ctx, req).Return(
			(*types.PublishMessageResponse)(nil),
			assert.AnError,
		)

		// 执行测试
		resp, err := logic.PublishMessage(req)

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "failed", resp.Status)

		// 验证Mock调用
		mockProducerService.AssertExpectations(t)
	})

	// 重置Mock
	mockProducerService.ExpectedCalls = nil

	// 测试空Content
	t.Run("Empty Content", func(t *testing.T) {
		req := &types.PublishMessageRequest{
			TopicName: "test-topic",
			Content:   "",
		}

		// 设置Mock期望
		mockProducerService.On("PublishMessage", ctx, req).Return(
			(*types.PublishMessageResponse)(nil),
			assert.AnError,
		)

		// 执行测试
		resp, err := logic.PublishMessage(req)

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "failed", resp.Status)

		// 验证Mock调用
		mockProducerService.AssertExpectations(t)
	})
}

// TestPublishMessageLogic_WithHeaders 测试带Headers的消息发布
func TestPublishMessageLogic_WithHeaders(t *testing.T) {
	// 准备Mock
	mockProducerService := &MockProducerService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		ProducerService: mockProducerService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewPublishMessageLogic(ctx, svcCtx)

	req := &types.PublishMessageRequest{
		TopicName: "test-topic",
		Content:   "test message with headers",
		Headers: map[string]string{
			"user-id":      "user-123",
			"request-id":   "req-456",
			"content-type": "application/json",
		},
		TraceId: "trace-789",
	}

	expectedResp := &types.PublishMessageResponse{
		MessageId: "msg-456",
		Status:    "success",
		Message:   "Message published successfully",
	}

	// 设置Mock期望
	mockProducerService.On("PublishMessage", ctx, req).Return(expectedResp, nil)

	// 执行测试
	resp, err := logic.PublishMessage(req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "msg-456", resp.MessageId)
	assert.Equal(t, "success", resp.Status)

	// 验证Mock调用
	mockProducerService.AssertExpectations(t)
}

// TestPublishMessageLogic_WithoutTraceId 测试不提供TraceId的消息发布
func TestPublishMessageLogic_WithoutTraceId(t *testing.T) {
	// 准备Mock
	mockProducerService := &MockProducerService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		ProducerService: mockProducerService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewPublishMessageLogic(ctx, svcCtx)

	req := &types.PublishMessageRequest{
		TopicName: "test-topic",
		Content:   "test message without trace id",
	}

	expectedResp := &types.PublishMessageResponse{
		MessageId: "msg-789",
		Status:    "success",
		Message:   "Message published successfully",
	}

	// 设置Mock期望
	mockProducerService.On("PublishMessage", ctx, req).Return(expectedResp, nil)

	// 执行测试
	resp, err := logic.PublishMessage(req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "msg-789", resp.MessageId)
	assert.Equal(t, "success", resp.Status)

	// 验证Mock调用
	mockProducerService.AssertExpectations(t)
}
