package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"email-service/shared/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// MonitorManager 监控管理器
type MonitorManager struct {
	collector    *MetricsCollector
	alertManager *AlertManager
	ticker       *time.Ticker
	stopCh       chan struct{}
	running      bool
	mutex        sync.RWMutex
	logger       logx.Logger
	config       *MonitorConfig
}

// MonitorConfig 监控配置
type MonitorConfig struct {
	// 指标收集间隔
	MetricsInterval time.Duration `json:"metrics_interval"`
	// 告警检查间隔
	AlertInterval time.Duration `json:"alert_interval"`
	// 是否启用监控
	Enabled bool `json:"enabled"`
	// 是否启用告警
	AlertEnabled bool `json:"alert_enabled"`
	// Webhook通知URL
	WebhookURL string `json:"webhook_url,omitempty"`
	// Webhook超时时间
	WebhookTimeout time.Duration `json:"webhook_timeout"`
}

// DefaultMonitorConfig 默认监控配置
func DefaultMonitorConfig() *MonitorConfig {
	return &MonitorConfig{
		MetricsInterval: 30 * time.Second,
		AlertInterval:   60 * time.Second,
		Enabled:         true,
		AlertEnabled:    true,
		WebhookTimeout:  10 * time.Second,
	}
}

// NewMonitorManager 创建监控管理器
func NewMonitorManager(
	emailTasksModel model.EmailTasksModel,
	emailAccountsModel model.EmailAccountsModel,
	config *MonitorConfig,
) *MonitorManager {
	if config == nil {
		config = DefaultMonitorConfig()
	}

	collector := NewMetricsCollector(emailTasksModel, emailAccountsModel)
	alertManager := NewAlertManager(collector)

	// 添加默认告警规则
	for _, rule := range CreateDefaultRules() {
		alertManager.AddRule(rule)
	}

	// 添加默认通知器
	alertManager.AddNotifier(NewLogNotifier())
	if config.WebhookURL != "" {
		alertManager.AddNotifier(NewWebhookNotifier("webhook", config.WebhookURL, config.WebhookTimeout))
	}

	return &MonitorManager{
		collector:    collector,
		alertManager: alertManager,
		stopCh:       make(chan struct{}),
		logger:       logx.WithContext(context.Background()),
		config:       config,
	}
}

// Start 启动监控
func (mm *MonitorManager) Start() error {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	if mm.running {
		return nil
	}

	if !mm.config.Enabled {
		mm.logger.Info("Monitor is disabled")
		return nil
	}

	mm.logger.Info("Starting monitor manager")

	// 立即收集一次指标
	ctx := context.Background()
	mm.collector.CollectMetrics(ctx)

	// 启动定时任务
	mm.ticker = time.NewTicker(mm.config.MetricsInterval)
	mm.running = true

	go mm.run()

	mm.logger.Infof("Monitor manager started with metrics interval: %v, alert interval: %v",
		mm.config.MetricsInterval, mm.config.AlertInterval)

	return nil
}

// Stop 停止监控
func (mm *MonitorManager) Stop() {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	if !mm.running {
		return
	}

	mm.logger.Info("Stopping monitor manager")

	close(mm.stopCh)
	if mm.ticker != nil {
		mm.ticker.Stop()
	}
	mm.running = false

	mm.logger.Info("Monitor manager stopped")
}

// IsRunning 检查是否运行中
func (mm *MonitorManager) IsRunning() bool {
	mm.mutex.RLock()
	defer mm.mutex.RUnlock()
	return mm.running
}

// GetConfig 获取配置
func (mm *MonitorManager) GetConfig() *MonitorConfig {
	return mm.config
}

// UpdateConfig 更新配置
func (mm *MonitorManager) UpdateConfig(config *MonitorConfig) {
	mm.mutex.Lock()
	defer mm.mutex.Unlock()

	mm.config = config

	// 如果监控正在运行，重启以应用新配置
	if mm.running {
		mm.logger.Info("Restarting monitor with new config")
		mm.stop()  // 内部停止，不加锁
		mm.start() // 内部启动，不加锁
	}
}

// GetMetrics 获取当前指标
func (mm *MonitorManager) GetMetrics() *SystemMetrics {
	return mm.collector.GetMetrics()
}

// GetAlerts 获取告警列表
func (mm *MonitorManager) GetAlerts() []*Alert {
	return mm.alertManager.GetAlerts()
}

// GetActiveAlerts 获取活跃告警
func (mm *MonitorManager) GetActiveAlerts() []*Alert {
	return mm.alertManager.GetActiveAlerts()
}

// SilenceAlert 静默告警
func (mm *MonitorManager) SilenceAlert(alertID string, duration time.Duration) error {
	return mm.alertManager.SilenceAlert(alertID, duration)
}

