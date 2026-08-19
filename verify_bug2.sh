#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"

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

# 容器对外端口固定为 18124，与 docker-compose.yml 的 ports 映射一致。
BASE="http://127.0.0.1:18124"

# 健康探针：up --wait 已通过 healthcheck，这里再确认对外可达，否则判环境失败。
code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$BASE/health" || true)"
if [ "$code" != "200" ]; then
  echo "[EXPECT] health endpoint returns 200"
  echo "[ACTUAL] health endpoint returned $code"
  exit 2
fi

# 段2 走容器对外入口复现：写一个存在但未钉住的 key，再解除钉住。
# 先写入版本：POST /v1/kv {key,value}，期望 201。
put_code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
  -X POST "$BASE/v1/kv" -H 'Content-Type: application/json' \
  -d '{"key":"probe","value":"v1"}' || true)"
if [ "$put_code" != "201" ]; then
  echo "[EXPECT] PUT /v1/kv returns 201 to create an unpinned key"
  echo "[ACTUAL] PUT /v1/kv returned $put_code"
  exit 2
fi

# 解除钉住一个并未被钉住的 key：正常语义是无操作返回 200。
# 出现缺陷时该调用会触发空指针解引用，连接被服务器重置，curl 收到空回复（http_code 000）。
unpin_code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
  -X POST "$BASE/v1/unpin" -H 'Content-Type: application/json' \
  -d '{"key":"probe"}' || true)"

# 段3 对外部可观测量断言。
echo "[EXPECT] POST /v1/unpin on an existing unpinned key returns 200"
echo "[ACTUAL] POST /v1/unpin returned http $unpin_code"

# 复现到 bug -> exit 1；未复现（已修复或 main 干净） -> exit 0；环境失败 -> exit 2。
if [ "$unpin_code" = "200" ]; then
  exit 0
fi
exit 1
