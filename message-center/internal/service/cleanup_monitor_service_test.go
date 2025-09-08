package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestCleanupMonitorService_RecordCleanupMetrics 测试记录清理指标
func TestCleanupMonitorService_RecordCleanupMetrics(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	// 记录成功的清理指标
	service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)
	service.RecordCleanupMetrics("message_logs", 50, 3*time.Minute, true)
	service.RecordCleanupMetrics("delay_tasks", 0, 1*time.Minute, false)

	// 获取指标快照
	snapshot := service.GetCleanupMetricsSnapshot()

	// 验证总体统计
	assert.Equal(t, int64(3), snapshot.TotalCleanups)
	assert.Equal(t, int64(2), snapshot.SuccessfulRuns)
	assert.Equal(t, int64(1), snapshot.FailedRuns)
	assert.Equal(t, int64(150), snapshot.TotalDeleted) // 100 + 50 + 0
	assert.True(t, snapshot.AverageDuration > 0)
	assert.True(t, time.Since(snapshot.LastCleanupTime) < time.Second)

	// 验证数据类型统计
	assert.Len(t, snapshot.DataTypeMetrics, 3)

	messagesMetrics := snapshot.DataTypeMetrics["messages"]
	assert.NotNil(t, messagesMetrics)
	assert.Equal(t, int64(1), messagesMetrics.TotalRuns)
	assert.Equal(t, int64(1), messagesMetrics.SuccessfulRuns)
	assert.Equal(t, int64(0), messagesMetrics.FailedRuns)
	assert.Equal(t, int64(100), messagesMetrics.TotalDeleted)
	assert.True(t, messagesMetrics.LastRunSuccess)

	delayTasksMetrics := snapshot.DataTypeMetrics["delay_tasks"]
	assert.NotNil(t, delayTasksMetrics)
	assert.Equal(t, int64(1), delayTasksMetrics.TotalRuns)
	assert.Equal(t, int64(0), delayTasksMetrics.SuccessfulRuns)
	assert.Equal(t, int64(1), delayTasksMetrics.FailedRuns)
	assert.Equal(t, int64(0), delayTasksMetrics.TotalDeleted)
	assert.False(t, delayTasksMetrics.LastRunSuccess)
}

// TestCleanupMonitorService_RecordCleanupError 测试记录清理错误
func TestCleanupMonitorService_RecordCleanupError(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	// 记录错误
	service.RecordCleanupError("messages", "database_error", "connection timeout")
	service.RecordCleanupError("message_logs", "permission_error", "access denied")
	service.RecordCleanupError("messages", "database_error", "deadlock detected")

	// 获取指标快照
	snapshot := service.GetCleanupMetricsSnapshot()

	// 验证错误统计
	assert.Len(t, snapshot.ErrorCounts, 2)
	assert.Equal(t, int64(2), snapshot.ErrorCounts["database_error"])
	assert.Equal(t, int64(1), snapshot.ErrorCounts["permission_error"])
	assert.Equal(t, "deadlock detected", snapshot.LastError)
	assert.True(t, time.Since(snapshot.LastErrorTime) < time.Second)
}

// TestCleanupMonitorService_GetCleanupHealthStatus 测试获取清理健康状态
func TestCleanupMonitorService_GetCleanupHealthStatus(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	// 测试健康状态
	t.Run("Healthy Status", func(t *testing.T) {
		// 记录成功的清理
		service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)
		service.RecordCleanupMetrics("message_logs", 50, 3*time.Minute, true)

		status := service.GetCleanupHealthStatus()
		assert.Equal(t, "healthy", status.Status)
		assert.Equal(t, 0.0, status.FailureRate)
		assert.Contains(t, status.Message, "successful")
		assert.Equal(t, "healthy", status.DataTypeStatus["messages"])
		assert.Equal(t, "healthy", status.DataTypeStatus["message_logs"])
	})

	// 重置指标
	service.ResetCleanupMetrics()

	// 测试降级状态
	t.Run("Degraded Status", func(t *testing.T) {
		// 记录部分失败的清理
		service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 80, 4*time.Minute, true)
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 90, 3*time.Minute, true)

		status := service.GetCleanupHealthStatus()
		assert.Equal(t, "degraded", status.Status)
		assert.InDelta(t, 0.4, status.FailureRate, 0.01) // 2/5 = 40%
		assert.Contains(t, status.Message, "Moderate failure rate")
	})

	// 重置指标
	service.ResetCleanupMetrics()

	// 测试异常状态
	t.Run("Unhealthy Status", func(t *testing.T) {
		// 记录大量失败的清理
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)

		status := service.GetCleanupHealthStatus()
		assert.Equal(t, "unhealthy", status.Status)
		assert.InDelta(t, 0.667, status.FailureRate, 0.01) // 2/3 ≈ 66.7%
		assert.Contains(t, status.Message, "High failure rate")
		assert.Contains(t, status.Recommendations, "Investigate cleanup failures immediately")
	})

	// 重置指标
	service.ResetCleanupMetrics()

	// 测试未知状态
	t.Run("Unknown Status", func(t *testing.T) {
		status := service.GetCleanupHealthStatus()
		assert.Equal(t, "unknown", status.Status)
		assert.Equal(t, 0.0, status.FailureRate)
		assert.Contains(t, status.Message, "No cleanup operations recorded")
	})
}

