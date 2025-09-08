# 邮件服务系统

基于 go-zero 框架开发的企业级邮件发送服务系统，采用微服务架构，支持异步处理、智能账号管理、规则引擎和全面监控。

## 项目结构

```
email-service/
├── email-api/          # 邮件API服务 (端口: 8080)
├── email-consumer/     # 邮件消费服务 (端口: 8081)
├── account-manager/    # 账号管理服务 (端口: 8082)
├── rule-engine/        # 规则引擎服务 (端口: 8083)
├── data-cleanup/       # 数据清理服务 (端口: 8084)
├── monitor-alert/      # 监控告警服务 (端口: 8085)
├── shared/             # 共享代码库
│   ├── config/         # 配置管理
│   ├── database/       # 数据库连接
│   ├── errors/         # 错误定义
│   ├── response/       # 响应处理
│   └── utils/          # 工具函数
├── sql/                # 数据库脚本
├── docs/               # 文档
└── deploy/             # 部署配置
```

## 核心特性

### 1. 异步邮件处理架构
- 生产者-消费者模式，通过外部延时任务服务实现异步处理
- 服务异常时不影响任务接收，保证高可用性
- 支持任务优先级和延时发送

### 2. 动态发件账号池管理
- 支持多平台邮件账号管理（Gmail、Outlook、企业邮箱等）
- 智能负载均衡和故障切换
- 账号状态自动管理和恢复策略

### 3. 智能错误处理规则引擎
- 可配置的错误处理规则
- 自适应账号状态管理
- 域名黑名单自动维护

### 4. 全面监控告警
- Prometheus 指标收集
- 自定义告警规则
- 多种通知方式（邮件、短信、钉钉等）

### 5. 数据生命周期管理
- 可配置的数据保留策略
- 自动数据清理和归档
- 数据导出功能

## 快速开始

### 环境要求
- Go 1.21+
- MySQL 8.0+
- Redis 6.0+
- goctl 工具

### 安装依赖
```bash
go mod tidy
```

### 数据库初始化
```bash
# 创建数据库
mysql -u root -p < sql/create_database.sql

# 创建表结构
mysql -u root -p email_service < sql/create_tables.sql

# 插入初始数据
mysql -u root -p email_service < sql/init_data.sql
```

### 启动服务

1. 启动邮件API服务
```bash
cd email-api
go run emailapi.go -f etc/emailapi.yaml
```

2. 启动邮件消费服务
```bash
cd email-consumer
go run emailconsumer.go -f etc/emailconsumer.yaml
```

3. 启动账号管理服务
```bash
cd account-manager
go run accountmanager.go -f etc/accountmanager.yaml
```

4. 启动规则引擎服务
```bash
cd rule-engine
go run ruleengine.go -f etc/ruleengine.yaml
```

5. 启动数据清理服务
```bash
cd data-cleanup
go run datacleanup.go -f etc/datacleanup.yaml
```

6. 启动监控告警服务
```bash
cd monitor-alert
go run monitoralert.go -f etc/monitoralert.yaml
```

## API 文档

### 邮件发送 API
```bash
# 发送邮件
curl -X POST http://localhost:8080/api/v1/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["user@example.com"],
    "subject": "测试邮件",
    "content": "这是一封测试邮件",
    "content_type": "html"
  }'

# 查询任务状态
curl http://localhost:8080/api/v1/email/task/{task_id}
```

### 账号管理 API
```bash
# 创建邮件账号
curl -X POST http://localhost:8082/api/v1/account \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gmail账号1",
    "platform": "gmail",
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "user@gmail.com",
    "password": "app_password"
  }'

# 获取账号列表
curl -X POST http://localhost:8082/api/v1/account/list \
  -H "Content-Type: application/json" \
  -d '{"page": 1, "page_size": 10}'
```

## 配置说明

### 数据库配置
```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: your_password
  database: email_service
  max_open_conns: 100
  max_idle_conns: 10
  max_lifetime: 3600
```

### Redis配置
```yaml
redis:
  host: localhost
  port: 6379
  password: ""
  db: 0
```

### 延时任务服务配置
```yaml
delay_task:
  base_url: http://localhost:8090
  timeout: 30
  api_key: your_api_key
```

## 监控指标

系统提供丰富的监控指标，可通过 Prometheus 收集：

- `email_send_total`: 邮件发送总数
- `email_send_duration_seconds`: 邮件发送耗时
- `email_send_success_rate`: 邮件发送成功率
- `email_accounts_total`: 邮件账号总数
- `email_queue_pending_total`: 待处理任务数

访问监控指标：
```bash
curl http://localhost:8085/api/v1/metrics
```

## 开发指南

### 添加新的API接口
1. 在对应的 `.api` 文件中定义接口
2. 使用 `goctl api go` 重新生成代码
3. 实现 handler 和 logic 层代码
4. 添加单元测试

### 添加新的监控指标
1. 在 `monitor-alert` 服务中定义指标
2. 在相关服务中记录指标数据
3. 配置 Prometheus 收集规则
4. 添加 Grafana 仪表板

### 添加新的错误处理规则
1. 在 `rule-engine` 服务中定义规则
2. 实现规则匹配逻辑
3. 配置规则动作处理
4. 测试规则执行效果

## 部署

### Docker 部署
```bash
# 构建镜像
docker build -t email-service .

# 运行容器
docker-compose up -d
```

### Kubernetes 部署
```bash
# 应用配置
kubectl apply -f deploy/k8s/
```

## 测试

### 运行单元测试
```bash
go test ./...
```

### 运行集成测试
```bash
go test -tags=integration ./...
```

### 性能测试
```bash
go test -bench=. ./...
```

## 贡献指南

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 许可证

MIT License

## 联系方式

- 邮箱: email-service@example.com
- 文档: https://docs.example.com/email-service
- 问题反馈: https://github.com/example/email-service/issues
