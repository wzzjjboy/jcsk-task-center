-- 用于goctl生成模型的简化表结构（不包含外键约束）
CREATE DATABASE IF NOT EXISTS message_center DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE message_center;

-- 1. Topic表
CREATE TABLE topics (
    id VARCHAR(64) NOT NULL COMMENT '主题ID',
    name VARCHAR(255) NOT NULL COMMENT '主题名称',
    queue_driver VARCHAR(50) NOT NULL COMMENT '队列驱动类型',
    max_retry_count INT DEFAULT 3 COMMENT '最大重试次数',
    retry_intervals JSON COMMENT '重试间隔配置',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态',
    description TEXT COMMENT '主题描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_name (name)
);

-- 2. Consumer表
CREATE TABLE consumers (
    id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '关联的主题ID',
    name VARCHAR(255) NOT NULL COMMENT '消费者名称',
    callback_url VARCHAR(500) NOT NULL COMMENT '回调URL',
    headers JSON COMMENT 'HTTP请求头配置',
    timeout INT DEFAULT 30 COMMENT '回调超时时间',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态',
    description TEXT COMMENT '消费者描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

-- 3. Messages表
CREATE TABLE messages (
    id VARCHAR(64) NOT NULL COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    content LONGTEXT NOT NULL COMMENT '消息内容',
    headers JSON COMMENT '消息头信息',
    trace_id VARCHAR(64) COMMENT '链路追踪ID',
    source VARCHAR(255) COMMENT '消息来源',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

-- 4. MessageLog表
CREATE TABLE message_logs (
    id VARCHAR(64) NOT NULL COMMENT '日志ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    status VARCHAR(20) NOT NULL COMMENT '处理状态',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    error_message TEXT COMMENT '错误信息',
    response_data TEXT COMMENT '回调响应数据',
    processed_at TIMESTAMP COMMENT '处理完成时间',
    next_retry_at TIMESTAMP COMMENT '下次重试时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

-- 5. MessageProcessStatus表
CREATE TABLE message_process_status (
    id VARCHAR(64) NOT NULL COMMENT '状态ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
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
    PRIMARY KEY (id),
    UNIQUE KEY uk_message_id (message_id)
);

-- 6. DelayTasks表
CREATE TABLE delay_tasks (
    id VARCHAR(64) NOT NULL COMMENT '任务ID',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    task_type VARCHAR(50) DEFAULT 'retry' COMMENT '任务类型',
    scheduled_at TIMESTAMP NOT NULL COMMENT '计划执行时间',
    executed_at TIMESTAMP COMMENT '实际执行时间',
    status VARCHAR(20) DEFAULT 'pending' COMMENT '任务状态',
    external_task_id VARCHAR(255) COMMENT '第三方延时任务系统的任务ID',
    retry_count INT DEFAULT 0 COMMENT '当前重试次数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

-- 7. 数据清理配置表
CREATE TABLE cleanup_configs (
    id VARCHAR(64) NOT NULL COMMENT '配置ID',
    data_type VARCHAR(50) NOT NULL COMMENT '数据类型',
    retention_days INT NOT NULL COMMENT '保留天数',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    last_cleanup_at TIMESTAMP COMMENT '上次清理时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_data_type (data_type)
);

-- 8. 清理统计表
CREATE TABLE cleanup_stats (
    id VARCHAR(64) NOT NULL,
    data_type VARCHAR(50) NOT NULL,
    deleted_count INT NOT NULL,
    duration_ms INT NOT NULL,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);
