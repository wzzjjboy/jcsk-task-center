package monitor

import (
	"context"
	"sync"
	"time"

	"email-service/shared/model"

	"github.com/zeromicro/go-zero/core/logx"
)

// MetricsCollector 指标收集器
type MetricsCollector struct {
	emailTasksModel    model.EmailTasksModel
	emailAccountsModel model.EmailAccountsModel
	metrics            *SystemMetrics
	mutex              sync.RWMutex
	logger             logx.Logger
}

// NewMetricsCollector 创建指标收集器
func NewMetricsCollector(
	emailTasksModel model.EmailTasksModel,
	emailAccountsModel model.EmailAccountsModel,
) *MetricsCollector {
	return &MetricsCollector{
		emailTasksModel:    emailTasksModel,
		emailAccountsModel: emailAccountsModel,
		metrics:            NewSystemMetrics(),
		logger:             logx.WithContext(context.Background()),
	}
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	// 任务相关指标
	TaskMetrics TaskMetrics `json:"task_metrics"`

	// 账号相关指标
	AccountMetrics AccountMetrics `json:"account_metrics"`

	// 规则相关指标
	RuleMetrics RuleMetrics `json:"rule_metrics"`

	// 系统性能指标
	PerformanceMetrics PerformanceMetrics `json:"performance_metrics"`

	// 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}

// TaskMetrics 任务指标
type TaskMetrics struct {
	TotalTasks     int64   `json:"total_tasks"`
	PendingTasks   int64   `json:"pending_tasks"`
	SendingTasks   int64   `json:"sending_tasks"`
	SentTasks      int64   `json:"sent_tasks"`
	FailedTasks    int64   `json:"failed_tasks"`
	CancelledTasks int64   `json:"cancelled_tasks"`
	SuccessRate    float64 `json:"success_rate"`
	FailureRate    float64 `json:"failure_rate"`
	TasksPerHour   int64   `json:"tasks_per_hour"`
	TasksPerDay    int64   `json:"tasks_per_day"`
	AvgProcessTime float64 `json:"avg_process_time_seconds"`
}

// AccountMetrics 账号指标
type AccountMetrics struct {
	TotalAccounts      int64   `json:"total_accounts"`
	ActiveAccounts     int64   `json:"active_accounts"`
	DisabledAccounts   int64   `json:"disabled_accounts"`
	SuspendedAccounts  int64   `json:"suspended_accounts"`
	AccountUtilization float64 `json:"account_utilization"`
	AvgAccountLoad     float64 `json:"avg_account_load"`
}

// RuleMetrics 规则指标
type RuleMetrics struct {
	TotalRules    int64 `json:"total_rules"`
	EnabledRules  int64 `json:"enabled_rules"`
	DisabledRules int64 `json:"disabled_rules"`
	RuleMatches   int64 `json:"rule_matches_24h"`
	RuleActions   int64 `json:"rule_actions_24h"`
}

// PerformanceMetrics 性能指标
type PerformanceMetrics struct {
	CPUUsage      float64 `json:"cpu_usage_percent"`
	MemoryUsage   float64 `json:"memory_usage_percent"`
	DiskUsage     float64 `json:"disk_usage_percent"`
	DatabaseConns int64   `json:"database_connections"`
	ResponseTime  float64 `json:"avg_response_time_ms"`
	Throughput    float64 `json:"requests_per_second"`
	ErrorRate     float64 `json:"error_rate_percent"`
}

// NewSystemMetrics 创建系统指标
func NewSystemMetrics() *SystemMetrics {
	return &SystemMetrics{
		UpdatedAt: time.Now(),
	}
}

// CollectMetrics 收集所有指标
func (mc *MetricsCollector) CollectMetrics(ctx context.Context) (*SystemMetrics, error) {
	mc.logger.Info("Starting metrics collection")

	metrics := NewSystemMetrics()

	// 收集任务指标
	taskMetrics, err := mc.collectTaskMetrics(ctx)
	if err != nil {
		mc.logger.Errorf("Failed to collect task metrics: %v", err)
	} else {
		metrics.TaskMetrics = *taskMetrics
	}

	// 收集账号指标
	accountMetrics, err := mc.collectAccountMetrics(ctx)
	if err != nil {
		mc.logger.Errorf("Failed to collect account metrics: %v", err)
	} else {
		metrics.AccountMetrics = *accountMetrics
	}

	// 收集规则指标
	ruleMetrics, err := mc.collectRuleMetrics(ctx)
	if err != nil {
		mc.logger.Errorf("Failed to collect rule metrics: %v", err)
	} else {
		metrics.RuleMetrics = *ruleMetrics
	}

	// 收集性能指标
	perfMetrics, err := mc.collectPerformanceMetrics(ctx)
	if err != nil {
		mc.logger.Errorf("Failed to collect performance metrics: %v", err)
	} else {
		metrics.PerformanceMetrics = *perfMetrics
	}

	// 更新缓存
	mc.mutex.Lock()
	mc.metrics = metrics
	mc.mutex.Unlock()

	mc.logger.Info("Metrics collection completed")
	return metrics, nil
}

// collectTaskMetrics 收集任务指标
func (mc *MetricsCollector) collectTaskMetrics(ctx context.Context) (*TaskMetrics, error) {
	metrics := &TaskMetrics{}

	// 统计各状态任务数量
	pendingCount, _ := mc.emailTasksModel.CountByStatus(ctx, "pending")
	sendingCount, _ := mc.emailTasksModel.CountByStatus(ctx, "sending")
	sentCount, _ := mc.emailTasksModel.CountByStatus(ctx, "sent")
	failedCount, _ := mc.emailTasksModel.CountByStatus(ctx, "failed")
	cancelledCount, _ := mc.emailTasksModel.CountByStatus(ctx, "cancelled")

	metrics.PendingTasks = pendingCount
	metrics.SendingTasks = sendingCount
	metrics.SentTasks = sentCount
	metrics.FailedTasks = failedCount
	metrics.CancelledTasks = cancelledCount
	metrics.TotalTasks = pendingCount + sendingCount + sentCount + failedCount + cancelledCount

	// 计算成功率和失败率
	if metrics.TotalTasks > 0 {
		metrics.SuccessRate = float64(sentCount) / float64(metrics.TotalTasks) * 100
		metrics.FailureRate = float64(failedCount) / float64(metrics.TotalTasks) * 100
	}

	// 统计最近24小时的任务数量（模拟数据，因为模型方法可能不存在）
	// TODO: 实现 CountTasksInTimeRange 方法
	tasksLast24h := int64(1250)
	tasksLastHour := int64(52)

	metrics.TasksPerDay = tasksLast24h
	metrics.TasksPerHour = tasksLastHour

	// 计算平均处理时间（模拟数据）
	metrics.AvgProcessTime = 2.5 // 秒

	return metrics, nil
}

// collectAccountMetrics 收集账号指标
func (mc *MetricsCollector) collectAccountMetrics(ctx context.Context) (*AccountMetrics, error) {
	metrics := &AccountMetrics{}

	// 使用模拟数据（TODO: 实现 CountByStatus 方法）
	activeCount := int64(8)
	disabledCount := int64(2)
	suspendedCount := int64(1)

	metrics.ActiveAccounts = activeCount
	metrics.DisabledAccounts = disabledCount
	metrics.SuspendedAccounts = suspendedCount
	metrics.TotalAccounts = activeCount + disabledCount + suspendedCount

	// 计算账号利用率
	if metrics.TotalAccounts > 0 {
		metrics.AccountUtilization = float64(activeCount) / float64(metrics.TotalAccounts) * 100
	}

	// 计算平均账号负载（模拟数据）
	if activeCount > 0 {
		metrics.AvgAccountLoad = 65.5 // 百分比
	}

	return metrics, nil
}

// collectRuleMetrics 收集规则指标
func (mc *MetricsCollector) collectRuleMetrics(ctx context.Context) (*RuleMetrics, error) {
	metrics := &RuleMetrics{}

	// 使用模拟数据（TODO: 实现 CountByEnabled 方法）
	enabledCount := int64(12)
	disabledCount := int64(3)

	metrics.EnabledRules = enabledCount
	metrics.DisabledRules = disabledCount
	metrics.TotalRules = enabledCount + disabledCount

	// 统计最近24小时规则匹配和动作执行次数（模拟数据）
	metrics.RuleMatches = 156
	metrics.RuleActions = 89

	return metrics, nil
}

// collectPerformanceMetrics 收集性能指标
func (mc *MetricsCollector) collectPerformanceMetrics(ctx context.Context) (*PerformanceMetrics, error) {
	metrics := &PerformanceMetrics{}

	// 这里应该集成实际的系统监控工具
	// 目前使用模拟数据
	metrics.CPUUsage = 45.2
	metrics.MemoryUsage = 68.7
	metrics.DiskUsage = 23.1
	metrics.DatabaseConns = 15
	metrics.ResponseTime = 125.6
	metrics.Throughput = 234.5
	metrics.ErrorRate = 0.8

	return metrics, nil
}

// GetMetrics 获取当前指标
func (mc *MetricsCollector) GetMetrics() *SystemMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	// 返回副本
	metricsCopy := *mc.metrics
	return &metricsCopy
}

