package localapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/apneduniya/logbook/internal/agent/config"
	"github.com/apneduniya/logbook/internal/agent/localdb"
	"github.com/apneduniya/logbook/internal/agent/status"
	"github.com/apneduniya/logbook/internal/agent/statuspage"
	"github.com/apneduniya/logbook/pkg/wire"
)

// Limits on request bodies.
const (
	maxBodyBytes    = 1 << 20
	maxLocalEvents  = 500
	shutdownTimeout = 5 * time.Second
)

// TokenHeader carries the local token on POST /local/v1/events.
const TokenHeader = "X-Logbook-Token" //nolint:gosec // a header name, not a credential

// Store is the storage the server writes to. *localdb.DB satisfies it.
type Store interface {
	Enqueue(ctx context.Context, hbs []wire.Heartbeat, mirror bool) error
	InsertEvents(ctx context.Context, evs []wire.LocalEvent, marks ...localdb.KV) error
	HeartbeatTimes(ctx context.Context, since time.Time) ([]time.Time, error)
}

// Options configures a Server.
type Options struct {
	// Settings returns the current config; it is read on every request so
	// a new login applies without a restart.
	Settings func() config.Config
	Store    Store
	// Status builds the snapshot for GET / and GET /local/v1/status.
	Status func(ctx context.Context) (status.Snapshot, error)
	Page   *statuspage.Renderer
	// Client is used for the status-bar proxy; it must have a timeout.
	Client    *http.Client
	UserAgent string
	// OnEnqueue is called after heartbeats are queued (to wake uploaders).
	OnEnqueue func()
	// MirrorEnabled decides whether heartbeats also go to the mirror queue.
	MirrorEnabled func(config.Config) bool
	// Submitter, if set, serves the submissions the Logbook web app starts
	// (POST /local/v1/submissions/preview and /confirm). Only the paired
	// web origin, config.WebOrigin(Settings().ServerURL), may call them,
	// and each call must carry a grant the Submitter redeems.
	Submitter Submitter
	Logger    *slog.Logger
	Now       func() time.Time
	// StatusBarTimeout and StatusBarTTL tune the proxy (defaults 3 s and 30 s).
	StatusBarTimeout, StatusBarTTL time.Duration
	// OTLP, if set, serves POST /v1/metrics and POST /v1/logs (Claude Code's
	// OpenTelemetry exporter; see package otlp). It authenticates requests
	// itself; the loopback, Host and cross-site checks apply as everywhere.
	OTLP http.Handler
}

// Server is the loopback HTTP server.
type Server struct {
	opt Options
	sb  *statusBar
}

// New returns a Server.
func New(o Options) *Server {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	if o.OnEnqueue == nil {
		o.OnEnqueue = func() {}
	}
	if o.MirrorEnabled == nil {
		o.MirrorEnabled = func(config.Config) bool { return false }
	}
	if o.StatusBarTimeout <= 0 {
		o.StatusBarTimeout = 3 * time.Second
	}
	if o.StatusBarTTL <= 0 {
		o.StatusBarTTL = 30 * time.Second
	}
	return &Server{opt: o, sb: newStatusBar(o)}
}

// Handler returns the routes, guarded for a server listening on port.
func (s *Server) Handler(port int) http.Handler {
	mux := http.NewServeMux()
	for _, p := range []struct {
		prefix       string
		singleStatus int
	}{
		// WakaTime answers a single heartbeat with 201, Hackatime with 202.
		{"/api/v1", http.StatusCreated},
		{"/api/hackatime/v1", http.StatusAccepted},
	} {
		mux.HandleFunc("POST "+p.prefix+"/users/current/heartbeats", s.single(p.singleStatus))
		mux.HandleFunc("POST "+p.prefix+"/users/current/heartbeats.bulk", s.bulk)
		mux.HandleFunc("GET "+p.prefix+"/users/current/statusbar/today", s.statusBar)
	}
	mux.HandleFunc("POST /local/v1/events", s.events)
	mux.HandleFunc("GET "+statusPath, s.statusJSON)
	mux.HandleFunc("GET /{$}", s.statusPage)
	if s.opt.Submitter != nil {
		mux.HandleFunc("POST "+previewPath, s.submitPreview)
		mux.HandleFunc("POST "+confirmPath, s.submitConfirm)
	}
	if s.opt.OTLP != nil {
		mux.Handle("POST /v1/metrics", s.opt.OTLP)
		mux.Handle("POST /v1/logs", s.opt.OTLP)
	}
	return guard(port, s.opt.Settings, mux)
}

// Serve serves on ln until ctx is done, then shuts down gracefully.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return fmt.Errorf("local API needs a TCP listener, got %T", ln.Addr())
	}
	writeTimeout := 30 * time.Second
	if s.opt.Submitter != nil {
		// A confirm answers after its upload (up to 20 minutes).
		writeTimeout = 25 * time.Minute
	}
	srv := &http.Server{
		Handler:           s.Handler(addr.Port),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          slog.NewLogLogger(s.opt.Logger.Handler(), slog.LevelWarn),
		BaseContext:       func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return fmt.Errorf("local API: %w", err)
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return fmt.Errorf("shutting down local API: %w", err)
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("local API: %w", err)
	}
	return nil
}

