-- 初始化数据库表结构
-- Migration: 001_initial_schema
-- Description: 创建消息中心的核心表结构

-- 1. Topic表 - 消息主题配置
CREATE TABLE IF NOT EXISTS topics (
    id VARCHAR(64) PRIMARY KEY COMMENT '主题ID',
    name VARCHAR(255) NOT NULL UNIQUE COMMENT '主题名称',
    queue_driver VARCHAR(50) NOT NULL COMMENT '队列驱动类型(rabbitmq/kafka/redis)',
    max_retry_count INT DEFAULT 3 COMMENT '最大重试次数',
    retry_intervals JSON COMMENT '重试间隔配置(秒)，如[30,60,300,600]',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态(active/inactive)',
    description TEXT COMMENT '主题描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_name (name),
    INDEX idx_status (status),
    INDEX idx_queue_driver (queue_driver)
) COMMENT='消息主题配置表';

-- 2. Consumer表 - 业务消费者配置
CREATE TABLE IF NOT EXISTS consumers (
    id VARCHAR(64) PRIMARY KEY COMMENT '消费者ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '关联的主题ID',
    name VARCHAR(255) NOT NULL COMMENT '消费者名称',
    callback_url VARCHAR(500) NOT NULL COMMENT '回调URL',
    headers JSON COMMENT 'HTTP请求头配置',
    timeout INT DEFAULT 30 COMMENT '回调超时时间(秒)',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态(active/inactive)',
    description TEXT COMMENT '消费者描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (topic_id) REFERENCES topics(id) ON DELETE CASCADE,
    INDEX idx_topic_id (topic_id),
    INDEX idx_status (status),
    INDEX idx_name (name)
) COMMENT='业务消费者配置表';

-- 3. Messages表 - 消息主体信息
CREATE TABLE IF NOT EXISTS messages (
    id VARCHAR(64) PRIMARY KEY COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    content LONGTEXT NOT NULL COMMENT '消息内容',
    headers JSON COMMENT '消息头信息',
    trace_id VARCHAR(64) COMMENT '链路追踪ID',
    source VARCHAR(255) COMMENT '消息来源',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_topic_id (topic_id),
    INDEX idx_trace_id (trace_id),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (topic_id) REFERENCES topics(id)
) COMMENT='消息主体信息表';

-- 4. MessageLog表 - 每个业务消费者的处理记录
CREATE TABLE IF NOT EXISTS message_logs (
    id VARCHAR(64) PRIMARY KEY COMMENT '日志ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    status VARCHAR(20) NOT NULL COMMENT '处理状态(pending/success/failed/retry/no_retry_needed)',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    error_message TEXT COMMENT '错误信息',
    response_data TEXT COMMENT '回调响应数据',
    processed_at TIMESTAMP COMMENT '处理完成时间',
    next_retry_at TIMESTAMP COMMENT '下次重试时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_topic_id (topic_id),
    INDEX idx_consumer_id (consumer_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_next_retry_at (next_retry_at),
    UNIQUE KEY uk_message_consumer (message_id, consumer_id),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (topic_id) REFERENCES topics(id),
    FOREIGN KEY (consumer_id) REFERENCES consumers(id)
) COMMENT='消息处理日志表';

-- 5. MessageProcessStatus表 - 消息整体处理状态跟踪
CREATE TABLE IF NOT EXISTS message_process_status (
    id VARCHAR(64) PRIMARY KEY COMMENT '状态ID',
    message_id VARCHAR(64) NOT NULL UNIQUE COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    total_consumers INT NOT NULL COMMENT '总消费者数量',
    success_consumers INT DEFAULT 0 COMMENT '成功处理的消费者数量',
    failed_consumers INT DEFAULT 0 COMMENT '失败的消费者数量',
    no_retry_consumers INT DEFAULT 0 COMMENT '不需要重试的消费者数量',
    pending_consumers INT DEFAULT 0 COMMENT '待处理的消费者数量',
    is_acked BOOLEAN DEFAULT FALSE COMMENT '是否已向队列发送ACK',
    acked_at TIMESTAMP COMMENT 'ACK时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_topic_id (topic_id),
    INDEX idx_is_acked (is_acked),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (topic_id) REFERENCES topics(id)
) COMMENT='消息处理状态跟踪表';

-- 6. DelayTasks表 - 延时重试任务记录
CREATE TABLE IF NOT EXISTS delay_tasks (
    id VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    task_type VARCHAR(50) DEFAULT 'retry' COMMENT '任务类型(retry)',
    scheduled_at TIMESTAMP NOT NULL COMMENT '计划执行时间',
    executed_at TIMESTAMP COMMENT '实际执行时间',
    status VARCHAR(20) DEFAULT 'pending' COMMENT '任务状态(pending/executed/cancelled)',
    external_task_id VARCHAR(255) COMMENT '第三方延时任务系统的任务ID',
    retry_count INT DEFAULT 0 COMMENT '当前重试次数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_message_id (message_id),
    INDEX idx_consumer_id (consumer_id),
    INDEX idx_scheduled_at (scheduled_at),
    INDEX idx_status (status),
    INDEX idx_external_task_id (external_task_id),
    FOREIGN KEY (message_id) REFERENCES messages(id),
    FOREIGN KEY (consumer_id) REFERENCES consumers(id)
) COMMENT='延时重试任务记录表';

-- 7. 数据清理配置表
CREATE TABLE IF NOT EXISTS cleanup_configs (
    id VARCHAR(64) PRIMARY KEY COMMENT '配置ID',
    data_type VARCHAR(50) NOT NULL COMMENT '数据类型(messages/message_logs/delay_tasks等)',
    retention_days INT NOT NULL COMMENT '保留天数',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    last_cleanup_at TIMESTAMP COMMENT '上次清理时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_data_type (data_type)
) COMMENT='数据清理配置表';

-- 8. 清理统计表
CREATE TABLE IF NOT EXISTS cleanup_stats (
    id VARCHAR(64) PRIMARY KEY,
    data_type VARCHAR(50) NOT NULL,
    deleted_count INT NOT NULL,
    duration_ms INT NOT NULL,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_data_type (data_type),
    INDEX idx_start_time (start_time),
    INDEX idx_success (success)
) COMMENT='数据清理统计表';

-- 插入默认的清理配置
INSERT INTO cleanup_configs (id, data_type, retention_days, enabled) VALUES
('cleanup_messages', 'messages', 30, true),
('cleanup_message_logs', 'message_logs', 30, true),
('cleanup_delay_tasks', 'delay_tasks', 7, true),
('cleanup_message_process_status', 'message_process_status', 30, true),
('cleanup_cleanup_stats', 'cleanup_stats', 90, true)
ON DUPLICATE KEY UPDATE 
    retention_days = VALUES(retention_days),
    enabled = VALUES(enabled);
