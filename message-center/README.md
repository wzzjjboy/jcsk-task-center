# 消息中心系统

基于go-zero框架的通用消息中心系统，支持多种队列驱动（RabbitMQ、Kafka、Redis），提供灵活的Topic管理和业务消费者回调机制，具备完善的监控和告警功能。

## 项目状态

当前已完成基础架构搭建，包括：

### ✅ 已完成任务

1. **创建完整的API协议文件**
   - 创建了 `message-center.api` 文件
   - 定义了消息生产、Topic管理、消费者管理、监控管理等所有接口
   - 包含完整的请求/响应结构定义和参数验证规则
   - 定义了统一的错误响应格式和通用数据结构

2. **使用goctl生成项目结构**
   - 使用 `goctl api go` 命令生成了标准的go-zero项目结构
   - 生成了handler、logic、svc等标准目录结构
   - 生成了基础的HTTP路由和中间件配置
   - 项目可以正常编译和运行

3. **创建数据库表结构**
   - 编写了完整的数据库DDL脚本（8个核心表）
   - 创建了必要的索引和外键约束
   - 编写了数据库迁移脚本和回滚脚本
   - 提供了数据库初始化工具

4. **使用goctl生成数据库模型**
   - 使用 `goctl model mysql` 命令生成了数据库模型文件
   - 生成了Topic、Consumer、Message等模型的CRUD操作
   - 生成了标准的数据访问层代码，支持缓存

5. **创建自定义目录结构**
   - 创建了driver目录存放队列驱动实现
   - 创建了internal/service目录存放业务服务
   - 创建了internal/monitor目录存放监控相关代码
   - 创建了internal/cleanup目录存放数据清理相关代码

## 项目结构

```
message-center/
├── bin/                          # 编译输出目录
├── driver/                       # 队列驱动层
│   ├── queue_driver.go          # 队列驱动接口定义
│   └── factory.go               # 队列驱动工厂
├── etc/                         # 配置文件
│   └── messagecenter.yaml       # 主配置文件
├── internal/                    # 内部代码
│   ├── cleanup/                 # 数据清理模块
│   │   └── cleanup.go          # 清理服务实现
│   ├── config/                  # 配置结构
│   ├── handler/                 # HTTP处理器
│   ├── logic/                   # 业务逻辑
│   ├── model/                   # 数据模型
│   ├── monitor/                 # 监控模块
│   │   └── monitor.go          # 监控服务实现
│   ├── service/                 # 业务服务
│   │   └── service.go          # 服务接口定义
│   ├── svc/                     # 服务上下文
│   └── types/                   # 类型定义
├── scripts/                     # 工具脚本
│   └── migrate.sh              # 数据库迁移脚本
├── sql/                         # 数据库相关
│   ├── migrations/              # 迁移文件
│   ├── schema.sql              # 完整表结构
│   ├── init.sql                # 初始化脚本
│   └── README.md               # 数据库文档
├── message-center.api           # API协议文件
├── messagecenter.go            # 主程序入口
└── README.md                   # 项目文档
```

## 核心特性

- **基于go-zero框架**: 使用成熟的微服务框架，提供高性能的HTTP服务
- **插件化队列驱动**: 支持RabbitMQ、Kafka、Redis等多种消息队列
- **1:N Topic-消费者关系**: 一个Topic可以关联多个业务消费者
- **智能重试机制**: 与第三方延时任务系统集成，实现可靠的重试
- **完善的监控**: 提供Prometheus格式的监控指标
- **自动化数据清理**: 支持配置化的历史数据清理

## 数据库设计

系统包含8个核心表：

1. **topics** - 消息主题配置表
2. **consumers** - 业务消费者配置表  
3. **messages** - 消息主体信息表
4. **message_logs** - 消息处理日志表
5. **message_process_status** - 消息处理状态跟踪表
6. **delay_tasks** - 延时重试任务记录表
7. **cleanup_configs** - 数据清理配置表
8. **cleanup_stats** - 清理统计表

详细的数据库设计请参考 [sql/README.md](sql/README.md)

## 快速开始

### 1. 编译项目

```bash
go build -o bin/messagecenter .
```

### 2. 初始化数据库

```bash
# 使用默认配置初始化数据库
./scripts/migrate.sh init

# 或使用自定义配置
DB_HOST=localhost DB_USER=root DB_PASSWORD=mypass ./scripts/migrate.sh init
```

### 3. 启动服务

```bash
./bin/messagecenter -f etc/messagecenter.yaml
```

服务将在 `http://localhost:8888` 启动

## API接口

### 消息生产
- `POST /api/v1/messages` - 发布消息

### Topic管理
- `POST /api/v1/topics` - 创建Topic
- `GET /api/v1/topics` - 获取Topic列表
- `GET /api/v1/topics/:id` - 获取Topic详情
- `PUT /api/v1/topics/:id` - 更新Topic
- `DELETE /api/v1/topics/:id` - 删除Topic

### 消费者管理
- `POST /api/v1/consumers` - 注册消费者
- `GET /api/v1/consumers` - 获取消费者列表
- `GET /api/v1/consumers/:id` - 获取消费者详情
- `PUT /api/v1/consumers/:id` - 更新消费者
- `DELETE /api/v1/consumers/:id` - 注销消费者
- `GET /api/v1/topics/:topic_id/consumers` - 获取Topic的消费者列表

### 监控管理
- `GET /api/v1/health` - 健康检查
- `GET /api/v1/metrics` - 获取监控指标
- `POST /api/v1/retry/callback` - 重试回调接口

### 数据清理管理
- `GET /api/v1/cleanup/configs` - 获取清理配置
- `PUT /api/v1/cleanup/configs` - 更新清理配置
- `POST /api/v1/cleanup/trigger` - 手动触发清理
- `GET /api/v1/cleanup/stats` - 获取清理统计

## 下一步计划

根据任务文档，接下来需要实现：

1. **队列驱动层实现** - 实现RabbitMQ、Kafka、Redis驱动
2. **Topic管理服务实现** - 实现Topic CRUD操作和消费者管理
3. **消息生产服务实现** - 实现消息发布功能和监控
4. **消息消费服务实现** - 实现消息消费和回调机制
5. **重试机制实现** - 实现延时任务管理和重试回调
6. **监控和告警系统实现** - 实现指标收集和告警
7. **数据清理服务实现** - 实现定时清理和管理
8. **HTTP API接口实现** - 完善所有API接口的业务逻辑
9. **配置管理和部署准备** - 完善配置和部署文件
10. **测试和优化** - 集成测试、性能测试和优化

## 技术栈

- **框架**: go-zero v1.9.0
- **数据库**: MySQL 8.0+
- **缓存**: Redis
- **消息队列**: RabbitMQ / Kafka / Redis Stream
- **监控**: Prometheus
- **语言**: Go 1.24+

## 贡献

请参考项目的需求文档和设计文档：
- [需求文档](.kiro/specs/message-center/requirements.md)
- [设计文档](.kiro/specs/message-center/design.md)
- [任务文档](.kiro/specs/message-center/tasks.md)
