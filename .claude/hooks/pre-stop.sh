#!/usr/bin/env bash
set -euo pipefail

if ! git rev-parse --git-dir >/dev/null 2>&1; then
    echo "pre-stop: not a git repository, skipping lint"
    exit 0
fi

CHANGED=$(git diff --name-only HEAD 2>/dev/null | grep '\.go$' || true)

if [ -z "$CHANGED" ]; then
    echo "pre-stop: no .go files changed, skipping lint"
    exit 0
fi

echo "pre-stop: .go files changed, running golangci-lint"
echo "$CHANGED"
echo "---"

go tool golangci-lint run ./...