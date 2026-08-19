#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"
PORT="${LOGSTREAM_PORT:-18101}"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像是官方多架构（golang），不要固定单一 CPU 架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait --build >/tmp/verify_bug2_up.log 2>&1; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed (see /tmp/verify_bug2_up.log)"
  exit 2
fi

# 段2 走容器对外入口复现：先确认服务在 HTTP 上健康，再调 /v1/head。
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

# 段3 对外部可观测量断言：对一个恒为空的信箱取最新信封快照。
# 基线里该入口会因空信箱崩溃，连接被服务端关闭，curl 拿不到响应体；
# 正解里应返回 404（信箱为空）。
code=$(curl -s -m 8 -o /tmp/verify_bug2_head -w '%{http_code}' \
  "http://127.0.0.1:${PORT}/v1/head?box=outbound" 2>/dev/null)

echo "[EXPECT] GET /v1/head?box=outbound -> 404 (empty box has no newest mail)"
echo "[ACTUAL] GET /v1/head?box=outbound -> http=${code:-none} body=$(cat /tmp/verify_bug2_head 2>/dev/null | tr -d '\n')"

# 复现到 bug（空信箱取头导致服务端崩溃，无响应） -> exit 1
# 未复现（已修复或 main 干净） -> exit 0
# 环境失败 -> exit 2
if [ "$code" = "404" ]; then
  exit 0
fi
exit 1
