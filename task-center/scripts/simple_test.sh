#!/bin/bash

# 简单的集成测试脚本

set -e

echo "🚀 开始简单集成测试..."

# 构建应用
echo "1. 构建应用..."
go build -o bin/callback-task-system ./callbacktasksystemapi.go
echo "✅ 应用构建成功"

# 运行单元测试
echo "2. 运行单元测试..."
go test ./internal/metrics -v
go test ./internal/alert -v
go test ./internal/model -v
echo "✅ 单元测试通过"

# 检查代码格式
echo "3. 检查代码格式..."
if ! gofmt -l . | grep -q .; then
    echo "✅ 代码格式正确"
else
    echo "⚠️  代码格式需要调整："
    gofmt -l .
fi

# 检查代码质量
echo "4. 检查代码质量..."
if command -v golint &> /dev/null; then
    golint ./...
    echo "✅ 代码质量检查完成"
else
    echo "⚠️  golint 未安装，跳过代码质量检查"
fi

# 检查依赖
echo "5. 检查依赖..."
go mod verify
echo "✅ 依赖检查通过"

echo "🎉 简单集成测试完成！"
