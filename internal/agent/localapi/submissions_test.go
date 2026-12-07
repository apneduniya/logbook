package localapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/apneduniya/logbook/internal/agent/config"
	"github.com/apneduniya/logbook/internal/agent/devicekey"
	"github.com/apneduniya/logbook/internal/agent/localdb"
	"github.com/apneduniya/logbook/internal/agent/serverapi"
	"github.com/apneduniya/logbook/internal/agent/status"
	"github.com/apneduniya/logbook/internal/agent/websubmit"
)

// webOrigin is the origin paired with the fixtures' server URL,
// https://api.logbook.example.
const (
	apiURL    = "https://api.logbook.example"
	webOrigin = "https://logbook.example"
	previewID = "0123456789abcdef0123456789abcdef"
)

// fakeSubmitter records calls and answers with err, if set.
type fakeSubmitter struct {
	mu    sync.Mutex
	calls []string
	err   error
}

func (f *fakeSubmitter) Preview(_ context.Context, grant string, req websubmit.Request) (websubmit.Preview, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "preview "+grant+" "+req.Project)
	return websubmit.Preview{ID: previewID, Summary: "Submitting " + req.Project}, f.err
}

func (f *fakeSubmitter) Confirm(_ context.Context, grant, id string, req websubmit.Request) (websubmit.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "confirm "+grant+" "+id+" "+req.Project)
	return websubmit.Result{ID: "c0000000-0000-4000-8000-000000000003", Status: "verifying", ReviewURL: webOrigin + "/r/tok"}, f.err
}

func newWebFixture(t *testing.T, sub Submitter) *fixture {
	t.Helper()
	f := newFixture(t, apiURL)
	f.srv.opt.Submitter = sub
	f.h = f.srv.Handler(testPort)
	return f
}

func header(k, v string) func(*http.Request) { return func(r *http.Request) { r.Header.Set(k, v) } }

var submission = map[string]string{"project": "app", "from": "2026-11-20", "to": "2026-11-20", "program": ""}

