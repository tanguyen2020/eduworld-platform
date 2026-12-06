#!/usr/bin/env bash
# F004 T034 — boots each rendered gateway (APISIX standalone, same image/mounts as compose) without
# its dependencies and probes it: the configuration loads (custom plugins, shared dict, #END) and the
# route table is the expected one. Upstreams/Keycloak are absent, so only routing is asserted.
#   bash deploy/apisix/scripts/validate-standalone.sh
set -euo pipefail

# Docker bind mounts need a Windows path under Git Bash (pwd -W); Linux CI falls back to pwd.
ROOT="$(cd "$(dirname "$0")/.." && { pwd -W 2>/dev/null || pwd; })"
IMAGE="${APISIX_IMAGE:-apache/apisix:3.13.0-debian}"
fail=0

probe() { curl -s -o /dev/null -w '%{http_code}' -X "$2" "http://127.0.0.1:$1$3" || true; }
body() { curl -s -X "$2" "http://127.0.0.1:$1$3" || true; }

run_gateway() {
  local gw="$1" port="$2" name="ew-apisix-validate-$1"
  docker rm -f "$name" >/dev/null 2>&1 || true
  MSYS_NO_PATHCONV=1 docker run -d --name "$name" -p "127.0.0.1:${port}:9080" \
    -e APISIX_STAND_ALONE=true -e EW_APISIX_LOGIN_KEY_SECRET=validate-only \
    -v "$ROOT/config.yaml:/usr/local/apisix/conf/config.yaml:ro" \
    -v "$ROOT/standalone/$gw/apisix.yaml:/usr/local/apisix/conf/apisix.yaml:ro" \
    -v "$ROOT/plugins:/usr/local/apisix/custom/apisix/plugins:ro" \
    "$IMAGE" >/dev/null
  for _ in $(seq 1 60); do
    [ "$(probe "$port" GET /__ew_ready)" = "404" ] && return 0
    if [ "$(docker inspect -f '{{.State.Running}}' "$name")" != "true" ]; then break; fi
    sleep 1
  done
  echo "::error::$gw gateway did not start"; docker logs "$name" 2>&1 | tail -40; return 1
}

expect() { # gateway port method path predicate description
  local got; got="$(probe "$2" "$3" "$4")"
  if ! eval "[ \"$got\" $5 ]"; then echo "::error::$1 $3 $4 -> $got, want $5 ($6)"; fail=1; else echo "ok $1 $3 $4 -> $got"; fi
}
expect_no_route() {
  if body "$2" "$3" "$4" | grep -q 'Route Not Found'; then echo "ok $1 $3 $4 -> no route"; else echo "::error::$1 $3 $4 is routed ($5)"; fail=1; fi
}
expect_route() {
  if body "$2" "$3" "$4" | grep -q 'Route Not Found'; then echo "::error::$1 $3 $4 has no route ($5)"; fail=1; else echo "ok $1 $3 $4 -> routed"; fi
}

cleanup() { docker rm -f ew-apisix-validate-public ew-apisix-validate-internal >/dev/null 2>&1 || true; }
trap cleanup EXIT

run_gateway public 19080
run_gateway internal 19180

# Public: internal prefixes absent, player/login routes present, OIDC before the tenant header
# (openid-connect 2599 > ew-tenant-header 2500): no bearer → 401 even without X-Tenant-Id. The 400
# TENANT_HEADER_REQUIRED path needs a real token and is covered by tests/smoke.test.mjs (F004-AC-11).
for p in /api/v1/admin/tenants /api/v1/sis/connections /api/v1/game-admin/quests /internal/v1/x /metrics; do
  expect_no_route public 19080 GET "$p" "internal prefix on the public gateway"
