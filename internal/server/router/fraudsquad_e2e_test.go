package router_test

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/apneduniya/logbook/internal/server/store/seedtest"
)

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// addMember makes username a reviewer of owner's app.
func (s *server) addMember(owner *browser, a app, username string) {
	s.t.Helper()
	s.expect(request{method: http.MethodPost, target: "/api/v1/me/apps/" + a.ID + "/members", browser: owner,
		body: `{"username": "` + username + `"}`}, http.StatusCreated)
}

// applyForFraudSquad sends owner's Fraud Squad application for app a,
// naming slackIDs, and returns its id.
func (s *server) applyForFraudSquad(owner *browser, a app, slackIDs ...string) string {
	s.t.Helper()
	body := mustJSON(s.t, map[string]any{
		"organization": "Fraud Squad", "purpose": "Checking hours before payouts", "slack_ids": slackIDs,
	})
	out := decode[map[string]map[string]any](s.t, s.expect(request{method: http.MethodPost,
		target: "/api/v1/me/apps/" + a.ID + "/fraud-application", browser: owner, body: body}, http.StatusCreated))
	return out["application"]["id"].(string)
}

// approveFraudSquad has owner apply for Fraud Squad access for app a, naming
// slackIDs, and the maker admin approve it.
func (s *server) approveFraudSquad(owner *browser, a app, slackIDs ...string) {
	s.t.Helper()
	id := s.applyForFraudSquad(owner, a, slackIDs...)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/fraud-applications/" + id + "/decision",
		browser: s.maker(), body: `{"status": "approved"}`}, http.StatusOK)
}

// authorizeRedirect runs GET /oauth/authorize for user and returns where
// it sends the browser: the consent page, or the app's redirect URI.
func (s *server) authorizeRedirect(user *browser, a app, scope string) *url.URL {
	s.t.Helper()
	q := url.Values{
		"client_id": {a.ClientID}, "redirect_uri": {callback}, "response_type": {"code"},
		"scope": {scope}, "state": {"st8"},
	}
	rec := s.do(request{target: "/oauth/authorize?" + q.Encode(), browser: user})
	if rec.Code != http.StatusFound {
		s.t.Fatalf("authorize = %d %s", rec.Code, rec.Body)
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		s.t.Fatal(err)
	}
	return loc
}

// count runs a count query.
func (s *server) count(sql string, args ...any) int {
	s.t.Helper()
	var n int
	if err := s.st.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		s.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// userInfo is the admin API's user/info path for user.
func (s *server) userInfo(user *browser) string {
	s.t.Helper()
	return "/api/admin/v1/user/info?id=" + strconv.FormatInt(seedtest.PublicID(s.t, s.st, user.id), 10)
}

// fraudSquad is an approved Fraud Squad set-up: fiona's verified app terra,
// with ivan, an investigator on its approved roster, holding a token with
// fraud_review, and orpheus, the user investigated.
type fraudSquad struct {
	owner, ivan, orpheus *browser
	app                  app
	token                token
}

const ivanSlackID = "U0IVAN00001"

func newFraudSquad(s *server) fraudSquad {
	s.t.Helper()
	f := fraudSquad{owner: s.signIn("fiona"), ivan: s.signIn("ivan"), orpheus: s.signIn("orpheus")}
	s.setSlackID(f.ivan, ivanSlackID)
	f.app = s.registerApp(f.owner, "terra")
	s.addMember(f.owner, f.app, "ivan")
	s.approveFraudSquad(f.owner, f.app, ivanSlackID)
	f.token = s.exchange(f.app, s.authorize(f.ivan, f.app, "profile fraud_review"))
	s.expect(request{target: s.userInfo(f.orpheus), bearer: f.token.AccessToken}, http.StatusOK)
	return f
}

// Removing an investigator from the app ends their Fraud Squad access at
// once: their roster entry goes, their tokens stop working, and they can't
// mint new ones, even after being added back (oauth-1).
func TestRemovingAMemberEndsTheirFraudSquadAccess(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)
	target := s.userInfo(f.orpheus)

	s.expect(request{method: http.MethodDelete, target: "/api/v1/me/apps/" + f.app.ID + "/members/ivan", browser: f.owner}, http.StatusNoContent)

	s.expect(request{target: target, bearer: f.token.AccessToken}, http.StatusUnauthorized)
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {f.token.RefreshToken}}
	s.expect(request{method: http.MethodPost, target: "/oauth/token", form: refresh, basic: f.app.creds()}, http.StatusBadRequest)
	if n := s.count(`SELECT count(*) FROM fraud_squad_members WHERE app_id = $1`, f.app.ID); n != 0 {
		t.Fatalf("roster rows after removal = %d, want 0", n)
	}
	if n := s.count(`SELECT count(*) FROM oauth_grants WHERE app_id = $1 AND user_id = $2 AND revoked_at IS NULL`, f.app.ID, f.ivan.id); n != 0 {
		t.Fatalf("ivan still has %d live grants", n)
	}
	if loc := s.authorizeRedirect(f.ivan, f.app, "profile fraud_review"); loc.Query().Get("error") != "invalid_scope" {
		t.Fatalf("removed member's authorize went to %s, want invalid_scope", loc)
	}

	// Added back, ivan is a member again but not on any approved roster.
	s.addMember(f.owner, f.app, "ivan")
	if loc := s.authorizeRedirect(f.ivan, f.app, "profile fraud_review"); loc.Query().Get("error") != "invalid_scope" {
		t.Fatalf("re-added member's authorize went to %s, want invalid_scope", loc)
	}
}