// TestWebGuard pins who may call what: the paired web origin reaches only
// the status (version and capabilities) and the two submission routes,
// with CORS; the submission routes take nothing else; everything else
// keeps refusing other origins, other hosts and remote peers.
func TestWebGuard(t *testing.T) {
	grant := header(GrantHeader, "g")
	tests := []struct {
		name         string
		method, path string
		body         any
		mutate       []func(*http.Request)
		want         int
		cors         bool // the answer allows the web origin
		called       bool // the submitter ran
	}{
		{"status from the web", "GET", statusPath, nil, []func(*http.Request){header("Origin", webOrigin), header("Sec-Fetch-Site", "cross-site")}, 200, true, false},
		{"status from another site", "GET", statusPath, nil, []func(*http.Request){header("Origin", "https://evil.example")}, 403, false, false},
		{"status from a sandboxed page", "GET", statusPath, nil, []func(*http.Request){header("Origin", "null")}, 403, false, false},
		{"status from the API origin", "GET", statusPath, nil, []func(*http.Request){header("Origin", apiURL)}, 403, false, false},
		{"preview from the web", "POST", previewPath, submission, []func(*http.Request){header("Origin", webOrigin), grant}, 200, true, true},
		{"confirm from the web", "POST", confirmPath, map[string]string{"project": "app", "from": "2026-11-20", "to": "2026-11-20", "program": "", "preview_id": previewID},
			[]func(*http.Request){header("Origin", webOrigin), grant}, 200, true, true},
		{"preview without a grant", "POST", previewPath, submission, []func(*http.Request){header("Origin", webOrigin)}, 401, true, false},
		{"preview without an origin", "POST", previewPath, submission, []func(*http.Request){grant}, 403, false, false},
		{"preview from the status page's origin", "POST", previewPath, submission, []func(*http.Request){header("Origin", "http://127.0.0.1:47231"), grant}, 403, false, false},
		{"preview from another site", "POST", previewPath, submission, []func(*http.Request){header("Origin", "https://evil.example"), grant}, 403, false, false},
		{"preview through a rebound host", "POST", previewPath, submission, []func(*http.Request){header("Origin", webOrigin), grant, func(r *http.Request) { r.Host = "logbook.example:47231" }}, 403, false, false},
		{"preview from another computer", "POST", previewPath, submission, []func(*http.Request){header("Origin", webOrigin), grant, func(r *http.Request) { r.RemoteAddr = "192.168.1.20:5000" }}, 403, false, false},
		{"events from the web", "POST", "/local/v1/events", "[]", []func(*http.Request){header("Origin", webOrigin), header(TokenHeader, testToken)}, 403, false, false},
		{"status page from the web", "GET", "/", nil, []func(*http.Request){header("Origin", webOrigin)}, 403, false, false},
		{"heartbeats from the web", "POST", "/api/v1/users/current/heartbeats.bulk", "[]", []func(*http.Request){header("Origin", webOrigin), basicKey(testKey)}, 403, false, false},
		{"preview with GET", "GET", previewPath, nil, []func(*http.Request){header("Origin", webOrigin), grant}, 405, true, false},
		// Preflights.
		{"preflight from the web", "OPTIONS", previewPath, nil, []func(*http.Request){header("Origin", webOrigin), header("Access-Control-Request-Method", "POST"),
			header("Access-Control-Request-Headers", "content-type, x-logbook-grant"), header("Access-Control-Request-Private-Network", "true")}, 204, true, false},
		{"status preflight from the web", "OPTIONS", statusPath, nil, []func(*http.Request){header("Origin", webOrigin), header("Access-Control-Request-Method", "GET")}, 204, true, false},
		{"preflight for another method", "OPTIONS", previewPath, nil, []func(*http.Request){header("Origin", webOrigin), header("Access-Control-Request-Method", "PUT")}, 403, true, false},
		{"preflight for another header", "OPTIONS", confirmPath, nil, []func(*http.Request){header("Origin", webOrigin), header("Access-Control-Request-Method", "POST"),
			header("Access-Control-Request-Headers", "x-logbook-grant, authorization")}, 403, true, false},
		{"preflight from another site", "OPTIONS", previewPath, nil, []func(*http.Request){header("Origin", "https://evil.example"), header("Access-Control-Request-Method", "POST")}, 403, false, false},
		{"preflight for the events route", "OPTIONS", "/local/v1/events", nil, []func(*http.Request){header("Origin", webOrigin), header("Access-Control-Request-Method", "POST")}, 403, false, false},
	}
	sub := &fakeSubmitter{}
	f := newWebFixture(t, sub)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub.calls = nil
			rec := f.do(t, tt.method, tt.path, tt.body, tt.mutate...)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
			if cors := rec.Header().Get("Access-Control-Allow-Origin") == webOrigin; cors != tt.cors {
				t.Fatalf("CORS = %v, want %v", cors, tt.cors)
			}
			if called := len(sub.calls) > 0; called != tt.called {
				t.Fatalf("submitter called = %v, want %v", called, tt.called)
			}
		})
	}
}

// A preflight answers with what the page may send.
func TestWebPreflightHeaders(t *testing.T) {
	f := newWebFixture(t, &fakeSubmitter{})
	rec := f.do(t, http.MethodOptions, confirmPath, nil, header("Origin", webOrigin), header("Access-Control-Request-Method", "POST"),
		header("Access-Control-Request-Headers", "Content-Type,X-Logbook-Grant"), header("Access-Control-Request-Private-Network", "true"))
	h := rec.Header()
	if h.Get("Access-Control-Allow-Methods") != "POST" || h.Get("Access-Control-Allow-Headers") != "Content-Type, X-Logbook-Grant" ||
		h.Get("Access-Control-Allow-Private-Network") != "true" || h.Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("preflight headers = %v", h)
	}
}

// The web origin reads only the version and capabilities; the CLI and the
// status page read the whole snapshot.
func TestWebStatusIsMinimal(t *testing.T) {
	f := newWebFixture(t, &fakeSubmitter{})
	f.srv.opt.Status = func(context.Context) (status.Snapshot, error) {
		return status.Snapshot{Version: "v0.3.0", Capabilities: []string{CapabilityBrowserSubmit}, ServerURL: apiURL, SignedIn: true}, nil
	}
	f.h = f.srv.Handler(testPort)
	rec := f.do(t, http.MethodGet, statusPath, nil, header("Origin", webOrigin))
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["version"] != "v0.3.0" || fmt.Sprint(got["capabilities"]) != "[browser_submit]" {
		t.Fatalf("web status = %s", rec.Body)
	}
	rec = f.do(t, http.MethodGet, statusPath, nil)
	if !strings.Contains(rec.Body.String(), `"server_url":"`+apiURL) || !strings.Contains(rec.Body.String(), `"capabilities":["browser_submit"]`) {
		t.Fatalf("local status = %s", rec.Body)
	}
}

