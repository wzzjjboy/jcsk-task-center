# 邮件服务系统设计文档

## 概述

本系统基于 go-zero 微服务框架设计，采用生产者-消费者模式实现高可用的邮件发送服务。系统通过 RESTful API 接收邮件任务，使用消息队列进行异步处理，支持多平台发件账号管理、智能错误处理和全面的监控告警。

### 核心设计原则

- **高可用性**：通过外部延时任务服务实现异步处理，服务异常时不影响任务接收
- **可扩展性**：微服务架构，所有服务均使用 go-zero API RESTful 协议
- **智能化**：自适应账号管理和可配置规则引擎
- **可观测性**：全链路监控和详细的任务跟踪

### 工作流程

1. **任务提交阶段**：
   - 业务系统调用邮件 API 服务提交邮件任务
   - 邮件 API 服务保存任务到数据库
   - 调用外部延时任务服务，传入回调地址
   - 立即返回任务 ID 给业务系统

2. **任务执行阶段**：
   - 外部延时任务服务在指定时间回调邮件消费服务
   - 邮件消费服务接收回调，开始执行邮件发送
   - 调用账号管理服务获取可用发送账号
   - 执行 SMTP 发送，处理发送结果
   - 根据发送结果调用规则引擎进行智能处理

3. **状态管理阶段**：
   - 更新任务状态和发送历史
   - 更新账号统计信息
   - 触发监控指标和告警检查

## 架构设计

### 整体架构

```mermaid
graph TB
    Client[业务系统] --> Gateway[API Gateway]
    Gateway --> EmailAPI[邮件服务 API]
    EmailAPI --> DelayTaskService[外部延时任务服务]
    EmailAPI --> DB[(数据库)]
    
    DelayTaskService --> Consumer[邮件消费服务 API]
    Consumer --> SMTP[SMTP 发送器]
    Consumer --> DB
    Consumer --> RuleEngine[规则引擎 API]
    Consumer --> AccountManager[账号管理 API]
    
    Monitor[监控服务 API] --> DB
    Monitor --> Prometheus[Prometheus]
    Alert[告警服务] --> Monitor
    
    subgraph "邮件服务集群"
        EmailAPI
        Consumer
        AccountManager
        RuleEngine
        Monitor
    end
    
    subgraph "外部服务"
        DelayTaskService
        Gateway
    end
```

### 服务拆分

#### 1. 邮件 API 服务 (email-api)
- **职责**：接收邮件发送请求，调用外部延时任务服务，提供查询接口
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8080

#### 2. 邮件消费服务 (email-consumer)
- **职责**：接收延时任务回调，执行邮件发送，状态管理
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8081

#### 3. 账号管理服务 (account-manager)
- **职责**：发件账号的增删改查，状态管理，负载均衡
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8082

#### 4. 规则引擎服务 (rule-engine)
- **职责**：错误处理规则管理，规则匹配和执行
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8083

#### 5. 数据清理服务 (data-cleanup)
- **职责**：数据生命周期管理，定时清理，数据导出
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8084

#### 6. 监控告警服务 (monitor-alert)
- **职责**：指标收集，告警检测，通知发送
- **技术栈**：go-zero API 服务 (RESTful)
- **端口**：8085

## 组件和接口设计

### 1. 邮件 API 服务接口

#### 邮件发送接口
```go
// POST /api/v1/email/send
type SendEmailRequest struct {
    To          []string               `json:"to" validate:"required"`
    Cc          []string               `json:"cc,omitempty"`
    Bcc         []string               `json:"bcc,omitempty"`
    Subject     string                 `json:"subject" validate:"required"`
    Content     string                 `json:"content" validate:"required"`
    ContentType string                 `json:"content_type"` // html/text
    Template    *TemplateConfig        `json:"template,omitempty"`
    Attachments []AttachmentConfig     `json:"attachments,omitempty"`
    Priority    int                    `json:"priority"` // 1-5
    DelayTime   *time.Time            `json:"delay_time,omitempty"`
    Platform    string                 `json:"platform,omitempty"` // 指定平台
}

type SendEmailResponse struct {
    TaskId    string `json:"task_id"`
    Status    string `json:"status"`
    Message   string `json:"message"`
}

// 调用外部延时任务服务的请求
type DelayTaskRequest struct {
    TaskId      string                 `json:"task_id"`
    DelayTime   time.Duration         `json:"delay_time"` // 延时时间
    CallbackUrl string                 `json:"callback_url"` // 回调地址
    Data        map[string]interface{} `json:"data"` // 任务数据
}
```

