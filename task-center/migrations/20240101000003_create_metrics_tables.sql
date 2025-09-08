-- Migration: create metrics tables
-- Created at: 2024-01-01 00:00:03

-- +migrate Up
CREATE TABLE IF NOT EXISTS task_metrics (
    id VARCHAR(64) PRIMARY KEY COMMENT '指标ID',
    task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
    business_id VARCHAR(64) NOT NULL COMMENT '业务ID',
    metric_name VARCHAR(100) NOT NULL COMMENT '指标名称',
    metric_value DECIMAL(20,6) NOT NULL COMMENT '指标值',
    metric_type ENUM('counter','gauge','histogram','summary') DEFAULT 'gauge' COMMENT '指标类型',
    labels JSON COMMENT '标签数据',
    timestamp DATETIME NOT NULL COMMENT '指标时间戳',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_task_metrics_task_id (task_id),
    INDEX idx_task_metrics_business_id (business_id),
    INDEX idx_task_metrics_metric_name (metric_name),
    INDEX idx_task_metrics_timestamp (timestamp),
    INDEX idx_task_metrics_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务指标表';

-- 为指标表创建分区（按月分区）
-- 注意：这里只是示例，实际使用时需要根据具体需求调整分区策略

-- 创建任务指标表的分区
-- ALTER TABLE task_metrics PARTITION BY RANGE (YEAR(timestamp) * 100 + MONTH(timestamp)) (
--     PARTITION p202401 VALUES LESS THAN (202402),
--     PARTITION p202402 VALUES LESS THAN (202403),
--     PARTITION p202403 VALUES LESS THAN (202404),
--     PARTITION p202404 VALUES LESS THAN (202405),
--     PARTITION p202405 VALUES LESS THAN (202406),
--     PARTITION p202406 VALUES LESS THAN (202407),
--     PARTITION p202407 VALUES LESS THAN (202408),
--     PARTITION p202408 VALUES LESS THAN (202409),
--     PARTITION p202409 VALUES LESS THAN (202410),
--     PARTITION p202410 VALUES LESS THAN (202411),
--     PARTITION p202411 VALUES LESS THAN (202412),
--     PARTITION p202412 VALUES LESS THAN (202501),
--     PARTITION p_future VALUES LESS THAN MAXVALUE
-- );

-- 创建回调指标表的分区
-- ALTER TABLE callback_metrics PARTITION BY RANGE (YEAR(timestamp) * 100 + MONTH(timestamp)) (
--     PARTITION p202401 VALUES LESS THAN (202402),
--     PARTITION p202402 VALUES LESS THAN (202403),
--     PARTITION p202403 VALUES LESS THAN (202404),
--     PARTITION p202404 VALUES LESS THAN (202405),
--     PARTITION p202405 VALUES LESS THAN (202406),
--     PARTITION p202406 VALUES LESS THAN (202407),
--     PARTITION p202407 VALUES LESS THAN (202408),
--     PARTITION p202408 VALUES LESS THAN (202409),
--     PARTITION p202409 VALUES LESS THAN (202410),
--     PARTITION p202410 VALUES LESS THAN (202411),
--     PARTITION p202411 VALUES LESS THAN (202412),
--     PARTITION p202412 VALUES LESS THAN (202501),
--     PARTITION p_future VALUES LESS THAN MAXVALUE
-- );

-- +migrate Down
DROP TABLE IF EXISTS task_metrics;
