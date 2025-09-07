-- 消息中心数据库初始化脚本
-- 用于开发和测试环境的数据库初始化

-- 创建数据库
CREATE DATABASE IF NOT EXISTS message_center DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE message_center;

-- 执行表结构创建
SOURCE sql/migrations/001_initial_schema.up.sql;

-- 插入测试数据（可选）
-- 创建一个测试Topic
INSERT INTO topics (id, name, queue_driver, max_retry_count, retry_intervals, description) VALUES
('test_topic_001', 'test-topic', 'rabbitmq', 3, '[30, 60, 300]', '测试主题')
ON DUPLICATE KEY UPDATE 
    description = VALUES(description);

-- 创建测试消费者
INSERT INTO consumers (id, topic_id, name, callback_url, timeout, description) VALUES
('test_consumer_001', 'test_topic_001', 'test-consumer-1', 'http://localhost:8080/callback', 30, '测试消费者1'),
('test_consumer_002', 'test_topic_001', 'test-consumer-2', 'http://localhost:8081/callback', 30, '测试消费者2')
ON DUPLICATE KEY UPDATE 
    description = VALUES(description);
