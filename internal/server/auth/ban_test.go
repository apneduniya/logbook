package auth_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi"
	"github.com/apneduniya/logbook/internal/server/oauth"
)

// ban applies a Logbook ban to the user directly, as the maker-admin ban
// does, without revoking anything.
func (e *env) ban(userID string) {
	e.t.Helper()
	if _, err := e.st.Pool.Exec(context.Background(),
		`UPDATE users SET banned_at = now(), ban_reason = 'test' WHERE id = $1`, userID); err != nil {
		e.t.Fatal(err)
	}
}

// A banned account's session counts as signed out where a session is
// optional, so GET /oauth/authorize can't use it to issue a code from an
// earlier grant (oauth-10).
func TestOptionalSessionIgnoresBannedAccounts(t *testing.T) {
	e := newEnv(t)
	b := e.login(fiona)
	var out map[string]string
	decode(t, b.send(e, http.MethodPost, "/api/v1/probe/optional", ""), &out)
	if out["user"] != b.name {
		t.Fatalf("before the ban the probe saw %q, want %q", out["user"], b.name)
	}
	e.ban(b.userID)
	decode(t, b.send(e, http.MethodPost, "/api/v1/probe/optional", ""), &out)
	if out["user"] != "" {
		t.Fatalf("a banned account's session was attached as %q", out["user"])
	}
}

// A maker admin bans fiona while her revocation of one of her API keys is
// paused just after it locked the key. The ban locks her account, then her
// keys; the revocation used to lock her account last, through its audit
// row, and the two deadlocked (40P01). It now locks her account first, and
// both finish.
func TestBanDuringAPIKeyRevocation(t *testing.T) {
	e := newEnv(t)
	b := e.login(fiona)
	user := uuid.MustParse(b.userID)
	maker := uuid.MustParse(e.login(fakeIdentity{ID: "ident!maker", FirstName: "Maker", Email: "maker@example.com"}).userID)
	key, err := e.svc.CreateAPIKey(context.Background(), user, "laptop")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	g := e.gateAt(ctx, "AFTER UPDATE ON api_keys")
	defer g.release()
	revoked := make(chan error, 1)
	go func() { revoked <- e.svc.RevokeAPIKey(ctx, user, key.ID) }()
	g.waiting(1) // the revocation holds her key
	banned := make(chan error, 1)
	go func() {
		bans := oauth.NewService(e.st, oauth.Options{Now: e.clock.Now})
		_, err := bans.BanUser(ctx, maker, oauth.BanTarget{Username: b.name}, "Modified client", nil)
		banned <- err
	}()
	g.waiting(2) // the ban, blocked behind it
	g.release()

	if err := <-revoked; err != nil {
		t.Fatalf("revoking the key: %v", err)
	}
	if err := <-banned; err != nil {
		t.Fatalf("ban: %v", err)
	}
	if n := e.count(`SELECT count(*) FROM users WHERE id = $1 AND banned_at IS NOT NULL`, b.userID); n != 1 {
		t.Fatal("fiona isn't banned")
	}
}

// Key creation reads the ban under the user's lock, which a ban also takes,
// so a request that passed RequireSession just before a ban can't leave a
// key behind it (integrity-11).
func TestBannedAccountsGetNoAPIKey(t *testing.T) {
	e := newEnv(t)
	b := e.login(fiona)
	e.ban(b.userID)
	_, err := e.svc.CreateAPIKey(context.Background(), uuid.MustParse(b.userID), "laptop")
	var he *httpapi.Error
	if !errors.As(err, &he) || he.Status != http.StatusForbidden {
		t.Fatalf("CreateAPIKey for a banned account = %v, want 403", err)
	}
	if n := e.count(`SELECT count(*) FROM api_keys WHERE user_id = $1`, b.userID); n != 0 {
		t.Fatalf("a banned account got %d API keys", n)
	}
}
