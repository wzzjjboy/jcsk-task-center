#!/bin/bash

# 测试数据库初始化脚本
# 用于创建独立的测试数据库环境

set -e

# 数据库配置
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-3306}
DB_USER=${DB_USER:-root}
DB_PASSWORD=${DB_PASSWORD:-root123}
DB_NAME="message_center_test"

echo "=== 测试数据库初始化 ==="
echo "Host: $DB_HOST:$DB_PORT"
echo "User: $DB_USER"
echo "Database: $DB_NAME"
echo

# 检查MySQL连接
echo "1. 检查MySQL连接..."
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD -e "SELECT 1" > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "✅ MySQL连接成功"
else
    echo "❌ MySQL连接失败，请检查数据库配置"
    exit 1
fi

# 创建测试数据库
echo "2. 创建测试数据库..."
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD -e "DROP DATABASE IF EXISTS $DB_NAME;"
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD -e "CREATE DATABASE $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
echo "✅ 测试数据库创建成功"

# 导入表结构
echo "3. 导入表结构..."
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME < sql/schema_for_goctl.sql
echo "✅ 表结构导入成功"

# 插入测试数据
echo "4. 插入测试数据..."
mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD $DB_NAME << 'EOF'
-- 插入测试Topic
INSERT INTO topics (id, name, queue_driver, max_retry_count, retry_intervals, status, description, created_at, updated_at) VALUES
('topic-001', 'test-topic-001', 'redis', 3, '[1,5,10]', 'active', 'Test topic 1', NOW(), NOW()),
('topic-002', 'test-topic-002', 'redis', 5, '[1,3,5,10,30]', 'active', 'Test topic 2', NOW(), NOW());

-- 插入测试Consumer
INSERT INTO consumers (id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at) VALUES
('consumer-001', 'topic-001', 'test-consumer-001', 'http://localhost:9001/webhook', '{}', 30, 'active', 'Test consumer 1', NOW(), NOW()),
('consumer-002', 'topic-001', 'test-consumer-002', 'http://localhost:9002/webhook', '{}', 30, 'active', 'Test consumer 2', NOW(), NOW());

-- 插入清理配置
INSERT INTO cleanup_configs (id, data_type, retention_days, enabled, created_at, updated_at) VALUES
('cleanup-001', 'messages', 30, true, NOW(), NOW()),
('cleanup-002', 'message_logs', 30, true, NOW(), NOW()),
('cleanup-003', 'delay_tasks', 7, true, NOW(), NOW());
EOF

echo "✅ 测试数据插入成功"

echo
echo "=== 测试数据库初始化完成 ==="
echo "数据库名称: $DB_NAME"
echo "连接字符串: $DB_USER:$DB_PASSWORD@tcp($DB_HOST:$DB_PORT)/$DB_NAME?charset=utf8mb4&parseTime=true&loc=Local"
echo
