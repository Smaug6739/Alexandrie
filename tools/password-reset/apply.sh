#!/usr/bin/env bash
#
# Alexandrie admin patch: password reset, user creation with a password,
# username editing and user deletion.
#
# Installs the prebuilt frontend into /opt/alexandrie/frontend-custom/.output and
# the patched backend binary into /opt/alexandrie/backend-custom/backend_app, then
# bind-mounts both through docker-compose.override.yml. Images are never rebuilt.
#
# Usage:  sudo ./apply.sh
#         sudo APP_DIR=/srv/alexandrie ./apply.sh
#
set -euo pipefail

BUNDLE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="${APP_DIR:-/opt/alexandrie}"
TARGET_DIR="$APP_DIR/frontend-custom"
OUTPUT_DIR="$TARGET_DIR/.output"
BACKEND_DIR="$APP_DIR/backend-custom"
BACKEND_BIN="$BACKEND_DIR/backend_app"
BACKEND_SRC="$BUNDLE_DIR/backend_app"
ARCHIVE="$BUNDLE_DIR/frontend-output.tar.gz"
OVERRIDE="$APP_DIR/docker-compose.override.yml"
MARKER="# alexandrie-password-reset"
BACKEND_MARKER="custom-build=admin-users-patch"

say()  { printf '\n\033[1m==> %s\033[0m\n' "$*"; }
ok()   { printf '    \033[32mOK\033[0m %s\n' "$*"; }
die()  { printf '\n\033[31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }

write_override() {
  local with_backend="$1"
  {
    printf '%s\n' "$MARKER"
    printf '%s\n' "# Created by apply.sh: mount the patched build over the stock images."
    printf '%s\n' "# Run rollback.sh (or delete this file) to go back to the stock images."
    printf '%s\n' "services:"
    printf '%s\n' "  frontend:"
    printf '%s\n' "    volumes:"
    printf '      - "%s:/app/.output:ro"\n' "$OUTPUT_DIR"
    if [ "$with_backend" = yes ]; then
      printf '%s\n' "  backend:"
      printf '%s\n' "    volumes:"
      printf '      - "%s:/app/backend_app:ro"\n' "$BACKEND_BIN"
    fi
  } > "$OVERRIDE"
}

say "1/7 Checking the environment"
command -v docker >/dev/null 2>&1 || die "docker was not found in PATH"
docker compose version >/dev/null 2>&1 || die "the 'docker compose' plugin is not available"
[ -f "$APP_DIR/docker-compose.yml" ] || die "missing $APP_DIR/docker-compose.yml (pass APP_DIR=/path/to/stack)"
[ -f "$ARCHIVE" ] || die "missing $ARCHIVE — is the bundle unpacked completely?"
ok "docker and compose are available"

say "2/7 Verifying checksums"
if [ -f "$BUNDLE_DIR/SHA256SUMS.txt" ]; then
  ( cd "$BUNDLE_DIR" && sha256sum -c SHA256SUMS.txt --ignore-missing ) || die "checksum mismatch — a file was corrupted in transit"
else
  echo "    SHA256SUMS.txt not found, skipping"
fi

say "3/7 Unpacking the frontend"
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

say "4/7 Installing the backend"
WITH_BACKEND=no
if [ -f "$BACKEND_SRC" ]; then
  mkdir -p "$BACKEND_DIR"
  if [ -f "$BACKEND_BIN" ] && cmp -s "$BACKEND_SRC" "$BACKEND_BIN"; then
    ok "the binary is already installed, nothing to update"
  else
    if [ -f "$BACKEND_BIN" ]; then
      cp -f "$BACKEND_BIN" "$BACKEND_DIR/backend-app-backup-$(date +%Y%m%d-%H%M%S)"
      ok "previous binary kept"
    fi
    cp -f "$BACKEND_SRC" "$BACKEND_BIN"
    chmod 755 "$BACKEND_BIN"
    ok "patched backend installed at $BACKEND_BIN"
  fi
  WITH_BACKEND=yes
else
  echo "    backend_app is not in the bundle — patching the frontend only"
fi

say "5/7 Wiring it into the containers"
if [ -f "$OVERRIDE" ] && ! grep -q "$MARKER" "$OVERRIDE"; then
  cp "$OVERRIDE" "$OVERRIDE.pre-reset"
  ok "your existing docker-compose.override.yml was saved as docker-compose.override.yml.pre-reset"
fi
write_override "$WITH_BACKEND"
ok "docker-compose.override.yml written"

say "6/7 Restarting containers"
cd "$APP_DIR"
# --force-recreate is required: a bind mount pins the inode of the mounted
# directory, while the previous build is renamed to output-backup-*. Without
# recreating, compose sees an unchanged config and the container keeps serving
# the old files.
if [ "$WITH_BACKEND" = yes ]; then
  docker compose up -d --force-recreate frontend backend
else
  docker compose up -d --force-recreate frontend
fi

say "7/7 Verifying"
GOT_MARKER=""
for _ in $(seq 1 30); do
  GOT_MARKER="$(docker compose exec -T frontend cat /app/.output/CUSTOM_BUILD 2>/dev/null || true)"
  [ "$GOT_MARKER" = "$EXPECTED_MARKER" ] && break
  sleep 1
done
if [ "$GOT_MARKER" != "$EXPECTED_MARKER" ]; then
  printf '      container reports:\n%s\n' "${GOT_MARKER:-<empty>}"
  die "the container serves a different frontend build. Logs: cd $APP_DIR && docker compose logs --tail=80 frontend"
fi
ok "frontend: the container runs the new build"
printf '%s\n' "$GOT_MARKER" | sed 's/^/      /'

if [ "$WITH_BACKEND" = yes ]; then
  API_OK=0
  for _ in $(seq 1 60); do
    if docker compose logs --since 3m --no-color backend 2>/dev/null | grep -q "$BACKEND_MARKER" \
       && docker compose exec -T frontend node -e "fetch('http://backend:8201/api/users').then(r => process.exit(r.status === 401 ? 0 : 1)).catch(() => process.exit(1))" >/dev/null 2>&1; then
      API_OK=1
      break
    fi
    sleep 1
  done

  if [ "$API_OK" != 1 ]; then
    printf '\n\033[33mThe backend did not come up with the patch — restoring the stock binary.\033[0m\n'
    docker compose logs --tail=40 backend || true
    write_override no
    docker compose up -d --force-recreate backend || true
    die "the backend was rolled back to the stock image; the frontend patch is still applied. Send the output above."
  fi
  ok "backend: the patched binary is running (API responds, marker found in logs)"
fi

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
printf '\n\033[32mDone.\033[0m Admin panel: Users - reset icon; user page - delete and username editing; Create Users - password field.\n'
[ -n "$PORT_LINE" ] && printf 'Published port: %s (use the server address with this port)\n' "$PORT_LINE"
printf 'Rollback: sudo %s/rollback.sh\n' "$BUNDLE_DIR"