#### 任务查询接口
```go
// GET /api/v1/email/task/{task_id}
type TaskDetailResponse struct {
    TaskId       string                 `json:"task_id"`
    Status       string                 `json:"status"`
    CreateTime   time.Time             `json:"create_time"`
    SendTime     *time.Time            `json:"send_time,omitempty"`
    Account      string                 `json:"account"`
    Platform     string                 `json:"platform"`
    RetryCount   int                    `json:"retry_count"`
    ErrorMessage string                 `json:"error_message,omitempty"`
    History      []TaskStatusHistory    `json:"history"`
}
```

### 2. 邮件消费服务接口

#### 延时任务回调接口
```go
// POST /api/v1/email/callback
type CallbackRequest struct {
    TaskId string                 `json:"task_id" validate:"required"`
    Data   map[string]interface{} `json:"data"`
}

type CallbackResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
}
```

#### 邮件发送状态查询接口
```go
// GET /api/v1/email/status/{task_id}
type EmailStatusResponse struct {
    TaskId       string    `json:"task_id"`
    Status       string    `json:"status"` // sending/sent/failed
    SendTime     time.Time `json:"send_time"`
    DeliveryTime time.Time `json:"delivery_time,omitempty"`
    ErrorCode    string    `json:"error_code,omitempty"`
    ErrorMessage string    `json:"error_message,omitempty"`
}
```

### 3. 账号管理服务接口

#### 账号管理接口
```go
// POST /api/v1/account
type CreateAccountRequest struct {
    Name        string            `json:"name" validate:"required"`
    Platform    string            `json:"platform" validate:"required"`
    Host        string            `json:"host" validate:"required"`
    Port        int               `json:"port" validate:"required"`
    Username    string            `json:"username" validate:"required"`
    Password    string            `json:"password" validate:"required"`
    EnableSSL   bool              `json:"enable_ssl"`
    Weight      int               `json:"weight"` // 权重 1-100
    MaxPerHour  int               `json:"max_per_hour"` // 每小时最大发送数
    Config      map[string]string `json:"config,omitempty"`
}

// GET /api/v1/account/list
type AccountListResponse struct {
    Accounts []AccountInfo `json:"accounts"`
    Total    int64         `json:"total"`
}

type AccountInfo struct {
    Id           string            `json:"id"`
    Name         string            `json:"name"`
    Platform     string            `json:"platform"`
    Status       string            `json:"status"` // active/disabled/suspended
    Weight       int               `json:"weight"`
    Stats        AccountStats      `json:"stats"`
    LastUsed     *time.Time        `json:"last_used"`
    SuspendUntil *time.Time        `json:"suspend_until,omitempty"`
}
```

### 4. 规则引擎服务接口

#### 规则管理接口
```go
// POST /api/v1/rule
type CreateRuleRequest struct {
    Name        string            `json:"name" validate:"required"`
    Platform    string            `json:"platform"` // 适用平台
    Priority    int               `json:"priority"` // 优先级
    Conditions  []RuleCondition   `json:"conditions" validate:"required"`
    Actions     []RuleAction      `json:"actions" validate:"required"`
    Enabled     bool              `json:"enabled"`
}

type RuleCondition struct {
    Field    string `json:"field"`    // error_code/error_message/platform
    Operator string `json:"operator"` // equals/contains/regex
    Value    string `json:"value"`
}

type RuleAction struct {
    Type   string                 `json:"type"` // suspend_account/ban_domain/alert
    Params map[string]interface{} `json:"params"`
}
```

### 5. 数据清理服务接口

