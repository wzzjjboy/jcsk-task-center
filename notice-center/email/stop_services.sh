#!/bin/bash

# 邮件服务停止脚本
# 用于停止所有依赖的基础服务

set -e

echo "🛑 停止邮件服务系统..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker未运行"
    exit 1
fi

# 检查docker-compose是否存在
if ! command -v docker-compose &> /dev/null; then
    echo "❌ docker-compose未安装"
    exit 1
fi

echo "📦 停止基础服务容器..."

# 进入部署目录
cd deploy

# 停止所有服务
docker-compose down

echo "🧹 清理完成的容器..."
docker container prune -f

echo ""
echo "✅ 所有服务已停止"
echo "💡 如需完全清理数据，可运行："
echo "   cd deploy && docker-compose down -v"
