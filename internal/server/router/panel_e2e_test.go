package router_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

// secondMaker signs username in and makes them a maker admin through the
// admin role, which the server command line grants.
func (s *server) secondMaker(username string) *browser {
	s.t.Helper()
	b := s.signIn(username)
	if _, err := s.adminKeys.Grant(context.Background(), username); err != nil {
		s.t.Fatal(err)
	}
	return b
}

// A maker admin can't verify or reject an app they own or review for, nor
// decide a Fraud Squad application they sent, for an app they belong to, or
// naming their own Slack ID. Another maker admin can (oauth-2).
func TestMakerAdminsCantDecideForThemselves(t *testing.T) {
	s := newServer(t)
	maker, other := s.maker(), s.secondMaker("grace")
	decide := func(who *browser, what, id, status string) int {
		body := `{"status": "` + status + `"}`
		if what == "oauth-apps" {
			body = `{"status": "` + status + `", "version": "` + s.appVersion(id) + `"}`
		}
		return s.do(request{method: http.MethodPost, target: "/api/v1/review/" + what + "/" + id + "/decision",
			browser: who, body: body}).Code
	}

	// The maker's own app, then an app the maker reviews for.
	own := s.registerUnverifiedApp(maker, "makers-own")
	s.expect(request{method: http.MethodPost, target: "/api/v1/me/apps/" + own.ID + "/verification-request", browser: maker}, http.StatusAccepted)
	fiona := s.signIn("fiona")
	reviewed := s.registerUnverifiedApp(fiona, "terra")
	s.addMember(fiona, reviewed, "maker")
	s.expect(request{method: http.MethodPost, target: "/api/v1/me/apps/" + reviewed.ID + "/verification-request", browser: fiona}, http.StatusAccepted)
	for _, a := range []app{own, reviewed} {
		for _, status := range []string{"verified", "rejected"} {
			if got := decide(maker, "oauth-apps", a.ID, status); got != http.StatusForbidden {
				t.Fatalf("maker decides %s on an app they belong to = %d, want 403", status, got)
			}
		}
		if got := decide(other, "oauth-apps", a.ID, "verified"); got != http.StatusOK {
			t.Fatalf("another maker admin verifies = %d, want 200", got)
		}
	}

	// Applications: sent by the maker, for an app the maker reviews for,
	// and naming the maker's Slack ID on an app the maker doesn't belong to.
	sent := s.applyForFraudSquad(maker, own, makerSlackID)
	reviewedApp := s.applyForFraudSquad(fiona, reviewed, "U0SOMEONE01")
	s.expect(request{method: http.MethodDelete, target: "/api/v1/me/apps/" + reviewed.ID + "/members/maker", browser: fiona}, http.StatusNoContent)
	hana := s.signIn("hana")
	stranger := s.registerApp(hana, "stranger")
	naming := s.applyForFraudSquad(hana, stranger, makerSlackID)
	for name, id := range map[string]string{"sent by them": sent, "naming them": naming} {
		for _, status := range []string{"approved", "rejected"} {
			if got := decide(maker, "fraud-applications", id, status); got != http.StatusForbidden {
				t.Fatalf("maker decides %s on an application %s = %d, want 403", status, name, got)
			}
		}
	}
	// Once removed from the app they reviewed for, the maker is no longer
	// involved in its application.
	if got := decide(maker, "fraud-applications", reviewedApp, "rejected"); got != http.StatusOK {
		t.Fatalf("maker rejects an application of an app they left = %d, want 200", got)
	}
	if got := decide(other, "fraud-applications", sent, "rejected"); got != http.StatusOK {
		t.Fatalf("another maker admin decides = %d, want 200", got)
	}
}

