# JCSK 微服务凭证手册

> 🔐 包含所有服务的访问凭证、端口信息和管理界面地址

## 📋 快速索引

| 服务 | 管理界面 | 端口 | 用户名 | 密码 |
|------|----------|------|--------|------|
| MySQL | - | 3306 | root | root123 |
| Redis | - | 6379 | - | redis123 |
| Nacos | :8848/nacos | 8848 | nacos | nacos |
| RabbitMQ | :15672 | 5672/15672 | admin | admin123 |
| APISIX Dashboard | :9000 | 9000 | admin | admin |
| Grafana | :3000 | 3000 | admin | admin123 |
| InfluxDB | :8086 | 8086 | admin | admin123456 |

---

## 🗄️ 数据库服务

### MySQL 数据库
```yaml
主机: localhost
端口: 3306
数据库: jcsk_db
用户名: root
密码: root123
业务用户: jcsk_user
业务密码: jcsk_pass
```

**连接字符串示例:**
```
jdbc:mysql://localhost:3306/jcsk_db?useSSL=false&allowPublicKeyRetrieval=true&serverTimezone=Asia/Shanghai
```

**Docker 连接命令:**
```bash
docker-compose exec mysql mysql -u root -proot123 jcsk_db
```

### Redis 缓存
```yaml
主机: localhost
端口: 6379
密码: redis123
数据库: 0 (默认)
```

**连接字符串示例:**
```
redis://:redis123@localhost:6379/0
```

**测试连接:**
```bash
# 使用密码连接
docker-compose exec redis redis-cli -a redis123 ping

# 或者先连接再认证
docker-compose exec redis redis-cli
127.0.0.1:6379> AUTH redis123
127.0.0.1:6379> PING
```

**应用配置示例:**
```yaml
# Spring Boot
spring.redis.host=localhost
spring.redis.port=6379
spring.redis.password=redis123
spring.redis.database=0

# Node.js
const redis = require('redis');
const client = redis.createClient({
  host: 'localhost',
  port: 6379,
  password: 'redis123'
});
```

### InfluxDB 时序数据库
```yaml
管理界面: http://localhost:8086
端口: 8086
用户名: admin
密码: admin123456
组织: jcsk
存储桶: metrics
Token: jcsk-super-secret-auth-token
```

**连接配置:**
```yaml
url: http://localhost:8086
token: jcsk-super-secret-auth-token
org: jcsk
bucket: metrics
```

---

## 🌐 API 网关

### APISIX (推荐网关)
```yaml
网关地址: http://localhost:9080
管理API: http://localhost:9180
HTTPS网关: https://localhost:9443
管理界面: http://localhost:9000
```

**APISIX Dashboard 登录:**
- 用户名: `admin`
- 密码: `admin`

**Admin API 密钥:**
```yaml
密钥名称: admin
API Key: edd1c9f034335f136f87ad84b625c8f1
角色: admin
```

**API 调用示例:**
```bash
# 获取路由列表
curl -H "X-API-KEY: edd1c9f034335f136f87ad84b625c8f1" \
     http://localhost:9180/apisix/admin/routes
```

### Nginx (传统网关)
```yaml
网关地址: http://localhost:80
健康检查: http://localhost:80/health
配置文件: ./docker/nginx/conf.d/jcsk.conf
```

---

## 🔧 配置中心与服务发现

### Nacos
```yaml
管理界面: http://localhost:8848/nacos
服务端口: 8848 (HTTP)
gRPC端口: 9848, 9849
用户名: nacos
密码: nacos
```

**服务注册配置:**
```yaml
server-addr: localhost:8848
namespace: public
group: DEFAULT_GROUP
```

**配置管理 API:**
```bash
# 获取配置
curl "http://localhost:8848/nacos/v1/cs/configs?dataId=example&group=DEFAULT_GROUP"

# 发布配置
curl -X POST "http://localhost:8848/nacos/v1/cs/configs" \
     -d "dataId=example&group=DEFAULT_GROUP&content=key=value"
```

**认证配置:**
```yaml
认证开关: true
Token: SecretKey012345678901234567890123456789012345678901234567890123456789
身份标识: serverIdentity
身份值: security
```

---

## 📨 消息队列

### RabbitMQ
```yaml
管理界面: http://localhost:15672
AMQP端口: 5672
管理端口: 15672
Metrics端口: 15692
用户名: admin
密码: admin123
虚拟主机: /
```

**连接字符串:**
```
amqp://admin:admin123@localhost:5672/
```

**管理 API 示例:**
```bash
# 获取队列列表
curl -u admin:admin123 http://localhost:15672/api/queues

# 创建队列
curl -u admin:admin123 -X PUT \
     -H "Content-Type: application/json" \
     -d '{"durable":true}' \
     http://localhost:15672/api/queues/%2F/test-queue
```

