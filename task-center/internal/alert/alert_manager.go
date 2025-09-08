package alert

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// AlertManager 告警管理器接口
type AlertManager interface {
	// 发送告警
	SendAlert(ctx context.Context, alert *Alert) error
	// 注册告警处理器
	RegisterHandler(alertType AlertType, handler AlertHandler) error
	// 启动告警管理器
	Start(ctx context.Context) error
	// 停止告警管理器
	Stop() error
	// 获取告警统计
	GetAlertStats() *AlertStats
}

// AlertHandler 告警处理器接口
type AlertHandler interface {
	// 处理告警
	Handle(ctx context.Context, alert *Alert) error
	// 获取处理器名称
	Name() string
	// 检查处理器是否可用
	IsAvailable() bool
}

// Alert 告警信息
type Alert struct {
	ID          string            `json:"id"`
	Type        AlertType         `json:"type"`
	Level       AlertLevel        `json:"level"`
	Title       string            `json:"title"`
	Message     string            `json:"message"`
	Labels      map[string]string `json:"labels"`
	Annotations map[string]string `json:"annotations"`
	Timestamp   time.Time         `json:"timestamp"`
	Source      string            `json:"source"`
	Resolved    bool              `json:"resolved"`
}

// AlertType 告警类型
type AlertType string

const (
	AlertTypeTaskFailure     AlertType = "task_failure"
	AlertTypeCallbackTimeout AlertType = "callback_timeout"
	AlertTypeSystemResource  AlertType = "system_resource"
	AlertTypeDBConnection    AlertType = "db_connection"
	AlertTypeSchedulerError  AlertType = "scheduler_error"
	AlertTypeCleanupFailure  AlertType = "cleanup_failure"
)

// AlertLevel 告警级别
type AlertLevel string

const (
	AlertLevelInfo     AlertLevel = "info"
	AlertLevelWarning  AlertLevel = "warning"
	AlertLevelError    AlertLevel = "error"
	AlertLevelCritical AlertLevel = "critical"
)

// AlertStats 告警统计
type AlertStats struct {
	TotalAlerts   int64                    `json:"total_alerts"`
	AlertsByType  map[AlertType]int64      `json:"alerts_by_type"`
	AlertsByLevel map[AlertLevel]int64     `json:"alerts_by_level"`
	LastAlertTime time.Time                `json:"last_alert_time"`
	HandlerStats  map[string]*HandlerStats `json:"handler_stats"`
}

// HandlerStats 处理器统计
type HandlerStats struct {
	Name         string    `json:"name"`
	TotalSent    int64     `json:"total_sent"`
	SuccessCount int64     `json:"success_count"`
	FailureCount int64     `json:"failure_count"`
	LastSentTime time.Time `json:"last_sent_time"`
	IsAvailable  bool      `json:"is_available"`
}

// alertManagerImpl 告警管理器实现
type alertManagerImpl struct {
	handlers map[AlertType][]AlertHandler
	stats    *AlertStats
	mu       sync.RWMutex
	running  bool
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewAlertManager 创建告警管理器
func NewAlertManager() AlertManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &alertManagerImpl{
		handlers: make(map[AlertType][]AlertHandler),
		stats: &AlertStats{
			AlertsByType:  make(map[AlertType]int64),
			AlertsByLevel: make(map[AlertLevel]int64),
			HandlerStats:  make(map[string]*HandlerStats),
		},
		ctx:    ctx,
		cancel: cancel,
	}
}

// SendAlert 发送告警
func (am *alertManagerImpl) SendAlert(ctx context.Context, alert *Alert) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if !am.running {
		return fmt.Errorf("alert manager is not running")
	}

	// 更新统计信息
	am.updateStats(alert)

	// 获取对应类型的处理器
	handlers, exists := am.handlers[alert.Type]
	if !exists || len(handlers) == 0 {
		logx.Infof("No handlers registered for alert type: %s", alert.Type)
		return nil
	}

	// 并发发送告警到所有处理器
	var wg sync.WaitGroup
	errors := make(chan error, len(handlers))

	for _, handler := range handlers {
		if !handler.IsAvailable() {
			logx.Infof("Handler %s is not available, skipping", handler.Name())
			continue
		}

		wg.Add(1)
		go func(h AlertHandler) {
			defer wg.Done()

			if err := h.Handle(ctx, alert); err != nil {
				logx.Errorf("Handler %s failed to process alert: %v", h.Name(), err)
				errors <- fmt.Errorf("handler %s failed: %w", h.Name(), err)
				am.updateHandlerStats(h.Name(), false)
			} else {
				logx.Infof("Handler %s successfully processed alert: %s", h.Name(), alert.ID)
				am.updateHandlerStats(h.Name(), true)
			}
		}(handler)
	}

	// 等待所有处理器完成
	wg.Wait()
	close(errors)

	// 收集错误
	var allErrors []error
	for err := range errors {
		allErrors = append(allErrors, err)
	}

	if len(allErrors) > 0 {
		return fmt.Errorf("some handlers failed: %v", allErrors)
	}

	return nil
}

