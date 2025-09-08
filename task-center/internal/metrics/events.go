package metrics

import (
	"time"

	"task-center/internal/model"
)

// TaskCreatedEvent 任务创建事件
type TaskCreatedEvent struct {
	TaskID      string    `json:"task_id"`
	BusinessID  string    `json:"business_id"`
	CallbackURL string    `json:"callback_url"`
	Timestamp   time.Time `json:"timestamp"`
}

// TaskCompletedEvent 任务完成事件
type TaskCompletedEvent struct {
	TaskID      string        `json:"task_id"`
	BusinessID  string        `json:"business_id"`
	CallbackURL string        `json:"callback_url"`
	Duration    time.Duration `json:"duration"`
	Timestamp   time.Time     `json:"timestamp"`
}

// TaskFailedEvent 任务失败事件
type TaskFailedEvent struct {
	TaskID      string    `json:"task_id"`
	BusinessID  string    `json:"business_id"`
	CallbackURL string    `json:"callback_url"`
	ErrorType   string    `json:"error_type"`
	ErrorMsg    string    `json:"error_msg"`
	Timestamp   time.Time `json:"timestamp"`
}

// TaskCancelledEvent 任务取消事件
type TaskCancelledEvent struct {
	TaskID      string    `json:"task_id"`
	BusinessID  string    `json:"business_id"`
	CallbackURL string    `json:"callback_url"`
	Timestamp   time.Time `json:"timestamp"`
}

// CallbackExecutedEvent 回调执行事件
type CallbackExecutedEvent struct {
	TaskID     string        `json:"task_id"`
	URL        string        `json:"url"`
	Method     string        `json:"method"`
	StatusCode int           `json:"status_code"`
	Duration   time.Duration `json:"duration"`
	Success    bool          `json:"success"`
	Timestamp  time.Time     `json:"timestamp"`
}

// CallbackTimeoutEvent 回调超时事件
type CallbackTimeoutEvent struct {
	TaskID    string    `json:"task_id"`
	URL       string    `json:"url"`
	Method    string    `json:"method"`
	Timeout   time.Duration `json:"timeout"`
	Timestamp time.Time `json:"timestamp"`
}

// CallbackRetryEvent 回调重试事件
type CallbackRetryEvent struct {
	TaskID      string    `json:"task_id"`
	URL         string    `json:"url"`
	Method      string    `json:"method"`
	RetryCount  int       `json:"retry_count"`
	MaxRetries  int       `json:"max_retries"`
	NextRetryAt time.Time `json:"next_retry_at"`
	Timestamp   time.Time `json:"timestamp"`
}

// SystemResourceEvent 系统资源事件
type SystemResourceEvent struct {
	CPUUsage       float64   `json:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage"`
	GoroutineCount int64     `json:"goroutine_count"`
	DBConnActive   int64     `json:"db_conn_active"`
	DBConnIdle     int64     `json:"db_conn_idle"`
	RedisConnected bool      `json:"redis_connected"`
	Timestamp      time.Time `json:"timestamp"`
}

// EventPublisher 事件发布器接口
type EventPublisher interface {
	PublishTaskCreated(task *model.Task)
	PublishTaskCompleted(task *model.Task, duration time.Duration)
	PublishTaskFailed(task *model.Task, errorType, errorMsg string)
	PublishTaskCancelled(task *model.Task)
	PublishCallbackExecuted(taskID, url, method string, statusCode int, duration time.Duration, success bool)
	PublishCallbackTimeout(taskID, url, method string, timeout time.Duration)
	PublishCallbackRetry(taskID, url, method string, retryCount, maxRetries int, nextRetryAt time.Time)
	PublishSystemResource(cpuUsage, memoryUsage float64, goroutineCount, dbConnActive, dbConnIdle int64, redisConnected bool)
}

// DefaultEventPublisher 默认事件发布器
type DefaultEventPublisher struct {
	updater *RealTimeMetricsUpdater
}

