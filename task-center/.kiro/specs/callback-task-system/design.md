# 设计文档

## 概述

基于go-zero框架设计的定时回调任务系统，采用微服务架构，通过RESTful API提供服务。系统核心包括任务管理、定时调度、HTTP回调执行、重试机制、监控告警等模块。

### 核心特性
- 基于go-zero框架的高性能微服务架构
- 支持灵活的重试间隔配置
- 可靠的任务持久化和恢复机制
- 完善的监控指标和可扩展告警系统
- 高并发的任务调度和执行

## 架构

### 整体架构图

```mermaid
graph TB
    Client[客户端] --> Gateway[API Gateway]
    Gateway --> TaskAPI[任务管理API]
    Gateway --> QueryAPI[查询API]
    
    TaskAPI --> TaskService[任务服务]
    QueryAPI --> TaskService
    
    TaskService --> TaskRepo[任务仓储]
    TaskService --> Scheduler[任务调度器]
    
    Scheduler --> Executor[回调执行器]
    Executor --> HTTPClient[HTTP客户端]
    
    TaskRepo --> MySQL[(MySQL数据库)]
    Scheduler --> Redis[(Redis缓存)]
    
    Monitor[监控模块] --> Prometheus[Prometheus指标]
    Alert[告警模块] --> AlertInterface[告警接口]
    
    TaskService --> Monitor
    Executor --> Monitor
    Monitor --> Alert
```

### 服务分层

1. **API层** - 基于go-zero的API服务，处理HTTP请求
2. **业务层** - 任务管理、调度逻辑、回调执行
3. **数据层** - 数据持久化、缓存管理
4. **基础设施层** - 监控、告警、日志

## 定时任务调度机制

### 基于Asynq的调度架构

系统采用**Asynq异步任务队列**作为定时任务的核心驱动，结合Redis的持久化和MySQL的业务数据存储：

```mermaid
graph TB
    API[任务API] --> TaskService[任务服务]
    TaskService --> MySQL[(MySQL数据库)]
    TaskService --> AsynqClient[Asynq客户端]
    
    AsynqClient --> Redis[(Redis队列)]
    Redis --> AsynqServer[Asynq服务器]
    
    AsynqServer --> CallbackHandler[回调处理器]
    CallbackHandler --> HTTPClient[HTTP回调]
    CallbackHandler --> TaskService
    
    subgraph "Asynq任务队列"
        AsynqClient
        Redis
        AsynqServer
    end
    
    subgraph "业务层"
        TaskService
        CallbackHandler
    end
```

### Asynq集成设计

**核心优势：**
- **成熟稳定** - 生产级异步任务队列，久经考验
- **Redis驱动** - 基于Redis的可靠持久化和分布式支持
- **丰富特性** - 支持延时任务、重试、优先级、监控等
- **易于扩展** - 支持水平扩展，多实例部署

**任务流程：**
1. API接收任务创建请求
2. 任务数据存储到MySQL
3. 通过Asynq客户端将任务加入Redis队列
4. Asynq服务器从队列中取出任务执行
5. 回调处理器执行HTTP回调
6. 根据回调结果决定重试或完成

### Asynq任务定义

```go
// 回调任务载荷
type CallbackTaskPayload struct {
    TaskID      string          `json:"task_id"`
    CallbackURL string          `json:"callback_url"`
    Payload     json.RawMessage `json:"payload"`
    Timeout     time.Duration   `json:"timeout"`
    RetryCount  int             `json:"retry_count"`
    MaxRetries  int             `json:"max_retries"`
}

// Asynq任务类型
const (
    TypeCallbackTask = "callback:execute"
)

// 任务处理器
func HandleCallbackTask(ctx context.Context, t *asynq.Task) error {
    var payload CallbackTaskPayload
    if err := json.Unmarshal(t.Payload(), &payload); err != nil {
        return fmt.Errorf("json.Unmarshal failed: %v", err)
    }
    
    // 执行HTTP回调
    result := executeCallback(ctx, &payload)
    
    // 根据结果决定是否重试
    if result.ShouldRetry && payload.RetryCount < payload.MaxRetries {
        return fmt.Errorf("callback failed, will retry: %s", result.Error)
    }
    
    return nil
}
```

### 重试策略配置

```go
// Asynq重试配置
func getRetryDelays(intervals []time.Duration) []time.Duration {
    if len(intervals) == 0 {
        // 默认重试间隔：1分钟、5分钟、30分钟
        return []time.Duration{
            1 * time.Minute,
            5 * time.Minute,
            30 * time.Minute,
        }
    }
    return intervals
}

// 创建任务时的配置
func (s *TaskService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error) {
    // 保存任务到数据库
    task := &Task{
        ID:             generateID(),
        CallbackURL:    req.CallbackURL,
        Payload:        req.Payload,
        RetryIntervals: req.RetryIntervals,
        MaxRetries:     len(req.RetryIntervals),
        Status:         TaskStatusPending,
        CreatedAt:      time.Now(),
    }
    
    if err := s.taskRepo.Create(ctx, task); err != nil {
        return nil, err
    }
    
    // 创建Asynq任务
    payload := &CallbackTaskPayload{
        TaskID:      task.ID,
        CallbackURL: task.CallbackURL,
        Payload:     task.Payload,
        Timeout:     req.Timeout,
        MaxRetries:  task.MaxRetries,
    }
    
    asynqTask := asynq.NewTask(TypeCallbackTask, payload)
    
    // 配置任务选项
    opts := []asynq.Option{
        asynq.MaxRetry(task.MaxRetries),
        asynq.Queue("callback"),
    }
    
    // 如果是延时任务
    if req.ExecuteAt != nil {
        opts = append(opts, asynq.ProcessAt(*req.ExecuteAt))
    }
    
    // 自定义重试间隔
    if len(req.RetryIntervals) > 0 {
        opts = append(opts, asynq.Retention(24*time.Hour))
    }
    
    // 提交任务到队列
    info, err := s.asynqClient.Enqueue(asynqTask, opts...)
    if err != nil {
        return nil, fmt.Errorf("failed to enqueue task: %w", err)
    }
    
    // 更新任务状态
    task.AsynqTaskID = info.ID
    s.taskRepo.Update(ctx, task)
    
    return task, nil
}
```

### Asynq服务器配置

```go
// Asynq服务器初始化
func NewAsynqServer(redisOpt asynq.RedisClientOpt, cfg *Config) *asynq.Server {
    return asynq.NewServer(
        redisOpt,
        asynq.Config{
            Concurrency: cfg.Scheduler.WorkerCount,
            Queues: map[string]int{
                "callback": 6,  // 高优先级
                "default":  3,  // 默认优先级
                "low":      1,  // 低优先级
            },
            ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
                // 错误处理和告警
                log.Errorf("Task failed: %s, error: %v", task.Type(), err)
            }),
            Logger: log.New(os.Stdout, "", log.LstdFlags),
        },
    )
}

// 注册任务处理器
func RegisterHandlers(mux *asynq.ServeMux, taskService *TaskService) {
    mux.HandleFunc(TypeCallbackTask, taskService.HandleCallbackTask)
}
```

## 组件和接口

### 1. API服务 (go-zero API)

#### 任务管理API
```go
// 创建任务
POST /api/v1/tasks
{
    "callback_url": "https://example.com/callback",
    "payload": {...},
    "retry_intervals": ["1m", "5m", "30m", "2h"],
    "max_retries": 4,
    "timeout": "30s"
}

// 查询任务
GET /api/v1/tasks/{task_id}

// 取消任务
DELETE /api/v1/tasks/{task_id}

// 查询任务列表
GET /api/v1/tasks?status=pending&page=1&size=20
```

#### 监控API
```go
// 获取系统指标
GET /api/v1/metrics

// 健康检查
GET /api/v1/health
```

### 2. 核心服务组件

#### TaskService (任务服务)
```go
type TaskService interface {
    CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error)
    GetTask(ctx context.Context, taskID string) (*Task, error)
    CancelTask(ctx context.Context, taskID string) error
    ListTasks(ctx context.Context, filter *TaskFilter) ([]*Task, error)
    UpdateTaskStatus(ctx context.Context, taskID string, status TaskStatus) error
}
```

#### AsynqTaskManager (Asynq任务管理器)
```go
type AsynqTaskManager interface {
    EnqueueTask(ctx context.Context, task *Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
    CancelTask(ctx context.Context, taskID string) error
    GetTaskInfo(ctx context.Context, taskID string) (*asynq.TaskInfo, error)
    ListTasks(ctx context.Context, queue string) ([]*asynq.TaskInfo, error)
}

type AsynqTaskManagerImpl struct {
    client    *asynq.Client
    inspector *asynq.Inspector
}
```

#### CallbackExecutor (回调执行器)
```go
type CallbackExecutor interface {
    Execute(ctx context.Context, task *Task) *ExecutionResult
    ValidateResponse(resp *http.Response) bool
}
```

#### DataCleanupService (数据清理服务)
```go
type DataCleanupService interface {
    Start(ctx context.Context) error
    Stop() error
    CleanupExecutionLogs(ctx context.Context, retentionDays int) (*CleanupResult, error)
    CleanupTasks(ctx context.Context, status TaskStatus, retentionDays int) (*CleanupResult, error)
}

type CleanupResult struct {
    DeletedCount int64     `json:"deleted_count"`
    StartTime    time.Time `json:"start_time"`
    EndTime      time.Time `json:"end_time"`
    Duration     time.Duration `json:"duration"`
    Error        string    `json:"error,omitempty"`
}
```

### 3. 数据访问层

#### TaskRepository (任务仓储)
```go
type TaskRepository interface {
    Create(ctx context.Context, task *Task) error
    GetByID(ctx context.Context, id string) (*Task, error)
    Update(ctx context.Context, task *Task) error
    Delete(ctx context.Context, id string) error
    ListPendingTasks(ctx context.Context) ([]*Task, error)
    ListByStatus(ctx context.Context, status TaskStatus, limit int) ([]*Task, error)
}
```

