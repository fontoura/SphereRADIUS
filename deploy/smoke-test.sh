#!/usr/bin/env bash
#
# End to end smoke test for the Sphere RADIUS docker-compose setup. It brings up
# the stack, waits for the radlet to register, checks system status through the
# CLI, and sends a RADIUS Access-Request for a valid and an invalid user.
#
# Usage: deploy/smoke-test.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/docker-compose.yml"

# Ensure Windows host paths are converted correctly for bind mounts when
# running under Git Bash or similar environments.
export COMPOSE_CONVERT_WINDOWS_PATHS=1

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:8080}"
RADIUS_SECRET="${RADIUS_SECRET:-testing123}"

cleanup() {
  docker compose -f "${COMPOSE_FILE}" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "==> Building and starting the stack"
docker compose -f "${COMPOSE_FILE}" up --build -d

echo "==> Waiting for the radlet to register"
deadline=$(( $(date +%s) + 120 ))
registered=0
while [ "$(date +%s)" -lt "${deadline}" ]; do
  count="$(curl -sf -X POST "${CONTROL_PLANE_URL}/graphql" \
    -H 'Content-Type: application/json' \
    -d '{"query":"{ systemStatus { totalRadlets } }"}' \
    | grep -o '"totalRadlets":[0-9]*' | grep -o '[0-9]*' || echo 0)"
  if [ "${count}" != "0" ] && [ -n "${count}" ]; then
    registered=1
    break
  fi
  sleep 3
done

if [ "${registered}" -ne 1 ]; then
  echo "FAIL: no radlet registered within timeout"
  exit 1
fi

echo "==> Building CLI"
go build -o "${REPO_ROOT}/bin/spherad" "${REPO_ROOT}/cmd/spherad-cli"

echo "==> Showing system status"
"${REPO_ROOT}/bin/spherad" status --control-plane "${CONTROL_PLANE_URL}"

# The RADIUS checks run the test client inside the compose network. This
# avoids host-to-container UDP issues seen on some platforms (for example
# Docker Desktop on Windows) and exercises the same radlet all the same.
run_testclient() {
  docker compose -f "${COMPOSE_FILE}" run --rm --build testclient \
    --server radlet --port 1812 --secret "${RADIUS_SECRET}" "$@"
}

echo "==> Valid user should be accepted"
if ! run_testclient --username alice --password alicepass; then
  echo "FAIL: valid user alice was not accepted"
  exit 1
fi

echo "==> Invalid password should be rejected"
if run_testclient --username alice --password wrongpass; then
  echo "FAIL: invalid password for alice was accepted"
  exit 1
fi

echo "==> Smoke test passed"
