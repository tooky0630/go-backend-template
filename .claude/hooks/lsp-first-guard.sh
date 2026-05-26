#!/usr/bin/env bash
# PreToolUse(Grep) — 检测搜索 Go 符号时提示改用 LSP。
set -uo pipefail

INPUT="$(cat)"
PATTERN="$(echo "$INPUT" | jq -r '.tool_input.pattern // empty')"
INCLUDE="$(echo "$INPUT" | jq -r '.tool_input.glob // .tool_input.include // empty')"

# 只在搜索 .go 文件或未限定文件类型时介入
if [ -n "$INCLUDE" ] && [[ "$INCLUDE" != *".go"* ]]; then
  exit 0
fi

# 像 Go 符号的命名：驼峰或帕斯卡且无正则元字符
if echo "$PATTERN" | grep -qE '^[a-zA-Z][a-zA-Z0-9_]+$' \
   && echo "$PATTERN" | grep -qE '[A-Z]'; then

  HINT="[LSP hint] pattern '$PATTERN' 看起来是 Go 符号。请优先用 LSP(operation: 'workspaceSymbol' / 'findReferences' / 'goToDefinition') 替代 Grep，可获得 scope-aware 的精确结果。"

  jq -n --arg ctx "$HINT" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      additionalContext: $ctx
    }
  }'
fi

exit 0
