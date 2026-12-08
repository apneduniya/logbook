package oauth_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"
)

// ban applies a Logbook ban to user directly, without the revocations the
// maker-admin ban makes, as if it committed while these requests were in
// flight.
func (e *env) ban(user uuid.UUID) {
	e.t.Helper()
	e.exec(`UPDATE users SET banned_at = now(), ban_reason = 'test' WHERE id = $1`, user)
}

// While a ban is applied, nothing issues the account a grant, a code or a
// token, whatever it held before: an earlier grant doesn't auto-approve, a
// code from before can't be exchanged, a refresh token can't be used and
// consent can't be given (oauth-10, integrity-11).
func TestNothingIsIssuedToBannedAccounts(t *testing.T) {
	e := newEnv(t)
	owner, alice := e.user("owner"), e.user("alice")
	app := e.createApp(owner, "stardance")
	tok := e.mustExchange(app, e.codeFor(alice, authParams(app, "profile read")), "")
	code := e.codeFor(alice, authParams(app, "profile read"))
	e.ban(alice)

	// The grant no longer approves without asking: the browser goes to the
	// consent page, which a banned account can't answer.
	id := consentID(t, e.authorize(alice, authParams(app, "profile read")))
	if rec := e.do(http.MethodPost, "/api/v1/oauth/requests/"+id, alice, `{"approve": true}`); rec.Code != http.StatusNotFound {
		t.Fatalf("a banned account's consent = %d %s, want 404", rec.Code, rec.Body)
	}
	expectOAuthError(t, e.exchange(app, code, ""), http.StatusBadRequest, "invalid_grant")
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tok.RefreshToken}}
	expectOAuthError(t, e.post("/oauth/token", refresh, creds(app)), http.StatusBadRequest, "invalid_grant")
	if n := e.count(`SELECT count(*) FROM oauth_tokens WHERE user_id = $1`, alice); n != 1 {
		t.Fatalf("alice has %d tokens, want only the one from before the ban", n)
	}
}
