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
		return s.do(request{method: http.MethodPost, target: "/api/v1/review/" + what + "/" + id + "/decision",
			browser: who, body: `{"status": "` + status + `"}`}).Code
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
		body: `{"status": "verified"}`}, http.StatusOK)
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
