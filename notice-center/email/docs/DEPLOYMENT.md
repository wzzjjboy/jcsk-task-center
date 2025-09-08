# 邮件服务系统部署指南

## 概述

本文档介绍如何部署邮件服务系统，包括本地开发环境、Docker容器化部署和Kubernetes集群部署。

## 系统要求

### 最低配置
- CPU: 2核
- 内存: 4GB
- 存储: 20GB
- 操作系统: Linux/macOS/Windows

### 推荐配置
- CPU: 4核
- 内存: 8GB
- 存储: 100GB SSD
- 操作系统: Linux (Ubuntu 20.04+/CentOS 8+)

## 依赖服务

- **MySQL 8.0+**: 主数据库
- **Redis 6.0+**: 缓存和会话存储
- **Go 1.21+**: 编译环境（开发时需要）

## 部署方式

### 1. 本地开发部署

#### 1.1 环境准备

```bash
# 安装Go 1.21+
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 安装MySQL
sudo apt update
sudo apt install mysql-server

# 安装Redis
sudo apt install redis-server

# 启动服务
sudo systemctl start mysql
sudo systemctl start redis-server
```

#### 1.2 数据库初始化

```bash
# 登录MySQL
mysql -u root -p

# 创建数据库和用户
CREATE DATABASE email_service CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'email_user'@'localhost' IDENTIFIED BY 'email_password';
GRANT ALL PRIVILEGES ON email_service.* TO 'email_user'@'localhost';
FLUSH PRIVILEGES;

# 导入表结构
mysql -u email_user -p email_service < sql/schema.sql
```

#### 1.3 配置文件

编辑 `email-service/etc/emailservice.yaml`:

```yaml
Name: EmailService
Host: 0.0.0.0
Port: 8080

Database:
  Host: localhost
  Port: 3306
  User: email_user
  Password: email_password
  Database: email_service
  MaxOpenConns: 100
  MaxIdleConns: 10
  MaxLifetime: 3600

Redis:
  Host: localhost
  Port: 6379
  Password: ""
  DB: 0

Email:
  DefaultTimeout: 30
  MaxRetries: 3
  RetryInterval: 60

Log:
  Level: info
  Encoding: json
  OutputPath: stdout
```

#### 1.4 编译和运行

```bash
# 进入项目目录
cd email-service

# 下载依赖
go mod tidy

# 编译
go build -o emailservice .

# 运行
./emailservice -f etc/emailservice.yaml
```

### 2. Docker容器化部署

#### 2.1 使用Docker Compose（推荐）

```bash
# 克隆项目
git clone <repository-url>
cd email-service

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f email-service
```

#### 2.2 单独使用Docker

```bash
# 构建镜像
docker build -t email-service:latest .

# 运行容器
docker run -d \
  --name email-service \
  -p 8080:8080 \
  -v $(pwd)/etc:/app/etc \
  -v $(pwd)/logs:/app/logs \
  email-service:latest
```

### 3. Kubernetes集群部署

#### 3.1 前置条件

- Kubernetes 1.20+
- kubectl 已配置
- 集群已安装 Ingress Controller
- 可选：Helm 3.0+

#### 3.2 创建命名空间

```bash
kubectl apply -f k8s/deployment.yaml
```

#### 3.3 部署数据库

```bash
# 部署MySQL
kubectl apply -f k8s/mysql.yaml

# 部署Redis
kubectl apply -f k8s/redis.yaml

# 等待数据库就绪
kubectl wait --for=condition=ready pod -l app=mysql -n email-system --timeout=300s
```

#### 3.4 部署应用

```bash
# 部署邮件服务
kubectl apply -f k8s/deployment.yaml

# 检查部署状态
kubectl get pods -n email-system
kubectl get services -n email-system
kubectl get ingress -n email-system
```

#### 3.5 配置域名

更新 DNS 记录，将域名指向 Ingress Controller 的外部IP：

```bash
# 获取Ingress外部IP
kubectl get ingress email-service-ingress -n email-system
```

## 配置说明

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `TZ` | 时区 | `Asia/Shanghai` |
| `DATABASE_HOST` | 数据库主机 | `localhost` |
| `DATABASE_PASSWORD` | 数据库密码 | - |
| `REDIS_HOST` | Redis主机 | `localhost` |

### 配置文件详解

