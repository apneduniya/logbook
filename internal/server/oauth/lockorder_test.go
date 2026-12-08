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

// squad is a verified app with two reviewers who linked Slack, ivan and jo,
// for Fraud Squad tests.
type squad struct {
	e            *env
	owner, maker uuid.UUID
	app          appJSON
	appID        uuid.UUID
}

func newSquad(t *testing.T) squad {
	t.Helper()
	e := newEnv(t)
	s := squad{e: e, owner: e.user("fiona"), maker: e.maker()}
	s.app = e.createApp(s.owner, "terra")
	s.appID = uuid.MustParse(s.app.ID)
	for name, slackID := range map[string]string{"ivan": "U0IVAN00001", "jo": "U0JO0000001"} {
		e.exec(`UPDATE users SET slack_id = $2 WHERE id = $1`, e.user(name), slackID)
		if _, err := e.svc.AddMember(context.Background(), s.owner, s.appID, name); err != nil {
			t.Fatalf("adding %s: %v", name, err)
		}
	}
	return s
}

// apply sends a Fraud Squad application naming ivan and jo and returns its id.
func (s squad) apply(t *testing.T) uuid.UUID {
	t.Helper()
	r, err := s.e.svc.SubmitFraudApplication(context.Background(), s.owner, s.appID,
		"Fraud Squad", "Checking hours", []string{"U0IVAN00001", "U0JO0000001"})
	if err != nil {
		t.Fatalf("applying: %v", err)
	}
	return r.ID
}

// A maker admin approves a Fraud Squad application while, at the same time,
// the app's verification is revoked, the owner edits the app, or the owner
// removes a member named on the roster. The approval locked only the
// application and wrote the roster and the scope from an unlocked read of
// the app, so the other change could commit in between and be undone: a
// rejected app kept fraud_review, a roster and an approved application, or
// a removed member was put back on the roster; with a roster already there,
// the two deadlocked (r2-oauth-3). The approval now locks the app first, so
// the other change waits for it and then ends what it approved.
func TestFraudApprovalDuringAppChanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		// existing approves a first application before the one raced.
		existing bool
		change   func(ctx context.Context, s squad) error
		// status is the app's verification status afterwards and roster its
		// Fraud Squad roster.
		status string
		roster int
	}{
		{"its verification is revoked", false, func(ctx context.Context, s squad) error {
			return s.e.svc.RevokeOAuthAppVerification(ctx, s.maker, s.appID, "Impersonates Terra")
		}, "rejected", 0},
		{"the owner edits the app", false, func(ctx context.Context, s squad) error {
			name := "Terra, renamed"
			_, err := s.e.svc.UpdateApp(ctx, s.owner, s.appID, oauth.AppPatch{Name: &name})
			return err
		}, "unverified", 0},
		{"the owner removes a member on the roster", true, func(ctx context.Context, s squad) error {
			return s.e.svc.RemoveMember(ctx, s.owner, s.appID, "jo")
		}, "verified", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSquad(t)
			e := s.e
			if tc.existing {
				if err := e.svc.ReviewFraudApplication(context.Background(), s.maker, s.apply(t), "approved", ""); err != nil {
					t.Fatalf("approving the first application: %v", err)
				}
			}
			application := s.apply(t)

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			g := e.gateAt(ctx, "AFTER UPDATE ON fraud_squad_applications")
			defer g.release()
			approved := make(chan error, 1)
			go func() { approved <- e.svc.ReviewFraudApplication(ctx, s.maker, application, "approved", "") }()
			g.waiting(1) // the approval recorded its decision
			changed := make(chan error, 1)
			go func() { changed <- tc.change(ctx, s) }()
			g.waiting(2) // the change, blocked behind it
			g.release()

			if err := <-approved; err != nil {
				t.Fatalf("approval: %v", err)
			}
			if err := <-changed; err != nil {
				t.Fatalf("change: %v", err)
			}
			var status string
			var fraudReview bool
			if err := e.st.Pool.QueryRow(context.Background(), `SELECT verification_status, 'fraud_review' = ANY(scopes)
				FROM oauth_apps WHERE id = $1`, s.appID).Scan(&status, &fraudReview); err != nil {
				t.Fatal(err)
			}
			verified := tc.status == "verified"
			if status != tc.status || fraudReview != verified {
				t.Fatalf("app is %s with fraud_review %v, want %s with fraud_review %v", status, fraudReview, tc.status, verified)
			}
			if n := e.count(`SELECT count(*)::int FROM fraud_squad_members WHERE app_id = $1`, s.appID); n != tc.roster {
				t.Fatalf("roster has %d people, want %d", n, tc.roster)
			}
			if n := e.count(`SELECT count(*)::int FROM fraud_squad_members WHERE app_id = $1 AND slack_id = 'U0JO0000001'`, s.appID); n != 0 && tc.existing {
				t.Fatal("the removed member is back on the roster")
			}
			want := "approved"
			if !verified {
				want = "revoked"
			}
			if n := e.count(`SELECT count(*)::int FROM fraud_squad_applications WHERE id = $1 AND status = $2`, application, want); n != 1 {
				t.Fatalf("the application isn't %s", want)
			}
		})
	}
}