done
expect_route public 19080 GET /api/v1/game/client-config "public client config"
expect public 19080 GET /api/v1/game/profile "= 401" "no bearer → 401 before the tenant header check (F004-AC-13)"
expect public 19080 POST /api/v1/auth/game/login "!= 404" "login route"
# F004 T046: routes of the rate profiles load (uri_regex rendered as route vars, ew-api-rate key_uri_segment).
expect_route public 19080 POST /api/v1/learning/activity-attempts/x/responses "answer profile route (uri_regex)"
expect_route public 19080 POST /api/v1/schools/x/sis-imports "CSV import profile route (uri_regex)"
expect_route public 19080 POST /api/v1/auth/game/logout "auth profile route"
# SECURITY_ARCHITECTURE §14: POST /chat/reports has its own route (profile chat_report), OIDC before the counter.
expect_route public 19080 POST /api/v1/chat/reports "chat_report profile route"
expect public 19080 POST /api/v1/chat/reports "= 401" "chat report without bearer → 401 (counted per sub)"
# portal_login_rate: password:forgot and token:refresh have their own ew-login-key counters on the portal host. The
# upstream is absent (5xx), but the limiter runs first: the 4th forgot of one identifier in the hour is 429 even from
# four devices, and another identifier still passes (never per IP: every probe comes from 127.0.0.1).
portal_post() { # path json → status (portal host of routes/env/local.env)
  curl -s -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:19080$1" -H 'Host: localhost'     -H 'Content-Type: application/json' --data "$2" || true
}
for i in 1 2 3; do
  got="$(portal_post /api/v1/auth/portal/password:forgot "{\"identifier\":\"Co.Lan\",\"device_id\":\"dev-$i\"}")"
  if [ "$got" = "404" ] || [ "$got" = "429" ]; then echo "::error::forgot #$i -> $got"; fail=1; else echo "ok forgot #$i -> $got"; fi
done
got="$(portal_post /api/v1/auth/portal/password:forgot '{"identifier":" co.lan ","device_id":"dev-4"}')"
if [ "$got" = "429" ]; then echo "ok forgot #4 same identifier -> 429"; else echo "::error::forgot #4 -> $got, want 429"; fail=1; fi
got="$(portal_post /api/v1/auth/portal/password:forgot '{"identifier":"co.hoa","device_id":"dev-5"}')"
if [ "$got" != "429" ] && [ "$got" != "404" ]; then echo "ok forgot other identifier -> $got"; else echo "::error::forgot other identifier -> $got"; fail=1; fi
got="$(portal_post /api/v1/auth/portal/token:refresh '')"
if [ "$got" != "404" ] && [ "$got" != "429" ]; then echo "ok portal refresh route -> $got"; else echo "::error::portal refresh -> $got"; fail=1; fi
# F133: CORS preflight of the Web build (play origin of routes/env/local.env EW_CORS_GAME_ORIGINS) is answered on
# the game routes with the game headers, and never on the portal cookie route.
acao() { # port path origin [host] → Access-Control-Allow-Origin of a preflight
  curl -s -o /dev/null -D - -X OPTIONS "http://127.0.0.1:$1$2" -H "Origin: $3" ${4:+-H "Host: $4"} \
    -H 'Access-Control-Request-Method: POST' \
    -H 'Access-Control-Request-Headers: content-type,x-client-version,x-client-platform,x-device-id' \
    | tr -d '\r' | sed -n 's/^[Aa]ccess-[Cc]ontrol-[Aa]llow-[Oo]rigin: //p' || true
}
cors_expect() { # description got want
  if [ "$2" = "$3" ]; then echo "ok cors $1 -> '${2}'"; else echo "::error::cors $1 -> '${2}', want '${3}'"; fail=1; fi
}
play="$(sed -n 's/^EW_CORS_GAME_ORIGINS=//p' "$ROOT/routes/env/local.env" | cut -d, -f1)"
cors_expect "game login from the Web build" "$(acao 19080 /api/v1/auth/game/login "$play")" "$play"
cors_expect "client-config from the Web build" "$(acao 19080 /api/v1/game/client-config "$play")" "$play"
cors_expect "player route from the Web build" "$(acao 19080 /api/v1/learning/my-assignments "$play")" "$play"
cors_expect "portal login from the Web build" "$(acao 19080 /api/v1/auth/portal/login "$play" localhost)" ""
cors_expect "game login from an unknown origin" "$(acao 19080 /api/v1/auth/game/login https://evil.example)" ""
# Internal: platform prefixes present, player routes absent.
expect_route internal 19180 GET /api/v1/admin/tenants "admin on the internal gateway"
expect_route internal 19180 POST /api/v1/cms/media:presign-upload "media presign profile route"
expect_no_route internal 19180 GET /api/v1/game/profile "player route on the internal gateway"
expect_no_route internal 19180 POST /api/v1/auth/game/login "login route on the internal gateway"

if docker logs ew-apisix-validate-public 2>&1 | grep -E 'failed to load plugin|failed to check|invalid configuration' ; then
  echo "::error::public gateway reported configuration errors"; fail=1
fi
exit "$fail"
