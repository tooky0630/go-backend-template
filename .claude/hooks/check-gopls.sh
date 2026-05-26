#!/usr/bin/env bash
# SessionStart — 检查 gopls 安装状态，缺了就装，有新版就更新。
# 所有消息通过 hookSpecificOutput.additionalContext 传递给 Claude。
set -uo pipefail

STAMP_FILE="${HOME}/.cache/claude-gopls-check"
CHECK_INTERVAL=$((24 * 60 * 60))
mkdir -p "$(dirname "$STAMP_FILE")"

NOW=$(date +%s)
LAST=$(cat "$STAMP_FILE" 2>/dev/null || echo 0)
MSG=""

append() { MSG="${MSG}${1}\n"; }

# 1. 快速路径：gopls 存在且在检查间隔内 → 跳过
if command -v gopls &>/dev/null; then
  if [ $((NOW - LAST)) -lt $CHECK_INTERVAL ]; then
    exit 0
  fi
  need_install=false
else
  need_install=true
fi

# 2. Go 未安装 → 醒目提示用户
if ! command -v go &>/dev/null; then
  append "## ⚠️ Go 环境未安装"
  append ""
  append "gopls LSP 插件需要 Go 工具链才能工作。请先安装 Go："
  append ""
  append "**macOS:**  \`brew install go\`"
  append ""
  append "**Linux:**  \`wget https://go.dev/dl/go1.26.3.linux-arm64.tar.gz && sudo tar -C /usr/local -xzf go1.26.3.linux-arm64.tar.gz\`"
  append ""
  append "**通用:**  https://go.dev/dl/"
  append ""
  append "安装后重启 Claude Code 会话即可自动配置 gopls。"

  echo "$NOW" > "$STAMP_FILE"
  jq -n --arg ctx "$MSG" '{
    hookSpecificOutput: {
      hookEventName: "SessionStart",
      additionalContext: $ctx
    }
  }'
  exit 0
fi

# 3. 安装或更新
if $need_install; then
  append "## gopls 未安装，正在自动安装..."
  if go install golang.org/x/tools/gopls@latest 2>&1; then
    append "✅ gopls 安装成功"
  else
    append "❌ gopls 安装失败，请手动执行: \`go install golang.org/x/tools/gopls@latest\`"
  fi
else
  CUR=$(gopls version 2>/dev/null | grep -oE 'v[0-9]+\.[0-9]+\.[0-9]+' | head -1)
  LATEST=$(go list -m -versions golang.org/x/tools/gopls 2>/dev/null | awk '{print $NF}')

  if [ -n "$CUR" ] && [ -n "$LATEST" ] && [ "$CUR" != "$LATEST" ]; then
    append "## gopls 更新: ${CUR} → ${LATEST}"
    if go install "golang.org/x/tools/gopls@${LATEST}" 2>&1; then
      append "✅ 已更新到 ${LATEST}"
    else
      append "❌ 更新失败，请手动执行: \`go install golang.org/x/tools/gopls@${LATEST}\`"
    fi
  fi
fi

# 4. 验证最终状态
if command -v gopls &>/dev/null; then
  VER=$(gopls version 2>/dev/null)
  append "**当前:** ${VER}"
elif [ -f "$HOME/go/bin/gopls" ]; then
  append "## ⚠️ gopls 已安装到 ~/go/bin/，但不在 PATH 中"
  append '请将 \`export PATH="$PATH:$HOME/go/bin"\` 添加到 ~/.zshrc 或 ~/.bashrc'
else
  append "## ❌ gopls 不可用"
  append "请手动执行: \`go install golang.org/x/tools/gopls@latest\`"
fi

echo "$NOW" > "$STAMP_FILE"

if [ -n "$MSG" ]; then
  jq -n --arg ctx "$MSG" '{
    hookSpecificOutput: {
      hookEventName: "SessionStart",
      additionalContext: $ctx
    }
  }'
fi
exit 0
