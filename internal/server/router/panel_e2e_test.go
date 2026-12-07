package router_test

import (
	"context"
	"net/http"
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
