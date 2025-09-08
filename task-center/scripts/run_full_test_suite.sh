#!/bin/bash

# 完整测试套件运行脚本
set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m' # No Color

echo -e "${PURPLE}🎯 回调任务系统完整测试套件${NC}"
echo -e "${BLUE}================================================${NC}"

# 显示菜单
show_menu() {
    echo -e "${YELLOW}请选择要执行的测试:${NC}"
    echo -e "  ${GREEN}1)${NC} 端到端测试 (E2E Test)"
    echo -e "  ${GREEN}2)${NC} 性能测试 (Performance Test)"
    echo -e "  ${GREEN}3)${NC} 部署测试环境 (Deploy Test Environment)"
    echo -e "  ${GREEN}4)${NC} 完整流程 (Full Pipeline: E2E → Performance → Deploy)"
    echo -e "  ${GREEN}5)${NC} 单元测试 (Unit Tests)"
    echo -e "  ${GREEN}6)${NC} 配置验证 (Configuration Validation)"
    echo -e "  ${GREEN}0)${NC} 退出"
    echo -e "${BLUE}================================================${NC}"
}

# 运行端到端测试
run_e2e_test() {
    echo -e "${BLUE}🚀 启动端到端测试...${NC}"
    ./scripts/e2e_performance_test.sh
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 端到端测试完成${NC}"
        return 0
    else
        echo -e "${RED}❌ 端到端测试失败${NC}"
        return 1
    fi
}

# 运行性能测试
run_performance_test() {
    echo -e "${BLUE}⚡ 启动性能测试...${NC}"
    
    # 检查应用是否运行
    if ! curl -s "http://localhost:8888/api/v1/health" > /dev/null 2>&1; then
        echo -e "${YELLOW}⚠️  应用服务器未运行，先启动端到端测试...${NC}"
        if ! run_e2e_test; then
            return 1
        fi
    fi
    
    ./scripts/performance_test.sh
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 性能测试完成${NC}"
        return 0
    else
        echo -e "${RED}❌ 性能测试失败${NC}"
        return 1
    fi
}

# 部署测试环境
deploy_test_environment() {
    echo -e "${BLUE}🏗️  部署测试环境...${NC}"
    ./scripts/deploy_test_env.sh
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 测试环境部署完成${NC}"
        echo -e "${YELLOW}💡 可以运行性能测试验证部署: API_BASE_URL=http://localhost:8889 ./scripts/performance_test.sh${NC}"
        return 0
    else
        echo -e "${RED}❌ 测试环境部署失败${NC}"
        return 1
    fi
}

