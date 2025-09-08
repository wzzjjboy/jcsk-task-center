#!/bin/bash

# 修复嵌套的NullableJSON结构

files=(
    "internal/integration/callback_execution_test.go"
    "internal/integration/retry_mechanism_test.go"
    "internal/integration/simple_database_test.go"
)

for file in "${files[@]}"; do
    echo "Fixing nested NullableJSON in $file..."
    
    # 修复嵌套的NullableJSON结构
    # 从: model.NullableJSON{RawMessage: model.NullableJSON{RawMessage: json.RawMessage(`...`), Valid: true}, Valid: true}
    # 到: model.NullableJSON{RawMessage: json.RawMessage(`...`), Valid: true}
    sed -i '' 's/model\.NullableJSON{RawMessage: model\.NullableJSON{RawMessage: json\.RawMessage(/model.NullableJSON{RawMessage: json.RawMessage(/g' "$file"
    sed -i '' 's/`), Valid: true}, Valid: true}/`), Valid: true}/g' "$file"
    
    echo "Fixed $file"
done

echo "All nested NullableJSON structures fixed!"
