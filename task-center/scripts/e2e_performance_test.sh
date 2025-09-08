#!/bin/bash

# 端到端性能测试脚本
set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
API_BASE_URL="http://localhost:8888"
TEST_DURATION=30
CONCURRENT_USERS=10
TOTAL_REQUESTS=1000

echo -e "${BLUE}🚀 启动端到端性能测试...${NC}"

# 检查依赖
check_dependencies() {
    echo -e "${YELLOW}📋 检查测试依赖...${NC}"
    
    # 检查curl
    if ! command -v curl &> /dev/null; then
        echo -e "${RED}❌ curl 未安装${NC}"
        exit 1
    fi
    
    # 检查jq
    if ! command -v jq &> /dev/null; then
        echo -e "${YELLOW}⚠️  jq 未安装，将使用基础JSON解析${NC}"
        USE_JQ=false
    else
        USE_JQ=true
    fi
    
    # 检查ab (Apache Bench)
    if ! command -v ab &> /dev/null; then
        echo -e "${YELLOW}⚠️  Apache Bench (ab) 未安装，将跳过压力测试${NC}"
        USE_AB=false
    else
        USE_AB=true
    fi
    
    echo -e "${GREEN}✅ 依赖检查完成${NC}"
}

# 启动基础设施
start_infrastructure() {
    echo -e "${YELLOW}🏗️  启动基础设施...${NC}"
    
    # 检查Docker是否运行
    if ! docker info &> /dev/null; then
        echo -e "${RED}❌ Docker 未运行${NC}"
        exit 1
    fi
    
    # 启动数据库和Redis
    cd deploy
    docker-compose up -d mysql redis
    
    # 等待服务就绪
    echo -e "${YELLOW}⏳ 等待MySQL就绪...${NC}"
    timeout=60
    while [ $timeout -gt 0 ]; do
        if docker exec jcsk-mysql mysqladmin ping -h localhost -u root -proot123 --silent; then
            echo -e "${GREEN}✅ MySQL 就绪${NC}"
            break
        fi
        sleep 2
        timeout=$((timeout-2))
    done
    
    if [ $timeout -le 0 ]; then
        echo -e "${RED}❌ MySQL 启动超时${NC}"
        exit 1
    fi
    
    echo -e "${YELLOW}⏳ 等待Redis就绪...${NC}"
    timeout=30
    while [ $timeout -gt 0 ]; do
        if docker exec jcsk-redis redis-cli ping | grep -q PONG; then
            echo -e "${GREEN}✅ Redis 就绪${NC}"
            break
        fi
        sleep 1
        timeout=$((timeout-1))
    done
    
    if [ $timeout -le 0 ]; then
        echo -e "${RED}❌ Redis 启动超时${NC}"
        exit 1
    fi
    
    cd ..
}

# 启动应用服务器
start_application() {
    echo -e "${YELLOW}🚀 启动应用服务器...${NC}"
    
    # 构建应用
    go build -o bin/callbacktasksystemapi callbacktasksystemapi.go
    
    # 启动应用服务器（后台运行）
    nohup ./bin/callbacktasksystemapi -f etc/callbacktasksystemapi.yaml > logs/app.log 2>&1 &
    APP_PID=$!
    echo $APP_PID > app.pid
    
    # 等待应用启动
    echo -e "${YELLOW}⏳ 等待应用服务器就绪...${NC}"
    timeout=60
    while [ $timeout -gt 0 ]; do
        if curl -s "$API_BASE_URL/api/v1/health" > /dev/null 2>&1; then
            echo -e "${GREEN}✅ 应用服务器就绪${NC}"
            break
        fi
        sleep 2
        timeout=$((timeout-2))
    done
    
    if [ $timeout -le 0 ]; then
        echo -e "${RED}❌ 应用服务器启动超时${NC}"
        cleanup
        exit 1
    fi
}

# 健康检查
health_check() {
    echo -e "${YELLOW}🏥 执行健康检查...${NC}"
    
    # API健康检查
    response=$(curl -s "$API_BASE_URL/api/v1/health")
    if [ $USE_JQ = true ]; then
        status=$(echo "$response" | jq -r '.status')
        if [ "$status" = "ok" ]; then
            echo -e "${GREEN}✅ API健康检查通过${NC}"
        else
            echo -e "${RED}❌ API健康检查失败: $response${NC}"
            return 1
        fi
    else
        if echo "$response" | grep -q '"status":"ok"'; then
            echo -e "${GREEN}✅ API健康检查通过${NC}"
        else
            echo -e "${RED}❌ API健康检查失败: $response${NC}"
            return 1
        fi
    fi
    
    # 数据库连接检查
    if docker exec jcsk-mysql mysql -u root -proot123 -e "SELECT 1;" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ 数据库连接正常${NC}"
    else
        echo -e "${RED}❌ 数据库连接失败${NC}"
        return 1
    fi
    
    # Redis连接检查
    if docker exec jcsk-redis redis-cli ping | grep -q PONG; then
        echo -e "${GREEN}✅ Redis连接正常${NC}"
    else
        echo -e "${RED}❌ Redis连接失败${NC}"
        return 1
    fi
}