## 数据模型

### Go数据模型详细定义

#### 任务模型 (Task)
```go
package model

import (
    "database/sql/driver"
    "encoding/json"
    "fmt"
    "net/url"
    "time"
)

// Task 任务模型
type Task struct {
    // 基础信息
    ID            string     `json:"id" db:"id" gorm:"primaryKey;size:64"`
    AsynqTaskID   string     `json:"asynq_task_id" db:"asynq_task_id" gorm:"uniqueIndex;size:64"`
    
    // 回调配置
    CallbackURL     string          `json:"callback_url" db:"callback_url" gorm:"size:1024;not null" validate:"required,url"`
    HTTPMethod      string          `json:"http_method" db:"http_method" gorm:"size:10;default:POST"`
    RequestHeaders  JSONMap         `json:"request_headers" db:"request_headers" gorm:"type:json"`
    Payload         json.RawMessage `json:"payload" db:"payload" gorm:"type:json"`
    
    // 重试配置
    RetryIntervals  DurationSlice   `json:"retry_intervals" db:"retry_intervals" gorm:"type:json"`
    MaxRetries      int             `json:"max_retries" db:"max_retries" gorm:"default:3"`
    CurrentRetry    int             `json:"current_retry" db:"current_retry" gorm:"default:0"`
    
    // 任务状态和调度
    Status          TaskStatus      `json:"status" db:"status" gorm:"type:enum('pending','running','completed','failed','cancelled');default:pending"`
    ExecuteAt       *time.Time      `json:"execute_at" db:"execute_at"`
    NextExecuteAt   *time.Time      `json:"next_execute_at" db:"next_execute_at"`
    Timeout         time.Duration   `json:"timeout" db:"timeout" gorm:"default:30000"` // 毫秒
    
    // 业务信息
    Description     string          `json:"description" db:"description" gorm:"size:500"`
    BusinessID      string          `json:"business_id" db:"business_id" gorm:"size:128;index"`
    Priority        int8            `json:"priority" db:"priority" gorm:"default:5"`
    
    // 时间戳
    CreatedAt       time.Time       `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
    UpdatedAt       time.Time       `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
    CompletedAt     *time.Time      `json:"completed_at" db:"completed_at"`
    
    // 关联数据（不存储在数据库）
    ExecutionLogs   []*ExecutionLog `json:"execution_logs,omitempty" gorm:"-"`
    ExecutionCount  int64           `json:"execution_count,omitempty" gorm:"-"`
    LastExecuteTime *time.Time      `json:"last_execute_time,omitempty" gorm:"-"`
    AvgDuration     float64         `json:"avg_duration,omitempty" gorm:"-"`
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

// Validate 验证任务数据
func (t *Task) Validate() error {
    // 验证回调URL
    if _, err := url.Parse(t.CallbackURL); err != nil {
        return fmt.Errorf("invalid callback URL: %w", err)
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
    if t.Timeout < time.Second || t.Timeout > 5*time.Minute {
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
```

#### 执行日志模型 (ExecutionLog)
```go
// ExecutionLog 执行日志模型
type ExecutionLog struct {
    // 基础信息
    ID            string    `json:"id" db:"id" gorm:"primaryKey;size:64"`
    TaskID        string    `json:"task_id" db:"task_id" gorm:"size:64;not null;index"`
    
    // 执行信息
    ExecuteTime   time.Time `json:"execute_time" db:"execute_time" gorm:"autoCreateTime;index"`
    AttemptNumber int       `json:"attempt_number" db:"attempt_number" gorm:"not null"`
    
    // HTTP请求信息
    RequestURL     string          `json:"request_url" db:"request_url" gorm:"size:1024"`
    RequestMethod  string          `json:"request_method" db:"request_method" gorm:"size:10"`
    RequestHeaders JSONMap         `json:"request_headers" db:"request_headers" gorm:"type:json"`
    RequestBody    string          `json:"request_body" db:"request_body" gorm:"type:text"`
    
    // HTTP响应信息
    ResponseCode    int             `json:"response_code" db:"response_code" gorm:"index"`
    ResponseHeaders JSONMap         `json:"response_headers" db:"response_headers" gorm:"type:json"`
    ResponseBody    string          `json:"response_body" db:"response_body" gorm:"type:text"`
    
    // 执行结果
    Duration        int64           `json:"duration" db:"duration"` // 毫秒
    IsSuccess       bool            `json:"is_success" db:"is_success" gorm:"index"`
    ShouldRetry     bool            `json:"should_retry" db:"should_retry"`
    
    // 错误信息
    ErrorMessage    string          `json:"error_message" db:"error_message" gorm:"type:text"`
    ErrorType       ErrorType       `json:"error_type" db:"error_type" gorm:"type:enum('timeout','connection_error','http_error','parse_error','unknown')"`
    ErrorCode       string          `json:"error_code" db:"error_code" gorm:"size:50"`
    
    // 网络信息
    RemoteAddr         string       `json:"remote_addr" db:"remote_addr" gorm:"size:45"`
    DNSLookupTime      int64        `json:"dns_lookup_time" db:"dns_lookup_time"`      // 毫秒
    TCPConnectTime     int64        `json:"tcp_connect_time" db:"tcp_connect_time"`    // 毫秒
    TLSHandshakeTime   int64        `json:"tls_handshake_time" db:"tls_handshake_time"` // 毫秒
    
    // 时间戳
    CreatedAt       time.Time       `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
    
    // 关联数据
    Task            *Task           `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// ErrorType 错误类型枚举
type ErrorType string

const (
    ErrorTypeTimeout         ErrorType = "timeout"
    ErrorTypeConnectionError ErrorType = "connection_error"
    ErrorTypeHTTPError       ErrorType = "http_error"
    ErrorTypeParseError      ErrorType = "parse_error"
    ErrorTypeUnknown         ErrorType = "unknown"
)

// GetDurationSeconds 获取执行时间（秒）
func (el *ExecutionLog) GetDurationSeconds() float64 {
    return float64(el.Duration) / 1000.0
}

// IsHTTPError 判断是否为HTTP错误
func (el *ExecutionLog) IsHTTPError() bool {
    return el.ResponseCode >= 400
}

// IsServerError 判断是否为服务器错误
func (el *ExecutionLog) IsServerError() bool {
    return el.ResponseCode >= 500
}

// GetStatusCodeGroup 获取状态码分组
func (el *ExecutionLog) GetStatusCodeGroup() int {
    if el.ResponseCode == 0 {
        return 0
    }
    return el.ResponseCode / 100
}
```

#### 指标模型
```go
// TaskMetric 任务指标模型
type TaskMetric struct {
    ID                string          `json:"id" db:"id" gorm:"primaryKey;size:64"`
    TaskID            string          `json:"task_id" db:"task_id" gorm:"size:64;index"`
    MetricName        string          `json:"metric_name" db:"metric_name" gorm:"size:100;not null;index"`
    MetricValue       float64         `json:"metric_value" db:"metric_value" gorm:"type:decimal(20,6);not null"`
    MetricType        MetricType      `json:"metric_type" db:"metric_type" gorm:"type:enum('counter','gauge','histogram','summary');default:gauge"`
    Labels            JSONMap         `json:"labels" db:"labels" gorm:"type:json"`
    AggregationWindow AggregationWindow `json:"aggregation_window" db:"aggregation_window" gorm:"type:enum('1m','5m','15m','1h','1d');default:1m"`
    RecordedAt        time.Time       `json:"recorded_at" db:"recorded_at" gorm:"autoCreateTime;index"`
    
    // 关联数据
    Task              *Task           `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// CallbackMetric 回调指标模型
type CallbackMetric struct {
    ID               string    `json:"id" db:"id" gorm:"primaryKey;size:64"`
    ExecutionLogID   string    `json:"execution_log_id" db:"execution_log_id" gorm:"size:64;index"`
    CallbackHost     string    `json:"callback_host" db:"callback_host" gorm:"size:255;not null;index"`
    CallbackPath     string    `json:"callback_path" db:"callback_path" gorm:"size:500"`
    HTTPMethod       string    `json:"http_method" db:"http_method" gorm:"size:10"`
    ResponseTime     float64   `json:"response_time" db:"response_time" gorm:"type:decimal(10,3)"` // 毫秒
    StatusCodeGroup  int8      `json:"status_code_group" db:"status_code_group" gorm:"index"`
    IsTimeout        bool      `json:"is_timeout" db:"is_timeout" gorm:"default:false"`
    IsRetry          bool      `json:"is_retry" db:"is_retry" gorm:"default:false"`
    IsSuccess        bool      `json:"is_success" db:"is_success" gorm:"default:false"`
    RecordedAt       time.Time `json:"recorded_at" db:"recorded_at" gorm:"autoCreateTime;index"`
    
    // 关联数据
    ExecutionLog     *ExecutionLog `json:"execution_log,omitempty" gorm:"foreignKey:ExecutionLogID"`
}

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
```

#### 自定义数据类型
```go
// JSONMap JSON映射类型
type JSONMap map[string]interface{}

// Scan 实现sql.Scanner接口
func (j *JSONMap) Scan(value interface{}) error {
    if value == nil {
        *j = make(JSONMap)
        return nil
    }
    
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("cannot scan %T into JSONMap", value)
    }
    
    return json.Unmarshal(bytes, j)
}

// Value 实现driver.Valuer接口
func (j JSONMap) Value() (driver.Value, error) {
    if j == nil {
        return nil, nil
    }
    return json.Marshal(j)
}

// DurationSlice 时间间隔切片类型
type DurationSlice []time.Duration