// A roster entry alone isn't enough: the investigator must still be a
// member of the app on every request (oauth-1).
func TestFraudSquadAccessNeedsCurrentMembership(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)
	if _, err := s.st.Pool.Exec(context.Background(), `DELETE FROM app_members WHERE app_id = $1 AND user_id = $2`, f.app.ID, f.ivan.id); err != nil {
		t.Fatal(err)
	}
	if n := s.count(`SELECT count(*) FROM fraud_squad_members WHERE app_id = $1`, f.app.ID); n != 1 {
		t.Fatalf("roster rows = %d, want ivan's", n)
	}
	s.expect(request{target: s.userInfo(f.orpheus), bearer: f.token.AccessToken}, http.StatusForbidden)
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {f.token.RefreshToken}}
	s.expect(request{method: http.MethodPost, target: "/oauth/token", form: refresh, basic: f.app.creds()}, http.StatusBadRequest)
}

// An owner can add anyone as a reviewer without asking, so the member list
// never shows another member's Slack ID, and sending an application gives
// no hint whether a Slack ID belongs to a member. Only the maker admin's
// approval checks that (oauth-4).
func TestOwnersCantReadOtherMembersSlackIDs(t *testing.T) {
	s := newServer(t)
	owner, victim := s.signIn("fiona"), s.signIn("victim")
	s.setSlackID(owner, "U0FIONA0001")
	s.setSlackID(victim, "U0VICTIM001")
	a := s.registerApp(owner, "terra")
	s.addMember(owner, a, "victim")

	type member struct {
		Username string `json:"username"`
		SlackID  string `json:"slack_id"`
	}
	members := func(b *browser) map[string]string {
		out := map[string]string{}
		for _, m := range decode[map[string][]member](t, s.expect(request{target: "/api/v1/me/apps/" + a.ID + "/members", browser: b}, http.StatusOK))["members"] {
			out[m.Username] = m.SlackID
		}
		return out
	}
	if got := members(owner); got["victim"] != "" || got["fiona"] != "U0FIONA0001" {
		t.Fatalf("owner's view of the members = %v, want only their own Slack ID", got)
	}
	if got := members(victim); got["fiona"] != "" || got["victim"] != "U0VICTIM001" {
		t.Fatalf("reviewer's view of the members = %v, want only their own Slack ID", got)
	}

	// A member's Slack ID and a stranger's are accepted alike.
	s.applyForFraudSquad(owner, a, "U0NOBODY001")
	id := decode[map[string]map[string]any](t, s.expect(request{target: "/api/v1/me/apps/" + a.ID + "/fraud-application", browser: owner}, http.StatusOK))["application"]["id"].(string)
	// The maker admin can't approve a roster naming a non-member.
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/fraud-applications/" + id + "/decision",
		browser: s.maker(), body: `{"status": "approved"}`}, http.StatusBadRequest)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/fraud-applications/" + id + "/decision",
		browser: s.maker(), body: `{"status": "rejected", "note": "U0NOBODY001 isn't a member"}`}, http.StatusOK)
	s.approveFraudSquad(owner, a, "u0victim001")
	if n := s.count(`SELECT count(*) FROM fraud_squad_members WHERE app_id = $1 AND slack_id = 'U0VICTIM001'`, a.ID); n != 1 {
		t.Fatalf("roster rows for the victim = %d, want 1", n)
	}
}

