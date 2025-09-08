-- Migration: create execution logs table
-- Created at: 2024-01-01 00:00:02

-- +migrate Up
-- 创建执行日志表
CREATE TABLE execution_logs (
    -- 主键和关联
    id VARCHAR(64) PRIMARY KEY COMMENT '日志唯一标识',
    task_id VARCHAR(64) NOT NULL COMMENT '关联任务ID',
    
    -- 执行信息
    execute_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '执行时间',
    attempt_number INT NOT NULL COMMENT '执行尝试次数',
    
    -- HTTP请求信息
    request_url VARCHAR(1024) COMMENT '实际请求URL',
    request_method VARCHAR(10) COMMENT '请求方法',
    request_headers JSON COMMENT '请求头信息',
    request_body TEXT COMMENT '请求体内容',
    
    -- HTTP响应信息
    response_code INT COMMENT 'HTTP响应状态码',
    response_headers JSON COMMENT '响应头信息',
    response_body TEXT COMMENT '响应体内容',
    
    -- 执行结果
    duration BIGINT COMMENT '执行耗时(毫秒)',
    is_success BOOLEAN DEFAULT FALSE COMMENT '是否执行成功',
    should_retry BOOLEAN DEFAULT FALSE COMMENT '是否需要重试',
    
    -- 错误信息
    error_message TEXT COMMENT '错误信息',
    error_type ENUM('timeout', 'connection_error', 'http_error', 'parse_error', 'unknown') COMMENT '错误类型',
    error_code VARCHAR(50) COMMENT '错误代码',
    
    -- 网络信息
    remote_addr VARCHAR(45) COMMENT '远程服务器地址',
    dns_lookup_time BIGINT COMMENT 'DNS解析耗时(毫秒)',
    tcp_connect_time BIGINT COMMENT 'TCP连接耗时(毫秒)',
    tls_handshake_time BIGINT COMMENT 'TLS握手耗时(毫秒)',
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    -- 索引定义
    INDEX idx_task_id (task_id),
    INDEX idx_execute_time (execute_time),
    INDEX idx_response_code (response_code),
    INDEX idx_is_success (is_success),
    INDEX idx_error_type (error_type),
    INDEX idx_task_attempt (task_id, attempt_number),
    INDEX idx_duration (duration),
    
    -- 外键约束
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务执行日志表';

-- +migrate Down
-- 删除任务执行日志表
DROP TABLE IF EXISTS execution_logs;
