# Changelog

`go run ./.stinger sync` shows the sections between a project's version and the
one it syncs to. Each `## x.y.z` heading matches `.stinger/VERSION`.

## 0.3.2

- The UI is stored compressed. `precompress()` (`web/vite.stinger.ts`) writes each text file under `assets/` as `.gz` and `.br` in place of the file, and `spa.Handler` sends the stored bytes to a browser that accepts them (a client that accepts neither gets the `.gz` unpacked). Add `precompress()` to the plugins in your `web/vite.config.ts`; without it nothing changes. `vite preview` cannot serve such a build: run the binary.
- The template loads each page when its route is first opened (`web/src/App.tsx`). With both, a first visit downloads 335 kB, down from 1,362 kB.
- `sqlitedb.Stmts` keeps a query prepared. The session lookup, which runs on every signed-in request, uses it.
- `api.OK`, `api.Fail` and `api.WriteError` encode a struct, not a map, and `api.Time` allocates once. The JSON is the same, byte for byte.

## 0.3.1

- `sqlitedb.Open` keeps a pool of 8 connections. It kept two and reopened the rest under load. With 256 clients, reads are about 4 times faster; with 64, writes are about twice as fast.
- A query now waits when all 8 are busy. Code that queries the `*sql.DB` while it still holds rows or a transaction can hang under load: finish with one first.
- `stinger.mk` works with pnpm 12, which refused `--frozen-lockfile` because the lockfile doesn't list pnpm itself.

## 0.3.0

`kit/` is now `stinger/`:

- `kit/<pkg>` moved to `stinger/core/<pkg>`: api, auth, config, kv, logger, mcp, passkey, ratelimit, schema, server, settings, spa, sqlitedb and storage.
- `kit/jobs` moved to `stinger/jobs` and `kit/ai` to `stinger/ai`.
- `kit/notify` is now `stinger/core/notification`, package `notification`.

Breaking for project code that imports these packages. After `make stinger-sync`, which removes `kit/` and adds `stinger/`, update your imports. In a module `M`:

```sh
grep -rl --include='*.go' 'M/kit/' . | xargs sed -i -E \
  -e 's#M/kit/notify#M/stinger/core/notification#' \
  -e 's#M/kit/(jobs|ai)#M/stinger/\1#' \
  -e 's#M/kit/#M/stinger/core/#'
```

Then rename `notify.` to `notification.` where you use it, and run `gofmt -w`.

**From 0.2.x, sync twice.** The 0.2 sync tool that runs the first sync doesn't list `stinger/**`: it deletes `kit/` and updates `.stinger/` but adds no `stinger/`. Restore the sync state and run the new tool:

```sh
make stinger-sync
git checkout HEAD -- .stinger/boilerplate-sync.json
make stinger-sync
```

- **Sync tool:** sync now classifies with the `syncedPatterns` of both stinger-go commits it syncs between, not just its own copy's. A later release that moves boilerplate syncs in one run.

## 0.2.0

On the wire:

- **kit/mcp** answers `/mcp` like the official MCP SDK (2.4.0), checked against the SDK's own responses:
  - MCP 2026-07-28 requests, with SSE once a tool sends a notification, and `subscriptions/listen`.
  - 2025-era clients over stateless SSE, or refused when `RejectLegacyClients` is set.
  - The SDK's status codes, headers, JSON-RPC errors, zod-style messages and output-schema checks.
  - New: `Service.NotifyToolsChanged`, `Service.Close` (call it on shutdown) and `mcp.Notify` for progress notifications from a tool.
  - The default `ServerName` is `"stinger"`.
- **kit/logger** exports OTLP logs as protobuf by default; `OTEL_EXPORTER_OTLP_(LOGS_)PROTOCOL=http/json` switches to JSON.
  - It also follows the OTel exporter's retry rules, `Retry-After`, gzip, TLS and `OTEL_RESOURCE_ATTRIBUTES` handling.
  - `ExportOptions.ResourceAttributes` is now the raw variable string.
- **Example app:** the todo tools' schemas are exactly what stinger's zod schemas list as, and `/mcp` streams are closed on shutdown.

## 0.1.1

- stinger.mk no longer becomes the default goal of the Makefile that includes it:
  a bare `make` runs the project's first target again. Projects that set
  `.DEFAULT_GOAL` to work around it can drop that line.

## 0.1.0

- First release: the stinger feature set.
  - **Kit:**
    - server, config, api, auth (users, JWT sessions, admin key)
    - passkey, mcp (Streamable HTTP, OAuth 2.1, API keys)
    - jobs (queue, retries, cron, dashboard API), storage, settings
    - kv, ratelimit, logger (OTLP export), notify (Pushover), ai, schema, sqlitedb, spa
  - **UI:** shell, jobs dashboard and UI kit.
  - **Example app:** todos (routes, jobs, MCP tools).
  - **Sync tool (`.stinger`):** `check`, `sync`, `resolve`, `upstream`, `adopt`, `init`, `version`.
