package alert

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
)

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled   bool                `json:"enabled"`
	Email     *EmailConfig        `json:"email,omitempty"`
	DingTalk  *DingTalkConfig     `json:"dingtalk,omitempty"`
	Rules     []*AlertRule        `json:"rules,omitempty"`
}

// AlertRule 告警规则
type AlertRule struct {
	Name        string            `json:"name"`
	Type        AlertType         `json:"type"`
	Level       AlertLevel        `json:"level"`
	Condition   *AlertCondition   `json:"condition"`
	Enabled     bool              `json:"enabled"`
	Handlers    []string          `json:"handlers"` // 处理器名称列表
	Throttle    *ThrottleConfig   `json:"throttle,omitempty"`
}

// AlertCondition 告警条件
type AlertCondition struct {
	Metric    string  `json:"metric"`    // 指标名称
	Operator  string  `json:"operator"`  // 操作符: >, <, >=, <=, ==, !=
	Threshold float64 `json:"threshold"` // 阈值
	Duration  int     `json:"duration"`  // 持续时间（秒）
}

// ThrottleConfig 限流配置
type ThrottleConfig struct {
	Interval int `json:"interval"` // 限流间隔（秒）
	MaxCount int `json:"max_count"` // 最大发送次数
}

// AlertService 告警服务
type AlertService struct {
	manager AlertManager
	config  *AlertConfig
	rules   map[string]*AlertRule
}

// NewAlertService 创建告警服务
func NewAlertService(config *AlertConfig) (*AlertService, error) {
	if config == nil {
		config = &AlertConfig{Enabled: false}
	}

	service := &AlertService{
		manager: NewAlertManager(),
		config:  config,
		rules:   make(map[string]*AlertRule),
	}

	if config.Enabled {
		if err := service.initialize(); err != nil {
			return nil, fmt.Errorf("failed to initialize alert service: %w", err)
		}
	}

	return service, nil
}

// initialize 初始化告警服务
func (s *AlertService) initialize() error {
	// 初始化邮件处理器
	if s.config.Email != nil {
		emailHandler := NewEmailHandler(s.config.Email)
		if err := s.registerHandlerForAllTypes(emailHandler); err != nil {
			logx.Errorf("Failed to register email handler: %v", err)
		}
	}

	// 初始化钉钉处理器
	if s.config.DingTalk != nil {
		dingTalkHandler := NewDingTalkHandler(s.config.DingTalk)
		if err := s.registerHandlerForAllTypes(dingTalkHandler); err != nil {
			logx.Errorf("Failed to register dingtalk handler: %v", err)
		}
	}

	// 加载告警规则
	if s.config.Rules != nil {
		for _, rule := range s.config.Rules {
			s.rules[rule.Name] = rule
		}
	}

	// 启动告警管理器
	return s.manager.Start(context.Background())
}

// registerHandlerForAllTypes 为所有告警类型注册处理器
func (s *AlertService) registerHandlerForAllTypes(handler AlertHandler) error {
	alertTypes := []AlertType{
		AlertTypeTaskFailure,
		AlertTypeCallbackTimeout,
		AlertTypeSystemResource,
		AlertTypeDBConnection,
		AlertTypeSchedulerError,
		AlertTypeCleanupFailure,
	}

	for _, alertType := range alertTypes {
		if err := s.manager.RegisterHandler(alertType, handler); err != nil {
			return err
		}
	}

	return nil
}

// SendAlert 发送告警
func (s *AlertService) SendAlert(ctx context.Context, alert *Alert) error {
	if !s.config.Enabled {
		logx.Debugf("Alert service is disabled, skipping alert: %s", alert.ID)
		return nil
	}

	// 检查告警规则
	if !s.shouldSendAlert(alert) {
		logx.Debugf("Alert filtered by rules: %s", alert.ID)
		return nil
	}

	return s.manager.SendAlert(ctx, alert)
}

// shouldSendAlert 检查是否应该发送告警
func (s *AlertService) shouldSendAlert(alert *Alert) bool {
	// 如果没有规则，默认发送所有告警
	if len(s.rules) == 0 {
		return true
	}

	// 检查是否有匹配的规则
	for _, rule := range s.rules {
		if rule.Enabled && rule.Type == alert.Type && rule.Level == alert.Level {
			// 这里可以添加更复杂的条件判断逻辑
			return true
		}
	}

	return false
}

