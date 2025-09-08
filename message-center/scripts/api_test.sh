#!/bin/bash

# API测试脚本
# 用于测试message-center的HTTP API接口

BASE_URL="http://localhost:8888/api/v1"
AUTH_TOKEN="test_token_123456"
ADMIN_TOKEN="admin_token_123456"

echo "=== Message Center API 测试 ==="
echo "Base URL: $BASE_URL"
echo

# 测试健康检查接口
echo "1. 测试健康检查接口"
curl -s -X GET "$BASE_URL/health" | jq '.' || echo "健康检查接口测试失败"
echo

# 测试监控指标接口
echo "2. 测试监控指标接口"
curl -s -X GET "$BASE_URL/metrics" | head -20 || echo "监控指标接口测试失败"
echo

# 测试Topic管理接口（需要认证）
echo "3. 测试Topic列表接口（需要认证）"
curl -s -X GET "$BASE_URL/topics" \
  -H "Authorization: Bearer $AUTH_TOKEN" | jq '.' || echo "Topic列表接口测试失败"
echo

# 测试创建Topic接口（需要管理员权限）
echo "4. 测试创建Topic接口（需要管理员权限）"
curl -s -X POST "$BASE_URL/topics" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test_topic",
    "description": "测试Topic",
    "queue_driver": "redis",
    "queue_config": {
      "max_retry": 3,
      "retry_interval": 5
    }
  }' | jq '.' || echo "创建Topic接口测试失败"
echo

# 测试消费者管理接口
echo "5. 测试消费者列表接口"
curl -s -X GET "$BASE_URL/consumers" \
  -H "Authorization: Bearer $AUTH_TOKEN" | jq '.' || echo "消费者列表接口测试失败"
echo

# 测试注册消费者接口
echo "6. 测试注册消费者接口"
curl -s -X POST "$BASE_URL/consumers" \
  -H "Authorization: Bearer $AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test_consumer",
    "topic_id": "1",
    "callback_url": "http://localhost:9999/callback",
    "retry_config": {
      "max_retry": 3,
      "retry_interval": 5
    }
  }' | jq '.' || echo "注册消费者接口测试失败"
echo

# 测试发布消息接口
echo "7. 测试发布消息接口"
curl -s -X POST "$BASE_URL/messages" \
  -H "Authorization: Bearer $AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "topic_id": "1",
    "content": "Hello, World!",
    "priority": 1,
    "delay_seconds": 0,
    "metadata": {
      "source": "api_test",
      "version": "1.0"
    }
  }' | jq '.' || echo "发布消息接口测试失败"
echo

# 测试管理员接口
echo "8. 测试获取清理配置接口（需要管理员权限）"
curl -s -X GET "$BASE_URL/cleanup/configs" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq '.' || echo "获取清理配置接口测试失败"
echo

echo "9. 测试获取清理统计接口（需要管理员权限）"
curl -s -X GET "$BASE_URL/cleanup/stats" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq '.' || echo "获取清理统计接口测试失败"
echo

echo "10. 测试触发清理接口（需要管理员权限）"
curl -s -X POST "$BASE_URL/cleanup/trigger" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq '.' || echo "触发清理接口测试失败"
echo

# 测试认证失败的情况
echo "11. 测试无认证访问受保护接口"
curl -s -X GET "$BASE_URL/topics" | jq '.' || echo "无认证访问测试完成"
echo

echo "12. 测试无效token访问"
curl -s -X GET "$BASE_URL/topics" \
  -H "Authorization: Bearer invalid_token" | jq '.' || echo "无效token访问测试完成"
echo

echo "13. 测试普通用户访问管理员接口"
curl -s -X GET "$BASE_URL/cleanup/configs" \
  -H "Authorization: Bearer $AUTH_TOKEN" | jq '.' || echo "普通用户访问管理员接口测试完成"
echo

echo "=== API测试完成 ==="