// Without a server URL there is no paired web origin, so the web gets
// nothing.
func TestNoWebOriginWhenSignedOut(t *testing.T) {
	sub := &fakeSubmitter{}
	f := newWebFixture(t, sub)
	f.cfg.ServerURL = ""
	if rec := f.do(t, http.MethodPost, previewPath, submission, header("Origin", webOrigin), header(GrantHeader, "g")); rec.Code != http.StatusForbidden || len(sub.calls) != 0 {
		t.Fatalf("status = %d, %d calls", rec.Code, len(sub.calls))
	}
}

func TestSubmissionRequests(t *testing.T) {
	web := []func(*http.Request){header("Origin", webOrigin), header(GrantHeader, "g")}
	tests := []struct {
		name string
		path string
		body any
		err  error
		want int
		text string
	}{
		{"not JSON", previewPath, "project=app", nil, 400, "as JSON"},
		{"unknown field", previewPath, map[string]string{"project": "app", "from": "2026-11-20", "to": "2026-11-20", "yes": "true"}, nil, 400, "as JSON"},
		{"two objects", previewPath, `{"project":"app","from":"2026-11-20","to":"2026-11-20"}{}`, nil, 400, "one JSON object"},
		{"no project", previewPath, map[string]string{"project": " ", "from": "2026-11-20", "to": "2026-11-20"}, nil, 400, "project and both days"},
		{"too large", previewPath, `{"project":"` + strings.Repeat("a", 20<<10) + `"}`, nil, 400, "as JSON"},
		{"confirm without its preview", confirmPath, submission, nil, 400, "preview the submission first"},
		{"grant refused", previewPath, submission, fmt.Errorf("%w: the submission grant is for a different Logbook account", serverapi.ErrGrantRefused), 403, "different Logbook account"},
		{"key rejected", previewPath, submission, serverapi.ErrKeyRejected, 403, "logbook login"},
		{"busy", previewPath, submission, websubmit.ErrBusy, 409, "already preparing"},
		{"not registered", previewPath, submission, devicekey.ErrNotRegistered, 409, "isn't registered"},
		{"range refused", previewPath, submission, errors.New("not every device has sealed the range yet"), 422, "sealed"},
	}
	sub := &fakeSubmitter{}
	f := newWebFixture(t, sub)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub.err = tt.err
			rec := f.do(t, http.MethodPost, tt.path, tt.body, web...)
			if rec.Code != tt.want || !strings.Contains(rec.Body.String(), tt.text) {
				t.Fatalf("status = %d %s, want %d with %q", rec.Code, rec.Body, tt.want, tt.text)
			}
		})
	}
	sub.err = nil
	rec := f.do(t, http.MethodPost, confirmPath, map[string]string{"project": "app", "from": "2026-11-20", "to": "2026-11-20", "program": "", "preview_id": previewID}, web...)
	var res websubmit.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.ID == "" || res.ReviewURL != webOrigin+"/r/tok" {
		t.Fatalf("confirm = %d %s", rec.Code, rec.Body)
	}
}

// grantServer stands in for the Logbook server: it holds grants issued to
// two users and redeems each once, for its own user and action, as
// internal/server/submitgrant does; it answers the plan and records
// uploads. The agent's key is alice's.
type grantServer struct {
	mu      sync.Mutex
	grants  map[string]issued
	uploads int
}

type issued struct {
	user, action string
	expired      bool
}