#### 数据清理配置接口
```go
// POST /api/v1/cleanup/config
type CleanupConfigRequest struct {
    TableName     string `json:"table_name" validate:"required"`
    RetentionDays int    `json:"retention_days" validate:"required,min=1"`
    Enabled       bool   `json:"enabled"`
}

// GET /api/v1/cleanup/config
type CleanupConfigResponse struct {
    Configs []CleanupConfig `json:"configs"`
}

type CleanupConfig struct {
    Id            string     `json:"id"`
    TableName     string     `json:"table_name"`
    RetentionDays int        `json:"retention_days"`
    Enabled       bool       `json:"enabled"`
    LastCleanupAt *time.Time `json:"last_cleanup_at"`
}
```

#### 数据导出接口
```go
// POST /api/v1/cleanup/export
type DataExportRequest struct {
    TableName string     `json:"table_name" validate:"required"`
    StartDate time.Time  `json:"start_date" validate:"required"`
    EndDate   time.Time  `json:"end_date" validate:"required"`
    Format    string     `json:"format"` // csv/json
}

type DataExportResponse struct {
    ExportId   string `json:"export_id"`
    Status     string `json:"status"`
    DownloadUrl string `json:"download_url,omitempty"`
}
```

#### 手动清理接口
```go
// POST /api/v1/cleanup/execute
type ManualCleanupRequest struct {
    TableName string `json:"table_name" validate:"required"`
    DryRun    bool   `json:"dry_run"` // 是否只是预览，不实际删除
}

type ManualCleanupResponse struct {
    TaskId          string `json:"task_id"`
    EstimatedCount  int64  `json:"estimated_count"`
    Status          string `json:"status"`
}
```

### 数据清理驱动机制

#### 1. 定时驱动 (主要方式)
- **调度器**：使用 cron 表达式配置定时任务 (默认每日凌晨 2:00 执行)
- **执行逻辑**：
  1. 读取所有启用的清理配置
  2. 计算需要清理的数据范围 (当前时间 - 保留天数)
  3. 分批执行清理操作，避免长时间锁表
  4. 记录清理结果到清理日志表

#### 2. 手动驱动 (辅助方式)
- **API 触发**：管理员可通过 API 手动触发清理
- **支持预览**：dry_run 模式可预览将要删除的数据量
- **即时执行**：不等待定时任务，立即执行清理

#### 3. 清理策略
```go
type CleanupScheduler struct {
    CronExpression string        // 默认: "0 2 * * *" (每日凌晨2点)
    BatchSize      int           // 批量删除大小，默认: 1000
    MaxDuration    time.Duration // 单次清理最大执行时间，默认: 30分钟
}
```

## 数据模型设计

### 1. 邮件任务表 (email_tasks)
```sql
CREATE TABLE email_tasks (
    id VARCHAR(64) PRIMARY KEY,
    to_addresses JSON NOT NULL,
    cc_addresses JSON,
    bcc_addresses JSON,
    subject VARCHAR(500) NOT NULL,
    content TEXT NOT NULL,
    content_type VARCHAR(10) DEFAULT 'html',
    template_config JSON,
    attachments JSON,
    priority INT DEFAULT 3,
    status VARCHAR(20) DEFAULT 'pending',
    account_id VARCHAR(64),
    platform VARCHAR(50),
    retry_count INT DEFAULT 0,
    max_retry INT DEFAULT 3,
    error_message TEXT,
    delay_time TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    sent_at TIMESTAMP NULL,
    
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_account_id (account_id),
    INDEX idx_platform (platform)
);
```

### 2. 发件账号表 (email_accounts)
```sql
CREATE TABLE email_accounts (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    platform VARCHAR(50) NOT NULL,
    host VARCHAR(200) NOT NULL,
    port INT NOT NULL,
    username VARCHAR(200) NOT NULL,
    password VARCHAR(500) NOT NULL,
    enable_ssl BOOLEAN DEFAULT TRUE,
    weight INT DEFAULT 50,
    max_per_hour INT DEFAULT 100,
    status VARCHAR(20) DEFAULT 'active',
    suspend_until TIMESTAMP NULL,
    suspend_count INT DEFAULT 0,
    config JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_platform_status (platform, status),
    INDEX idx_status (status)
);
```

