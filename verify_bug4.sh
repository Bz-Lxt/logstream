#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-4-$$"
PORT="${LOGSTREAM_PORT:-18101}"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像是官方多架构（golang），不要固定单一 CPU 架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait --build >/tmp/verify_bug4_up.log 2>&1; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed (see /tmp/verify_bug4_up.log)"
  exit 2
fi

# 段2 走容器对外入口复现：先确认服务在 HTTP 上健康，再入队一封完整信封。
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

# 入队一封发件人收件人都齐全的信封，确认服务能正常处理合法入队。
valid_code=$(curl -s -m 8 -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:${PORT}/v1/enqueue" \
  -H 'Content-Type: application/json' \
  -d '{"from":"a@local","to":"b@local","subject":"hi","body":"ok"}' 2>/dev/null)
if [ "$valid_code" != "201" ]; then
  echo "[EXPECT] POST /v1/enqueue (complete envelope) -> 201"
  echo "[ACTUAL] POST /v1/enqueue (complete envelope) -> ${valid_code:-none}"
  exit 2
fi

# 段3 对外部可观测量断言：投递一封没有发件人、只有收件人的不完整信封。
# 期望服务按校验失败挡回（HTTP 400）；基线里这封信封被当成成功入队（HTTP 201）。
empty_code=$(curl -s -m 8 -o /tmp/verify_bug4_empty -w '%{http_code}' -X POST "http://127.0.0.1:${PORT}/v1/enqueue" \
  -H 'Content-Type: application/json' \
  -d '{"from":"","to":"b@local","subject":"hi","body":"x"}' 2>/dev/null)

echo "[EXPECT] POST /v1/enqueue (no sender) -> 400 (incomplete envelope rejected)"
echo "[ACTUAL] POST /v1/enqueue (no sender) -> http=${empty_code:-none} body=$(cat /tmp/verify_bug4_empty 2>/dev/null | tr -d '\n')"

# 复现到 bug（不完整信封仍返回 201 当成功） -> exit 1
# 未复现（已修复或 main 干净，返回 400） -> exit 0
# 环境失败 -> exit 2
if [ "$empty_code" = "400" ]; then
  exit 0
fi
exit 1
