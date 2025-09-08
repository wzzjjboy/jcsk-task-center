# 回调任务系统部署指南

## 概述

本文档描述了如何部署回调任务系统，支持Docker和Kubernetes两种部署方式。

## 系统要求

### 基础要求
- Go 1.21+
- MySQL 8.0+
- Redis 6.0+

### Docker部署要求
- Docker 20.10+
- Docker Compose 2.0+

### Kubernetes部署要求
- Kubernetes 1.20+
- kubectl 配置正确

## 快速开始

### 使用部署脚本

```bash
# 开发环境Docker部署
./scripts/deploy.sh -e dev -m docker

# 生产环境Docker部署
./scripts/deploy.sh -e prod -m docker

# Kubernetes部署
./scripts/deploy.sh -e prod -m k8s
```

## Docker部署

### 1. 开发环境部署

```bash
# 启动开发环境
docker-compose -f docker-compose.dev.yml up -d

# 查看日志
docker-compose -f docker-compose.dev.yml logs -f callback-task-system-dev
```

开发环境包含：
- 回调任务系统 (端口: 8888)
- MySQL (端口: 3307)
- Redis (端口: 6380)
- Prometheus (端口: 9091)
- Grafana (端口: 3001)
- phpMyAdmin (端口: 8080)
- Redis Commander (端口: 8081)

### 2. 生产环境部署

```bash
# 启动生产环境
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f callback-task-system
```

生产环境包含：
- 回调任务系统 (端口: 8888)
- MySQL (端口: 3306)
- Redis (端口: 6379)
- Prometheus (端口: 9090)
- Grafana (端口: 3000)
- Nginx (端口: 80/443)

## Kubernetes部署

### 1. 准备工作

```bash
# 创建命名空间
kubectl apply -f k8s/namespace.yaml

# 应用配置
kubectl apply -f k8s/configmap.yaml
```

### 2. 部署应用

```bash
# 部署所有组件
kubectl apply -f k8s/

# 查看部署状态
kubectl get pods -n callback-task-system

# 查看服务
kubectl get svc -n callback-task-system
```

## 配置管理

### 1. 数据库配置

```yaml
Database:
  Driver: mysql
  DSN: "user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local"
  MaxOpenConns: 100
  MaxIdleConns: 10
```

### 2. Redis配置

```yaml
Redis:
  Addr: "host:port"
  Password: ""
  DB: 0
  PoolSize: 10
```

### 3. 监控配置

```yaml
Metrics:
  Enabled: true
  Path: /metrics
  UpdateInterval: 30s
```

### 4. 告警配置

```yaml
Alert:
  Enabled: true
  Email:
    SMTPHost: smtp.example.com
    SMTPPort: 587
    Username: alert@example.com
    Password: your-password
  DingTalk:
    WebhookURL: https://oapi.dingtalk.com/robot/send?access_token=xxx
    Secret: your-secret
```

## 健康检查

### 1. 应用健康检查

```bash
# 检查应用状态
curl http://localhost:8888/api/v1/health

# 检查指标
curl http://localhost:8888/api/v1/metrics
```

### 2. 数据库连接检查

```bash
# MySQL连接测试
mysql -h localhost -P 3306 -u callback_user -p callback_task_system

# Redis连接测试
redis-cli -h localhost -p 6379 ping
```

## 故障排查

### 1. 常见问题

#### 应用启动失败
- 检查配置文件是否正确
- 检查数据库连接
- 查看应用日志

#### 数据库连接失败
- 检查数据库服务状态
- 验证连接参数
- 检查网络连通性

#### Redis连接失败
- 检查Redis服务状态
- 验证连接参数
- 检查防火墙设置

### 2. 日志查看

```bash
# Docker环境
docker-compose logs -f callback-task-system

# Kubernetes环境
kubectl logs -f deployment/callback-task-system -n callback-task-system
```

### 3. 性能监控

访问Grafana仪表板：
- 开发环境: http://localhost:3001
- 生产环境: http://localhost:3000
- 默认账号: admin/admin123456

## 备份与恢复

### 1. 数据备份

```bash
# MySQL备份
docker exec mysql-container mysqldump -u root -p callback_task_system > backup.sql

# Redis备份
docker exec redis-container redis-cli BGSAVE
```

### 2. 数据恢复

```bash
# MySQL恢复
docker exec -i mysql-container mysql -u root -p callback_task_system < backup.sql

# Redis恢复
docker cp dump.rdb redis-container:/data/
docker restart redis-container
```

## 升级指南

### 1. 应用升级

```bash
# 停止服务
docker-compose down

# 拉取新镜像
docker-compose pull

# 启动服务
docker-compose up -d
```

### 2. 数据库迁移

```bash
# 运行迁移脚本
./bin/callback-task-system migrate -f etc/callbacktasksystemapi.yaml
```

## 安全建议

1. 使用强密码
2. 启用TLS/SSL
3. 配置防火墙
4. 定期更新依赖
5. 监控异常访问
6. 定期备份数据