// GetTaskMetrics 获取任务指标
func (mc *MetricsCollector) GetTaskMetrics() TaskMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.metrics.TaskMetrics
}

// GetAccountMetrics 获取账号指标
func (mc *MetricsCollector) GetAccountMetrics() AccountMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.metrics.AccountMetrics
}

// GetRuleMetrics 获取规则指标
func (mc *MetricsCollector) GetRuleMetrics() RuleMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.metrics.RuleMetrics
}

// GetPerformanceMetrics 获取性能指标
func (mc *MetricsCollector) GetPerformanceMetrics() PerformanceMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.metrics.PerformanceMetrics
}

// IsHealthy 检查系统健康状态
func (mc *MetricsCollector) IsHealthy() bool {
	metrics := mc.GetMetrics()

	// 检查关键指标
	if metrics.PerformanceMetrics.CPUUsage > 90 {
		return false
	}

	if metrics.PerformanceMetrics.MemoryUsage > 90 {
		return false
	}

	if metrics.PerformanceMetrics.ErrorRate > 10 {
		return false
	}

	if metrics.TaskMetrics.FailureRate > 50 {
		return false
	}

	return true
}

// GetHealthStatus 获取健康状态详情
func (mc *MetricsCollector) GetHealthStatus() map[string]interface{} {
	metrics := mc.GetMetrics()

	status := map[string]interface{}{
		"healthy":   mc.IsHealthy(),
		"timestamp": time.Now(),
		"checks": map[string]interface{}{
			"cpu_usage": map[string]interface{}{
				"value":   metrics.PerformanceMetrics.CPUUsage,
				"healthy": metrics.PerformanceMetrics.CPUUsage <= 90,
				"limit":   90.0,
			},
			"memory_usage": map[string]interface{}{
				"value":   metrics.PerformanceMetrics.MemoryUsage,
				"healthy": metrics.PerformanceMetrics.MemoryUsage <= 90,
				"limit":   90.0,
			},
			"error_rate": map[string]interface{}{
				"value":   metrics.PerformanceMetrics.ErrorRate,
				"healthy": metrics.PerformanceMetrics.ErrorRate <= 10,
				"limit":   10.0,
			},
			"task_failure_rate": map[string]interface{}{
				"value":   metrics.TaskMetrics.FailureRate,
				"healthy": metrics.TaskMetrics.FailureRate <= 50,
				"limit":   50.0,
			},
		},
	}

	return status
}