# 运行完整流程
run_full_pipeline() {
    echo -e "${PURPLE}🎯 启动完整测试流程...${NC}"
    
    local start_time=$(date +%s)
    local failed_steps=()
    
    # 步骤1: 端到端测试
    echo -e "${BLUE}📋 步骤 1/3: 端到端测试${NC}"
    if run_e2e_test; then
        echo -e "${GREEN}✅ 步骤 1/3 完成${NC}"
    else
        failed_steps+=("端到端测试")
    fi
    
    # 步骤2: 性能测试
    echo -e "${BLUE}📋 步骤 2/3: 性能测试${NC}"
    if run_performance_test; then
        echo -e "${GREEN}✅ 步骤 2/3 完成${NC}"
    else
        failed_steps+=("性能测试")
    fi
    
    # 步骤3: 部署测试环境
    echo -e "${BLUE}📋 步骤 3/3: 部署测试环境${NC}"
    if deploy_test_environment; then
        echo -e "${GREEN}✅ 步骤 3/3 完成${NC}"
    else
        failed_steps+=("测试环境部署")
    fi
    
    local end_time=$(date +%s)
    local duration=$((end_time - start_time))
    
    # 生成完整报告
    echo -e "${PURPLE}📊 生成完整测试报告...${NC}"
    generate_full_report $duration "${failed_steps[@]}"
    
    # 显示结果
    if [ ${#failed_steps[@]} -eq 0 ]; then
        echo -e "${GREEN}🎉 完整测试流程成功完成！${NC}"
        echo -e "${BLUE}⏱️  总耗时: ${duration}秒${NC}"
        return 0
    else
        echo -e "${RED}❌ 完整测试流程部分失败${NC}"
        echo -e "${RED}失败步骤: ${failed_steps[*]}${NC}"
        return 1
    fi
}

# 运行单元测试
run_unit_tests() {
    echo -e "${BLUE}🧪 运行单元测试...${NC}"
    
    echo -e "${YELLOW}📋 运行模型单元测试...${NC}"
    go test -v ./internal/model/
    
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ 单元测试完成${NC}"
        return 0
    else
        echo -e "${RED}❌ 单元测试失败${NC}"
        return 1
    fi
}

# 配置验证
validate_configuration() {
    echo -e "${BLUE}⚙️  验证配置...${NC}"
    
    # 创建临时配置验证脚本
    cat > /tmp/config_check.go << 'EOF'
package main

import (
    "fmt"
    "log"
    "os"
    "strings"
    "task-center/internal/config"
    "github.com/zeromicro/go-zero/core/conf"
)

func main() {
    var c config.Config
    if err := conf.Load("etc/callbacktasksystemapi.yaml", &c); err != nil {
        log.Fatalf("配置加载失败: %v", err)
    }
    
    fmt.Println("✅ 配置文件加载成功")
    fmt.Printf("📊 数据库: %s\n", c.Database.DSN)
    fmt.Printf("🔴 Redis: %s\n", c.Redis.Addr)
    fmt.Printf("⚡ Asynq并发: %d\n", c.Asynq.Concurrency)
    
    // 验证关键配置
    checks := []struct{
        name string
        condition bool
        message string
    }{
        {"数据库连接", strings.Contains(c.Database.DSN, "root123"), "数据库密码配置"},
        {"Redis地址", c.Redis.Addr == "localhost:6379", "Redis连接地址"},
        {"Asynq队列", len(c.Asynq.Queues) > 0, "Asynq队列配置"},
    }
    
    allPassed := true
    for _, check := range checks {
        if check.condition {
            fmt.Printf("✅ %s: 正确\n", check.name)
        } else {
            fmt.Printf("❌ %s: %s\n", check.name, check.message)
            allPassed = false
        }
    }
    
    if allPassed {
        fmt.Println("🎉 所有配置验证通过！")
        os.Exit(0)
    } else {
        fmt.Println("❌ 配置验证失败")
        os.Exit(1)
    }
}
EOF

    go run /tmp/config_check.go
    local result=$?
    rm -f /tmp/config_check.go
    
    if [ $result -eq 0 ]; then
        echo -e "${GREEN}✅ 配置验证完成${NC}"
        return 0
    else
        echo -e "${RED}❌ 配置验证失败${NC}"
        return 1
    fi
}

# 生成完整报告
generate_full_report() {
    local duration=$1
    shift
    local failed_steps=("$@")
    
    local timestamp=$(date +%Y%m%d_%H%M%S)
    
    cat > full_test_report_${timestamp}.md << EOF
# 回调任务系统完整测试报告

## 测试概览
- 测试时间: $(date)
- 总耗时: ${duration}秒
- 测试环境: $(uname -a)
- Go版本: $(go version)

## 测试结果

### 1. 端到端测试
$([ "${failed_steps[*]}" =~ "端到端测试" ] && echo "❌ 失败" || echo "✅ 通过")

### 2. 性能测试
$([ "${failed_steps[*]}" =~ "性能测试" ] && echo "❌ 失败" || echo "✅ 通过")

### 3. 测试环境部署
$([ "${failed_steps[*]}" =~ "测试环境部署" ] && echo "❌ 失败" || echo "✅ 通过")

## 服务端点
- 开发环境API: http://localhost:8888
- 测试环境API: http://localhost:8889
- Prometheus: http://localhost:9091
- Grafana: http://localhost:3001

## 文件位置
- 性能测试结果: performance_results/
- 应用日志: logs/
- 部署配置: docker-compose.test.yml

## 建议
1. 定期运行完整测试套件确保系统稳定性
2. 监控性能指标，及时发现性能瓶颈
3. 根据测试结果调整系统配置
4. 在生产部署前必须通过所有测试

$([ ${#failed_steps[@]} -gt 0 ] && echo "## 失败步骤
${failed_steps[*]}" || echo "## 结论
🎉 所有测试步骤均通过，系统运行正常！")
EOF

    echo -e "${GREEN}✅ 完整测试报告已生成: full_test_report_${timestamp}.md${NC}"
}

# 主函数
main() {
    while true; do
        show_menu
        echo -n -e "${YELLOW}请输入选择 [0-6]: ${NC}"
        read choice
        
        case $choice in
            1)
                echo -e "${BLUE}执行端到端测试...${NC}"
                run_e2e_test
                ;;
            2)
                echo -e "${BLUE}执行性能测试...${NC}"
                run_performance_test
                ;;
            3)
                echo -e "${BLUE}部署测试环境...${NC}"
                deploy_test_environment
                ;;
            4)
                echo -e "${BLUE}执行完整流程...${NC}"
                run_full_pipeline
                ;;
            5)
                echo -e "${BLUE}运行单元测试...${NC}"
                run_unit_tests
                ;;
            6)
                echo -e "${BLUE}验证配置...${NC}"
                validate_configuration
                ;;
            0)
                echo -e "${GREEN}退出测试套件${NC}"
                exit 0
                ;;
            *)
                echo -e "${RED}无效选择，请重新输入${NC}"
                ;;
        esac
        
        echo -e "\n${BLUE}================================================${NC}"
        echo -n -e "${YELLOW}按回车键继续...${NC}"
        read
        clear
    done
}

# 检查是否在正确目录
if [ ! -f "callbacktasksystemapi.go" ]; then
    echo -e "${RED}❌ 请在项目根目录运行此脚本${NC}"
    exit 1
fi

# 运行主函数
main "$@"
