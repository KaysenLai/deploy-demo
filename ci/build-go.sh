#!/usr/bin/env bash
# 用法: bash ci/build-go.sh <go-gin|go-echo>
# 在 Flow 云效托管 Linux 构建环境中执行，产物写入仓库根目录 dist/。
# 依赖的 EFC runtime 名称尚未由 P0 确认，缺少 EFC_RUNTIME 时直接失败，不猜测取值。
set -euo pipefail

DEMO="${1:-}"
PORT=3000
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$REPO_ROOT/dist"
BUILD_ROOT="$REPO_ROOT/build/$DEMO"
CODE_DIR="$BUILD_ROOT/code"
FC_DIR="$BUILD_ROOT/fc"
TARGET_OS=linux
TARGET_ARCH="${GOARCH:-amd64}"

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

case "$DEMO" in
  go-gin|go-echo) ;;
  *) fail "usage: bash ci/build-go.sh <go-gin|go-echo>" ;;
esac

: "${CI_COMMIT_SHA:?CI_COMMIT_SHA is required}"
: "${PIPELINE_ID:?PIPELINE_ID is required}"
: "${BUILD_NUMBER:?BUILD_NUMBER is required}"
: "${EFC_RUNTIME:?EFC_RUNTIME is required; confirm the EFC go runtime value in P0}"

for bin in go curl unzip zip; do
  command -v "$bin" >/dev/null 2>&1 || fail "missing required command: $bin"
done

BUILD_ID="${CI_COMMIT_SHA}-${PIPELINE_ID}-${BUILD_NUMBER}"
DEMO_DIR="$REPO_ROOT/examples/$DEMO"
ZIP_NAME="${DEMO}-${BUILD_ID}.zip"
WORK_DIR=""
APP_PID=""

cleanup() {
  if [ -n "$APP_PID" ]; then
    kill "$APP_PID" 2>/dev/null || true
    wait "$APP_PID" 2>/dev/null || true
  fi
  if [ -n "$WORK_DIR" ]; then
    rm -rf "$WORK_DIR"
  fi
}
trap cleanup EXIT

echo "demo=$DEMO build_id=$BUILD_ID go=$(go version) target=$TARGET_OS/$TARGET_ARCH"

rm -rf "$BUILD_ROOT"
mkdir -p "$CODE_DIR" "$FC_DIR" "$DIST_DIR"

(
  cd "$DEMO_DIR"
  CGO_ENABLED=0 GOOS="$TARGET_OS" GOARCH="$TARGET_ARCH" \
    go build -trimpath -ldflags="-s -w" -o "$CODE_DIR/app" .
)

printf '%s' "$BUILD_ID" >"$CODE_DIR/build_id.txt"

# conf.jsonc 字段来自现有 Node 产物（RWA-build-step/src/utils/fc.ts）；
# 若 P0 确认的协议字段名不同，只需改这里一处，build-info 与校验流程不受影响。
cat >"$FC_DIR/conf.jsonc" <<EOF
{
  "name": "$DEMO",
  "description": "ESA Python/Go MVP demo: $DEMO",
  "runtime": "$EFC_RUNTIME",
  "spec": "${EFC_SPEC:-1C2G}",
  "entrypoint": ["./app"],
  "port": $PORT,
  "concurrency": 10,
  "timeout": 60,
  "idleTimeout": 300,
  "diskSize": 512
}
EOF

(cd "$CODE_DIR" && zip -q -r -X "$FC_DIR/code.zip" app build_id.txt)
(cd "$BUILD_ROOT" && zip -q -r -X "$DIST_DIR/$ZIP_NAME" fc)

echo "validating $ZIP_NAME"
if [ "$(uname -s)" != "Linux" ]; then
  echo "WARN: not running on Linux, skipping unpack-and-start validation"
else
  WORK_DIR="$(mktemp -d)"
  unzip -q "$DIST_DIR/$ZIP_NAME" -d "$WORK_DIR"
  mkdir -p "$WORK_DIR/run"
  unzip -q "$WORK_DIR/fc/code.zip" -d "$WORK_DIR/run"

  (
    cd "$WORK_DIR/run"
    exec ./app
  ) &
  APP_PID=$!

  healthy=0
  for _ in $(seq 1 60); do
    if curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
      healthy=1
      break
    fi
    if ! kill -0 "$APP_PID" 2>/dev/null; then
      break
    fi
    sleep 0.5
  done
  [ "$healthy" = "1" ] || fail "app did not become healthy on port $PORT"

  hello="$(curl -fsS "http://127.0.0.1:$PORT/hello")"
  echo "hello: $hello"
  echo "$hello" | grep -q "\"$DEMO\"" || fail "/hello demo mismatch"
  echo "$hello" | grep -q "\"build_id\":\"$BUILD_ID\"" || fail "/hello build_id mismatch"

  echo_out="$(curl -fsS -X POST -H 'Content-Type: application/json' \
    -d '{"ping":"pong"}' "http://127.0.0.1:$PORT/echo")"
  echo "echo: $echo_out"
  echo "$echo_out" | grep -q 'pong' || fail "/echo did not return the request body"

  curl -fsS -D - -o /dev/null "http://127.0.0.1:$PORT/hello" | grep -qi 'cache-control: no-store' \
    || fail "/hello missing Cache-Control: no-store"

  kill "$APP_PID" 2>/dev/null || true
  wait "$APP_PID" 2>/dev/null || true
  APP_PID=""

  rm -rf "$WORK_DIR"
  WORK_DIR=""
fi

cat >"$DIST_DIR/build-info.txt" <<EOF
demo=$DEMO
commit_sha=$CI_COMMIT_SHA
pipeline_id=$PIPELINE_ID
build_number=$BUILD_NUMBER
build_id=$BUILD_ID
zip=$ZIP_NAME
EOF

echo "built dist/$ZIP_NAME"
