package service

import (
	"context"
	"fmt"

	"message-center/internal/monitor"

	"github.com/zeromicro/go-zero/core/logx"
)

// AlertRequest 告警请求
type AlertRequest struct {
	Level     string                 `json:"level"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	TopicName string                 `json:"topic_name,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// AlertService 告警服务接口
type AlertService interface {
	// 获取所有告警规则
	GetAllRules() []*monitor.AlertRule

	// 获取单个告警规则
	GetRule(name string) (*monitor.AlertRule, error)

	// 创建告警规则
	CreateRule(rule *monitor.AlertRule) error

	// 更新告警规则
	UpdateRule(rule *monitor.AlertRule) error

	// 删除告警规则
	DeleteRule(name string) error

	// 启用/禁用告警规则
	ToggleRule(name string, enabled bool) error

	// 获取活跃告警
	GetActiveAlerts() []*monitor.Alert

	// 获取告警历史
	GetAlertHistory(limit int) []*monitor.Alert

	// 解决告警
	ResolveAlert(alertID string) error

	// 触发告警
	TriggerAlert(ctx context.Context, req *AlertRequest) error

	// 触发告警（测试用）
	TriggerTestAlert(ctx context.Context, ruleName string) error
}

// DefaultAlertService 默认告警服务实现
type DefaultAlertService struct {
	alertManager monitor.AlertManager
}

// NewAlertService 创建告警服务
func NewAlertService(alertManager monitor.AlertManager) AlertService {
	return &DefaultAlertService{
		alertManager: alertManager,
	}
}

// GetAllRules 获取所有告警规则
func (s *DefaultAlertService) GetAllRules() []*monitor.AlertRule {
	return s.alertManager.GetAllRules()
}

// GetRule 获取单个告警规则
func (s *DefaultAlertService) GetRule(name string) (*monitor.AlertRule, error) {
	return s.alertManager.GetRule(name)
}

// CreateRule 创建告警规则
func (s *DefaultAlertService) CreateRule(rule *monitor.AlertRule) error {
	// 验证规则是否已存在
	if _, err := s.alertManager.GetRule(rule.Name); err == nil {
		return fmt.Errorf("rule already exists: %s", rule.Name)
	}

	err := s.alertManager.AddRule(rule)
	if err != nil {
		logx.Errorf("create alert rule failed: %v", err)
		return fmt.Errorf("create alert rule failed: %w", err)
	}

	logx.Infof("alert rule created: %s", rule.Name)
	return nil
}

// UpdateRule 更新告警规则
func (s *DefaultAlertService) UpdateRule(rule *monitor.AlertRule) error {
	// 验证规则是否存在
	if _, err := s.alertManager.GetRule(rule.Name); err != nil {
		return fmt.Errorf("rule not found: %s", rule.Name)
	}

	err := s.alertManager.UpdateRule(rule)
	if err != nil {
		logx.Errorf("update alert rule failed: %v", err)
		return fmt.Errorf("update alert rule failed: %w", err)
	}

	logx.Infof("alert rule updated: %s", rule.Name)
	return nil
}

// DeleteRule 删除告警规则
func (s *DefaultAlertService) DeleteRule(name string) error {
	// 验证规则是否存在
	if _, err := s.alertManager.GetRule(name); err != nil {
		return fmt.Errorf("rule not found: %s", name)
	}

	err := s.alertManager.RemoveRule(name)
	if err != nil {
		logx.Errorf("delete alert rule failed: %v", err)
		return fmt.Errorf("delete alert rule failed: %w", err)
	}

	logx.Infof("alert rule deleted: %s", name)
	return nil
}

// ToggleRule 启用/禁用告警规则
func (s *DefaultAlertService) ToggleRule(name string, enabled bool) error {
	// 验证规则是否存在
	if _, err := s.alertManager.GetRule(name); err != nil {
		return fmt.Errorf("rule not found: %s", name)
	}

	err := s.alertManager.ToggleRule(name, enabled)
	if err != nil {
		logx.Errorf("toggle alert rule failed: %v", err)
		return fmt.Errorf("toggle alert rule failed: %w", err)
	}

	action := "disabled"
	if enabled {
		action = "enabled"
	}
	logx.Infof("alert rule %s: %s", name, action)
	return nil
}

// GetActiveAlerts 获取活跃告警
func (s *DefaultAlertService) GetActiveAlerts() []*monitor.Alert {
	return s.alertManager.GetActiveAlerts()
}

// GetAlertHistory 获取告警历史
func (s *DefaultAlertService) GetAlertHistory(limit int) []*monitor.Alert {
	if limit <= 0 {
		limit = 100 // 默认返回最近100条
	}
	return s.alertManager.GetAlertHistory(limit)
}

// ResolveAlert 解决告警
func (s *DefaultAlertService) ResolveAlert(alertID string) error {
	err := s.alertManager.ResolveAlert(alertID)
	if err != nil {
		logx.Errorf("resolve alert failed: %v", err)
		return fmt.Errorf("resolve alert failed: %w", err)
	}

	logx.Infof("alert resolved: %s", alertID)
	return nil
}

// TriggerAlert 触发告警
func (s *DefaultAlertService) TriggerAlert(ctx context.Context, req *AlertRequest) error {
	// 转换AlertLevel
	var alertLevel monitor.AlertLevel
	switch req.Level {
	case "info":
		alertLevel = monitor.AlertLevelInfo
	case "warning":
		alertLevel = monitor.AlertLevelWarning
	case "critical":
		alertLevel = monitor.AlertLevelCritical
	default:
		alertLevel = monitor.AlertLevelWarning // 默认为警告级别
	}

	// 创建Alert对象
	alert := &monitor.Alert{
		Level:     alertLevel,
		Title:     req.Title,
		Message:   req.Message,
		TopicName: req.TopicName,
		Metadata:  req.Metadata,
	}

	// 触发告警
	err := s.alertManager.TriggerAlert(alert)
	if err != nil {
		logx.Errorf("trigger alert failed: %v", err)
		return fmt.Errorf("trigger alert failed: %w", err)
	}

	logx.Infof("alert triggered: level=%s, title=%s", req.Level, req.Title)
	return nil
}

// TriggerTestAlert 触发测试告警
func (s *DefaultAlertService) TriggerTestAlert(ctx context.Context, ruleName string) error {
	rule, err := s.alertManager.GetRule(ruleName)
	if err != nil {
		return fmt.Errorf("rule not found: %s", ruleName)
	}

	testAlert := &monitor.Alert{
		Level:     rule.Level,
		Title:     fmt.Sprintf("TEST: %s", rule.Description),
		Message:   fmt.Sprintf("This is a test alert for rule '%s'", ruleName),
		TopicName: "test-topic",
		Metadata: map[string]interface{}{
			"rule_name": ruleName,
			"test":      true,
		},
	}

	err = s.alertManager.TriggerAlert(testAlert)
	if err != nil {
		logx.Errorf("trigger test alert failed: %v", err)
		return fmt.Errorf("trigger test alert failed: %w", err)
	}

	logx.Infof("test alert triggered for rule: %s", ruleName)
	return nil
}