// auditActions lists the audit rows about app a with action, oldest first.
func (s *server) auditActions(a app, action string) []map[string]any {
	s.t.Helper()
	rows, err := s.st.Pool.Query(context.Background(),
		`SELECT data FROM audit_log WHERE subject_type = 'oauth_app' AND subject_id = $1 AND action = $2 ORDER BY id`, a.ID, action)
	if err != nil {
		s.t.Fatal(err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var d map[string]any
		if err := rows.Scan(&d); err != nil {
			s.t.Fatal(err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		s.t.Fatal(err)
	}
	return out
}

// A maker admin can end an approved app's Fraud Squad access: its
// investigators' tokens stop working at once and can't be refreshed or
// minted again, while the app's ordinary access is untouched (oauth-3).
func TestMakerAdminRevokesFraudSquadAccess(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)
	reader := s.exchange(f.app, s.authorize(f.orpheus, f.app, "profile read"))
	revoke := "/api/v1/review/oauth-apps/" + f.app.ID + "/revoke-fraud-access"

	s.expect(request{method: http.MethodPost, target: revoke, browser: f.owner, body: `{"note": "x"}`}, http.StatusForbidden)
	s.expect(request{method: http.MethodPost, target: revoke, browser: s.maker(), body: `{"note": ""}`}, http.StatusBadRequest)
	verified := decode[map[string][]map[string]any](t, s.expect(request{target: "/api/v1/review/oauth-apps?status=verified", browser: s.maker()}, http.StatusOK))["apps"]
	if len(verified) != 1 || verified[0]["id"] != f.app.ID || len(verified[0]["fraud_slack_ids"].([]any)) != 1 {
		t.Fatalf("verified apps = %v, want terra with its roster", verified)
	}
	s.expect(request{method: http.MethodPost, target: revoke, browser: s.maker(), body: `{"note": "Investigations moved to HQ"}`}, http.StatusOK)

	s.expect(request{target: s.userInfo(f.orpheus), bearer: f.token.AccessToken}, http.StatusUnauthorized)
	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {f.token.RefreshToken}}
	s.expect(request{method: http.MethodPost, target: "/oauth/token", form: refresh, basic: f.app.creds()}, http.StatusBadRequest)
	if loc := s.authorizeRedirect(f.ivan, f.app, "profile fraud_review"); loc.Query().Get("error") != "invalid_scope" {
		t.Fatalf("authorize after revocation went to %s, want invalid_scope", loc)
	}
	s.expect(request{target: "/api/v1/authenticated/me", bearer: reader.AccessToken}, http.StatusOK)
	got := decode[map[string]map[string]any](t, s.expect(request{target: "/api/v1/me/apps/" + f.app.ID + "/fraud-application", browser: f.owner}, http.StatusOK))["application"]
	if got["status"] != "revoked" || got["decision_note"] != "Investigations moved to HQ" {
		t.Fatalf("owner's application after revocation = %v", got)
	}
	if rows := s.auditActions(f.app, "fraud_squad.revoke"); len(rows) != 1 || rows[0]["note"] != "Investigations moved to HQ" {
		t.Fatalf("fraud_squad.revoke audit rows = %v", rows)
	}
	s.expect(request{method: http.MethodPost, target: revoke, browser: s.maker(), body: `{"note": "again"}`}, http.StatusConflict)

	// The owner can apply again; the investigator consents again.
	s.approveFraudSquad(f.owner, f.app, ivanSlackID)
	if loc := s.authorizeRedirect(f.ivan, f.app, "profile fraud_review"); loc.Query().Get("request") == "" {
		t.Fatalf("authorize after a new approval went to %s, want the consent page", loc)
	}
}

// A maker admin can take back an app's verification: every token of the
// app stops working, the program's own included, and the owner can ask for
// verification again (oauth-3).
func TestMakerAdminRevokesVerification(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)
	reader := s.exchange(f.app, s.authorize(f.orpheus, f.app, "profile read"))
	client := decode[token](t, s.expect(request{method: http.MethodPost, target: "/oauth/token",
		form: url.Values{"grant_type": {"client_credentials"}, "scope": {"submissions"}}, basic: f.app.creds()}, http.StatusOK))
	revoke := "/api/v1/review/oauth-apps/" + f.app.ID + "/revoke-verification"

	s.expect(request{method: http.MethodPost, target: revoke, browser: f.ivan, body: `{"note": "x"}`}, http.StatusForbidden)
	s.expect(request{method: http.MethodPost, target: revoke, browser: s.maker(), body: `{"note": "Impersonates another program"}`}, http.StatusOK)

	s.expect(request{target: s.userInfo(f.orpheus), bearer: f.token.AccessToken}, http.StatusUnauthorized)
	s.expect(request{target: "/api/v1/authenticated/me", bearer: reader.AccessToken}, http.StatusUnauthorized)
	s.expect(request{target: "/api/v1/submissions", bearer: client.AccessToken}, http.StatusUnauthorized)
	if loc := s.authorizeRedirect(f.orpheus, f.app, "profile read"); loc.Query().Get("error") != "unauthorized_client" {
		t.Fatalf("authorize after revocation went to %s, want unauthorized_client", loc)
	}
	a := decode[map[string]any](t, s.expect(request{target: "/api/v1/me/apps/" + f.app.ID, browser: f.owner}, http.StatusOK))
	if a["verification_status"] != "rejected" || a["verification_note"] != "Impersonates another program" {
		t.Fatalf("app after revocation = %v", a)
	}
	if rows := s.auditActions(f.app, "oauth_app.verification_revoke"); len(rows) != 1 {
		t.Fatalf("oauth_app.verification_revoke audit rows = %v", rows)
	}
	s.expect(request{method: http.MethodPost, target: revoke, browser: s.maker(), body: `{"note": "again"}`}, http.StatusConflict)
	s.expect(request{method: http.MethodPost, target: "/api/v1/me/apps/" + f.app.ID + "/verification-request", browser: f.owner}, http.StatusAccepted)
}

