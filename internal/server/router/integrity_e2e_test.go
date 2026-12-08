package router_test

import (
	"context"
	"net/http"
	"net/url"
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
	aliceElsewhere := s.signIn("alice")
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

	// Banned again, the account holder can still sign out, by either route.
	s.expect(ban, http.StatusOK)
	s.expect(request{method: http.MethodDelete, target: "/api/v1/session", browser: alice}, http.StatusNoContent)
	s.expect(request{target: "/api/v1/session", browser: alice}, http.StatusUnauthorized)
	s.expect(request{method: http.MethodPost, target: "/auth/logout", browser: aliceElsewhere}, http.StatusNoContent)
	s.expect(request{target: "/api/v1/session", browser: aliceElsewhere}, http.StatusUnauthorized)
}

// A ban refuses the account's own credentials wherever they are used, even
// ones it didn't revoke (issued while the ban committed), and leaves the
// program apps the account owns working: they serve other people (ADR
// 0024).
func TestBanRefusesTheAccountNotItsApps(t *testing.T) {
	s := newServer(t)
	admin, fiona, alice := s.adminBrowser("root"), s.signIn("fiona"), s.signIn("alice")
	terra, rival := s.registerApp(fiona, "terra"), s.registerApp(alice, "rival")
	key := decode[map[string]any](t, s.expect(request{method: http.MethodPost, target: "/api/v1/api_keys", browser: alice,
		body: `{"name": "laptop"}`}, http.StatusCreated))["key"].(string)
	clientToken := func(a app) string {
		form := url.Values{"grant_type": {"client_credentials"}, "scope": {"submissions"}}
		return decode[token](t, s.expect(request{method: http.MethodPost, target: "/oauth/token", form: form, basic: a.creds()}, http.StatusOK)).AccessToken
	}
	statusBar := request{target: "/api/v1/users/current/statusbar/today", bearer: key}
	me := request{target: "/api/v1/authenticated/me", bearer: s.exchange(terra, s.authorize(alice, terra, "profile")).AccessToken}
	inbox := request{target: "/api/v1/submissions", bearer: clientToken(rival)}
	for _, rq := range []request{statusBar, me, inbox} {
		s.expect(rq, http.StatusOK)
	}
	setBan := func(sql string) {
		t.Helper()
		if _, err := s.st.Pool.Exec(context.Background(), sql, alice.id); err != nil {
			t.Fatal(err)
		}
	}

	// The ban alone, without its revocations: the key and the user token are
	// refused; the app alice owns still reads its inbox.
	setBan(`UPDATE users SET banned_at = now(), ban_reason = 'test' WHERE id = $1`)
	s.expect(statusBar, http.StatusUnauthorized)
	s.expect(me, http.StatusUnauthorized)
	s.expect(inbox, http.StatusOK)

	// A maker admin's ban revokes alice's own credentials for good, and still
	// not her app's: while she is banned, its token works and it gets new
	// ones.
	setBan(`UPDATE users SET banned_at = NULL, ban_reason = '' WHERE id = $1`)
	s.expect(me, http.StatusOK)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/users/ban", browser: admin,
		body: `{"username": "alice", "reason": "Modified client"}`}, http.StatusOK)
	s.expect(inbox, http.StatusOK)
	s.expect(request{target: "/api/v1/submissions", bearer: clientToken(rival)}, http.StatusOK)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/users/unban", browser: admin,
		body: `{"username": "alice"}`}, http.StatusOK)
	s.expect(me, http.StatusUnauthorized)
	s.expect(statusBar, http.StatusUnauthorized)
}

// A program asks with its own client-credentials token whether one of its
// submissions is its applicant's and hears only yes or no; no other
// credential reaches the check (ADR 0023).
func TestProgramChecksTheSubmitter(t *testing.T) {
	s := newServer(t)
	owner, other, orpheus := s.signIn("fiona"), s.signIn("mallory"), s.signIn("orpheus")
	terra, rival := s.registerApp(owner, "terra"), s.registerApp(other, "rival")
	target := "/api/v1/submissions/" + s.seedSubmission(orpheus.id, terra.ID).String() + "/submitter-check"
	clientToken := func(a app) string {
		form := url.Values{"grant_type": {"client_credentials"}, "scope": {"submissions"}}
		return decode[token](t, s.expect(request{method: http.MethodPost, target: "/oauth/token", form: form, basic: a.creds()}, http.StatusOK)).AccessToken
	}
	terraTok := clientToken(terra)
	check := func(rq request, want int) map[string]any {
		t.Helper()
		rq.method, rq.target = http.MethodPost, target
		return decode[map[string]any](t, s.expect(rq, want))
	}
	if got := check(request{bearer: terraTok, body: `{"username": "orpheus"}`}, http.StatusOK); got["match"] != true || len(got) != 1 {
		t.Fatalf("the submitter = %v", got)
	}
	if got := check(request{bearer: terraTok, body: `{"username": "fiona"}`}, http.StatusOK); got["match"] != false {
		t.Fatalf("someone else = %v", got)
	}
	userTok := s.exchange(terra, s.authorize(orpheus, terra, "profile read")).AccessToken
	check(request{bearer: clientToken(rival), body: `{"username": "orpheus"}`}, http.StatusNotFound)
	check(request{bearer: userTok, body: `{"username": "orpheus"}`}, http.StatusForbidden)
	check(request{browser: owner, body: `{"username": "orpheus"}`}, http.StatusUnauthorized)
	check(request{body: `{"username": "orpheus"}`}, http.StatusUnauthorized)
}

// The maker Admin panel's integrity inbox carries each report's evidence
// through the real wiring, its submission's review link included, so a
// maker admin opens what program reviewers see before deciding
// (r2-integrity-panel-no-evidence).
func TestIntegrityInboxLinksTheReview(t *testing.T) {
	s := newServer(t)
	orpheus := s.signIn("orpheus")
	terra := s.registerApp(s.signIn("fiona"), "terra")
	sub := s.seedSubmission(orpheus.id, terra.ID)
	if _, err := s.st.Pool.Exec(context.Background(), `INSERT INTO integrity_reports
		(submission_id, user_id, parts_version, mismatch_minutes, finding, created_at)
		VALUES ($1, $2, 1, 1, 'minute_mismatch', now())`, sub, orpheus.id); err != nil {
		t.Fatal(err)
	}
	type report struct {
		SubmissionID string  `json:"submission_id"`
		Program      string  `json:"program"`
		ReviewURL    *string `json:"review_url"`
	}
	reports := decode[map[string][]report](t, s.expect(request{target: "/api/v1/review/integrity-reports", browser: s.maker()}, http.StatusOK))["reports"]
	if len(reports) != 1 || reports[0].SubmissionID != sub.String() || reports[0].Program != "Program terra" ||
		reports[0].ReviewURL == nil || !strings.Contains(*reports[0].ReviewURL, "/r/e2e-token-") {
		t.Fatalf("inbox = %+v", reports)
	}
}
