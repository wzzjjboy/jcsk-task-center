#!/bin/bash

# 启动测试服务器脚本

echo "=== 启动 Message Center 测试服务器 ==="

# 检查二进制文件是否存在
if [ ! -f "bin/message-center" ]; then
    echo "错误: 二进制文件 bin/message-center 不存在"
    echo "请先运行: go build -o bin/message-center ."
    exit 1
fi

# 检查配置文件是否存在
if [ ! -f "etc/message-center.yaml" ]; then
    echo "错误: 配置文件 etc/message-center.yaml 不存在"
    exit 1
fi

# 创建日志目录
mkdir -p logs

echo "启动服务器..."
echo "配置文件: etc/message-center.yaml"
echo "监听地址: http://localhost:8888"
echo "API文档: http://localhost:8888/api/v1"
echo

# 启动服务器
./bin/message-center -f etc/message-center.yaml

echo "服务器已停止"
