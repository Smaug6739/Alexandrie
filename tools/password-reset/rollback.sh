#!/usr/bin/env bash
#
# Remove the admin patch (frontend and backend) and bring the containers back
# to the stock images.
#
# Usage:  sudo ./rollback.sh
#
set -euo pipefail

APP_DIR="${APP_DIR:-/opt/alexandrie}"
OVERRIDE="$APP_DIR/docker-compose.override.yml"
MARKER="# alexandrie-password-reset"

say() { printf '\n\033[1m==> %s\033[0m\n' "$*"; }
ok()  { printf '    \033[32mOK\033[0m %s\n' "$*"; }
die() { printf '\n\033[31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }

command -v docker >/dev/null 2>&1 || die "docker was not found in PATH"
[ -f "$APP_DIR/docker-compose.yml" ] || die "missing $APP_DIR/docker-compose.yml (pass APP_DIR=/path/to/stack)"

say "1/3 Detaching the patch"
if [ -f "$OVERRIDE.pre-reset" ]; then
  mv "$OVERRIDE.pre-reset" "$OVERRIDE"
  ok "restored your previous docker-compose.override.yml"
elif [ -f "$OVERRIDE" ] && grep -q "$MARKER" "$OVERRIDE"; then
  rm -f "$OVERRIDE"
  ok "docker-compose.override.yml removed"
else
  echo "    the patch is not installed (no override file, or it is not ours)"
fi

say "2/3 Restarting containers"
cd "$APP_DIR"
# --force-recreate guarantees the patch bind mounts are detached.
docker compose up -d --force-recreate frontend backend

say "3/3 Verifying"
BACK_OK=0
for _ in $(seq 1 45); do
  if docker compose exec -T frontend sh -c 'test ! -f /app/.output/CUSTOM_BUILD' >/dev/null 2>&1 \
     && docker compose exec -T frontend node -e "fetch('http://127.0.0.1:8200/').then(r => process.exit(r.ok ? 0 : 1)).catch(() => process.exit(1))" >/dev/null 2>&1 \
     && docker compose exec -T frontend node -e "fetch('http://backend:8201/api/users').then(r => process.exit(r.status === 401 ? 0 : 1)).catch(() => process.exit(1))" >/dev/null 2>&1; then
    BACK_OK=1
    break
  fi
  sleep 1
done
[ "$BACK_OK" = 1 ] || die "the containers did not come back on the stock images. Logs: cd $APP_DIR && docker compose logs --tail=80 frontend backend"
ok "frontend and backend run the stock images again"

printf '\n\033[32mRolled back.\033[0m You can delete %s/frontend-custom and %s/backend-custom.\n' "$APP_DIR" "$APP_DIR"
