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

### 任务模型 (Task)
```go
type Task struct {
    ID             string            `json:"id" db:"id"`
    AsynqTaskID    string            `json:"asynq_task_id" db:"asynq_task_id"`
    CallbackURL    string            `json:"callback_url" db:"callback_url"`
    Payload        json.RawMessage   `json:"payload" db:"payload"`
    RetryIntervals []time.Duration   `json:"retry_intervals" db:"retry_intervals"`
    MaxRetries     int               `json:"max_retries" db:"max_retries"`
    CurrentRetry   int               `json:"current_retry" db:"current_retry"`
    Status         TaskStatus        `json:"status" db:"status"`
    ExecuteAt      *time.Time        `json:"execute_at" db:"execute_at"`
    Timeout        time.Duration     `json:"timeout" db:"timeout"`
    CreatedAt      time.Time         `json:"created_at" db:"created_at"`
    UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
    ExecutionLogs  []*ExecutionLog   `json:"execution_logs"`
}

type TaskStatus string

const (
    TaskStatusPending   TaskStatus = "pending"
    TaskStatusRunning   TaskStatus = "running"
    TaskStatusCompleted TaskStatus = "completed"
    TaskStatusFailed    TaskStatus = "failed"
    TaskStatusCancelled TaskStatus = "cancelled"
)
```

### 执行日志模型 (ExecutionLog)
```go
type ExecutionLog struct {
    ID           string    `json:"id" db:"id"`
    TaskID       string    `json:"task_id" db:"task_id"`
    ExecuteTime  time.Time `json:"execute_time" db:"execute_time"`
    ResponseCode int       `json:"response_code" db:"response_code"`
    ResponseBody string    `json:"response_body" db:"response_body"`
    ErrorMessage string    `json:"error_message" db:"error_message"`
    Duration     int64     `json:"duration" db:"duration"` // 毫秒
}
```

### 数据库设计

#### tasks表
```sql
CREATE TABLE tasks (
    id VARCHAR(64) PRIMARY KEY,
    asynq_task_id VARCHAR(64) UNIQUE,  -- Asynq任务ID
    callback_url VARCHAR(512) NOT NULL,
    payload JSON,
    retry_intervals JSON,
    max_retries INT DEFAULT 3,
    current_retry INT DEFAULT 0,
    status ENUM('pending', 'running', 'completed', 'failed', 'cancelled') DEFAULT 'pending',
    execute_at TIMESTAMP NULL,         -- 计划执行时间
    timeout INT DEFAULT 30000,         -- 毫秒
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_asynq_task_id (asynq_task_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);
```

#### execution_logs表
```sql
CREATE TABLE execution_logs (
    id VARCHAR(64) PRIMARY KEY,
    task_id VARCHAR(64) NOT NULL,
    execute_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    response_code INT,
    response_body TEXT,
    error_message TEXT,
    duration BIGINT, -- 毫秒
    INDEX idx_task_id (task_id),
    INDEX idx_execute_time (execute_time),
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);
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

### 单元测试
- 所有业务逻辑组件的单元测试
- 数据访问层的Mock测试
- 回调执行器的Mock HTTP测试

### 集成测试
- API端到端测试
- 数据库集成测试
- Redis缓存集成测试

### 性能测试
- 高并发任务创建测试
- 大量任务调度性能测试
- 回调执行并发测试

### 测试工具
- go-zero自带的测试工具
- testify测试框架
- httptest模拟HTTP服务
- sqlmock模拟数据库

## 监控和告警

### 监控指标

#### 业务指标
```go
// 任务相关指标
task_total_counter          // 任务总数
task_success_counter        // 成功任务数
task_failed_counter         // 失败任务数
task_cancelled_counter      // 取消任务数
task_execution_duration     // 任务执行耗时

// 回调相关指标
callback_request_total      // 回调请求总数
callback_success_total      // 回调成功总数
callback_timeout_total      // 回调超时总数
callback_duration_histogram // 回调响应时间分布
```

#### 系统指标
```go
// 系统资源指标
system_cpu_usage           // CPU使用率
system_memory_usage        // 内存使用率
system_goroutine_count     // Goroutine数量

// 数据库指标
db_connection_active       // 活跃连接数
db_connection_idle         // 空闲连接数
db_query_duration         // 查询耗时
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
- 批量处理优化