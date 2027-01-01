// Package stinger holds stinger-go's shared packages: stinger/core (auth,
// sessions, passkeys, MCP, storage, settings, kv, logging, …), stinger/jobs
// and stinger/ai. Everything under stinger/ is synced from stinger-go by
// `go run ./.stinger sync` (docs/stinger/sync.md): change it in a project only
// to fix a bug or add something every project wants, then send it back with
// `go run ./.stinger upstream`.
//
// Rules for code in stinger/:
//   - Standard library plus the dependencies already in stinger-go's go.mod.
//   - Never import a package outside stinger/: it is the boilerplate, the
//     project's own code is not.
//   - Import other stinger packages by the full module path. Sync rewrites
//     github.com/bharathvaj-ganesan/stinger-go to the project's module path.
package stinger
