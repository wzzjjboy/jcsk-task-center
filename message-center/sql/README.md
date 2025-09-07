# 数据库设计文档

## 概述

消息中心系统的数据库设计包含8个核心表，支持消息生产、消费、重试和监控等功能。

## 表结构

### 1. topics - 消息主题配置表
存储消息主题的配置信息，包括队列驱动类型、重试策略等。

**主要字段：**
- `id`: 主题ID（主键）
- `name`: 主题名称（唯一）
- `queue_driver`: 队列驱动类型（rabbitmq/kafka/redis）
- `max_retry_count`: 最大重试次数
- `retry_intervals`: 重试间隔配置（JSON格式）
- `status`: 状态（active/inactive）

### 2. consumers - 业务消费者配置表
存储业务消费者的回调配置，支持1:N的Topic-Consumer关系。

**主要字段：**
- `id`: 消费者ID（主键）
- `topic_id`: 关联的主题ID（外键）
- `name`: 消费者名称
- `callback_url`: 回调URL
- `headers`: HTTP请求头配置（JSON格式）
- `timeout`: 回调超时时间

### 3. messages - 消息主体信息表
存储消息的基本信息和内容。

**主要字段：**
- `id`: 消息ID（主键）
- `topic_id`: 主题ID（外键）
- `content`: 消息内容
- `headers`: 消息头信息（JSON格式）
- `trace_id`: 链路追踪ID

### 4. message_logs - 消息处理日志表
记录每个业务消费者对每条消息的处理记录。

**主要字段：**
- `id`: 日志ID（主键）
- `message_id`: 消息ID（外键）
- `consumer_id`: 消费者ID（外键）
- `status`: 处理状态（pending/success/failed/retry/no_retry_needed）
- `retry_count`: 重试次数
- `error_message`: 错误信息

### 5. message_process_status - 消息处理状态跟踪表
跟踪每条消息的整体处理状态，用于判断是否可以ACK。

**主要字段：**
- `id`: 状态ID（主键）
- `message_id`: 消息ID（外键，唯一）
- `total_consumers`: 总消费者数量
- `success_consumers`: 成功处理的消费者数量
- `failed_consumers`: 失败的消费者数量
- `is_acked`: 是否已向队列发送ACK

### 6. delay_tasks - 延时重试任务记录表
记录延时重试任务的信息。

**主要字段：**
- `id`: 任务ID（主键）
- `message_id`: 消息ID（外键）
- `consumer_id`: 消费者ID（外键）
- `scheduled_at`: 计划执行时间
- `external_task_id`: 第三方延时任务系统的任务ID
- `status`: 任务状态（pending/executed/cancelled）

### 7. cleanup_configs - 数据清理配置表
配置不同数据类型的清理策略。

**主要字段：**
- `id`: 配置ID（主键）
- `data_type`: 数据类型（唯一）
- `retention_days`: 保留天数
- `enabled`: 是否启用
- `last_cleanup_at`: 上次清理时间

### 8. cleanup_stats - 清理统计表
记录数据清理的执行统计信息。

**主要字段：**
- `id`: 统计ID（主键）
- `data_type`: 数据类型
- `deleted_count`: 删除记录数
- `duration_ms`: 执行时长（毫秒）
- `success`: 是否成功
- `start_time`: 开始时间

## 表关系

```
topics (1) ←→ (N) consumers
topics (1) ←→ (N) messages
messages (1) ←→ (N) message_logs
consumers (1) ←→ (N) message_logs
messages (1) ←→ (1) message_process_status
messages (1) ←→ (N) delay_tasks
consumers (1) ←→ (N) delay_tasks
```

## 索引设计

每个表都设计了合适的索引来优化查询性能：

- **主键索引**: 所有表的主键
- **外键索引**: 所有外键字段
- **状态索引**: status字段
- **时间索引**: created_at, scheduled_at等时间字段
- **唯一索引**: name, message_id等需要唯一的字段

## 使用说明

### 初始化数据库

```bash
# 使用默认配置初始化
./scripts/migrate.sh init

# 使用自定义配置
DB_HOST=localhost DB_USER=root DB_PASSWORD=mypass ./scripts/migrate.sh init
```

### 执行迁移

```bash
# 执行迁移
./scripts/migrate.sh up

# 回滚迁移
./scripts/migrate.sh down
```

### 环境变量

- `DB_HOST`: 数据库主机（默认: localhost）
- `DB_PORT`: 数据库端口（默认: 3306）
- `DB_USER`: 数据库用户（默认: root）
- `DB_PASSWORD`: 数据库密码（默认: 空）
- `DB_NAME`: 数据库名称（默认: message_center）

## 注意事项

1. **外键约束**: 表之间有外键约束，删除数据时需要注意顺序
2. **JSON字段**: retry_intervals和headers字段使用JSON格式存储
3. **字符集**: 使用utf8mb4字符集支持emoji等特殊字符
4. **时间戳**: 使用TIMESTAMP类型，支持自动更新
5. **索引优化**: 根据查询模式设计了合适的索引
