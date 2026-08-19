#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"
PORT="${LOGSTREAM_PORT:-18101}"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像是官方多架构（golang），不要固定单一 CPU 架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait --build >/tmp/verify_bug1_up.log 2>&1; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed (see /tmp/verify_bug1_up.log)"
  exit 2
fi

# 段2 走容器对外入口复现：先确认服务在 HTTP 上健康，再调 /v1/append。
# compose 起的容器会先在镜像里编二进制再监听，--wait 不等于服务就绪，
# 这里轮询 /health 直到拿到 200，最多等 90s。
healthy=""
for _ in $(seq 1 90); do
  code=$(curl -s -m 3 -o /dev/null -w '%{http_code}' "http://127.0.0.1:${PORT}/health" 2>/dev/null)
  if [ "$code" = "200" ]; then
    healthy=1
    break
  fi
  sleep 1
done
if [ -z "$healthy" ]; then
  echo "[EXPECT] GET /health -> 200 ok"
  echo "[ACTUAL] GET /health -> ${code:-none} (service did not become ready)"
  exit 2
fi

# /v1/append 走 Relay.Append：基线里该入口会卡死不返回，正解里应返回 201 + 带偏移量的记录。
code=$(curl -s -m 8 -o /tmp/verify_bug1_append -w '%{http_code}' \
  -X POST "http://127.0.0.1:${PORT}/v1/append" \
  -H 'Content-Type: application/json' \
  -d '{"topic":"probe","body":"ping"}' 2>/dev/null)

# 段3 对外部可观测量断言。
echo "[EXPECT] POST /v1/append -> 201 with non-zero offset"
echo "[ACTUAL] POST /v1/append -> http=${code:-none} body=$(cat /tmp/verify_bug1_append 2>/dev/null | tr -d '\n')"

if [ "$code" = "201" ] && grep -q '"offset":[1-9]' /tmp/verify_bug1_append 2>/dev/null; then
  # 未复现（已修复或 main 干净） -> exit 0
  exit 0
fi

# 复现到 bug（append 卡死或没回 201） -> exit 1
exit 1
