#!/usr/bin/env bash
# F004 T044/T046 — unit tests of the custom APISIX plugins (deploy/apisix/tests/lua) in the gateway image: the
# OpenResty CLI `resty` with the shared dict of config.yaml (ew-login-limit, through --http-conf: --shdict refuses a hyphen), APISIX's Lua deps on the path, and
# test doubles for apisix.core and resty.redis. No network. Starts a container: on the shared dev machine run it
# through the testcontainers lock (bash /d/game/tc-lock.sh run <owner> -- bash deploy/apisix/scripts/test-lua.sh).
#   bash deploy/apisix/scripts/test-lua.sh
set -euo pipefail

# Docker bind mounts need a Windows path under Git Bash (pwd -W); Linux CI falls back to pwd.
ROOT="$(cd "$(dirname "$0")/.." && { pwd -W 2>/dev/null || pwd; })"
IMAGE="${APISIX_IMAGE:-apache/apisix:3.13.0-debian}"

MSYS_NO_PATHCONV=1 docker run --rm --network none --entrypoint /usr/local/openresty/bin/resty \
  -v "$ROOT:/w:ro" -w /w/tests/lua \
  "$IMAGE" \
  --http-conf 'lua_shared_dict ew-login-limit 1m;' \
  -I /w/tests/lua/stubs -I /usr/local/apisix -I /usr/local/apisix/deps/share/lua/5.1 \
  /w/tests/lua/run.lua
