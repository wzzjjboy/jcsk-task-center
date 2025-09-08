#!/bin/bash

# 邮件服务启动脚本
# 用于启动所有依赖的基础服务

set -e

echo "🚀 启动邮件服务系统..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker未运行，请先启动Docker"
    exit 1
fi

# 检查docker-compose是否存在
if ! command -v docker-compose &> /dev/null; then
    echo "❌ docker-compose未安装，请先安装docker-compose"
    exit 1
fi

echo "📦 启动基础服务容器..."

# 进入部署目录
cd deploy

# 启动所有服务
docker-compose up -d

echo "⏳ 等待服务启动..."
sleep 10

# 检查服务状态
echo "📊 检查服务状态..."

services=("mysql" "redis" "prometheus" "grafana")
for service in "${services[@]}"; do
    if docker-compose ps | grep -q "${service}.*Up"; then
        echo "✅ ${service} 服务运行正常"
    else
        echo "❌ ${service} 服务启动失败"
        docker-compose logs ${service}
    fi
done

echo ""
echo "🎯 服务访问地址："
echo "📊 Grafana监控面板: http://localhost:3000 (admin/admin123)"
echo "📈 Prometheus监控: http://localhost:9090"
echo "🗄️  MySQL数据库: localhost:3306 (jcsk_user/jcsk_pass)"
echo "🔴 Redis缓存: localhost:6379"
echo "📨 消息中心服务: http://localhost:8091 (需要独立启动)"

echo ""
echo "📝 数据库连接信息："
echo "Host: localhost"
echo "Port: 3306"
echo "Database: jcsk_db"
echo "Username: jcsk_user"
echo "Password: jcsk_pass"

echo ""
echo "🎉 所有基础服务已启动完成！"
echo "💡 现在可以启动邮件服务应用："
echo "   cd email-service && go run emailservice.go -f etc/emailservice.yaml"