### 3. 账号统计表 (account_stats)
```sql
CREATE TABLE account_stats (
    account_id VARCHAR(64) PRIMARY KEY,
    total_sent INT DEFAULT 0,
    total_success INT DEFAULT 0,
    total_failed INT DEFAULT 0,
    last_sent_at TIMESTAMP NULL,
    hourly_sent INT DEFAULT 0,
    hourly_reset_at TIMESTAMP NULL,
    success_rate DECIMAL(5,2) DEFAULT 0.00,
    
    FOREIGN KEY (account_id) REFERENCES email_accounts(id)
);
```

### 4. 错误处理规则表 (error_rules)
```sql
CREATE TABLE error_rules (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    platform VARCHAR(50),
    priority INT DEFAULT 100,
    conditions JSON NOT NULL,
    actions JSON NOT NULL,
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_platform_priority (platform, priority),
    INDEX idx_enabled (enabled)
);
```

### 5. 域名黑名单表 (domain_blacklist)
```sql
CREATE TABLE domain_blacklist (
    domain VARCHAR(200) PRIMARY KEY,
    reason VARCHAR(500),
    rule_id VARCHAR(64),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_created_at (created_at)
);
```

### 6. 数据清理配置表 (data_cleanup_config)
```sql
CREATE TABLE data_cleanup_config (
    id VARCHAR(64) PRIMARY KEY,
    table_name VARCHAR(100) NOT NULL,
    retention_days INT NOT NULL,
    enabled BOOLEAN DEFAULT TRUE,
    last_cleanup_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY uk_table_name (table_name)
);
```

### 7. 数据清理日志表 (data_cleanup_logs)
```sql
CREATE TABLE data_cleanup_logs (
    id VARCHAR(64) PRIMARY KEY,
    table_name VARCHAR(100) NOT NULL,
    cleanup_date DATE NOT NULL,
    records_deleted INT DEFAULT 0,
    execution_time_ms INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'success',
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_table_cleanup_date (table_name, cleanup_date),
    INDEX idx_created_at (created_at)
);
```

## 错误处理策略

### 1. 错误分类和处理

#### 临时错误 (可重试)
- **网络超时**：重试 3 次，间隔递增
- **服务器繁忙**：重试 3 次，间隔递增
- **认证临时失败**：重试 2 次

#### 频率限制错误
- **发送频率超限**：临时禁用账号，指数退避恢复
- **每日限额达到**：禁用账号至次日

#### 永久错误 (不可重试)
- **认证失败**：暂停账号，需人工检查
- **垃圾邮件判定**：永久禁用账号，发送告警
- **收件人不存在**：标记失败，不重试

### 2. 指数退避策略

```go
type BackoffStrategy struct {
    InitialDelay time.Duration // 初始延迟：1小时
    MaxDelay     time.Duration // 最大延迟：24小时
    Multiplier   float64       // 倍数：2.0
    MaxRetries   int           // 最大重试次数：5
}

func (b *BackoffStrategy) CalculateDelay(retryCount int) time.Duration {
    if retryCount >= b.MaxRetries {
        return b.MaxDelay
    }
    
    delay := time.Duration(float64(b.InitialDelay) * math.Pow(b.Multiplier, float64(retryCount)))
    if delay > b.MaxDelay {
        return b.MaxDelay
    }
    return delay
}
```

## 测试策略

### 1. 单元测试
- **覆盖率要求**：≥ 80%
- **测试框架**：Go 标准库 testing + testify
- **Mock 工具**：gomock

### 2. 集成测试
- **数据库测试**：使用 testcontainers 启动测试数据库
- **消息队列测试**：使用内存队列或测试容器
- **SMTP 测试**：使用 Mock SMTP 服务器

### 3. 端到端测试
- **API 测试**：使用 httptest 测试 HTTP 接口
- **流程测试**：测试完整的邮件发送流程
- **错误场景测试**：模拟各种错误情况

