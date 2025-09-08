# Message Center HTTP API 文档

## 概述

Message Center 提供了完整的 RESTful API 接口，支持消息发布、Topic管理、消费者管理、监控和管理员功能。

## 基础信息

- **Base URL**: `http://localhost:8888/api/v1`
- **认证方式**: Bearer Token
- **内容类型**: `application/json`

## 认证

### Token 类型

1. **普通用户Token**: `user_token_123456`
   - 可访问基础API（Topic查看、消费者管理、消息发布等）

2. **管理员Token**: `admin_token_123456`
   - 可访问所有API，包括管理员功能

3. **测试Token**: `test_token_123456`
   - 用于测试的通用Token

### 使用方式

```bash
curl -H "Authorization: Bearer your_token_here" \
     -X GET http://localhost:8888/api/v1/topics
```

## API 接口

### 1. 监控接口

#### 健康检查
- **URL**: `GET /health`
- **认证**: 可选
- **描述**: 检查服务健康状态

```bash
curl -X GET http://localhost:8888/api/v1/health
```

#### 获取监控指标
- **URL**: `GET /metrics`
- **认证**: 可选
- **描述**: 获取Prometheus格式的监控指标

```bash
curl -X GET http://localhost:8888/api/v1/metrics
```

#### 重试回调
- **URL**: `POST /retry/callback`
- **认证**: 必需
- **描述**: 处理消息重试回调

### 2. Topic 管理接口

#### 获取Topic列表
- **URL**: `GET /topics`
- **认证**: 必需
- **描述**: 获取Topic列表（支持分页）

```bash
curl -H "Authorization: Bearer user_token_123456" \
     -X GET "http://localhost:8888/api/v1/topics?page=1&page_size=10"
```

#### 创建Topic
- **URL**: `POST /topics`
- **认证**: 管理员
- **描述**: 创建新的Topic

```bash
curl -H "Authorization: Bearer admin_token_123456" \
     -H "Content-Type: application/json" \
     -X POST http://localhost:8888/api/v1/topics \
     -d '{
       "name": "test_topic",
       "description": "测试Topic",
       "queue_driver": "redis",
       "queue_config": {
         "max_retry": 3,
         "retry_interval": 5
       }
     }'
```

#### 获取Topic详情
- **URL**: `GET /topics/{id}`
- **认证**: 必需
- **描述**: 获取指定Topic的详细信息

#### 更新Topic
- **URL**: `PUT /topics/{id}`
- **认证**: 管理员
- **描述**: 更新Topic信息

#### 删除Topic
- **URL**: `DELETE /topics/{id}`
- **认证**: 管理员
- **描述**: 删除Topic

### 3. 消费者管理接口

#### 获取消费者列表
- **URL**: `GET /consumers`
- **认证**: 必需
- **描述**: 获取消费者列表

#### 注册消费者
- **URL**: `POST /consumers`
- **认证**: 必需
- **描述**: 注册新的消费者

```bash
curl -H "Authorization: Bearer user_token_123456" \
     -H "Content-Type: application/json" \
     -X POST http://localhost:8888/api/v1/consumers \
     -d '{
       "name": "test_consumer",
       "topic_id": "1",
       "callback_url": "http://localhost:9999/callback",
       "retry_config": {
         "max_retry": 3,
         "retry_interval": 5
       }
     }'
```

#### 获取消费者详情
- **URL**: `GET /consumers/{id}`
- **认证**: 必需

#### 更新消费者
- **URL**: `PUT /consumers/{id}`
- **认证**: 必需

#### 注销消费者
- **URL**: `DELETE /consumers/{id}`
- **认证**: 必需

#### 获取Topic的消费者列表
- **URL**: `GET /topics/{topic_id}/consumers`
- **认证**: 必需

### 4. 消息发布接口

#### 发布消息
- **URL**: `POST /messages`
- **认证**: 必需
- **描述**: 发布消息到指定Topic

```bash
curl -H "Authorization: Bearer user_token_123456" \
     -H "Content-Type: application/json" \
     -X POST http://localhost:8888/api/v1/messages \
     -d '{
       "topic_id": "1",
       "content": "Hello, World!",
       "priority": 1,
       "delay_seconds": 0,
       "metadata": {
         "source": "api_test",
         "version": "1.0"
       }
     }'
```

### 5. 管理员接口

#### 获取清理配置
- **URL**: `GET /cleanup/configs`
- **认证**: 管理员
- **描述**: 获取数据清理配置

```bash
curl -H "Authorization: Bearer admin_token_123456" \
     -X GET http://localhost:8888/api/v1/cleanup/configs
```

#### 更新清理配置
- **URL**: `PUT /cleanup/configs`
- **认证**: 管理员
- **描述**: 更新数据清理配置

#### 获取清理统计
- **URL**: `GET /cleanup/stats`
- **认证**: 管理员
- **描述**: 获取数据清理统计信息

#### 手动触发清理
- **URL**: `POST /cleanup/trigger`
- **认证**: 管理员
- **描述**: 手动触发数据清理任务

```bash
curl -H "Authorization: Bearer admin_token_123456" \
     -X POST http://localhost:8888/api/v1/cleanup/trigger
```

## 中间件

### 1. 认证中间件
- 验证Bearer Token
- 提取用户信息
- 权限控制

### 2. 限流中间件
- 令牌桶算法
- 不同接口不同限流策略
- 防止API滥用

### 3. 错误处理中间件
- 统一错误格式
- 异常捕获
- 错误日志记录

### 4. 请求日志中间件
- 记录请求详情
- 性能监控
- 调试支持

## 错误码

| 错误码 | 描述 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 429 | 请求过于频繁 |
| 500 | 服务器内部错误 |

## 测试

### 运行API测试
```bash
# 启动服务器
./scripts/start_test_server.sh

# 在另一个终端运行测试
./scripts/api_test.sh

# 运行集成测试
go test ./internal/test/integration/...
```

### 手动测试示例
```bash
# 健康检查
curl http://localhost:8888/api/v1/health

# 获取Topic列表（需要认证）
curl -H "Authorization: Bearer user_token_123456" \
     http://localhost:8888/api/v1/topics

# 创建Topic（需要管理员权限）
curl -H "Authorization: Bearer admin_token_123456" \
     -H "Content-Type: application/json" \
     -X POST http://localhost:8888/api/v1/topics \
     -d '{"name": "test", "description": "测试"}'
```
