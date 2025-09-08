#!/bin/bash

# 测试环境部署脚本
set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
DEPLOY_ENV="test"
APP_NAME="callback-task-system"
VERSION=$(date +%Y%m%d_%H%M%S)
DOCKER_REGISTRY="localhost:5000"  # 本地Docker registry
NAMESPACE="jcsk-test"

echo -e "${BLUE}🚀 部署到测试环境...${NC}"

# 检查依赖
check_dependencies() {
    echo -e "${YELLOW}📋 检查部署依赖...${NC}"
    
    # 检查Docker
    if ! command -v docker &> /dev/null; then
        echo -e "${RED}❌ Docker 未安装${NC}"
        exit 1
    fi
    
    # 检查docker-compose
    if ! command -v docker-compose &> /dev/null; then
        echo -e "${RED}❌ docker-compose 未安装${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ 依赖检查完成${NC}"
}

# 构建应用镜像
build_application() {
    echo -e "${YELLOW}🏗️  构建应用镜像...${NC}"
    
    # 创建Dockerfile
    cat > Dockerfile << EOF
# 多阶段构建
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o callbacktasksystemapi callbacktasksystemapi.go

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# 复制二进制文件和配置
COPY --from=builder /app/callbacktasksystemapi .
COPY --from=builder /app/etc ./etc

# 创建日志目录
RUN mkdir -p logs

# 设置时区
ENV TZ=Asia/Shanghai

EXPOSE 8888

CMD ["./callbacktasksystemapi", "-f", "etc/callbacktasksystemapi.yaml"]
EOF

    # 构建镜像
    docker build -t $APP_NAME:$VERSION .
    docker tag $APP_NAME:$VERSION $APP_NAME:latest
    
    echo -e "${GREEN}✅ 应用镜像构建完成: $APP_NAME:$VERSION${NC}"
}

