#!/usr/bin/env bash
set -euo pipefail

revision=${SSH_ORIGINAL_COMMAND:-${1:-}}
if [[ ! $revision =~ ^[0-9a-f]{40}$ ]]; then
    echo "Expected a full Git commit SHA." >&2
    exit 1
fi

cd /opt/buyer-portal
exec 9>.deploy.lock
flock -w 120 9

cd app
git fetch --no-tags origin +refs/heads/main:refs/remotes/origin/main
main_revision=$(git rev-parse refs/remotes/origin/main)
if [[ $revision != "$main_revision" ]]; then
    echo "Expected current origin/main ($main_revision), received $revision." >&2
    exit 1
fi
git checkout --detach "$revision"

export COMPOSE_PARALLEL_LIMIT=1
compose=(docker compose --project-name buyer-portal --env-file ../.env
    -f compose.yml -f compose.prod.yml)
"${compose[@]}" build
"${compose[@]}" up -d --wait --wait-timeout 90

frontend_url=http://127.0.0.1:18080
curl --fail --silent --show-error --max-time 5 --retry 10 --retry-all-errors \
    --retry-delay 2 "$frontend_url/healthz" > /dev/null
curl --fail --silent --show-error --max-time 10 "$frontend_url/api/v1/orders" > /dev/null
printf 'Deployed %s\n' "$revision"
