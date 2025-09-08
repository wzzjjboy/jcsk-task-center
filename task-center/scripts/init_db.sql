-- 初始化数据库脚本
-- 创建数据库
CREATE DATABASE IF NOT EXISTS callback_task_system 
    CHARACTER SET utf8mb4 
    COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE callback_task_system;

-- 创建用户（如果需要）
-- CREATE USER IF NOT EXISTS 'callback_user'@'%' IDENTIFIED BY 'callback_password';
-- GRANT ALL PRIVILEGES ON callback_task_system.* TO 'callback_user'@'%';
-- FLUSH PRIVILEGES;

-- 执行迁移脚本
SOURCE migrations/001_create_tasks_table.sql;
SOURCE migrations/002_create_execution_logs_table.sql;
SOURCE migrations/003_create_task_metrics_table.sql;
SOURCE migrations/004_create_callback_metrics_table.sql;

-- 插入一些测试数据（可选）
INSERT INTO tasks (
    id, callback_url, payload, retry_intervals, max_retries, 
    status, timeout, description, business_id, priority
) VALUES (
    'test-task-001',
    'https://httpbin.org/post',
    '{"message": "Hello World", "timestamp": "2024-01-01T00:00:00Z"}',
    '["1m", "5m", "30m"]',
    3,
    'pending',
    30000,
    '测试任务示例',
    'test-business',
    5
);

-- 显示创建的表
SHOW TABLES;

-- 显示表结构
DESCRIBE tasks;
DESCRIBE execution_logs;
DESCRIBE task_metrics;
DESCRIBE callback_metrics;