# 创建测试环境配置
create_test_config() {
    echo -e "${YELLOW}⚙️  创建测试环境配置...${NC}"
    
    # 创建测试环境的docker-compose文件
    cat > docker-compose.test.yml << EOF
version: '3.8'

services:
  # MySQL 数据库
  mysql:
    image: mysql:8.0
    container_name: ${NAMESPACE}-mysql
    restart: unless-stopped
    environment:
      MYSQL_ROOT_PASSWORD: test_root_123
      MYSQL_DATABASE: jcsk_test_db
      MYSQL_USER: jcsk_test_user
      MYSQL_PASSWORD: jcsk_test_pass
    ports:
      - "3307:3306"  # 使用不同端口避免冲突
    volumes:
      - mysql_test_data:/var/lib/mysql
      - ./docker/mysql/conf:/etc/mysql/conf.d
    command: --default-authentication-plugin=mysql_native_password
    networks:
      - jcsk-test-network
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost", "-u", "root", "-ptest_root_123"]
      interval: 30s
      timeout: 10s
      retries: 5

  # Redis 缓存
  redis:
    image: redis:7-alpine
    container_name: ${NAMESPACE}-redis
    restart: unless-stopped
    ports:
      - "6380:6379"  # 使用不同端口避免冲突
    volumes:
      - redis_test_data:/data
      - ./docker/redis/redis.conf:/etc/redis/redis.conf
    command: redis-server /etc/redis/redis.conf
    networks:
      - jcsk-test-network
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 30s
      timeout: 10s
      retries: 5

  # 应用服务
  app:
    image: $APP_NAME:$VERSION
    container_name: ${NAMESPACE}-app
    restart: unless-stopped
    ports:
      - "8889:8888"  # 使用不同端口避免冲突
    environment:
      - ENV=test
      - LOG_LEVEL=info
    volumes:
      - ./etc/callbacktasksystemapi.test.yaml:/root/etc/callbacktasksystemapi.yaml
      - app_test_logs:/root/logs
    depends_on:
      mysql:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - jcsk-test-network
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8888/api/v1/health"]
      interval: 30s
      timeout: 10s
      retries: 5

  # Prometheus 监控
  prometheus:
    image: prom/prometheus:latest
    container_name: ${NAMESPACE}-prometheus
    restart: unless-stopped
    ports:
      - "9091:9090"  # 使用不同端口避免冲突
    volumes:
      - ./docker/prometheus/prometheus.test.yml:/etc/prometheus/prometheus.yml
      - prometheus_test_data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--storage.tsdb.retention.time=200h'
      - '--web.enable-lifecycle'
    networks:
      - jcsk-test-network

  # Grafana 可视化
  grafana:
    image: grafana/grafana:latest
    container_name: ${NAMESPACE}-grafana
    restart: unless-stopped
    ports:
      - "3001:3000"  # 使用不同端口避免冲突
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=test_admin_123
    volumes:
      - grafana_test_data:/var/lib/grafana
      - ./docker/grafana/provisioning:/etc/grafana/provisioning
      - ./docker/grafana/dashboards:/var/lib/grafana/dashboards
    depends_on:
      - prometheus
    networks:
      - jcsk-test-network

volumes:
  mysql_test_data:
    driver: local
  redis_test_data:
    driver: local
  app_test_logs:
    driver: local
  prometheus_test_data:
    driver: local
  grafana_test_data:
    driver: local

networks:
  jcsk-test-network:
    driver: bridge
EOF

    # 创建测试环境配置文件
    cat > etc/callbacktasksystemapi.test.yaml << EOF
Name: CallbackTaskSystemAPI
Host: 0.0.0.0
Port: 8888
Timeout: 30000

# 数据库配置
Database:
  driver: mysql
  dsn: "root:test_root_123@tcp(${NAMESPACE}-mysql:3306)/jcsk_test_db?charset=utf8mb4&parseTime=true&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime: 3600s
  conn_max_idle_time: 600s

# Redis配置
Redis:
  addr: "${NAMESPACE}-redis:6379"
  password: ""
  db: 0
  pool_size: 20
  min_idle_conns: 5
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s

# Asynq配置
Asynq:
  concurrency: 20
  queues:
    callback: 12
    default: 6
    low: 2
  retry_delay_func: "exponential"
  health_check_interval: 15s

# 调度器配置
Scheduler:
  retry_interval: 180    # 3分钟
  check_interval: 30     # 30秒
  monitor_interval: 300  # 5分钟
  max_concurrency: 20

# 监控配置
Metrics:
  enabled: true
  path: "/metrics"
  update_interval: 30s
  retention_period: 168h

# 告警配置
Alert:
  enabled: true
  providers:
    email:
      enabled: false
    dingtalk:
      enabled: false
  rules:
    - name: "high_failure_rate"
      metric: "task_failure_rate"
      threshold: 0.1
      operator: ">"
      duration: 300s
      severity: "warning"
      description: "任务失败率过高"

# 数据清理配置
Cleanup:
  enabled: true
  schedule: "0 2 * * *"
  task_retention_days: 7   # 测试环境保留7天
  log_retention_days: 3    # 日志保留3天
  metric_retention_days: 7
  batch_size: 1000
EOF

    echo -e "${GREEN}✅ 测试环境配置创建完成${NC}"
}

# 部署到测试环境
deploy_to_test() {
    echo -e "${YELLOW}🚀 部署到测试环境...${NC}"
    
    # 停止现有服务
    echo -e "${YELLOW}⏹️  停止现有服务...${NC}"
    docker-compose -f docker-compose.test.yml down 2>/dev/null || true
    
    # 启动测试环境
    echo -e "${YELLOW}🏃 启动测试环境...${NC}"
    docker-compose -f docker-compose.test.yml up -d
    
    # 等待服务就绪
    echo -e "${YELLOW}⏳ 等待服务就绪...${NC}"
    timeout=120
    while [ $timeout -gt 0 ]; do
        if curl -s "http://localhost:8889/api/v1/health" > /dev/null 2>&1; then
            echo -e "${GREEN}✅ 应用服务就绪${NC}"
            break
        fi
        sleep 3
        timeout=$((timeout-3))
        echo -n "."
    done
    
    if [ $timeout -le 0 ]; then
        echo -e "${RED}❌ 应用服务启动超时${NC}"
        docker-compose -f docker-compose.test.yml logs app
        exit 1
    fi
}

