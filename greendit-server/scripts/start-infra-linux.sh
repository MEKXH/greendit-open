#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="${ROOT_DIR}/compose.greendit-infra.yaml"
ENV_FILE="${ROOT_DIR}/.env"

LOCAL_IMAGE="${API_IMAGE_LOCAL:-greendit-server-api:local}"
BUILD_VERSION="${BUILD_VERSION:-local-$(date +%Y%m%d%H%M%S)}"
GO_PROXY_VALUE="${GOPROXY:-https://proxy.golang.com.cn|https://goproxy.cn|https://proxy.golang.org|direct}"
ACTION="${1:-up}"

read_env_or_default() {
  local key="$1"
  local fallback="$2"
  local line
  line="$(grep -E "^${key}=" "${ENV_FILE}" 2>/dev/null | tail -n 1 || true)"
  if [[ -z "${line}" ]]; then
    echo "${fallback}"
    return
  fi
  echo "${line#*=}"
}

if ! command -v docker >/dev/null 2>&1; then
  echo "[ERROR] docker command not found. Please install Docker first."
  exit 1
fi

if [[ ! -f "${ENV_FILE}" ]]; then
  echo "[ERROR] .env not found: ${ENV_FILE}"
  exit 1
fi

if [[ ! -f "${COMPOSE_FILE}" ]]; then
  echo "[ERROR] compose file not found: ${COMPOSE_FILE}"
  exit 1
fi

compose_cmd() {
  docker compose --env-file "${ENV_FILE}" -f "${COMPOSE_FILE}" "$@"
}

cd "${ROOT_DIR}"

echo "==============================================================="
echo " Greendit Infra One-Click (Linux)"
echo "==============================================================="

case "${ACTION}" in
  up|start)
    echo "[1/3] Building local API image: ${LOCAL_IMAGE}"
    docker build \
      -t "${LOCAL_IMAGE}" \
      --build-arg VERSION="${BUILD_VERSION}" \
      --build-arg GOPROXY="${GO_PROXY_VALUE}" \
      -f Dockerfile \
      .

    echo "[2/3] Starting stack with compose.greendit-infra.yaml"
    if ! API_IMAGE="${LOCAL_IMAGE}" compose_cmd up -d --remove-orphans; then
      echo "[ERROR] compose startup failed. Collecting diagnostics..."
      compose_cmd ps || true
      compose_cmd logs --tail 200 rabbitmq || true
      exit 1
    fi

    echo "[3/3] Checking status"
    compose_cmd ps

    api_port="${API_PORT:-$(read_env_or_default API_PORT 8080)}"

    if command -v curl >/dev/null 2>&1; then
      echo "[HEALTH] api  : http://127.0.0.1:${api_port}/health"
      curl -fsS "http://127.0.0.1:${api_port}/health" && echo
    else
      echo "[INFO] curl not found, skip health checks."
    fi

    echo "[DONE] Build and startup completed."
    ;;
  down)
    echo "[1/1] Stopping and removing containers (volumes preserved)."
    compose_cmd down --remove-orphans
    echo "[DONE] Stack is down."
    ;;
  stop)
    echo "[1/1] Stopping containers (keep containers/networks for quick restart)."
    compose_cmd stop
    echo "[DONE] Containers stopped."
    ;;
  ps|status)
    compose_cmd ps
    ;;
  *)
    echo "Usage: $0 [up|down|stop|ps]"
    exit 1
    ;;
esac
