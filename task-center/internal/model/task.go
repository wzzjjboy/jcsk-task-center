package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// NullableJSON 可为空的JSON类型
type NullableJSON struct {
	json.RawMessage
	Valid bool
}

// Scan 实现sql.Scanner接口
func (nj *NullableJSON) Scan(value interface{}) error {
	if value == nil {
		nj.RawMessage, nj.Valid = nil, false
		return nil
	}
	nj.Valid = true
	switch v := value.(type) {
	case []byte:
		nj.RawMessage = json.RawMessage(v)
	case string:
		nj.RawMessage = json.RawMessage(v)
	default:
		return fmt.Errorf("cannot scan %T into NullableJSON", value)
	}
	return nil
}

// Value 实现driver.Valuer接口
func (nj NullableJSON) Value() (driver.Value, error) {
	if !nj.Valid {
		return nil, nil
	}
	return []byte(nj.RawMessage), nil
}

// MarshalJSON 实现json.Marshaler接口
func (nj NullableJSON) MarshalJSON() ([]byte, error) {
	if !nj.Valid {
		return []byte("null"), nil
	}
	return nj.RawMessage, nil
}

// UnmarshalJSON 实现json.Unmarshaler接口
func (nj *NullableJSON) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		nj.Valid = false
		nj.RawMessage = nil
		return nil
	}
	nj.Valid = true
	nj.RawMessage = json.RawMessage(data)
	return nil
}

// TaskStatus 任务状态枚举
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// IsValid 验证任务状态是否有效
func (ts TaskStatus) IsValid() bool {
	switch ts {
	case TaskStatusPending, TaskStatusRunning, TaskStatusCompleted, TaskStatusFailed, TaskStatusCancelled:
		return true
	default:
		return false
	}
}

// CanTransitionTo 检查是否可以转换到目标状态
func (ts TaskStatus) CanTransitionTo(target TaskStatus) bool {
	transitions := map[TaskStatus][]TaskStatus{
		TaskStatusPending:   {TaskStatusRunning, TaskStatusCancelled},
		TaskStatusRunning:   {TaskStatusCompleted, TaskStatusFailed, TaskStatusCancelled},
		TaskStatusCompleted: {},
		TaskStatusFailed:    {},
		TaskStatusCancelled: {},
	}

	allowedTargets, exists := transitions[ts]
	if !exists {
		return false
	}

	for _, allowed := range allowedTargets {
		if allowed == target {
			return true
		}
	}
	return false
}

// Task 任务模型
type Task struct {
	// 基础信息
	ID          string `json:"id" db:"id" gorm:"primaryKey;size:64"`
	AsynqTaskID string `json:"asynq_task_id" db:"asynq_task_id" gorm:"uniqueIndex;size:64"`

	// 回调配置
	CallbackURL    string       `json:"callback_url" db:"callback_url" gorm:"size:1024;not null" validate:"required,url"`
	HTTPMethod     string       `json:"http_method" db:"http_method" gorm:"size:10;default:POST"`
	RequestHeaders JSONMap      `json:"request_headers" db:"request_headers" gorm:"type:json"`
	Payload        NullableJSON `json:"payload" db:"payload" gorm:"type:json"`

	// 重试配置
	RetryIntervals DurationSlice `json:"retry_intervals" db:"retry_intervals" gorm:"type:json"`
	MaxRetries     int           `json:"max_retries" db:"max_retries" gorm:"default:3"`
	CurrentRetry   int           `json:"current_retry" db:"current_retry" gorm:"default:0"`

	// 任务状态和调度
	Status        TaskStatus `json:"status" db:"status" gorm:"type:enum('pending','running','completed','failed','cancelled');default:pending"`
	ExecuteAt     *time.Time `json:"execute_at" db:"execute_at"`
	NextExecuteAt *time.Time `json:"next_execute_at" db:"next_execute_at"`
	Timeout       int64      `json:"timeout" db:"timeout" gorm:"default:30000"` // 毫秒

	// 业务信息
	Description string `json:"description" db:"description" gorm:"size:500"`
	BusinessID  string `json:"business_id" db:"business_id" gorm:"size:128;index"`
	Priority    int8   `json:"priority" db:"priority" gorm:"default:5"`

	// 时间戳
	CreatedAt   time.Time  `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`

	// 关联数据（不存储在数据库）
	ExecutionLogs   []*ExecutionLog `json:"execution_logs,omitempty" gorm:"-"`
	ExecutionCount  int64           `json:"execution_count,omitempty" gorm:"-"`
	LastExecuteTime *time.Time      `json:"last_execute_time,omitempty" gorm:"-"`
	AvgDuration     float64         `json:"avg_duration,omitempty" gorm:"-"`
}

// Validate 验证任务数据
func (t *Task) Validate() error {
	// 验证回调URL
	if t.CallbackURL == "" {
		return fmt.Errorf("callback URL is required")
	}

	parsedURL, err := url.Parse(t.CallbackURL)
	if err != nil {
		return fmt.Errorf("invalid callback URL: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("callback URL must use http or https scheme")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("callback URL must have a valid host")
	}

	// 验证HTTP方法
	if t.HTTPMethod != "POST" && t.HTTPMethod != "PUT" && t.HTTPMethod != "PATCH" {
		return fmt.Errorf("invalid HTTP method: %s", t.HTTPMethod)
	}

	// 验证重试配置
	if t.MaxRetries < 0 || t.MaxRetries > 10 {
		return fmt.Errorf("max_retries must be between 0 and 10")
	}

	// 验证超时时间
	if t.Timeout < 1000 || t.Timeout > 300000 { // 1秒到5分钟
		return fmt.Errorf("timeout must be between 1s and 5m")
	}

	// 验证优先级
	if t.Priority < 1 || t.Priority > 10 {
		return fmt.Errorf("priority must be between 1 and 10")
	}

	return nil
}

// GetCallbackHost 获取回调URL的主机名
func (t *Task) GetCallbackHost() string {
	if u, err := url.Parse(t.CallbackURL); err == nil {
		return u.Host
	}
	return ""
}

// IsExpired 检查任务是否已过期
func (t *Task) IsExpired(maxAge time.Duration) bool {
	return time.Since(t.CreatedAt) > maxAge
}

// GetNextRetryInterval 获取下次重试间隔
func (t *Task) GetNextRetryInterval() (time.Duration, bool) {
	if t.CurrentRetry >= len(t.RetryIntervals) {
		return 0, false
	}
	return t.RetryIntervals[t.CurrentRetry], true
}

// CalculateNextExecuteTime 计算下次执行时间
func (t *Task) CalculateNextExecuteTime() *time.Time {
	if interval, hasNext := t.GetNextRetryInterval(); hasNext {
		nextTime := time.Now().Add(interval)
		return &nextTime
	}
	return nil
}
