#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
RATE_STAGES="${RATE_STAGES:-20s:100,20s:200,20s:400}"
PRE_ALLOCATED_VUS="${PRE_ALLOCATED_VUS:-200}"
MAX_VUS="${MAX_VUS:-2000}"
HTTP_TIMEOUT="${HTTP_TIMEOUT:-10s}"
REPORT_DIR="${REPORT_DIR:-reports/k6/endpoint-max-all}"
DRY_RUN=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --base-url)
      BASE_URL="$2"
      shift 2
      ;;
    --rate-stages)
      RATE_STAGES="$2"
      shift 2
      ;;
    --pre-allocated-vus)
      PRE_ALLOCATED_VUS="$2"
      shift 2
      ;;
    --max-vus)
      MAX_VUS="$2"
      shift 2
      ;;
    --http-timeout)
      HTTP_TIMEOUT="$2"
      shift 2
      ;;
    --report-dir)
      REPORT_DIR="$2"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=true
      shift
      ;;
    *)
      echo "unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

need_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing command: $1" >&2
    exit 1
  fi
}

need_cmd k6
need_cmd curl
need_cmd jq

BASE_URL="${BASE_URL%/}"
mkdir -p "${REPORT_DIR}"

status_code=""
response_body=""

http_request() {
  local method="$1"
  local url="$2"
  local token="${3:-}"
  local body="${4:-}"

  local -a args
  args=(-sS -m 30 -X "${method}" "${url}" -w $'\n%{http_code}')
  if [[ -n "${token}" ]]; then
    args+=(-H "Authorization: Bearer ${token}")
  fi
  if [[ -n "${body}" ]]; then
    args+=(-H "Content-Type: application/json" --data "${body}")
  fi

  local raw
  if ! raw="$(curl "${args[@]}" 2>/dev/null || true)"; then
    status_code="000"
    response_body=""
    return
  fi

  status_code="${raw##*$'\n'}"
  response_body="${raw%$'\n'*}"
}

json_get() {
  local expr="$1"
  local text="${2:-}"
  if [[ -z "${text}" ]]; then
    echo ""
    return
  fi
  jq -r "${expr} // empty" <<<"${text}" 2>/dev/null || true
}

random_suffix() {
  printf "%s%04d" "$(date +%H%M%S)" "$((RANDOM % 10000))"
}

ensure_user() {
  local preferred_username="$1"
  local preferred_password="$2"
  local prefix="$3"
  local username="${preferred_username}"
  local password="${preferred_password:-${ALL_API_AUTO_PASSWORD:-Password123!}}"

  if [[ -z "${username}" ]]; then
    username="${prefix}$(random_suffix)"
    local register_body
    register_body="$(jq -cn --arg u "${username}" --arg e "${username}@k6.local" --arg p "${password}" '{username:$u,email:$e,password:$p}')"
    http_request "POST" "${BASE_URL}/api/v1/auth/register" "" "${register_body}"
    if [[ "${status_code}" != "201" ]]; then
      echo "failed to register seed user: username=${username} status=${status_code}" >&2
      exit 1
    fi
  fi

  local login_body
  login_body="$(jq -cn --arg u "${username}" --arg p "${password}" '{username:$u,password:$p}')"
  http_request "POST" "${BASE_URL}/api/v1/auth/login" "" "${login_body}"
  if [[ "${status_code}" != "200" ]]; then
    echo "failed to login seed user: username=${username} status=${status_code}" >&2
    exit 1
  fi

  local token refresh user_id
  token="$(json_get '.data.access_token' "${response_body}")"
  refresh="$(json_get '.data.refresh_token' "${response_body}")"
  if [[ -z "${token}" ]]; then
    echo "login succeeded but access token is empty: username=${username}" >&2
    exit 1
  fi

  http_request "GET" "${BASE_URL}/api/v1/auth/profile" "${token}" ""
  if [[ "${status_code}" != "200" ]]; then
    echo "failed to get profile: username=${username} status=${status_code}" >&2
    exit 1
  fi
  user_id="$(json_get '.data.id' "${response_body}")"

  printf "%s|%s|%s|%s|%s\n" "${username}" "${password}" "${user_id}" "${token}" "${refresh}"
}

