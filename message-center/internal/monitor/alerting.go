package monitor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// AlertLevel 告警级别
type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelCritical AlertLevel = "critical"
)

// Alert 告警信息
type Alert struct {
	ID         string                 `json:"id"`
	Level      AlertLevel             `json:"level"`
	Title      string                 `json:"title"`
	Message    string                 `json:"message"`
	TopicName  string                 `json:"topic_name,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
	Resolved   bool                   `json:"resolved"`
	ResolvedAt *time.Time             `json:"resolved_at,omitempty"`
}

// AlertRule 告警规则
type AlertRule struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Level       AlertLevel     `json:"level"`
	Condition   AlertCondition `json:"condition"`
	Enabled     bool           `json:"enabled"`
}

// AlertCondition 告警条件
type AlertCondition struct {
	MetricType string  `json:"metric_type"` // "error_rate", "latency", "connection_failure"
	Threshold  float64 `json:"threshold"`   // 阈值
	Duration   string  `json:"duration"`    // 持续时间
	Operator   string  `json:"operator"`    // "gt", "lt", "eq"
}

// AlertManager 告警管理器接口
type AlertManager interface {
	// 添加告警规则
	AddRule(rule *AlertRule) error

	// 移除告警规则
	RemoveRule(name string) error

	// 触发告警
	TriggerAlert(alert *Alert) error

	// 解决告警
	ResolveAlert(alertID string) error

	// 获取活跃告警
	GetActiveAlerts() []*Alert

	// 检查告警条件
	CheckAlerts(ctx context.Context, metrics *MetricsSnapshot) error

	// 启动告警检查
	StartAlerting(ctx context.Context, metricsCollector MetricsCollector, interval time.Duration)

	// 获取所有告警规则
	GetAllRules() []*AlertRule

	// 获取告警规则
	GetRule(name string) (*AlertRule, error)

	// 更新告警规则
	UpdateRule(rule *AlertRule) error

	// 启用/禁用告警规则
	ToggleRule(name string, enabled bool) error

	// 获取告警历史
	GetAlertHistory(limit int) []*Alert
}

// DefaultAlertManager 默认告警管理器实现
type DefaultAlertManager struct {
	mu           sync.RWMutex
	rules        map[string]*AlertRule
	activeAlerts map[string]*Alert
	alertHistory []*Alert
}

// NewAlertManager 创建告警管理器
func NewAlertManager() AlertManager {
	manager := &DefaultAlertManager{
		rules:        make(map[string]*AlertRule),
		activeAlerts: make(map[string]*Alert),
		alertHistory: make([]*Alert, 0),
	}

	// 添加默认告警规则
	manager.addDefaultRules()

	return manager
}

// addDefaultRules 添加默认告警规则
func (m *DefaultAlertManager) addDefaultRules() {
	defaultRules := []*AlertRule{
		{
			Name:        "high_error_rate",
			Description: "消息生产错误率过高",
			Level:       AlertLevelWarning,
			Condition: AlertCondition{
				MetricType: "error_rate",
				Threshold:  0.1, // 10%
				Duration:   "5m",
				Operator:   "gt",
			},
			Enabled: true,
		},
		{
			Name:        "high_latency",
			Description: "消息生产延迟过高",
			Level:       AlertLevelWarning,
			Condition: AlertCondition{
				MetricType: "latency",
				Threshold:  1000, // 1秒
				Duration:   "5m",
				Operator:   "gt",
			},
			Enabled: true,
		},
		{
			Name:        "connection_failure",
			Description: "队列连接失败率过高",
			Level:       AlertLevelCritical,
			Condition: AlertCondition{
				MetricType: "connection_failure",
				Threshold:  0.5, // 50%
				Duration:   "1m",
				Operator:   "gt",
			},
			Enabled: true,
		},
	}

	for _, rule := range defaultRules {
		m.rules[rule.Name] = rule
	}
}

// AddRule 添加告警规则
func (m *DefaultAlertManager) AddRule(rule *AlertRule) error {
	if rule.Name == "" {
		return fmt.Errorf("rule name cannot be empty")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.rules[rule.Name] = rule
	logx.Infof("alert rule added: %s", rule.Name)

	return nil
}

// RemoveRule 移除告警规则
func (m *DefaultAlertManager) RemoveRule(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.rules[name]; !exists {
		return fmt.Errorf("rule not found: %s", name)
	}

	delete(m.rules, name)
	logx.Infof("alert rule removed: %s", name)

	return nil
}

// TriggerAlert 触发告警
func (m *DefaultAlertManager) TriggerAlert(alert *Alert) error {
	if alert.ID == "" {
		alert.ID = fmt.Sprintf("alert_%d", time.Now().UnixNano())
	}
	if alert.Timestamp.IsZero() {
		alert.Timestamp = time.Now()
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已存在相同的活跃告警
	for _, existing := range m.activeAlerts {
		if existing.Title == alert.Title && existing.TopicName == alert.TopicName && !existing.Resolved {
			logx.Infof("alert already active, skipping: %s", alert.Title)
			return nil
		}
	}

	m.activeAlerts[alert.ID] = alert
	m.alertHistory = append(m.alertHistory, alert)

	// 保持历史记录在合理范围内
	if len(m.alertHistory) > 1000 {
		m.alertHistory = m.alertHistory[1:]
	}

	logx.Errorf("ALERT TRIGGERED [%s]: %s - %s", alert.Level, alert.Title, alert.Message)

	// 这里可以集成外部告警系统，如邮件、短信、Webhook等
	m.sendAlert(alert)

	return nil
}

// ResolveAlert 解决告警
func (m *DefaultAlertManager) ResolveAlert(alertID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	alert, exists := m.activeAlerts[alertID]
	if !exists {
		return fmt.Errorf("alert not found: %s", alertID)
	}

	now := time.Now()
	alert.Resolved = true
	alert.ResolvedAt = &now

	delete(m.activeAlerts, alertID)

	logx.Infof("alert resolved: %s", alert.Title)

	return nil
}

// GetActiveAlerts 获取活跃告警
func (m *DefaultAlertManager) GetActiveAlerts() []*Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()

	alerts := make([]*Alert, 0, len(m.activeAlerts))
	for _, alert := range m.activeAlerts {
		alerts = append(alerts, alert)
	}

	return alerts
}

// CheckAlerts 检查告警条件
func (m *DefaultAlertManager) CheckAlerts(ctx context.Context, metrics *MetricsSnapshot) error {
	m.mu.RLock()
	rules := make([]*AlertRule, 0, len(m.rules))
	for _, rule := range m.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	m.mu.RUnlock()

	for _, rule := range rules {
		if err := m.checkRule(rule, metrics); err != nil {
			logx.Errorf("check alert rule failed: %s, error: %v", rule.Name, err)
		}
	}

	return nil
}

// checkRule 检查单个告警规则
func (m *DefaultAlertManager) checkRule(rule *AlertRule, metrics *MetricsSnapshot) error {
	var value float64
	var triggered bool

	switch rule.Condition.MetricType {
	case "error_rate":
		if metrics.ProducedTotal > 0 {
			value = float64(metrics.ProducedFailed) / float64(metrics.ProducedTotal)
		}
	case "latency":
		value = float64(metrics.AvgProduceLatency.Milliseconds())
	case "connection_failure":
		if metrics.ConnectionTotal > 0 {
			value = float64(metrics.ConnectionFailed) / float64(metrics.ConnectionTotal)
		}
	default:
		return fmt.Errorf("unknown metric type: %s", rule.Condition.MetricType)
	}

	switch rule.Condition.Operator {
	case "gt":
		triggered = value > rule.Condition.Threshold
	case "lt":
		triggered = value < rule.Condition.Threshold
	case "eq":
		triggered = value == rule.Condition.Threshold
	default:
		return fmt.Errorf("unknown operator: %s", rule.Condition.Operator)
	}

	if triggered {
		alert := &Alert{
			Level: rule.Level,
			Title: rule.Description,
			Message: fmt.Sprintf("Rule '%s' triggered: %s %s %.2f (threshold: %.2f)",
				rule.Name, rule.Condition.MetricType, rule.Condition.Operator, value, rule.Condition.Threshold),
			Metadata: map[string]interface{}{
				"rule_name":     rule.Name,
				"metric_type":   rule.Condition.MetricType,
				"current_value": value,
				"threshold":     rule.Condition.Threshold,
			},
		}

		return m.TriggerAlert(alert)
	}

	return nil
}

// sendAlert 发送告警（可以集成外部系统）
func (m *DefaultAlertManager) sendAlert(alert *Alert) {
	// 这里可以实现发送告警到外部系统的逻辑
	// 例如：邮件、短信、Slack、钉钉、企业微信等

	logx.Infof("sending alert notification: %s", alert.Title)

	// 示例：可以调用Webhook
	// m.sendWebhook(alert)
}

// StartAlerting 启动告警检查
func (m *DefaultAlertManager) StartAlerting(ctx context.Context, metricsCollector MetricsCollector, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logx.Infof("alert manager started with interval: %v", interval)

	for {
		select {
		case <-ctx.Done():
			logx.Info("alert manager stopped")
			return
		case <-ticker.C:
			metrics := metricsCollector.GetMetricsSnapshot()
			if err := m.CheckAlerts(ctx, metrics); err != nil {
				logx.Errorf("check alerts failed: %v", err)
			}
		}
	}
}

// GetAllRules 获取所有告警规则
func (m *DefaultAlertManager) GetAllRules() []*AlertRule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rules := make([]*AlertRule, 0, len(m.rules))
	for _, rule := range m.rules {
		// 创建规则的副本
		ruleCopy := *rule
		rules = append(rules, &ruleCopy)
	}

	return rules
}

// GetRule 获取告警规则
func (m *DefaultAlertManager) GetRule(name string) (*AlertRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rule, exists := m.rules[name]
	if !exists {
		return nil, fmt.Errorf("rule not found: %s", name)
	}

	// 返回规则的副本
	ruleCopy := *rule
	return &ruleCopy, nil
}

// UpdateRule 更新告警规则
func (m *DefaultAlertManager) UpdateRule(rule *AlertRule) error {
	if rule.Name == "" {
		return fmt.Errorf("rule name cannot be empty")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// 验证规则参数
	if err := m.validateRule(rule); err != nil {
		return fmt.Errorf("invalid rule: %w", err)
	}

	m.rules[rule.Name] = rule
	logx.Infof("alert rule updated: %s", rule.Name)

	return nil
}

// ToggleRule 启用/禁用告警规则
func (m *DefaultAlertManager) ToggleRule(name string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rule, exists := m.rules[name]
	if !exists {
		return fmt.Errorf("rule not found: %s", name)
	}

	rule.Enabled = enabled
	logx.Infof("alert rule %s: %s", name, map[bool]string{true: "enabled", false: "disabled"}[enabled])

	return nil
}

// GetAlertHistory 获取告警历史
func (m *DefaultAlertManager) GetAlertHistory(limit int) []*Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if limit <= 0 || limit > len(m.alertHistory) {
		limit = len(m.alertHistory)
	}

	start := len(m.alertHistory) - limit
	if start < 0 {
		start = 0
	}

	history := make([]*Alert, limit)
	copy(history, m.alertHistory[start:])

	return history
}

// validateRule 验证告警规则
func (m *DefaultAlertManager) validateRule(rule *AlertRule) error {
	// 验证名称
	if rule.Name == "" {
		return fmt.Errorf("rule name is required")
	}

	// 验证告警级别
	switch rule.Level {
	case AlertLevelInfo, AlertLevelWarning, AlertLevelCritical:
		// 有效级别
	default:
		return fmt.Errorf("invalid alert level: %s", rule.Level)
	}

	// 验证指标类型
	switch rule.Condition.MetricType {
	case "error_rate", "latency", "connection_failure":
		// 有效指标类型
	default:
		return fmt.Errorf("invalid metric type: %s", rule.Condition.MetricType)
	}

	// 验证操作符
	switch rule.Condition.Operator {
	case "gt", "lt", "eq":
		// 有效操作符
	default:
		return fmt.Errorf("invalid operator: %s", rule.Condition.Operator)
	}

	// 验证阀值
	if rule.Condition.Threshold < 0 {
		return fmt.Errorf("threshold must be non-negative")
	}

	return nil
}