```yaml
# 服务基础配置
Name: EmailService          # 服务名称
Host: 0.0.0.0              # 监听地址
Port: 8080                 # 监听端口

# 数据库配置
Database:
  Host: localhost          # 数据库主机
  Port: 3306              # 数据库端口
  User: email_user        # 数据库用户
  Password: password      # 数据库密码
  Database: email_service # 数据库名
  MaxOpenConns: 100       # 最大连接数
  MaxIdleConns: 10        # 最大空闲连接数
  MaxLifetime: 3600       # 连接最大生存时间(秒)

# Redis配置
Redis:
  Host: localhost         # Redis主机
  Port: 6379             # Redis端口
  Password: ""           # Redis密码
  DB: 0                  # Redis数据库编号

# 邮件发送配置
Email:
  DefaultTimeout: 30     # 默认超时时间(秒)
  MaxRetries: 3         # 最大重试次数
  RetryInterval: 60     # 重试间隔(秒)

# 日志配置
Log:
  Level: info           # 日志级别: debug/info/warn/error
  Encoding: json        # 日志格式: json/console
  OutputPath: stdout    # 输出路径: stdout/文件路径
  MaxSize: 100         # 单个日志文件最大大小(MB)
  MaxBackups: 5        # 保留的日志文件数量
  MaxAge: 30           # 日志文件保留天数
```

## 监控和日志

### 1. 健康检查

```bash
# 检查服务健康状态
curl http://localhost:8080/api/v1/health
```

### 2. 日志查看

```bash
# Docker方式
docker logs -f email-service

# Kubernetes方式
kubectl logs -f deployment/email-service -n email-system

# 本地部署
tail -f logs/emailservice.log
```

### 3. 监控指标

访问 `http://localhost:8080/metrics` 查看Prometheus格式的监控指标。

### 4. Grafana仪表板

如果使用Docker Compose部署，可以访问 `http://localhost:3000` 查看Grafana仪表板：
- 用户名: admin
- 密码: admin

## 性能调优

### 1. 数据库优化

```sql
-- 创建索引
CREATE INDEX idx_email_tasks_status ON email_tasks(status);
CREATE INDEX idx_email_tasks_created_at ON email_tasks(created_at);
CREATE INDEX idx_email_accounts_platform ON email_accounts(platform);

-- 配置参数
SET GLOBAL innodb_buffer_pool_size = 2G;
SET GLOBAL max_connections = 1000;
```

### 2. 应用优化

```yaml
# 增加数据库连接池
Database:
  MaxOpenConns: 200
  MaxIdleConns: 50

# 调整日志级别
Log:
  Level: warn
```

### 3. 系统优化

```bash
# 增加文件描述符限制
echo "* soft nofile 65536" >> /etc/security/limits.conf
echo "* hard nofile 65536" >> /etc/security/limits.conf

# 优化内核参数
echo "net.core.somaxconn = 65535" >> /etc/sysctl.conf
sysctl -p
```

## 安全配置

### 1. 数据库安全

```bash
# 设置强密码
ALTER USER 'email_user'@'localhost' IDENTIFIED BY 'StrongPassword123!';

# 限制访问IP
CREATE USER 'email_user'@'10.0.0.%' IDENTIFIED BY 'StrongPassword123!';
```

### 2. 网络安全

```bash
# 配置防火墙
ufw allow 8080/tcp
ufw allow from 10.0.0.0/8 to any port 3306
ufw enable
```

### 3. SSL/TLS配置

```yaml
# 启用HTTPS
RestConf:
  CertFile: /etc/ssl/certs/server.crt
  KeyFile: /etc/ssl/private/server.key
```

## 故障排除

### 1. 常见问题

**问题**: 服务启动失败
```bash
# 检查配置文件
./emailservice -f etc/emailservice.yaml -test

# 检查端口占用
netstat -tlnp | grep 8080
```

**问题**: 数据库连接失败
```bash
# 测试数据库连接
mysql -h localhost -u email_user -p email_service

# 检查数据库状态
systemctl status mysql
```

**问题**: Redis连接失败
```bash
# 测试Redis连接
redis-cli ping

# 检查Redis状态
systemctl status redis
```

### 2. 日志分析

```bash
# 查看错误日志
grep "ERROR" logs/emailservice.log

# 查看慢查询
grep "slow" logs/emailservice.log
```

## 备份和恢复

### 1. 数据库备份

```bash
# 备份数据库
mysqldump -u email_user -p email_service > backup_$(date +%Y%m%d).sql

# 恢复数据库
mysql -u email_user -p email_service < backup_20231201.sql
```

### 2. 配置备份

```bash
# 备份配置文件
tar -czf config_backup_$(date +%Y%m%d).tar.gz etc/
```

## 升级指南

### 1. 滚动升级（Kubernetes）

```bash
# 更新镜像
kubectl set image deployment/email-service email-service=email-service:v1.1.0 -n email-system

# 查看升级状态
kubectl rollout status deployment/email-service -n email-system
```

### 2. 蓝绿部署

```bash
# 部署新版本
kubectl apply -f k8s/deployment-v2.yaml

# 切换流量
kubectl patch service email-service -p '{"spec":{"selector":{"version":"v1.1.0"}}}'
```

## 联系支持

如遇到部署问题，请联系技术支持：
- 邮箱: support@example.com
- 文档: https://docs.example.com
- 问题反馈: https://github.com/example/email-service/issues
