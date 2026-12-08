package submitgrant_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi/httpapitest"
	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/seedtest"
	"github.com/apneduniya/logbook/internal/server/store/storetest"
	"github.com/apneduniya/logbook/internal/server/submitgrant"
)

var start = time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

type env struct {
	t     *testing.T
	st    *store.Store
	svc   *submitgrant.Service
	mux   *http.ServeMux
	clock time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, st: storetest.New(t), clock: start}
	e.svc = submitgrant.NewService(e.st, func() time.Time { return e.clock })
	e.mux = http.NewServeMux()
	// The stub authenticates the session and the API-key route from a header.
	submitgrant.NewHandler(e.svc, httpapitest.StubSession, httpapitest.StubSession).Register(e.mux)
	return e
}

func (e *env) do(method, target string, user uuid.UUID, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, httpapitest.Request(e.t, method, target, user, body))
	return rec
}

// scope is a request body for the issue route; edits change its fields.
func scope(edits ...func(map[string]string)) map[string]string {
	m := map[string]string{"action": "preview", "project": "app", "from": "2026-11-01", "to": "2026-11-30", "program": "terra"}
	for _, e := range edits {
		e(m)
	}
	return m
}

func body(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// issue gets a grant for user and returns its token.
func (e *env) issue(user uuid.UUID, s map[string]string) string {
	e.t.Helper()
	rec := e.do(http.MethodPost, "/api/v1/me/submission-grants", user, body(e.t, s))
	if rec.Code != http.StatusCreated {
		e.t.Fatalf("issue = %d %s", rec.Code, rec.Body)
	}
	var g struct {
		Grant     string    `json:"grant"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
		e.t.Fatal(err)
	}
	if len(g.Grant) != 43 || !g.ExpiresAt.Equal(e.clock.Add(submitgrant.TTL)) {
		e.t.Fatalf("grant = %+v", g)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		e.t.Fatal("a grant response may be cached")
	}
	return g.Grant
}

// redeem redeems token as user for the request s.
func (e *env) redeem(user uuid.UUID, token string, s map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()
	b := map[string]string{"grant": token}
	for k, v := range s {
		b[k] = v
	}
	return e.do(http.MethodPost, "/api/v1/submission-grants/redeem", user, body(e.t, b))
}

// A grant is redeemed once, by the user it was issued to, for exactly the
// action and request it was issued for.
func TestRedeemOnce(t *testing.T) {
	e := newEnv(t)
	alice := seedtest.User(t, e.st, "alice", "UTC", true)
	token := e.issue(alice, scope())
	if rec := e.redeem(alice, token, scope()); rec.Code != http.StatusNoContent {
		t.Fatalf("redeem = %d %s", rec.Code, rec.Body)
	}
	rec := e.redeem(alice, token, scope())
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "already used") {
		t.Fatalf("second redeem = %d %s, want 403", rec.Code, rec.Body)
	}
}

func TestRedeemRefused(t *testing.T) {
	tests := []struct {
		name string
		// bob redeems alice's grant; edit changes the request redeemed;
		// after moves the clock first; token changes the token sent.
		bob   bool
		edit  func(map[string]string)
		after time.Duration
		token func(string) string
		want  string
	}{
		{name: "another user's grant", bob: true, want: "different Logbook account"},
		{name: "a preview grant used to confirm", edit: func(m map[string]string) { m["action"] = "confirm" }, want: "invalid, expired"},
		{name: "another project", edit: func(m map[string]string) { m["project"] = "lib" }, want: "invalid, expired"},
		{name: "another first day", edit: func(m map[string]string) { m["from"] = "2026-11-02" }, want: "invalid, expired"},
		{name: "another last day", edit: func(m map[string]string) { m["to"] = "2026-11-29" }, want: "invalid, expired"},
		{name: "another program", edit: func(m map[string]string) { m["program"] = "" }, want: "invalid, expired"},
		{name: "expired", after: submitgrant.TTL, want: "invalid, expired"},
		{name: "unknown", token: func(string) string { return strings.Repeat("A", 43) }, want: "invalid, expired"},
		{name: "malformed", token: func(t string) string { return t + "=" }, want: "invalid, expired"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			alice := seedtest.User(t, e.st, "alice", "UTC", true)
			bob := seedtest.User(t, e.st, "bob", "UTC", true)
			token := e.issue(alice, scope())
			e.clock = e.clock.Add(tt.after)
			if tt.token != nil {
				token = tt.token(token)
			}
			as := alice
			if tt.bob {
				as = bob
			}
			s := scope()
			if tt.edit != nil {
				tt.edit(s)
			}
			rec := e.redeem(as, token, s)
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), tt.want) {
				t.Fatalf("redeem = %d %s, want 403 with %q", rec.Code, rec.Body, tt.want)
			}
		})
	}
}

// A refused attempt doesn't spend the grant: its owner can still redeem it.
func TestRefusedAttemptKeepsGrant(t *testing.T) {
	e := newEnv(t)
	alice := seedtest.User(t, e.st, "alice", "UTC", true)
	bob := seedtest.User(t, e.st, "bob", "UTC", true)
	token := e.issue(alice, scope())
	if rec := e.redeem(bob, token, scope()); rec.Code != http.StatusForbidden {
		t.Fatalf("bob = %d", rec.Code)
	}
	if rec := e.redeem(alice, token, scope()); rec.Code != http.StatusNoContent {
		t.Fatalf("alice after bob = %d %s", rec.Code, rec.Body)
	}
}

// Only the token's SHA-256 is stored, and the project is stored as the
// agent normalises it.
func TestTokenStoredAsHash(t *testing.T) {
	e := newEnv(t)
	alice := seedtest.User(t, e.st, "alice", "UTC", true)
	token := e.issue(alice, scope(func(m map[string]string) { m["project"] = "  app\t" }))
	h := sha256.Sum256([]byte(token))
	owner, err := e.st.SubmitGrantOwner(context.Background(), h[:])
	if err != nil || owner != alice {
		t.Fatalf("owner by hash = %v, %v", owner, err)
	}
	var stored int
	if err := e.st.Pool.QueryRow(context.Background(),
		"SELECT count(*) FROM submission_grants WHERE position($1::bytea IN token_hash) > 0", []byte(token)).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("token stored in clear: %d, %v", stored, err)
	}
	if rec := e.redeem(alice, token, scope()); rec.Code != http.StatusNoContent {
		t.Fatalf("redeem with the normalised project = %d %s", rec.Code, rec.Body)
	}
}

func TestIssueChecksRequest(t *testing.T) {
	e := newEnv(t)
	alice := seedtest.User(t, e.st, "alice", "UTC", true)
	if rec := e.do(http.MethodPost, "/api/v1/me/submission-grants", uuid.Nil, body(t, scope())); rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out = %d", rec.Code)
	}
	tests := []struct {
		name string
		edit func(map[string]string)
		want string
	}{
		{"unknown action", func(m map[string]string) { m["action"] = "upload" }, "action must be"},
		{"no project", func(m map[string]string) { m["project"] = " " }, "project must be"},
		{"bad day", func(m map[string]string) { m["from"] = "2026-11-31" }, "is not a day"},
		{"reversed", func(m map[string]string) { m["from"], m["to"] = "2026-11-30", "2026-11-01" }, "to is before from"},
		{"too long", func(m map[string]string) { m["from"] = "2026-01-01" }, "at most 92"},
		{"long program", func(m map[string]string) { m["program"] = strings.Repeat("p", 65) }, "program must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := e.do(http.MethodPost, "/api/v1/me/submission-grants", alice, body(t, scope(tt.edit)))
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tt.want) {
				t.Fatalf("issue = %d %s, want 400 with %q", rec.Code, rec.Body, tt.want)
			}
		})
	}
	// The same checks apply to a redeem: a bad request can't match a grant.
	token := e.issue(alice, scope())
	if rec := e.redeem(alice, token, scope(func(m map[string]string) { m["action"] = "" })); rec.Code != http.StatusBadRequest {
		t.Fatalf("redeem without an action = %d", rec.Code)
	}
}

func TestCleanupDeletesExpired(t *testing.T) {
	e := newEnv(t)
	alice := seedtest.User(t, e.st, "alice", "UTC", true)
	e.issue(alice, scope())
	e.clock = e.clock.Add(time.Minute)
	fresh := e.issue(alice, scope())
	e.clock = start.Add(submitgrant.TTL)
	n, err := e.svc.Cleanup(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("Cleanup = %d, %v; want 1", n, err)
	}
	if rec := e.redeem(alice, fresh, scope()); rec.Code != http.StatusNoContent {
		t.Fatalf("the unexpired grant = %d %s", rec.Code, rec.Body)
	}
}

func TestParseScope(t *testing.T) {
	sc, err := submitgrant.ParseScope("confirm", " app ", "2026-11-01", "2026-11-01", "")
	if err != nil || sc != (submitgrant.Scope{Action: "confirm", Project: "app", From: "2026-11-01", To: "2026-11-01"}) {
		t.Fatalf("ParseScope = %+v, %v", sc, err)
	}
	for _, bad := range [][5]string{
		{"", "app", "2026-11-01", "2026-11-01", ""},
		{"preview", "<<LAST_PROJECT>>", "2026-11-01", "2026-11-01", ""},
		{"preview", strings.Repeat("x", 257), "2026-11-01", "2026-11-01", ""},
		{"preview", "app", "2026-11-1", "2026-11-01", ""},
		{"preview", "app", "2026-11-01", "2026-11-01", "te\nrra"},
	} {
		if _, err := submitgrant.ParseScope(bad[0], bad[1], bad[2], bad[3], bad[4]); !errors.Is(err, submitgrant.ErrInvalid) {
			t.Errorf("ParseScope(%q) = %v, want ErrInvalid", bad, err)
		}
	}
}
