#!/usr/bin/env bash
# 本地编译并通过 SSH 上传镜像；不再同步源码或删除服务器文件。
set -Eeuo pipefail
if [[ $# -lt 1 || $# -gt 4 ]]; then
  echo "用法：$0 user@host [remote_dir] [ssh_key] [version]" >&2
  exit 2
fi
REMOTE_HOST="$1"
REMOTE_DIR="${2:-/opt/sub2api}"
SSH_KEY="${3:-$HOME/.ssh/id_ed25519}"
VERSION="${4:-release-$(date -u +%Y%m%d%H%M%S)}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# 限制远端参数字符，防止 SSH 远端 shell 将参数解释成命令。
if [[ ! "$REMOTE_HOST" =~ ^[A-Za-z0-9_][A-Za-z0-9_.@-]*$ || ! "$REMOTE_DIR" =~ ^/[A-Za-z0-9._/-]+$ || ! "$VERSION" =~ ^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$ || "$VERSION" == local ]]; then
  echo "服务器、目录或版本格式无效；版本不能为 local。" >&2
  exit 2
fi
[[ -f "$SSH_KEY" ]] || { echo "找不到 SSH 私钥：$SSH_KEY" >&2; exit 1; }
for tool in docker ssh scp gzip; do command -v "$tool" >/dev/null; done
ssh_options=(-i "$SSH_KEY" -o ServerAliveInterval=30 -o ServerAliveCountMax=3 -o ConnectTimeout=15)
# 只读检测服务器架构，避免 Apple Silicon 本机误构建 ARM 镜像给 x86 服务器。
arch="$(ssh "${ssh_options[@]}" "$REMOTE_HOST" 'uname -m')"
case "$arch" in
  x86_64) platform=linux/amd64 ;;
  aarch64|arm64) platform=linux/arm64 ;;
  *) echo "不支持的服务器架构：$arch" >&2; exit 1 ;;
esac
image="sub2api:$VERSION"
bash "$SCRIPT_DIR/build_image.sh" "$image" "$platform"
# 临时目录仅保存镜像和部署文件，退出时清理本机临时产物。
staging="$(mktemp -d)"
trap 'rm -rf "$staging"' EXIT
docker save "$image" | gzip > "$staging/image.tar.gz"
cp "$SCRIPT_DIR/docker-compose.local.yml" "$SCRIPT_DIR/update-local.sh" "$staging/"
# 先上传到独立目录，完整上传后再开始发布，避免覆盖正在使用的配置。
remote_staging="$(ssh "${ssh_options[@]}" "$REMOTE_HOST" "mktemp -d /tmp/sub2api-release.XXXXXXXX")"
[[ "$remote_staging" =~ ^/tmp/sub2api-release\.[A-Za-z0-9_]+$ ]] || exit 1
scp "${ssh_options[@]}" "$staging/"* "$REMOTE_HOST:$remote_staging/"
echo "镜像上传完成，即将替换线上应用容器；进行中的请求可能中断。"
ssh "${ssh_options[@]}" "$REMOTE_HOST" \
  "cd '$REMOTE_DIR' && bash '$remote_staging/update-local.sh' '$image' '$remote_staging'"
echo "发布完成：$image"
