-- Migration: create callback metrics table
-- Created at: 2024-01-01 00:00:04

-- +migrate Up
-- 创建回调指标表
CREATE TABLE callback_metrics (
    -- 主键和关联
    id VARCHAR(64) PRIMARY KEY COMMENT '指标记录ID',
    execution_log_id VARCHAR(64) COMMENT '关联执行日志ID',
    
    -- 回调信息
    callback_host VARCHAR(255) NOT NULL COMMENT '回调主机域名',
    callback_path VARCHAR(500) COMMENT '回调路径',
    http_method VARCHAR(10) COMMENT 'HTTP方法',
    
    -- 性能指标
    response_time DECIMAL(10,3) COMMENT '响应时间(毫秒)',
    status_code_group TINYINT COMMENT '状态码分组(2xx=2, 3xx=3, 4xx=4, 5xx=5)',
    
    -- 状态标识
    is_timeout BOOLEAN DEFAULT FALSE COMMENT '是否超时',
    is_retry BOOLEAN DEFAULT FALSE COMMENT '是否重试',
    is_success BOOLEAN DEFAULT FALSE COMMENT '是否成功',
    
    -- 时间信息
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '记录时间',
    
    -- 索引定义
    INDEX idx_execution_log_id (execution_log_id),
    INDEX idx_callback_host (callback_host),
    INDEX idx_recorded_at (recorded_at),
    INDEX idx_host_time (callback_host, recorded_at),
    INDEX idx_status_code_group (status_code_group),
    INDEX idx_response_time (response_time),
    
    -- 外键约束
    FOREIGN KEY (execution_log_id) REFERENCES execution_logs(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='回调性能指标表';

-- +migrate Down
-- 删除回调统计指标表
DROP TABLE IF EXISTS callback_metrics;
