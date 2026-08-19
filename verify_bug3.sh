#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-3-$$"
PORT="${LOGSTREAM_PORT:-18101}"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang），不要固定单一 CPU 架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait --build >/tmp/verify_bug3_up.log 2>&1; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed (see /tmp/verify_bug3_up.log)"
  exit 2
fi

# 段2 走容器对外入口复现：先确认服务在 HTTP 上健康，再入队 3 封并投递 2 封。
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

# 入队 3 封待投递信封，每封必须 201。
enqueued=0
for i in 1 2 3; do
  code=$(curl -s -m 8 -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:${PORT}/v1/enqueue" \
    -H 'Content-Type: application/json' \
    -d "{\"from\":\"a@local\",\"to\":\"b@local\",\"subject\":\"s${i}\",\"body\":\"b${i}\"}" 2>/dev/null)
  if [ "$code" = "201" ]; then
    enqueued=$((enqueued+1))
  fi
done
if [ "$enqueued" -ne 3 ]; then
  echo "[EXPECT] POST /v1/enqueue x3 -> 3 created"
  echo "[ACTUAL] enqueued=${enqueued} (service rejected enqueue)"
  exit 2
fi

# 确认待投递信箱里确实落了 3 封，再谈投递数对不对。
inbound=$(curl -s -m 8 "http://127.0.0.1:${PORT}/v1/mailboxes?box=inbound" 2>/dev/null | grep -o '"id"' | wc -l | tr -d ' ')
if [ "$inbound" -ne 3 ]; then
  echo "[EXPECT] GET /v1/mailboxes?box=inbound -> 3"
  echo "[ACTUAL] inbound=${inbound}"
  exit 2
fi

# 请求投递 2 封，读回返回数组与已投递信箱落盘数。
dispatch_code=$(curl -s -m 8 -o /tmp/verify_bug3_dispatch -w '%{http_code}' \
  "http://127.0.0.1:${PORT}/v1/dispatch?n=2" 2>/dev/null)
dispatched=$(grep -o '"id"' /tmp/verify_bug3_dispatch 2>/dev/null | wc -l | tr -d ' ')
sent=$(curl -s -m 8 "http://127.0.0.1:${PORT}/v1/mailboxes?box=sent" 2>/dev/null | grep -o '"id"' | wc -l | tr -d ' ')

# 段3 对外部可观测量断言。
echo "[EXPECT] POST /v1/dispatch?n=2 -> http=200 returned=2 sent=2"
echo "[ACTUAL] POST /v1/dispatch?n=2 -> http=${dispatch_code:-none} returned=${dispatched} sent=${sent}"

# 复现到 bug（投出的比请求的少 1） -> exit 1
# 未复现（已修复或 main 干净） -> exit 0
# 环境失败 -> exit 2
if [ "$dispatch_code" = "200" ] && [ "$dispatched" = "2" ] && [ "$sent" = "2" ]; then
  exit 0
fi
exit 1
