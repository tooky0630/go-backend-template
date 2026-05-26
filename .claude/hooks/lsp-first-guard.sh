#!/bin/bash
# .claude/hooks/lsp-first-guard.sh
# PreToolUse(Grep) 触发：检测是否在搜索代码符号

INPUT="$(cat)"
PATTERN="$(echo "$INPUT" | jq -r '.tool_input.pattern // empty')"
INCLUDE="$(echo "$INPUT" | jq -r '.tool_input.include // empty')"

# 只拦截对 .go 文件的搜索
[[ "$INCLUDE" == *".go"* || "$INCLUDE" == "" ]] || exit 0

# 检测是否像代码符号（驼峰 / 帕斯卡命名）
IS_SYMBOL=false
if echo "$PATTERN" | grep -qE '^[a-z][a-zA-Z0-9]+$|^[A-Z][a-zA-Z0-9]+$'; then
  IS_SYMBOL=true
fi

if [[ "$IS_SYMBOL" == "true" ]]; then
  # 返回提示，建议改用 LSP（exit 0 不阻断，只是加建议）
  echo "{\"type\": \"text\", \"text\": \"[LSP hint] '$PATTERN' looks like a Go symbol. Consider using LSP(operation: 'findReferences', symbol: '$PATTERN') instead of Grep for precise, scope-aware results.\"}"
fi

exit 0  # 不阻断，只是提示