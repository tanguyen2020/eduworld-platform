#!/usr/bin/env bash
# `make migrate-lint` (local and CI job go.yml/migrate-lint): validate the Atlas migrations of one or more modules.
# Usage: scripts/dev/migrate-lint.sh <module>...
#
# For each module:
#   1. integrity  — `atlas migrate validate --dir …` (no dev database): atlas.sum must match the files.
#   2. SQL replay — `atlas migrate apply` of the whole directory into a fresh scratch database on the dev server
#                   (atlas_lint_<module>_<pid>, created then dropped; atlas_dev itself is not touched), the way
#                   `make migrate` / cmd/migrate apply it. apply checks atlas.sum again, honours atlas:txmode and
#                   creates the atlas_schema_revisions schema first.
#
# Why not `atlas migrate validate --dev-url atlas_dev`: every baseline (version 00000000000001) grants
# USAGE/SELECT on atlas_schema_revisions to the module roles (readiness check of the binaries). That schema only
# exists in a database where `migrate apply` ran, so the replay on an empty dev database failed at version 1 for
# every module; pre-creating it does not help because Atlas refuses a dev database that has any schema besides an
# empty public ("connected database is not clean"). Migration files and atlas.sum stay untouched (R12).
#
# The scratch database lives on the PostgreSQL server of ATLAS_DEV_URL, whose cluster roles (<module>_migrator,
# <module>_app, chat_purger, …) come from deploy/postgres/init/02-roles.sh (compose bootstrap, also in CI).
#
# Environment (passed by the Makefile): ATLAS_IMAGE, POSTGRES_IMAGE, ATLAS_DEV_URL (superuser DSN of the dev
# database, host as seen from ATLAS_NETWORK), ATLAS_NETWORK (docker network of the PostgreSQL server).
set -euo pipefail
cd "$(dirname "$0")/../.."

: "${ATLAS_IMAGE:?ATLAS_IMAGE is required (tools/versions.mk)}"
: "${POSTGRES_IMAGE:?POSTGRES_IMAGE is required (tools/versions.mk)}"
: "${ATLAS_DEV_URL:?ATLAS_DEV_URL is required}"
ATLAS_NETWORK="${ATLAS_NETWORK:-eduworld_default}"
[ "$#" -gt 0 ] || { echo "usage: $0 <module>..." >&2; exit 2; }

root=$(pwd -W 2>/dev/null || pwd)
log=$(mktemp)
scratch=""

atlas() {
  MSYS_NO_PATHCONV=1 docker run --rm --network "$ATLAS_NETWORK" -e ATLAS_NO_UPDATE_NOTIFIER=1 \
    -v "$root/src/backend/modules:/modules" "$ATLAS_IMAGE" "$@"
}
psql_dev() { # one statement per -c (CREATE/DROP DATABASE cannot run in a transaction block)
  MSYS_NO_PATHCONV=1 docker run --rm --network "$ATLAS_NETWORK" -e PGOPTIONS='-c client_min_messages=warning' "$POSTGRES_IMAGE" \
    psql "$ATLAS_DEV_URL" -v ON_ERROR_STOP=1 -qAt "$@"
}
drop_scratch() {
  if [ -n "$scratch" ]; then
    psql_dev -c "DROP DATABASE IF EXISTS $scratch WITH (FORCE)" >/dev/null || true
    scratch=""
  fi
}
cleanup() { drop_scratch; rm -f "$log"; }
trap cleanup EXIT

failed=()
for m in "$@"; do
  case "$m" in *[!a-z]*|"") echo "migrate-lint: invalid module name '$m'" >&2; exit 2 ;; esac
  dir="file:///modules/$m/migrations"
  [ -f "src/backend/modules/$m/migrations/atlas.sum" ] || { echo "migrate-lint: $m: no migrations/atlas.sum" >&2; failed+=("$m"); continue; }

  if ! atlas migrate validate --dir "$dir" >"$log" 2>&1; then
    echo "migrate-lint: $m: FAIL integrity (atlas.sum)" >&2; cat "$log" >&2; failed+=("$m"); continue
  fi

  scratch="atlas_lint_${m}_$$"
  url=$(printf '%s' "$ATLAS_DEV_URL" | sed -E "s#^(postgres(ql)?://[^/]+)/[^?]*#\1/${scratch}#")
  psql_dev -c "DROP DATABASE IF EXISTS $scratch WITH (FORCE)" -c "CREATE DATABASE $scratch" >/dev/null
  if atlas migrate apply --dir "$dir" --url "$url" >"$log" 2>&1; then
    files=$(sed -nE 's/^ *-- ([0-9]+) migrations?$/\1/p' "$log" | tail -n 1)
    stmts=$(sed -nE 's/^ *-- ([0-9]+) sql statements?$/\1/p' "$log" | tail -n 1)
    echo "migrate-lint: $m: ok (atlas.sum valid, replayed ${files:-?} migrations / ${stmts:-?} statements)"
  else
    echo "migrate-lint: $m: FAIL SQL replay" >&2; cat "$log" >&2; failed+=("$m")
  fi
  drop_scratch
done

if [ "${#failed[@]}" -gt 0 ]; then
  echo "migrate-lint: failed: ${failed[*]}" >&2
  exit 1
fi
