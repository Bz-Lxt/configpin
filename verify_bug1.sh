#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang / alpine 等），禁止 --platform linux/amd64 或 linux/arm64。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

BASE_URL="http://127.0.0.1:18124"

# 健康探针必须 200；起不来算环境失败。
code=""
for _ in $(seq 1 60); do
  code="$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/health" 2>/dev/null || true)"
  if [ "$code" = "200" ]; then
    break
  fi
  sleep 0.5
done
if [ "$code" != "200" ]; then
  echo "[EXPECT] health 200"
  echo "[ACTUAL] health=$code"
  exit 2
fi

# 段2 走容器对外入口复现：并发对同一 key 发若干 POST 写入，收集每次 201 返回的 version。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。
KEY="race-$$"
N=48
tmp="$(mktemp)"
pids=""
for i in $(seq 1 "$N"); do
  (
    curl -s -X POST "$BASE_URL/v1/kv" \
      -H 'Content-Type: application/json' \
      -d "{\"key\":\"$KEY\",\"value\":\"v$i\"}"
  ) >>"$tmp" 2>/dev/null &
  pids="$pids $!"
done
for p in $pids; do
  wait "$p" 2>/dev/null || true
done

# 段3 对外部可观测量断言：每次写入应各自分到唯一递增的 version 号。
versions="$(grep -o '"version":[0-9]*' "$tmp" 2>/dev/null | grep -o '[0-9][0-9]*' | sort -n || true)"
rm -f "$tmp"
total="$(printf '%s\n' "$versions" | grep -c . || true)"
distinct="$(printf '%s\n' "$versions" | sort -u | grep -c . || true)"

echo "[EXPECT] $N concurrent writes return $N distinct version numbers (distinct=$N)"
echo "[ACTUAL] responses=$total distinct_versions=$distinct"

# 复现到 bug（版本号冲突，distinct < N） -> exit 1
# 未复现（已修复或 main 干净，distinct == N） -> exit 0
if [ "$distinct" = "$N" ] && [ "$total" = "$N" ]; then
  exit 0
fi
exit 1
# 环境/构建/启动失败走段1的 exit 2。
