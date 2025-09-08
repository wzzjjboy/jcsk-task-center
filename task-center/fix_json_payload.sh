#!/bin/bash

# 修复所有集成测试文件中的json.RawMessage为NullableJSON

files=(
    "internal/integration/callback_execution_test.go"
    "internal/integration/retry_mechanism_test.go"
    "internal/integration/simple_database_test.go"
)

for file in "${files[@]}"; do
    echo "Fixing $file..."
    
    # 替换 json.RawMessage(`...`) 为 model.NullableJSON{RawMessage: json.RawMessage(`...`), Valid: true}
    sed -i '' 's/json\.RawMessage(`\([^`]*\)`)/model.NullableJSON{RawMessage: json.RawMessage(`\1`), Valid: true}/g' "$file"
    
    # 处理特殊情况：fmt.Sprintf
    sed -i '' 's/json\.RawMessage(fmt\.Sprintf(`\([^`]*\)`, \([^)]*\)))/model.NullableJSON{RawMessage: json.RawMessage(fmt.Sprintf(`\1`, \2)), Valid: true}/g' "$file"
    
    echo "Fixed $file"
done

echo "All files fixed!"