# 运行集成验证
run_integration_verification() {
    echo -e "${YELLOW}🧪 运行集成验证...${NC}"
    
    local api_base="http://localhost:8889"
    
    # 健康检查
    echo -e "${BLUE}🏥 健康检查...${NC}"
    health_response=$(curl -s "$api_base/api/v1/health")
    if echo "$health_response" | grep -q '"status":"ok"'; then
        echo -e "${GREEN}✅ 健康检查通过${NC}"
    else
        echo -e "${RED}❌ 健康检查失败: $health_response${NC}"
        return 1
    fi
    
    # 创建测试任务
    echo -e "${BLUE}📝 创建测试任务...${NC}"
    create_response=$(curl -s -X POST "$api_base/api/v1/tasks" \
        -H "Content-Type: application/json" \
        -d '{
            "callback_url": "https://httpbin.org/post",
            "payload": "{\"test\": \"integration_verification\", \"env\": \"test\"}",
            "retry_intervals": ["1m", "5m"],
            "timeout": "30s",
            "description": "Integration Verification Task"
        }')
    
    if echo "$create_response" | grep -q '"id"'; then
        task_id=$(echo "$create_response" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
        echo -e "${GREEN}✅ 任务创建成功: $task_id${NC}"
    else
        echo -e "${RED}❌ 任务创建失败: $create_response${NC}"
        return 1
    fi
    
    # 查询任务
    echo -e "${BLUE}🔍 查询任务...${NC}"
    get_response=$(curl -s "$api_base/api/v1/tasks/$task_id")
    if echo "$get_response" | grep -q '"status"'; then
        echo -e "${GREEN}✅ 任务查询成功${NC}"
    else
        echo -e "${RED}❌ 任务查询失败: $get_response${NC}"
        return 1
    fi
    
    # 任务列表查询
    echo -e "${BLUE}📋 任务列表查询...${NC}"
    list_response=$(curl -s "$api_base/api/v1/tasks?page=1&size=10")
    if echo "$list_response" | grep -q '"total"'; then
        echo -e "${GREEN}✅ 任务列表查询成功${NC}"
    else
        echo -e "${RED}❌ 任务列表查询失败: $list_response${NC}"
        return 1
    fi
    
    echo -e "${GREEN}✅ 集成验证完成${NC}"
}

# 生成部署报告
generate_deployment_report() {
    echo -e "${YELLOW}📊 生成部署报告...${NC}"
    
    cat > deployment_report_${VERSION}.md << EOF
# 测试环境部署报告

## 部署信息
- 部署时间: $(date)
- 版本: $VERSION
- 环境: $DEPLOY_ENV
- 命名空间: $NAMESPACE

## 服务端点
- 应用API: http://localhost:8889
- Prometheus: http://localhost:9091
- Grafana: http://localhost:3001 (admin/test_admin_123)

## 数据库连接
- MySQL: localhost:3307 (root/test_root_123)
- Redis: localhost:6380

## 服务状态
$(docker-compose -f docker-compose.test.yml ps)

## 验证结果
✅ 健康检查通过
✅ 任务创建功能正常
✅ 任务查询功能正常
✅ 任务列表查询功能正常

## 下一步
1. 运行性能测试: ./scripts/performance_test.sh (修改API_BASE_URL为http://localhost:8889)
2. 监控系统指标: http://localhost:3001
3. 查看应用日志: docker-compose -f docker-compose.test.yml logs app
4. 进行业务验证测试

## 清理命令
\`\`\`bash
docker-compose -f docker-compose.test.yml down -v
docker rmi $APP_NAME:$VERSION $APP_NAME:latest
\`\`\`
EOF

    echo -e "${GREEN}✅ 部署报告已生成: deployment_report_${VERSION}.md${NC}"
}

# 主函数
main() {
    check_dependencies
    build_application
    create_test_config
    deploy_to_test
    run_integration_verification
    generate_deployment_report
    
    echo -e "${GREEN}🎉 测试环境部署完成！${NC}"
    echo -e "${BLUE}📋 服务信息:${NC}"
    echo -e "  - 应用API: http://localhost:8889"
    echo -e "  - Prometheus: http://localhost:9091"
    echo -e "  - Grafana: http://localhost:3001"
    echo -e "${YELLOW}📊 查看详细报告: deployment_report_${VERSION}.md${NC}"
}

# 运行主函数
main "$@"