// tables hashes every table but the audit tables, the admin keys (their
// last use moves), River's and the heartbeat partitions.
func (s *server) tables() map[string]string {
	s.t.Helper()
	ctx := context.Background()
	rows, err := s.st.Pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'
		AND tablename NOT IN ('audit_log', 'fraud_api_reads', 'admin_keys', 'goose_db_version')
		AND tablename NOT LIKE 'river%' AND tablename NOT LIKE 'heartbeats\_%'`)
	if err != nil {
		s.t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			s.t.Fatal(err)
		}
		names = append(names, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		s.t.Fatal(err)
	}
	out := map[string]string{}
	for _, n := range names {
		var sum string
		if err := s.st.Pool.QueryRow(ctx, `SELECT coalesce(md5(string_agg(t::text, '|' ORDER BY t::text)), '') FROM "`+n+`" t`).Scan(&sum); err != nil {
			s.t.Fatalf("%s: %v", n, err)
		}
		out[n] = sum
	}
	return out
}

// An investigator's token reads through the admin API: every call is
// audited in fraud_api_reads, with the parameters it read, and in the audit
// log of each user it read; failed calls and searches that find nobody are
// audited too, and no call changes anything else (oauth-7, oauth-12).
func TestFraudSquadReadsAreAuditedAndReadOnly(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)
	before := s.tables()
	reads := s.count(`SELECT count(*) FROM fraud_api_reads`)

	for _, c := range []struct {
		rq   request
		want int
	}{
		{request{target: s.userInfo(f.orpheus)}, http.StatusOK},
		{request{target: "/api/admin/v1/user/info?id=1"}, http.StatusNotFound},
		{request{method: http.MethodPost, target: "/api/admin/v1/user/search_fuzzy", body: `{"query": "nobody-matches"}`}, http.StatusOK},
		{request{method: http.MethodPost, target: "/api/admin/v1/user/convict", body: `{"id": 1}`}, http.StatusNotFound},
	} {
		c.rq.bearer = f.token.AccessToken
		s.expect(c.rq, c.want)
	}
	if after := s.tables(); !maps.Equal(before, after) {
		for name := range before {
			if before[name] != after[name] {
				t.Errorf("table %s changed", name)
			}
		}
	}
	if n := s.count(`SELECT count(*) FROM fraud_api_reads`) - reads; n != 4 {
		t.Fatalf("fraud_api_reads rows = %d, want 4", n)
	}
	if n := s.count(`SELECT count(*) FROM fraud_api_reads WHERE actor_user_id = $1 AND oauth_app_id = $2
		AND params->>'query' = 'nobody-matches' AND cardinality(subjects) = 0 AND status = 0`, f.ivan.id, f.app.ID); n != 1 {
		t.Fatalf("the search that found nobody isn't audited with its query")
	}
	if n := s.count(`SELECT count(*) FROM fraud_api_reads WHERE path = '/api/admin/v1/user/info' AND status = 404`); n != 1 {
		t.Fatalf("the failed read isn't audited with its status")
	}

	// A server admin sees the investigator's read in the user's audit log.
	if _, err := s.adminKeys.Grant(context.Background(), "fiona"); err != nil {
		t.Fatal(err)
	}
	key, err := s.adminKeys.CreateKey(context.Background(), "fiona", "laptop")
	if err != nil {
		t.Fatal(err)
	}
	target := strings.Replace(s.userInfo(f.orpheus), "user/info", "user/audit_log", 1)
	log := decode[struct {
		Entries []map[string]any `json:"entries"`
	}](t, s.expect(request{target: target, bearer: key.Key}, http.StatusOK)).Entries
	found := false
	for _, e := range log {
		actor, _ := e["actor"].(map[string]any)
		found = found || (e["action"] == "fraud_squad.read" && actor["username"] == "ivan")
	}
	if !found {
		t.Fatalf("orpheus's audit log has no Fraud Squad read by ivan: %v", log)
	}
}

// Fraud Squad access needs every part of the chain: a verified app, an
// approved roster naming the person, and their own consent. A member left
// off the roster can't authorize the scope, an unverified app can't be
// approved, and a token without the scope gets 403 (oauth-7).
func TestFraudSquadAccessIsRefusedWithoutApproval(t *testing.T) {
	s := newServer(t)
	f := newFraudSquad(s)

	// A member who isn't on the roster.
	rita := s.signIn("rita")
	s.setSlackID(rita, "U0RITA00001")
	s.addMember(f.owner, f.app, "rita")
	if loc := s.authorizeRedirect(rita, f.app, "profile fraud_review"); loc.Query().Get("error") != "invalid_scope" {
		t.Fatalf("a member off the roster authorized fraud_review: %s", loc)
	}
	// The investigator's own token for ordinary reads doesn't reach it.
	plain := s.exchange(f.app, s.authorize(f.ivan, f.app, "profile read"))
	s.expect(request{target: s.userInfo(f.orpheus), bearer: plain.AccessToken}, http.StatusForbidden)

	// An unverified app can't be approved.
	draft := s.registerUnverifiedApp(f.owner, "draft")
	s.addMember(f.owner, draft, "ivan")
	id := s.applyForFraudSquad(f.owner, draft, ivanSlackID)
	s.expect(request{method: http.MethodPost, target: "/api/v1/review/fraud-applications/" + id + "/decision",
		browser: s.maker(), body: `{"status": "approved"}`}, http.StatusBadRequest)
	if loc := s.authorizeRedirect(f.ivan, draft, "profile fraud_review"); loc.Query().Get("error") != "invalid_scope" {
		t.Fatalf("an unverified app got fraud_review: %s", loc)
	}
}

// The consent page says what fraud_review really allows: reading any user,
// through the app's server, recorded under the investigator (oauth-6).
func TestFraudReviewConsentSaysWhatItAllows(t *testing.T) {
	s := newServer(t)
	owner, ivan := s.signIn("fiona"), s.signIn("ivan")
	s.setSlackID(ivan, ivanSlackID)
	a := s.registerApp(owner, "terra")
	s.addMember(owner, a, "ivan")
	s.approveFraudSquad(owner, a, ivanSlackID)

	loc := s.authorizeRedirect(ivan, a, "profile fraud_review")
	cr := decode[struct {
		Scopes []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"scopes"`
	}](t, s.expect(request{target: "/api/v1/oauth/requests/" + loc.Query().Get("request"), browser: ivan}, http.StatusOK))
	var said string
	for _, sc := range cr.Scopes {
		if sc.Name == "fraud_review" {
			said = sc.Description
		}
	}
	for _, want := range []string{"any Logbook user", "raw heartbeats with file paths", "app's server", "recorded under your account"} {
		if !strings.Contains(said, want) {
			t.Errorf("fraud_review consent text %q doesn't say %q", said, want)
		}
	}
}
