package app

import (
	"net/http"
	"net/http/pprof"
	"strconv"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp" // init:metrics

	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/errs"
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/httpx"
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/middleware"
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/tracing" // init:otel
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/version"
)

// routes builds the public API: global middleware, operational endpoints and
// the versioned API with every feature mounted on it.
func (a *App) routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	if a.cfg.HTTP.TrustedProxies > 0 {
		r.Use(chimiddleware.ClientIPFromXFFTrustedProxies(a.cfg.HTTP.TrustedProxies))
	} else {
		r.Use(chimiddleware.ClientIPFromRemoteAddr)
	}
	// init:otel:begin
	if a.cfg.Tracing.Enabled {
		r.Use(tracing.Middleware(a.cfg.Tracing.ServiceName))
	}
	// init:otel:end
	r.Use(middleware.Logger(a.logger))
	r.Use(middleware.Recover)
	// init:metrics:begin
	if a.cfg.Metrics.Enabled {
		r.Use(middleware.Metrics(a.registry))
	}
	// init:metrics:end
	r.Use(middleware.SecurityHeaders)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: a.cfg.HTTP.CORSAllowedOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "If-Match", "X-Request-ID"},
		ExposedHeaders: []string{"ETag", "X-Request-ID"},
		MaxAge:         300,
	}))
	r.Use(chimiddleware.RequestSize(int64(a.cfg.HTTP.MaxBodyBytes)))
	r.Use(chimiddleware.Timeout(a.cfg.HTTP.RequestTimeout))

	r.NotFound(middleware.NotFound)
	r.MethodNotAllowed(middleware.MethodNotAllowed)

	r.Get("/mock/sync", mockSyncHandler)
	r.Get("/mock/async", mockAsyncHandler)
	r.Get("/mock/items/{id}", mockItemHandler)

	r.Get("/health/live", a.live)
	r.Get("/health/ready", a.ready)
	r.Get("/version", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, version.Get())
	})
	r.Get("/openapi.yaml", a.contract.SpecHandler())
	if a.cfg.OpenAPI.DocsEnabled {
		r.Get("/docs", a.contract.DocsHandler(a.cfg.App.Name+" API", "/openapi.yaml"))
	}
	if jwks, ok := a.auth.JWKS(); ok {
		r.Get("/.well-known/jwks.json", jwks)
	}

	r.Route("/api/v1", func(r chi.Router) {
		var loginLimiter func(http.Handler) http.Handler
		// init:ratelimit:begin
		if a.cfg.RateLimit.Enabled {
			r.Use(middleware.RateLimit(a.cfg.RateLimit.Requests, a.cfg.RateLimit.Window))
			loginLimiter = middleware.RateLimit(a.cfg.RateLimit.LoginRequests, a.cfg.RateLimit.Window)
		}
		// init:ratelimit:end
		r.Use(a.contract.Middleware)

		a.auth.Routes(r, loginLimiter)
		a.users.Routes(r, a.authn)
		a.tasks.Routes(r, a.authn) // init:example
		// scaffold:routes
	})

	return r
}

// adminRoutes builds the internal server. It carries no authentication, so it
// must only be reachable from a trusted network.
func (a *App) adminRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", a.live)

	// init:metrics:begin
	if a.cfg.Metrics.Enabled {
		mux.Handle("GET /metrics", promhttp.HandlerFor(a.registry, promhttp.HandlerOpts{Registry: a.registry}))
	}
	// init:metrics:end

	if a.cfg.Admin.PprofEnabled {
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	}

	return mux
}

// live reports that the process is running.
func (a *App) live(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ready reports whether the service can take traffic. Repositories are
// in-memory, so readiness only depends on the process not shutting down.
func (a *App) ready(w http.ResponseWriter, r *http.Request) {
	if a.draining.Load() {
		httpx.WriteError(w, r, errs.New(errs.CodeUnavailable, "shutting down"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type mockItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type mockTask struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

type mockSyncResponse struct {
	Mock      string     `json:"mock"`
	Mode      string     `json:"mode"`
	Framework string     `json:"framework"`
	Items     []mockItem `json:"items"`
}

type mockItemResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Item      mockItem `json:"item"`
}

type mockAsyncResponse struct {
	Mock      string   `json:"mock"`
	Mode      string   `json:"mode"`
	Framework string   `json:"framework"`
	Task      mockTask `json:"task"`
}

func mockSyncHandler(w http.ResponseWriter, r *http.Request) {
	items := []mockItem{
		{ID: 1, Name: "mock-item-1"},
		{ID: 2, Name: "mock-item-2"},
		{ID: 3, Name: "mock-item-3"},
	}
	httpx.WriteJSON(w, http.StatusOK, mockSyncResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Items:     items,
	})
}

func mockAsyncHandler(w http.ResponseWriter, r *http.Request) {
	// goroutine + buffered channel: the task is computed asynchronously and
	// the channel is request-local, so concurrent requests never share state.
	done := make(chan mockTask, 1)
	go func() {
		done <- mockTask{ID: 1, Status: "done"}
	}()
	task := <-done

	httpx.WriteJSON(w, http.StatusOK, mockAsyncResponse{
		Mock:      "ok",
		Mode:      "async",
		Framework: "chi",
		Task:      task,
	})
}

func mockItemHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id != 1 {
		httpx.WriteError(w, r, errs.NotFound("mock item not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, mockItemResponse{
		Mock:      "ok",
		Mode:      "sync",
		Framework: "chi",
		Item:      mockItem{ID: 1, Name: "mock-item-1"},
	})
}
