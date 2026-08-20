#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；架构跟宿主走，不写死目标平台。
PROJECT="gogo-verify-3-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成症状复现。
# 镜像必须是官方多架构（golang / alpine 等），不在 compose 里指定目标架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

BASE="http://127.0.0.1:18124"

# 健康探针：up --wait 已通过 healthcheck，这里再确认对外可达，否则判环境失败。
code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$BASE/health" || true)"
if [ "$code" != "200" ]; then
  echo "[EXPECT] health endpoint returns 200"
  echo "[ACTUAL] health endpoint returned $code"
  exit 2
fi

# 段2 走容器对外入口复现：对同一个 key 连续写入若干版本，制造一次事件环形覆盖。
# 复现只走容器对外入口，不读内部判据、不在宿主编译或跑测试。
KEY="probe"
WRITES=129
ok_writes=0
for i in $(seq 1 "$WRITES"); do
  rc="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
    -X POST "$BASE/v1/kv" -H 'Content-Type: application/json' \
    -d "{\"key\":\"$KEY\",\"value\":\"v$i\"}" || true)"
  if [ "$rc" = "201" ]; then
    ok_writes=$((ok_writes + 1))
  fi
done
if [ "$ok_writes" -lt "$WRITES" ]; then
  echo "[EXPECT] $WRITES writes accepted (201 each)"
  echo "[ACTUAL] accepted writes=$ok_writes"
  exit 2
fi

# 段3 对外部可观测量断言：events 须按发布顺序返回，最早保留事件在前、最新在后。
# 写满容量后第一轮覆盖发生时，最新一次写入的事件排到了数组首位 —— 顺序反了。
stats="$(curl -s --max-time 10 "$BASE/v1/stats" || true)"
idx_latest="$(printf '%s' "$stats" | awk '{ print index($0, "\"Note\":\"129\"") }')"
idx_oldest="$(printf '%s' "$stats" | awk '{ print index($0, "\"Note\":\"2\"") }')"

echo "[EXPECT] stats events keep publish order: oldest retained (Note 2) before newest (Note 129)"
echo "[ACTUAL] note_129_offset=$idx_latest note_2_offset=$idx_oldest"

# 缺任一标记说明事件未按预期落进缓冲，判环境失败，不能当成症状复现。
if [ -z "$idx_latest" ] || [ -z "$idx_oldest" ] || [ "$idx_latest" = "0" ] || [ "$idx_oldest" = "0" ]; then
  exit 2
fi

# 复现到症状（最新事件排在最旧保留事件之前，顺序反转） -> exit 1
# 未复现（已修复或 main 干净，顺序正确） -> exit 0
# 环境/构建/启动失败走段1的 exit 2。
if [ "$idx_latest" -lt "$idx_oldest" ]; then
  exit 1
fi
exit 0
