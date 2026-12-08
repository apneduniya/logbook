package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/apneduniya/logbook/internal/server/auth"
)

// While the HCA app doesn't allow slack_id, the server runs with
// LOGBOOK_HCA_SLACK_ID=false and leaves the scope out of the request:
// auth.hackclub.com would stop on its own error page rather than send the
// browser back, so the invalid_scope retry below would never run.
func TestSignInWithoutAskingForSlackID(t *testing.T) {
	e := newEnv(t, func(o *auth.Options) { o.HCA.NoSlackID = true })
	if got := e.startLogin("").location.Query().Get("scope"); got != "email name" {
		t.Fatalf("scope = %q, want email name", got)
	}
	e.login(fakeIdentity{ID: "ident!noslack", FirstName: "Nora"})
	if got := e.slackIDOf("ident!noslack"); got != "" {
		t.Fatalf("Slack ID = %q, want none", got)
	}
}

// slackIDOf returns the Slack ID stored for an HCA identity.
func (e *env) slackIDOf(hcaID string) string {
	e.t.Helper()
	var id string
	if err := e.st.Pool.QueryRow(context.Background(), `SELECT slack_id FROM users WHERE hca_id = $1`, hcaID).Scan(&id); err != nil {
		e.t.Fatalf("reading %s's Slack ID: %v", hcaID, err)
	}
	return id
}

// HCA's Slack ID is stored in upper case, and only when it is a Slack member
// ID.
func TestSignInStoresSlackID(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct{ id, reported, want string }{
		{"ident!a", "U0123ABCDE", "U0123ABCDE"},
		{"ident!b", " u0456defgh ", "U0456DEFGH"},
		{"ident!c", "", ""},
		{"ident!d", "not a slack id", ""},
	} {
		e.login(fakeIdentity{ID: tc.id, FirstName: "Pat", SlackID: tc.reported})
		if got := e.slackIDOf(tc.id); got != tc.want {
			t.Errorf("%q stored as %q, want %q", tc.reported, got, tc.want)
		}
	}
}

// Two accounts reporting the same Slack ID both sign in: the first keeps
// it, the other signs in without it, never a 500 (oauth-9).
func TestSlackIDHeldByAnotherAccount(t *testing.T) {
	e := newEnv(t)
	e.login(fakeIdentity{ID: "ident!a", FirstName: "Ada", SlackID: "U0SHARED001"})
	existing := e.login(fakeIdentity{ID: "ident!c", FirstName: "Cy"})

	// A new account, in either case.
	e.login(fakeIdentity{ID: "ident!b", FirstName: "Bo", SlackID: "u0shared001"})
	// An existing account whose identity now reports it.
	again := e.login(fakeIdentity{ID: "ident!c", FirstName: "Cy", SlackID: "U0SHARED001"})
	if again.userID != existing.userID {
		t.Fatalf("existing account signed in as %s, want %s", again.userID, existing.userID)
	}
	for id, want := range map[string]string{"ident!a": "U0SHARED001", "ident!b": "", "ident!c": ""} {
		if got := e.slackIDOf(id); got != want {
			t.Errorf("%s's Slack ID = %q, want %q", id, got, want)
		}
	}
	// The holder keeps signing in with it.
	e.login(fakeIdentity{ID: "ident!a", FirstName: "Ada", SlackID: "U0SHARED001"})
}

// lastCookie is the last cookie named name the response sets: the one a
// browser keeps.
func lastCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	var out *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			out = c
		}
	}
	return out
}

// When the HCA app doesn't allow the slack_id scope, HCA refuses the
// sign-in with invalid_scope. Logbook then asks again without it, once, so
// people can still sign in before the deploy step is done (oauth-8).
func TestSignInFallsBackWithoutSlackID(t *testing.T) {
	e := newEnv(t)
	refuse := func(state string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		return e.do(req{target: "/auth/callback?error=invalid_scope&state=" + url.QueryEscape(state), cookies: []*http.Cookie{cookie}})
	}
	retry := func(rec *httptest.ResponseRecorder) (*url.URL, *http.Cookie) {
		t.Helper()
		loc, err := url.Parse(rec.Header().Get("Location"))
		if err != nil || rec.Code != http.StatusFound || loc.Path != "/oauth/authorize" {
			t.Fatalf("refused sign-in = %d %q, want a new HCA authorize", rec.Code, rec.Header().Get("Location"))
		}
		if got := loc.Query().Get("scope"); got != "email name" {
			t.Fatalf("retry asks for %q, want email name", got)
		}
		c := lastCookie(rec, "logbook_oauth")
		if c == nil || c.Value == "" || c.MaxAge <= 0 {
			t.Fatalf("retry state cookie = %+v", c)
		}
		return loc, c
	}

	ap := e.startLogin("/settings")
	loc, cookie := retry(refuse(ap.state, ap.cookie))
	code := e.hca.issueCode(loc.Query().Get("code_challenge"), fakeIdentity{ID: "ident!x", FirstName: "Xe"})
	rec := e.do(req{target: "/auth/callback?code=" + url.QueryEscape(code) + "&state=" + url.QueryEscape(loc.Query().Get("state")),
		cookies: []*http.Cookie{cookie}})
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/settings" {
		t.Fatalf("callback after the retry = %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if got := e.slackIDOf("ident!x"); got != "" {
		t.Fatalf("Slack ID = %q, want none", got)
	}

	// A refusal of the retry fails the sign-in instead of looping.
	ap = e.startLogin("")
	loc, cookie = retry(refuse(ap.state, ap.cookie))
	if rec := refuse(loc.Query().Get("state"), cookie); rec.Header().Get("Location") != "/?auth_error=access_denied" {
		t.Fatalf("refused retry = %d %q, want access_denied", rec.Code, rec.Header().Get("Location"))
	}
}
