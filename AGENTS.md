# Agent guide

A Go app built on stinger-go.

## Layout

- **`app/`, `cmd/`, `web/src/`: the app.** Yours to change.
- **`stinger/`: the shared Go packages** (`core/*`, `jobs`, `ai`). Synced from stinger-go (`docs/stinger/sync.md`).
  - Fix bugs here, then send the fix back with `make stinger-upstream`.
  - Never import `app/` from `stinger/`.
- **`web/vendor/stinger/`: the React UI kit.** Vendored and synced.
  - Don't edit it. Change behaviour from `web/src` and the shell's config.
  - It owns the look: colors, fonts, sizes, corners, cursors. In `web/src`, use its components, classes and tokens, and never define your own. A look that is missing goes into the kit in stinger-go first (`docs/stinger/adr/0001-the-ui-theme-lives-in-the-kit.md`).
- **`.stinger/`: the sync tool.**

## Commands

- `make test`: go vet, go test (the sync tool's included), web typecheck.
- `make build`: the UI, then the binary, into `bin/`.
- `make dev`: the Go server on :3000 and Vite on :5173.
- `make stinger-check` / `stinger-sync` / `stinger-resolve` / `stinger-upstream`.

## Rules

- **API contract:** keep `/api/v1` stable (paths, JSON fields, status codes, error codes and messages).
  - The vendored UI depends on it.
- **Errors and validation:**
  - Handlers return errors (`api.NotFound("Todo not found")`).
  - Bodies are parsed with `api.Parse` and validated with `api.Fields` (the `{field: [messages]}` shape).
- **Timestamps:** stored as Unix milliseconds; sent as `api.Time` (JavaScript ISO strings).
- **Database connections:** the pool has 8. Close rows and end a transaction before you query the `*sql.DB` again, or busy requests hang waiting for each other.
- **Migrations:** never edit one that has shipped; add the next number.
  - App tables live in `app/migrations` (table `migrations`).
  - Kit tables live in `stinger/core/schema/migrations` (table `stinger_migrations`).
- **Tests:**
  - Call the real handler or function with a real SQLite file in `t.TempDir()`, and assert what a caller sees.
  - Expected values are literals.
  - Mock only what the process doesn't own: the clock and remote HTTP.
- **Dependencies:** standard library first. A new Go dependency needs a reason in the PR.