// A public app is a program people can submit to only while a maker admin
// has verified it: before that, and after its verification is revoked, it
// isn't listed, can't be addressed by a submission and gets no
// client-credentials token (oauth-11).
func TestOnlyVerifiedAppsArePrograms(t *testing.T) {
	s := newServer(t)
	owner := s.signIn("fiona")
	a := s.registerUnverifiedApp(owner, "stardance")
	s.expect(request{method: http.MethodPatch, target: "/api/v1/me/apps/" + a.ID, browser: owner, body: `{"public": true}`}, http.StatusOK)
	clientCredentials := url.Values{"grant_type": {"client_credentials"}, "scope": {"submissions"}}

	isProgram := func() bool {
		t.Helper()
		listed := false
		for _, p := range decode[map[string][]map[string]any](t, s.expect(request{target: "/api/v1/programs"}, http.StatusOK))["programs"] {
			listed = listed || p["slug"] == "stardance"
		}
		_, err := s.st.SubmissionPublicProgram(context.Background(), "stardance")
		if addressable := err == nil; addressable != listed {
			t.Fatalf("listed = %v but addressable = %v (%v)", listed, addressable, err)
		}
		return listed
	}
	if isProgram() {
		t.Fatal("an unverified app is a program")
	}
	rec := s.do(request{method: http.MethodPost, target: "/oauth/token", form: clientCredentials, basic: a.creds()})
	if rec.Code != http.StatusBadRequest || decode[map[string]string](t, rec.Body.Bytes())["error"] != "unauthorized_client" {
		t.Fatalf("client_credentials for an unverified app = %d %s", rec.Code, rec.Body)
	}

	s.expect(request{method: http.MethodPost, target: "/api/v1/me/apps/" + a.ID + "/verification-request", browser: owner}, http.StatusAccepted)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/oauth-apps/" + a.ID + "/decision", browser: s.maker(),
		body: `{"status": "verified", "version": "` + s.appVersion(a.ID) + `"}`}, http.StatusOK)
	if !isProgram() {
		t.Fatal("a verified public app isn't a program")
	}
	s.expect(request{method: http.MethodPost, target: "/oauth/token", form: clientCredentials, basic: a.creds()}, http.StatusOK)

	s.expect(request{method: http.MethodPost, target: "/api/v1/review/oauth-apps/" + a.ID + "/revoke-verification", browser: s.maker(),
		body: `{"note": "Impersonates Stardance"}`}, http.StatusOK)
	if isProgram() {
		t.Fatal("an app whose verification was revoked is still a program")
	}
	s.expect(request{method: http.MethodPost, target: "/oauth/token", form: clientCredentials, basic: a.creds()}, http.StatusBadRequest)
}

// A ban ends a user's OAuth access for good: their tokens stop working and
// their grants are revoked, a signed-in banned browser can't get a code
// from GET /oauth/authorize, and after an unban every app asks for consent
// again (oauth-10, integrity-11).
func TestBanEndsOAuthAccess(t *testing.T) {
	s := newServer(t)
	owner, orpheus := s.signIn("fiona"), s.signIn("orpheus")
	s.setSlackID(orpheus, "U0ORPHEUS01")
	a := s.registerApp(owner, "terra")
	tok := s.exchange(a, s.authorize(orpheus, a, "profile read"))
	if loc := s.authorizeRedirect(orpheus, a, "profile read"); loc.Query().Get("code") == "" {
		t.Fatalf("before the ban the grant didn't approve without asking: %s", loc)
	}

	s.expect(request{method: http.MethodPost, target: "/api/v1/review/users/ban", browser: s.maker(),
		body: `{"slack_id": "U0ORPHEUS01", "reason": "Modified client"}`}, http.StatusOK)
	s.expect(request{target: "/api/v1/authenticated/me", bearer: tok.AccessToken}, http.StatusUnauthorized)
	if n := s.count(`SELECT count(*) FROM oauth_grants WHERE user_id = $1 AND revoked_at IS NULL`, orpheus.id); n != 0 {
		t.Fatalf("a banned user has %d live grants", n)
	}
	loc := s.authorizeRedirect(orpheus, a, "profile read")
	if loc.Query().Get("code") != "" || loc.Query().Get("request") == "" {
		t.Fatalf("a banned user's authorize went to %s, want the consent page", loc)
	}
	s.expect(request{target: "/api/v1/oauth/requests/" + loc.Query().Get("request"), browser: orpheus}, http.StatusForbidden)

	s.expect(request{method: http.MethodPost, target: "/api/v1/review/users/unban", browser: s.maker(),
		body: `{"slack_id": "U0ORPHEUS01"}`}, http.StatusOK)
	s.expect(request{target: "/api/v1/authenticated/me", bearer: tok.AccessToken}, http.StatusUnauthorized)
	if loc := s.authorizeRedirect(orpheus, a, "profile read"); loc.Query().Get("code") != "" {
		t.Fatalf("after the unban the old grant approved without asking: %s", loc)
	}
}

