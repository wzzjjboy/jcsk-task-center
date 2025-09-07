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