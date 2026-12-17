#!/usr/bin/env bash
# 入参：镜像标签、目标 Linux 架构；在本机 Docker 内完成前后端编译。
set -euo pipefail
if [[ $# -ne 2 || ! "$1" =~ ^sub2api:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$ || ! "$2" =~ ^linux/(amd64|arm64)$ ]]; then
  echo "用法：$0 sub2api:版本 linux/amd64（或 linux/arm64）" >&2
  exit 2
fi
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
# 标签与提交信息写入二进制，便于确认线上实际运行的版本。
COMMIT="$(git -C "$REPO_ROOT" rev-parse --short HEAD)"
if [[ -n "$(git -C "$REPO_ROOT" status --porcelain)" ]]; then COMMIT="${COMMIT}-dirty"; fi
docker buildx build --load --platform "$2" -t "$1" \
  --build-arg VERSION="${1#sub2api:}" --build-arg COMMIT="$COMMIT" \
  --build-arg GOPROXY=https://goproxy.cn,direct \
  --build-arg GOSUMDB=sum.golang.google.cn \
  -f "${REPO_ROOT}/Dockerfile" "$REPO_ROOT"
