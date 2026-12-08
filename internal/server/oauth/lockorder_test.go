package oauth_test

import (
	"context"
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
