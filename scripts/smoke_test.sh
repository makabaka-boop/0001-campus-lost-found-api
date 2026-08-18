#!/usr/bin/env bash
set -euo pipefail

# Smoke test: build the server, start it with a temp DB, poll health,
# create a FOUND record, fetch its detail, then clean up process and files.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PORT="${PORT:-18080}"
BASE="http://127.0.0.1:${PORT}"
TMPDIR_BIN="$(mktemp -d)"
TMPDIR_DB="$(mktemp -d)"
BIN="${TMPDIR_BIN}/server"
DB="${TMPDIR_DB}/smoke.db"
PID=""

cleanup() {
  if [[ -n "${PID}" ]] && kill -0 "${PID}" 2>/dev/null; then
    kill "${PID}" 2>/dev/null || true
    wait "${PID}" 2>/dev/null || true
  fi
  rm -rf "${TMPDIR_BIN}" "${TMPDIR_DB}"
  unset GOCACHE
}
trap cleanup EXIT

echo "building server..."
export GOCACHE="${TMPDIR_BIN}/gocache"
export GOTOOLCHAIN=local
(cd "${ROOT}" && CGO_ENABLED=0 go build -trimpath -o "${BIN}" ./cmd/server)

echo "starting server on :${PORT} ..."
PORT="${PORT}" DB_PATH="${DB}" STATIC_DIR="${ROOT}/web/static" "${BIN}" &
PID=$!

echo "polling /healthz ..."
ok=""
for i in $(seq 1 50); do
  if code="$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/healthz" 2>/dev/null || true)"; then
    if [[ "${code}" == "200" ]]; then
      ok="true"
      break
    fi
  fi
  sleep 0.2
done
if [[ "${ok}" != "true" ]]; then
  echo "health check failed" >&2
  exit 1
fi
echo "health OK"

echo "creating FOUND record ..."
RESP="$(curl -s -X POST "${BASE}/api/v1/items" \
  -H 'Content-Type: application/json' \
  -H 'X-User-Id: smoke-user' \
  -d '{"item_type":"FOUND","title":"黑色钱包","category":"钱包","location":"图书馆","contact_name":"拾到者","contact_type":"PHONE","contact_value":"13800138000","description":"冒烟测试物品"}')"

echo "${RESP}" | grep -q '"item"' || { echo "create missing item: ${RESP}" >&2; exit 1; }

ITEM_ID="$(echo "${RESP}" | grep -oE '"item":\{"id":[0-9]+' | grep -oE '[0-9]+' | head -n1)"
if [[ -z "${ITEM_ID}" ]]; then
  echo "failed to extract item id" >&2
  exit 1
fi

echo "fetching detail id=${ITEM_ID} ..."
DETAIL="$(curl -s -H 'X-User-Id: smoke-user' "${BASE}/api/v1/items/${ITEM_ID}")"
echo "${DETAIL}" | grep -q '"title":"黑色钱包"' || { echo "detail mismatch: ${DETAIL}" >&2; exit 1; }
echo "${DETAIL}" | grep -q '"status":"OPEN"' || { echo "status mismatch: ${DETAIL}" >&2; exit 1; }

echo "smoke test passed"
