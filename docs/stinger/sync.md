# Syncing with stinger-go

Every project built on stinger-go carries the sync tool in `.stinger/` (a
stdlib-only Go program, run as `go run ./.stinger <command>` or through the
`stinger-*` make targets in `stinger.mk`). It pulls stinger-go's changes into the
project, and sends the project's stinger/ fixes back to stinger-go.

## What is synced

`.stinger/patterns.go` owns the lists. In short:

| Synced (stinger-go owns)                | App-owned (never touched)          |
| ------------------------------------- | ---------------------------------- |
| `stinger/**` — the Go packages     | `app/**`, `cmd/**`                 |
| `.stinger/**` — this tool               | `web/src/**`, `web/index.html`     |
| `web/vendor/stinger/**` — the UI kit    | `Makefile`, `Dockerfile`, `README.md` |
| `web/embed.go`, `web/tsconfig.stinger.json`, `web/vite.stinger.ts` (aliases for the vendored UI), `stinger.mk` | `go.mod`/`go.sum`, `web/package.json` (merged, see below) |
| `docs/stinger/**`                       |                                    |
| `.github/workflows/stinger-sync.yml`    |                                    |

A path a project wants to keep its own goes in
`.stinger/boilerplate-sync.json` → `additional_exclusions` (globs).

`go.mod` is merged, not copied: stinger-go's `go` version and direct
requirements are raised in the project when newer, then `go mod tidy` runs.
`web/package.json` dependencies are merged three ways per package, so a
version the project chose is kept unless stinger-go changed it too.

Kit imports name stinger-go's module path; sync rewrites them to the
project's module on the way in, and `upstream` rewrites them back.

## Commands

| Command                              | Does                                                                     |
| ------------------------------------ | ------------------------------------------------------------------------ |
| `make stinger-check`                   | Dry run: writes `.stinger/sync-report.json` and prints what would change   |
| `make stinger-sync`                    | Three-way merge from the last synced commit; conflicts get diff3 markers |
| `go run ./.stinger sync -skip-conflicts` | Clean changes only; conflicts are recorded for later (CI uses this)    |
| `make stinger-resolve`                 | Hands each conflict to a coding agent (`pi`, or `$STINGER_RESOLVE_CMD`), checks the result has no markers and that `go build ./...` passes |
| `make stinger-upstream`                | Opens a pull request on stinger-go with the stinger/ files you changed          |
| `make stinger-version`                 | The stinger-go version and commit this project is on                       |

Sync reads stinger-go from `-from <dir>` or `$STINGER_GO_DIR`, else
`~/Code/stinger-go` when it is a clean checkout of the right repository
(fast-forwarded first), else a fresh clone into a temp directory.

Sync refuses to overwrite a file with uncommitted changes; commit first or
pass `-force`. It records where it got to in `.stinger/boilerplate-sync.json`
(written last, so an interrupted sync can be run again).

### Conflicts

A conflict is written with `<<<<<<<`, `|||||||` (the last synced version)
and `>>>>>>>` markers and listed in `.stinger/needs-review/manifest.json`. A
file with markers is left alone by later syncs until it is resolved. A
conflict skipped with `-skip-conflicts` keeps its base in the manifest, so a
later `sync` or `resolve` merges it again from the right point.

### Sending fixes upstream

`make stinger-upstream` finds the synced files you changed since the last
sync, merges each onto stinger-go's current head, and pushes a branch
`upstream/<project>/<timestamp>` to stinger-go with a pull request (`gh`), or
prints a compare URL. `-dry-run` lists, `-all` takes every clean file,
`-file <path>` picks some, `-no-pr` only pushes. A file changed on both
sides is not offered: sync and resolve it first.

## Starting and adopting

- New project: clone stinger-go, then
  `go run ./.stinger init -module github.com/you/app [-name app]`. It renames
  the module and the command, removes template-only files and starts a
  fresh git history with the sync config pointing at the clone's commit.
- Existing Go project: from a stinger-go checkout,
  `go run ./.stinger adopt -project ../myapp [-exclude 'web/vendor/stinger/shell/src/store/auth.ts' …]`.
  It copies the synced files the project lacks, keeps the ones it already
  has (they show up as local changes), merges `go.mod` and
  `web/package.json`, and writes the sync config.

## CI

`.github/workflows/stinger-sync.yml` runs `check`, then
`sync -skip-conflicts`, twice a day and opens a pull request listing what
changed and any conflicts to resolve locally.
