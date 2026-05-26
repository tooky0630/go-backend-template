#!/usr/bin/env bash
# PreToolUse(Bash) — 拦截危险命令。退出码 2 = 阻断。
set -uo pipefail

CMD="$(echo "$CLAUDE_TOOL_INPUT" | jq -r '.command // empty')"

# 拦截强制推送
if echo "$CMD" | grep -qE 'git[[:space:]]+push[[:space:]].*--force'; then
  echo "❌ 禁止 force push（违反 CLAUDE.md 安全约定）" >&2
  exit 2
fi

# 拦截 rm -rf 核心目录
if echo "$CMD" | grep -qE 'rm[[:space:]]+(-[rfRF]+[[:space:]]+)+.*(internal|cmd|migrations|manifest)(\b|/)'; then
  echo "❌ 禁止 rm -rf 核心目录（internal/cmd/migrations/manifest）" >&2
  exit 2
fi

# 拦截 --no-verify / --no-gpg-sign（违反全局规则）
if echo "$CMD" | grep -qE '\-\-no-(verify|gpg-sign)'; then
  echo "❌ 禁止跳过 git hooks（--no-verify / --no-gpg-sign）" >&2
  exit 2
fi

exit 0
