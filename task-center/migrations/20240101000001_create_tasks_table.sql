-- Migration: create tasks table
-- Created at: 2024-01-01 00:00:00

-- +migrate Up
-- 创建任务主表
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
    INDEX idx_status_priority (status, priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='回调任务主表';

-- +migrate Down
-- 删除任务主表
DROP TABLE IF EXISTS tasks;