// Scan 实现sql.Scanner接口
func (ds *DurationSlice) Scan(value interface{}) error {
    if value == nil {
        *ds = make(DurationSlice, 0)
        return nil
    }
    
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("cannot scan %T into DurationSlice", value)
    }
    
    var strSlice []string
    if err := json.Unmarshal(bytes, &strSlice); err != nil {
        return err
    }
    
    *ds = make(DurationSlice, len(strSlice))
    for i, str := range strSlice {
        duration, err := time.ParseDuration(str)
        if err != nil {
            return fmt.Errorf("invalid duration format: %s", str)
        }
        (*ds)[i] = duration
    }
    
    return nil
}

// Value 实现driver.Valuer接口
func (ds DurationSlice) Value() (driver.Value, error) {
    if ds == nil {
        return nil, nil
    }
    
    strSlice := make([]string, len(ds))
    for i, duration := range ds {
        strSlice[i] = duration.String()
    }
    
    return json.Marshal(strSlice)
}

// MarshalJSON 实现json.Marshaler接口
func (ds DurationSlice) MarshalJSON() ([]byte, error) {
    strSlice := make([]string, len(ds))
    for i, duration := range ds {
        strSlice[i] = duration.String()
    }
    return json.Marshal(strSlice)
}

// UnmarshalJSON 实现json.Unmarshaler接口
func (ds *DurationSlice) UnmarshalJSON(data []byte) error {
    var strSlice []string
    if err := json.Unmarshal(data, &strSlice); err != nil {
        return err
    }
    
    *ds = make(DurationSlice, len(strSlice))
    for i, str := range strSlice {
        duration, err := time.ParseDuration(str)
        if err != nil {
            return fmt.Errorf("invalid duration format: %s", str)
        }
        (*ds)[i] = duration
    }
    
    return nil
}
```

### 数据库设计详细方案

#### 数据库架构设计
```mermaid
erDiagram
    tasks ||--o{ execution_logs : "has many"
    tasks ||--o{ task_metrics : "has many"
    execution_logs ||--o{ callback_metrics : "generates"
    
    tasks {
        varchar id PK
        varchar asynq_task_id UK
        varchar callback_url
        json payload
        json retry_intervals
        int max_retries
        int current_retry
        enum status
        timestamp execute_at
        int timeout
        varchar description
        timestamp created_at
        timestamp updated_at
    }
    
    execution_logs {
        varchar id PK
        varchar task_id FK
        timestamp execute_time
        int response_code
        text response_body
        text error_message
        bigint duration
        varchar request_headers
        text request_body
        varchar error_type
        timestamp created_at
    }
    
    task_metrics {
        varchar id PK
        varchar task_id FK
        varchar metric_name
        float metric_value
        json labels
        timestamp recorded_at
    }
    
    callback_metrics {
        varchar id PK
        varchar execution_log_id FK
        varchar callback_host
        varchar http_method
        int status_code_group
        float response_time
        boolean is_timeout
        boolean is_retry
        timestamp recorded_at
    }
```

#### 完整表结构定义

##### 1. tasks表 - 任务主表
```sql
CREATE TABLE tasks (
    -- 主键和唯一标识
    id VARCHAR(64) PRIMARY KEY COMMENT '任务唯一标识',
    asynq_task_id VARCHAR(64) UNIQUE COMMENT 'Asynq任务队列ID',
    
    -- 回调配置
    callback_url VARCHAR(1024) NOT NULL COMMENT '回调URL地址',
    http_method ENUM('POST', 'PUT', 'PATCH') DEFAULT 'POST' COMMENT 'HTTP请求方法',
    request_headers JSON COMMENT '自定义请求头',
    payload JSON COMMENT '回调载荷数据',
    
    -- 重试配置
    retry_intervals JSON COMMENT '重试间隔配置数组，如["1m","5m","30m"]',
    max_retries INT DEFAULT 3 COMMENT '最大重试次数',
    current_retry INT DEFAULT 0 COMMENT '当前重试次数',
    
    -- 任务状态和调度
    status ENUM('pending', 'running', 'completed', 'failed', 'cancelled') DEFAULT 'pending' COMMENT '任务状态',
    execute_at TIMESTAMP NULL COMMENT '计划执行时间',
    next_execute_at TIMESTAMP NULL COMMENT '下次执行时间',
    timeout INT DEFAULT 30000 COMMENT '回调超时时间(毫秒)',
    
    -- 业务信息
    description VARCHAR(500) COMMENT '任务描述',
    business_id VARCHAR(128) COMMENT '业务方标识',
    priority TINYINT DEFAULT 5 COMMENT '任务优先级(1-10)',
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    completed_at TIMESTAMP NULL COMMENT '完成时间',
    
    -- 索引定义
    INDEX idx_asynq_task_id (asynq_task_id),
    INDEX idx_status (status),
    INDEX idx_execute_at (execute_at),
    INDEX idx_next_execute_at (next_execute_at),
    INDEX idx_created_at (created_at),
    INDEX idx_business_id (business_id),
    INDEX idx_status_priority (status, priority),
    INDEX idx_callback_host ((JSON_UNQUOTE(JSON_EXTRACT(callback_url, '$')))),
    
    -- 分区键（按创建时间月份分区）
    PARTITION BY RANGE (YEAR(created_at) * 100 + MONTH(created_at)) (
        PARTITION p202401 VALUES LESS THAN (202402),
        PARTITION p202402 VALUES LESS THAN (202403),
        PARTITION p202403 VALUES LESS THAN (202404),
        PARTITION p202404 VALUES LESS THAN (202405),
        PARTITION p202405 VALUES LESS THAN (202406),
        PARTITION p202406 VALUES LESS THAN (202407),
        PARTITION p202407 VALUES LESS THAN (202408),
        PARTITION p202408 VALUES LESS THAN (202409),
        PARTITION p202409 VALUES LESS THAN (202410),
        PARTITION p202410 VALUES LESS THAN (202411),
        PARTITION p202411 VALUES LESS THAN (202412),
        PARTITION p202412 VALUES LESS THAN (202501),
        PARTITION p_future VALUES LESS THAN MAXVALUE
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='回调任务主表';
```

##### 2. execution_logs表 - 执行日志表
```sql
CREATE TABLE execution_logs (
    -- 主键和关联
    id VARCHAR(64) PRIMARY KEY COMMENT '日志唯一标识',
    task_id VARCHAR(64) NOT NULL COMMENT '关联任务ID',
    
    -- 执行信息
    execute_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '执行时间',
    attempt_number INT NOT NULL COMMENT '执行尝试次数',
    
    -- HTTP请求信息
    request_url VARCHAR(1024) COMMENT '实际请求URL',
    request_method VARCHAR(10) COMMENT '请求方法',
    request_headers JSON COMMENT '请求头信息',
    request_body TEXT COMMENT '请求体内容',
    
    -- HTTP响应信息
    response_code INT COMMENT 'HTTP响应状态码',
    response_headers JSON COMMENT '响应头信息',
    response_body TEXT COMMENT '响应体内容',
    
    -- 执行结果
    duration BIGINT COMMENT '执行耗时(毫秒)',
    is_success BOOLEAN DEFAULT FALSE COMMENT '是否执行成功',
    should_retry BOOLEAN DEFAULT FALSE COMMENT '是否需要重试',
    
    -- 错误信息
    error_message TEXT COMMENT '错误信息',
    error_type ENUM('timeout', 'connection_error', 'http_error', 'parse_error', 'unknown') COMMENT '错误类型',
    error_code VARCHAR(50) COMMENT '错误代码',
    
    -- 网络信息
    remote_addr VARCHAR(45) COMMENT '远程服务器地址',
    dns_lookup_time BIGINT COMMENT 'DNS解析耗时(毫秒)',
    tcp_connect_time BIGINT COMMENT 'TCP连接耗时(毫秒)',
    tls_handshake_time BIGINT COMMENT 'TLS握手耗时(毫秒)',
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    -- 索引定义
    INDEX idx_task_id (task_id),
    INDEX idx_execute_time (execute_time),
    INDEX idx_response_code (response_code),
    INDEX idx_is_success (is_success),
    INDEX idx_error_type (error_type),
    INDEX idx_task_attempt (task_id, attempt_number),
    INDEX idx_duration (duration),
    
    -- 外键约束
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE,
    
    -- 分区键（按执行时间月份分区）
    PARTITION BY RANGE (YEAR(execute_time) * 100 + MONTH(execute_time)) (
        PARTITION p202401 VALUES LESS THAN (202402),
        PARTITION p202402 VALUES LESS THAN (202403),
        PARTITION p202403 VALUES LESS THAN (202404),
        PARTITION p202404 VALUES LESS THAN (202405),
        PARTITION p202405 VALUES LESS THAN (202406),
        PARTITION p202406 VALUES LESS THAN (202407),
        PARTITION p202407 VALUES LESS THAN (202408),
        PARTITION p202408 VALUES LESS THAN (202409),
        PARTITION p202409 VALUES LESS THAN (202410),
        PARTITION p202410 VALUES LESS THAN (202411),
        PARTITION p202411 VALUES LESS THAN (202412),
        PARTITION p202412 VALUES LESS THAN (202501),
        PARTITION p_future VALUES LESS THAN MAXVALUE
    )
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务执行日志表';
```

##### 3. task_metrics表 - 任务指标表
```sql
CREATE TABLE task_metrics (
    -- 主键和关联
    id VARCHAR(64) PRIMARY KEY COMMENT '指标记录ID',
    task_id VARCHAR(64) COMMENT '关联任务ID',
    
    -- 指标信息
    metric_name VARCHAR(100) NOT NULL COMMENT '指标名称',
    metric_value DECIMAL(20,6) NOT NULL COMMENT '指标值',
    metric_type ENUM('counter', 'gauge', 'histogram', 'summary') DEFAULT 'gauge' COMMENT '指标类型',
    
    -- 标签信息
    labels JSON COMMENT '指标标签',
    
    -- 聚合信息
    aggregation_window ENUM('1m', '5m', '15m', '1h', '1d') DEFAULT '1m' COMMENT '聚合窗口',
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '记录时间',
    
    -- 索引定义
    INDEX idx_task_id (task_id),
    INDEX idx_metric_name (metric_name),
    INDEX idx_recorded_at (recorded_at),
    INDEX idx_metric_name_time (metric_name, recorded_at),
    INDEX idx_aggregation_window (aggregation_window),
    
    -- 外键约束
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务指标数据表';
```

##### 4. callback_metrics表 - 回调指标表
```sql
CREATE TABLE callback_metrics (
    -- 主键和关联
    id VARCHAR(64) PRIMARY KEY COMMENT '指标记录ID',
    execution_log_id VARCHAR(64) COMMENT '关联执行日志ID',
    
    -- 回调信息
    callback_host VARCHAR(255) NOT NULL COMMENT '回调主机域名',
    callback_path VARCHAR(500) COMMENT '回调路径',
    http_method VARCHAR(10) COMMENT 'HTTP方法',
    
    -- 性能指标
    response_time DECIMAL(10,3) COMMENT '响应时间(毫秒)',
    status_code_group TINYINT COMMENT '状态码分组(2xx=2, 3xx=3, 4xx=4, 5xx=5)',
    
    -- 状态标识
    is_timeout BOOLEAN DEFAULT FALSE COMMENT '是否超时',
    is_retry BOOLEAN DEFAULT FALSE COMMENT '是否重试',
    is_success BOOLEAN DEFAULT FALSE COMMENT '是否成功',
    
    -- 时间信息
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '记录时间',
    
    -- 索引定义
    INDEX idx_execution_log_id (execution_log_id),
    INDEX idx_callback_host (callback_host),
    INDEX idx_recorded_at (recorded_at),
    INDEX idx_host_time (callback_host, recorded_at),
    INDEX idx_status_code_group (status_code_group),
    INDEX idx_response_time (response_time),
    
    -- 外键约束
    FOREIGN KEY (execution_log_id) REFERENCES execution_logs(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='回调性能指标表';
```

#### 核心业务SQL语句

##### 任务管理SQL
```sql
-- 创建任务
INSERT INTO tasks (
    id, callback_url, http_method, request_headers, payload, 
    retry_intervals, max_retries, timeout, description, 
    business_id, priority, execute_at
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- 查询任务详情（包含执行日志）
SELECT 
    t.*,
    COUNT(el.id) as execution_count,
    MAX(el.execute_time) as last_execution_time,
    AVG(el.duration) as avg_duration
FROM tasks t
LEFT JOIN execution_logs el ON t.id = el.task_id
WHERE t.id = ?
GROUP BY t.id;

-- 分页查询任务列表
SELECT 
    t.*,
    COUNT(el.id) as execution_count,
    MAX(el.execute_time) as last_execution_time
FROM tasks t
LEFT JOIN execution_logs el ON t.id = el.task_id
WHERE 
    (? IS NULL OR t.status = ?)
    AND (? IS NULL OR t.business_id = ?)
    AND (? IS NULL OR t.created_at >= ?)
    AND (? IS NULL OR t.created_at <= ?)
GROUP BY t.id
ORDER BY t.created_at DESC
LIMIT ? OFFSET ?;

-- 更新任务状态
UPDATE tasks 
SET 
    status = ?,
    current_retry = ?,
    next_execute_at = ?,
    updated_at = CURRENT_TIMESTAMP,
    completed_at = CASE WHEN ? IN ('completed', 'failed', 'cancelled') THEN CURRENT_TIMESTAMP ELSE completed_at END
WHERE id = ?;

-- 获取待执行任务
SELECT * FROM tasks 
WHERE status = 'pending' 
    AND (execute_at IS NULL OR execute_at <= CURRENT_TIMESTAMP)
ORDER BY priority DESC, created_at ASC
LIMIT ?;

-- 取消任务
UPDATE tasks 
SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP 
WHERE id = ? AND status IN ('pending', 'running');
```

##### 执行日志SQL
```sql
-- 记录执行日志
INSERT INTO execution_logs (
    id, task_id, execute_time, attempt_number,
    request_url, request_method, request_headers, request_body,
    response_code, response_headers, response_body,
    duration, is_success, should_retry,
    error_message, error_type, error_code,
    remote_addr, dns_lookup_time, tcp_connect_time, tls_handshake_time
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- 查询任务执行历史
SELECT * FROM execution_logs 
WHERE task_id = ? 
ORDER BY execute_time DESC 
LIMIT ? OFFSET ?;

-- 统计执行结果
SELECT 
    COUNT(*) as total_executions,
    SUM(CASE WHEN is_success = 1 THEN 1 ELSE 0 END) as success_count,
    SUM(CASE WHEN is_success = 0 THEN 1 ELSE 0 END) as failure_count,
    AVG(duration) as avg_duration,
    MIN(duration) as min_duration,
    MAX(duration) as max_duration
FROM execution_logs 
WHERE task_id = ?;

-- 按时间范围统计执行情况
SELECT 
    DATE(execute_time) as execution_date,
    COUNT(*) as total_executions,
    SUM(CASE WHEN is_success = 1 THEN 1 ELSE 0 END) as success_count,
    AVG(duration) as avg_duration
FROM execution_logs 
WHERE execute_time BETWEEN ? AND ?
GROUP BY DATE(execute_time)
ORDER BY execution_date;
```

##### 指标统计SQL
```sql
-- 任务状态统计
SELECT 
    status,
    COUNT(*) as count,
    COUNT(*) * 100.0 / (SELECT COUNT(*) FROM tasks) as percentage
FROM tasks 
GROUP BY status;

-- 回调域名性能统计
SELECT 
    cm.callback_host,
    COUNT(*) as total_requests,
    SUM(CASE WHEN cm.is_success = 1 THEN 1 ELSE 0 END) as success_count,
    AVG(cm.response_time) as avg_response_time,
    PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY cm.response_time) as p50_response_time,
    PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY cm.response_time) as p95_response_time,
    PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY cm.response_time) as p99_response_time
FROM callback_metrics cm
WHERE cm.recorded_at >= DATE_SUB(NOW(), INTERVAL 1 HOUR)
GROUP BY cm.callback_host
ORDER BY total_requests DESC;

-- 错误类型统计
SELECT 
    el.error_type,
    COUNT(*) as error_count,
    COUNT(*) * 100.0 / (SELECT COUNT(*) FROM execution_logs WHERE is_success = 0) as error_percentage
FROM execution_logs el
WHERE el.is_success = 0 
    AND el.execute_time >= DATE_SUB(NOW(), INTERVAL 24 HOUR)
GROUP BY el.error_type
ORDER BY error_count DESC;

-- 任务执行趋势（按小时）
SELECT 
    DATE_FORMAT(el.execute_time, '%Y-%m-%d %H:00:00') as hour_bucket,
    COUNT(*) as total_executions,
    SUM(CASE WHEN el.is_success = 1 THEN 1 ELSE 0 END) as success_count,
    AVG(el.duration) as avg_duration
FROM execution_logs el
WHERE el.execute_time >= DATE_SUB(NOW(), INTERVAL 24 HOUR)
GROUP BY DATE_FORMAT(el.execute_time, '%Y-%m-%d %H:00:00')
ORDER BY hour_bucket;
```

##### 数据清理SQL
```sql
-- 清理过期执行日志
DELETE FROM execution_logs 
WHERE execute_time < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?;

-- 清理已完成的过期任务
DELETE FROM tasks 
WHERE status IN ('completed', 'cancelled') 
    AND completed_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?;

-- 清理过期指标数据
DELETE FROM task_metrics 
WHERE recorded_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?;

DELETE FROM callback_metrics 
WHERE recorded_at < DATE_SUB(NOW(), INTERVAL ? DAY)
LIMIT ?;

-- 分区管理SQL
-- 添加新分区
ALTER TABLE tasks ADD PARTITION (
    PARTITION p202501 VALUES LESS THAN (202502)
);

-- 删除旧分区
ALTER TABLE tasks DROP PARTITION p202401;
```

#### 数据库优化配置
```sql
-- MySQL配置优化
SET GLOBAL innodb_buffer_pool_size = 2147483648;  -- 2GB
SET GLOBAL innodb_log_file_size = 268435456;      -- 256MB
SET GLOBAL innodb_flush_log_at_trx_commit = 2;
SET GLOBAL sync_binlog = 0;
SET GLOBAL innodb_flush_method = O_DIRECT;

-- 查询缓存配置
SET GLOBAL query_cache_type = ON;
SET GLOBAL query_cache_size = 268435456;  -- 256MB

-- 连接池配置
SET GLOBAL max_connections = 1000;
SET GLOBAL max_connect_errors = 100000;
SET GLOBAL connect_timeout = 10;
SET GLOBAL wait_timeout = 28800;
SET GLOBAL interactive_timeout = 28800;
```

## 错误处理

### 错误分类
1. **业务错误** - 参数验证失败、任务不存在等
2. **系统错误** - 数据库连接失败、网络超时等
3. **回调错误** - 目标服务不可达、响应格式错误等

### 错误响应格式
```go
type ErrorResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}
```

### 重试策略
1. **指数退避** - 网络临时故障
2. **固定间隔** - 用户配置的重试间隔
3. **立即停止** - 业务明确响应不需要重试

### 回调响应处理规则
```go
// 成功响应 - 停止重试
if response.StatusCode == 200 {
    return StopRetry
}

// 明确停止重试的响应
if response.StatusCode == 204 || 
   (response.StatusCode == 200 && response.Body contains "stop_retry": true) {
    return StopRetry
}

// 需要重试的响应
if response.StatusCode >= 500 || response.StatusCode == 408 {
    return ContinueRetry
}

// 客户端错误 - 停止重试
if response.StatusCode >= 400 && response.StatusCode < 500 {
    return StopRetry
}
```

## 测试策略

### 测试架构设计

#### 测试分层策略
```mermaid
graph TB
    E2E[端到端测试] --> Integration[集成测试]
    Integration --> Unit[单元测试]
    
    subgraph "端到端测试"
        E2E_API[API完整流程测试]
        E2E_Business[业务场景测试]
        E2E_Performance[性能压力测试]
    end
    
    subgraph "集成测试"
        INT_DB[数据库集成测试]
        INT_Redis[Redis集成测试]
        INT_HTTP[HTTP回调集成测试]
        INT_Asynq[Asynq队列集成测试]
    end
    
    subgraph "单元测试"
        UNIT_Service[业务服务测试]
        UNIT_Repository[数据访问测试]
        UNIT_Executor[回调执行器测试]
        UNIT_Metrics[指标收集测试]
    end
```

### 详细测试用例设计

#### 1. 任务创建和管理测试套件
```go
// TestTaskCreationSuite 任务创建测试套件
type TestTaskCreationSuite struct {
    suite.Suite
    server     *httptest.Server
    client     *http.Client
    db         *sql.DB
    redis      *redis.Client
    taskRepo   repository.TaskRepository
    taskSvc    service.TaskService
}

// 测试用例覆盖矩阵
var taskCreationTestCases = []struct {
    name           string
    request        CreateTaskRequest
    expectedStatus int
    expectedError  string
    requirement    string
}{
    {
        name: "有效任务创建",
        request: CreateTaskRequest{
            CallbackUrl:    "https://example.com/callback",
            Payload:        `{"data": "test"}`,
            RetryIntervals: []string{"1m", "5m", "30m"},
            Timeout:        "30s",
        },
        expectedStatus: 201,
        requirement:    "需求1.1, 1.4",
    },
    {
        name: "无效回调URL",
        request: CreateTaskRequest{
            CallbackUrl: "invalid-url",
            Payload:     `{"data": "test"}`,
        },
        expectedStatus: 400,
        expectedError:  "invalid callback URL format",
        requirement:    "需求1.2, 1.5",
    },
    // ... 更多测试用例
}
```

#### 2. 重试机制测试套件
```go
// TestRetryMechanismSuite 重试机制测试套件
type TestRetryMechanismSuite struct {
    suite.Suite
    mockServer    *httptest.Server
    taskExecutor  executor.CallbackExecutor
    asynqClient   *asynq.Client
    asynqServer   *asynq.Server
}

// 重试场景测试矩阵
var retryTestScenarios = []struct {
    name              string
    retryIntervals    []time.Duration
    mockResponses     []MockResponse
    expectedRetries   int
    expectedFinalStatus TaskStatus
    requirement       string
}{
    {
        name:           "成功重试序列",
        retryIntervals: []time.Duration{1*time.Second, 2*time.Second, 5*time.Second},
        mockResponses:  []MockResponse{{Status: 500}, {Status: 500}, {Status: 200}},
        expectedRetries: 2,
        expectedFinalStatus: TaskStatusCompleted,
        requirement:    "需求2.1, 2.2, 4.1",
    },
    // ... 更多重试场景
}
```

#### 3. HTTP回调执行测试套件
```go
// TestCallbackExecutionSuite HTTP回调执行测试套件
type TestCallbackExecutionSuite struct {
    suite.Suite
    executor       executor.CallbackExecutor
    mockServer     *httptest.Server
    metricsCollector metrics.Collector
}

// 回调执行测试场景
var callbackExecutionTests = []struct {
    name            string
    callbackURL     string
    payload         json.RawMessage
    timeout         time.Duration
    mockResponse    MockHTTPResponse
    expectedResult  ExecutionResult
    expectedMetrics map[string]float64
    requirement     string
}{
    {
        name:        "成功回调执行",
        callbackURL: "/success",
        payload:     json.RawMessage(`{"test": "data"}`),
        timeout:     30 * time.Second,
        mockResponse: MockHTTPResponse{
            StatusCode: 200,
            Body:       `{"status": "success"}`,
            Delay:      100 * time.Millisecond,
        },
        expectedResult: ExecutionResult{
            Success:      true,
            ResponseCode: 200,
            Duration:     100 * time.Millisecond,
        },
        expectedMetrics: map[string]float64{
            "callback_requests_total":     1,
            "callback_success_total":      1,
            "callback_duration_seconds":   0.1,
        },
        requirement: "需求3.1, 3.2, 3.5",
    },
    // ... 更多回调测试场景
}
```

#### 4. 性能和并发测试套件
```go
// TestPerformanceSuite 性能测试套件
type TestPerformanceSuite struct {
    suite.Suite
    loadTester    *LoadTester
    metricsServer *MetricsServer
}

// 性能测试场景
var performanceTestScenarios = []struct {
    name              string
    concurrentUsers   int
    requestsPerSecond int
    duration          time.Duration
    expectedTPS       float64
    expectedLatencyP95 time.Duration
    requirement       string
}{
    {
        name:              "高并发任务创建",
        concurrentUsers:   100,
        requestsPerSecond: 1000,
        duration:          60 * time.Second,
        expectedTPS:       950, // 允许5%的性能损失
        expectedLatencyP95: 100 * time.Millisecond,
        requirement:       "需求7.2",
    },
    // ... 更多性能测试场景
}
```

### 测试数据管理

#### 测试数据工厂
```go
// TestDataFactory 测试数据工厂
type TestDataFactory struct {
    faker *gofakeit.Faker
}

func (f *TestDataFactory) CreateValidTask() *Task {
    return &Task{
        ID:             f.faker.UUID(),
        CallbackURL:    f.faker.URL(),
        Payload:        json.RawMessage(`{"test": "data"}`),
        RetryIntervals: []time.Duration{1*time.Minute, 5*time.Minute},
        Status:         TaskStatusPending,
        CreatedAt:      time.Now(),
    }
}

func (f *TestDataFactory) CreateTaskWithStatus(status TaskStatus) *Task {
    task := f.CreateValidTask()
    task.Status = status
    return task
}
```

#### 测试环境隔离
```go
// TestEnvironment 测试环境管理
type TestEnvironment struct {
    DB          *sql.DB
    Redis       *redis.Client
    TestServer  *httptest.Server
    MockServer  *httptest.Server
    Cleanup     []func()
}

func SetupTestEnvironment() *TestEnvironment {
    // 创建测试数据库
    db := setupTestDB()
    
    // 创建测试Redis
    redis := setupTestRedis()
    
    // 创建Mock HTTP服务器
    mockServer := setupMockServer()
    
    return &TestEnvironment{
        DB:         db,
        Redis:      redis,
        MockServer: mockServer,
        Cleanup:    []func(){db.Close, redis.Close, mockServer.Close},
    }
}
```

### 测试覆盖率要求

#### 覆盖率目标
- **单元测试覆盖率**: ≥ 90%
- **集成测试覆盖率**: ≥ 80%
- **API测试覆盖率**: 100%（所有接口）
- **业务场景覆盖率**: 100%（所有需求验收标准）

#### 覆盖率监控
```go
// 测试覆盖率配置
var coverageConfig = CoverageConfig{
    Packages: []string{
        "./internal/service/...",
        "./internal/repository/...",
        "./internal/executor/...",
        "./internal/metrics/...",
    },
    MinCoverage: 90.0,
    ExcludeFiles: []string{
        "*_test.go",
        "*/mock_*.go",
        "*/testdata/*",
    },
}
```

## 监控和告警

### 监控指标详细设计

#### 指标架构设计
```mermaid
graph TB
    App[应用程序] --> Collector[指标收集器]
    Collector --> Aggregator[指标聚合器]
    Aggregator --> Storage[时序数据库]
    Storage --> Prometheus[Prometheus]
    Prometheus --> Grafana[Grafana仪表板]
    
    subgraph "指标收集层"
        BusinessMetrics[业务指标]
        SystemMetrics[系统指标]
        CustomMetrics[自定义指标]
    end
    
    subgraph "指标处理层"
        RealTimeAgg[实时聚合]
        BatchAgg[批量聚合]
        MetricsCache[指标缓存]
    end
```

#### 业务指标详细定义
```go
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
    RecordCallbackRetries(retryCount int, url string)
    
    // 系统资源指标
    RecordCPUUsage(usage float64)
    RecordMemoryUsage(usage float64)
    RecordGoroutineCount(count int64)
    RecordDBConnections(active, idle int64)
    SetRedisConnectionStatus(connected bool)
}

// 具体指标实现
type PrometheusMetricsCollector struct {
    // 任务指标
    taskTotalCounter     *prometheus.CounterVec
    taskSuccessCounter   *prometheus.CounterVec
    taskFailedCounter    *prometheus.CounterVec
    taskDurationHist     *prometheus.HistogramVec
    activeTasksGauge     prometheus.Gauge
    pendingTasksGauge    prometheus.Gauge
    
    // 回调指标
    callbackTotalCounter    *prometheus.CounterVec
    callbackSuccessCounter  *prometheus.CounterVec
    callbackTimeoutCounter  *prometheus.CounterVec
    callbackDurationHist    *prometheus.HistogramVec
    callbackRetriesHist     *prometheus.HistogramVec
    
    // 系统指标
    cpuUsageGauge          prometheus.Gauge
    memoryUsageGauge       prometheus.Gauge
    goroutineCountGauge    prometheus.Gauge
    dbConnectionsGauge     *prometheus.GaugeVec
    redisConnectionGauge   prometheus.Gauge
}

// 指标标签定义
var (
    TaskLabels = []string{
        "task_type",     // 任务类型
        "status",        // 任务状态
        "retry_count",   // 重试次数
        "callback_host", // 回调主机
    }
    
    CallbackLabels = []string{
        "url_host",      // 回调主机
        "method",        // HTTP方法
        "status_code",   // 响应状态码
        "error_type",    // 错误类型
    }
    
    SystemLabels = []string{
        "instance",      // 实例标识
        "version",       // 版本号
        "environment",   // 环境标识
    }
)
```

#### 指标聚合和计算逻辑
```go
// MetricsAggregator 指标聚合器
type MetricsAggregator struct {
    collector    MetricsCollector
    calculator   *MetricsCalculator
    cache        *MetricsCache
    updateInterval time.Duration
}

// MetricsCalculator 指标计算器
type MetricsCalculator struct {
    taskRepo     repository.TaskRepository
    logRepo      repository.ExecutionLogRepository
    windowSize   time.Duration
}

// 计算业务指标
func (c *MetricsCalculator) CalculateBusinessMetrics(ctx context.Context) (*BusinessMetrics, error) {
    now := time.Now()
    windowStart := now.Add(-c.windowSize)
    
    // 计算任务统计
    taskStats, err := c.taskRepo.GetTaskStatsByTimeRange(ctx, windowStart, now)
    if err != nil {
        return nil, err
    }
    
    // 计算成功率和失败率
    totalTasks := taskStats.Completed + taskStats.Failed
    var successRate, failureRate float64
    if totalTasks > 0 {
        successRate = float64(taskStats.Completed) / float64(totalTasks)
        failureRate = float64(taskStats.Failed) / float64(totalTasks)
    }
    
    // 计算平均执行时间
    avgDuration, err := c.logRepo.GetAverageExecutionDuration(ctx, windowStart, now)
    if err != nil {
        return nil, err
    }
    
    return &BusinessMetrics{
        TotalTasks:     taskStats.Total,
        PendingTasks:   taskStats.Pending,
        RunningTasks:   taskStats.Running,
        CompletedTasks: taskStats.Completed,
        FailedTasks:    taskStats.Failed,
        CancelledTasks: taskStats.Cancelled,
        SuccessRate:    successRate,
        FailureRate:    failureRate,
        AvgDuration:    avgDuration,
        Timestamp:      now,
    }, nil
}

// 计算回调性能指标
func (c *MetricsCalculator) CalculateCallbackMetrics(ctx context.Context) (*CallbackMetrics, error) {
    now := time.Now()
    windowStart := now.Add(-c.windowSize)
    
    // 获取回调统计数据
    callbackStats, err := c.logRepo.GetCallbackStatsByTimeRange(ctx, windowStart, now)
    if err != nil {
        return nil, err
    }
    
    // 计算响应时间分位数
    durations, err := c.logRepo.GetCallbackDurations(ctx, windowStart, now)
    if err != nil {
        return nil, err
    }
    
    percentiles := calculatePercentiles(durations, []float64{0.5, 0.95, 0.99})
    
    return &CallbackMetrics{
        TotalRequests:    callbackStats.Total,
        SuccessRequests:  callbackStats.Success,
        TimeoutRequests:  callbackStats.Timeout,
        ErrorRequests:    callbackStats.Error,
        AvgDuration:      callbackStats.AvgDuration,
        P50Duration:      percentiles[0.5],
        P95Duration:      percentiles[0.95],
        P99Duration:      percentiles[0.99],
        Timestamp:        now,
    }, nil
}
```

#### 实时指标更新机制
```go
// RealTimeMetricsUpdater 实时指标更新器
type RealTimeMetricsUpdater struct {
    collector    MetricsCollector
    eventBus     *EventBus
    updateQueue  chan MetricEvent
    batchSize    int
    flushInterval time.Duration
}

// MetricEvent 指标事件
type MetricEvent struct {
    Type      MetricEventType
    Labels    map[string]string
    Value     float64
    Timestamp time.Time
}

// 启动实时更新
func (u *RealTimeMetricsUpdater) Start(ctx context.Context) error {
    // 订阅业务事件
    u.eventBus.Subscribe("task.created", u.handleTaskCreated)
    u.eventBus.Subscribe("task.completed", u.handleTaskCompleted)
    u.eventBus.Subscribe("task.failed", u.handleTaskFailed)
    u.eventBus.Subscribe("callback.executed", u.handleCallbackExecuted)
    
    // 启动批量处理协程
    go u.processBatch(ctx)
    
    return nil
}

// 处理任务完成事件
func (u *RealTimeMetricsUpdater) handleTaskCompleted(event *TaskCompletedEvent) {
    labels := map[string]string{
        "task_type":     event.TaskType,
        "status":        "completed",
        "callback_host": extractHost(event.CallbackURL),
    }
    
    u.updateQueue <- MetricEvent{
        Type:      MetricEventTaskSuccess,
        Labels:    labels,
        Value:     1,
        Timestamp: event.Timestamp,
    }
    
    u.updateQueue <- MetricEvent{
        Type:      MetricEventTaskDuration,
        Labels:    labels,
        Value:     float64(event.Duration.Milliseconds()),
        Timestamp: event.Timestamp,
    }
}
```

#### 指标存储和查询优化
```go
// MetricsStorage 指标存储接口
type MetricsStorage interface {
    Store(ctx context.Context, metrics []MetricPoint) error
    Query(ctx context.Context, query MetricQuery) ([]MetricPoint, error)
    Aggregate(ctx context.Context, query AggregateQuery) (*AggregateResult, error)
}

// TimeSeriesStorage 时序数据存储实现
type TimeSeriesStorage struct {
    db          *sql.DB
    cache       *redis.Client
    compression bool
    retention   time.Duration
}

// 批量存储指标数据
func (s *TimeSeriesStorage) Store(ctx context.Context, metrics []MetricPoint) error {
    // 使用事务批量插入
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    stmt, err := tx.PrepareContext(ctx, `
        INSERT INTO metrics (name, labels, value, timestamp) 
        VALUES (?, ?, ?, ?) 
        ON DUPLICATE KEY UPDATE value = VALUES(value)
    `)
    if err != nil {
        return err
    }
    defer stmt.Close()
    
    for _, metric := range metrics {
        labelsJSON, _ := json.Marshal(metric.Labels)
        _, err = stmt.ExecContext(ctx, 
            metric.Name, 
            string(labelsJSON), 
            metric.Value, 
            metric.Timestamp,
        )
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}

// 查询指标数据
func (s *TimeSeriesStorage) Query(ctx context.Context, query MetricQuery) ([]MetricPoint, error) {
    // 先尝试从缓存获取
    cacheKey := generateCacheKey(query)
    if cached, err := s.cache.Get(ctx, cacheKey).Result(); err == nil {
        var points []MetricPoint
        if json.Unmarshal([]byte(cached), &points) == nil {
            return points, nil
        }
    }
    
    // 从数据库查询
    points, err := s.queryFromDB(ctx, query)
    if err != nil {
        return nil, err
    }
    
    // 缓存结果
    if data, err := json.Marshal(points); err == nil {
        s.cache.SetEX(ctx, cacheKey, string(data), 5*time.Minute)
    }
    
    return points, nil
}
```

### 告警接口设计

#### 告警接口定义
```go
type AlertManager interface {
    SendAlert(ctx context.Context, alert *Alert) error
    RegisterHandler(alertType AlertType, handler AlertHandler) error
}

type Alert struct {
    Type        AlertType         `json:"type"`
    Level       AlertLevel        `json:"level"`
    Title       string           `json:"title"`
    Message     string           `json:"message"`
    Timestamp   time.Time        `json:"timestamp"`
    Labels      map[string]string `json:"labels"`
}

type AlertType string
const (
    AlertTypeTaskFailure    AlertType = "task_failure"
    AlertTypeHighTimeout    AlertType = "high_timeout"
    AlertTypeSystemResource AlertType = "system_resource"
    AlertTypeDBConnection   AlertType = "db_connection"
)

type AlertLevel string
const (
    AlertLevelInfo     AlertLevel = "info"
    AlertLevelWarning  AlertLevel = "warning"
    AlertLevelCritical AlertLevel = "critical"
)
```

#### 可扩展告警实现
```go
// 邮件告警实现示例
type EmailAlertHandler struct {
    SMTPConfig *SMTPConfig
}

func (h *EmailAlertHandler) Handle(ctx context.Context, alert *Alert) error {
    // 发送邮件逻辑
}

// 钉钉告警实现示例
type DingTalkAlertHandler struct {
    WebhookURL string
    Secret     string
}

func (h *DingTalkAlertHandler) Handle(ctx context.Context, alert *Alert) error {
    // 发送钉钉消息逻辑
}
```

### 配置管理

#### go-zero配置文件结构
```yaml
Name: callback-task-system
Host: 0.0.0.0
Port: 8080

# 数据库配置
DataSource: "user:password@tcp(localhost:3306)/callback_tasks?charset=utf8mb4&parseTime=true"

# Redis配置
Redis:
  Host: localhost:6379
  Type: node
  Pass: ""

# Asynq任务队列配置
Asynq:
  Redis:
    Addr: "localhost:6379"
    Password: ""
    DB: 0
  Server:
    Concurrency: 10
    Queues:
      callback: 6    # 回调任务队列，高优先级
      default: 3     # 默认队列
      low: 1         # 低优先级队列
    StrictPriority: false
    ShutdownTimeout: "30s"
  Client:
    PoolSize: 10

# HTTP客户端配置
HTTPClient:
  Timeout: "30s"
  MaxIdleConns: 100
  MaxIdleConnsPerHost: 10

# 监控配置
Metrics:
  Enabled: true
  Path: "/metrics"

# 告警配置
Alert:
  Enabled: true
  Handlers:
    - Type: "email"
      Config:
        SMTPHost: "smtp.example.com"
        SMTPPort: 587
        Username: "alert@example.com"
        Password: "password"
    - Type: "dingtalk"
      Config:
        WebhookURL: "https://oapi.dingtalk.com/robot/send?access_token=xxx"
        Secret: "xxx"

# 数据清理配置
DataCleanup:
  Enabled: true
  Schedule: "0 2 * * *"  # 每天凌晨2点执行
  RetentionPolicies:
    ExecutionLogs: "30d"    # 执行日志保留30天
    CompletedTasks: "90d"   # 已完成任务保留90天
    FailedTasks: "180d"     # 失败任务保留180天
    CancelledTasks: "30d"   # 已取消任务保留30天
  BatchSize: 1000           # 批量删除大小
```

## 部署和运维

### 容器化部署
- Docker镜像构建
- Kubernetes部署配置
- 服务发现和负载均衡

### 数据备份和恢复
- MySQL定期备份策略
- Redis数据持久化配置
- 任务数据恢复机制

### 性能优化
- 数据库索引优化
- Redis缓存策略
- 连接池配置优化
- 批量处理优化#### 数据访问层
详细实现

##### Repository接口定义
```go
package repository

import (
    "context"
    "time"
    "callback-task-system/internal/model"
)

// TaskRepository 任务仓储接口
type TaskRepository interface {
    // 基础CRUD操作
    Create(ctx context.Context, task *model.Task) error
    GetByID(ctx context.Context, id string) (*model.Task, error)
    Update(ctx context.Context, task *model.Task) error
    Delete(ctx context.Context, id string) error
    
    // 业务查询方法
    ListByStatus(ctx context.Context, status model.TaskStatus, limit, offset int) ([]*model.Task, error)
    ListPendingTasks(ctx context.Context, limit int) ([]*model.Task, error)
    ListExpiredTasks(ctx context.Context, maxAge time.Duration, limit int) ([]*model.Task, error)
    
    // 分页查询
    ListWithFilter(ctx context.Context, filter *TaskFilter) (*TaskListResult, error)
    CountByStatus(ctx context.Context, status model.TaskStatus) (int64, error)
    
    // 状态更新
    UpdateStatus(ctx context.Context, id string, status model.TaskStatus) error
    UpdateRetryInfo(ctx context.Context, id string, currentRetry int, nextExecuteAt *time.Time) error
    BatchUpdateStatus(ctx context.Context, ids []string, status model.TaskStatus) error
    
    // 统计查询
    GetTaskStats(ctx context.Context) (*TaskStats, error)
    GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*TaskStats, error)
    GetTaskStatsByBusinessID(ctx context.Context, businessID string) (*TaskStats, error)
    
    // 清理操作
    DeleteCompletedTasks(ctx context.Context, olderThan time.Time, limit int) (int64, error)
    DeleteCancelledTasks(ctx context.Context, olderThan time.Time, limit int) (int64, error)
}

// ExecutionLogRepository 执行日志仓储接口
type ExecutionLogRepository interface {
    // 基础CRUD操作
    Create(ctx context.Context, log *model.ExecutionLog) error
    GetByID(ctx context.Context, id string) (*model.ExecutionLog, error)
    GetByTaskID(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error)
    
    // 统计查询
    GetExecutionStats(ctx context.Context, taskID string) (*ExecutionStats, error)
    GetAverageExecutionDuration(ctx context.Context, start, end time.Time) (float64, error)
    GetCallbackStatsByTimeRange(ctx context.Context, start, end time.Time) (*CallbackStats, error)
    GetCallbackDurations(ctx context.Context, start, end time.Time) ([]float64, error)
    
    // 错误分析
    GetErrorStatsByType(ctx context.Context, start, end time.Time) (map[model.ErrorType]int64, error)
    GetFailedExecutionsByHost(ctx context.Context, start, end time.Time) (map[string]int64, error)
    
    // 清理操作
    DeleteOldLogs(ctx context.Context, olderThan time.Time, limit int) (int64, error)
}

// MetricsRepository 指标仓储接口
type MetricsRepository interface {
    // 任务指标
    CreateTaskMetric(ctx context.Context, metric *model.TaskMetric) error
    GetTaskMetrics(ctx context.Context, taskID string, metricName string, start, end time.Time) ([]*model.TaskMetric, error)
    
    // 回调指标
    CreateCallbackMetric(ctx context.Context, metric *model.CallbackMetric) error
    GetCallbackMetrics(ctx context.Context, host string, start, end time.Time) ([]*model.CallbackMetric, error)
    
    // 聚合查询
    GetAggregatedMetrics(ctx context.Context, query *MetricsQuery) (*AggregatedMetrics, error)
    
    // 清理操作
    DeleteOldMetrics(ctx context.Context, olderThan time.Time, limit int) (int64, error)
}
```

##### 数据传输对象
```go
// TaskFilter 任务过滤条件
type TaskFilter struct {
    Status      *model.TaskStatus `json:"status"`
    BusinessID  *string           `json:"business_id"`
    StartTime   *time.Time        `json:"start_time"`
    EndTime     *time.Time        `json:"end_time"`
    Page        int               `json:"page"`
    Size        int               `json:"size"`
    OrderBy     string            `json:"order_by"`
    OrderDir    string            `json:"order_dir"`
}

// TaskListResult 任务列表结果
type TaskListResult struct {
    Tasks      []*model.Task `json:"tasks"`
    Total      int64         `json:"total"`
    Page       int           `json:"page"`
    Size       int           `json:"size"`
    TotalPages int           `json:"total_pages"`
}

// TaskStats 任务统计
type TaskStats struct {
    Total      int64 `json:"total"`
    Pending    int64 `json:"pending"`
    Running    int64 `json:"running"`
    Completed  int64 `json:"completed"`
    Failed     int64 `json:"failed"`
    Cancelled  int64 `json:"cancelled"`
}

// ExecutionStats 执行统计
type ExecutionStats struct {
    TotalExecutions int64   `json:"total_executions"`
    SuccessCount    int64   `json:"success_count"`
    FailureCount    int64   `json:"failure_count"`
    AvgDuration     float64 `json:"avg_duration"`
    MinDuration     int64   `json:"min_duration"`
    MaxDuration     int64   `json:"max_duration"`
}

// CallbackStats 回调统计
type CallbackStats struct {
    Total       int64   `json:"total"`
    Success     int64   `json:"success"`
    Timeout     int64   `json:"timeout"`
    Error       int64   `json:"error"`
    AvgDuration float64 `json:"avg_duration"`
}

// MetricsQuery 指标查询条件
type MetricsQuery struct {
    MetricName  string                     `json:"metric_name"`
    Labels      map[string]string          `json:"labels"`
    StartTime   time.Time                  `json:"start_time"`
    EndTime     time.Time                  `json:"end_time"`
    Aggregation model.AggregationWindow    `json:"aggregation"`
}

// AggregatedMetrics 聚合指标结果
type AggregatedMetrics struct {
    MetricName string                    `json:"metric_name"`
    DataPoints []MetricDataPoint         `json:"data_points"`
}

// MetricDataPoint 指标数据点
type MetricDataPoint struct {
    Timestamp time.Time `json:"timestamp"`
    Value     float64   `json:"value"`
    Labels    JSONMap   `json:"labels"`
}
```

##### MySQL实现
```go
package repository

import (
    "context"
    "database/sql"
    "fmt"
    "strings"
    "time"
    
    "gorm.io/gorm"
    "callback-task-system/internal/model"
)

// MySQLTaskRepository MySQL任务仓储实现
type MySQLTaskRepository struct {
    db *gorm.DB
}

// NewMySQLTaskRepository 创建MySQL任务仓储
func NewMySQLTaskRepository(db *gorm.DB) TaskRepository {
    return &MySQLTaskRepository{db: db}
}

// Create 创建任务
func (r *MySQLTaskRepository) Create(ctx context.Context, task *model.Task) error {
    return r.db.WithContext(ctx).Create(task).Error
}

// GetByID 根据ID获取任务
func (r *MySQLTaskRepository) GetByID(ctx context.Context, id string) (*model.Task, error) {
    var task model.Task
    err := r.db.WithContext(ctx).
        Preload("ExecutionLogs", func(db *gorm.DB) *gorm.DB {
            return db.Order("execute_time DESC").Limit(10)
        }).
        First(&task, "id = ?", id).Error
    
    if err != nil {
        if err == gorm.ErrRecordNotFound {
            return nil, ErrTaskNotFound
        }
        return nil, err
    }
    
    // 获取统计信息
    r.loadTaskStats(ctx, &task)
    
    return &task, nil
}

// Update 更新任务
func (r *MySQLTaskRepository) Update(ctx context.Context, task *model.Task) error {
    return r.db.WithContext(ctx).Save(task).Error
}

// Delete 删除任务
func (r *MySQLTaskRepository) Delete(ctx context.Context, id string) error {
    return r.db.WithContext(ctx).Delete(&model.Task{}, "id = ?", id).Error
}

// ListByStatus 按状态查询任务列表
func (r *MySQLTaskRepository) ListByStatus(ctx context.Context, status model.TaskStatus, limit, offset int) ([]*model.Task, error) {
    var tasks []*model.Task
    err := r.db.WithContext(ctx).
        Where("status = ?", status).
        Order("created_at DESC").
        Limit(limit).
        Offset(offset).
        Find(&tasks).Error
    
    return tasks, err
}

// ListPendingTasks 获取待执行任务
func (r *MySQLTaskRepository) ListPendingTasks(ctx context.Context, limit int) ([]*model.Task, error) {
    var tasks []*model.Task
    err := r.db.WithContext(ctx).
        Where("status = ? AND (execute_at IS NULL OR execute_at <= ?)", 
              model.TaskStatusPending, time.Now()).
        Order("priority DESC, created_at ASC").
        Limit(limit).
        Find(&tasks).Error
    
    return tasks, err
}

// ListWithFilter 带过滤条件的分页查询
func (r *MySQLTaskRepository) ListWithFilter(ctx context.Context, filter *TaskFilter) (*TaskListResult, error) {
    query := r.db.WithContext(ctx).Model(&model.Task{})
    
    // 应用过滤条件
    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }
    if filter.BusinessID != nil {
        query = query.Where("business_id = ?", *filter.BusinessID)
    }
    if filter.StartTime != nil {
        query = query.Where("created_at >= ?", *filter.StartTime)
    }
    if filter.EndTime != nil {
        query = query.Where("created_at <= ?", *filter.EndTime)
    }
    
    // 计算总数
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }
    
    // 应用排序和分页
    orderBy := "created_at"
    orderDir := "DESC"
    if filter.OrderBy != "" {
        orderBy = filter.OrderBy
    }
    if filter.OrderDir != "" {
        orderDir = filter.OrderDir
    }
    
    offset := (filter.Page - 1) * filter.Size
    var tasks []*model.Task
    err := query.
        Order(fmt.Sprintf("%s %s", orderBy, orderDir)).
        Limit(filter.Size).
        Offset(offset).
        Find(&tasks).Error
    
    if err != nil {
        return nil, err
    }
    
    // 加载统计信息
    for _, task := range tasks {
        r.loadTaskStats(ctx, task)
    }
    
    totalPages := int((total + int64(filter.Size) - 1) / int64(filter.Size))
    
    return &TaskListResult{
        Tasks:      tasks,
        Total:      total,
        Page:       filter.Page,
        Size:       filter.Size,
        TotalPages: totalPages,
    }, nil
}

// UpdateStatus 更新任务状态
func (r *MySQLTaskRepository) UpdateStatus(ctx context.Context, id string, status model.TaskStatus) error {
    updates := map[string]interface{}{
        "status":     status,
        "updated_at": time.Now(),
    }
    
    // 如果是完成状态，设置完成时间
    if status == model.TaskStatusCompleted || status == model.TaskStatusFailed || status == model.TaskStatusCancelled {
        updates["completed_at"] = time.Now()
    }
    
    return r.db.WithContext(ctx).
        Model(&model.Task{}).
        Where("id = ?", id).
        Updates(updates).Error
}

// UpdateRetryInfo 更新重试信息
func (r *MySQLTaskRepository) UpdateRetryInfo(ctx context.Context, id string, currentRetry int, nextExecuteAt *time.Time) error {
    updates := map[string]interface{}{
        "current_retry":    currentRetry,
        "next_execute_at":  nextExecuteAt,
        "updated_at":       time.Now(),
    }
    
    return r.db.WithContext(ctx).
        Model(&model.Task{}).
        Where("id = ?", id).
        Updates(updates).Error
}

// GetTaskStats 获取任务统计
func (r *MySQLTaskRepository) GetTaskStats(ctx context.Context) (*TaskStats, error) {
    var stats TaskStats
    
    err := r.db.WithContext(ctx).
        Model(&model.Task{}).
        Select(`
            COUNT(*) as total,
            SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
            SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END) as running,
            SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed,
            SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
            SUM(CASE WHEN status = 'cancelled' THEN 1 ELSE 0 END) as cancelled
        `).
        Scan(&stats).Error
    
    return &stats, err
}

// GetTaskStatsByTimeRange 按时间范围获取任务统计
func (r *MySQLTaskRepository) GetTaskStatsByTimeRange(ctx context.Context, start, end time.Time) (*TaskStats, error) {
    var stats TaskStats
    
    err := r.db.WithContext(ctx).
        Model(&model.Task{}).
        Where("created_at BETWEEN ? AND ?", start, end).
        Select(`
            COUNT(*) as total,
            SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
            SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END) as running,
            SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed,
            SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed,
            SUM(CASE WHEN status = 'cancelled' THEN 1 ELSE 0 END) as cancelled
        `).
        Scan(&stats).Error
    
    return &stats, err
}

// DeleteCompletedTasks 删除已完成的过期任务
func (r *MySQLTaskRepository) DeleteCompletedTasks(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
    result := r.db.WithContext(ctx).
        Where("status = 'completed' AND completed_at < ?", olderThan).
        Limit(limit).
        Delete(&model.Task{})
    
    return result.RowsAffected, result.Error
}

// loadTaskStats 加载任务统计信息
func (r *MySQLTaskRepository) loadTaskStats(ctx context.Context, task *model.Task) {
    var stats struct {
        ExecutionCount  int64     `json:"execution_count"`
        LastExecuteTime time.Time `json:"last_execute_time"`
        AvgDuration     float64   `json:"avg_duration"`
    }
    
    r.db.WithContext(ctx).
        Model(&model.ExecutionLog{}).
        Where("task_id = ?", task.ID).
        Select(`
            COUNT(*) as execution_count,
            MAX(execute_time) as last_execute_time,
            AVG(duration) as avg_duration
        `).
        Scan(&stats)
    
    task.ExecutionCount = stats.ExecutionCount
    if !stats.LastExecuteTime.IsZero() {
        task.LastExecuteTime = &stats.LastExecuteTime
    }
    task.AvgDuration = stats.AvgDuration
}
```

##### 执行日志仓储实现
```go
// MySQLExecutionLogRepository MySQL执行日志仓储实现
type MySQLExecutionLogRepository struct {
    db *gorm.DB
}

// NewMySQLExecutionLogRepository 创建MySQL执行日志仓储
func NewMySQLExecutionLogRepository(db *gorm.DB) ExecutionLogRepository {
    return &MySQLExecutionLogRepository{db: db}
}

// Create 创建执行日志
func (r *MySQLExecutionLogRepository) Create(ctx context.Context, log *model.ExecutionLog) error {
    return r.db.WithContext(ctx).Create(log).Error
}

// GetByTaskID 根据任务ID获取执行日志
func (r *MySQLExecutionLogRepository) GetByTaskID(ctx context.Context, taskID string, limit, offset int) ([]*model.ExecutionLog, error) {
    var logs []*model.ExecutionLog
    err := r.db.WithContext(ctx).
        Where("task_id = ?", taskID).
        Order("execute_time DESC").
        Limit(limit).
        Offset(offset).
        Find(&logs).Error
    
    return logs, err
}

// GetExecutionStats 获取执行统计
func (r *MySQLExecutionLogRepository) GetExecutionStats(ctx context.Context, taskID string) (*ExecutionStats, error) {
    var stats ExecutionStats
    
    err := r.db.WithContext(ctx).
        Model(&model.ExecutionLog{}).
        Where("task_id = ?", taskID).
        Select(`
            COUNT(*) as total_executions,
            SUM(CASE WHEN is_success = 1 THEN 1 ELSE 0 END) as success_count,
            SUM(CASE WHEN is_success = 0 THEN 1 ELSE 0 END) as failure_count,
            AVG(duration) as avg_duration,
            MIN(duration) as min_duration,
            MAX(duration) as max_duration
        `).
        Scan(&stats).Error
    
    return &stats, err
}

// GetCallbackStatsByTimeRange 按时间范围获取回调统计
func (r *MySQLExecutionLogRepository) GetCallbackStatsByTimeRange(ctx context.Context, start, end time.Time) (*CallbackStats, error) {
    var stats CallbackStats
    
    err := r.db.WithContext(ctx).
        Model(&model.ExecutionLog{}).
        Where("execute_time BETWEEN ? AND ?", start, end).
        Select(`
            COUNT(*) as total,
            SUM(CASE WHEN is_success = 1 THEN 1 ELSE 0 END) as success,
            SUM(CASE WHEN error_type = 'timeout' THEN 1 ELSE 0 END) as timeout,
            SUM(CASE WHEN is_success = 0 THEN 1 ELSE 0 END) as error,
            AVG(duration) as avg_duration
        `).
        Scan(&stats).Error
    
    return &stats, err
}

// DeleteOldLogs 删除旧日志
func (r *MySQLExecutionLogRepository) DeleteOldLogs(ctx context.Context, olderThan time.Time, limit int) (int64, error) {
    result := r.db.WithContext(ctx).
        Where("execute_time < ?", olderThan).
        Limit(limit).
        Delete(&model.ExecutionLog{})
    
    return result.RowsAffected, result.Error
}
```

##### 数据库连接和配置
```go
package database

import (
    "fmt"
    "time"
    
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "callback-task-system/internal/model"
)

// Config 数据库配置
type Config struct {
    Host            string        `yaml:"host"`
    Port            int           `yaml:"port"`
    Username        string        `yaml:"username"`
    Password        string        `yaml:"password"`
    Database        string        `yaml:"database"`
    Charset         string        `yaml:"charset"`
    MaxOpenConns    int           `yaml:"max_open_conns"`
    MaxIdleConns    int           `yaml:"max_idle_conns"`
    ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
    LogLevel        string        `yaml:"log_level"`
}

// NewMySQLConnection 创建MySQL连接
func NewMySQLConnection(config *Config) (*gorm.DB, error) {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
        config.Username,
        config.Password,
        config.Host,
        config.Port,
        config.Database,
        config.Charset,
    )
    
    // 配置GORM
    gormConfig := &gorm.Config{
        Logger: getLogLevel(config.LogLevel),
        NamingStrategy: schema.NamingStrategy{
            SingularTable: true, // 使用单数表名
        },
    }
    
    db, err := gorm.Open(mysql.Open(dsn), gormConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }
    
    // 获取底层sql.DB
    sqlDB, err := db.DB()
    if err != nil {
        return nil, fmt.Errorf("failed to get sql.DB: %w", err)
    }
    
    // 配置连接池
    sqlDB.SetMaxOpenConns(config.MaxOpenConns)
    sqlDB.SetMaxIdleConns(config.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(config.ConnMaxLifetime)
    
    return db, nil
}

// AutoMigrate 自动迁移数据库表
func AutoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &model.Task{},
        &model.ExecutionLog{},
        &model.TaskMetric{},
        &model.CallbackMetric{},
    )
}

// getLogLevel 获取日志级别
func getLogLevel(level string) logger.Interface {
    switch level {
    case "silent":
        return logger.Default.LogMode(logger.Silent)
    case "error":
        return logger.Default.LogMode(logger.Error)
    case "warn":
        return logger.Default.LogMode(logger.Warn)
    case "info":
        return logger.Default.LogMode(logger.Info)
    default:
        return logger.Default.LogMode(logger.Info)
    }
}
```