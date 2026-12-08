package oauth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/oauth"
	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
)

// clientTokenAsync asks for a client-credentials token in the background
// and sends the response.
func (e *env) clientTokenAsync(ctx context.Context, app appJSON) <-chan *httptest.ResponseRecorder {
	out := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		form := url.Values{"grant_type": {"client_credentials"}}
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.SetBasicAuth(url.QueryEscape(app.ClientID), url.QueryEscape(app.ClientSecret))
		rec := httptest.NewRecorder()
		e.mux.ServeHTTP(rec, r)
		out <- rec
	}()
	return out
}

// afterAppRead runs after once each time client authentication has read
// its app, so a test can commit something between that read and the rest
// of the request.
type afterAppRead struct {
	*store.Store
	after func()
}

func (s *afterAppRead) OAuthAppByID(ctx context.Context, id uuid.UUID) (db.OAuthAppByIDRow, error) {
	app, err := s.Store.OAuthAppByID(ctx, id)
	if err == nil {
		s.after()
	}
	return app, err
}

// A maker admin revokes the app's verification after the token request
// authenticated the client and before it stored the token. The token used
// to be issued from the app as first read, after the revocation had
// revoked everything, and worked for an hour (codex2-1).
func TestClientCredentialsAfterRevocation(t *testing.T) {
	e := newEnv(t)
	owner, maker := e.user("owner"), e.maker()
	app := e.createApp(owner, "terra")
	appID := uuid.MustParse(app.ID)
	ctx := context.Background()

	var once sync.Once
	hooked := &afterAppRead{Store: e.st, after: func() {
		once.Do(func() {
			if err := e.svc.RevokeOAuthAppVerification(ctx, maker, appID, "Impersonates Terra"); err != nil {
				t.Errorf("revoking verification: %v", err)
			}
		})
	}}
	svc := oauth.NewService(hooked, oauth.Options{WebURL: webURL, Now: e.clock.Now})
	_, err := svc.Token(ctx, oauth.Client{ID: app.ClientID, Secret: app.ClientSecret}, oauth.TokenRequest{GrantType: "client_credentials"})
	var te *oauth.TokenError
	if !errors.As(err, &te) || te.Code != "unauthorized_client" {
		t.Fatalf("token after the revocation = %v, want unauthorized_client", err)
	}
	if n := e.count(`SELECT count(*)::int FROM oauth_tokens WHERE app_id = $1`, app.ID); n != 0 {
		t.Fatalf("%d tokens stored for a revoked app", n)
	}
}

// The revocation starts while a client-credentials token is being issued
// (held just before its insert). It must wait for the issue and revoke the
// new token, not commit around it.
func TestClientCredentialsDuringRevocation(t *testing.T) {
	e := newEnv(t)
	owner, maker := e.user("owner"), e.maker()
	app := e.createApp(owner, "terra")
	appID := uuid.MustParse(app.ID)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	g := e.gateTokenInserts(ctx)
	defer g.release()
	issued := e.clientTokenAsync(ctx, app)
	g.waiting(1) // the issue, at the gate
	revoked := make(chan error, 1)
	go func() { revoked <- e.svc.RevokeOAuthAppVerification(ctx, maker, appID, "Impersonates Terra") }()
	g.waiting(2) // the revocation, behind it
	g.release()

	if err := <-revoked; err != nil {
		t.Fatalf("revoking verification: %v", err)
	}
	rec := <-issued
	if rec.Code != http.StatusOK {
		t.Fatalf("token issued before the revocation = %d %s", rec.Code, rec.Body)
	}
	tok := decode[tokenJSON](t, rec)
	if got := e.probe("/probe/submissions", tok.AccessToken); got.Code != http.StatusUnauthorized {
		t.Fatalf("client token after the revocation = %d, want 401", got.Code)
	}
	if n := e.count(`SELECT count(*)::int FROM oauth_tokens WHERE app_id = $1 AND revoked_at IS NULL`, app.ID); n != 0 {
		t.Fatalf("%d tokens live after the revocation", n)
	}
}

// A client-credentials token works only while its app is verified, checked
// on every request: even one left unrevoked stops when the app isn't
// verified any more, and works again once it is.
func TestClientTokenNeedsAVerifiedAppNow(t *testing.T) {
	e := newEnv(t)
	app := e.createApp(e.user("owner"), "terra")
	rec := e.post("/oauth/token", url.Values{"grant_type": {"client_credentials"}}, creds(app))
	if rec.Code != http.StatusOK {
		t.Fatalf("client credentials = %d %s", rec.Code, rec.Body)
	}
	tok := decode[tokenJSON](t, rec)
	for _, status := range []string{"rejected", "pending", "unverified", "verified"} {
		e.exec(`UPDATE oauth_apps SET verification_status = $2 WHERE id = $1`, app.ID, status)
		want := http.StatusUnauthorized
		if status == "verified" {
			want = http.StatusOK
		}
		if got := e.probe("/probe/submissions", tok.AccessToken); got.Code != want {
			t.Fatalf("client token of a %s app = %d, want %d", status, got.Code, want)
		}
	}
}