login_existing_user() {
  local username="$1"
  local password="$2"

  local login_body
  login_body="$(jq -cn --arg u "${username}" --arg p "${password}" '{username:$u,password:$p}')"
  http_request "POST" "${BASE_URL}/api/v1/auth/login" "" "${login_body}"
  if [[ "${status_code}" != "200" ]]; then
    echo ""
    return
  fi
  local token refresh user_id
  token="$(json_get '.data.access_token' "${response_body}")"
  refresh="$(json_get '.data.refresh_token' "${response_body}")"
  if [[ -z "${token}" ]]; then
    echo ""
    return
  fi
  http_request "GET" "${BASE_URL}/api/v1/auth/profile" "${token}" ""
  if [[ "${status_code}" != "200" ]]; then
    echo ""
    return
  fi
  user_id="$(json_get '.data.id' "${response_body}")"
  printf "%s|%s|%s|%s|%s\n" "${username}" "${password}" "${user_id}" "${token}" "${refresh}"
}

echo "[1/4] Preparing seed users and resources..."

if [[ "${DRY_RUN}" == "true" ]]; then
  user1_username="user1"
  user1_password="Password123!"
  user1_id="101"
  user1_token="dryrun-token-user1"
  user1_refresh="dryrun-refresh-user1"

  user2_username="user2"
  user2_password="Password123!"
  user2_id="102"
  user2_token="dryrun-token-user2"
  user2_refresh="dryrun-refresh-user2"

  admin_token="dryrun-token-admin"
  admin_available=true

  run_suffix="dryrun"
  community_name="k6suitex"
  community_id="1001"
  post_id="2001"
  comment_id="3001"
  tag_id="4001"
  message_id="5001"
  notification_id="6001"
else
  IFS='|' read -r user1_username user1_password user1_id user1_token user1_refresh <<<"$(ensure_user "${ALL_API_USER1:-}" "${ALL_API_PASS1:-}" "k6u1")"
  IFS='|' read -r user2_username user2_password user2_id user2_token user2_refresh <<<"$(ensure_user "${ALL_API_USER2:-}" "${ALL_API_PASS2:-}" "k6u2")"

  admin_available=false
  admin_token=""
  if [[ -n "${ADMIN_USERNAME:-}" && -n "${ADMIN_PASSWORD:-}" ]]; then
    admin_login="$(login_existing_user "${ADMIN_USERNAME}" "${ADMIN_PASSWORD}")"
    if [[ -n "${admin_login}" ]]; then
      IFS='|' read -r _ _ _ admin_token _ <<<"${admin_login}"
      admin_available=true
    else
      echo "warning: admin login failed, admin endpoints will be skipped" >&2
    fi
  fi

  run_suffix="$(date +%H%M%S)"
  community_name="k6suite${run_suffix}"

  create_community_body="$(jq -cn --arg n "${community_name}" --arg t "k6 suite community" --arg d "k6 suite community" '{name:$n,title:$t,description:$d}')"
  http_request "POST" "${BASE_URL}/api/v1/communities" "${user1_token}" "${create_community_body}"
  if [[ "${status_code}" != "201" ]]; then
    echo "failed to create seed community: status=${status_code}" >&2
    exit 1
  fi
  community_id="$(json_get '.data.id' "${response_body}")"

  create_post_body="$(jq -cn --arg t "k6 suite post ${run_suffix}" --argjson cid "${community_id}" '{title:$t,community_id:$cid,content_blocks:[{type:"text",content:"k6 suite post content"}]}')"
  http_request "POST" "${BASE_URL}/api/v1/posts" "${user1_token}" "${create_post_body}"
  if [[ "${status_code}" != "201" ]]; then
    echo "failed to create seed post: status=${status_code}" >&2
    exit 1
  fi
  post_id="$(json_get '.data.id' "${response_body}")"

  create_comment_body="$(jq -cn --arg c "k6 suite comment ${run_suffix}" '{content:$c}')"
  http_request "POST" "${BASE_URL}/api/v1/posts/${post_id}/comments" "${user2_token}" "${create_comment_body}"
  comment_id=""
  if [[ "${status_code}" == "201" ]]; then
    comment_id="$(json_get '.data.id' "${response_body}")"
  fi

  create_tag_body="$(jq -cn --arg n "k6seedtag${run_suffix}" --arg d "k6 seed tag" '{name:$n,description:$d}')"
  http_request "POST" "${BASE_URL}/api/v1/tags" "${user1_token}" "${create_tag_body}"
  tag_id=""
  if [[ "${status_code}" == "201" ]]; then
    tag_id="$(json_get '.data.id' "${response_body}")"
  fi

  create_message_body="$(jq -cn --argjson rid "${user2_id}" --arg s "k6 seed msg ${run_suffix}" --arg c "k6 seed msg content" '{recipient_id:$rid,subject:$s,content:$c}')"
  http_request "POST" "${BASE_URL}/api/v1/messages" "${user1_token}" "${create_message_body}"
  message_id="$(json_get '.data.id' "${response_body}")"

  user2_seed_post_body="$(jq -cn --arg t "k6 notify seed post ${run_suffix}" --argjson cid "${community_id}" '{title:$t,community_id:$cid,content_blocks:[{type:"text",content:"k6 notify seed post content"}]}')"
  http_request "POST" "${BASE_URL}/api/v1/posts" "${user2_token}" "${user2_seed_post_body}"
  if [[ "${status_code}" == "201" ]]; then
    user2_post_id="$(json_get '.data.id' "${response_body}")"
    vote_body="$(jq -cn '{vote_type:1}')"
    http_request "POST" "${BASE_URL}/api/v1/posts/${user2_post_id}/vote" "${user1_token}" "${vote_body}"
  fi

  http_request "GET" "${BASE_URL}/api/v1/notifications?limit=1" "${user2_token}" ""
  notification_id="$(json_get '.data[0].id' "${response_body}")"
