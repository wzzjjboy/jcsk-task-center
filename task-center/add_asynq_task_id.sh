#!/bin/bash

# 为所有集成测试文件中的Task结构体添加AsynqTaskID字段

files=(
    "internal/integration/end_to_end_test.go"
    "internal/integration/callback_execution_test.go"
    "internal/integration/retry_mechanism_test.go"
    "internal/integration/simple_database_test.go"
)

for file in "${files[@]}"; do
    echo "Adding AsynqTaskID to $file..."
    
    # 在ID字段后添加AsynqTaskID字段
    # 匹配模式：ID: "任务ID",
    # 替换为：ID: "任务ID", AsynqTaskID: "asynq_任务ID",
    sed -i '' 's/ID:          "\([^"]*\)",$/ID:          "\1",\
		AsynqTaskID: "asynq_\1",/g' "$file"
    
    echo "Added AsynqTaskID to $file"
done

echo "All files updated!"
