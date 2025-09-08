-- Migration: create callback metrics table
-- Created at: 2024-01-01 00:00:05

-- +migrate Up
CREATE TABLE IF NOT EXISTS callback_metrics (
    id VARCHAR(64) PRIMARY KEY COMMENT '指标ID',
    task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
    business_id VARCHAR(64) NOT NULL COMMENT '业务ID',
    metric_name VARCHAR(100) NOT NULL COMMENT '指标名称',
    metric_value DECIMAL(20,6) NOT NULL COMMENT '指标值',
    metric_type ENUM('counter','gauge','histogram','summary') DEFAULT 'gauge' COMMENT '指标类型',
    labels JSON COMMENT '标签数据',
    timestamp DATETIME NOT NULL COMMENT '指标时间戳',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_callback_metrics_task_id (task_id),
    INDEX idx_callback_metrics_business_id (business_id),
    INDEX idx_callback_metrics_metric_name (metric_name),
    INDEX idx_callback_metrics_timestamp (timestamp),
    INDEX idx_callback_metrics_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='回调指标表';

-- +migrate Down
DROP TABLE IF EXISTS callback_metrics;
