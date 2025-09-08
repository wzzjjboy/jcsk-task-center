# 消息中心错误码体系

## 错误码设计原则

### 错误码格式
- **通用错误码**: 0-999
- **业务错误码**: 1000-9999，按模块分配
  - 1000-1099: Topic相关
  - 1100-1199: Consumer相关  
  - 1200-1299: Message相关
  - 1300-1399: Queue相关
  - 1400-1499: DelayTask相关
  - 1500-1599: Cleanup相关
  - 1600-1699: Monitor相关
  - 1700-1799: Retry相关
  - 1800-1899: Validation相关

### HTTP状态码映射
- 400: 参数错误、验证失败
- 401: 认证失败
- 403: 权限不足
- 404: 资源不存在
- 409: 资源冲突、状态冲突
- 422: 业务状态异常
- 429: 请求频率限制
- 500: 内部服务器错误
- 503: 服务不可用

## 通用错误码 (0-999)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 0 | Success | 成功 | 200 | 操作成功 |
| 400 | Invalid parameter | 参数错误 | 400 | 请求参数无效 |
| 401 | Unauthorized | 未授权 | 401 | 需要认证 |
| 403 | Forbidden | 禁止访问 | 403 | 权限不足 |
| 404 | Not found | 资源不存在 | 404 | 请求的资源不存在 |
| 409 | Conflict | 资源冲突 | 409 | 资源状态冲突 |
| 429 | Too many requests | 请求过于频繁 | 429 | 请求频率限制 |
| 500 | Internal server error | 内部服务器错误 | 500 | 服务器内部错误 |

## Topic相关错误码 (1000-1099)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1001 | Topic not found | Topic不存在 | 404 | 指定的Topic不存在 |
| 1002 | Topic already exists | Topic已存在 | 409 | Topic名称已被使用 |
| 1003 | Topic inactive | Topic未激活 | 422 | Topic状态为非活跃 |
| 1004 | Topic name invalid | Topic名称无效 | 400 | Topic名称格式不正确 |
| 1005 | Topic queue driver invalid | Topic队列驱动无效 | 400 | 不支持的队列驱动类型 |

## Consumer相关错误码 (1100-1199)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1101 | Consumer not found | 消费者不存在 | 404 | 指定的消费者不存在 |
| 1102 | Consumer already exists | 消费者已存在 | 409 | 消费者名称已被使用 |
| 1103 | Consumer inactive | 消费者未激活 | 422 | 消费者状态为非活跃 |
| 1104 | Consumer already running | 消费者已在运行 | 409 | 消费者已经启动 |
| 1105 | Consumer callback URL invalid | 消费者回调URL无效 | 400 | 回调URL格式不正确 |
| 1106 | Consumer timeout invalid | 消费者超时设置无效 | 400 | 超时时间设置不合理 |

## Message相关错误码 (1200-1299)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1201 | Message publish failed | 消息发布失败 | 500 | 消息发布到队列失败 |
| 1202 | Message not found | 消息不存在 | 404 | 指定的消息不存在 |
| 1203 | Message process failed | 消息处理失败 | 500 | 消息处理过程中发生错误 |
| 1204 | Message ACK failed | 消息ACK失败 | 500 | 消息确认失败 |
| 1205 | Message content invalid | 消息内容无效 | 400 | 消息内容格式不正确 |
| 1206 | Message size exceeded | 消息大小超限 | 400 | 消息内容超过最大限制 |

## Queue相关错误码 (1300-1399)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1301 | Queue driver not found | 队列驱动不存在 | 404 | 指定的队列驱动不存在 |
| 1302 | Queue connection failed | 队列连接失败 | 503 | 无法连接到队列服务 |
| 1303 | Queue operation failed | 队列操作失败 | 500 | 队列操作执行失败 |
| 1304 | Queue subscribe failed | 队列订阅失败 | 500 | 订阅队列失败 |
| 1305 | Queue configuration invalid | 队列配置无效 | 400 | 队列配置参数不正确 |

## DelayTask相关错误码 (1400-1499)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1401 | Delay task not found | 延时任务不存在 | 404 | 指定的延时任务不存在 |
| 1402 | Delay task create failed | 延时任务创建失败 | 500 | 创建延时任务失败 |
| 1403 | Delay task cancel failed | 延时任务取消失败 | 500 | 取消延时任务失败 |
| 1404 | Delay task invalid status | 延时任务状态无效 | 422 | 任务状态不允许当前操作 |
| 1405 | Delay task schedule time invalid | 延时任务调度时间无效 | 400 | 调度时间设置不合理 |

## Cleanup相关错误码 (1500-1599)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1501 | Cleanup config not found | 清理配置不存在 | 404 | 指定的清理配置不存在 |
| 1502 | Cleanup operation failed | 清理操作失败 | 500 | 数据清理操作失败 |
| 1503 | Cleanup retention invalid | 清理保留期无效 | 400 | 数据保留期设置不合理 |

## Monitor相关错误码 (1600-1699)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1601 | Monitor service failed | 监控服务失败 | 500 | 监控服务异常 |
| 1602 | Alert service failed | 告警服务失败 | 500 | 告警服务异常 |
| 1603 | Metrics collection failed | 指标收集失败 | 500 | 指标数据收集失败 |

## Retry相关错误码 (1700-1799)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1701 | Retry strategy failed | 重试策略失败 | 500 | 重试策略执行失败 |
| 1702 | Retry limit exceeded | 重试次数超限 | 429 | 已达到最大重试次数 |
| 1703 | Retry interval invalid | 重试间隔无效 | 400 | 重试间隔设置不合理 |

## Validation相关错误码 (1800-1899)

| 错误码 | 英文消息 | 中文消息 | HTTP状态码 | 说明 |
|--------|----------|----------|------------|------|
| 1801 | Validation failed | 参数验证失败 | 400 | 请求参数验证失败 |
| 1802 | Callback failed | 回调失败 | 500 | 业务回调执行失败 |
| 1803 | JSON format invalid | JSON格式无效 | 400 | JSON数据格式不正确 |
| 1804 | Required field missing | 必填字段缺失 | 400 | 缺少必需的请求字段 |
| 1805 | Field value out of range | 字段值超出范围 | 400 | 字段值不在允许范围内 |

## 错误处理最佳实践

### 1. 客户端错误处理
```go
if err != nil {
    if bizErr, ok := errors.IsBusinessError(err); ok {
        // 处理业务错误
        switch bizErr.Code {
        case errors.ErrCodeTopicNotFound:
            // 处理Topic不存在的情况
        case errors.ErrCodeConsumerInactive:
            // 处理消费者未激活的情况
        default:
            // 处理其他业务错误
        }
    } else {
        // 处理系统错误
    }
}
```

### 2. 错误响应格式
```json
{
    "code": 1001,
    "message": "Topic不存在",
    "details": "topic 'test-topic' not found",
    "timestamp": "2024-01-01T12:00:00Z",
    "request_id": "req_123456789"
}
```

### 3. 国际化支持
系统支持中英文错误消息，通过HTTP Header `Accept-Language` 控制返回语言。