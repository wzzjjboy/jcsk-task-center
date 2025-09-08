package service

import (
	"context"
	"testing"
	"time"

	"message-center/internal/monitor"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAlertManager AlertManager的Mock
type MockAlertManager struct {
	mock.Mock
}

func (m *MockAlertManager) AddRule(rule *monitor.AlertRule) error {
	args := m.Called(rule)
	return args.Error(0)
}

func (m *MockAlertManager) RemoveRule(name string) error {
	args := m.Called(name)
	return args.Error(0)
}

func (m *MockAlertManager) TriggerAlert(alert *monitor.Alert) error {
	args := m.Called(alert)
	return args.Error(0)
}

func (m *MockAlertManager) ResolveAlert(alertID string) error {
	args := m.Called(alertID)
	return args.Error(0)
}

func (m *MockAlertManager) GetActiveAlerts() []*monitor.Alert {
	args := m.Called()
	return args.Get(0).([]*monitor.Alert)
}

func (m *MockAlertManager) CheckAlerts(ctx context.Context, metrics *monitor.MetricsSnapshot) error {
	args := m.Called(ctx, metrics)
	return args.Error(0)
}

func (m *MockAlertManager) StartAlerting(ctx context.Context, metricsCollector monitor.MetricsCollector, interval time.Duration) {
	m.Called(ctx, metricsCollector, interval)
}

// TestAlertService_AddAlertRule 测试添加告警规则
func TestAlertService_AddAlertRule(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	req := &AlertRuleRequest{
		Name:        "test_rule",
		Description: "Test alert rule",
		Level:       "warning",
		MetricType:  "error_rate",
		Threshold:   0.1,
		Duration:    "5m",
		Operator:    "gt",
		Enabled:     true,
	}
	
	// 设置Mock期望
	mockAlertManager.On("AddRule", mock.AnythingOfType("*monitor.AlertRule")).Return(nil)
	
	// 执行测试
	err := service.AddAlertRule(ctx, req)
	
	// 验证结果
	assert.NoError(t, err)
	
	// 验证Mock调用
	mockAlertManager.AssertExpectations(t)
}

// TestAlertService_AddAlertRule_InvalidRule 测试添加无效告警规则
func TestAlertService_AddAlertRule_InvalidRule(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	
	// 测试空名称
	t.Run("Empty Name", func(t *testing.T) {
		req := &AlertRuleRequest{
			Name:        "",
			Description: "Test alert rule",
			Level:       "warning",
			MetricType:  "error_rate",
			Threshold:   0.1,
			Duration:    "5m",
			Operator:    "gt",
			Enabled:     true,
		}
		
		err := service.AddAlertRule(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rule name cannot be empty")
	})
	
	// 测试无效级别
	t.Run("Invalid Level", func(t *testing.T) {
		req := &AlertRuleRequest{
			Name:        "test_rule",
			Description: "Test alert rule",
			Level:       "invalid",
			MetricType:  "error_rate",
			Threshold:   0.1,
			Duration:    "5m",
			Operator:    "gt",
			Enabled:     true,
		}
		
		err := service.AddAlertRule(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid alert level")
	})
	
	// 测试无效指标类型
	t.Run("Invalid Metric Type", func(t *testing.T) {
		req := &AlertRuleRequest{
			Name:        "test_rule",
			Description: "Test alert rule",
			Level:       "warning",
			MetricType:  "invalid",
			Threshold:   0.1,
			Duration:    "5m",
			Operator:    "gt",
			Enabled:     true,
		}
		
		err := service.AddAlertRule(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid metric type")
	})
	
	// 测试无效操作符
	t.Run("Invalid Operator", func(t *testing.T) {
		req := &AlertRuleRequest{
			Name:        "test_rule",
			Description: "Test alert rule",
			Level:       "warning",
			MetricType:  "error_rate",
			Threshold:   0.1,
			Duration:    "5m",
			Operator:    "invalid",
			Enabled:     true,
		}
		
		err := service.AddAlertRule(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid operator")
	})
	
	// 测试负阈值
	t.Run("Negative Threshold", func(t *testing.T) {
		req := &AlertRuleRequest{
			Name:        "test_rule",
			Description: "Test alert rule",
			Level:       "warning",
			MetricType:  "error_rate",
			Threshold:   -0.1,
			Duration:    "5m",
			Operator:    "gt",
			Enabled:     true,
		}
		
		err := service.AddAlertRule(ctx, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "threshold must be non-negative")
	})
}

// TestAlertService_RemoveAlertRule 测试移除告警规则
func TestAlertService_RemoveAlertRule(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	ruleName := "test_rule"
	
	// 设置Mock期望
	mockAlertManager.On("RemoveRule", ruleName).Return(nil)
	
	// 执行测试
	err := service.RemoveAlertRule(ctx, ruleName)
	
	// 验证结果
	assert.NoError(t, err)
	
	// 验证Mock调用
	mockAlertManager.AssertExpectations(t)
}

// TestAlertService_TriggerAlert 测试触发告警
func TestAlertService_TriggerAlert(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	req := &AlertRequest{
		Level:     "warning",
		Title:     "Test Alert",
		Message:   "This is a test alert",
		TopicName: "test-topic",
		Metadata: map[string]interface{}{
			"test_key": "test_value",
		},
	}
	
	// 设置Mock期望
	mockAlertManager.On("TriggerAlert", mock.AnythingOfType("*monitor.Alert")).Return(nil)
	
	// 执行测试
	err := service.TriggerAlert(ctx, req)
	
	// 验证结果
	assert.NoError(t, err)
	
	// 验证Mock调用
	mockAlertManager.AssertExpectations(t)
}

// TestAlertService_ResolveAlert 测试解决告警
func TestAlertService_ResolveAlert(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	alertID := "alert-123"
	
	// 设置Mock期望
	mockAlertManager.On("ResolveAlert", alertID).Return(nil)
	
	// 执行测试
	err := service.ResolveAlert(ctx, alertID)
	
	// 验证结果
	assert.NoError(t, err)
	
	// 验证Mock调用
	mockAlertManager.AssertExpectations(t)
}

// TestAlertService_GetActiveAlerts 测试获取活跃告警
func TestAlertService_GetActiveAlerts(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	
	// 创建测试告警
	now := time.Now()
	alerts := []*monitor.Alert{
		{
			ID:        "alert-1",
			Level:     monitor.AlertLevelWarning,
			Title:     "Test Alert 1",
			Message:   "This is test alert 1",
			TopicName: "test-topic",
			Timestamp: now,
			Resolved:  false,
		},
		{
			ID:        "alert-2",
			Level:     monitor.AlertLevelCritical,
			Title:     "Test Alert 2",
			Message:   "This is test alert 2",
			TopicName: "test-topic-2",
			Timestamp: now,
			Resolved:  false,
		},
	}
	
	// 设置Mock期望
	mockAlertManager.On("GetActiveAlerts").Return(alerts)
	
	// 执行测试
	responses, err := service.GetActiveAlerts(ctx)
	
	// 验证结果
	assert.NoError(t, err)
	assert.Len(t, responses, 2)
	assert.Equal(t, "alert-1", responses[0].ID)
	assert.Equal(t, "warning", responses[0].Level)
	assert.Equal(t, "Test Alert 1", responses[0].Title)
	assert.Equal(t, "test-topic", responses[0].TopicName)
	assert.False(t, responses[0].Resolved)
	
	assert.Equal(t, "alert-2", responses[1].ID)
	assert.Equal(t, "critical", responses[1].Level)
	assert.Equal(t, "Test Alert 2", responses[1].Title)
	assert.Equal(t, "test-topic-2", responses[1].TopicName)
	assert.False(t, responses[1].Resolved)
	
	// 验证Mock调用
	mockAlertManager.AssertExpectations(t)
}

// TestAlertService_TestAlertRule 测试告警规则测试
func TestAlertService_TestAlertRule(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	req := &AlertRuleRequest{
		Name:        "test_rule",
		Description: "Test alert rule",
		Level:       "warning",
		MetricType:  "error_rate",
		Threshold:   0.1,
		Duration:    "5m",
		Operator:    "gt",
		Enabled:     true,
	}
	
	// 执行测试
	result, err := service.TestAlertRule(ctx, req)
	
	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test_rule", result.RuleName)
	assert.Equal(t, 0.1, result.Threshold)
	assert.False(t, result.WouldTrigger) // 默认不触发
	assert.True(t, time.Since(result.TestTimestamp) < time.Second)
}

// TestAlertService_GetAlertRules 测试获取告警规则列表
func TestAlertService_GetAlertRules(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	
	// 执行测试
	rules, err := service.GetAlertRules(ctx)
	
	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, rules)
	assert.Len(t, rules, 0) // 当前实现返回空列表
}

// TestAlertService_GetAlertHistory 测试获取告警历史
func TestAlertService_GetAlertHistory(t *testing.T) {
	// 准备Mock
	mockAlertManager := &MockAlertManager{}
	
	// 创建服务
	service := NewAlertService(mockAlertManager)
	
	ctx := context.Background()
	req := &AlertHistoryRequest{
		Level:     "warning",
		TopicName: "test-topic",
		Page:      1,
		PageSize:  10,
	}
	
	// 执行测试
	history, err := service.GetAlertHistory(ctx, req)
	
	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, history)
	assert.Len(t, history.Alerts, 0) // 当前实现返回空列表
	assert.Equal(t, int64(0), history.Total)
	assert.Equal(t, 1, history.Page)
	assert.Equal(t, 0, history.Size)
}
