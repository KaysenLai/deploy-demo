#!/usr/bin/env bash
# 用法: bash ci/build-go.sh <go-gin|go-echo>
# 在 Flow 云效托管 Linux 构建环境中执行，产物写入仓库根目录 dist/。
set -euo pipefail

DEMO="${1:-}"
PORT=3000
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$REPO_ROOT/dist"
BUILD_ROOT="$REPO_ROOT/build/$DEMO"
CODE_DIR="$BUILD_ROOT/code"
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
[ "$(uname -s)" = "Linux" ] || fail "Flow Linux build environment is required"

for bin in go curl unzip zip; do
  command -v "$bin" >/dev/null 2>&1 || fail "missing required command: $bin"
done

BUILD_ID="${CI_COMMIT_SHA}-${PIPELINE_ID}-${BUILD_NUMBER}"
DEMO_DIR="$REPO_ROOT/examples/$DEMO"
ZIP_NAME=code.zip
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
mkdir -p "$CODE_DIR" "$DIST_DIR"

(
  cd "$DEMO_DIR"
  CGO_ENABLED=0 GOOS="$TARGET_OS" GOARCH="$TARGET_ARCH" \
    go build -trimpath -ldflags="-s -w" -o "$CODE_DIR/app" .
)

printf '%s' "$BUILD_ID" >"$CODE_DIR/build_id.txt"

(cd "$CODE_DIR" && zip -q -r -X -FS "$DIST_DIR/$ZIP_NAME" app build_id.txt)

echo "validating $ZIP_NAME"
WORK_DIR="$(mktemp -d)"
unzip -q "$DIST_DIR/$ZIP_NAME" -d "$WORK_DIR/run"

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

cat >"$DIST_DIR/build-info.txt" <<EOF
demo=$DEMO
commit_sha=$CI_COMMIT_SHA
pipeline_id=$PIPELINE_ID
build_number=$BUILD_NUMBER
build_id=$BUILD_ID
zip=$ZIP_NAME
EOF

echo "built dist/$ZIP_NAME"
