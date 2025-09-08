package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// AlertManager 告警管理器
type AlertManager struct {
	rules       []AlertRule
	notifiers   []AlertNotifier
	alerts      map[string]*Alert
	mutex       sync.RWMutex
	logger      logx.Logger
	collector   *MetricsCollector
}

// NewAlertManager 创建告警管理器
func NewAlertManager(collector *MetricsCollector) *AlertManager {
	return &AlertManager{
		rules:     make([]AlertRule, 0),
		notifiers: make([]AlertNotifier, 0),
		alerts:    make(map[string]*Alert),
		logger:    logx.WithContext(context.Background()),
		collector: collector,
	}
}

// AlertRule 告警规则接口
type AlertRule interface {
	GetID() string
	GetName() string
	GetSeverity() AlertSeverity
	Check(metrics *SystemMetrics) bool
	GetMessage(metrics *SystemMetrics) string
	GetCooldown() time.Duration
}

// AlertNotifier 告警通知器接口
type AlertNotifier interface {
	GetName() string
	Send(alert *Alert) error
}

// AlertSeverity 告警严重程度
type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeverityWarning  AlertSeverity = "warning"
	SeverityError    AlertSeverity = "error"
	SeverityCritical AlertSeverity = "critical"
)

// Alert 告警
type Alert struct {
	ID          string        `json:"id"`
	RuleID      string        `json:"rule_id"`
	RuleName    string        `json:"rule_name"`
	Severity    AlertSeverity `json:"severity"`
	Message     string        `json:"message"`
	Status      AlertStatus   `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	ResolvedAt  *time.Time    `json:"resolved_at,omitempty"`
	Count       int           `json:"count"`
	LastSentAt  *time.Time    `json:"last_sent_at,omitempty"`
}

// AlertStatus 告警状态
type AlertStatus string

const (
	StatusFiring   AlertStatus = "firing"
	StatusResolved AlertStatus = "resolved"
	StatusSilenced AlertStatus = "silenced"
)

// BasicAlertRule 基础告警规则
type BasicAlertRule struct {
	ID          string
	Name        string
	Severity    AlertSeverity
	Condition   func(*SystemMetrics) bool
	MessageFunc func(*SystemMetrics) string
	Cooldown    time.Duration
}

func (r *BasicAlertRule) GetID() string                                { return r.ID }
func (r *BasicAlertRule) GetName() string                              { return r.Name }
func (r *BasicAlertRule) GetSeverity() AlertSeverity                   { return r.Severity }
func (r *BasicAlertRule) Check(metrics *SystemMetrics) bool            { return r.Condition(metrics) }
func (r *BasicAlertRule) GetMessage(metrics *SystemMetrics) string     { return r.MessageFunc(metrics) }
func (r *BasicAlertRule) GetCooldown() time.Duration                   { return r.Cooldown }

// LogNotifier 日志通知器
type LogNotifier struct {
	logger logx.Logger
}

func NewLogNotifier() *LogNotifier {
	return &LogNotifier{
		logger: logx.WithContext(context.Background()),
	}
}

func (n *LogNotifier) GetName() string {
	return "log"
}

func (n *LogNotifier) Send(alert *Alert) error {
	alertJson, _ := json.Marshal(alert)
	n.logger.Infof("ALERT: %s", string(alertJson))
	return nil
}

// WebhookNotifier Webhook通知器
type WebhookNotifier struct {
	name    string
	url     string
	timeout time.Duration
	logger  logx.Logger
}

func NewWebhookNotifier(name, url string, timeout time.Duration) *WebhookNotifier {
	return &WebhookNotifier{
		name:    name,
		url:     url,
		timeout: timeout,
		logger:  logx.WithContext(context.Background()),
	}
}

func (n *WebhookNotifier) GetName() string {
	return n.name
}

func (n *WebhookNotifier) Send(alert *Alert) error {
	// TODO: 实现HTTP POST请求发送告警
	n.logger.Infof("Sending alert to webhook %s: %s", n.url, alert.Message)
	return nil
}

// AddRule 添加告警规则
func (am *AlertManager) AddRule(rule AlertRule) {
	am.mutex.Lock()
	defer am.mutex.Unlock()
	am.rules = append(am.rules, rule)
}

// AddNotifier 添加通知器
func (am *AlertManager) AddNotifier(notifier AlertNotifier) {
	am.mutex.Lock()
	defer am.mutex.Unlock()
	am.notifiers = append(am.notifiers, notifier)
}

// CheckAlerts 检查告警
func (am *AlertManager) CheckAlerts() error {
	// 获取当前指标
	metrics := am.collector.GetMetrics()
	
	am.mutex.Lock()
	defer am.mutex.Unlock()
	
	now := time.Now()
	
	// 检查每个规则
	for _, rule := range am.rules {
		alertID := rule.GetID()
		
		if rule.Check(metrics) {
			// 规则触发
			if alert, exists := am.alerts[alertID]; exists {
				// 更新现有告警
				alert.Count++
				alert.UpdatedAt = now
				alert.Status = StatusFiring
				
				// 检查是否需要发送通知（冷却期）
				if alert.LastSentAt == nil || now.Sub(*alert.LastSentAt) >= rule.GetCooldown() {
					am.sendAlert(alert)
					alert.LastSentAt = &now
				}
			} else {
				// 创建新告警
				alert := &Alert{
					ID:        alertID,
					RuleID:    rule.GetID(),
					RuleName:  rule.GetName(),
					Severity:  rule.GetSeverity(),
					Message:   rule.GetMessage(metrics),
					Status:    StatusFiring,
					CreatedAt: now,
					UpdatedAt: now,
					Count:     1,
				}
				am.alerts[alertID] = alert
				am.sendAlert(alert)
				alert.LastSentAt = &now
			}
		} else {
			// 规则未触发，检查是否需要解决告警
			if alert, exists := am.alerts[alertID]; exists && alert.Status == StatusFiring {
				alert.Status = StatusResolved
				alert.UpdatedAt = now
				resolvedAt := now
				alert.ResolvedAt = &resolvedAt
				am.sendAlert(alert)
			}
		}
	}
	
	return nil
}

// sendAlert 发送告警
func (am *AlertManager) sendAlert(alert *Alert) {
	for _, notifier := range am.notifiers {
		go func(n AlertNotifier) {
			if err := n.Send(alert); err != nil {
				am.logger.Errorf("Failed to send alert via %s: %v", n.GetName(), err)
			}
		}(notifier)
	}
}

// GetAlerts 获取告警列表
func (am *AlertManager) GetAlerts() []*Alert {
	am.mutex.RLock()
	defer am.mutex.RUnlock()
	
	alerts := make([]*Alert, 0, len(am.alerts))
	for _, alert := range am.alerts {
		alertCopy := *alert
		alerts = append(alerts, &alertCopy)
	}
	
	return alerts
}

// GetActiveAlerts 获取活跃告警
func (am *AlertManager) GetActiveAlerts() []*Alert {
	am.mutex.RLock()
	defer am.mutex.RUnlock()
	
	alerts := make([]*Alert, 0)
	for _, alert := range am.alerts {
		if alert.Status == StatusFiring {
			alertCopy := *alert
			alerts = append(alerts, &alertCopy)
		}
	}
	
	return alerts
}

// SilenceAlert 静默告警
func (am *AlertManager) SilenceAlert(alertID string, duration time.Duration) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()
	
	if alert, exists := am.alerts[alertID]; exists {
		alert.Status = StatusSilenced
		alert.UpdatedAt = time.Now()
		return nil
	}
	
	return fmt.Errorf("alert not found: %s", alertID)
}

// ResolveAlert 手动解决告警
func (am *AlertManager) ResolveAlert(alertID string) error {
	am.mutex.Lock()
	defer am.mutex.Unlock()
	
	if alert, exists := am.alerts[alertID]; exists {
		alert.Status = StatusResolved
		alert.UpdatedAt = time.Now()
		resolvedAt := time.Now()
		alert.ResolvedAt = &resolvedAt
		return nil
	}
	
	return fmt.Errorf("alert not found: %s", alertID)
}

// CreateDefaultRules 创建默认告警规则
func CreateDefaultRules() []AlertRule {
	return []AlertRule{
		&BasicAlertRule{
			ID:       "high_cpu_usage",
			Name:     "High CPU Usage",
			Severity: SeverityWarning,
			Condition: func(m *SystemMetrics) bool {
				return m.PerformanceMetrics.CPUUsage > 80
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("CPU usage is high: %.1f%%", m.PerformanceMetrics.CPUUsage)
			},
			Cooldown: 5 * time.Minute,
		},
		&BasicAlertRule{
			ID:       "high_memory_usage",
			Name:     "High Memory Usage",
			Severity: SeverityWarning,
			Condition: func(m *SystemMetrics) bool {
				return m.PerformanceMetrics.MemoryUsage > 85
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("Memory usage is high: %.1f%%", m.PerformanceMetrics.MemoryUsage)
			},
			Cooldown: 5 * time.Minute,
		},
		&BasicAlertRule{
			ID:       "high_error_rate",
			Name:     "High Error Rate",
			Severity: SeverityError,
			Condition: func(m *SystemMetrics) bool {
				return m.PerformanceMetrics.ErrorRate > 5
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("Error rate is high: %.1f%%", m.PerformanceMetrics.ErrorRate)
			},
			Cooldown: 2 * time.Minute,
		},
		&BasicAlertRule{
			ID:       "high_task_failure_rate",
			Name:     "High Task Failure Rate",
			Severity: SeverityError,
			Condition: func(m *SystemMetrics) bool {
				return m.TaskMetrics.FailureRate > 20
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("Task failure rate is high: %.1f%%", m.TaskMetrics.FailureRate)
			},
			Cooldown: 3 * time.Minute,
		},
		&BasicAlertRule{
			ID:       "low_account_utilization",
			Name:     "Low Account Utilization",
			Severity: SeverityInfo,
			Condition: func(m *SystemMetrics) bool {
				return m.AccountMetrics.AccountUtilization < 50
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("Account utilization is low: %.1f%%", m.AccountMetrics.AccountUtilization)
			},
			Cooldown: 30 * time.Minute,
		},
		&BasicAlertRule{
			ID:       "many_pending_tasks",
			Name:     "Many Pending Tasks",
			Severity: SeverityWarning,
			Condition: func(m *SystemMetrics) bool {
				return m.TaskMetrics.PendingTasks > 1000
			},
			MessageFunc: func(m *SystemMetrics) string {
				return fmt.Sprintf("Too many pending tasks: %d", m.TaskMetrics.PendingTasks)
			},
			Cooldown: 10 * time.Minute,
		},
	}
}
