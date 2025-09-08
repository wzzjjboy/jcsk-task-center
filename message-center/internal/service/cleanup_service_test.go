package service

import (
	"context"
	"testing"
	"time"

	"message-center/internal/cleanup"
	"message-center/internal/monitor"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCleanupService cleanup.CleanupService的Mock
type MockCleanupServiceForTest struct {
	mock.Mock
}

func (m *MockCleanupServiceForTest) GetConfigs(ctx context.Context) ([]*cleanup.CleanupConfig, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*cleanup.CleanupConfig), args.Error(1)
}

func (m *MockCleanupServiceForTest) UpdateConfig(ctx context.Context, dataType string, retentionDays int, enabled bool) error {
	args := m.Called(ctx, dataType, retentionDays, enabled)
	return args.Error(0)
}

func (m *MockCleanupServiceForTest) ManualCleanup(ctx context.Context, dataType string) error {
	args := m.Called(ctx, dataType)
	return args.Error(0)
}

func (m *MockCleanupServiceForTest) ExecuteScheduledCleanup(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockCleanupServiceForTest) GetCleanupStats(ctx context.Context, days int) ([]*cleanup.CleanupStats, error) {
	args := m.Called(ctx, days)
	return args.Get(0).([]*cleanup.CleanupStats), args.Error(1)
}

func (m *MockCleanupServiceForTest) RecordCleanupStats(ctx context.Context, stats *cleanup.CleanupStats) error {
	args := m.Called(ctx, stats)
	return args.Error(0)
}

// MockCleanupConfigsModel CleanupConfigsModel的Mock
type MockCleanupConfigsModel struct {
	mock.Mock
}

// MockCleanupStatsModel CleanupStatsModel的Mock
type MockCleanupStatsModel struct {
	mock.Mock
}

// MockAlertServiceForTest AlertService的Mock
type MockAlertServiceForTest struct {
	mock.Mock
}

func (m *MockAlertServiceForTest) AddAlertRule(ctx context.Context, rule *AlertRuleRequest) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockAlertServiceForTest) RemoveAlertRule(ctx context.Context, ruleName string) error {
	args := m.Called(ctx, ruleName)
	return args.Error(0)
}

func (m *MockAlertServiceForTest) GetAlertRules(ctx context.Context) ([]*AlertRuleResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*AlertRuleResponse), args.Error(1)
}

func (m *MockAlertServiceForTest) TriggerAlert(ctx context.Context, alert *AlertRequest) error {
	args := m.Called(ctx, alert)
	return args.Error(0)
}

func (m *MockAlertServiceForTest) ResolveAlert(ctx context.Context, alertID string) error {
	args := m.Called(ctx, alertID)
	return args.Error(0)
}

func (m *MockAlertServiceForTest) GetActiveAlerts(ctx context.Context) ([]*AlertResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*AlertResponse), args.Error(1)
}

func (m *MockAlertServiceForTest) GetAlertHistory(ctx context.Context, req *AlertHistoryRequest) (*AlertHistoryResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*AlertHistoryResponse), args.Error(1)
}

func (m *MockAlertServiceForTest) StartAlerting(ctx context.Context, monitorService MonitorService, interval time.Duration) {
	m.Called(ctx, monitorService, interval)
}

func (m *MockAlertServiceForTest) StopAlerting() {
	m.Called()
}

func (m *MockAlertServiceForTest) TestAlertRule(ctx context.Context, rule *AlertRuleRequest) (*TestAlertResult, error) {
	args := m.Called(ctx, rule)
	return args.Get(0).(*TestAlertResult), args.Error(1)
}

// MockMonitorServiceForTest MonitorService的Mock
type MockMonitorServiceForTest struct {
	mock.Mock
}

func (m *MockMonitorServiceForTest) RecordMessageProduced(topicName string, success bool, duration time.Duration) {
	m.Called(topicName, success, duration)
}

func (m *MockMonitorServiceForTest) RecordMessageConsumed(topicName string, consumerName string, success bool, duration time.Duration) {
	m.Called(topicName, consumerName, success, duration)
}

func (m *MockMonitorServiceForTest) RecordQueueConnection(driverType string, success bool, duration time.Duration) {
	m.Called(driverType, success, duration)
}

func (m *MockMonitorServiceForTest) RecordError(errorType string, topicName string, details string) {
	m.Called(errorType, topicName, details)
}