# 功能测试
functional_test() {
    echo -e "${YELLOW}🧪 执行功能测试...${NC}"
    
    # 创建测试任务
    echo -e "${BLUE}📝 测试任务创建...${NC}"
    create_response=$(curl -s -X POST "$API_BASE_URL/api/v1/tasks" \
        -H "Content-Type: application/json" \
        -d '{
            "callback_url": "https://httpbin.org/post",
            "payload": "{\"test\": \"e2e_test\", \"timestamp\": \"'$(date -u +%Y-%m-%dT%H:%M:%SZ')'\"}",
            "retry_intervals": ["1m", "5m", "15m"],
            "timeout": "30s",
            "description": "E2E Performance Test Task"
        }')
    
    if [ $USE_JQ = true ]; then
        task_id=$(echo "$create_response" | jq -r '.id')
        if [ "$task_id" != "null" ] && [ -n "$task_id" ]; then
            echo -e "${GREEN}✅ 任务创建成功: $task_id${NC}"
        else
            echo -e "${RED}❌ 任务创建失败: $create_response${NC}"
            return 1
        fi
    else
        if echo "$create_response" | grep -q '"id"'; then
            task_id=$(echo "$create_response" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
            echo -e "${GREEN}✅ 任务创建成功: $task_id${NC}"
        else
            echo -e "${RED}❌ 任务创建失败: $create_response${NC}"
            return 1
        fi
    fi
    
    # 查询任务
    echo -e "${BLUE}🔍 测试任务查询...${NC}"
    get_response=$(curl -s "$API_BASE_URL/api/v1/tasks/$task_id")
    
    if [ $USE_JQ = true ]; then
        status=$(echo "$get_response" | jq -r '.status')
        if [ "$status" = "pending" ]; then
            echo -e "${GREEN}✅ 任务查询成功，状态: $status${NC}"
        else
            echo -e "${YELLOW}⚠️  任务状态: $status${NC}"
        fi
    else
        if echo "$get_response" | grep -q '"status"'; then
            echo -e "${GREEN}✅ 任务查询成功${NC}"
        else
            echo -e "${RED}❌ 任务查询失败: $get_response${NC}"
            return 1
        fi
    fi
    
    # 任务列表查询
    echo -e "${BLUE}📋 测试任务列表查询...${NC}"
    list_response=$(curl -s "$API_BASE_URL/api/v1/tasks?page=1&size=10")
    
    if [ $USE_JQ = true ]; then
        total=$(echo "$list_response" | jq -r '.total')
        if [ "$total" -ge 1 ]; then
            echo -e "${GREEN}✅ 任务列表查询成功，总数: $total${NC}"
        else
            echo -e "${RED}❌ 任务列表查询失败: $list_response${NC}"
            return 1
        fi
    else
        if echo "$list_response" | grep -q '"total"'; then
            echo -e "${GREEN}✅ 任务列表查询成功${NC}"
        else
            echo -e "${RED}❌ 任务列表查询失败: $list_response${NC}"
            return 1
        fi
    fi
    
    # 取消任务
    echo -e "${BLUE}❌ 测试任务取消...${NC}"
    cancel_response=$(curl -s -X DELETE "$API_BASE_URL/api/v1/tasks/$task_id")
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 任务取消成功${NC}"
    else
        echo -e "${RED}❌ 任务取消失败: $cancel_response${NC}"
        return 1
    fi
}

# 清理函数
cleanup() {
    echo -e "${YELLOW}🧹 清理资源...${NC}"
    
    # 停止应用服务器
    if [ -f app.pid ]; then
        APP_PID=$(cat app.pid)
        if kill -0 $APP_PID 2>/dev/null; then
            echo -e "${YELLOW}⏹️  停止应用服务器 (PID: $APP_PID)...${NC}"
            kill $APP_PID
            sleep 3
            if kill -0 $APP_PID 2>/dev/null; then
                kill -9 $APP_PID
            fi
        fi
        rm -f app.pid
    fi
    
    # 停止Docker容器
    cd deploy 2>/dev/null || true
    docker-compose down 2>/dev/null || true
    cd .. 2>/dev/null || true
}

# 主函数
main() {
    # 创建必要目录
    mkdir -p logs bin
    
    # 设置清理陷阱
    trap cleanup EXIT
    
    # 执行测试步骤
    check_dependencies
    start_infrastructure
    start_application
    health_check
    functional_test
    
    echo -e "${GREEN}🎉 端到端测试完成！${NC}"
    echo -e "${BLUE}📊 测试报告:${NC}"
    echo -e "  ✅ 基础设施启动: 成功"
    echo -e "  ✅ 应用服务器启动: 成功"
    echo -e "  ✅ 健康检查: 通过"
    echo -e "  ✅ 功能测试: 通过"
    
    echo -e "${YELLOW}📋 下一步: 运行性能测试${NC}"
    echo -e "  ./scripts/performance_test.sh"
}

# 运行主函数
main "$@"
