package admin

import (
	"context"
	"testing"
	"time"

	"message-center/internal/service"
	"message-center/internal/svc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCleanupService CleanupService的Mock
type MockCleanupService struct {
	mock.Mock
}

func (m *MockCleanupService) GetCleanupConfigs(ctx context.Context) ([]*service.CleanupConfigResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*service.CleanupConfigResponse), args.Error(1)
}

func (m *MockCleanupService) UpdateCleanupConfig(ctx context.Context, req *service.UpdateCleanupConfigRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockCleanupService) TriggerManualCleanup(ctx context.Context, dataType string) (*service.CleanupResult, error) {
	args := m.Called(ctx, dataType)
	return args.Get(0).(*service.CleanupResult), args.Error(1)
}

func (m *MockCleanupService) GetCleanupStatistics(ctx context.Context, req *service.CleanupStatsRequest) (*service.CleanupStatsResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.CleanupStatsResponse), args.Error(1)
}

func (m *MockCleanupService) StartScheduledCleanup(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockCleanupService) StopScheduledCleanup() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockCleanupService) GetCleanupStatus() *service.CleanupStatus {
	args := m.Called()
	return args.Get(0).(*service.CleanupStatus)
}

func (m *MockCleanupService) GetCleanupMetrics() *service.CleanupMetricsSnapshot {
	args := m.Called()
	return args.Get(0).(*service.CleanupMetricsSnapshot)
}

func (m *MockCleanupService) GetCleanupHealth() *service.CleanupHealthStatus {
	args := m.Called()
	return args.Get(0).(*service.CleanupHealthStatus)
}

func (m *MockCleanupService) ResetCleanupMetrics() {
	m.Called()
}

// TestGetCleanupConfigsLogic_GetCleanupConfigs 测试获取清理配置
func TestGetCleanupConfigsLogic_GetCleanupConfigs(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		CleanupService: mockCleanupService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewGetCleanupConfigsLogic(ctx, svcCtx)

	// 测试成功获取配置
	t.Run("Success", func(t *testing.T) {
		now := time.Now()
		lastCleanupAt := now.Add(-24 * time.Hour)
		expectedConfigs := []*service.CleanupConfigResponse{
			{
				ID:            "cleanup-001",
				DataType:      "messages",
				RetentionDays: 30,
				Enabled:       true,
				LastCleanupAt: &lastCleanupAt,
				CreatedAt:     now.Add(-7 * 24 * time.Hour),
				UpdatedAt:     now.Add(-1 * time.Hour),
			},
			{
				ID:            "cleanup-002",
				DataType:      "message_logs",
				RetentionDays: 30,
				Enabled:       true,
				LastCleanupAt: &lastCleanupAt,
				CreatedAt:     now.Add(-7 * 24 * time.Hour),
				UpdatedAt:     now.Add(-1 * time.Hour),
			},
		}

		// 设置Mock期望
		mockCleanupService.On("GetCleanupConfigs", ctx).Return(expectedConfigs, nil)

		// 执行测试
		resp, err := logic.GetCleanupConfigs()

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Len(t, resp.Items, 2)
		assert.Equal(t, "cleanup-001", resp.Items[0].Id)
		assert.Equal(t, "messages", resp.Items[0].DataType)
		assert.Equal(t, 30, resp.Items[0].RetentionDays)
		assert.True(t, resp.Items[0].Enabled)

		// 验证Mock调用
		mockCleanupService.AssertExpectations(t)
	})

	// 重置Mock
	mockCleanupService.ExpectedCalls = nil

	// 测试服务未初始化
	t.Run("Service Not Initialized", func(t *testing.T) {
		// 创建没有CleanupService的ServiceContext
		svcCtxWithoutService := &svc.ServiceContext{
			CleanupService: nil,
		}

		logicWithoutService := NewGetCleanupConfigsLogic(ctx, svcCtxWithoutService)

		// 执行测试
		resp, err := logicWithoutService.GetCleanupConfigs()

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Empty(t, resp.Items)
	})

	// 重置Mock
	mockCleanupService.ExpectedCalls = nil

	// 测试服务调用失败
	t.Run("Service Call Failed", func(t *testing.T) {
		// 设置Mock期望
		mockCleanupService.On("GetCleanupConfigs", ctx).Return(
			([]*service.CleanupConfigResponse)(nil),
			assert.AnError,
		)

		// 执行测试
		resp, err := logic.GetCleanupConfigs()

		// 验证结果
		assert.NoError(t, err) // Logic层不返回错误，而是返回空列表
		assert.NotNil(t, resp)
		assert.Empty(t, resp.Items)

		// 验证Mock调用
		mockCleanupService.AssertExpectations(t)
	})
}

// TestGetCleanupConfigsLogic_EmptyConfigs 测试空配置列表
func TestGetCleanupConfigsLogic_EmptyConfigs(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		CleanupService: mockCleanupService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewGetCleanupConfigsLogic(ctx, svcCtx)

	// 设置Mock期望
	mockCleanupService.On("GetCleanupConfigs", ctx).Return([]*service.CleanupConfigResponse{}, nil)

	// 执行测试
	resp, err := logic.GetCleanupConfigs()

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Empty(t, resp.Items)

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
}

// TestGetCleanupConfigsLogic_TimeFormatting 测试时间格式化
func TestGetCleanupConfigsLogic_TimeFormatting(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupService{}

	// 创建ServiceContext
	svcCtx := &svc.ServiceContext{
		CleanupService: mockCleanupService,
	}

	// 创建Logic
	ctx := context.Background()
	logic := NewGetCleanupConfigsLogic(ctx, svcCtx)

	// 准备测试时间
	testTime := time.Date(2023, 12, 25, 15, 30, 45, 0, time.UTC)
	expectedTimeStr := "2023-12-25T15:30:45Z"

	expectedConfigs := []*service.CleanupConfigResponse{
		{
			ID:            "cleanup-001",
			DataType:      "messages",
			RetentionDays: 30,
			Enabled:       true,
			LastCleanupAt: &testTime,
			CreatedAt:     testTime,
			UpdatedAt:     testTime,
		},
	}

	// 设置Mock期望
	mockCleanupService.On("GetCleanupConfigs", ctx).Return(expectedConfigs, nil)

	// 执行测试
	resp, err := logic.GetCleanupConfigs()

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Len(t, resp.Items, 1)
	assert.Equal(t, expectedTimeStr, resp.Items[0].LastCleanupAt)
	assert.Equal(t, expectedTimeStr, resp.Items[0].CreatedAt)
	assert.Equal(t, expectedTimeStr, resp.Items[0].UpdatedAt)

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
}