### 4. 性能测试
- **压力测试**：使用 wrk 或 hey 进行压力测试
- **并发测试**：测试高并发场景下的系统表现
- **资源监控**：监控 CPU、内存、数据库连接等资源使用

## 监控指标详细实现

### 1. 核心指标定义

#### 1.1 邮件发送指标
```go
// 邮件发送总数 (Counter)
email_send_total{platform="gmail", account_id="acc_001", status="success|failed"}

// 邮件发送耗时分布 (Histogram)
email_send_duration_seconds{platform="gmail", account_id="acc_001"}

// 当前待发送任务数 (Gauge)
email_queue_pending_total{priority="1|2|3|4|5"}

// 邮件发送成功率 (Gauge, 计算得出)
email_send_success_rate{platform="gmail", account_id="acc_001", time_window="1m|5m|1h|1d"}
```

#### 1.2 账号管理指标
```go
// 账号总数 (Gauge)
email_accounts_total{platform="gmail", status="active|disabled|suspended"}

// 账号可用率 (Gauge)
email_accounts_availability_rate{platform="gmail"}

// 账号使用频率 (Counter)
email_account_usage_total{account_id="acc_001", platform="gmail"}

// 账号每小时发送限制使用率 (Gauge)
email_account_hourly_limit_usage_rate{account_id="acc_001"}
```

#### 1.3 API 性能指标
```go
// API 请求总数 (Counter)
http_requests_total{method="POST", endpoint="/api/v1/email/send", status="200|400|500"}

// API 响应时间分布 (Histogram)
http_request_duration_seconds{method="POST", endpoint="/api/v1/email/send"}

// API 当前并发请求数 (Gauge)
http_requests_in_flight{endpoint="/api/v1/email/send"}

// API 吞吐量 (Counter, 通过 rate() 函数计算)
http_requests_per_second{endpoint="/api/v1/email/send"}
```

#### 1.4 系统资源指标
```go
// CPU 使用率 (Gauge)
system_cpu_usage_percent{service="email-api"}

// 内存使用量 (Gauge)
system_memory_usage_bytes{service="email-api", type="heap|stack|total"}

// 磁盘使用率 (Gauge)
system_disk_usage_percent{service="email-api", mount_point="/"}

// 网络 I/O (Counter)
system_network_bytes_total{service="email-api", direction="in|out"}

// 数据库连接池状态 (Gauge)
database_connections{service="email-api", state="active|idle|waiting"}
```

#### 1.5 错误和告警指标
```go
// 错误类型分布 (Counter)
email_errors_total{error_type="smtp_timeout|auth_failed|spam_detected", platform="gmail"}

// 规则引擎执行次数 (Counter)
rule_engine_executions_total{rule_id="rule_001", action="suspend|ban|alert"}

// 告警触发次数 (Counter)
alerts_triggered_total{alert_type="success_rate_low|accounts_low|response_time_high", severity="warning|critical"}

// 告警恢复次数 (Counter)
alerts_resolved_total{alert_type="success_rate_low|accounts_low|response_time_high"}
```

### 2. 指标计算算法

#### 2.1 滑动窗口成功率计算
```go
type SlidingWindowCounter struct {
    windows    map[time.Duration]*WindowData
    mutex      sync.RWMutex
}

type WindowData struct {
    buckets    []BucketData
    bucketSize time.Duration
    windowSize time.Duration
    currentIdx int
}

type BucketData struct {
    timestamp    time.Time
    successCount int64
    totalCount   int64
}

func (swc *SlidingWindowCounter) CalculateSuccessRate(window time.Duration) float64 {
    swc.mutex.RLock()
    defer swc.mutex.RUnlock()
    
    windowData, exists := swc.windows[window]
    if !exists {
        return 0.0
    }
    
    now := time.Now()
    var totalSuccess, totalCount int64
    
    for _, bucket := range windowData.buckets {
        if now.Sub(bucket.timestamp) <= window {
            totalSuccess += bucket.successCount
            totalCount += bucket.totalCount
        }
    }
    
    if totalCount == 0 {
        return 0.0
    }
    
    return float64(totalSuccess) / float64(totalCount) * 100
}
```

