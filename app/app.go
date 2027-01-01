// Package app is the example application built on stinger-go: the part a new project replaces.
// It is app-owned: `go run ./.stinger sync` never touches it.
//
// New wires stinger's packages:
//
//	public      /api/v1/auth, /api/v1/passkey
//	MCP         /mcp, /.well-known/oauth-*, /oauth/*  (stinger/core/mcp)
//	session     /api/v1/todos (todos.go), /jobs, /storage, /settings, /mcp
//	probes      /health, /ready                        (stinger/core/server)
//	everything else: the React UI embedded from web/dist (stinger/core/spa)
package app

import (
	"database/sql"
	"io/fs"
	"net/http"
	"time"

	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/api"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/auth"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/config"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/kv"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/mcp"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/passkey"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/ratelimit"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/server"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/settings"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/spa"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/core/storage"
	"github.com/bharathvaj-ganesan/stinger-go/stinger/jobs"
	"github.com/bharathvaj-ganesan/stinger-go/web"
)

// Name is the app's display name.
const Name = "stinger-go"

// Configure is the app's config. Change
// stinger's defaults for this app here.
func Configure(env config.Env, c *config.Config) {
	c.App.Name = Name
}

// Options are everything New needs. Tests build them directly.
type Options struct {
	DB     *sql.DB
	Env    config.Env
	Config *config.Config
	// Storage is where uploads go; nil: the local disk at Env.UploadsDir.
	Storage storage.Adapter
	// Dist is the built UI; nil: the one embedded in the binary.
	Dist fs.FS
	// Now is the clock; nil: time.Now.
	Now func() time.Time
	// Wrap wraps the whole handler (request logging).
	Wrap []func(http.Handler) http.Handler
}

// App is the running app: its handler and its job queue.
type App struct {
	*server.App
	Jobs     *jobs.Queue
	MCP      *mcp.Service
	Settings *settings.Service
	Auth     *auth.Service
	Todos    *Todos
}

// New builds the app.
func New(o Options) (*App, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Dist == nil {
		o.Dist = web.Dist()
	}
	if o.Storage == nil {
		local, err := storage.NewLocal(o.Env.UploadsDir)
		if err != nil {
			return nil, err
		}
		o.Storage = local
	}
	cfg := o.Config
	limits := ratelimit.NewSet(cfg, o.Env.TrustedProxies, ratelimit.NewMemory(o.Now))
	authSvc := auth.New(o.DB, o.Env, cfg, limits, o.Now)
	queue := jobs.New(jobs.Options{DB: o.DB, Config: cfg, KV: kv.New(o.DB, o.Now), Now: o.Now})
	todos := &Todos{DB: o.DB, Now: o.Now}
	registerTodoJobs(queue, todos)

	mcpSvc := mcp.New(mcp.Options{DB: o.DB, Env: o.Env, Config: cfg, Auth: authSvc, Limits: limits, Now: o.Now})
	mcpSvc.AddTool(mcp.Whoami)
	registerTodoTools(mcpSvc, todos)

	appSettings := settings.New(o.DB, settings.Options{Now: o.Now})
	store := storage.New(storage.Options{Adapter: o.Storage, Config: cfg, RequireSession: authSvc.RequireSession, Limits: limits})

	a := &App{Jobs: queue, MCP: mcpSvc, Settings: appSettings, Auth: authSvc, Todos: todos}
	a.App = server.New(server.Options{
		Env:            o.Env,
		Now:            o.Now,
		Wrap:           o.Wrap,
		OpenCORSPaths:  mcp.OpenCORSPaths,
		LargeBodyPaths: []string{"/api/v1" + storage.UploadPath},
		Fallback:       spa.Handler(o.Dist, spa.Options{Name: cfg.App.Name}),
		Routes: func(rt *api.Router) {
			// Public
			authSvc.Register(rt)
			passkey.New(o.DB, authSvc, passkey.OptionsFrom(cfg), limits, o.Now).Register(rt)
			// MCP: the endpoint, OAuth discovery and endpoints (outside /api/v1),
			// and the account routes at /api/v1/mcp.
			mcpSvc.Register(rt)

			// Signed in (cookie or bearer token)
			private := rt.Group("", authSvc.RequireSession)
			todos.Register(private)
			appSettings.Register(private)
			queue.RegisterRoutes(rt, authSvc.RequireSession)
			store.Register(rt)
		},
	})
	return a, nil
}
