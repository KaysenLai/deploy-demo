#!/usr/bin/env bash
# 用法: bash ci/build-python.sh <python-fastapi|python-flask>
# 在 Flow 云效托管 Linux 构建环境中执行，产物写入仓库根目录 dist/。
# 依赖的 EFC runtime 名称尚未由 P0 确认，缺少 EFC_RUNTIME 时直接失败，不猜测取值。
set -euo pipefail

DEMO="${1:-}"
PORT=3000
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$REPO_ROOT/dist"
BUILD_ROOT="$REPO_ROOT/build/$DEMO"
PYTHON_ENTRY="${EFC_PYTHON_ENTRY:-python3}"

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

case "$DEMO" in
  python-fastapi|python-flask) ;;
  *) fail "usage: bash ci/build-python.sh <python-fastapi|python-flask>" ;;
esac

: "${CI_COMMIT_SHA:?CI_COMMIT_SHA is required}"
: "${PIPELINE_ID:?PIPELINE_ID is required}"
: "${BUILD_NUMBER:?BUILD_NUMBER is required}"
: "${EFC_RUNTIME:?EFC_RUNTIME is required; confirm the EFC python runtime value in P0}"

for bin in curl unzip zip; do
  command -v "$bin" >/dev/null 2>&1 || fail "missing required command: $bin"
done

BUILD_ID="${CI_COMMIT_SHA}-${PIPELINE_ID}-${BUILD_NUMBER}"
DEMO_DIR="$REPO_ROOT/examples/$DEMO"
CODE_DIR="$BUILD_ROOT/code"
FC_DIR="$BUILD_ROOT/fc"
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

echo "demo=$DEMO build_id=$BUILD_ID python=$("$PYTHON_ENTRY" --version 2>&1)"

rm -rf "$BUILD_ROOT"
mkdir -p "$CODE_DIR" "$FC_DIR" "$DIST_DIR"

# 依赖装进 vendor/ 随包发布；运行时以 PYTHONPATH=vendor 加载，部署阶段不再联网安装
"$PYTHON_ENTRY" -m pip install --no-cache-dir --disable-pip-version-check \
  --target "$CODE_DIR/vendor" -r "$DEMO_DIR/requirements.txt"

cp "$DEMO_DIR/app.py" "$CODE_DIR/app.py"
printf '%s' "$BUILD_ID" >"$CODE_DIR/build_id.txt"

if [ "$DEMO" = "python-fastapi" ]; then
  ENTRYPOINT_JSON="[\"$PYTHON_ENTRY\",\"-m\",\"uvicorn\",\"app:app\",\"--host\",\"0.0.0.0\",\"--port\",\"$PORT\"]"
  VALIDATE_CMD=("$PYTHON_ENTRY" -m uvicorn app:app --host 127.0.0.1 --port "$PORT")
else
  ENTRYPOINT_JSON="[\"$PYTHON_ENTRY\",\"-m\",\"gunicorn\",\"--bind\",\"0.0.0.0:$PORT\",\"--workers\",\"1\",\"--access-logfile\",\"-\",\"--error-logfile\",\"-\",\"app:app\"]"
  VALIDATE_CMD=("$PYTHON_ENTRY" -m gunicorn --bind "127.0.0.1:$PORT" --workers 1 --access-logfile - app:app)
fi

# conf.jsonc 字段来自现有 Node 产物（RWA-build-step/src/utils/fc.ts）；
# 若 P0 确认的协议字段名不同，只需改这里一处，build-info 与校验流程不受影响。
cat >"$FC_DIR/conf.jsonc" <<EOF
{
  "name": "$DEMO",
  "description": "ESA Python/Go MVP demo: $DEMO",
  "runtime": "$EFC_RUNTIME",
  "spec": "${EFC_SPEC:-1C2G}",
  "entrypoint": $ENTRYPOINT_JSON,
  "port": $PORT,
  "concurrency": 10,
  "timeout": 60,
  "idleTimeout": 300,
  "diskSize": 512
}
EOF

# 内层包：内容直接位于 code.zip 根目录，解压到 /code
(cd "$CODE_DIR" && zip -q -r -X "$FC_DIR/code.zip" .)

# 外层包：index.zip 根目录下只有 fc/
(cd "$BUILD_ROOT" && zip -q -r -X "$DIST_DIR/$ZIP_NAME" fc)

# 解包启动校验：必须在 Flow 内证明应用能起、三个接口返回正确
echo "validating $ZIP_NAME"
WORK_DIR="$(mktemp -d)"
unzip -q "$DIST_DIR/$ZIP_NAME" -d "$WORK_DIR"
mkdir -p "$WORK_DIR/run"
unzip -q "$WORK_DIR/fc/code.zip" -d "$WORK_DIR/run"

(
  cd "$WORK_DIR/run"
  export PYTHONPATH=vendor
  exec "${VALIDATE_CMD[@]}"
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