#### 2.2 分位数响应时间计算
```go
type QuantileCalculator struct {
    samples []float64
    mutex   sync.RWMutex
    maxSize int
}

func (qc *QuantileCalculator) AddSample(value float64) {
    qc.mutex.Lock()
    defer qc.mutex.Unlock()
    
    qc.samples = append(qc.samples, value)
    
    // 保持样本数量在限制内
    if len(qc.samples) > qc.maxSize {
        // 移除最旧的样本
        qc.samples = qc.samples[1:]
    }
}

func (qc *QuantileCalculator) GetQuantile(q float64) float64 {
    qc.mutex.RLock()
    defer qc.mutex.RUnlock()
    
    if len(qc.samples) == 0 {
        return 0
    }
    
    // 复制并排序样本
    sorted := make([]float64, len(qc.samples))
    copy(sorted, qc.samples)
    sort.Float64s(sorted)
    
    // 计算分位数位置
    pos := q * float64(len(sorted)-1)
    lower := int(pos)
    upper := lower + 1
    
    if upper >= len(sorted) {
        return sorted[len(sorted)-1]
    }
    
    // 线性插值
    weight := pos - float64(lower)
    return sorted[lower]*(1-weight) + sorted[upper]*weight
}
```

#### 2.3 指数移动平均计算
```go
type ExponentialMovingAverage struct {
    alpha float64  // 平滑因子 (0 < alpha < 1)
    value float64  // 当前 EMA 值
    initialized bool
    mutex sync.RWMutex
}

func NewEMA(alpha float64) *ExponentialMovingAverage {
    return &ExponentialMovingAverage{
        alpha: alpha,
    }
}

func (ema *ExponentialMovingAverage) Update(newValue float64) {
    ema.mutex.Lock()
    defer ema.mutex.Unlock()
    
    if !ema.initialized {
        ema.value = newValue
        ema.initialized = true
        return
    }
    
    // EMA = α * 新值 + (1 - α) * 旧EMA值
    ema.value = ema.alpha*newValue + (1-ema.alpha)*ema.value
}

func (ema *ExponentialMovingAverage) Value() float64 {
    ema.mutex.RLock()
    defer ema.mutex.RUnlock()
    return ema.value
}
```

### 3. 指标收集器实现

#### 3.1 邮件发送指标收集器
```go
type EmailMetricsCollector struct {
    // Prometheus 指标定义
    sendTotal        *prometheus.CounterVec
    sendDuration     *prometheus.HistogramVec
    queuePending     *prometheus.GaugeVec
    successRate      *prometheus.GaugeVec
    
    // 内部计算器
    successRateCalc  map[string]*SlidingWindowCounter
    durationCalc     map[string]*QuantileCalculator
    
    mutex sync.RWMutex
}

func NewEmailMetricsCollector() *EmailMetricsCollector {
    return &EmailMetricsCollector{
        sendTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "email_send_total",
                Help: "Total number of email send attempts",
            },
            []string{"platform", "account_id", "status"},
        ),
        sendDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name: "email_send_duration_seconds",
                Help: "Email send duration in seconds",
                Buckets: []float64{0.1, 0.5, 1.0, 2.0, 5.0, 10.0, 30.0},
            },
            []string{"platform", "account_id"},
        ),
        queuePending: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "email_queue_pending_total",
                Help: "Number of pending email tasks in queue",
            },
            []string{"priority"},
        ),
        successRate: prometheus.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "email_send_success_rate",
                Help: "Email send success rate percentage",
            },
            []string{"platform", "account_id", "time_window"},
        ),
        successRateCalc: make(map[string]*SlidingWindowCounter),
        durationCalc:    make(map[string]*QuantileCalculator),
    }
}

func (emc *EmailMetricsCollector) RecordSendAttempt(platform, accountID, status string, duration time.Duration) {
    // 更新 Prometheus 指标
    emc.sendTotal.WithLabelValues(platform, accountID, status).Inc()
    emc.sendDuration.WithLabelValues(platform, accountID).Observe(duration.Seconds())
    
    // 更新内部计算器
    key := fmt.Sprintf("%s:%s", platform, accountID)
    
    emc.mutex.Lock()
    if _, exists := emc.successRateCalc[key]; !exists {
        emc.successRateCalc[key] = NewSlidingWindowCounter()
    }
    if _, exists := emc.durationCalc[key]; !exists {
        emc.durationCalc[key] = &QuantileCalculator{maxSize: 1000}
    }
    emc.mutex.Unlock()
    
    // 记录成功率数据
    isSuccess := status == "success"
    emc.successRateCalc[key].RecordAttempt(isSuccess)
    
    // 记录响应时间数据
    emc.durationCalc[key].AddSample(duration.Seconds())
}

func (emc *EmailMetricsCollector) UpdateSuccessRateMetrics() {
    emc.mutex.RLock()
    defer emc.mutex.RUnlock()
    
    for key, calculator := range emc.successRateCalc {
        parts := strings.Split(key, ":")
        if len(parts) != 2 {
            continue
        }
        platform, accountID := parts[0], parts[1]
        
        // 更新不同时间窗口的成功率
        windows := []time.Duration{
            1 * time.Minute,
            5 * time.Minute,
            1 * time.Hour,
            24 * time.Hour,
        }
        
        for _, window := range windows {
            rate := calculator.CalculateSuccessRate(window)
            windowLabel := formatDuration(window)
            emc.successRate.WithLabelValues(platform, accountID, windowLabel).Set(rate)
        }
    }
}
```

