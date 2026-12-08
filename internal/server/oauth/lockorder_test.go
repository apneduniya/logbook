package oauth_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/oauth"
)

// A maker admin bans alice while one of these is paused just after it
// locked a row of hers (a grant or a token). The ban locks alice's account
// first and then her grants, codes and tokens. These used to lock her
// account last, through the audit row that names her, so the two
// deadlocked (40P01) and one rolled back, the ban included (codex2-2). They
// now lock her account first, and both finish.
func TestBanDuringRevocations(t *testing.T) {
	for _, tc := range []struct {
		name string
		// gate is where the revocation is paused, holding alice's row.
		gate   string
		revoke func(ctx context.Context, e *env, alice uuid.UUID, app appJSON, tok tokenJSON) error
	}{
		{"she revokes her grant", "AFTER UPDATE ON oauth_grants",
			func(ctx context.Context, e *env, alice uuid.UUID, app appJSON, _ tokenJSON) error {
				return e.svc.RevokeGrant(ctx, alice, uuid.MustParse(app.ID))
			}},
		{"the app revokes her token", "AFTER UPDATE ON oauth_tokens",
			func(ctx context.Context, e *env, _ uuid.UUID, app appJSON, tok tokenJSON) error {
				return e.svc.Revoke(ctx, oauth.Client{ID: app.ClientID, Secret: app.ClientSecret}, tok.AccessToken)
			}},
		{"she renames her app", "AFTER UPDATE ON oauth_grants",
			func(ctx context.Context, e *env, alice uuid.UUID, app appJSON, _ tokenJSON) error {
				name := "Terra, renamed"
				_, err := e.svc.UpdateApp(ctx, alice, uuid.MustParse(app.ID), oauth.AppPatch{Name: &name})
				return err
			}},
		{"she deletes her app", "AFTER UPDATE ON oauth_grants",
			func(ctx context.Context, e *env, alice uuid.UUID, app appJSON, _ tokenJSON) error {
				return e.svc.DeleteApp(ctx, alice, uuid.MustParse(app.ID))
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			alice, maker := e.user("alice"), e.maker()
			app := e.createApp(alice, "terra") // she signs in to her own app too
			tok := e.mustExchange(app, e.codeFor(alice, authParams(app, "profile read")), "")

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			g := e.gateAt(ctx, tc.gate)
			defer g.release()
			revoked := make(chan error, 1)
			go func() { revoked <- tc.revoke(ctx, e, alice, app, tok) }()
			g.waiting(1) // the revocation holds a row of alice's
			banned := make(chan error, 1)
			go func() {
				_, err := e.svc.BanUser(ctx, maker, oauth.BanTarget{Username: "alice"}, "Modified client", nil)
				banned <- err
			}()
			g.waiting(2) // the ban, blocked behind it
			g.release()

			if err := <-revoked; err != nil {
				t.Fatalf("revocation: %v", err)
			}
			if err := <-banned; err != nil {
				t.Fatalf("ban: %v", err)
			}
			if !e.banned(alice) {
				t.Fatal("alice isn't banned")
			}
			if n := e.count(`SELECT count(*)::int FROM oauth_tokens WHERE user_id = $1 AND revoked_at IS NULL`, alice); n != 0 {
				t.Fatalf("alice has %d live tokens", n)
			}
		})
	}
}

// An investigator approves a consent request (one without fraud_review) at
// the moment the owner renames the app. Consent deletes its request and
// then locks the investigator's grant; ending the app's access took
// fraud_review out of the grants first and deleted the requests after, so
// the two deadlocked and the consent answered 500 (r2-oauth-4). The edit
// now deletes the requests first: it waits for the consent, then revokes
// the grant and burns the code the consent issued.
func TestConsentDuringAppEdit(t *testing.T) {
	e := newEnv(t)
	owner, ivan := e.user("owner"), e.user("ivan")
	app := e.createApp(owner, "terra")
	appID := uuid.MustParse(app.ID)
	e.mustExchange(app, e.codeFor(ivan, authParams(app, "profile")), "")
	// ivan's grant carries fraud_review too, as an investigator's does.
	e.exec(`UPDATE oauth_grants SET scopes = '{profile,fraud_review}' WHERE user_id = $1`, ivan)
	id := consentID(t, e.authorize(ivan, authParams(app, "profile read")))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	g := e.gateAt(ctx, "AFTER DELETE ON oauth_requests")
	defer g.release()
	type decision struct {
		redirect string
		err      error
	}
	decided := make(chan decision, 1)
	go func() {
		redirect, err := e.svc.Decide(ctx, ivan, id, true)
		decided <- decision{redirect, err}
	}()
	g.waiting(1) // the consent took its request
	edited := make(chan error, 1)
	go func() {
		name := "Terra, renamed"
		_, err := e.svc.UpdateApp(ctx, owner, appID, oauth.AppPatch{Name: &name})
		edited <- err
	}()
	g.waiting(2) // the edit, blocked behind it
	g.release()

	d := <-decided
	if d.err != nil {
		t.Fatalf("consent: %v", d.err)
	}
	if err := <-edited; err != nil {
		t.Fatalf("edit: %v", err)
	}
	loc, err := url.Parse(d.redirect)
	if err != nil || loc.Query().Get("code") == "" {
		t.Fatalf("consent redirect = %q (%v), want a code", d.redirect, err)
	}
	expectOAuthError(t, e.exchange(app, loc.Query().Get("code"), ""), http.StatusBadRequest, "invalid_grant")
	if n := e.count(`SELECT count(*)::int FROM oauth_grants WHERE app_id = $1 AND revoked_at IS NULL`, app.ID); n != 0 {
		t.Fatalf("%d grants live after the edit", n)
	}
}
