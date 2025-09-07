-- 初始化 JCSK 数据库
-- 创建数据库
CREATE DATABASE IF NOT EXISTS jcsk_db DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE jcsk_db;

-- 创建用户并授权
CREATE USER IF NOT EXISTS 'jcsk_user'@'%' IDENTIFIED BY 'jcsk_pass';
GRANT ALL PRIVILEGES ON jcsk_db.* TO 'jcsk_user'@'%';
FLUSH PRIVILEGES;

-- ==================== 消息中心表结构 ====================

-- 1. topics 表 - Topic管理
CREATE TABLE topics (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    topic_id VARCHAR(64) UNIQUE NOT NULL COMMENT 'Topic唯一标识',
    topic_name VARCHAR(128) UNIQUE NOT NULL COMMENT 'Topic名称',
    description TEXT COMMENT 'Topic描述',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '状态：active-活跃，inactive-非活跃',
    partitions INT DEFAULT 1 COMMENT '分区数量',
    replication_factor SMALLINT DEFAULT 1 COMMENT '副本因子',
    retention_ms BIGINT DEFAULT 604800000 COMMENT '消息保留时间(毫秒)，默认7天',
    config JSON COMMENT 'Topic配置信息',
    message_count BIGINT DEFAULT 0 COMMENT '消息总数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_topic_name (topic_name),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Topic管理表';

-- 2. consumers 表 - 消费者管理
CREATE TABLE consumers (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    consumer_id VARCHAR(64) UNIQUE NOT NULL COMMENT '消费者唯一标识',
    consumer_name VARCHAR(128) NOT NULL COMMENT '消费者名称',
    topic_name VARCHAR(128) NOT NULL COMMENT '关联的Topic名称',
    callback_url VARCHAR(512) NOT NULL COMMENT '回调地址',
    method VARCHAR(10) DEFAULT 'POST' COMMENT 'HTTP方法',
    headers JSON COMMENT '请求头信息',
    timeout INT DEFAULT 30 COMMENT '超时时间(秒)',
    retry_times INT DEFAULT 3 COMMENT '重试次数',
    retry_delay INT DEFAULT 5 COMMENT '重试间隔(秒)',
    max_retries INT DEFAULT 10 COMMENT '最大重试次数',
    batch_size INT DEFAULT 1 COMMENT '批量消费大小',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    status ENUM('active', 'inactive', 'error') DEFAULT 'active' COMMENT '状态',
    consumed_count BIGINT DEFAULT 0 COMMENT '已消费消息数',
    failed_count BIGINT DEFAULT 0 COMMENT '失败消息数',
    last_consume_time TIMESTAMP NULL COMMENT '最后消费时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_topic_name (topic_name),
    INDEX idx_consumer_name (consumer_name),
    INDEX idx_status (status),
    INDEX idx_enabled (enabled),
    INDEX idx_last_consume_time (last_consume_time),
    FOREIGN KEY (topic_name) REFERENCES topics(topic_name) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消费者管理表';

-- 3. messages 表 - 消息记录
CREATE TABLE messages (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    message_id VARCHAR(64) UNIQUE NOT NULL COMMENT '消息唯一标识',
    topic_name VARCHAR(128) NOT NULL COMMENT 'Topic名称',
    message_key VARCHAR(256) COMMENT '消息键',
    message_value LONGTEXT NOT NULL COMMENT '消息内容',
    headers JSON COMMENT '消息头信息',
    partition_num INT COMMENT '分区号',
    offset_num BIGINT COMMENT '偏移量',
    tags JSON COMMENT '消息标签',
    status ENUM('pending', 'consumed', 'failed') DEFAULT 'pending' COMMENT '状态',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    produced_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '生产时间',
    consumed_at TIMESTAMP NULL COMMENT '消费时间',
    
    INDEX idx_topic_name (topic_name),
    INDEX idx_message_key (message_key),
    INDEX idx_status (status),
    INDEX idx_produced_at (produced_at),
    INDEX idx_consumed_at (consumed_at),
    FOREIGN KEY (topic_name) REFERENCES topics(topic_name) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消息记录表';

-- 4. consume_records 表 - 消费记录
CREATE TABLE consume_records (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    record_id VARCHAR(64) UNIQUE NOT NULL COMMENT '记录唯一标识',
    message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
    consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
    topic_name VARCHAR(128) NOT NULL COMMENT 'Topic名称',
    status ENUM('success', 'failed', 'retrying') NOT NULL COMMENT '消费状态',
    response TEXT COMMENT '回调响应内容',
    error_msg TEXT COMMENT '错误信息',
    duration INT COMMENT '消费耗时(毫秒)',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    consumed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '消费时间',
    next_retry_at TIMESTAMP NULL COMMENT '下次重试时间',
    
    INDEX idx_message_id (message_id),
    INDEX idx_consumer_id (consumer_id),
    INDEX idx_topic_name (topic_name),
    INDEX idx_status (status),
    INDEX idx_consumed_at (consumed_at),
    INDEX idx_next_retry_at (next_retry_at),
    FOREIGN KEY (message_id) REFERENCES messages(message_id) ON DELETE CASCADE,
    FOREIGN KEY (consumer_id) REFERENCES consumers(consumer_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消费记录表';

-- ==================== 任务中心表结构 ====================

-- 5. tasks 表 - 延时任务
CREATE TABLE tasks (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    task_id VARCHAR(64) UNIQUE NOT NULL COMMENT '任务唯一标识',
    task_type VARCHAR(64) NOT NULL COMMENT '任务类型',
    title VARCHAR(256) NOT NULL COMMENT '任务标题',
    description TEXT COMMENT '任务描述',
    status ENUM('pending', 'executing', 'completed', 'failed', 'cancelled') DEFAULT 'pending' COMMENT '任务状态',
    execute_time BIGINT NOT NULL COMMENT '执行时间戳(秒)',
    callback_data TEXT COMMENT '回调时传递的数据',
    callback_url VARCHAR(512) NOT NULL COMMENT '回调地址',
    callback_method VARCHAR(10) DEFAULT 'POST' COMMENT 'HTTP方法',
    callback_headers JSON COMMENT '回调请求头',
    callback_timeout INT DEFAULT 30 COMMENT '回调超时时间(秒)',
    priority INT DEFAULT 0 COMMENT '优先级',
    max_retries INT DEFAULT 3 COMMENT '最大重试次数',
    retry_count INT DEFAULT 0 COMMENT '当前重试次数',
    retry_times INT DEFAULT 3 COMMENT '重试次数配置',
    retry_delay INT DEFAULT 5 COMMENT '重试间隔(秒)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    executed_at TIMESTAMP NULL COMMENT '执行时间',
    
    INDEX idx_task_type (task_type),
    INDEX idx_status (status),
    INDEX idx_execute_time (execute_time),
    INDEX idx_priority (priority),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='延时任务表';

-- 6. task_executions 表 - 任务执行记录
CREATE TABLE task_executions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    execution_id VARCHAR(64) UNIQUE NOT NULL COMMENT '执行记录唯一标识',
    task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
    execute_time BIGINT NOT NULL COMMENT '执行时间戳',
    status ENUM('success', 'failed') NOT NULL COMMENT '执行状态',
    response TEXT COMMENT '回调响应',
    error_msg TEXT COMMENT '错误信息',
    duration INT COMMENT '执行耗时(毫秒)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    INDEX idx_task_id (task_id),
    INDEX idx_status (status),
    INDEX idx_execute_time (execute_time),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (task_id) REFERENCES tasks(task_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务执行记录表';

-- ==================== 初始化数据 ====================

-- 插入示例 Topic
INSERT INTO topics (topic_id, topic_name, description, status) VALUES 
('topic_001', 'order.events', '订单事件Topic', 'active'),
('topic_002', 'user.events', '用户事件Topic', 'active'),
('topic_003', 'payment.events', '支付事件Topic', 'active'),
('topic_004', 'notification.events', '通知事件Topic', 'active');

-- 插入示例消费者
INSERT INTO consumers (consumer_id, consumer_name, topic_name, callback_url, enabled) VALUES 
('consumer_001', '订单处理服务', 'order.events', 'http://order-service:8080/callback', true),
('consumer_002', '库存管理服务', 'order.events', 'http://inventory-service:8080/callback', true),
('consumer_003', '用户通知服务', 'user.events', 'http://notification-service:8080/callback', true),
('consumer_004', '支付处理服务', 'payment.events', 'http://payment-service:8080/callback', true);

-- 创建复合索引优化查询性能
CREATE INDEX idx_messages_topic_status_time ON messages(topic_name, status, produced_at);
CREATE INDEX idx_consume_records_consumer_status_time ON consume_records(consumer_id, status, consumed_at);
CREATE INDEX idx_tasks_status_execute_time ON tasks(status, execute_time);
CREATE INDEX idx_task_executions_task_time ON task_executions(task_id, created_at DESC);
