# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

这是 JCSK（Java Cloud Service Kit）项目的部署配置仓库，主要包含基于 Docker Compose 的微服务基础设施部署配置。

## 架构概览

项目采用微服务架构，包含以下核心服务：

### 核心服务
- **message-center**: 消息中心服务，提供消息队列管理、Topic 管理、消费者管理功能
- **task-center**: 任务中心服务，提供延时任务调度、任务执行管理功能

### 基础设施
- **MySQL**: 主数据库，存储所有业务数据
- **Redis**: 缓存服务
- **Nginx**: API 网关和反向代理（传统网关）
- **Apache APISIX**: 现代化 API 网关，支持插件化架构
- **Prometheus + Grafana**: 监控体系
- **InfluxDB**: 时序数据库，用于精细化监控数据存储

### 分布式追踪系统
- **Jaeger**: 分布式链路追踪系统，提供请求链路可视化
- **Zipkin**: 备选的分布式追踪解决方案
- **SkyWalking**: APM 系统，提供应用性能监控和链路追踪

### 消息队列
- **RabbitMQ**: 企业级消息队列，支持多种消息模式

### 配置管理
- **Nacos**: 配置中心和服务发现，支持动态配置管理
- **ETCD**: 分布式键值存储，用于 APISIX 配置管理

### 文档管理
- **Swagger UI**: API 文档界面，提供交互式 API 文档

### 数据库架构
项目使用统一的 MySQL 数据库 `jcsk_db`，包含以下主要表结构：

#### 消息中心相关表
- `topics`: Topic管理表
- `consumers`: 消费者管理表  
- `messages`: 消息记录表
- `consume_records`: 消费记录表

#### 任务中心相关表
- `tasks`: 延时任务表
- `task_executions`: 任务执行记录表

## 常用命令

### 环境管理
```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看服务日志
docker-compose logs -f [service_name]

# 停止所有服务
docker-compose down

# 重启服务
docker-compose restart [service_name]

# 删除所有数据（包含数据卷）
docker-compose down -v
```

### 数据库操作
```bash
# 连接到 MySQL
docker-compose exec mysql mysql -u root -proot123 jcsk_db

# 连接到 Redis
docker-compose exec redis redis-cli -a redis123

# 备份数据库
docker-compose exec mysql mysqldump -u root -proot123 jcsk_db > backup.sql

# 恢复数据库
docker-compose exec -T mysql mysql -u root -proot123 jcsk_db < backup.sql

# Redis 数据操作
docker-compose exec redis redis-cli -a redis123 --rdb /data/dump.rdb
```

### 服务访问地址

#### 核心服务管理界面
- **Nacos**: http://localhost:8848/nacos (nacos/nacos)
- **RabbitMQ**: http://localhost:15672 (admin/admin123)
- **APISIX Dashboard**: http://localhost:9000 (admin/admin)
- **Swagger UI**: http://localhost:8081

#### 监控系统
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/admin123)
- **InfluxDB**: http://localhost:8086 (admin/admin123456)

#### 分布式追踪
- **Jaeger UI**: http://localhost:16686
- **Zipkin UI**: http://localhost:9411
- **SkyWalking UI**: http://localhost:8080

## API 路由规则

项目提供两套 API 网关：

### APISIX 网关 (推荐，现代化网关)
**访问地址**: http://localhost:9080

#### 消息中心 API
- `/api/v1/message/*` → message-center 服务
- `/api/v1/topic/*` → message-center 服务  
- `/api/v1/consumer/*` → message-center 服务
- `/api/v1/stats/*` → message-center 服务

#### 任务中心 API
- `/api/v1/task/*` → task-center 服务
- `/api/v1/callback/*` → task-center 服务

**特性**:
- 支持插件化架构
- 内置监控指标收集
- 自动健康检查
- CORS 支持
- 动态路由配置

### Nginx 网关 (传统网关)
**访问地址**: http://localhost:80

#### 消息中心 API
- `/api/v1/message/` → message-center 服务
- `/api/v1/topic/` → message-center 服务  
- `/api/v1/consumer/` → message-center 服务
- `/api/v1/stats/` → message-center 服务

#### 任务中心 API
- `/api/v1/task/` → task-center 服务
- `/api/v1/callback/` → task-center 服务

#### 健康检查
- `/health` → Nginx 健康检查
- `/api/v1/health/message` → message-center 健康检查
- `/api/v1/health/task` → task-center 健康检查

