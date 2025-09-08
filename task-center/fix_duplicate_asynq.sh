#!/bin/bash

# 清理重复的AsynqTaskID字段

files=(
    "internal/integration/end_to_end_test.go"
    "internal/integration/callback_execution_test.go"
    "internal/integration/retry_mechanism_test.go"
    "internal/integration/simple_database_test.go"
)

for file in "${files[@]}"; do
    echo "Fixing duplicate AsynqTaskID in $file..."
    
    # 删除重复的AsynqTaskID行
    sed -i '' '/AsynqTaskID:/N;s/AsynqTaskID: "[^"]*",\n[[:space:]]*AsynqTaskID: "[^"]*",/AsynqTaskID: "asynq_\1",/g' "$file"
    
    # 更简单的方法：删除连续的重复行
    awk '!seen[$0]++' "$file" > "${file}.tmp" && mv "${file}.tmp" "$file"
    
    echo "Fixed $file"
done

echo "All duplicate AsynqTaskID fields cleaned!"
