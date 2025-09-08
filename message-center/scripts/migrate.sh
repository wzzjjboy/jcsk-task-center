#!/bin/bash

# 数据库迁移脚本
# 用法: ./scripts/migrate.sh [up|down|init]

set -e

# 数据库配置
DB_HOST=${DB_HOST:-"localhost"}
DB_PORT=${DB_PORT:-"3306"}
DB_USER=${DB_USER:-"root"}
DB_PASSWORD=${DB_PASSWORD:-"root123"}
DB_NAME=${DB_NAME:-"message_center"}
DOCKER_CONTAINER=${DOCKER_CONTAINER:-"jcsk-mysql"}

# 检查是否使用Docker容器
USE_DOCKER=${USE_DOCKER:-"true"}

# MySQL连接参数
if [ "$USE_DOCKER" = "true" ]; then
    # 使用Docker容器连接
    MYSQL_CMD="docker exec -i $DOCKER_CONTAINER mysql -u${DB_USER}"
    if [ -n "$DB_PASSWORD" ]; then
        MYSQL_CMD="$MYSQL_CMD -p${DB_PASSWORD}"
    fi
else
    # 直接连接到MySQL
    MYSQL_CMD="mysql -h${DB_HOST} -P${DB_PORT} -u${DB_USER}"
    if [ -n "$DB_PASSWORD" ]; then
        MYSQL_CMD="$MYSQL_CMD -p${DB_PASSWORD}"
    fi
fi

# 检查MySQL连接
check_mysql_connection() {
    echo "检查MySQL连接..."
    if [ "$USE_DOCKER" = "true" ]; then
        echo "使用Docker容器: $DOCKER_CONTAINER"
        # 检查Docker容器是否运行
        if ! docker ps | grep -q "$DOCKER_CONTAINER"; then
            echo "错误: Docker容器 $DOCKER_CONTAINER 未运行"
            echo "请先启动MySQL容器: docker-compose up -d mysql"
            exit 1
        fi
    fi

    if ! $MYSQL_CMD -e "SELECT 1;" > /dev/null 2>&1; then
        echo "错误: 无法连接到MySQL数据库"
        if [ "$USE_DOCKER" = "true" ]; then
            echo "请检查Docker容器配置: container=$DOCKER_CONTAINER, user=$DB_USER"
        else
            echo "请检查数据库配置: host=$DB_HOST, port=$DB_PORT, user=$DB_USER"
        fi
        exit 1
    fi
    echo "MySQL连接正常"
}

# 创建数据库
create_database() {
    echo "创建数据库 $DB_NAME..."
    $MYSQL_CMD -e "CREATE DATABASE IF NOT EXISTS $DB_NAME DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
    echo "数据库创建完成"
}

# 执行迁移 - 向上
migrate_up() {
    echo "执行数据库迁移 (up)..."
    if [ "$USE_DOCKER" = "true" ]; then
        $MYSQL_CMD $DB_NAME < sql/migrations/001_initial_schema.up.sql
    else
        $MYSQL_CMD $DB_NAME < sql/migrations/001_initial_schema.up.sql
    fi
    echo "迁移完成"
}

# 执行迁移 - 向下（回滚）
migrate_down() {
    echo "执行数据库回滚 (down)..."
    if [ "$USE_DOCKER" = "true" ]; then
        $MYSQL_CMD $DB_NAME < sql/migrations/001_initial_schema.down.sql
    else
        $MYSQL_CMD $DB_NAME < sql/migrations/001_initial_schema.down.sql
    fi
    echo "回滚完成"
}

# 初始化数据库（包含测试数据）
init_database() {
    echo "初始化数据库..."
    create_database
    migrate_up
    echo "数据库初始化完成"
}

# 显示帮助信息
show_help() {
    echo "数据库迁移工具"
    echo ""
    echo "用法: $0 [命令]"
    echo ""
    echo "命令:"
    echo "  up      执行数据库迁移"
    echo "  down    回滚数据库迁移"
    echo "  init    初始化数据库（创建数据库+执行迁移）"
    echo "  help    显示帮助信息"
    echo ""
    echo "环境变量:"
    echo "  DB_HOST         数据库主机 (默认: localhost)"
    echo "  DB_PORT         数据库端口 (默认: 3306)"
    echo "  DB_USER         数据库用户 (默认: root)"
    echo "  DB_PASSWORD     数据库密码 (默认: root123)"
    echo "  DB_NAME         数据库名称 (默认: message_center)"
    echo "  USE_DOCKER      是否使用Docker (默认: true)"
    echo "  DOCKER_CONTAINER Docker容器名称 (默认: jcsk-mysql)"
    echo ""
    echo "示例:"
    echo "  $0 init"
    echo "  DB_PASSWORD=mypass $0 up"
    echo "  DB_HOST=192.168.1.100 DB_USER=admin $0 down"
}

# 主逻辑
case "${1:-help}" in
    "up")
        check_mysql_connection
        migrate_up
        ;;
    "down")
        check_mysql_connection
        migrate_down
        ;;
    "init")
        check_mysql_connection
        init_database
        ;;
    "help"|*)
        show_help
        ;;
esac
