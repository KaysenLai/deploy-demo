#!/usr/bin/env bash
set -euo pipefail

DEMO="${1:-}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

case "$DEMO" in
  python-fastapi|python-flask|python-django|python-functions) ;;
  *) printf '%s\n' 'usage: bash ci/build-python.sh <python-fastapi|python-flask|python-django|python-functions>' >&2; exit 1 ;;
esac

: "${CI_COMMIT_SHA:?CI_COMMIT_SHA is required}"
: "${PIPELINE_ID:?PIPELINE_ID is required}"
: "${BUILD_NUMBER:?BUILD_NUMBER is required}"
[ "$(uname -s)" = "Linux" ] || { printf '%s\n' 'Flow Linux build environment is required' >&2; exit 1; }
python3 -c 'import sys; assert sys.version_info[:2] == (3, 12), "Flow Python 3.12 is required"'

TOOLS_DIR="$(mktemp -d)"
trap 'rm -rf "$TOOLS_DIR"' EXIT
python3 -m pip install --no-cache-dir --disable-pip-version-check --only-binary=:all: \
  --require-hashes --target "$TOOLS_DIR" -r "$REPO_ROOT/ci/requirements.txt"
PYTHONPATH="$TOOLS_DIR" python3 -B "$REPO_ROOT/ci/python-build.py" "$DEMO"
