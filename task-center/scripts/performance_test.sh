#!/bin/bash

# 性能测试脚本
set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置
API_BASE_URL="http://localhost:8888"
RESULTS_DIR="performance_results"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

echo -e "${BLUE}⚡ 启动性能测试...${NC}"

# 创建结果目录
mkdir -p $RESULTS_DIR

# 检查服务是否运行
check_service() {
    echo -e "${YELLOW}🔍 检查服务状态...${NC}"
    
    if ! curl -s "$API_BASE_URL/api/v1/health" > /dev/null; then
        echo -e "${RED}❌ 服务未运行，请先启动应用服务器${NC}"
        echo -e "${YELLOW}💡 运行: ./scripts/e2e_performance_test.sh${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ 服务运行正常${NC}"
}

# 并发创建任务测试
concurrent_create_test() {
    echo -e "${YELLOW}🚀 并发创建任务测试...${NC}"
    
    local concurrent_users=50
    local requests_per_user=20
    local total_requests=$((concurrent_users * requests_per_user))
    
    echo -e "${BLUE}📊 测试参数:${NC}"
    echo -e "  - 并发用户数: $concurrent_users"
    echo -e "  - 每用户请求数: $requests_per_user"
    echo -e "  - 总请求数: $total_requests"
    
    # 创建测试数据
    cat > /tmp/task_payload.json << EOF
{
    "callback_url": "https://httpbin.org/post",
    "payload": "{\"test\": \"performance_test\", \"user_id\": \"USER_ID\", \"timestamp\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\"}",
    "retry_intervals": ["1m", "5m"],
    "timeout": "30s",
    "description": "Performance Test Task"
}
EOF
    
    # 并发测试函数
    run_concurrent_requests() {
        local user_id=$1
        local success_count=0
        local error_count=0
        local start_time=$(date +%s.%N)
        
        for i in $(seq 1 $requests_per_user); do
            # 替换用户ID
            sed "s/USER_ID/user_${user_id}_${i}/g" /tmp/task_payload.json > /tmp/task_payload_${user_id}_${i}.json
            
            response=$(curl -s -w "%{http_code}" -X POST "$API_BASE_URL/api/v1/tasks" \
                -H "Content-Type: application/json" \
                -d @/tmp/task_payload_${user_id}_${i}.json)
            
            http_code="${response: -3}"
            if [ "$http_code" = "201" ]; then
                success_count=$((success_count + 1))
            else
                error_count=$((error_count + 1))
            fi
            
            rm -f /tmp/task_payload_${user_id}_${i}.json
        done
        
        local end_time=$(date +%s.%N)
        local duration=$(echo "$end_time - $start_time" | bc)
        
        echo "User_${user_id}: Success=$success_count, Error=$error_count, Duration=${duration}s" >> $RESULTS_DIR/concurrent_create_${TIMESTAMP}.log
    }
    
    # 启动并发测试
    echo -e "${YELLOW}⏳ 启动 $concurrent_users 个并发用户...${NC}"
    start_time=$(date +%s.%N)
    
    for user_id in $(seq 1 $concurrent_users); do
        run_concurrent_requests $user_id &
    done
    
    # 等待所有后台任务完成
    wait
    
    end_time=$(date +%s.%N)
    total_duration=$(echo "$end_time - $start_time" | bc)
    
    # 统计结果
    total_success=$(grep -o "Success=[0-9]*" $RESULTS_DIR/concurrent_create_${TIMESTAMP}.log | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    total_errors=$(grep -o "Error=[0-9]*" $RESULTS_DIR/concurrent_create_${TIMESTAMP}.log | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    
    echo -e "${GREEN}✅ 并发创建测试完成${NC}"
    echo -e "${BLUE}📊 测试结果:${NC}"
    echo -e "  - 总耗时: ${total_duration}s"
    echo -e "  - 成功请求: $total_success"
    echo -e "  - 失败请求: $total_errors"
    echo -e "  - 成功率: $(echo "scale=2; $total_success * 100 / $total_requests" | bc)%"
    echo -e "  - 平均QPS: $(echo "scale=2; $total_requests / $total_duration" | bc)"
    
    # 清理临时文件
    rm -f /tmp/task_payload.json
}

# 查询性能测试
query_performance_test() {
    echo -e "${YELLOW}🔍 查询性能测试...${NC}"
    
    local concurrent_users=30
    local requests_per_user=50
    local total_requests=$((concurrent_users * requests_per_user))
    
    echo -e "${BLUE}📊 测试参数:${NC}"
    echo -e "  - 并发用户数: $concurrent_users"
    echo -e "  - 每用户请求数: $requests_per_user"
    echo -e "  - 总请求数: $total_requests"
    
    # 查询测试函数
    run_query_requests() {
        local user_id=$1
        local success_count=0
        local error_count=0
        local start_time=$(date +%s.%N)
        
        for i in $(seq 1 $requests_per_user); do
            # 随机查询任务列表或健康检查
            if [ $((i % 2)) -eq 0 ]; then
                endpoint="/api/v1/tasks?page=1&size=10"
            else
                endpoint="/api/v1/health"
            fi
            
            response=$(curl -s -w "%{http_code}" "$API_BASE_URL$endpoint")
            http_code="${response: -3}"
            
            if [ "$http_code" = "200" ]; then
                success_count=$((success_count + 1))
            else
                error_count=$((error_count + 1))
            fi
        done
        
        local end_time=$(date +%s.%N)
        local duration=$(echo "$end_time - $start_time" | bc)
        
        echo "User_${user_id}: Success=$success_count, Error=$error_count, Duration=${duration}s" >> $RESULTS_DIR/query_performance_${TIMESTAMP}.log
    }
    
    # 启动并发查询测试
    echo -e "${YELLOW}⏳ 启动 $concurrent_users 个并发查询用户...${NC}"
    start_time=$(date +%s.%N)
    
    for user_id in $(seq 1 $concurrent_users); do
        run_query_requests $user_id &
    done
    
    # 等待所有后台任务完成
    wait
    
    end_time=$(date +%s.%N)
    total_duration=$(echo "$end_time - $start_time" | bc)
    
    # 统计结果
    total_success=$(grep -o "Success=[0-9]*" $RESULTS_DIR/query_performance_${TIMESTAMP}.log | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    total_errors=$(grep -o "Error=[0-9]*" $RESULTS_DIR/query_performance_${TIMESTAMP}.log | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    
    echo -e "${GREEN}✅ 查询性能测试完成${NC}"
    echo -e "${BLUE}📊 测试结果:${NC}"
    echo -e "  - 总耗时: ${total_duration}s"
    echo -e "  - 成功请求: $total_success"
    echo -e "  - 失败请求: $total_errors"
    echo -e "  - 成功率: $(echo "scale=2; $total_success * 100 / $total_requests" | bc)%"
    echo -e "  - 平均QPS: $(echo "scale=2; $total_requests / $total_duration" | bc)"
}

# 混合负载测试
mixed_load_test() {
    echo -e "${YELLOW}🔄 混合负载测试...${NC}"
    
    local duration=60  # 测试持续时间（秒）
    local create_users=10
    local query_users=20
    
    echo -e "${BLUE}📊 测试参数:${NC}"
    echo -e "  - 测试持续时间: ${duration}s"
    echo -e "  - 创建任务用户: $create_users"
    echo -e "  - 查询用户: $query_users"
    
    # 创建任务负载
    run_create_load() {
        local user_id=$1
        local end_time=$(($(date +%s) + duration))
        local count=0
        
        while [ $(date +%s) -lt $end_time ]; do
            count=$((count + 1))
            curl -s -X POST "$API_BASE_URL/api/v1/tasks" \
                -H "Content-Type: application/json" \
                -d "{
                    \"callback_url\": \"https://httpbin.org/post\",
                    \"payload\": \"{\\\"test\\\": \\\"mixed_load\\\", \\\"user\\\": \\\"$user_id\\\", \\\"count\\\": $count}\",
                    \"timeout\": \"30s\"
                }" > /dev/null
            sleep 0.1
        done
        
        echo "CreateUser_${user_id}: Requests=$count" >> $RESULTS_DIR/mixed_load_${TIMESTAMP}.log
    }
    
    # 查询负载
    run_query_load() {
        local user_id=$1
        local end_time=$(($(date +%s) + duration))
        local count=0
        
        while [ $(date +%s) -lt $end_time ]; do
            count=$((count + 1))
            if [ $((count % 3)) -eq 0 ]; then
                curl -s "$API_BASE_URL/api/v1/tasks?page=1&size=5" > /dev/null
            else
                curl -s "$API_BASE_URL/api/v1/health" > /dev/null
            fi
            sleep 0.05
        done
        
        echo "QueryUser_${user_id}: Requests=$count" >> $RESULTS_DIR/mixed_load_${TIMESTAMP}.log
    }
    
    echo -e "${YELLOW}⏳ 启动混合负载测试...${NC}"
    start_time=$(date +%s)
    
    # 启动创建任务负载
    for user_id in $(seq 1 $create_users); do
        run_create_load $user_id &
    done
    
    # 启动查询负载
    for user_id in $(seq 1 $query_users); do
        run_query_load $user_id &
    done
    
    # 等待测试完成
    wait
    
    end_time=$(date +%s)
    actual_duration=$((end_time - start_time))
    
    # 统计结果
    create_requests=$(grep "CreateUser_" $RESULTS_DIR/mixed_load_${TIMESTAMP}.log | grep -o "Requests=[0-9]*" | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    query_requests=$(grep "QueryUser_" $RESULTS_DIR/mixed_load_${TIMESTAMP}.log | grep -o "Requests=[0-9]*" | cut -d= -f2 | awk '{sum+=$1} END {print sum}')
    total_requests=$((create_requests + query_requests))
    
    echo -e "${GREEN}✅ 混合负载测试完成${NC}"
    echo -e "${BLUE}📊 测试结果:${NC}"
    echo -e "  - 实际耗时: ${actual_duration}s"
    echo -e "  - 创建请求: $create_requests"
    echo -e "  - 查询请求: $query_requests"
    echo -e "  - 总请求数: $total_requests"
    echo -e "  - 平均QPS: $(echo "scale=2; $total_requests / $actual_duration" | bc)"
}

# 生成性能报告
generate_report() {
    echo -e "${YELLOW}📊 生成性能测试报告...${NC}"
    
    cat > $RESULTS_DIR/performance_report_${TIMESTAMP}.md << EOF
# 性能测试报告

## 测试时间
$(date)

## 测试环境
- API地址: $API_BASE_URL
- 测试机器: $(uname -a)
- Go版本: $(go version)

## 测试结果

### 1. 并发创建任务测试
详细日志: concurrent_create_${TIMESTAMP}.log

### 2. 查询性能测试
详细日志: query_performance_${TIMESTAMP}.log

### 3. 混合负载测试
详细日志: mixed_load_${TIMESTAMP}.log

## 系统资源使用情况
$(ps aux | grep callbacktasksystemapi | grep -v grep || echo "应用进程未找到")

## 建议
1. 根据测试结果调整数据库连接池大小
2. 优化查询索引以提高查询性能
3. 考虑增加缓存层以减少数据库压力
4. 监控内存使用情况，必要时调整GC参数

EOF

    echo -e "${GREEN}✅ 性能报告已生成: $RESULTS_DIR/performance_report_${TIMESTAMP}.md${NC}"
}

# 主函数
main() {
    check_service
    concurrent_create_test
    query_performance_test
    mixed_load_test
    generate_report
    
    echo -e "${GREEN}🎉 性能测试完成！${NC}"
    echo -e "${BLUE}📁 结果文件位置: $RESULTS_DIR/${NC}"
    echo -e "${YELLOW}📋 下一步建议:${NC}"
    echo -e "  1. 查看详细报告: cat $RESULTS_DIR/performance_report_${TIMESTAMP}.md"
    echo -e "  2. 分析系统瓶颈并优化配置"
    echo -e "  3. 部署到测试环境进行验证"
}

# 检查bc命令
if ! command -v bc &> /dev/null; then
    echo -e "${YELLOW}⚠️  bc 未安装，将使用基础计算${NC}"
    # 简单的除法函数
    divide() {
        echo "scale=2; $1 / $2" | awk '{printf "%.2f", $1/$2}'
    }
else
    divide() {
        echo "scale=2; $1 / $2" | bc
    }
fi

# 运行主函数
main "$@"
