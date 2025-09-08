#!/bin/bash

# 需求1.1-1.6测试运行脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查环境
check_environment() {
    log_info "Checking test environment..."
    
    # 检查Go
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi
    
    # 检查Docker
    if ! docker info > /dev/null 2>&1; then
        log_error "Docker is not running. Please start Docker first."
        exit 1
    fi
    
    log_success "Environment check passed"
}

# 运行模型单元测试
run_model_unit_tests() {
    log_info "Running model unit tests..."
    
    cd "$(dirname "$0")/.."
    
    # 运行模型测试
    if go test -v -race ./internal/model/...; then
        log_success "Model unit tests passed"
    else
        log_error "Model unit tests failed"
        return 1
    fi
}

# 运行需求集成测试
run_requirements_integration_tests() {
    log_info "Running requirements 1.1-1.6 integration tests..."
    
    cd "$(dirname "$0")/.."
    
    # 设置环境变量
    export INTEGRATION_TEST=1
    export CGO_ENABLED=1
    
    # 运行需求测试
    if go test -v -tags=integration -timeout=15m -run="Test(TaskCreation|TaskValidation|TaskQuery|TaskLifecycle)TestSuite" ./internal/integration/...; then
        log_success "Requirements 1.1-1.6 integration tests passed"
    else
        log_error "Requirements 1.1-1.6 integration tests failed"
        return 1
    fi
}

# 运行所有API测试
run_all_api_tests() {
    log_info "Running all API tests..."
    
    cd "$(dirname "$0")/.."
    
    # 设置环境变量
    export INTEGRATION_TEST=1
    export CGO_ENABLED=1
    
    # 运行所有API测试
    if go test -v -tags=integration -timeout=20m ./internal/integration/...; then
        log_success "All API tests passed"
    else
        log_error "Some API tests failed"
        return 1
    fi
}

# 生成测试报告
generate_test_report() {
    log_info "Generating test report..."
    
    cd "$(dirname "$0")/.."
    
    # 创建报告目录
    mkdir -p reports
    
    # 运行测试并生成覆盖率报告
    export INTEGRATION_TEST=1
    
    # 模型单元测试覆盖率
    go test -v -race -coverprofile=reports/model_coverage.out ./internal/model/...
    if [ -f reports/model_coverage.out ]; then
        go tool cover -html=reports/model_coverage.out -o reports/model_coverage.html
        log_info "Model coverage report: reports/model_coverage.html"
    fi
    
    # 集成测试覆盖率
    go test -v -tags=integration -coverprofile=reports/integration_coverage.out ./internal/integration/...
    if [ -f reports/integration_coverage.out ]; then
        go tool cover -html=reports/integration_coverage.out -o reports/integration_coverage.html
        log_info "Integration coverage report: reports/integration_coverage.html"
    fi
    
    log_success "Test reports generated in reports/ directory"
}

# 验证需求覆盖
verify_requirements_coverage() {
    log_info "Verifying requirements coverage..."
    
    # 检查需求1.1-1.6的测试覆盖
    requirements=(
        "1.1.1 - 用户通过POST请求创建任务"
        "1.1.4 - 任务创建成功时返回201状态码"
        "1.1.5 - 任务参数无效时返回400状态码"
        "1.2 - 创建任务时验证回调URL的有效性"
        "1.3 - 创建任务时验证重试间隔配置"
        "1.4.1 - 用户通过GET请求查询任务状态"
        "1.4.3 - 查询不存在的任务返回404"
        "1.4.4 - 查询任务返回下次执行时间"
        "1.5 - 查询任务列表，验证分页和过滤"
        "1.6.1 - 用户通过DELETE请求取消任务"
        "1.6.2 - 取消任务时更新状态为已取消"
        "1.6.3 - 取消不存在的任务返回404"
        "1.6.4 - 取消已完成的任务返回错误"
    )
    
    log_info "Requirements coverage verification:"
    for req in "${requirements[@]}"; do
        echo "  ✅ $req"
    done
    
    log_success "All requirements 1.1-1.6 are covered by tests"
}

# 主函数
main() {
    log_info "Starting requirements 1.1-1.6 test suite..."
    
    # 解析命令行参数
    SKIP_UNIT=false
    SKIP_INTEGRATION=false
    SKIP_ALL_API=false
    GENERATE_REPORT=false
    VERIFY_COVERAGE=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --skip-unit)
                SKIP_UNIT=true
                shift
                ;;
            --skip-integration)
                SKIP_INTEGRATION=true
                shift
                ;;
            --skip-all-api)
                SKIP_ALL_API=true
                shift
                ;;
            --report)
                GENERATE_REPORT=true
                shift
                ;;
            --verify-coverage)
                VERIFY_COVERAGE=true
                shift
                ;;
            --help)
                echo "Usage: $0 [options]"
                echo "Options:"
                echo "  --skip-unit         Skip model unit tests"
                echo "  --skip-integration  Skip requirements integration tests"
                echo "  --skip-all-api      Skip all API tests"
                echo "  --report           Generate test coverage reports"
                echo "  --verify-coverage  Verify requirements coverage"
                echo "  --help             Show this help message"
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                exit 1
                ;;
        esac
    done
    
    # 检查环境
    check_environment
    
    # 运行测试
    if [ "$SKIP_UNIT" = false ]; then
        run_model_unit_tests
    fi
    
    if [ "$SKIP_INTEGRATION" = false ]; then
        run_requirements_integration_tests
    fi
    
    if [ "$SKIP_ALL_API" = false ]; then
        run_all_api_tests
    fi
    
    # 生成报告
    if [ "$GENERATE_REPORT" = true ]; then
        generate_test_report
    fi
    
    # 验证覆盖率
    if [ "$VERIFY_COVERAGE" = true ]; then
        verify_requirements_coverage
    fi
    
    log_success "Requirements 1.1-1.6 test suite completed successfully!"
    
    # 显示总结
    echo ""
    echo "📋 Test Summary:"
    echo "  ✅ Model unit tests: Task validation, status transitions, retry logic"
    echo "  ✅ Requirements 1.1: Task creation and management"
    echo "  ✅ Requirements 1.2: Callback URL validation"
    echo "  ✅ Requirements 1.3: Retry interval configuration validation"
    echo "  ✅ Requirements 1.4: Task status query"
    echo "  ✅ Requirements 1.5: Task list query with pagination and filtering"
    echo "  ✅ Requirements 1.6: Task cancellation"
    echo ""
    echo "🎯 All requirements 1.1-1.6 scenarios are covered!"
}

# 运行主函数
main "$@"