## 服务端口分配

### 数据库
- **MySQL**: 3306
- **Redis**: 6379  
- **InfluxDB**: 8086

### 网关
- **Nginx**: 80
- **APISIX**: 9080 (Gateway), 9180 (Admin), 9443 (HTTPS)
- **APISIX Dashboard**: 9000

### 监控系统
- **Prometheus**: 9090
- **Grafana**: 3000

### 分布式追踪
- **Jaeger**: 16686 (UI), 14268 (HTTP), 14250 (gRPC), 6831/6832 (UDP)
- **Zipkin**: 9411
- **SkyWalking OAP**: 11800 (gRPC), 12800 (HTTP)
- **SkyWalking UI**: 8080

### 消息队列
- **RabbitMQ**: 5672 (AMQP), 15672 (Management), 15692 (Metrics)

### 配置中心
- **Nacos**: 8848 (HTTP), 9848/9849 (gRPC)
- **ETCD**: 2379, 2380

### 文档
- **Swagger UI**: 8081

### 业务服务
- **message-center**: 8888 (容器内部)
- **task-center**: 8889 (容器内部)

## 网络和数据卷

### 网络
- `jcsk-network`: Bridge 网络，连接所有服务

### 数据卷
- `mysql_data`: MySQL 数据持久化
- `redis_data`: Redis 数据持久化
- `prometheus_data`: Prometheus 数据持久化
- `grafana_data`: Grafana 配置和数据持久化
- `skywalking_data`: SkyWalking 数据持久化
- `rabbitmq_data`: RabbitMQ 数据持久化
- `nacos_data`: Nacos 数据持久化
- `nacos_logs`: Nacos 日志持久化
- `etcd_data`: ETCD 数据持久化
- `influxdb_data`: InfluxDB 数据持久化
- `influxdb_config`: InfluxDB 配置持久化

## 配置文件位置

- **Nginx 配置**: `./docker/nginx/`
- **MySQL 配置**: `./docker/mysql/`
- **Redis 配置**: `./docker/redis/`
- **Prometheus 配置**: `./docker/prometheus/`
- **APISIX 配置**: `./docker/apisix/`
- **RabbitMQ 配置**: `./docker/rabbitmq/`
- **Swagger 文档**: `./docker/swagger/`

## 开发注意事项

1. **部署架构**: 该仓库仅包含部署配置，实际的应用代码在独立的 message-center 和 task-center 仓库中
2. **数据库**: 数据库初始化脚本包含完整的表结构和示例数据，Nacos 需要在 MySQL 中创建 `nacos_config` 数据库
3. **健康检查**: 所有服务都配置了健康检查机制，确保服务可用性
4. **监控体系**: 完整的监控和追踪系统已预配置，支持多种监控方案
5. **网关选择**: 推荐使用 APISIX 作为主要网关，Nginx 作为备选方案
6. **服务发现**: Nacos 提供服务注册与发现功能，应用服务需要集成 Nacos 客户端
7. **链路追踪**: 提供三种链路追踪方案（Jaeger、Zipkin、SkyWalking），可根据需要选择
8. **消息队列**: RabbitMQ 已配置管理界面，支持多种消息模式
9. **配置管理**: Nacos 支持动态配置管理，应用可通过 Nacos 获取配置
10. **文档管理**: Swagger UI 提供 API 文档展示，需要各服务提供 OpenAPI 规范文档

## 微服务集成指南

### 服务注册与发现
应用服务需要集成 Nacos 客户端，配置如下：
- Nacos 服务器地址: `localhost:8848`
- 命名空间: `public` (默认)
- 分组: `DEFAULT_GROUP` (默认)

### 链路追踪集成
根据选择的追踪系统，在应用中集成相应的客户端：
- **Jaeger**: 配置 Jaeger Agent 地址 `localhost:6831`
- **Zipkin**: 配置 Zipkin 地址 `http://localhost:9411`
- **SkyWalking**: 配置 OAP 地址 `localhost:11800`

### 监控指标
应用应暴露 Prometheus 指标端点，Prometheus 会自动采集：
- 指标路径: `/metrics`
- 采集间隔: 30秒

### 消息队列使用
RabbitMQ 连接配置：
- 主机: `localhost:5672`
- 用户名/密码: `admin/admin123`
- 虚拟主机: `/`

### Redis 缓存使用
Redis 连接配置：
- 主机: `localhost:6379`
- 密码: `redis123`
- 数据库: `0` (默认)