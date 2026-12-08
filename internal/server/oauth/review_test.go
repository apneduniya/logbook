package oauth_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/oauth"
)

// An application may name every member of an app: its owner and
// MaxReviewers reviewers. One more is refused with 400, never a 500 from
// the database.
func TestFraudApplicationSlackIDLimit(t *testing.T) {
	e := newEnv(t)
	owner := e.user("fiona")
	app := e.createApp(owner, "terra")
	ids := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("U%010d", i)
		}
		return out
	}
	send := func(n int) int {
		return e.do(http.MethodPost, "/api/v1/me/apps/"+app.ID+"/fraud-application", owner, mustJSON(map[string]any{
			"organization": "Fraud Squad", "purpose": "Checking hours", "slack_ids": ids(n),
		})).Code
	}
	if got := send(52); got != http.StatusBadRequest {
		t.Fatalf("52 Slack IDs = %d, want 400", got)
	}
	if got := send(51); got != http.StatusCreated {
		t.Fatalf("51 Slack IDs = %d, want 201", got)
	}
}

// A maker admin's decision applies to the app they reviewed. If the owner
// changes what was reviewed and asks again before the decision lands, it
// is refused with 409, and the app waits for a decision on what it says
// now (r2-oauth-1).
func TestAppDecisionIsForTheVersionReviewed(t *testing.T) {
	p := newPanel(t)
	owner := p.user("fiona")
	a := p.createAppWith(owner, map[string]any{
		"name": "Program terra", "slug": "terra", "redirect_uris": []string{callback},
		"homepage_url": "https://program.test", "scopes": []string{oauth.ScopeProfile, oauth.ScopeRead},
	})
	id := uuid.MustParse(a.ID)
	request := func() {
		t.Helper()
		p.expect(http.MethodPost, "/api/v1/me/apps/"+a.ID+"/verification-request", owner, "", http.StatusAccepted)
	}
	decide := func(body string, want int) {
		t.Helper()
		p.expect(http.MethodPost, "/api/v1/review/oauth-apps/"+a.ID+"/decision", p.panelist, body, want)
	}
	request()
	reviewed := p.version(id)

	// The owner swaps in other details and asks again.
	p.expect(http.MethodPatch, "/api/v1/me/apps/"+a.ID, owner,
		`{"name": "Stardance (official)", "redirect_uris": ["https://evil.test/cb"], "homepage_url": "https://evil.test"}`, http.StatusOK)
	request()
	decide(`{"status": "verified", "version": "`+reviewed+`"}`, http.StatusConflict)
	decide(`{"status": "rejected", "version": "`+reviewed+`"}`, http.StatusConflict)
	decide(`{"status": "verified"}`, http.StatusBadRequest)
	got := decode[appJSON](t, p.do(http.MethodGet, "/api/v1/me/apps/"+a.ID, owner, ""))
	if got.VerificationStatus != "pending" {
		t.Fatalf("after refused decisions the app is %s, want pending", got.VerificationStatus)
	}

	// Back to what was reviewed: the same version, so that decision stands.
	p.expect(http.MethodPatch, "/api/v1/me/apps/"+a.ID, owner,
		`{"name": "Program terra", "redirect_uris": ["`+callback+`"], "homepage_url": "https://program.test"}`, http.StatusOK)
	request()
	if v := p.version(id); v != reviewed {
		t.Fatalf("version of the same details = %s, want %s", v, reviewed)
	}
	decide(`{"status": "verified", "version": "`+reviewed+`"}`, http.StatusOK)
	got = decode[appJSON](t, p.do(http.MethodGet, "/api/v1/me/apps/"+a.ID, owner, ""))
	if got.VerificationStatus != "verified" || got.Name != "Program terra" {
		t.Fatalf("app = %+v, want Program terra verified", got)
	}
	// Decided, it isn't waiting any more.
	decide(`{"status": "rejected", "version": "`+reviewed+`"}`, http.StatusNotFound)
}
