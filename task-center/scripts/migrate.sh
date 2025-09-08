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

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查MySQL连接
check_mysql_connection() {
    log_info "检查MySQL连接..."
    if ! mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" -e "SELECT 1;" > /dev/null 2>&1; then
        log_error "无法连接到MySQL数据库"
        log_error "请检查连接参数: $DB_USER@$DB_HOST:$DB_PORT"
        exit 1
    fi
    log_info "MySQL连接成功"
}

# 创建数据库
create_database() {
    log_info "创建数据库 $DB_NAME..."
    mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" -e "
        CREATE DATABASE IF NOT EXISTS $DB_NAME 
        CHARACTER SET utf8mb4 
        COLLATE utf8mb4_unicode_ci;
    "
    log_info "数据库创建完成"
}

# 执行迁移
migrate_up() {
    log_info "开始执行数据库迁移..."
    
    # 按顺序执行迁移文件
    for migration_file in migrations/*.sql; do
        if [ -f "$migration_file" ]; then
            log_info "执行迁移文件: $migration_file"
            mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" "$DB_NAME" < "$migration_file"
        fi
    done
    
    log_info "数据库迁移完成"
}

# 回滚迁移
migrate_down() {
    log_warn "开始回滚数据库..."
    
    # 删除所有表（谨慎操作）
    mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" "$DB_NAME" -e "
        SET FOREIGN_KEY_CHECKS = 0;
        DROP TABLE IF EXISTS callback_metrics;
        DROP TABLE IF EXISTS task_metrics;
        DROP TABLE IF EXISTS execution_logs;
        DROP TABLE IF EXISTS tasks;
        SET FOREIGN_KEY_CHECKS = 1;
    "
    
    log_info "数据库回滚完成"
}

# 重置数据库
reset_database() {
    log_warn "重置数据库 $DB_NAME..."
    
    # 删除并重新创建数据库
    mysql -h"$DB_HOST" -P"$DB_PORT" -u"$DB_USER" -p"$DB_PASSWORD" -e "
        DROP DATABASE IF EXISTS $DB_NAME;
    "
    
    create_database
    migrate_up
    
    log_info "数据库重置完成"
}

# 显示帮助信息
show_help() {
    echo "数据库迁移工具"
    echo ""
    echo "用法:"
    echo "  $0 up      - 执行数据库迁移"
    echo "  $0 down    - 回滚数据库迁移"
    echo "  $0 reset   - 重置数据库"
    echo "  $0 help    - 显示帮助信息"
    echo ""
    echo "环境变量:"
    echo "  DB_HOST     - 数据库主机 (默认: localhost)"
    echo "  DB_PORT     - 数据库端口 (默认: 3306)"
    echo "  DB_USER     - 数据库用户 (默认: root)"
    echo "  DB_PASSWORD - 数据库密码 (默认: 空)"
    echo "  DB_NAME     - 数据库名称 (默认: callback_task_system)"
}

# 主函数
main() {
    case "${1:-help}" in
        "up")
            check_mysql_connection
            create_database
            migrate_up
            ;;
        "down")
            check_mysql_connection
            migrate_down
            ;;
        "reset")
            check_mysql_connection
            reset_database
            ;;
        "help"|*)
            show_help
            ;;
    esac
}

# 执行主函数
main "$@"
