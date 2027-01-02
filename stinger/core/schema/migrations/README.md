# Kit migrations

Applied by `schema.Migrate` in numeric order and recorded in
`stinger_migrations`. Timestamps are integer Unix milliseconds, as in stinger.

| Number | Owner |
| ------ | ----- |
| 001    | core: users, kv |
| 002    | stinger/core/passkey |
| 003    | stinger/core/mcp: api_keys, oauth_clients, oauth_grants |
| 004    | stinger/jobs |
| 005    | stinger/core/storage (reserved; storage keeps no rows) |
| 006    | stinger/core/settings (reserved; settings live in kv) |
| 007    | stinger/jobs: the index a claim reads waiting jobs through |
| 008    | stinger/jobs: the claim index again, led by the job's name |
| 009+   | next free |
