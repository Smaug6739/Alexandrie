#!/usr/bin/env bash
#
# Install the "admin password reset" frontend patch on an offline Alexandrie box.
#
# Copies the prebuilt frontend into /opt/alexandrie/frontend-custom/.output and
# bind-mounts it over /app/.output through docker-compose.override.yml.
# The image itself is never rebuilt, so no registry, buildx or internet is needed.
#
# Usage:  sudo ./apply.sh
#         sudo APP_DIR=/srv/alexandrie ./apply.sh
#
set -euo pipefail

BUNDLE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="${APP_DIR:-/opt/alexandrie}"
TARGET_DIR="$APP_DIR/frontend-custom"
OUTPUT_DIR="$TARGET_DIR/.output"
ARCHIVE="$BUNDLE_DIR/frontend-output.tar.gz"
OVERRIDE="$APP_DIR/docker-compose.override.yml"
MARKER="# alexandrie-password-reset"

say()  { printf '\n\033[1m==> %s\033[0m\n' "$*"; }
ok()   { printf '    \033[32mOK\033[0m %s\n' "$*"; }
die()  { printf '\n\033[31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }

say "1/6 Checking the environment"
command -v docker >/dev/null 2>&1 || die "docker was not found in PATH"
docker compose version >/dev/null 2>&1 || die "the 'docker compose' plugin is not available"
[ -f "$APP_DIR/docker-compose.yml" ] || die "missing $APP_DIR/docker-compose.yml (pass APP_DIR=/path/to/stack)"
[ -f "$ARCHIVE" ] || die "missing $ARCHIVE — is the bundle unpacked completely?"
ok "docker and compose are available"

say "2/6 Verifying the archive checksum"
if [ -f "$BUNDLE_DIR/SHA256SUMS.txt" ]; then
  ( cd "$BUNDLE_DIR" && sha256sum -c SHA256SUMS.txt --ignore-missing ) || die "checksum mismatch — the archive was corrupted in transit"
else
  echo "    SHA256SUMS.txt not found, skipping"
fi

say "3/6 Unpacking the frontend"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT
tar -xzf "$ARCHIVE" -C "$TMP_DIR"
[ -f "$TMP_DIR/.output/server/index.mjs" ] || die "the archive has no .output/server/index.mjs — extraction failed"
[ -f "$TMP_DIR/.output/CUSTOM_BUILD" ] || die "the archive has no CUSTOM_BUILD marker — wrong bundle?"
EXPECTED_MARKER="$(cat "$TMP_DIR/.output/CUSTOM_BUILD")"

mkdir -p "$TARGET_DIR"
if [ -d "$OUTPUT_DIR" ]; then
  PREV="$TARGET_DIR/output-backup-$(date +%Y%m%d-%H%M%S)"
  mv "$OUTPUT_DIR" "$PREV"
  ok "previous build kept at $PREV"
fi
rm -rf "$OUTPUT_DIR"
mv "$TMP_DIR/.output" "$OUTPUT_DIR"
chmod -R a+rX "$OUTPUT_DIR"
ok "frontend unpacked to $OUTPUT_DIR ($(du -sh "$OUTPUT_DIR" | cut -f1))"

say "4/6 Wiring it into the frontend container"
if [ -f "$OVERRIDE" ] && ! grep -q "$MARKER" "$OVERRIDE"; then
  cp "$OVERRIDE" "$OVERRIDE.pre-reset"
  ok "your existing docker-compose.override.yml was saved as docker-compose.override.yml.pre-reset"
fi
cat > "$OVERRIDE" <<EOF
$MARKER
# Created by apply.sh: mount the patched frontend over the stock image.
# Run rollback.sh (or delete this file) to go back to the stock frontend.
services:
  frontend:
    volumes:
      - "$OUTPUT_DIR:/app/.output:ro"
EOF
ok "docker-compose.override.yml written"

say "5/6 Restarting frontend"
cd "$APP_DIR"
# --force-recreate is required: a bind mount pins the inode of the mounted
# directory, while apply.sh renames the old build to output-backup-*. Without
# recreating the container, compose sees an unchanged config and the container
# keeps serving the old files.
docker compose up -d --force-recreate frontend

say "6/6 Verifying"
GOT_MARKER=""
for _ in $(seq 1 30); do
  GOT_MARKER="$(docker compose exec -T frontend cat /app/.output/CUSTOM_BUILD 2>/dev/null || true)"
  [ "$GOT_MARKER" = "$EXPECTED_MARKER" ] && break
  sleep 1
done
if [ "$GOT_MARKER" != "$EXPECTED_MARKER" ]; then
  printf '      container reports:\n%s\n' "${GOT_MARKER:-<empty>}"
  die "the container serves a different build. Logs: cd $APP_DIR && docker compose logs --tail=80 frontend"
fi
ok "the container runs the patched frontend:"
printf '%s\n' "$GOT_MARKER" | sed 's/^/      /'

HTTP_OK=0
for _ in $(seq 1 30); do
  if docker compose exec -T frontend node -e "fetch('http://127.0.0.1:8200/').then(r => process.exit(r.ok ? 0 : 1)).catch(() => process.exit(1))" >/dev/null 2>&1; then
    HTTP_OK=1
    break
  fi
  sleep 1
done
[ "$HTTP_OK" = 1 ] || die "the app does not answer inside the container. Logs: cd $APP_DIR && docker compose logs --tail=80 frontend"
ok "the app answers with HTTP 200 inside the container"

PORT_LINE="$(docker compose port frontend 8200 2>/dev/null || true)"
printf '\n\033[32mDone.\033[0m Open the admin panel: Users -> the reset icon in a row, or "Reset password" on a user page.\n'
[ -n "$PORT_LINE" ] && printf 'Published port: %s (use the server address with this port)\n' "$PORT_LINE"
printf 'Rollback: sudo %s/rollback.sh\n' "$BUNDLE_DIR"