func (m *MockMonitorServiceForTest) GetMetricsSnapshot() *monitor.MetricsSnapshot {
	args := m.Called()
	return args.Get(0).(*monitor.MetricsSnapshot)
}

func (m *MockMonitorServiceForTest) GetPrometheusMetrics() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockMonitorServiceForTest) GetTopicStatistics(ctx context.Context, topicName string) (*TopicStatistics, error) {
	args := m.Called(ctx, topicName)
	return args.Get(0).(*TopicStatistics), args.Error(1)
}

func (m *MockMonitorServiceForTest) GetHealthStatus() *HealthStatus {
	args := m.Called()
	return args.Get(0).(*HealthStatus)
}

func (m *MockMonitorServiceForTest) ResetMetrics() {
	m.Called()
}

// TestCleanupService_GetCleanupConfigs 测试获取清理配置
func TestCleanupService_GetCleanupConfigs(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()

	// 创建测试数据
	configs := []*cleanup.CleanupConfig{
		{
			ID:            "config-1",
			DataType:      "messages",
			RetentionDays: 30,
			BatchSize:     1000,
			Enabled:       true,
			LastCleanupAt: time.Now().Add(-24 * time.Hour),
		},
		{
			ID:            "config-2",
			DataType:      "message_logs",
			RetentionDays: 7,
			BatchSize:     500,
			Enabled:       false,
		},
	}

	// 设置Mock期望
	mockCleanupService.On("GetConfigs", ctx).Return(configs, nil)

	// 执行测试
	responses, err := service.GetCleanupConfigs(ctx)

	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, responses, 2)

	assert.Equal(t, "config-1", responses[0].ID)
	assert.Equal(t, "messages", responses[0].DataType)
	assert.Equal(t, 30, responses[0].RetentionDays)
	assert.Equal(t, 1000, responses[0].BatchSize)
	assert.True(t, responses[0].Enabled)
	assert.NotNil(t, responses[0].LastCleanupAt)

	assert.Equal(t, "config-2", responses[1].ID)
	assert.Equal(t, "message_logs", responses[1].DataType)
	assert.Equal(t, 7, responses[1].RetentionDays)
	assert.Equal(t, 500, responses[1].BatchSize)
	assert.False(t, responses[1].Enabled)
	assert.Nil(t, responses[1].LastCleanupAt)

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
}

// TestCleanupService_UpdateCleanupConfig 测试更新清理配置
func TestCleanupService_UpdateCleanupConfig(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()
	req := &UpdateCleanupConfigRequest{
		DataType:      "messages",
		RetentionDays: 60,
		BatchSize:     2000,
		Enabled:       true,
	}

	// 设置Mock期望
	mockCleanupService.On("UpdateConfig", ctx, "messages", 60, true).Return(nil)

	// 执行测试
	err := service.UpdateCleanupConfig(ctx, req)

	// 验证结果
	assert.NoError(t, err)

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
}

// TestCleanupService_UpdateCleanupConfig_InvalidRequest 测试无效的更新请求
func TestCleanupService_UpdateCleanupConfig_InvalidRequest(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	// mockCleanupConfigsModel := &MockCleanupConfigsModel{}
	// mockCleanupStatsModel := &MockCleanupStatsModel{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()

	// 测试空数据类型
	t.Run("Empty DataType", func(t *testing.T) {
		req := &UpdateCleanupConfigRequest{
			DataType:      "",
			RetentionDays: 30,
			Enabled:       true,
		}

		err := service.UpdateCleanupConfig(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "data_type cannot be empty")
	})

	// 测试无效数据类型
	t.Run("Invalid DataType", func(t *testing.T) {
		req := &UpdateCleanupConfigRequest{
			DataType:      "invalid_type",
			RetentionDays: 30,
			Enabled:       true,
		}

		err := service.UpdateCleanupConfig(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid data_type")
	})

	// 测试无效保留天数
	t.Run("Invalid RetentionDays", func(t *testing.T) {
		req := &UpdateCleanupConfigRequest{
			DataType:      "messages",
			RetentionDays: 0,
			Enabled:       true,
		}

		err := service.UpdateCleanupConfig(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "retention_days must be between 1 and 3650")
	})

	// 测试无效批次大小
	t.Run("Invalid BatchSize", func(t *testing.T) {
		req := &UpdateCleanupConfigRequest{
			DataType:      "messages",
			RetentionDays: 30,
			BatchSize:     50, // 小于最小值100
			Enabled:       true,
		}

		err := service.UpdateCleanupConfig(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "batch_size must be between 100 and 10000")
	})
}

// TestCleanupService_TriggerManualCleanup 测试手动触发清理
func TestCleanupService_TriggerManualCleanup(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	// mockCleanupConfigsModel := &MockCleanupConfigsModel{}
	// mockCleanupStatsModel := &MockCleanupStatsModel{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()
	dataType := "messages"

	// 设置Mock期望
	mockCleanupService.On("ManualCleanup", ctx, dataType).Return(nil)
	mockMonitorService.On("RecordError", "cleanup_execution", dataType, mock.AnythingOfType("string")).Return()

	// 执行测试
	result, err := service.TriggerManualCleanup(ctx, dataType)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, dataType, result.DataType)
	assert.Equal(t, "running", result.Status)
	assert.NotEmpty(t, result.TaskID)
	assert.True(t, time.Since(result.StartTime) < time.Second)

	// 等待异步任务完成
	time.Sleep(100 * time.Millisecond)

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
	mockMonitorService.AssertExpectations(t)
}