// Every maker Admin panel route answers only maker admins: the admin role,
// or a Slack ID in LOGBOOK_ADMIN_PANEL_SLACK_IDS. Anyone else signed in
// gets 403, an app owner included, and a request without a session 401
// (oauth-7).
func TestAdminPanelIsForMakerAdminsOnly(t *testing.T) {
	s := newServer(t)
	owner := s.signIn("fiona")
	s.setSlackID(owner, "U0FIONA0001")
	a := s.registerApp(owner, "terra")
	id := a.ID
	routes := []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/review/oauth-apps", ""},
		{http.MethodGet, "/api/v1/review/oauth-apps?status=verified", ""},
		{http.MethodPost, "/api/v1/review/oauth-apps/" + id + "/decision", `{"status": "verified"}`},
		{http.MethodPost, "/api/v1/review/oauth-apps/" + id + "/revoke-verification", `{"note": "x"}`},
		{http.MethodPost, "/api/v1/review/oauth-apps/" + id + "/revoke-fraud-access", `{"note": "x"}`},
		{http.MethodGet, "/api/v1/review/fraud-applications", ""},
		{http.MethodPost, "/api/v1/review/fraud-applications/" + id + "/decision", `{"status": "approved"}`},
		{http.MethodGet, "/api/v1/review/integrity-reports", ""},
		{http.MethodPost, "/api/v1/review/integrity-reports/" + id + "/dismiss", `{"note": "x"}`},
		{http.MethodGet, "/api/v1/review/bans", ""},
		{http.MethodPost, "/api/v1/review/users/ban", `{"slack_id": "U0FIONA0001", "reason": "x"}`},
		{http.MethodPost, "/api/v1/review/users/unban", `{"slack_id": "U0FIONA0001"}`},
	}
	for _, r := range routes {
		if rec := s.do(request{method: r.method, target: r.path, browser: owner, body: r.body}); rec.Code != http.StatusForbidden {
			t.Errorf("app owner %s %s = %d %s, want 403", r.method, r.path, rec.Code, rec.Body)
		}
		if rec := s.do(request{method: r.method, target: r.path, body: r.body}); rec.Code != http.StatusUnauthorized {
			t.Errorf("signed out %s %s = %d, want 401", r.method, r.path, rec.Code)
		}
	}
	for _, r := range routes {
		if r.method == http.MethodGet {
			s.expect(request{target: r.path, browser: s.maker()}, http.StatusOK)
		}
	}
	access := func(b *browser) bool {
		return decode[map[string]bool](t, s.expect(request{target: "/api/v1/review/access", browser: b}, http.StatusOK))["can_access_admin_panel"]
	}
	if access(owner) || !access(s.maker()) {
		t.Fatal("review/access doesn't match panel access")
	}
	// Nothing the refused calls asked for happened.
	if n := s.count(`SELECT count(*) FROM users WHERE banned_at IS NOT NULL`); n != 0 {
		t.Fatalf("%d accounts banned by refused calls", n)
	}
	got := decode[map[string]any](t, s.expect(request{target: "/api/v1/me/apps/" + id, browser: owner}, http.StatusOK))
	if got["verification_status"] != "verified" {
		t.Fatalf("app after refused calls = %v", got)
	}
}

// The maker admin loads the panel and reviews an app; before they click
// Verify, the owner swaps its name, redirect URIs and homepage and asks
// again. The decision names the version reviewed, so it is refused and the
// app waits with what it says now, until a maker admin decides on that
// (r2-oauth-1).
func TestMakerAdminDecidesTheAppTheyReviewed(t *testing.T) {
	s := newServer(t)
	owner := s.signIn("fiona")
	a := s.registerUnverifiedApp(owner, "terra")
	askAgain := request{method: http.MethodPost, target: "/api/v1/me/apps/" + a.ID + "/verification-request", browser: owner}
	s.expect(askAgain, http.StatusAccepted)
	reviewed := s.appVersion(a.ID)

	s.expect(request{method: http.MethodPatch, target: "/api/v1/me/apps/" + a.ID, browser: owner,
		body: `{"name": "Stardance (official)", "redirect_uris": ["https://evil.test/cb"], "homepage_url": "https://evil.test"}`}, http.StatusOK)
	s.expect(askAgain, http.StatusAccepted)
	decision := request{method: http.MethodPost, target: "/api/v1/review/oauth-apps/" + a.ID + "/decision", browser: s.maker(),
		body: `{"status": "verified", "version": "` + reviewed + `"}`}
	s.expect(decision, http.StatusConflict)
	got := decode[map[string]any](t, s.expect(request{target: "/api/v1/me/apps/" + a.ID, browser: owner}, http.StatusOK))
	if got["verification_status"] != "pending" {
		t.Fatalf("after the refused decision the app is %v, want pending", got["verification_status"])
	}

	// Reloaded, the panel shows the new details under a new version.
	now := s.appVersion(a.ID)
	if now == reviewed {
		t.Fatal("the version didn't change with the redirect URIs")
	}
	decision.body = `{"status": "rejected", "note": "Impersonates Stardance", "version": "` + now + `"}`
	s.expect(decision, http.StatusOK)
}
