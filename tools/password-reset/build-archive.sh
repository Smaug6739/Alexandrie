#!/usr/bin/env bash
#
# Rebuild the frontend from source and pack .output into a deployable archive.
#
# Requires bun (https://bun.sh) and network access to the npm registry.
# The resulting archive is what apply.sh expects in this directory.
#
# Usage:  ./build-archive.sh [output.tar.gz]
#
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR="$(cd "$HERE/../../frontend" && pwd)"
OUT="${1:-$HERE/frontend-output.tar.gz}"

cd "$FRONTEND_DIR"

command -v bun >/dev/null 2>&1 || { echo "ERROR: bun is required (https://bun.sh)" >&2; exit 1; }

echo "==> Installing dependencies (frozen lockfile)"
bun install --frozen-lockfile

echo "==> Building (nuxt, node-server preset)"
NODE_ENV=production bun run build

printf 'alexandrie-frontend-custom-build\nfeature: admin password reset button\nbuilt: %s\n' \
  "$(date -u +%Y-%m-%dT%H:%M:%SZ)" > .output/CUSTOM_BUILD

# -h dereferences symlinks. On Windows the build replaces some nested dependencies
# with junctions that carry absolute C:\... targets; archived as-is they are broken
# links on Linux. --hard-dereference keeps every file a real entry too.
echo "==> Packing $OUT"
rm -f "$OUT"
tar -czh --hard-dereference -f "$OUT" .output

sha256sum "$OUT" | tee "$(dirname "$OUT")/SHA256SUMS.txt"
echo "==> Done: $OUT ($(du -h "$OUT" | cut -f1))"