#### 3.2 系统资源指标收集器
```go
type SystemMetricsCollector struct {
    cpuUsage     *prometheus.GaugeVec
    memoryUsage  *prometheus.GaugeVec
    diskUsage    *prometheus.GaugeVec
    networkIO    *prometheus.CounterVec
    dbConnections *prometheus.GaugeVec
    
    // 系统信息获取器
    cpuCollector    CPUCollector
    memoryCollector MemoryCollector
    diskCollector   DiskCollector
    networkCollector NetworkCollector
    dbCollector     DatabaseCollector
}

func (smc *SystemMetricsCollector) CollectSystemMetrics(serviceName string) {
    // CPU 使用率
    cpuPercent := smc.cpuCollector.GetCPUUsage()
    smc.cpuUsage.WithLabelValues(serviceName).Set(cpuPercent)
    
    // 内存使用情况
    memStats := smc.memoryCollector.GetMemoryStats()
    smc.memoryUsage.WithLabelValues(serviceName, "heap").Set(float64(memStats.HeapInuse))
    smc.memoryUsage.WithLabelValues(serviceName, "stack").Set(float64(memStats.StackInuse))
    smc.memoryUsage.WithLabelValues(serviceName, "total").Set(float64(memStats.Sys))
    
    // 磁盘使用率
    diskStats := smc.diskCollector.GetDiskUsage("/")
    diskPercent := float64(diskStats.Used) / float64(diskStats.Total) * 100
    smc.diskUsage.WithLabelValues(serviceName, "/").Set(diskPercent)
    
    // 网络 I/O
    networkStats := smc.networkCollector.GetNetworkStats()
    smc.networkIO.WithLabelValues(serviceName, "in").Add(float64(networkStats.BytesRecv))
    smc.networkIO.WithLabelValues(serviceName, "out").Add(float64(networkStats.BytesSent))
    
    // 数据库连接池状态
    dbStats := smc.dbCollector.GetConnectionStats()
    smc.dbConnections.WithLabelValues(serviceName, "active").Set(float64(dbStats.OpenConnections))
    smc.dbConnections.WithLabelValues(serviceName, "idle").Set(float64(dbStats.Idle))
    smc.dbConnections.WithLabelValues(serviceName, "waiting").Set(float64(dbStats.WaitCount))
}
```

### 4. 告警规则配置

