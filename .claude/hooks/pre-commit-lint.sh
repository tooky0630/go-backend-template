#!/usr/bin/env bash
# PreToolUse(Bash) — 匹配 git commit，全量 golangci-lint。
# 失败时阻断提交，诊断传给模型修复。
set -uo pipefail

CMD=$(echo "$CLAUDE_TOOL_INPUT" | jq -r '.command // empty')

if ! echo "$CMD" | grep -qE '^git[[:space:]]+commit\b'; then
  exit 0
fi

if ! git ls-files '*.go' >/dev/null 2>&1; then
  exit 0
fi

echo "[pre-commit] Running golangci-lint on full project..."

LINT_TMP=$(mktemp)
go tool golangci-lint run ./... >"$LINT_TMP" 2>&1
LINT_EXIT=$?
OUT=$(cat "$LINT_TMP")
rm -f "$LINT_TMP"

if [ $LINT_EXIT -eq 0 ]; then
  echo "[pre-commit] OK, allowing commit."
  exit 0
fi

# 有 lint 问题，阻断 => exit 2
echo "[pre-commit] Lint issues found, blocking commit."
echo "$OUT"

NL=$'\n'
jq -n \
  --arg nl "$NL" \
  --arg issues "$OUT" \
  '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: ("Lint 检查未通过，请先修复以下问题后再提交:" + $nl + $issues),
      additionalContext: ("## 🔒 Commit 被阻断 — lint 问题:" + $nl + $issues + $nl + $nl + "请修复后重新提交。")
    }
  }'

exit 2