// guard rejects requests that aren't from this machine or that a browser
// sent on behalf of another site. The paired Logbook web origin is the one
// exception (ADR 0009, "Browser submissions"): it may read the agent's
// version and capabilities and call the two submission routes, with CORS;
// the routes themselves require a grant. Those routes take no request
// without that origin.
func guard(port int, settings func() config.Config, next http.Handler) http.Handler {
	p := strconv.Itoa(port)
	hosts := []string{"127.0.0.1:" + p, "localhost:" + p}
	origins := []string{"http://127.0.0.1:" + p, "http://localhost:" + p}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			writeError(w, http.StatusForbidden, "loopback only")
			return
		}
		if !matchesAny(r.Host, hosts) {
			writeError(w, http.StatusForbidden, "bad host")
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" && !matchesAny(origin, origins) {
			web := config.WebOrigin(settings().ServerURL)
			if web == "" || !strings.EqualFold(origin, web) {
				writeError(w, http.StatusForbidden, "cross-origin requests are not allowed")
				return
			}
			serveWeb(w, r, origin, next)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
			writeError(w, http.StatusForbidden, "cross-site requests are not allowed")
			return
		}
		if r.URL.Path == previewPath || r.URL.Path == confirmPath {
			writeError(w, http.StatusForbidden, "submissions are started from the Logbook website; on the command line, use `logbook submit`")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// webRoutes are the routes the paired web origin may call, with their
// method.
var webRoutes = map[string]string{
	statusPath:  http.MethodGet,
	previewPath: http.MethodPost,
	confirmPath: http.MethodPost,
}

// webHeaders are the request headers the web origin may send.
var webHeaders = []string{"content-type", strings.ToLower(GrantHeader)}

// serveWeb serves a request from the paired web origin: CORS preflights
// for its routes, and the routes themselves with CORS headers. Every other
// route is refused.
func serveWeb(w http.ResponseWriter, r *http.Request, origin string, next http.Handler) {
	method, ok := webRoutes[r.URL.Path]
	if !ok {
		writeError(w, http.StatusForbidden, "cross-origin requests are not allowed")
		return
	}
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", origin)
	h.Set("Vary", "Origin")
	if r.Method == http.MethodOptions {
		if r.Header.Get("Access-Control-Request-Method") != method || !headersAllowed(r) {
			writeError(w, http.StatusForbidden, "preflight not allowed")
			return
		}
		h.Set("Access-Control-Allow-Methods", method)
		h.Set("Access-Control-Allow-Headers", "Content-Type, "+GrantHeader)
		// Chrome's Private Network Access preflight asks for this.
		if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
			h.Set("Access-Control-Allow-Private-Network", "true")
		}
		h.Set("Access-Control-Max-Age", "600")
		h.Add("Vary", "Access-Control-Request-Method, Access-Control-Request-Headers, Access-Control-Request-Private-Network")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), webKey{}, true)))
}

// webKey marks a request from the paired web origin.
type webKey struct{}

func fromWeb(r *http.Request) bool {
	v, _ := r.Context().Value(webKey{}).(bool)
	return v
}

// headersAllowed reports whether a preflight asks only for webHeaders.
// Names are case-insensitive and comma-separated, and may be split across
// several header lines.
func headersAllowed(r *http.Request) bool {
	for _, line := range r.Header.Values("Access-Control-Request-Headers") {
		for name := range strings.SplitSeq(line, ",") {
			name = strings.ToLower(strings.TrimSpace(name))
			if name != "" && !slices.Contains(webHeaders, name) {
				return false
			}
		}
	}
	return true
}

func matchesAny(v string, allowed []string) bool {
	for _, a := range allowed {
		if strings.EqualFold(v, a) {
			return true
		}
	}
	return false
}

// equalSecret compares secrets in constant time. An empty expected value
// never matches.
func equalSecret(got, want string) bool {
	if want == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client hung up; nothing to do
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// webStatus is what the web origin may read of the status: enough to
// decide whether to offer submitting from the page.
type webStatus struct {
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
}

func (s *Server) statusJSON(w http.ResponseWriter, r *http.Request) {
	snap, err := s.opt.Status(r.Context())
	if err != nil {
		s.opt.Logger.ErrorContext(r.Context(), "building status", "err", err)
		writeError(w, http.StatusInternalServerError, "could not read status")
		return
	}
	if fromWeb(r) {
		writeJSON(w, http.StatusOK, webStatus{Version: snap.Version, Capabilities: snap.Capabilities})
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) statusPage(w http.ResponseWriter, r *http.Request) {
	snap, err := s.opt.Status(r.Context())
	if err != nil {
		s.opt.Logger.ErrorContext(r.Context(), "building status", "err", err)
		http.Error(w, "could not read status", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	w.Header().Set("X-Frame-Options", "DENY")
	if err := s.opt.Page.Render(w, snap); err != nil {
		s.opt.Logger.ErrorContext(r.Context(), "rendering status page", "err", err)
	}
}
