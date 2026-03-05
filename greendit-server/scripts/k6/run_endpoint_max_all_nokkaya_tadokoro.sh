#!/usr/bin/env bash
set -euo pipefail

# Usage:
#   bash scripts/k6/run_endpoint_max_all_nokkaya_tadokoro.sh
# Optional:
#   BASE_URL=http://127.0.0.1:8080 RATE_STAGES='20s:100,20s:200,20s:400' bash scripts/k6/run_endpoint_max_all_nokkaya_tadokoro.sh

export LANG="${LANG:-C.UTF-8}"
export LC_ALL="${LC_ALL:-C.UTF-8}"

export BASE_URL="${BASE_URL:-http://192.168.152.1:8080}"

export ALL_API_USER1='Nokkaya03'
export ALL_API_PASS1='123456'
export ALL_API_USER2='田所浩二'
export ALL_API_PASS2='114514'

export RATE_STAGES="${RATE_STAGES:-20s:100,20s:200,20s:400}"
export PRE_ALLOCATED_VUS="${PRE_ALLOCATED_VUS:-1000}"
export MAX_VUS="${MAX_VUS:-5000}"
export HTTP_TIMEOUT="${HTTP_TIMEOUT:-10s}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

make endpoint-max-all