// ResolveAlert 手动解决告警
func (mm *MonitorManager) ResolveAlert(alertID string) error {
	return mm.alertManager.ResolveAlert(alertID)
}

// GetHealthStatus 获取健康状态
func (mm *MonitorManager) GetHealthStatus() map[string]interface{} {
	return mm.collector.GetHealthStatus()
}

// IsHealthy 检查系统是否健康
func (mm *MonitorManager) IsHealthy() bool {
	return mm.collector.IsHealthy()
}

// AddAlertRule 添加告警规则
func (mm *MonitorManager) AddAlertRule(rule AlertRule) {
	mm.alertManager.AddRule(rule)
}

// AddNotifier 添加通知器
func (mm *MonitorManager) AddNotifier(notifier AlertNotifier) {
	mm.alertManager.AddNotifier(notifier)
}

// GetStatus 获取监控状态
func (mm *MonitorManager) GetStatus() map[string]interface{} {
	status := map[string]interface{}{
		"running":       mm.IsRunning(),
		"config":        mm.config,
		"metrics":       mm.GetMetrics(),
		"active_alerts": len(mm.GetActiveAlerts()),
		"total_alerts":  len(mm.GetAlerts()),
		"healthy":       mm.IsHealthy(),
	}

	return status
}

// run 运行监控主循环
func (mm *MonitorManager) run() {
	mm.logger.Info("Monitor manager main loop started")

	alertTicker := time.NewTicker(mm.config.AlertInterval)
	defer alertTicker.Stop()

	for {
		select {
		case <-mm.ticker.C:
			// 收集指标
			mm.collectMetrics()

		case <-alertTicker.C:
			// 检查告警
			if mm.config.AlertEnabled {
				mm.checkAlerts()
			}

		case <-mm.stopCh:
			mm.logger.Info("Monitor manager main loop stopped")
			return
		}
	}
}

// collectMetrics 收集指标
func (mm *MonitorManager) collectMetrics() {
	ctx := context.Background()
	_, err := mm.collector.CollectMetrics(ctx)
	if err != nil {
		mm.logger.Errorf("Failed to collect metrics: %v", err)
	}
}

// checkAlerts 检查告警
func (mm *MonitorManager) checkAlerts() {
	err := mm.alertManager.CheckAlerts()
	if err != nil {
		mm.logger.Errorf("Failed to check alerts: %v", err)
	}
}

// start 内部启动方法（不加锁）
func (mm *MonitorManager) start() {
	if mm.running {
		return
	}

	if !mm.config.Enabled {
		mm.logger.Info("Monitor is disabled")
		return
	}

	mm.logger.Info("Starting monitor manager")

	// 立即收集一次指标
	ctx := context.Background()
	mm.collector.CollectMetrics(ctx)

	// 启动定时任务
	mm.ticker = time.NewTicker(mm.config.MetricsInterval)
	mm.running = true

	go mm.run()

	mm.logger.Infof("Monitor manager started with metrics interval: %v, alert interval: %v",
		mm.config.MetricsInterval, mm.config.AlertInterval)
}

// stop 内部停止方法（不加锁）
func (mm *MonitorManager) stop() {
	if !mm.running {
		return
	}

	mm.logger.Info("Stopping monitor manager")

	close(mm.stopCh)
	if mm.ticker != nil {
		mm.ticker.Stop()
	}
	mm.running = false

	// 重新创建stopCh以便重启
	mm.stopCh = make(chan struct{})

	mm.logger.Info("Monitor manager stopped")
}

// ForceCollectMetrics 强制收集指标
func (mm *MonitorManager) ForceCollectMetrics() (*SystemMetrics, error) {
	ctx := context.Background()
	return mm.collector.CollectMetrics(ctx)
}

// ForceCheckAlerts 强制检查告警
func (mm *MonitorManager) ForceCheckAlerts() error {
	return mm.alertManager.CheckAlerts()
}

// GetMetricsHistory 获取指标历史（模拟实现）
func (mm *MonitorManager) GetMetricsHistory(duration time.Duration) []SystemMetrics {
	// TODO: 实现指标历史存储和查询
	// 目前返回当前指标的副本
	current := mm.GetMetrics()
	return []SystemMetrics{*current}
}

// ExportMetrics 导出指标数据
func (mm *MonitorManager) ExportMetrics(format string) ([]byte, error) {
	metrics := mm.GetMetrics()

	switch format {
	case "json":
		return json.Marshal(metrics)
	case "prometheus":
		// TODO: 实现Prometheus格式导出
		return []byte("# Prometheus format not implemented yet"), nil
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}