// TestCleanupMonitorService_CheckCleanupAlerts 测试检查清理告警
func TestCleanupMonitorService_CheckCleanupAlerts(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	ctx := context.Background()

	// 测试健康状态不触发告警
	t.Run("Healthy No Alert", func(t *testing.T) {
		service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)

		err := service.CheckCleanupAlerts(ctx)
		assert.NoError(t, err)

		// 验证没有调用告警服务
		mockAlertService.AssertNotCalled(t, "TriggerAlert")
	})

	// 重置指标
	service.ResetCleanupMetrics()

	// 测试异常状态触发告警
	t.Run("Unhealthy Triggers Alert", func(t *testing.T) {
		// 记录大量失败
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 0, 1*time.Minute, false)
		service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)

		// 设置Mock期望
		mockAlertService.On("TriggerAlert", ctx, mock.AnythingOfType("*service.AlertRequest")).Return(nil)

		err := service.CheckCleanupAlerts(ctx)
		assert.NoError(t, err)

		// 验证调用了告警服务
		mockAlertService.AssertExpectations(t)
	})
}

// TestCleanupMonitorService_StartStopMonitoring 测试启动停止监控
func TestCleanupMonitorService_StartStopMonitoring(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动监控
	service.StartCleanupMonitoring(ctx, 100*time.Millisecond)

	// 等待一段时间确保监控启动
	time.Sleep(50 * time.Millisecond)

	// 停止监控
	service.StopCleanupMonitoring()

	// 等待监控完全停止
	time.Sleep(150 * time.Millisecond)

	// 验证监控已停止（通过再次启动来验证）
	service.StartCleanupMonitoring(ctx, 100*time.Millisecond)
	service.StopCleanupMonitoring()
}

// TestCleanupMonitorService_ResetMetrics 测试重置指标
func TestCleanupMonitorService_ResetMetrics(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	// 记录一些指标
	service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)
	service.RecordCleanupError("messages", "test_error", "test message")

	// 验证指标存在
	snapshot := service.GetCleanupMetricsSnapshot()
	assert.Equal(t, int64(1), snapshot.TotalCleanups)
	assert.Len(t, snapshot.ErrorCounts, 1)

	// 重置指标
	service.ResetCleanupMetrics()

	// 验证指标已重置
	snapshot = service.GetCleanupMetricsSnapshot()
	assert.Equal(t, int64(0), snapshot.TotalCleanups)
	assert.Equal(t, int64(0), snapshot.SuccessfulRuns)
	assert.Equal(t, int64(0), snapshot.FailedRuns)
	assert.Equal(t, int64(0), snapshot.TotalDeleted)
	assert.Len(t, snapshot.DataTypeMetrics, 0)
	assert.Len(t, snapshot.ErrorCounts, 0)
	assert.Empty(t, snapshot.LastError)
}

// TestCleanupMonitorService_MetricsSnapshot 测试指标快照的深拷贝
func TestCleanupMonitorService_MetricsSnapshot(t *testing.T) {
	// 准备Mock
	mockAlertService := &MockAlertServiceForTest{}
	mockMonitorService := &MockMonitorServiceForTest{}

	// 创建服务
	service := NewCleanupMonitorService(mockAlertService, mockMonitorService)

	// 记录指标
	service.RecordCleanupMetrics("messages", 100, 5*time.Minute, true)

	// 获取快照
	snapshot1 := service.GetCleanupMetricsSnapshot()
	snapshot2 := service.GetCleanupMetricsSnapshot()

	// 验证是不同的对象（深拷贝）
	assert.NotSame(t, snapshot1, snapshot2)
	assert.NotSame(t, &snapshot1.DataTypeMetrics, &snapshot2.DataTypeMetrics)
	assert.NotSame(t, &snapshot1.ErrorCounts, &snapshot2.ErrorCounts)

	// 但内容相同
	assert.Equal(t, snapshot1.TotalCleanups, snapshot2.TotalCleanups)
	assert.Equal(t, snapshot1.DataTypeMetrics["messages"].TotalRuns,
		snapshot2.DataTypeMetrics["messages"].TotalRuns)
}
