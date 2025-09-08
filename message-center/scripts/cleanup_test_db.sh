#!/bin/bash

# 测试数据库清理脚本
# 用于清理测试数据，保持测试环境干净

set -e

# 数据库配置
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-3306}
DB_USER=${DB_USER:-root}
DB_PASSWORD=${DB_PASSWORD:-root123}
DB_NAME="message_center_test"

echo "=== 测试数据库清理 ==="
echo "Host: $DB_HOST:$DB_PORT"
echo "Database: $DB_NAME"
echo

# 检查MySQL连接
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD -e "SELECT 1" > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "✅ MySQL连接成功"
else
    echo "❌ MySQL连接失败，请检查数据库配置"
    exit 1
fi

# 清理测试数据
echo "清理测试数据..."
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME << 'EOF'
-- 清理所有表数据（保留表结构）
SET FOREIGN_KEY_CHECKS = 0;

TRUNCATE TABLE cleanup_stats;
TRUNCATE TABLE delay_tasks;
TRUNCATE TABLE message_process_status;
TRUNCATE TABLE message_logs;
TRUNCATE TABLE messages;
TRUNCATE TABLE consumers;
TRUNCATE TABLE topics;
TRUNCATE TABLE cleanup_configs;

SET FOREIGN_KEY_CHECKS = 1;

-- 重新插入基础测试数据
INSERT INTO topics (id, name, queue_driver, max_retry_count, retry_intervals, status, description, created_at, updated_at) VALUES
('topic-001', 'test-topic-001', 'redis', 3, '[1,5,10]', 'active', 'Test topic 1', NOW(), NOW()),
('topic-002', 'test-topic-002', 'redis', 5, '[1,3,5,10,30]', 'active', 'Test topic 2', NOW(), NOW());

INSERT INTO consumers (id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at) VALUES
('consumer-001', 'topic-001', 'test-consumer-001', 'http://localhost:9001/webhook', '{}', 30, 'active', 'Test consumer 1', NOW(), NOW()),
('consumer-002', 'topic-001', 'test-consumer-002', 'http://localhost:9002/webhook', '{}', 30, 'active', 'Test consumer 2', NOW(), NOW());

INSERT INTO cleanup_configs (id, data_type, retention_days, enabled, created_at, updated_at) VALUES
('cleanup-001', 'messages', 30, true, NOW(), NOW()),
('cleanup-002', 'message_logs', 30, true, NOW(), NOW()),
('cleanup-003', 'delay_tasks', 7, true, NOW(), NOW());
EOF

echo "✅ 测试数据清理完成"
echo