// RegisterHandler 注册告警处理器
func (am *alertManagerImpl) RegisterHandler(alertType AlertType, handler AlertHandler) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.handlers[alertType] = append(am.handlers[alertType], handler)

	// 初始化处理器统计
	am.stats.HandlerStats[handler.Name()] = &HandlerStats{
		Name:        handler.Name(),
		IsAvailable: handler.IsAvailable(),
	}

	logx.Infof("Registered alert handler %s for type %s", handler.Name(), alertType)
	return nil
}

// Start 启动告警管理器
func (am *alertManagerImpl) Start(ctx context.Context) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if am.running {
		return nil
	}

	am.running = true
	logx.Info("Alert manager started")
	return nil
}

// Stop 停止告警管理器
func (am *alertManagerImpl) Stop() error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if !am.running {
		return nil
	}

	am.cancel()
	am.running = false
	logx.Info("Alert manager stopped")
	return nil
}

// GetAlertStats 获取告警统计
func (am *alertManagerImpl) GetAlertStats() *AlertStats {
	am.mu.RLock()
	defer am.mu.RUnlock()

	// 深拷贝统计信息
	stats := &AlertStats{
		TotalAlerts:   am.stats.TotalAlerts,
		AlertsByType:  make(map[AlertType]int64),
		AlertsByLevel: make(map[AlertLevel]int64),
		LastAlertTime: am.stats.LastAlertTime,
		HandlerStats:  make(map[string]*HandlerStats),
	}

	for k, v := range am.stats.AlertsByType {
		stats.AlertsByType[k] = v
	}

	for k, v := range am.stats.AlertsByLevel {
		stats.AlertsByLevel[k] = v
	}

	for k, v := range am.stats.HandlerStats {
		stats.HandlerStats[k] = &HandlerStats{
			Name:         v.Name,
			TotalSent:    v.TotalSent,
			SuccessCount: v.SuccessCount,
			FailureCount: v.FailureCount,
			LastSentTime: v.LastSentTime,
			IsAvailable:  v.IsAvailable,
		}
	}

	return stats
}

// updateStats 更新统计信息
func (am *alertManagerImpl) updateStats(alert *Alert) {
	am.stats.TotalAlerts++
	am.stats.AlertsByType[alert.Type]++
	am.stats.AlertsByLevel[alert.Level]++
	am.stats.LastAlertTime = alert.Timestamp
}

// updateHandlerStats 更新处理器统计
func (am *alertManagerImpl) updateHandlerStats(handlerName string, success bool) {
	stats, exists := am.stats.HandlerStats[handlerName]
	if !exists {
		stats = &HandlerStats{Name: handlerName}
		am.stats.HandlerStats[handlerName] = stats
	}

	stats.TotalSent++
	stats.LastSentTime = time.Now()

	if success {
		stats.SuccessCount++
	} else {
		stats.FailureCount++
	}
}

// CreateAlert 创建告警的辅助函数
func CreateAlert(alertType AlertType, level AlertLevel, title, message string) *Alert {
	return &Alert{
		ID:          generateAlertID(),
		Type:        alertType,
		Level:       level,
		Title:       title,
		Message:     message,
		Labels:      make(map[string]string),
		Annotations: make(map[string]string),
		Timestamp:   time.Now(),
		Source:      "callback-task-system",
		Resolved:    false,
	}
}

// generateAlertID 生成告警ID
func generateAlertID() string {
	return fmt.Sprintf("alert_%d", time.Now().UnixNano())
}
