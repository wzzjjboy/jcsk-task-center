#!/bin/bash

# 集成测试运行脚本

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

# 检查Docker是否运行
check_docker() {
    log_info "Checking Docker..."
    if ! docker info > /dev/null 2>&1; then
        log_error "Docker is not running. Please start Docker first."
        exit 1
    fi
    log_success "Docker is running"
}

# 检查依赖
check_dependencies() {
    log_info "Checking dependencies..."
    
    # 检查Go
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed"
        exit 1
    fi
    
    # 检查Go版本
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "Go version: $GO_VERSION"
    
    # 检查testcontainers依赖
    if ! go list -m github.com/testcontainers/testcontainers-go > /dev/null 2>&1; then
        log_warning "testcontainers-go not found, installing..."
        go get github.com/testcontainers/testcontainers-go
        go get github.com/testcontainers/testcontainers-go/modules/mysql
        go get github.com/testcontainers/testcontainers-go/modules/redis
    fi
    
    # 检查测试依赖
    if ! go list -m github.com/stretchr/testify > /dev/null 2>&1; then
        log_warning "testify not found, installing..."
        go get github.com/stretchr/testify/suite
        go get github.com/stretchr/testify/assert
        go get github.com/stretchr/testify/require
    fi
    
    log_success "Dependencies checked"
}

# 清理函数
cleanup() {
    log_info "Cleaning up..."
    
    # 停止所有测试容器
    docker ps -a --filter "label=org.testcontainers=true" --format "{{.ID}}" | xargs -r docker rm -f
    
    # 清理测试网络
    docker network ls --filter "label=org.testcontainers=true" --format "{{.ID}}" | xargs -r docker network rm
    
    log_success "Cleanup completed"
}

# 设置清理陷阱
trap cleanup EXIT

# 运行单元测试
run_unit_tests() {
    log_info "Running unit tests..."
    
    cd "$(dirname "$0")/.."
    
    # 运行单元测试
    if go test -v -race -coverprofile=coverage.out ./internal/...; then
        log_success "Unit tests passed"
        
        # 生成覆盖率报告
        if command -v go &> /dev/null; then
            go tool cover -html=coverage.out -o coverage.html
            log_info "Coverage report generated: coverage.html"
            
            # 显示覆盖率统计
            COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}')
            log_info "Total coverage: $COVERAGE"
        fi
    else
        log_error "Unit tests failed"
        return 1
    fi
}

# 运行集成测试
run_integration_tests() {
    log_info "Running integration tests..."
    
    cd "$(dirname "$0")/.."
    
    # 设置环境变量
    export INTEGRATION_TEST=1
    export CGO_ENABLED=1
    
    # 运行集成测试
    if go test -v -tags=integration -timeout=10m ./internal/integration/...; then
        log_success "Integration tests passed"
    else
        log_error "Integration tests failed"
        return 1
    fi
}

# 运行性能测试
run_performance_tests() {
    log_info "Running performance tests..."
    
    cd "$(dirname "$0")/.."
    
    # 运行基准测试
    if go test -v -bench=. -benchmem -timeout=5m ./internal/performance/...; then
        log_success "Performance tests completed"
    else
        log_warning "Performance tests failed or not found"
    fi
}

# 生成测试报告
generate_test_report() {
    log_info "Generating test report..."
    
    cd "$(dirname "$0")/.."
    
    # 创建报告目录
    mkdir -p reports
    
    # 生成JUnit格式的测试报告
    if command -v go-junit-report &> /dev/null; then
        go test -v ./... 2>&1 | go-junit-report > reports/junit.xml
        log_info "JUnit report generated: reports/junit.xml"
    else
        log_warning "go-junit-report not found, skipping JUnit report"
    fi
    
    # 生成覆盖率报告
    if [ -f coverage.out ]; then
        go tool cover -html=coverage.out -o reports/coverage.html
        log_info "Coverage report generated: reports/coverage.html"
    fi
    
    log_success "Test report generated"
}

# 主函数
main() {
    log_info "Starting integration test suite..."
    
    # 解析命令行参数
    SKIP_UNIT=false
    SKIP_INTEGRATION=false
    SKIP_PERFORMANCE=false
    GENERATE_REPORT=false
    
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
            --skip-performance)
                SKIP_PERFORMANCE=true
                shift
                ;;
            --report)
                GENERATE_REPORT=true
                shift
                ;;
            --help)
                echo "Usage: $0 [options]"
                echo "Options:"
                echo "  --skip-unit         Skip unit tests"
                echo "  --skip-integration  Skip integration tests"
                echo "  --skip-performance  Skip performance tests"
                echo "  --report           Generate test reports"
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
    check_docker
    check_dependencies
    
    # 运行测试
    if [ "$SKIP_UNIT" = false ]; then
        run_unit_tests
    fi
    
    if [ "$SKIP_INTEGRATION" = false ]; then
        run_integration_tests
    fi
    
    if [ "$SKIP_PERFORMANCE" = false ]; then
        run_performance_tests
    fi
    
    # 生成报告
    if [ "$GENERATE_REPORT" = true ]; then
        generate_test_report
    fi
    
    log_success "All tests completed successfully!"
}

# 运行主函数
main "$@"
