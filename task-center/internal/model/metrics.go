package model

import (
	"time"
)

// MetricType 指标类型枚举
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// AggregationWindow 聚合窗口枚举
type AggregationWindow string

const (
	AggregationWindow1m  AggregationWindow = "1m"
	AggregationWindow5m  AggregationWindow = "5m"
	AggregationWindow15m AggregationWindow = "15m"
	AggregationWindow1h  AggregationWindow = "1h"
	AggregationWindow1d  AggregationWindow = "1d"
)

// TaskMetric 任务指标模型
type TaskMetric struct {
	ID          string     `json:"id" db:"id" gorm:"primaryKey;size:64"`
	TaskID      string     `json:"task_id" db:"task_id" gorm:"size:64;index"`
	BusinessID  string     `json:"business_id" db:"business_id" gorm:"size:64;index"`
	MetricName  string     `json:"metric_name" db:"metric_name" gorm:"size:100;not null;index"`
	MetricValue float64    `json:"metric_value" db:"metric_value" gorm:"type:decimal(20,6);not null"`
	MetricType  MetricType `json:"metric_type" db:"metric_type" gorm:"type:enum('counter','gauge','histogram','summary');default:gauge"`
	Labels      JSONMap    `json:"labels" db:"labels" gorm:"type:json"`
	Timestamp   time.Time  `json:"timestamp" db:"timestamp" gorm:"index"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at" gorm:"autoCreateTime"`

	// 关联数据
	Task *Task `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// CallbackMetric 回调指标模型
type CallbackMetric struct {
	ID          string     `json:"id" db:"id" gorm:"primaryKey;size:64"`
	TaskID      string     `json:"task_id" db:"task_id" gorm:"size:64;index"`
	BusinessID  string     `json:"business_id" db:"business_id" gorm:"size:64;index"`
	MetricName  string     `json:"metric_name" db:"metric_name" gorm:"size:100;not null;index"`
	MetricValue float64    `json:"metric_value" db:"metric_value" gorm:"type:decimal(20,6);not null"`
	MetricType  MetricType `json:"metric_type" db:"metric_type" gorm:"type:enum('counter','gauge','histogram','summary');default:gauge"`
	Labels      JSONMap    `json:"labels" db:"labels" gorm:"type:json"`
	Timestamp   time.Time  `json:"timestamp" db:"timestamp" gorm:"index"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at" gorm:"autoCreateTime"`

	// 关联数据
	Task *Task `json:"task,omitempty" gorm:"foreignKey:TaskID"`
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

// TaskMetricsSummary 任务指标汇总
type TaskMetricsSummary struct {
	TotalCount  int64   `json:"total_count"`
	AvgDuration float64 `json:"avg_duration"`
	MaxDuration float64 `json:"max_duration"`
	MinDuration float64 `json:"min_duration"`
}

// CallbackMetricsSummary 回调指标汇总
type CallbackMetricsSummary struct {
	TotalCount   int64   `json:"total_count"`
	AvgDuration  float64 `json:"avg_duration"`
	MaxDuration  float64 `json:"max_duration"`
	MinDuration  float64 `json:"min_duration"`
	SuccessCount int64   `json:"success_count"`
	FailureCount int64   `json:"failure_count"`
}
