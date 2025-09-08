#!/bin/bash

# 数据库迁移脚本
set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 默认配置
CONFIG_FILE="etc/callbacktasksystemapi.yaml"
ACTION="up"
STEPS=0
NAME=""

# 显示帮助信息
show_help() {
    echo -e "${BLUE}数据库迁移工具${NC}"
    echo -e "${BLUE}=================${NC}"
    echo ""
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -f, --config FILE     配置文件路径 (默认: etc/callbacktasksystemapi.yaml)"
    echo "  -a, --action ACTION   迁移操作: up, down, status, create (默认: up)"
    echo "  -s, --steps STEPS     迁移步数，0表示全部 (默认: 0)"
    echo "  -n, --name NAME       创建迁移时的名称"
    echo "  -h, --help           显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0                                    # 应用所有待处理的迁移"
    echo "  $0 -a status                         # 查看迁移状态"
    echo "  $0 -a down -s 1                      # 回滚最后一个迁移"
    echo "  $0 -a create -n \"add user table\"     # 创建新的迁移文件"
    echo ""
}

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        -f|--config)
            CONFIG_FILE="$2"
            shift 2
            ;;
        -a|--action)
            ACTION="$2"
            shift 2
            ;;
        -s|--steps)
            STEPS="$2"
            shift 2
            ;;
        -n|--name)
            NAME="$2"
            shift 2
            ;;
        -h|--help)
            show_help
            exit 0
            ;;
        *)
            echo -e "${RED}未知选项: $1${NC}"
            show_help
            exit 1
            ;;
    esac
done

# 检查配置文件是否存在
if [ ! -f "$CONFIG_FILE" ]; then
    echo -e "${RED}❌ 配置文件不存在: $CONFIG_FILE${NC}"
    exit 1
fi

# 检查migrations目录是否存在
if [ ! -d "migrations" ]; then
    echo -e "${YELLOW}📁 创建migrations目录...${NC}"
    mkdir -p migrations
fi

# 构建迁移工具
echo -e "${YELLOW}🔨 构建迁移工具...${NC}"
if ! go build -o bin/migrate cmd/migrate/main.go; then
    echo -e "${RED}❌ 构建迁移工具失败${NC}"
    exit 1
fi

# 执行迁移操作
echo -e "${BLUE}🚀 执行迁移操作: $ACTION${NC}"

case $ACTION in
    "up")
        if [ $STEPS -eq 0 ]; then
            echo -e "${YELLOW}📈 应用所有待处理的迁移...${NC}"
            ./bin/migrate -f "$CONFIG_FILE" -action up
        else
            echo -e "${YELLOW}📈 应用 $STEPS 个迁移...${NC}"
            ./bin/migrate -f "$CONFIG_FILE" -action up -steps $STEPS
        fi
        ;;
    "down")
        if [ $STEPS -eq 0 ]; then
            echo -e "${RED}❌ 回滚操作必须指定步数${NC}"
            echo -e "${YELLOW}💡 使用 -s 参数指定要回滚的步数${NC}"
            exit 1
        fi
        echo -e "${YELLOW}📉 回滚 $STEPS 个迁移...${NC}"
        ./bin/migrate -f "$CONFIG_FILE" -action down -steps $STEPS
        ;;
    "status")
        echo -e "${YELLOW}📊 查看迁移状态...${NC}"
        ./bin/migrate -f "$CONFIG_FILE" -action status
        ;;
    "create")
        if [ -z "$NAME" ]; then
            echo -e "${RED}❌ 创建迁移需要指定名称${NC}"
            echo -e "${YELLOW}💡 使用 -n 参数指定迁移名称${NC}"
            exit 1
        fi
        echo -e "${YELLOW}📝 创建新迁移: $NAME${NC}"
        ./bin/migrate -f "$CONFIG_FILE" -action create -name "$NAME"
        ;;
    *)
        echo -e "${RED}❌ 未知操作: $ACTION${NC}"
        show_help
        exit 1
        ;;
esac

echo -e "${GREEN}✅ 迁移操作完成！${NC}"

# 清理
if [ -f "bin/migrate" ]; then
    rm bin/migrate
fi
