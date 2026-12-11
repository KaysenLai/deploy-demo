#!/usr/bin/env bash
#
# Optional companion process: the auth service that issues the JWT used by
# the sales service. It shares the same SQLite file and listens on
# 0.0.0.0:6000 (debug on 0.0.0.0:6010). Run it before/next to run-local.sh
# only if you want the authenticated /v1/* endpoints to work.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

export AUTH_DB_HOST="${AUTH_DB_HOST:-$PWD/data/service.db}"
export AUTH_WEB_API_HOST="${AUTH_WEB_API_HOST:-0.0.0.0:6000}"
export AUTH_WEB_DEBUG_HOST="${AUTH_WEB_DEBUG_HOST:-0.0.0.0:6010}"
export AUTH_TEMPO_HOST="${AUTH_TEMPO_HOST:-localhost:4317}"
export AUTH_TEMPO_PROBABILITY="${AUTH_TEMPO_PROBABILITY:-0}"

# Never ship upstream's test private key. Generate a local-only key on first
# run; the file name becomes the JWT kid used in /v1/auth/token/{kid}.
KEYS_DIR="$PWD/zarf/keys"
mkdir -p "$KEYS_DIR"
if ! find "$KEYS_DIR" -maxdepth 1 -name '*.pem' | grep -q .; then
  echo "generating local dev RSA key: $KEYS_DIR/local-dev.pem"
  openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$KEYS_DIR/local-dev.pem" 2>/dev/null
fi

echo "starting auth service on ${AUTH_WEB_API_HOST} using ${AUTH_DB_HOST}"
exec go run ./api/services/auth
