#!/usr/bin/env bash
set -euo pipefail

FILE_PATH=$(echo "$CLAUDE_TOOL_INPUT" | jq -r '.file_path // empty')

if [ -z "$FILE_PATH" ] || [ ! -f "$FILE_PATH" ]; then
    exit 0
fi

echo ":: format-go on $FILE_PATH"

# 格式化
go tool goimports -w "$FILE_PATH"
go tool gofumpt -w "$FILE_PATH"

# 用 gopls check 获取诊断（比启动完整 LSP 轻量）
DIAGNOSTICS="$(gopls check "$FILE_PATH" 2>&1)"

if [[ "$DIAGNOSTICS" ]]; then
  # 将诊断以 JSON 格式返回给 Claude，追加到 tool result 中
  echo "{\"type\": \"text\", \"text\": \"gopls diagnostics for $FILE_PATH:\n$DIAGNOSTICS\"}"
fi

# Lint（只扫改动文件，快）
(cd "$(dirname "$FILE_PATH")" && go vet .)
go tool golangci-lint run "$FILE" 2>&1 | head -20

# 安全扫描（只扫改动文件）
gosec -quiet "$FILE" 2>&1

# 特定文件触发代码生成
if grep -q '//go:generate' "$FILE"; then
  go generate "$PKG"
fi
