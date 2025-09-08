#!/bin/bash

# 回调任务系统部署脚本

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

# 检查命令是否存在
check_command() {
    if ! command -v $1 &> /dev/null; then
        log_error "$1 未安装，请先安装"
        exit 1
    fi
}

# 显示帮助信息
show_help() {
    echo "回调任务系统部署脚本"
    echo ""
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -e, --env ENV        部署环境 (dev|test|prod) [默认: dev]"
    echo "  -m, --mode MODE      部署模式 (docker|k8s) [默认: docker]"
    echo "  -h, --help          显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 -e prod -m docker    # 使用Docker部署到生产环境"
    echo "  $0 -e dev -m k8s        # 使用Kubernetes部署到开发环境"
}

# 默认参数
ENV="dev"
MODE="docker"

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        -e|--env)
            ENV="$2"
            shift 2
            ;;
        -m|--mode)
            MODE="$2"
            shift 2
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            log_error "未知参数: $1"
            show_help
            exit 1
            ;;
    esac
done

# 验证参数
if [[ ! "$ENV" =~ ^(dev|test|prod)$ ]]; then
    log_error "无效的环境: $ENV"
    exit 1
fi

if [[ ! "$MODE" =~ ^(docker|k8s)$ ]]; then
    log_error "无效的部署模式: $MODE"
    exit 1
fi

log_info "开始部署回调任务系统..."
log_info "环境: $ENV"
log_info "模式: $MODE"

# 检查必要的工具
log_info "检查必要工具..."
check_command go

if [[ "$MODE" == "docker" ]]; then
    check_command docker
    check_command docker-compose
elif [[ "$MODE" == "k8s" ]]; then
    check_command kubectl
fi

# 构建应用
log_info "构建应用..."
go build -o bin/callback-task-system ./callbacktasksystemapi.go
log_success "应用构建完成"

# 根据部署模式执行部署
if [[ "$MODE" == "docker" ]]; then
    deploy_docker
elif [[ "$MODE" == "k8s" ]]; then
    deploy_k8s
fi

log_success "部署完成！"

# Docker部署函数
deploy_docker() {
    log_info "使用Docker Compose部署..."
    
    if [[ "$ENV" == "dev" ]]; then
        COMPOSE_FILE="docker-compose.dev.yml"
    else
        COMPOSE_FILE="docker-compose.yml"
    fi
    
    # 停止现有服务
    log_info "停止现有服务..."
    docker-compose -f $COMPOSE_FILE down || true
    
    # 构建镜像
    log_info "构建Docker镜像..."
    docker-compose -f $COMPOSE_FILE build
    
    # 启动服务
    log_info "启动服务..."
    docker-compose -f $COMPOSE_FILE up -d
    
    # 等待服务启动
    log_info "等待服务启动..."
    sleep 10
    
    # 检查服务状态
    log_info "检查服务状态..."
    docker-compose -f $COMPOSE_FILE ps
    
    log_success "Docker部署完成"
    log_info "访问地址: http://localhost:8888"
    log_info "Grafana: http://localhost:3000 (admin/admin123456)"
    log_info "Prometheus: http://localhost:9090"
}

# Kubernetes部署函数
deploy_k8s() {
    log_info "使用Kubernetes部署..."
    
    # 检查kubectl连接
    if ! kubectl cluster-info &> /dev/null; then
        log_error "无法连接到Kubernetes集群"
        exit 1
    fi
    
    # 创建命名空间
    log_info "创建命名空间..."
    kubectl apply -f k8s/namespace.yaml
    
    # 应用配置
    log_info "应用配置..."
    kubectl apply -f k8s/configmap.yaml
    
    # 部署服务
    log_info "部署服务..."
    kubectl apply -f k8s/
    
    # 等待部署完成
    log_info "等待部署完成..."
    kubectl rollout status deployment/callback-task-system -n callback-task-system
    
    # 显示服务信息
    log_info "服务信息:"
    kubectl get pods,svc -n callback-task-system
    
    log_success "Kubernetes部署完成"
}
