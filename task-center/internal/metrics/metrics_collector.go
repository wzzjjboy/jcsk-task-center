package metrics

import (
	"context"
	"time"
)

// MetricsCollector 指标收集器接口
type MetricsCollector interface {
	// 任务相关指标
	IncrementTaskTotal(labels map[string]string)
	IncrementTaskSuccess(labels map[string]string)
	IncrementTaskFailed(labels map[string]string, errorType string)
	RecordTaskDuration(duration time.Duration, labels map[string]string)
	SetActiveTasksGauge(count int64)
	SetPendingTasksGauge(count int64)

	// 回调相关指标
	IncrementCallbackTotal(url string, method string)
	IncrementCallbackSuccess(url string, statusCode int)
	IncrementCallbackTimeout(url string)
	RecordCallbackDuration(duration time.Duration, url string, statusCode int)
	RecordCallbackRetries(retryCount int, url string, finalStatus string)

	// 系统资源指标
	RecordCPUUsage(usage float64)
	RecordMemoryUsage(usage float64)
	RecordGoroutineCount(count int64)
	RecordDBConnections(active, idle int64)
	SetRedisConnectionStatus(connected bool)

	// 系统指标更新
	UpdateSystemMetrics(ctx context.Context)
}

// MetricsAggregator 指标聚合器接口
type MetricsAggregator interface {
	// 启动聚合器
	Start(ctx context.Context) error
	// 停止聚合器
	Stop() error
	// 获取业务指标
	GetBusinessMetrics(ctx context.Context) (*BusinessMetrics, error)
	// 获取回调指标
	GetCallbackMetrics(ctx context.Context) (*CallbackMetrics, error)
	// 获取系统指标
	GetSystemMetrics(ctx context.Context) (*SystemMetrics, error)
}

// BusinessMetrics 业务指标数据
type BusinessMetrics struct {
	TotalTasks     int64     `json:"total_tasks"`
	PendingTasks   int64     `json:"pending_tasks"`
	RunningTasks   int64     `json:"running_tasks"`
	CompletedTasks int64     `json:"completed_tasks"`
	FailedTasks    int64     `json:"failed_tasks"`
	CancelledTasks int64     `json:"cancelled_tasks"`
	SuccessRate    float64   `json:"success_rate"`
	FailureRate    float64   `json:"failure_rate"`
	AvgDuration    float64   `json:"avg_duration"`
	Timestamp      time.Time `json:"timestamp"`
}

// CallbackMetrics 回调指标数据
type CallbackMetrics struct {
	TotalRequests   int64     `json:"total_requests"`
	SuccessRequests int64     `json:"success_requests"`
	TimeoutRequests int64     `json:"timeout_requests"`
	ErrorRequests   int64     `json:"error_requests"`
	AvgDuration     float64   `json:"avg_duration"`
	P50Duration     float64   `json:"p50_duration"`
	P95Duration     float64   `json:"p95_duration"`
	P99Duration     float64   `json:"p99_duration"`
	Timestamp       time.Time `json:"timestamp"`
}

// SystemMetrics 系统指标数据
type SystemMetrics struct {
	CPUUsage       float64   `json:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage"`
	GoroutineCount int64     `json:"goroutine_count"`
	DBConnActive   int64     `json:"db_conn_active"`
	DBConnIdle     int64     `json:"db_conn_idle"`
	RedisConnected bool      `json:"redis_connected"`
	Timestamp      time.Time `json:"timestamp"`
}

// MetricEvent 指标事件
type MetricEvent struct {
	Type      MetricEventType    `json:"type"`
	Labels    map[string]string  `json:"labels"`
	Value     float64            `json:"value"`
	Timestamp time.Time          `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// MetricEventType 指标事件类型
type MetricEventType string

const (
	MetricEventTaskCreated    MetricEventType = "task.created"
	MetricEventTaskCompleted  MetricEventType = "task.completed"
	MetricEventTaskFailed     MetricEventType = "task.failed"
	MetricEventTaskCancelled  MetricEventType = "task.cancelled"
	MetricEventTaskDuration   MetricEventType = "task.duration"
	MetricEventCallbackStart  MetricEventType = "callback.start"
	MetricEventCallbackEnd    MetricEventType = "callback.end"
	MetricEventCallbackTimeout MetricEventType = "callback.timeout"
	MetricEventCallbackRetry  MetricEventType = "callback.retry"
	MetricEventSystemResource MetricEventType = "system.resource"
)

// TaskStats 任务统计数据
type TaskStats struct {
	Total     int64 `json:"total"`
	Pending   int64 `json:"pending"`
	Running   int64 `json:"running"`
	Completed int64 `json:"completed"`
	Failed    int64 `json:"failed"`
	Cancelled int64 `json:"cancelled"`
}

// CallbackStats 回调统计数据
type CallbackStats struct {
	Total       int64   `json:"total"`
	Success     int64   `json:"success"`
	Timeout     int64   `json:"timeout"`
	Error       int64   `json:"error"`
	AvgDuration float64 `json:"avg_duration"`
}

// GetSuccessRate 计算成功率
func (ts *TaskStats) GetSuccessRate() float64 {
	total := ts.Completed + ts.Failed
	if total == 0 {
		return 0
	}
	return float64(ts.Completed) / float64(total)
}

// GetFailureRate 计算失败率
func (ts *TaskStats) GetFailureRate() float64 {
	total := ts.Completed + ts.Failed
	if total == 0 {
		return 0
	}
	return float64(ts.Failed) / float64(total)
}

// GetSuccessRate 计算回调成功率
func (cs *CallbackStats) GetSuccessRate() float64 {
	if cs.Total == 0 {
		return 0
	}
	return float64(cs.Success) / float64(cs.Total)
}

// GetTimeoutRate 计算超时率
func (cs *CallbackStats) GetTimeoutRate() float64 {
	if cs.Total == 0 {
		return 0
	}
	return float64(cs.Timeout) / float64(cs.Total)
}

// GetErrorRate 计算错误率
func (cs *CallbackStats) GetErrorRate() float64 {
	if cs.Total == 0 {
		return 0
	}
	return float64(cs.Error) / float64(cs.Total)
}