func (g *grantServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	user := map[string]string{"Bearer alice-key": "alice"}[r.Header.Get("Authorization")]
	switch r.URL.Path {
	case "/api/v1/submission-grants/redeem":
		var in serverapi.GrantRedemption
		_ = json.NewDecoder(r.Body).Decode(&in) // a bad body matches no grant
		gr, ok := g.grants[in.Grant]
		switch {
		case ok && gr.user != user:
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":"the submission grant is for a different Logbook account than this agent's API key"}`)
		case !ok || gr.action != in.Action || gr.expired:
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":"the submission grant is invalid, expired or already used; start again from the Logbook page"}`)
		default:
			delete(g.grants, in.Grant)
			w.WriteHeader(http.StatusNoContent)
		}
	case "/api/v1/me/submissions/plan":
		_, _ = io.WriteString(w, `{"project":"app","from":"2026-11-20","to":"2026-11-20",
			"devices":[{"id":"a0000000-0000-4000-8000-000000000001","name":"laptop","sealed_through":"2026-11-24","this_device":true}],
			"minutes":[{"device_id":"a0000000-0000-4000-8000-000000000001","minute":"2026-11-20T10:00:00Z","project":"app",
			  "label":"you","credited":60,"cuts":[],"flags":[],"rules_version":"v1","computed_at":null,"snapshot":null}]}`)
	case "/api/v1/submissions":
		g.uploads++
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"id":"c0000000-0000-4000-8000-000000000003","status":"verifying","review_url":"`+webOrigin+`/r/tok"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// TestBrowserSubmissionEndToEnd drives the loopback routes with the real
// websubmit service against a stand-in server: only a fresh grant of the
// agent's own user, for the step being run, gets anything done.
func TestBrowserSubmissionEndToEnd(t *testing.T) {
	gs := &grantServer{grants: map[string]issued{
		"p1": {user: "alice", action: "preview"}, "c1": {user: "alice", action: "confirm"},
		"bob": {user: "bob", action: "confirm"}, "old": {user: "alice", action: "confirm", expired: true},
	}}
	api := httptest.NewServer(gs)
	t.Cleanup(api.Close)
	f := newFixture(t, api.URL)
	f.cfg.APIKey = "alice-key"
	if err := f.db.SetMany(context.Background(), localdb.KV{Key: devicekey.KeyID, Value: "a0000000-0000-4000-8000-000000000001"},
		localdb.KV{Key: devicekey.KeyServer, Value: api.URL}); err != nil {
		t.Fatal(err)
	}
	f.srv.opt.Submitter = websubmit.New(websubmit.Options{
		Settings: func() config.Config { return f.cfg }, Server: serverapi.New(api.Client(), "ua"), Log: f.db,
		Now: func() time.Time { return time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC) },
	})
	f.h = f.srv.Handler(testPort)
	origin := config.WebOrigin(api.URL)
	step := func(path, grant string, body any) *httptest.ResponseRecorder {
		t.Helper()
		return f.do(t, http.MethodPost, path, body, header("Origin", origin), header(GrantHeader, grant))
	}

	// A confirm grant can't preview, and a preview needs a grant at all.
	if rec := step(previewPath, "c1x", submission); rec.Code != http.StatusForbidden {
		t.Fatalf("unknown grant = %d %s", rec.Code, rec.Body)
	}
	rec := step(previewPath, "p1", submission)
	var p websubmit.Preview
	if err := json.Unmarshal(rec.Body.Bytes(), &p); rec.Code != http.StatusOK || err != nil || !strings.Contains(p.Summary, "Submitting app") {
		t.Fatalf("preview = %d %s", rec.Code, rec.Body)
	}
	confirm := map[string]string{"project": "app", "from": "2026-11-20", "to": "2026-11-20", "program": "", "preview_id": p.ID}
	for _, tc := range []struct{ name, grant, text string }{
		{"the preview grant again", "p1", "already used"},
		{"another user's grant", "bob", "different Logbook account"},
		{"an expired grant", "old", "expired"},
	} {
		if rec := step(confirmPath, tc.grant, confirm); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), tc.text) {
			t.Fatalf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}
	if gs.uploads != 0 {
		t.Fatal("uploaded without a valid confirm grant")
	}
	rec = step(confirmPath, "c1", confirm)
	if rec.Code != http.StatusOK || gs.uploads != 1 || !strings.Contains(rec.Body.String(), `"review_url":"`+webOrigin+`/r/tok"`) {
		t.Fatalf("confirm = %d %s, %d uploads", rec.Code, rec.Body, gs.uploads)
	}
	// The confirm grant was spent, and so was the preview.
	if rec := step(confirmPath, "c1", confirm); rec.Code != http.StatusForbidden {
		t.Fatalf("reused confirm grant = %d %s", rec.Code, rec.Body)
	}
	gs.grants["c2"] = issued{user: "alice", action: "confirm"}
	if rec := step(confirmPath, "c2", confirm); rec.Code != http.StatusConflict || gs.uploads != 1 {
		t.Fatalf("second confirm of one preview = %d %s, %d uploads", rec.Code, rec.Body, gs.uploads)
	}
}
