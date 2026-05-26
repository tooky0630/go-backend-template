CMD="$(echo "$CLAUDE_TOOL_INPUT" | jq -r '.command')"

# 拦截强制推送
if echo "$CMD" | grep -q 'git push --force'; then
  echo "❌ 禁止 force push" >&2; exit 2
fi

# 拦截 rm -rf 重要目录
if echo "$CMD" | grep -qE 'rm -rf .*(internal|cmd)'; then
  echo "❌ 禁止删除核心目录" >&2; exit 2
fi