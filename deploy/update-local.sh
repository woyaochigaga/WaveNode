#!/usr/bin/env bash
# 入参：已上传镜像的版本标签、临时发布目录；仅更新现有应用，不启动新数据栈。
set -Eeuo pipefail
[[ $# -eq 2 ]] || { echo "用法：$0 sub2api:版本 /tmp/sub2api-release.目录" >&2; exit 2; }
IMAGE="$1"
STAGING="$2"
[[ "$IMAGE" =~ ^sub2api:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$ && "$IMAGE" != sub2api:local ]] || exit 2
[[ "$STAGING" =~ ^/tmp/sub2api-release\.[A-Za-z0-9_]+$ ]] || exit 2
COMPOSE_FILE=deploy/docker-compose.local.yml
HEALTH_TIMEOUT_SECONDS="${HEALTH_TIMEOUT_SECONDS:-180}"
[[ "$HEALTH_TIMEOUT_SECONDS" =~ ^[1-9][0-9]*$ ]] || exit 2
[[ -f deploy/.env && -f "$COMPOSE_FILE" && -f "$STAGING/image.tar.gz" && -f "$STAGING/docker-compose.local.yml" ]] || {
  echo "缺少现有部署配置或发布文件，停止更新。" >&2; exit 1;
}
# 防止两个发布进程同时改变线上标签和容器。
exec 9>deploy/.publish.lock
flock -n 9 || { echo "已有发布任务运行中。" >&2; exit 1; }
# 从实际容器获取项目名与镜像，保留原 Compose 身份和准确的回退版本。
project="$(docker inspect --format '{{index .Config.Labels "com.docker.compose.project"}}' sub2api)"
service="$(docker inspect --format '{{index .Config.Labels "com.docker.compose.service"}}' sub2api)"
[[ -n "$project" && "$project" != '<no value>' && "$service" == sub2api ]] || exit 1
compose=(docker compose -p "$project" -f "$COMPOSE_FILE")
# 数据目录必须仍指向当前部署，避免从错误路径更新后接入空数据目录。
expected_data="$(cd deploy && pwd -P)/data"
actual_data="$(docker inspect --format '{{range .Mounts}}{{if eq .Destination "/app/data"}}{{.Source}}{{end}}{{end}}' sub2api)"
[[ "$actual_data" == "$expected_data" ]] || {
  echo "当前应用数据挂载与部署目录不一致，停止更新。" >&2; exit 1;
}
old_image="$(docker inspect --format '{{.Image}}' sub2api)"
rollback_image="sub2api:rollback-$(date -u +%Y%m%d%H%M%S)"
# 备份配置用于失败恢复；不读取或输出生产密钥。
cp "$COMPOSE_FILE" "$STAGING/compose.previous.yml"
docker tag "$old_image" "$rollback_image"
wait_for_health() {
  # $1 为最多等待秒数；只接受 Docker 健康检查通过。
  local deadline=$((SECONDS + $1)) status
  while (( SECONDS < deadline )); do
    status="$(docker inspect --format '{{if .State.Running}}{{if .State.Health}}{{.State.Health.Status}}{{end}}{{else}}exited{{end}}' sub2api 2>/dev/null || true)"
    case "$status" in
      healthy) return 0 ;;
      unhealthy|exited) return 1 ;;
    esac
    sleep 2
  done
  return 1
}
changed=0
rollback() {
  local code=$?
  trap - ERR
  if (( changed )); then
    echo "发布失败，恢复旧配置及旧镜像；数据库迁移不会自动撤销。" >&2
    # 覆盖文件仅指定旧镜像，避免旧配置中的 build 被执行。
    cp "$STAGING/compose.previous.yml" "$COMPOSE_FILE"
    docker tag "$rollback_image" sub2api:local
    printf 'services:\n  sub2api:\n    image: %s\n' "$rollback_image" > "$STAGING/rollback.yml"
    if "${compose[@]}" -f "$STAGING/rollback.yml" up -d --no-deps --no-build --pull never --force-recreate sub2api && wait_for_health 60; then
      echo "旧版本已恢复并通过健康检查。" >&2
    else
      echo "自动恢复未通过，请立即人工检查 sub2api 容器。" >&2
    fi
  fi
  echo "发布文件保留在 ${STAGING}，便于排查。" >&2
  exit "$code"
}
trap rollback ERR
docker load -i "$STAGING/image.tar.gz"
docker image inspect "$IMAGE" >/dev/null
changed=1
cp "$STAGING/docker-compose.local.yml" "$COMPOSE_FILE"
"${compose[@]}" config --quiet
docker tag "$IMAGE" sub2api:local
"${compose[@]}" up -d --no-deps --no-build --pull never --force-recreate sub2api
wait_for_health "$HEALTH_TIMEOUT_SECONDS"
trap - ERR
cp "$STAGING/update-local.sh" deploy/update-local.sh
rm -rf "$STAGING"
echo "发布成功：${IMAGE}；旧版本保留为 ${rollback_image}。"