---

## 📊 监控系统

### Prometheus
```yaml
管理界面: http://localhost:9090
端口: 9090
配置文件: ./docker/prometheus/prometheus.yml
数据保留: 200小时
```

**常用查询:**
```promql
# CPU 使用率
rate(cpu_usage_total[5m])

# 内存使用率
(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) / node_memory_MemTotal_bytes
```

### Grafana
```yaml
管理界面: http://localhost:3000
端口: 3000
用户名: admin
密码: admin123
```

**默认数据源配置:**
- Prometheus: `http://prometheus:9090`
- InfluxDB: `http://influxdb:8086`

---

## 🔍 分布式链路追踪

### Jaeger (推荐)
```yaml
管理界面: http://localhost:16686
Collector HTTP: 14268
Collector gRPC: 14250
Agent UDP: 6831, 6832
```

**客户端配置:**
```yaml
jaeger:
  endpoint: http://localhost:14268/api/traces
  agent-host: localhost
  agent-port: 6831
```

### Zipkin
```yaml
管理界面: http://localhost:9411
API端点: http://localhost:9411/api/v2/spans
健康检查: http://localhost:9411/health
```

### SkyWalking
```yaml
管理界面: http://localhost:8080
OAP gRPC: 11800
OAP HTTP: 12800
```

**Agent 配置:**
```yaml
collector.backend_service: localhost:11800
agent.service_name: your-service-name
```

---

## 📝 文档管理

### Swagger UI
```yaml
管理界面: http://localhost:8081
文档目录: ./docker/swagger/
API文档: http://localhost:8081/docs/api-docs.json
```

---

## 🔒 ETCD (APISIX 配置存储)

### ETCD
```yaml
客户端端口: 2379
对等端口: 2380
认证: 关闭 (开发环境)
```

**客户端操作:**
```bash
# 查看 APISIX 配置
docker-compose exec etcd etcdctl get /apisix --prefix

# 健康检查
docker-compose exec etcd etcdctl endpoint health
```

---

## 🚀 业务服务

### Message Center (消息中心)
```yaml
容器端口: 8888
健康检查: /health
API前缀: /api/v1/message/, /api/v1/topic/, /api/v1/consumer/, /api/v1/stats/
```

### Task Center (任务中心)
```yaml
容器端口: 8889
健康检查: /health
API前缀: /api/v1/task/, /api/v1/callback/
```

---

## 🛠️ 开发环境快速启动

### 启动所有服务
```bash
# 启动基础设施
docker-compose up -d mysql redis nacos rabbitmq

# 启动监控系统
docker-compose up -d prometheus grafana influxdb

# 启动链路追踪 (选择一个)
docker-compose up -d jaeger
# 或 docker-compose up -d zipkin
# 或 docker-compose up -d skywalking-oap skywalking-ui

# 启动网关
docker-compose up -d apisix-dashboard apisix etcd nginx

# 启动文档服务
docker-compose up -d swagger-ui
```

### 服务健康检查
```bash
# 检查所有服务状态
docker-compose ps

# 检查特定服务日志
docker-compose logs -f [service-name]

# 检查网络连通性
docker-compose exec [service-name] ping [target-service]
```

---

## 🔐 安全注意事项

### 生产环境安全建议

1. **修改默认密码**: 所有服务的默认密码应在生产环境中修改
2. **网络隔离**: 使用防火墙限制端口访问
3. **HTTPS 配置**: 为所有管理界面配置 HTTPS
4. **认证授权**: 启用各服务的认证功能
5. **秘钥轮换**: 定期轮换 API 密钥和认证 Token

### 默认凭证汇总 (⚠️ 生产环境需修改)
```yaml
MySQL root: root123
Redis: redis123
RabbitMQ: admin/admin123
Nacos: nacos/nacos
APISIX Dashboard: admin/admin
Grafana: admin/admin123
InfluxDB: admin/admin123456
```

---

## 📞 故障排查

### 常见问题

**服务无法启动:**
```bash
# 检查端口占用
netstat -tulpn | grep [port]

# 检查容器日志
docker-compose logs [service-name]

# 重启特定服务
docker-compose restart [service-name]
```

**网络连接问题:**
```bash
# 检查网络
docker network ls
docker network inspect jcsk-deploy_jcsk-network

# 测试服务间连通性
docker-compose exec message-center ping mysql
```

**数据持久化问题:**
```bash
# 检查数据卷
docker volume ls
docker volume inspect [volume-name]
```

---

*📅 文档更新时间: 2025-09-13*
*🔄 请定期更新此文档以保持凭证信息的准确性*