// NewDefaultEventPublisher 创建默认事件发布器
func NewDefaultEventPublisher(updater *RealTimeMetricsUpdater) *DefaultEventPublisher {
	return &DefaultEventPublisher{
		updater: updater,
	}
}

// PublishTaskCreated 发布任务创建事件
func (p *DefaultEventPublisher) PublishTaskCreated(task *model.Task) {
	event := &TaskCreatedEvent{
		TaskID:      task.ID,
		BusinessID:  task.BusinessID,
		CallbackURL: task.CallbackURL,
		Timestamp:   time.Now(),
	}
	p.updater.PublishEvent("task.created", event)
}

// PublishTaskCompleted 发布任务完成事件
func (p *DefaultEventPublisher) PublishTaskCompleted(task *model.Task, duration time.Duration) {
	event := &TaskCompletedEvent{
		TaskID:      task.ID,
		BusinessID:  task.BusinessID,
		CallbackURL: task.CallbackURL,
		Duration:    duration,
		Timestamp:   time.Now(),
	}
	p.updater.PublishEvent("task.completed", event)
}

// PublishTaskFailed 发布任务失败事件
func (p *DefaultEventPublisher) PublishTaskFailed(task *model.Task, errorType, errorMsg string) {
	event := &TaskFailedEvent{
		TaskID:      task.ID,
		BusinessID:  task.BusinessID,
		CallbackURL: task.CallbackURL,
		ErrorType:   errorType,
		ErrorMsg:    errorMsg,
		Timestamp:   time.Now(),
	}
	p.updater.PublishEvent("task.failed", event)
}

// PublishTaskCancelled 发布任务取消事件
func (p *DefaultEventPublisher) PublishTaskCancelled(task *model.Task) {
	event := &TaskCancelledEvent{
		TaskID:      task.ID,
		BusinessID:  task.BusinessID,
		CallbackURL: task.CallbackURL,
		Timestamp:   time.Now(),
	}
	p.updater.PublishEvent("task.cancelled", event)
}

// PublishCallbackExecuted 发布回调执行事件
func (p *DefaultEventPublisher) PublishCallbackExecuted(taskID, url, method string, statusCode int, duration time.Duration, success bool) {
	event := &CallbackExecutedEvent{
		TaskID:     taskID,
		URL:        url,
		Method:     method,
		StatusCode: statusCode,
		Duration:   duration,
		Success:    success,
		Timestamp:  time.Now(),
	}
	p.updater.PublishEvent("callback.executed", event)
}

// PublishCallbackTimeout 发布回调超时事件
func (p *DefaultEventPublisher) PublishCallbackTimeout(taskID, url, method string, timeout time.Duration) {
	event := &CallbackTimeoutEvent{
		TaskID:    taskID,
		URL:       url,
		Method:    method,
		Timeout:   timeout,
		Timestamp: time.Now(),
	}
	p.updater.PublishEvent("callback.timeout", event)
}

// PublishCallbackRetry 发布回调重试事件
func (p *DefaultEventPublisher) PublishCallbackRetry(taskID, url, method string, retryCount, maxRetries int, nextRetryAt time.Time) {
	event := &CallbackRetryEvent{
		TaskID:      taskID,
		URL:         url,
		Method:      method,
		RetryCount:  retryCount,
		MaxRetries:  maxRetries,
		NextRetryAt: nextRetryAt,
		Timestamp:   time.Now(),
	}
	p.updater.PublishEvent("callback.retry", event)
}

// PublishSystemResource 发布系统资源事件
func (p *DefaultEventPublisher) PublishSystemResource(cpuUsage, memoryUsage float64, goroutineCount, dbConnActive, dbConnIdle int64, redisConnected bool) {
	event := &SystemResourceEvent{
		CPUUsage:       cpuUsage,
		MemoryUsage:    memoryUsage,
		GoroutineCount: goroutineCount,
		DBConnActive:   dbConnActive,
		DBConnIdle:     dbConnIdle,
		RedisConnected: redisConnected,
		Timestamp:      time.Now(),
	}
	p.updater.PublishEvent("system.resource", event)
}