fi

if [[ -z "${comment_id}" ]]; then comment_id="${post_id}"; fi
if [[ -z "${tag_id}" ]]; then tag_id="${post_id}"; fi
if [[ -z "${message_id}" ]]; then message_id="${post_id}"; fi
if [[ -z "${notification_id}" ]]; then notification_id="${post_id}"; fi

resolve_endpoint_path() {
  local method="$1"
  local swagger_path="$2"
  local path="${swagger_path}"

  if [[ "${path}" == /posts/\{id\}* ]]; then
    path="${path/\{id\}/${post_id}}"
  fi
  if [[ "${path}" == /comments/\{id\}* ]]; then
    path="${path/\{id\}/${comment_id}}"
  fi
  if [[ "${path}" == /tags/\{id\}* ]]; then
    path="${path/\{id\}/${tag_id}}"
  fi
  if [[ "${path}" == /messages/\{id\}* ]]; then
    path="${path/\{id\}/${message_id}}"
  fi
  if [[ "${path}" == /notifications/\{id\}* ]]; then
    path="${path/\{id\}/${notification_id}}"
  fi
  if [[ "${path}" == /users/posts/\{id\}/* ]]; then
    path="${path/\{id\}/${post_id}}"
  fi

  path="${path//\{name\}/${community_name}}"
  path="${path//\{username\}/${user2_username}}"
  path="${path//\{user_id\}/${user2_id}}"

  if [[ "${path}" == *"{"* ]]; then
    echo ""
    return
  fi

  if [[ "${swagger_path}" == "/health" || "${swagger_path}" == "/livez" || "${swagger_path}" == "/readyz" ]]; then
    echo "${path}"
    return
  fi
  echo "/api/v1${path}"
}

get_operation_plan() {
  local method="$1"
  local swagger_path="$2"
  local key="${method} ${swagger_path}"
  local endpoint expected auth body skip

  endpoint="$(resolve_endpoint_path "${method}" "${swagger_path}")"
  auth="user1"
  body=""
  skip=""

  case "${method}" in
    GET) expected="200" ;;
    POST) expected="200,201" ;;
    PUT) expected="200" ;;
    DELETE) expected="200,204" ;;
    *) expected="200" ;;
  esac

  case "${key}" in
    "GET /health"|"GET /livez"|"GET /readyz"|"GET /communities"|"GET /communities/{name}"|"GET /communities/{name}/posts"|"GET /posts"|"GET /posts/{id}"|"GET /tags/popular"|"GET /tags/search"|"GET /users/{username}"|"GET /users/{username}/posts"|"GET /users/{username}/comments"|"POST /auth/login"|"POST /auth/register"|"GET /upload/supported-types")
      auth="none"
      ;;
  esac

  case "${key}" in
    "GET /posts") endpoint="/api/v1/posts?limit=20" ;;
    "GET /communities") endpoint="/api/v1/communities?limit=20" ;;
    "GET /tags/search") endpoint="/api/v1/tags/search?q=k6" ;;
    "GET /messages/search") endpoint="/api/v1/messages/search?keyword=k6" ;;
    "GET /notifications") endpoint="/api/v1/notifications?limit=20" ;;
    "GET /messages/connect") skip="websocket endpoint" ;;
    "POST /upload/file"|"POST /upload/image") skip="multipart endpoint not supported by endpoint_max.js" ;;
    "GET /admin/communities")
      if [[ "${admin_available}" == "true" ]]; then
        auth="admin"
      else
        skip="missing admin credentials (ADMIN_USERNAME/ADMIN_PASSWORD)"
      fi
      ;;
    "POST /auth/login")
      auth="none"
      expected="200"
      body="$(jq -cn --arg u "${user1_username}" --arg p "${user1_password}" '{username:$u,password:$p}')"
      ;;
    "POST /auth/register")
      auth="none"
      expected="201,400"
      local reg_user
      reg_user="k6reg$(random_suffix)"
      body="$(jq -cn --arg u "${reg_user}" --arg e "${reg_user}@k6.local" --arg p "Password123!" '{username:$u,email:$e,password:$p}')"
      ;;
    "POST /auth/refresh")
      auth="none"
      expected="200,401"
      body="$(jq -cn --arg r "${user1_refresh}" '{refresh_token:$r}')"
      ;;
    "POST /auth/logout")
      expected="200,401"
      body="$(jq -cn --arg r "${user1_refresh}" '{refresh_token:$r}')"
      ;;
    "POST /communities")
      expected="201,400,409"
      body="$(jq -cn --arg n "k6one${run_suffix}" --arg t "k6 one click community" --arg d "k6 endpoint ceiling test" '{name:$n,title:$t,description:$d}')"
      ;;
    "PUT /communities/{name}")
      body="$(jq -cn --arg t "k6 updated title ${run_suffix}" --arg d "k6 updated description" '{title:$t,description:$d}')"
      ;;
    "POST /communities/{name}/subscribe")
      auth="user2"
      expected="200,400,404"
      body="$(jq -cn '{notification_enabled:true}')"
      ;;
    "DELETE /communities/{name}/unsubscribe")
      auth="user2"
      expected="200,204,400,404"
      ;;
    "PUT /communities/{name}/subscription/settings")
      auth="user2"
      expected="200,400,404"
      body="$(jq -cn '{notification_enabled:false}')"
      ;;
    "POST /posts")
      expected="201,400"
      body="$(jq -cn --arg t "k6 endpoint max post ${run_suffix}" --argjson cid "${community_id}" '{title:$t,community_id:$cid,content_blocks:[{type:"text",content:"k6 post content"}]}')"
      ;;
    "PUT /posts/{id}")
      body="$(jq -cn --arg t "k6 updated post ${run_suffix}" '{title:$t}')"
      ;;
    "POST /posts/{id}/comments")
      auth="user2"
      expected="201,400,404"
      body="$(jq -cn --arg c "k6 comment ${run_suffix}" '{content:$c}')"
      ;;
    "POST /posts/{id}/vote")
      auth="user2"
      expected="200,400,409,404"
      body="$(jq -cn '{vote_type:1}')"
      ;;
    "POST /comments/{id}/vote")
      expected="200,400,409,404"
      body="$(jq -cn '{vote_type:1}')"
      ;;
    "PUT /comments/{id}")
      expected="200,400,403,404"
      body="$(jq -cn --arg c "k6 updated comment ${run_suffix}" '{content:$c}')"
      ;;
    "DELETE /comments/{id}")
      expected="200,204,403,404"
      ;;
    "POST /tags")
      expected="201,400,409"
      body="$(jq -cn --arg n "k6tag${run_suffix}" --arg d "k6 tag" '{name:$n,description:$d}')"
      ;;
    "PUT /tags/{id}")
      expected="200,400,404"
      body="$(jq -cn '{description:"k6 tag updated"}')"
      ;;
    "POST /messages")
      expected="200,201,400"
      body="$(jq -cn --argjson rid "${user2_id}" --arg s "k6 message" --arg c "k6 message content" '{recipient_id:$rid,subject:$s,content:$c}')"
      ;;
    "POST /messages/send")
      expected="200,201,400"
      body="$(jq -cn --argjson rid "${user2_id}" --arg s "k6 message send" --arg c "k6 message send content" '{recipient_id:$rid,subject:$s,content:$c}')"
      ;;
    "POST /messages/{id}/revoke")
      expected="200,400,404"
      body="$(jq -cn '{}')"
      ;;
    "POST /messages/batch/revoke")
      expected="200,400"
      body="$(jq -cn --argjson mid "${message_id}" '{message_ids:[$mid]}')"
      ;;
    "POST /messages/bulk/delete")
      expected="200,400"
      body="$(jq -cn --argjson mid "${message_id}" '{message_ids:[$mid]}')"
      ;;
    "POST /messages/bulk/read")
      expected="200,400"
      body="$(jq -cn --argjson mid "${message_id}" '{message_ids:[$mid]}')"
      ;;
    "PUT /messages/{id}/read")
      expected="200,400,404"
      body="$(jq -cn '{}')"
      ;;
    "PUT /messages/conversation/{user_id}/read")
      expected="200,400,404"
      body="$(jq -cn '{}')"
      ;;
    "POST /notifications/broadcast")
      if [[ "${admin_available}" == "true" ]]; then
        auth="admin"
        expected="200,201,400"
        body="$(jq -cn '{title:"k6 broadcast",content:"k6 broadcast content",notification_type:"system"}')"
      else
        skip="missing admin credentials (ADMIN_USERNAME/ADMIN_PASSWORD)"
      fi
      ;;
    "POST /notifications/read-all")
      body="$(jq -cn '{}')"
      ;;
    "POST /notifications/bulk/read")
      expected="200,400"
      body="$(jq -cn --argjson nid "${notification_id}" '{notification_ids:[$nid]}')"
      ;;
    "POST /notifications/bulk/delete")
      expected="200,400"
      body="$(jq -cn --argjson nid "${notification_id}" '{notification_ids:[$nid]}')"
      ;;
    "PUT /notifications/{id}/read")
      expected="200,400,404"
      body="$(jq -cn '{}')"
      ;;
    "PUT /notifications/settings")
      body="$(jq -cn '{settings:{push_notifications:false}}')"
      ;;
    "DELETE /notifications/{id}")
      expected="200,204,404"
      ;;
    "POST /users/{username}/follow")
      expected="200,400,404,409"
      ;;
    "POST /users/{username}/unfollow")
      expected="200,400,404"
      ;;
    "POST /users/posts/{id}/save")
      expected="200,400,404"
      ;;
    "DELETE /users/posts/{id}/unsave")
      expected="200,204,400,404"
      ;;
    "DELETE /upload/delete")
      expected="200,400,404"
      body="$(jq -cn '{url:"https://example.com/not-exists.png"}')"
      ;;
    "PUT /users/profile")
      body="$(jq -cn --arg b "k6 profile ${run_suffix}" '{bio:$b}')"
      ;;
    "PUT /users/privacy")
      body="$(jq -cn '{show_email:false}')"
      ;;
  esac

  if [[ -z "${endpoint}" && -z "${skip}" ]]; then
    skip="missing path variable seed data"
  fi

  printf "%s\x1f%s\x1f%s\x1f%s\x1f%s\n" "${endpoint}" "${expected}" "${auth}" "${body}" "${skip}"
}

echo "[2/4] Building endpoint sequence from docs/swagger.json ..."
mapfile -t operations < <(jq -r '
  .paths | to_entries[]
  | .key as $p
  | .value | to_entries[]
  | select(.key | test("^(get|post|put|delete|patch|options|head)$"))
  | "\(.key|ascii_upcase) \($p)"
' docs/swagger.json | sort)

results_tsv="${REPORT_DIR}/.endpoint-max-all-results.tsv"
rm -f "${results_tsv}"

append_result() {
  printf "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n" \
    "$1" "$2" "$3" "$4" "$5" "$6" "$7" "$8" "$9" "${10}" "${11}" >>"${results_tsv}"
}

safe_key() {
  local value="$1"
  value="$(echo "${value}" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/_/g; s/^_+//; s/_+$//')"
  echo "${value}"
}

for i in "${!operations[@]}"; do
  op="${operations[$i]}"
  method="${op%% *}"
  swagger_path="${op#* }"
  key="${method} ${swagger_path}"
  idx="$((i + 1))"

  plan="$(get_operation_plan "${method}" "${swagger_path}")"
  IFS=$'\x1f' read -r endpoint expected auth body skip <<<"${plan}"

  file_key="$(safe_key "${method}_${swagger_path}")"
  summary_path="${REPORT_DIR}/${file_key}-summary.json"
  metrics_path="${REPORT_DIR}/${file_key}-metrics.json"

  if [[ -n "${skip}" ]]; then
    echo "[${idx}/${#operations[@]}] SKIP ${key} => ${skip}"
    append_result "${key}" "${endpoint}" "skipped" "${skip}" "" "" "" "" "" "" ""
    continue
  fi

  auth_mode="none"
  bearer_token=""
  case "${auth}" in
    user1) auth_mode="bearer"; bearer_token="${user1_token}" ;;
    user2) auth_mode="bearer"; bearer_token="${user2_token}" ;;
    admin) auth_mode="bearer"; bearer_token="${admin_token}" ;;
    *) auth_mode="none" ;;
  esac

  env_pairs=(
    "BASE_URL=${BASE_URL}"
    "METHOD=${method}"
    "ENDPOINT_PATH=${endpoint}"
    "EXPECTED_STATUSES=${expected}"
    "RATE_STAGES=${RATE_STAGES}"
    "PRE_ALLOCATED_VUS=${PRE_ALLOCATED_VUS}"
    "MAX_VUS=${MAX_VUS}"
    "HTTP_TIMEOUT=${HTTP_TIMEOUT}"
    "AUTH_MODE=${auth_mode}"
    "MAX_UNEXPECTED_STATUS=0"
    "MAX_THROTTLED_STATUS=0"
  )
  if [[ -n "${bearer_token}" ]]; then
    env_pairs+=("BEARER_TOKEN=${bearer_token}")
  fi
  if [[ -n "${body}" ]]; then
    env_pairs+=("BODY_JSON=${body}")
  fi

  k6_args=(run)
  for pair in "${env_pairs[@]}"; do
    k6_args+=(-e "${pair}")
  done
  k6_args+=(--summary-export="${summary_path}" --out "json=${metrics_path}" scripts/k6/endpoint_max.js)

  if [[ "${DRY_RUN}" == "true" ]]; then
    echo "[${idx}/${#operations[@]}] RUN  ${key}"
    echo "         DRY-RUN k6 ${k6_args[*]}"
    append_result "${key}" "${endpoint}" "dry-run" "" "" "" "" "" "" "" "${summary_path}"
    continue
  fi

  echo "[${idx}/${#operations[@]}] RUN  ${key}"
  set +e
  k6 "${k6_args[@]}"
  exit_code=$?
  set -e

  req_rate=""
  p95_ms=""
  p99_ms=""
  failed_rate=""
  success_rate=""
  if [[ -f "${summary_path}" ]]; then
    req_rate="$(jq -r '.metrics.http_reqs.values.rate // empty' "${summary_path}")"
    p95_ms="$(jq -r '.metrics.http_req_duration.values["p(95)"] // empty' "${summary_path}")"
    p99_ms="$(jq -r '.metrics.http_req_duration.values["p(99)"] // empty' "${summary_path}")"
    failed_rate="$(jq -r '.metrics.http_req_failed.values.rate // empty' "${summary_path}")"
    success_rate="$(jq -r '.metrics.endpoint_success_rate.values.rate // empty' "${summary_path}")"
  fi

  if [[ "${exit_code}" -eq 0 ]]; then
    append_result "${key}" "${endpoint}" "ok" "" "${exit_code}" "${req_rate}" "${p95_ms}" "${p99_ms}" "${failed_rate}" "${success_rate}" "${summary_path}"
  else
    append_result "${key}" "${endpoint}" "failed" "k6 exit code ${exit_code} (likely thresholds failed)" "${exit_code}" "${req_rate}" "${p95_ms}" "${p99_ms}" "${failed_rate}" "${success_rate}" "${summary_path}"
  fi
done

echo "[3/4] Writing aggregate reports ..."
csv_path="${REPORT_DIR}/endpoint-max-all-results.csv"
md_path="${REPORT_DIR}/endpoint-max-all-results.md"

csv_escape() {
  local value="${1//\"/\"\"}"
  printf "\"%s\"" "${value}"
}

{
  echo "operation,endpoint,status,reason,k6_exit,req_rate,p95_ms,p99_ms,failed_rate,success_rate,summary"
  while IFS=$'\t' read -r c1 c2 c3 c4 c5 c6 c7 c8 c9 c10 c11; do
    csv_escape "${c1}"; printf ","
    csv_escape "${c2}"; printf ","
    csv_escape "${c3}"; printf ","
    csv_escape "${c4}"; printf ","
    csv_escape "${c5}"; printf ","
    csv_escape "${c6}"; printf ","
    csv_escape "${c7}"; printf ","
    csv_escape "${c8}"; printf ","
    csv_escape "${c9}"; printf ","
    csv_escape "${c10}"; printf ","
    csv_escape "${c11}"; printf "\n"
  done <"${results_tsv}"
} >"${csv_path}"

ok_count="$(awk -F'\t' '$3=="ok"{c++} END{print c+0}' "${results_tsv}")"
failed_count="$(awk -F'\t' '$3=="failed"{c++} END{print c+0}' "${results_tsv}")"
skipped_count="$(awk -F'\t' '$3=="skipped"{c++} END{print c+0}' "${results_tsv}")"
dry_count="$(awk -F'\t' '$3=="dry-run"{c++} END{print c+0}' "${results_tsv}")"
total_count="$(wc -l <"${results_tsv}" | tr -d ' ')"

{
  echo "# Endpoint Max All Results"
  echo
  echo "- Base URL: \`${BASE_URL}\`"
  echo "- Total: ${total_count}"
  echo "- OK: ${ok_count}"
  echo "- Failed: ${failed_count}"
  echo "- Skipped: ${skipped_count}"
  if [[ "${dry_count}" != "0" ]]; then
    echo "- DryRun: ${dry_count}"
  fi
  echo
  echo "## Top 20 by req/s"
  echo
  echo "| Operation | req/s | p95(ms) | p99(ms) | failed_rate | success_rate |"
  echo "|---|---:|---:|---:|---:|---:|"
  awk -F'\t' '$3=="ok" && $6!="" {print}' "${results_tsv}" | sort -t$'\t' -k6,6nr | head -20 | while IFS=$'\t' read -r c1 _ _ _ _ c6 c7 c8 c9 c10 _; do
    echo "| ${c1} | ${c6} | ${c7} | ${c8} | ${c9} | ${c10} |"
  done
  echo
  echo "## Full Results"
  echo
  echo "| Operation | Status | req/s | p95(ms) | p99(ms) | Reason |"
  echo "|---|---|---:|---:|---:|---|"
  while IFS=$'\t' read -r c1 _ c3 c4 _ c6 c7 c8 _ _ _; do
    echo "| ${c1} | ${c3} | ${c6} | ${c7} | ${c8} | ${c4} |"
  done <"${results_tsv}"
} >"${md_path}"

echo "[4/4] Done."
echo "CSV: ${csv_path}"
echo "MD : ${md_path}"

if [[ "${failed_count}" != "0" ]]; then
  echo "warning: ${failed_count} endpoint runs exited non-zero (see report)" >&2
fi
