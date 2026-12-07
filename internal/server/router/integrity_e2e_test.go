package router_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// adminBrowser signs username in and gives the account the admin role, as
// the server's command line does, which opens the maker Admin panel.
func (s *server) adminBrowser(username string) *browser {
	s.t.Helper()
	b := s.signIn(username)
	if _, err := s.adminKeys.Grant(context.Background(), username); err != nil {
		s.t.Fatal(err)
	}
	return b
}

// A Logbook ban restricts the account at once, through the real session
// and API key checks: its session can still read its own status and sign
// out, and nothing else; its API keys stop working, and stay revoked after
// an unban, which lifts the rest (ADR 0024).
func TestBannedAccountIsRestricted(t *testing.T) {
	s := newServer(t)
	admin, alice, bob := s.adminBrowser("root"), s.signIn("alice"), s.signIn("bob")
	key := decode[map[string]any](t, s.expect(request{method: http.MethodPost, target: "/api/v1/api_keys", browser: alice,
		body: `{"name": "laptop"}`}, http.StatusCreated))["key"].(string)
	statusBar := request{target: "/api/v1/users/current/statusbar/today", bearer: key}
	s.expect(statusBar, http.StatusOK)

	// Only maker admins ban.
	ban := request{method: http.MethodPost, target: "/api/v1/review/users/ban", body: `{"username": "alice", "reason": "Modified client"}`}
	ban.browser = bob
	s.expect(ban, http.StatusForbidden)
	ban.browser = admin
	s.expect(ban, http.StatusOK)

	session := decode[struct {
		User map[string]any `json:"user"`
	}](t, s.expect(request{target: "/api/v1/session", browser: alice}, http.StatusOK)).User
	if session["banned"] != true || session["ban_reason"] != "Modified client" {
		t.Fatalf("session user = %v", session)
	}
	for _, rq := range []request{
		{target: "/api/v1/me/submissions", browser: alice},
		{target: "/api/v1/me/apps", browser: alice},
		{target: "/api/v1/api_keys", browser: alice},
		{method: http.MethodPost, target: "/api/v1/api_keys", browser: alice, body: `{"name": "again"}`},
		{target: "/api/v1/review/access", browser: alice},
	} {
		rec := s.do(rq)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "restricted") {
			t.Errorf("%s %s while banned = %d %s", rq.method, rq.target, rec.Code, rec.Body)
		}
	}
	s.expect(statusBar, http.StatusUnauthorized)
	// Another account is untouched.
	s.expect(request{target: "/api/v1/me/submissions", browser: bob}, http.StatusOK)

	s.expect(request{method: http.MethodPost, target: "/api/v1/review/users/unban", browser: admin, body: `{"username": "alice"}`}, http.StatusOK)
	s.expect(request{target: "/api/v1/me/submissions", browser: alice}, http.StatusOK)
	s.expect(statusBar, http.StatusUnauthorized)

	// Banned again, the account holder can still sign out.
	s.expect(ban, http.StatusOK)
	s.expect(request{method: http.MethodDelete, target: "/api/v1/session", browser: alice}, http.StatusNoContent)
	s.expect(request{target: "/api/v1/session", browser: alice}, http.StatusUnauthorized)
}
