# 邮件服务系统 API 文档

## 概述

邮件服务系统是一个基于 Go-Zero 框架开发的企业级邮件发送服务，提供可靠的邮件发送、任务管理、账号管理等功能。

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **Content-Type**: `application/json`
- **字符编码**: UTF-8

## 认证

目前系统暂未实现认证机制，后续版本将支持 API Key 或 JWT 认证。

## 通用响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## API 接口

### 1. 邮件发送

#### 发送邮件

**POST** `/email/send`

发送邮件任务，支持模板变量替换和附件。

**请求参数：**

```json
{
  "to": ["user@example.com"],
  "cc": ["cc@example.com"],
  "bcc": ["bcc@example.com"],
  "subject": "邮件主题",
  "content": "邮件内容",
  "content_type": "html",
  "template": {
    "template_id": "welcome",
    "variables": {
      "name": "张三",
      "company": "示例公司"
    }
  },
  "attachments": [
    {
      "file_name": "document.pdf",
      "content_type": "application/pdf",
      "content": "base64编码的文件内容",
      "size": 1024
    }
  ],
  "priority": 3,
  "delay_time": "2023-12-01T10:00:00Z",
  "platform": "gmail"
}
```

**响应示例：**

```json
{
  "task_id": "email_20231201_001",
  "status": "pending",
  "message": "邮件任务创建成功"
}
```

#### 查询任务详情

**GET** `/email/task/{task_id}`

查询邮件任务的详细信息和状态。

**响应示例：**

```json
{
  "task_id": "email_20231201_001",
  "status": "sent",
  "create_time": "2023-12-01T09:00:00Z",
  "send_time": "2023-12-01T09:01:30Z",
  "account": "sender@company.com",
  "platform": "gmail",
  "retry_count": 0,
  "error_message": "",
  "history": [
    {
      "status": "pending",
      "timestamp": "2023-12-01T09:00:00Z",
      "message": "任务创建"
    },
    {
      "status": "sending",
      "timestamp": "2023-12-01T09:01:00Z",
      "message": "开始发送"
    },
    {
      "status": "sent",
      "timestamp": "2023-12-01T09:01:30Z",
      "message": "发送成功"
    }
  ]
}
```

#### 查询任务列表

**POST** `/email/task/list`

分页查询邮件任务列表。

**请求参数：**

```json
{
  "page": 1,
  "page_size": 10,
  "status": "sent",
  "platform": "gmail",
  "start_time": "2023-12-01T00:00:00Z",
  "end_time": "2023-12-01T23:59:59Z"
}
```

**响应示例：**

```json
{
  "total": 100,
  "page": 1,
  "page_size": 10,
  "items": [
    {
      "task_id": "email_20231201_001",
      "status": "sent",
      "create_time": "2023-12-01T09:00:00Z",
      "send_time": "2023-12-01T09:01:30Z"
    }
  ]
}
```

#### 手动重试任务

**POST** `/email/retry`

手动重试失败的邮件任务。

**请求参数：**

```json
{
  "task_id": "email_20231201_001",
  "force": false
}
```

### 2. 账号管理

#### 创建账号

**POST** `/account/`

创建新的邮件发送账号。

**请求参数：**

```json
{
  "name": "Gmail账号1",
  "platform": "gmail",
  "host": "smtp.gmail.com",
  "port": 587,
  "username": "sender@gmail.com",
  "password": "app_password",
  "enable_ssl": true,
  "weight": 50,
  "max_per_hour": 100,
  "config": {
    "timeout": "30s"
  }
}
```

#### 获取账号列表

**POST** `/account/list`

分页获取邮件账号列表。

**请求参数：**

```json
{
  "page": 1,
  "page_size": 10,
  "platform": "gmail",
  "status": "active",
  "keyword": "gmail"
}
```

#### 获取账号详情

**GET** `/account/{id}`

获取指定账号的详细信息。

#### 更新账号

**PUT** `/account/{id}`

更新账号信息。

#### 删除账号

**DELETE** `/account/{id}`

删除指定账号。

#### 测试账号连接

**POST** `/account/test`

测试账号的SMTP连接是否正常。

**请求参数：**

```json
{
  "id": "account_001"
}
```

**响应示例：**

```json
{
  "success": true,
  "message": "连接测试成功",
  "latency": 150
}
```

#### 更新账号状态

**POST** `/account/status`

更新账号状态（激活/禁用/暂停）。

**请求参数：**

```json
{
  "id": "account_001",
  "status": "suspended",
  "reason": "发送频率过高",
  "until": "2023-12-02T00:00:00Z"
}
```

#### 选择可用账号

**POST** `/account/select`

根据条件选择可用的发送账号。

**请求参数：**

```json
{
  "platform": "gmail",
  "recipient_domain": "example.com",
  "exclude_ids": ["account_001"]
}
```

### 3. 健康检查

#### 系统健康检查

**GET** `/health`

检查系统健康状态。

**响应示例：**

```json
{
  "status": "ok",
  "timestamp": "2023-12-01T10:00:00Z",
  "version": "v1.0.0"
}
```

## 状态码说明

### 任务状态

- `pending`: 待发送
- `sending`: 发送中
- `sent`: 已发送
- `failed`: 发送失败
- `cancelled`: 已取消

### 账号状态

- `active`: 活跃
- `disabled`: 禁用
- `suspended`: 暂停

## 使用示例

### 发送简单邮件

```bash
curl -X POST http://localhost:8080/api/v1/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["user@example.com"],
    "subject": "测试邮件",
    "content": "这是一封测试邮件",
    "content_type": "html"
  }'
```

### 发送带模板的邮件

```bash
curl -X POST http://localhost:8080/api/v1/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["user@example.com"],
    "subject": "欢迎 {{name}}",
    "content": "亲爱的 {{name}}，欢迎加入 {{company}}！",
    "template": {
      "variables": {
        "name": "张三",
        "company": "示例公司"
      }
    }
  }'
```

### 查询任务状态

```bash
curl http://localhost:8080/api/v1/email/task/email_20231201_001
```

## 限制说明

- 单次发送收件人数量：最多100个
- 附件大小限制：单个文件最大10MB，总大小最大25MB
- 发送频率限制：根据账号配置的每小时限制
- 内容长度限制：主题最长200字符，内容最长1MB

## 错误处理

系统会自动重试临时性错误，对于永久性错误（如邮箱不存在）不会重试。重试策略采用指数退避算法。

## 监控指标

系统提供 Prometheus 格式的监控指标，可通过 `/metrics` 端点获取。

## 更新日志

### v1.0.0 (2023-12-01)
- 初始版本发布
- 支持基本邮件发送功能
- 支持账号管理
- 支持任务状态查询
