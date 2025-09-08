-- Migration: create task metrics table
-- Created at: 2024-01-01 00:00:03

-- +migrate Up
-- 创建任务指标表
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

-- +migrate Down
-- 删除任务统计指标表
DROP TABLE IF EXISTS task_metrics;
