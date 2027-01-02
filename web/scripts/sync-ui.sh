#!/usr/bin/env bash
# stinger-go only (never synced to projects). Refresh the vendored UI
# (web/vendor/stinger) from a checkout of its source workspace. Projects built on stinger-go get
# it from stinger-go with `go run ./.stinger sync`, like the rest of stinger/.
#
#   web/scripts/sync-ui.sh path/to/source-checkout
#
# Copied whole, then the source's own name is replaced with stinger:
#   @stinger/ui           packages/ui/{src,vendor}
#   @stinger/shell        packages/shell/src (auth, passkeys, settings, MCP,
#                       OAuth consent, storage, layout, ⌘K, API client)
#   @stinger/jobs         packages/jobs/src/client, plus the type-only files it
#                       imports (lifecycle.ts, server/wire-types.ts, server/schema.ts)
#   @stinger/core         the zod schemas the shell's forms import (*.schema.ts)
set -euo pipefail

here="$(cd "$(dirname "$0")/.." && pwd)"
src="${1:?usage: web/scripts/sync-ui.sh path/to/source-checkout}"
[ -d "$src/packages/ui/src" ] || { echo "no UI source at $src" >&2; exit 1; }
dest="$here/vendor/stinger"

CORE_FILES=(
  auth/auth.schema.ts mcp/mcp.schema.ts passkey/passkey.schema.ts
  settings/app-settings.schema.ts storage/storage.schema.ts
)
JOBS_FILES=(lifecycle.ts server/wire-types.ts server/schema.ts)

rm -rf "$dest/ui" "$dest/shell" "$dest/jobs" "$dest/core"
mkdir -p "$dest/ui" "$dest/shell" "$dest/jobs/src" "$dest/core/src"
cp -R "$src/packages/ui/src" "$src/packages/ui/vendor" "$dest/ui/"
cp -R "$src/packages/shell/src" "$dest/shell/"
cp -R "$src/packages/jobs/src/client" "$dest/jobs/src/"
for f in "${JOBS_FILES[@]}"; do
  mkdir -p "$dest/jobs/src/$(dirname "$f")"
  cp "$src/packages/jobs/src/$f" "$dest/jobs/src/$f"
done
for f in "${CORE_FILES[@]}"; do
  mkdir -p "$dest/core/src/$(dirname "$f")"
  cp "$src/packages/core/src/$f" "$dest/core/src/$f"
done
# Tests and per-package configs stay in the source.
find "$dest" \( -name '*.test.ts' -o -name '*.test.tsx' -o -name 'tsconfig.json' \) -delete

# The source's name is its npm scope: @name/ui -> name.
name="$(node -p "require('$src/packages/ui/package.json').name.slice(1).split('/')[0]")"
NAME="$name" find "$dest" -type f ! -name VERSION ! -name '*.woff2' -exec perl -pi -e \
  'BEGIN { $n = $ENV{NAME} } s/\b\Q$n\E/stinger/g; s/\Q\u$n\E/Stinger/g; s/\Q\U$n\E/STINGER/g' {} +

# stinger-go's own theme, on top of the source's (docs/stinger/adr/0001). Its fonts
# are in web/vendor/stinger/fonts, which this script leaves alone. If this fails, the source
# changed the same lines: make the theme edits in web/vendor/stinger by hand, then
#   git diff <commit of the plain copy> -- web/vendor/stinger/{ui,shell,jobs,core} > web/scripts/theme.patch
(cd "$here/.." && git apply web/scripts/theme.patch)

rev="$(git -C "$src" rev-parse --short HEAD 2>/dev/null || echo unknown)"
ver="$(node -p "require('$src/package.json').version" 2>/dev/null || echo unknown)"
printf '%s\n' "$ver ($rev)" > "$dest/VERSION"
echo "Copied $ver ($rev) into web/vendor/stinger."
echo "Now: pnpm --dir web typecheck && pnpm --dir web build"