#### 4.1 告警规则定义
```go
type AlertRule struct {
    ID          string                 `json:"id"`
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
    Metric      string                 `json:"metric"`      // 监控指标名称
    Condition   AlertCondition         `json:"condition"`   // 告警条件
    Threshold   float64                `json:"threshold"`   // 阈值
    Duration    time.Duration          `json:"duration"`    // 持续时间
    Severity    AlertSeverity          `json:"severity"`    // 告警级别
    Labels      map[string]string      `json:"labels"`      // 标签过滤
    Actions     []AlertAction          `json:"actions"`     // 告警动作
    Enabled     bool                   `json:"enabled"`     // 是否启用
    Cooldown    time.Duration          `json:"cooldown"`    // 冷却时间
}

type AlertCondition string
const (
    ConditionGreaterThan    AlertCondition = "gt"
    ConditionLessThan       AlertCondition = "lt"
    ConditionEquals         AlertCondition = "eq"
    ConditionNotEquals      AlertCondition = "ne"
)

type AlertSeverity string
const (
    SeverityInfo     AlertSeverity = "info"
    SeverityWarning  AlertSeverity = "warning"
    SeverityCritical AlertSeverity = "critical"
)

type AlertAction struct {
    Type   string                 `json:"type"`   // email, sms, webhook, dingtalk
    Config map[string]interface{} `json:"config"` // 配置参数
}
```

#### 4.2 预定义告警规则
```go
var DefaultAlertRules = []AlertRule{
    {
        ID:          "email_success_rate_low",
        Name:        "邮件发送成功率过低",
        Description: "邮件发送成功率低于95%",
        Metric:      "email_send_success_rate",
        Condition:   ConditionLessThan,
        Threshold:   95.0,
        Duration:    5 * time.Minute,
        Severity:    SeverityWarning,
        Labels:      map[string]string{"time_window": "5m"},
        Actions: []AlertAction{
            {Type: "email", Config: map[string]interface{}{"to": "admin@example.com"}},
            {Type: "dingtalk", Config: map[string]interface{}{"webhook": "https://..."}},
        },
        Enabled:  true,
        Cooldown: 30 * time.Minute,
    },
    {
        ID:          "available_accounts_low",
        Name:        "可用账号数量不足",
        Description: "可用邮件账号数量少于3个",
        Metric:      "email_accounts_total",
        Condition:   ConditionLessThan,
        Threshold:   3.0,
        Duration:    1 * time.Minute,
        Severity:    SeverityCritical,
        Labels:      map[string]string{"status": "active"},
        Actions: []AlertAction{
            {Type: "email", Config: map[string]interface{}{"to": "admin@example.com"}},
            {Type: "sms", Config: map[string]interface{}{"phone": "+86138****"}},
        },
        Enabled:  true,
        Cooldown: 15 * time.Minute,
    },
    {
        ID:          "api_response_time_high",
        Name:        "API响应时间过长",
        Description: "API平均响应时间超过5秒",
        Metric:      "http_request_duration_seconds",
        Condition:   ConditionGreaterThan,
        Threshold:   5.0,
        Duration:    3 * time.Minute,
        Severity:    SeverityWarning,
        Labels:      map[string]string{"endpoint": "/api/v1/email/send"},
        Actions: []AlertAction{
            {Type: "webhook", Config: map[string]interface{}{"url": "https://monitoring.example.com/webhook"}},
        },
        Enabled:  true,
        Cooldown: 20 * time.Minute,
    },
}
```

## 部署和运维

### 1. 容器化部署
```dockerfile
# 多阶段构建
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o email-service

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/email-service .
COPY --from=builder /app/etc ./etc
CMD ["./email-service"]
```

### 2. 配置管理
- **配置中心**：使用 etcd 或 consul
- **环境变量**：敏感信息通过环境变量注入
- **配置热更新**：支持配置的动态更新

### 3. 监控和告警
- **指标收集**：Prometheus + Grafana
- **日志收集**：ELK Stack 或 Loki
- **链路追踪**：Jaeger 或 Zipkin
- **告警通知**：钉钉、邮件、短信

### 4. 高可用部署
- **负载均衡**：Nginx 或 Istio
- **服务发现**：etcd 或 consul
- **数据库**：MySQL 主从复制
- **消息队列**：Redis Cluster 或 Kafka Cluster