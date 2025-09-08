package monitor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestAlertManager_AddRule 测试添加告警规则
func TestAlertManager_AddRule(t *testing.T) {
	manager := NewAlertManager()

	rule := &AlertRule{
		Name:        "test_rule",
		Description: "Test rule",
		Level:       AlertLevelWarning,
		Condition: AlertCondition{
			MetricType: "error_rate",
			Threshold:  0.1,
			Duration:   "5m",
			Operator:   "gt",
		},
		Enabled: true,
	}

	err := manager.AddRule(rule)
	assert.NoError(t, err)
}

// TestAlertManager_AddRule_EmptyName 测试添加空名称规则
func TestAlertManager_AddRule_EmptyName(t *testing.T) {
	manager := NewAlertManager()

	rule := &AlertRule{
		Description: "Test rule",
		Level:       AlertLevelWarning,
	}

	err := manager.AddRule(rule)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rule name cannot be empty")
}

// TestAlertManager_RemoveRule 测试移除告警规则
func TestAlertManager_RemoveRule(t *testing.T) {
	manager := NewAlertManager()

	// 添加规则
	rule := &AlertRule{
		Name:        "test_rule",
		Description: "Test rule",
		Level:       AlertLevelWarning,
		Enabled:     true,
	}
	err := manager.AddRule(rule)
	assert.NoError(t, err)

	// 移除规则
	err = manager.RemoveRule("test_rule")
	assert.NoError(t, err)

	// 尝试移除不存在的规则
	err = manager.RemoveRule("non_existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "rule not found")
}

// TestAlertManager_TriggerAlert 测试触发告警
func TestAlertManager_TriggerAlert(t *testing.T) {
	manager := NewAlertManager()

	alert := &Alert{
		Level:     AlertLevelWarning,
		Title:     "Test Alert",
		Message:   "This is a test alert",
		TopicName: "test-topic",
	}

	err := manager.TriggerAlert(alert)
	assert.NoError(t, err)
	assert.NotEmpty(t, alert.ID)
	assert.False(t, alert.Timestamp.IsZero())

	// 验证告警在活跃列表中
	activeAlerts := manager.GetActiveAlerts()
	assert.Len(t, activeAlerts, 1)
	assert.Equal(t, alert.Title, activeAlerts[0].Title)
}

// TestAlertManager_TriggerAlert_Duplicate 测试重复告警
func TestAlertManager_TriggerAlert_Duplicate(t *testing.T) {
	manager := NewAlertManager()

	alert1 := &Alert{
		Level:     AlertLevelWarning,
		Title:     "Test Alert",
		Message:   "This is a test alert",
		TopicName: "test-topic",
	}

	alert2 := &Alert{
		Level:     AlertLevelWarning,
		Title:     "Test Alert",
		Message:   "This is another test alert",
		TopicName: "test-topic",
	}

	// 触发第一个告警
	err := manager.TriggerAlert(alert1)
	assert.NoError(t, err)

	// 触发重复告警（应该被忽略）
	err = manager.TriggerAlert(alert2)
	assert.NoError(t, err)

	// 验证只有一个活跃告警
	activeAlerts := manager.GetActiveAlerts()
	assert.Len(t, activeAlerts, 1)
}

// TestAlertManager_ResolveAlert 测试解决告警
func TestAlertManager_ResolveAlert(t *testing.T) {
	manager := NewAlertManager()

	alert := &Alert{
		Level:     AlertLevelWarning,
		Title:     "Test Alert",
		Message:   "This is a test alert",
		TopicName: "test-topic",
	}

	// 触发告警
	err := manager.TriggerAlert(alert)
	assert.NoError(t, err)

	// 验证告警活跃
	activeAlerts := manager.GetActiveAlerts()
	assert.Len(t, activeAlerts, 1)

	// 解决告警
	err = manager.ResolveAlert(alert.ID)
	assert.NoError(t, err)

	// 验证告警已解决
	activeAlerts = manager.GetActiveAlerts()
	assert.Len(t, activeAlerts, 0)

	// 尝试解决不存在的告警
	err = manager.ResolveAlert("non_existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "alert not found")
}

// TestAlertManager_CheckAlerts_ErrorRate 测试错误率告警检查
func TestAlertManager_CheckAlerts_ErrorRate(t *testing.T) {
	manager := NewAlertManager()

	// 创建高错误率的指标
	metrics := &MetricsSnapshot{
		ProducedTotal:  100,
		ProducedFailed: 15, // 15% 错误率
		Timestamp:      time.Now(),
	}

	// 检查告警
	err := manager.CheckAlerts(context.Background(), metrics)
	assert.NoError(t, err)

	// 验证触发了错误率告警
	activeAlerts := manager.GetActiveAlerts()
	assert.True(t, len(activeAlerts) > 0)

	// 查找错误率告警
	var errorRateAlert *Alert
	for _, alert := range activeAlerts {
		if alert.Metadata != nil {
			if ruleNameInterface, exists := alert.Metadata["rule_name"]; exists {
				if ruleName, ok := ruleNameInterface.(string); ok && ruleName == "high_error_rate" {
					errorRateAlert = alert
					break
				}
			}
		}
	}
	assert.NotNil(t, errorRateAlert)
	assert.Equal(t, AlertLevelWarning, errorRateAlert.Level)
}

// TestAlertManager_CheckAlerts_Latency 测试延迟告警检查
func TestAlertManager_CheckAlerts_Latency(t *testing.T) {
	manager := NewAlertManager()

	// 创建高延迟的指标
	metrics := &MetricsSnapshot{
		ProducedTotal:     100,
		AvgProduceLatency: 2000 * time.Millisecond, // 2秒延迟
		Timestamp:         time.Now(),
	}

	// 检查告警
	err := manager.CheckAlerts(context.Background(), metrics)
	assert.NoError(t, err)

	// 验证触发了延迟告警
	activeAlerts := manager.GetActiveAlerts()
	assert.True(t, len(activeAlerts) > 0)

	// 查找延迟告警
	var latencyAlert *Alert
	for _, alert := range activeAlerts {
		if alert.Metadata != nil {
			if ruleNameInterface, exists := alert.Metadata["rule_name"]; exists {
				if ruleName, ok := ruleNameInterface.(string); ok && ruleName == "high_latency" {
					latencyAlert = alert
					break
				}
			}
		}
	}
	assert.NotNil(t, latencyAlert)
	assert.Equal(t, AlertLevelWarning, latencyAlert.Level)
}

// TestAlertManager_CheckAlerts_ConnectionFailure 测试连接失败告警检查
func TestAlertManager_CheckAlerts_ConnectionFailure(t *testing.T) {
	manager := NewAlertManager()

	// 创建高连接失败率的指标
	metrics := &MetricsSnapshot{
		ConnectionTotal:  10,
		ConnectionFailed: 6, // 60% 失败率
		Timestamp:        time.Now(),
	}

	// 检查告警
	err := manager.CheckAlerts(context.Background(), metrics)
	assert.NoError(t, err)

	// 验证触发了连接失败告警
	activeAlerts := manager.GetActiveAlerts()
	assert.True(t, len(activeAlerts) > 0)

	// 查找连接失败告警
	var connectionAlert *Alert
	for _, alert := range activeAlerts {
		if alert.Metadata != nil {
			if ruleNameInterface, exists := alert.Metadata["rule_name"]; exists {
				if ruleName, ok := ruleNameInterface.(string); ok && ruleName == "connection_failure" {
					connectionAlert = alert
					break
				}
			}
		}
	}
	assert.NotNil(t, connectionAlert)
	assert.Equal(t, AlertLevelCritical, connectionAlert.Level)
}

// TestAlertManager_CheckAlerts_NoTrigger 测试正常指标不触发告警
func TestAlertManager_CheckAlerts_NoTrigger(t *testing.T) {
	manager := NewAlertManager()

	// 创建正常的指标
	metrics := &MetricsSnapshot{
		ProducedTotal:     100,
		ProducedFailed:    2,                        // 2% 错误率
		AvgProduceLatency: 100 * time.Millisecond,   // 100ms 延迟
		ConnectionTotal:   10,
		ConnectionFailed:  1, // 10% 失败率
		Timestamp:         time.Now(),
	}

	// 检查告警
	err := manager.CheckAlerts(context.Background(), metrics)
	assert.NoError(t, err)

	// 验证没有触发告警
	activeAlerts := manager.GetActiveAlerts()
	assert.Len(t, activeAlerts, 0)
}

// TestAlertManager_StartAlerting 测试启动告警检查
func TestAlertManager_StartAlerting(t *testing.T) {
	manager := NewAlertManager()
	collector := NewMetricsCollector()

	// 记录一些高错误率指标
	for i := 0; i < 100; i++ {
		success := i < 80 // 20% 错误率
		collector.RecordMessageProduced("test-topic", success, time.Millisecond)
	}

	// 启动告警检查（短时间间隔用于测试）
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	go manager.StartAlerting(ctx, collector, 50*time.Millisecond)

	// 等待一段时间让告警检查运行
	time.Sleep(150 * time.Millisecond)

	// 验证触发了告警
	activeAlerts := manager.GetActiveAlerts()
	assert.True(t, len(activeAlerts) > 0)
}
