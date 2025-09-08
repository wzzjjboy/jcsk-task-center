#!/bin/bash

# 设置环境变量
export DATA_SOURCE="root:password@tcp(localhost:3306)/message_center?charset=utf8mb4&parseTime=true&loc=Local"

# 启动服务
echo "Starting Message Center Service..."
echo "Config file: etc/message-center.yaml"
echo "Data Source: $DATA_SOURCE"

# 检查配置文件是否存在
if [ ! -f "etc/message-center.yaml" ]; then
    echo "Error: Configuration file etc/message-center.yaml not found!"
    exit 1
fi

# 检查二进制文件是否存在
if [ ! -f "bin/messagecenter" ]; then
    echo "Building message center..."
    go build -o bin/messagecenter .
    if [ $? -ne 0 ]; then
        echo "Error: Failed to build message center!"
        exit 1
    fi
fi

# 启动服务
echo "Starting service on port 8888..."
./bin/messagecenter -f etc/message-center.yaml
