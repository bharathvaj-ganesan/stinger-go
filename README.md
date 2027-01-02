# stinger-go

[![Deploy with Coolify](https://img.shields.io/badge/Deploy%20with-Coolify-8C52FF?style=for-the-badge&logo=coolify&logoColor=white)](#deploy-with-coolify)

stinger-go is a Go boilerplate for small self-hosted web apps:

- **Server:** Go's `net/http`, pure-Go SQLite (`modernc.org/sqlite`, no CGO)
  and numbered SQL migrations.
- **Delivery:** one static binary with the React UI embedded.
- **API:** JSON under `/api/v1`. The React shell and jobs dashboard in
  `web/vendor/stinger` run on it.

## Screenshots

| Todos | Jobs |
| ----- | ---- |
| ![Todo list in the example app](docs/screenshots/todos.png) | ![Jobs dashboard with completed jobs](docs/screenshots/jobs.png) |
| **Storage** | **Settings** |
| ![File storage browser](docs/screenshots/storage.png) | ![Appearance settings with the theme picker](docs/screenshots/settings.png) |
| **MCP** | |
| ![MCP settings with the server URL and API keys](docs/screenshots/mcp.png) | |

## Packages

The packages live in `stinger/`:

```go
import (
	"github.com/you/app/stinger/core/auth"
	"github.com/you/app/stinger/jobs"
	"github.com/you/app/stinger/ai"
)
```

| Feature | Package |
| ------- | ------- |
| App composition: CORS, body limit, probes, JSON 404 | `stinger/core/server` |
| Env and config | `stinger/core/config` |
| Envelope, errors, router, client IP | `stinger/core/api` |
| Users, JWT sessions, admin key | `stinger/core/auth` |
| Passkeys (WebAuthn) | `stinger/core/passkey` |
| MCP server, OAuth 2.1, API keys | `stinger/core/mcp` |
| File storage: local disk, memory, ZIP | `stinger/core/storage` |
| App settings | `stinger/core/settings` |
| Key-value store with TTLs | `stinger/core/kv` |
| Rate limits | `stinger/core/ratelimit` |
| Logging, request logs, OTLP export | `stinger/core/logger` |
| Pushover notifications | `stinger/core/notification` |
| Tables and migrations | `stinger/core/schema`, `stinger/core/sqlitedb` |
| SPA serving | `stinger/core/spa` |
| Job queue: retries, cron, dashboard API | `stinger/jobs` |
| LLM client (Anthropic, OpenAI-compatible) | `stinger/ai` |

The example app in `app/` is a todo feature: CRUD routes, two
background jobs and MCP tools.

## Quick start

```sh
git clone https://github.com/bharathvaj-ganesan/stinger-go myapp && cd myapp
go run ./.stinger init -module github.com/you/myapp   # rename, fresh git history
make build && ./bin/myapp                            # http://localhost:3000
make dev                                             # Go + Vite with live reload on :5173
make test
```

Configuration is environment variables, read from the environment
or a `.env` file:

- `PORT`, `ORIGIN`, `DATABASE_URL`, `UPLOADS_DIR`
- `JWT_SECRET_KEY`, `ADMIN_AUTH_KEY`: both required in production
- `RP_ID`, `CORS_ALLOWED_ORIGINS`, `TRUSTED_PROXIES`
- `LOG_LEVEL`, `OTEL_*`, `PUSHOVER_*`, `DEFAULT_MODEL`

`stinger/core/config` lists them all.

## Deploy with Coolify

On your [Coolify](https://coolify.io) instance:

1. In a project, click **+ New** and choose **Public Repository**.
2. Paste `https://github.com/bharathvaj-ganesan/stinger-go` and click
   **Check Repository**.
3. Set the build strategy to **Docker Compose**, the base directory to `/` and
   the compose location to `/docker-compose.yaml`.
4. Under **Domains**, give the `app` service your domain with port 3000, such
   as `https://app.example.com:3000`. Visitors still use the normal HTTPS port.
5. Click **Deploy**, then open the site and create your account right away:
   the first account created is the admin.

Coolify generates `JWT_SECRET_KEY` and `ADMIN_AUTH_KEY`. The database and
uploads are kept in the `data` volume, so they survive redeploys.

## Staying in sync

Projects pull stinger/ and UI updates with `make stinger-sync`, which does a
three-way merge. They send stinger/ fixes back with `make stinger-upstream`. See
[docs/stinger/sync.md](docs/stinger/sync.md).

The UI in `web/vendor/stinger` is refreshed from a source checkout with
`web/scripts/sync-ui.sh` (in stinger-go only), which then applies the theme
(`web/scripts/theme.patch`).

## Credits

stinger-go is based on the work of [Ashik Nesin](https://github.com/ashikNesin).

The UI follows the look of [pi.dev](https://pi.dev) and uses its Niphra typefaces
([SIL Open Font License](web/vendor/stinger/fonts/OFL.txt)).