// TestCleanupService_GetCleanupStatistics 测试获取清理统计
func TestCleanupService_GetCleanupStatistics(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	// mockCleanupConfigsModel := &MockCleanupConfigsModel{}
	// mockCleanupStatsModel := &MockCleanupStatsModel{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()
	req := &CleanupStatsRequest{
		DataType: "messages",
		Days:     7,
		Page:     1,
		PageSize: 10,
	}

	// 创建测试数据
	stats := []*cleanup.CleanupStats{
		{
			ID:           "stat-1",
			DataType:     "messages",
			DeletedCount: 100,
			Duration:     5 * time.Minute,
			Success:      true,
			StartTime:    time.Now().Add(-2 * time.Hour),
			EndTime:      time.Now().Add(-2*time.Hour + 5*time.Minute),
		},
		{
			ID:           "stat-2",
			DataType:     "messages",
			DeletedCount: 50,
			Duration:     3 * time.Minute,
			Success:      true,
			StartTime:    time.Now().Add(-1 * time.Hour),
			EndTime:      time.Now().Add(-1*time.Hour + 3*time.Minute),
		},
		{
			ID:           "stat-3",
			DataType:     "message_logs",
			DeletedCount: 0,
			Duration:     1 * time.Minute,
			Success:      false,
			ErrorMessage: "connection failed",
			StartTime:    time.Now().Add(-30 * time.Minute),
			EndTime:      time.Now().Add(-29 * time.Minute),
		},
	}

	// 设置Mock期望
	mockCleanupService.On("GetCleanupStats", ctx, 7).Return(stats, nil)

	// 执行测试
	response, err := service.GetCleanupStatistics(ctx, req)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Statistics, 2) // 只有messages类型的统计
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 2, response.Size)

	// 验证汇总信息
	assert.Equal(t, 3, response.Summary.TotalCleanups)
	assert.Equal(t, 2, response.Summary.SuccessfulRuns)
	assert.Equal(t, 1, response.Summary.FailedRuns)
	assert.InDelta(t, 0.667, response.Summary.SuccessRate, 0.001) // 2/3
	assert.Equal(t, 150, response.Summary.TotalDeleted)           // 100+50+0

	// 验证Mock调用
	mockCleanupService.AssertExpectations(t)
}

// TestCleanupService_StartStopScheduledCleanup 测试启动停止定时清理
func TestCleanupService_StartStopScheduledCleanup(t *testing.T) {
	// 准备Mock
	mockCleanupService := &MockCleanupServiceForTest{}
	// mockCleanupConfigsModel := &MockCleanupConfigsModel{}
	// mockCleanupStatsModel := &MockCleanupStatsModel{}
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupService(
		mockCleanupService,
		mockAlertService,
		mockMonitorService,
	)

	ctx := context.Background()

	// 测试启动定时清理
	err := service.StartScheduledCleanup(ctx)
	assert.NoError(t, err)

	// 验证状态
	status := service.GetCleanupStatus()
	assert.True(t, status.SchedulerRunning)
	assert.Contains(t, status.NextScheduled, "scheduled_cleanup")

	// 测试重复启动
	err = service.StartScheduledCleanup(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already running")

	// 测试停止定时清理
	err = service.StopScheduledCleanup()
	assert.NoError(t, err)

	// 验证状态
	status = service.GetCleanupStatus()
	assert.False(t, status.SchedulerRunning)

	// 测试重复停止
	err = service.StopScheduledCleanup()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not running")
}
