#!/usr/bin/env bash
# PostToolUse(Edit|Write) — 对刚改动的 .go 文件做格式化、诊断、lint、安全扫描。
# 注意：不要用 `set -e`，否则任一子命令非 0 退出都会让 hook 中断，把信息吃掉。
set -uo pipefail

FILE_PATH=$(echo "$CLAUDE_TOOL_INPUT" | jq -r '.file_path // empty')

# 只处理存在的 .go 文件
[ -n "$FILE_PATH" ] && [ -f "$FILE_PATH" ] || exit 0
[[ "$FILE_PATH" == *.go ]] || exit 0

PKG_DIR="$(dirname "$FILE_PATH")"

# 收集诊断输出，用真换行符分隔
NL=$'\n'
NOTES=""
append_note() {
  local title="$1" body="$2"
  [ -z "$body" ] && return
  NOTES="${NOTES}${NL}## ${title}${NL}${body}"
}

# 1. 格式化（失败不致命）
go tool goimports -w "$FILE_PATH" 2>/dev/null || true
go tool gofumpt   -w "$FILE_PATH" 2>/dev/null || true

# 2. gopls check 诊断
DIAG="$(gopls check "$FILE_PATH" 2>&1 || true)"
append_note "gopls check" "$DIAG"

# 3. go vet（只扫所在包）
VET="$(cd "$PKG_DIR" && go vet . 2>&1 || true)"
append_note "go vet" "$VET"

# 4. golangci-lint（只扫改动文件，限制输出）
LINT="$(go tool golangci-lint run "$FILE_PATH" 2>&1 | head -40 || true)"
append_note "golangci-lint" "$LINT"

# 5. //go:generate 触发
if grep -q '//go:generate' "$FILE_PATH"; then
  GEN="$(cd "$PKG_DIR" && go generate . 2>&1 || true)"
  append_note "go generate" "$GEN"
fi

# 输出符合 PostToolUse hook 规范的 JSON
if [ -n "$NOTES" ]; then
  jq -n --arg ctx "post-edit-go on $FILE_PATH:$NOTES" '{
    hookSpecificOutput: {
      hookEventName: "PostToolUse",
      additionalContext: $ctx
    }
  }'
fi

exit 0
