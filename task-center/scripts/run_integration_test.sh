#!/bin/bash

# 集成测试运行脚本

set -e

echo "🚀 开始集成测试准备..."

# 检查必要的工具
check_command() {
    if ! command -v $1 &> /dev/null; then
        echo "❌ $1 未安装，请先安装"
        exit 1
    fi
}

echo "检查必要工具..."
check_command go
check_command redis-server

# 检查Redis是否运行
if ! redis-cli ping &> /dev/null; then
    echo "⚠️  Redis未运行，尝试启动Redis..."
    if command -v brew &> /dev/null; then
        brew services start redis
    else
        echo "请手动启动Redis服务"
        exit 1
    fi
    
    # 等待Redis启动
    sleep 2
    if ! redis-cli ping &> /dev/null; then
        echo "❌ Redis启动失败"
        exit 1
    fi
fi

echo "✅ Redis运行正常"

# 构建应用
echo "构建应用..."
go build -o bin/callback-task-system ./callbacktasksystemapi.go
echo "✅ 应用构建完成"

# 清理测试数据
echo "清理测试数据..."
redis-cli -n 14 FLUSHDB > /dev/null
redis-cli -n 15 FLUSHDB > /dev/null
echo "✅ 测试数据清理完成"

# 启动服务
echo "启动测试服务..."
./bin/callback-task-system -f etc/test.yaml &
SERVER_PID=$!

# 等待服务启动
echo "等待服务启动..."
sleep 5

# 检查服务是否启动成功
if ! kill -0 $SERVER_PID 2>/dev/null; then
    echo "❌ 服务启动失败"
    exit 1
fi

# 运行集成测试
echo "运行集成测试..."
cd scripts
go run integration_test.go

TEST_RESULT=$?

# 清理
echo "清理测试环境..."
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true

# 清理测试数据
redis-cli -n 14 FLUSHDB > /dev/null
redis-cli -n 15 FLUSHDB > /dev/null

if [ $TEST_RESULT -eq 0 ]; then
    echo "🎉 集成测试全部通过！"
else
    echo "❌ 集成测试失败"
    exit 1
fi