// GetStats 获取告警统计
func (s *AlertService) GetStats() *AlertStats {
	return s.manager.GetAlertStats()
}

// Stop 停止告警服务
func (s *AlertService) Stop() error {
	return s.manager.Stop()
}

// TestHandlers 测试所有处理器
func (s *AlertService) TestHandlers() map[string]error {
	results := make(map[string]error)

	// 测试邮件处理器
	if s.config.Email != nil {
		emailHandler := NewEmailHandler(s.config.Email)
		results["email"] = emailHandler.TestConnection()
	}

	// 测试钉钉处理器
	if s.config.DingTalk != nil {
		dingTalkHandler := NewDingTalkHandler(s.config.DingTalk)
		results["dingtalk"] = dingTalkHandler.TestConnection()
	}

	return results
}

// UpdateConfig 更新配置
func (s *AlertService) UpdateConfig(config *AlertConfig) error {
	s.config = config

	if config.Enabled {
		return s.initialize()
	}

	return s.Stop()
}

// 预定义的告警创建函数

// CreateTaskFailureAlert 创建任务失败告警
func CreateTaskFailureAlert(taskID, businessID, errorMsg string) *Alert {
	alert := CreateAlert(AlertTypeTaskFailure, AlertLevelError, "任务执行失败", errorMsg)
	alert.Labels["task_id"] = taskID
	alert.Labels["business_id"] = businessID
	alert.Annotations["action"] = "请检查任务配置和回调地址"
	return alert
}

// CreateCallbackTimeoutAlert 创建回调超时告警
func CreateCallbackTimeoutAlert(taskID, callbackURL string, timeout int) *Alert {
	alert := CreateAlert(AlertTypeCallbackTimeout, AlertLevelWarning, "回调请求超时", 
		fmt.Sprintf("回调请求超时，URL: %s, 超时时间: %d秒", callbackURL, timeout))
	alert.Labels["task_id"] = taskID
	alert.Labels["callback_url"] = callbackURL
	alert.Labels["timeout"] = fmt.Sprintf("%d", timeout)
	alert.Annotations["action"] = "请检查回调服务的响应时间"
	return alert
}

// CreateSystemResourceAlert 创建系统资源告警
func CreateSystemResourceAlert(resourceType string, currentValue, threshold float64) *Alert {
	level := AlertLevelWarning
	if currentValue > threshold*1.5 {
		level = AlertLevelError
	}
	if currentValue > threshold*2 {
		level = AlertLevelCritical
	}

	alert := CreateAlert(AlertTypeSystemResource, level, "系统资源告警", 
		fmt.Sprintf("%s使用率过高: 当前值%.2f, 阈值%.2f", resourceType, currentValue, threshold))
	alert.Labels["resource_type"] = resourceType
	alert.Labels["current_value"] = fmt.Sprintf("%.2f", currentValue)
	alert.Labels["threshold"] = fmt.Sprintf("%.2f", threshold)
	alert.Annotations["action"] = "请检查系统资源使用情况"
	return alert
}

// CreateDBConnectionAlert 创建数据库连接告警
func CreateDBConnectionAlert(dbType string, errorMsg string) *Alert {
	alert := CreateAlert(AlertTypeDBConnection, AlertLevelCritical, "数据库连接异常", errorMsg)
	alert.Labels["db_type"] = dbType
	alert.Annotations["action"] = "请立即检查数据库连接状态"
	return alert
}

// CreateSchedulerErrorAlert 创建调度器错误告警
func CreateSchedulerErrorAlert(schedulerType, errorMsg string) *Alert {
	alert := CreateAlert(AlertTypeSchedulerError, AlertLevelError, "调度器异常", errorMsg)
	alert.Labels["scheduler_type"] = schedulerType
	alert.Annotations["action"] = "请检查调度器配置和状态"
	return alert
}

// CreateCleanupFailureAlert 创建清理失败告警
func CreateCleanupFailureAlert(cleanupType, errorMsg string) *Alert {
	alert := CreateAlert(AlertTypeCleanupFailure, AlertLevelWarning, "数据清理失败", errorMsg)
	alert.Labels["cleanup_type"] = cleanupType
	alert.Annotations["action"] = "请检查清理任务配置"
	return alert
}
