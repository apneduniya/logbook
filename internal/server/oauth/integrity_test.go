package oauth_test

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi"
	"github.com/apneduniya/logbook/internal/server/httpapi/httpapitest"
	"github.com/apneduniya/logbook/internal/server/oauth"
	"github.com/apneduniya/logbook/internal/server/store/seedtest"
)

// makerSlackID is the one configured maker admin (LOGBOOK_ADMIN_PANEL_SLACK_IDS)
// of the panel's routes in these tests.
const makerSlackID = "U0MAKER0001"

// panel is the maker Admin panel's routes behind a session that carries the
// caller's role and Slack ID, as auth.RequireSession does, with
// makerSlackID configured.
type panel struct {
	*env
	mux *http.ServeMux
	// admin has the admin role; panelist has makerSlackID; alice, bob and
	// carol are ordinary accounts, alice and bob with Slack IDs.
	admin, panelist, alice, bob, carol uuid.UUID
	// links are the review links the integrity inbox shows, by submission.
	links links
}

// links stands in for the submissions service's review links.
type links map[uuid.UUID]string

func (l links) ReviewLinks(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if u, ok := l[id]; ok {
			out[id] = u
		}
	}
	return out, nil
}

func newPanel(t *testing.T) *panel {
	t.Helper()
	p := &panel{env: newEnv(t), mux: http.NewServeMux(), links: links{}}
	oauth.NewHandler(p.svc, p.session, optionalSession, httpapitest.NoLimit, oauth.HandlerOptions{
		Now: p.clock.Now, AdminPanelSlackIDs: []string{makerSlackID}, ReviewLinks: p.links,
	}).Register(p.mux)
	p.admin, p.panelist = p.user("root"), p.user("panelist")
	p.alice, p.bob, p.carol = p.user("alice"), p.user("bob"), p.user("carol")
	p.exec(`UPDATE users SET role = 'admin' WHERE id = $1`, p.admin)
	p.exec(`UPDATE users SET slack_id = $2 WHERE id = $1`, p.panelist, makerSlackID)
	p.exec(`UPDATE users SET slack_id = 'U0ALICE0001' WHERE id = $1`, p.alice)
	p.exec(`UPDATE users SET slack_id = 'U0BOB000001' WHERE id = $1`, p.bob)
	return p
}

// session stands in for auth.RequireSession: the caller named in the test
// header, with the role and Slack ID stored now.
func (p *panel) session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.Header.Get(httpapitest.UserHeader))
		if err != nil {
			httpapi.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "not signed in"})
			return
		}
		u := httpapi.CurrentUser{ID: id, Via: "session"}
		if err := p.st.Pool.QueryRow(r.Context(), `SELECT role, slack_id FROM users WHERE id = $1`, id).Scan(&u.Role, &u.SlackID); err != nil {
			p.t.Errorf("reading the session user: %v", err)
		}
		next.ServeHTTP(w, r.WithContext(httpapi.WithUser(r.Context(), u)))
	})
}

func (p *panel) call(method, target string, user uuid.UUID, body string) *httptest.ResponseRecorder {
	p.t.Helper()
	rec := httptest.NewRecorder()
	r := httpapitest.Request(p.t, method, target, user, body)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	p.mux.ServeHTTP(rec, r)
	return rec
}

func (p *panel) expect(method, target string, user uuid.UUID, body string, want int) *httptest.ResponseRecorder {
	p.t.Helper()
	rec := p.call(method, target, user, body)
	if rec.Code != want {
		p.t.Fatalf("%s %s = %d %s, want %d", method, target, rec.Code, rec.Body, want)
	}
	return rec
}

// report stores an open integrity report about user, with the submission
// it is about.
func (e *env) report(user uuid.UUID, finding string) uuid.UUID {
	e.t.Helper()
	hash := make([]byte, 32)
	_, _ = rand.Read(hash)
	var sub, id uuid.UUID
	if err := e.st.Pool.QueryRow(context.Background(), `INSERT INTO submissions (user_id, project, from_day, to_day, token_hash, token_enc, created_at)
		VALUES ($1, 'app', '2026-11-20', '2026-11-20', $2, '\x00', now()) RETURNING id`, user, hash).Scan(&sub); err != nil {
		e.t.Fatal(err)
	}
	minutes := 0
	if finding == "minute_mismatch" {
		minutes = 3
	}
	if err := e.st.Pool.QueryRow(context.Background(), `INSERT INTO integrity_reports (submission_id, user_id, parts_version, mismatch_minutes, finding, created_at)
		VALUES ($1, $2, 1, $3, $4, now()) RETURNING id`, sub, user, minutes, finding).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) reportStatus(id uuid.UUID) string {
	e.t.Helper()
	var s string
	if err := e.st.Pool.QueryRow(context.Background(), `SELECT status FROM integrity_reports WHERE id = $1`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *env) banned(user uuid.UUID) bool {
	return e.count(`SELECT count(*) FROM users WHERE id = $1 AND banned_at IS NOT NULL`, user) == 1
}

// Every ban and report route answers only maker admins: the admin role or
// a configured Slack ID. Anyone else is refused before anything is read
// or changed, so none of them sees the usernames, Slack IDs and reasons
// the routes return.
func TestIntegrityRoutesNeedThePanel(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	report := p.report(p.carol, "minute_mismatch")
	p.exec(`UPDATE users SET banned_at = now(), ban_reason = 'test' WHERE id = $1`, p.bob)
	routes := []struct{ method, target, body string }{
		{http.MethodGet, "/api/v1/review/integrity-reports", ""},
		{http.MethodPost, "/api/v1/review/integrity-reports/" + report.String() + "/dismiss", `{"note": "fine"}`},
		{http.MethodGet, "/api/v1/review/bans", ""},
		{http.MethodPost, "/api/v1/review/users/ban", `{"username": "carol", "reason": "test"}`},
		{http.MethodPost, "/api/v1/review/users/unban", `{"username": "bob"}`},
	}
	for _, rt := range routes {
		t.Run(rt.method+" "+rt.target, func(t *testing.T) {
			if rec := p.call(rt.method, rt.target, uuid.Nil, rt.body); rec.Code != http.StatusUnauthorized {
				t.Fatalf("signed out = %d %s", rec.Code, rec.Body)
			}
			rec := p.call(rt.method, rt.target, p.alice, rt.body)
			if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "carol") {
				t.Fatalf("an ordinary account = %d %s", rec.Code, rec.Body)
			}
		})
	}
	if p.reportStatus(report) != "open" || p.banned(p.carol) || !p.banned(p.bob) {
		t.Fatal("a refused call changed something")
	}
	// Both kinds of maker admin get through.
	for _, who := range []uuid.UUID{p.admin, p.panelist} {
		reports := decode[map[string][]oauth.IntegrityReport](t, p.expect(http.MethodGet, "/api/v1/review/integrity-reports", who, "", http.StatusOK))["reports"]
		if len(reports) != 1 || reports[0].ID != report || reports[0].Username != "carol" || reports[0].SlackID != "" {
			t.Fatalf("reports = %+v", reports)
		}
		bans := decode[map[string][]oauth.BannedAccount](t, p.expect(http.MethodGet, "/api/v1/review/bans", who, "", http.StatusOK))["accounts"]
		if len(bans) != 1 || bans[0].Username != "bob" || bans[0].BanReason != "test" {
			t.Fatalf("bans = %+v", bans)
		}
	}
}

// A maker admin bans an account by username or by linked Slack ID with a
// reason, and unbans it the same ways. A ban revokes the account's API
// keys, OAuth grants, tokens and unexchanged codes, which an unban doesn't
// restore; each is audited.
func TestBanAndUnban(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	owner := p.user("owner")
	app := p.createApp(owner, "terra")
	tok := p.mustExchange(app, p.codeFor(p.alice, authParams(app, "profile")), "")
	code := p.codeFor(p.alice, authParams(app, "profile"))
	p.exec(`INSERT INTO api_keys (user_id, name, key_hash, key_prefix) VALUES ($1, 'laptop', '\x01', 'lb_x')`, p.alice)

	ban := func(body string, want int) {
		t.Helper()
		p.expect(http.MethodPost, "/api/v1/review/users/ban", p.panelist, body, want)
	}
	unban := func(body string, want int) {
		t.Helper()
		p.expect(http.MethodPost, "/api/v1/review/users/unban", p.panelist, body, want)
	}
	got := decode[map[string]oauth.BannedAccount](t, p.expect(http.MethodPost, "/api/v1/review/users/ban", p.panelist,
		`{"username": "ALICE", "reason": "  Modified client  "}`, http.StatusOK))["account"]
	if got.ID != p.alice || got.Username != "alice" || got.SlackID != "U0ALICE0001" || got.BanReason != "Modified client" || got.BannedAt == nil {
		t.Fatalf("banned = %+v", got)
	}
	if !p.banned(p.alice) {
		t.Fatal("alice isn't banned")
	}
	if n := p.count(`SELECT count(*) FROM api_keys WHERE user_id = $1 AND revoked_at IS NULL`, p.alice); n != 0 {
		t.Fatalf("%d live API keys after the ban", n)
	}
	if n := p.count(`SELECT count(*) FROM oauth_tokens WHERE user_id = $1 AND revoked_at IS NULL`, p.alice); n != 0 {
		t.Fatalf("%d live OAuth tokens after the ban", n)
	}
	if n := p.count(`SELECT count(*) FROM oauth_grants WHERE user_id = $1 AND revoked_at IS NULL`, p.alice); n != 0 {
		t.Fatalf("%d live OAuth grants after the ban", n)
	}
	if rec := p.probe("/probe/profile", tok.AccessToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a banned account's token = %d", rec.Code)
	}
	expectOAuthError(t, p.exchange(app, code, ""), http.StatusBadRequest, "invalid_grant")
	ban(`{"slack_id": "U0ALICE0001", "reason": "again"}`, http.StatusConflict)

	unban(`{"slack_id": "u0alice0001"}`, http.StatusOK)
	if p.banned(p.alice) || p.count(`SELECT count(*) FROM users WHERE id = $1 AND ban_reason = '' AND banned_by IS NULL`, p.alice) != 1 {
		t.Fatal("the unban left the restriction")
	}
	if n := p.count(`SELECT count(*) FROM api_keys WHERE user_id = $1 AND revoked_at IS NULL`, p.alice); n != 0 {
		t.Fatalf("the unban restored %d API keys", n)
	}
	if n := p.count(`SELECT count(*) FROM oauth_grants WHERE user_id = $1 AND revoked_at IS NULL`, p.alice); n != 0 {
		t.Fatalf("the unban restored %d OAuth grants", n)
	}
	unban(`{"username": "alice"}`, http.StatusConflict)

	// By Slack ID, then unbanned by username.
	ban(`{"slack_id": "u0alice0001", "reason": "Second look"}`, http.StatusOK)
	unban(`{"username": "alice"}`, http.StatusOK)

	var gotActions []string
	for _, a := range seedtest.Audit(t, p.st, p.panelist) {
		gotActions = append(gotActions, a.Action)
		if a.SubjectID != p.alice.String() || !strings.Contains(a.Data, `"username": "alice"`) {
			t.Errorf("audit entry = %+v", a)
		}
	}
	if want := "user.ban user.unban user.ban user.unban"; strings.Join(gotActions, " ") != want {
		t.Fatalf("audit = %v, want %s", gotActions, want)
	}
}

// What can't be banned or unbanned, and why.
func TestBanRefusals(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	other := p.report(p.carol, "signed_evidence_mismatch")
	p.expect(http.MethodPost, "/api/v1/review/integrity-reports/"+other.String()+"/dismiss", p.panelist, `{"note": "Corrupt disk"}`, http.StatusOK)
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"no account", `{"reason": "x"}`, http.StatusBadRequest},
		{"two accounts", `{"username": "alice", "slack_id": "U0BOB000001", "reason": "x"}`, http.StatusBadRequest},
		{"a malformed Slack ID", `{"slack_id": "alice", "reason": "x"}`, http.StatusBadRequest},
		{"no reason", `{"username": "alice", "reason": "  "}`, http.StatusBadRequest},
		{"an unknown username", `{"username": "nobody", "reason": "x"}`, http.StatusNotFound},
		{"an unknown Slack ID", `{"slack_id": "U0NOBODY001", "reason": "x"}`, http.StatusNotFound},
		{"an unknown report", `{"report_id": "` + uuid.NewString() + `", "reason": "x"}`, http.StatusNotFound},
		{"a report already dismissed", `{"report_id": "` + other.String() + `", "reason": "x"}`, http.StatusNotFound},
		{"the admin role", `{"username": "root", "reason": "x"}`, http.StatusForbidden},
		{"a configured maker admin", `{"slack_id": "` + makerSlackID + `", "reason": "x"}`, http.StatusForbidden},
		{"a configured maker admin by username", `{"username": "panelist", "reason": "x"}`, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if rec := p.call(http.MethodPost, "/api/v1/review/users/ban", p.admin, tc.body); rec.Code != tc.want {
				t.Fatalf("= %d %s, want %d", rec.Code, rec.Body, tc.want)
			}
		})
	}
	if n := p.count(`SELECT count(*) FROM users WHERE banned_at IS NOT NULL`); n != 0 {
		t.Fatalf("%d accounts banned", n)
	}
	for _, body := range []string{`{}`, `{"report_id": "` + other.String() + `"}`, `{"username": "alice", "slack_id": "U0ALICE0001"}`} {
		p.expect(http.MethodPost, "/api/v1/review/users/unban", p.admin, body, http.StatusBadRequest)
	}
	p.expect(http.MethodPost, "/api/v1/review/users/unban", p.admin, `{"username": "alice"}`, http.StatusConflict)
}

// An account that never linked Slack is banned from its report: the ban
// closes that report and every other open one about the account, and
// leaves other accounts' reports open.
func TestBanFromReport(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	first, second := p.report(p.carol, "minute_mismatch"), p.report(p.carol, "signed_evidence_mismatch")
	others := p.report(p.bob, "minute_mismatch")

	got := decode[map[string]oauth.BannedAccount](t, p.expect(http.MethodPost, "/api/v1/review/users/ban", p.panelist,
		`{"report_id": "`+first.String()+`", "reason": "Replayed minutes differ"}`, http.StatusOK))["account"]
	if got.ID != p.carol || got.SlackID != "" || !p.banned(p.carol) {
		t.Fatalf("banned = %+v", got)
	}
	for _, id := range []uuid.UUID{first, second} {
		if s := p.reportStatus(id); s != "ban_applied" {
			t.Fatalf("carol's report is %s", s)
		}
	}
	if n := p.count(`SELECT count(*) FROM integrity_reports WHERE user_id = $1 AND reviewed_by = $2
		AND reviewer_note = 'Replayed minutes differ' AND reviewed_at IS NOT NULL`, p.carol, p.panelist); n != 2 {
		t.Fatalf("%d reports record the ban", n)
	}
	if p.reportStatus(others) != "open" {
		t.Fatal("bob's report was closed")
	}
	reports := decode[map[string][]oauth.IntegrityReport](t, p.expect(http.MethodGet, "/api/v1/review/integrity-reports", p.panelist, "", http.StatusOK))["reports"]
	if len(reports) != 1 || reports[0].ID != others {
		t.Fatalf("open reports = %+v", reports)
	}
	a := seedtest.Audit(t, p.st, p.panelist)
	if len(a) != 1 || a[0].Action != "user.ban" || !strings.Contains(a[0].Data, first.String()) || !strings.Contains(a[0].Data, `"reports_closed": 2`) {
		t.Fatalf("audit = %+v", a)
	}
	// A closed report can't ban again, and carol is unbanned by username.
	p.expect(http.MethodPost, "/api/v1/review/users/ban", p.panelist, `{"report_id": "`+second.String()+`", "reason": "x"}`, http.StatusNotFound)
	p.expect(http.MethodPost, "/api/v1/review/users/unban", p.panelist, `{"username": "carol"}`, http.StatusOK)
}

// A ban takes the account's lock before it touches the account's reports,
// so the report that names it is read unlocked. If that report is
// dismissed while the ban runs, the ban is refused as for any report that
// isn't open, and changes nothing.
func TestBanFromAReportDismissedMeanwhile(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	ctx := t.Context()
	report, other := p.report(p.carol, "minute_mismatch"), p.report(p.carol, "signed_evidence_mismatch")

	g := p.gateAt(ctx, "BEFORE UPDATE ON users")
	defer g.release()
	banned := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		banned <- p.call(http.MethodPost, "/api/v1/review/users/ban", p.panelist,
			`{"report_id": "`+report.String()+`", "reason": "Replayed minutes differ"}`)
	}()
	g.waiting(1) // the ban read the report, locked carol, and waits to mark her banned
	p.expect(http.MethodPost, "/api/v1/review/integrity-reports/"+report.String()+"/dismiss", p.admin,
		`{"note": "Clock skew on an old laptop"}`, http.StatusOK)
	g.release()
	if rec := <-banned; rec.Code != http.StatusNotFound {
		t.Fatalf("the ban = %d %s, want 404", rec.Code, rec.Body)
	}
	if p.banned(p.carol) || p.reportStatus(report) != "dismissed" || p.reportStatus(other) != "open" {
		t.Fatal("the refused ban changed something")
	}
	if a := seedtest.Audit(t, p.st, p.panelist); len(a) != 0 {
		t.Fatalf("the refused ban was audited: %+v", a)
	}
}

// Dismissing closes one report with a note, audited; it bans no one.
func TestDismissReport(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	report := p.report(p.bob, "minute_mismatch")
	target := "/api/v1/review/integrity-reports/" + report.String() + "/dismiss"
	p.expect(http.MethodPost, target, p.panelist, `{"note": "  "}`, http.StatusBadRequest)
	p.expect(http.MethodPost, "/api/v1/review/integrity-reports/not-a-uuid/dismiss", p.panelist, `{"note": "x"}`, http.StatusNotFound)
	p.expect(http.MethodPost, target, p.panelist, `{"note": "Clock skew on an old laptop"}`, http.StatusOK)
	if p.reportStatus(report) != "dismissed" || p.banned(p.bob) {
		t.Fatal("the dismissal didn't close the report, or banned bob")
	}
	if n := p.count(`SELECT count(*) FROM integrity_reports WHERE id = $1 AND reviewer_note = 'Clock skew on an old laptop' AND reviewed_by = $2`,
		report, p.panelist); n != 1 {
		t.Fatal("the dismissal's note or reviewer wasn't kept")
	}
	p.expect(http.MethodPost, target, p.panelist, `{"note": "again"}`, http.StatusNotFound)
	if a := seedtest.Audit(t, p.st, p.panelist); len(a) != 1 || a[0].Action != "integrity_report.dismiss" || a[0].SubjectID != p.bob.String() {
		t.Fatalf("audit = %+v", a)
	}
}

// A report about a maker admin's own account is the one signal the other
// maker admins get about it, so its subject can't dismiss it: another maker
// admin decides, as for apps and Fraud Squad applications
// (r2-integrity-self-dismiss).
func TestMakerAdminCantDismissTheirOwnReport(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	for _, tc := range []struct {
		name          string
		subject, peer uuid.UUID
	}{
		{"a configured maker admin", p.panelist, p.admin},
		{"an account with the admin role", p.admin, p.panelist},
	} {
		report := p.report(tc.subject, "signed_evidence_mismatch")
		target := "/api/v1/review/integrity-reports/" + report.String() + "/dismiss"
		p.expect(http.MethodPost, target, tc.subject, `{"note": "False positive"}`, http.StatusForbidden)
		if s := p.reportStatus(report); s != "open" {
			t.Fatalf("%s: their own dismissal left the report %s", tc.name, s)
		}
		p.expect(http.MethodPost, target, tc.peer, `{"note": "Checked: a corrupt disk"}`, http.StatusOK)
		if s := p.reportStatus(report); s != "dismissed" {
			t.Fatalf("%s: another maker admin's dismissal left the report %s", tc.name, s)
		}
	}
	if a := seedtest.Audit(t, p.st, p.panelist); len(a) != 1 || a[0].SubjectID != p.admin.String() {
		t.Fatalf("panelist's audit = %+v, want only the dismissal about the admin", a)
	}
}

// submission stores a submission of user's with this status, failure
// reason and packet, as the re-check leaves it, and returns its id.
func (e *env) submission(user uuid.UUID, status, failure, packet string) uuid.UUID {
	e.t.Helper()
	hash := make([]byte, 32)
	_, _ = rand.Read(hash)
	var id uuid.UUID
	if err := e.st.Pool.QueryRow(context.Background(), `INSERT INTO submissions
		(user_id, project, from_day, to_day, status, error, packet, token_hash, token_enc, created_at)
		VALUES ($1, 'terra-bot', '2026-11-18', '2026-11-20', $2, $3, $4::jsonb, $5, '\x00', now()) RETURNING id`,
		user, status, failure, packet, hash).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// reportOn opens an integrity report about submission sub of user's.
func (e *env) reportOn(user, sub uuid.UUID, finding string, minutes int) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	if err := e.st.Pool.QueryRow(context.Background(), `INSERT INTO integrity_reports
		(submission_id, user_id, parts_version, mismatch_minutes, finding, created_at)
		VALUES ($1, $2, 1, $3, $4, now()) RETURNING id`, sub, user, minutes, finding).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// The inbox shows each report with the evidence behind it, so a maker admin
// can judge it before banning: the submission, the minutes that came out
// differently (what the device said and what the server got), the reason a
// failed check gave, and the review link (r2-integrity-panel-no-evidence).
func TestIntegrityInboxShowsTheEvidence(t *testing.T) {
	t.Parallel()
	p := newPanel(t)
	ready := p.submission(p.carol, "ready", "", `{"mismatches": [
		{"minute": "2026-11-19T09:15:00Z", "device": {"label": "you", "credited": 60, "cuts": []},
		 "server": {"label": "idle", "credited": 0, "cuts": ["idle"]}}]}`)
	failed := p.submission(p.bob, "failed", `The evidence from "laptop" doesn't match its signed records.`, "null")
	p.links[ready] = "https://web.test/r/AbCdEfGhIjKlMnOpQrStUv"
	p.reportOn(p.carol, ready, "minute_mismatch", 1)
	p.reportOn(p.bob, failed, "signed_evidence_mismatch", 0)

	reports := decode[map[string][]oauth.IntegrityReport](t, p.expect(http.MethodGet, "/api/v1/review/integrity-reports", p.panelist, "", http.StatusOK))["reports"]
	if len(reports) != 2 {
		t.Fatalf("reports = %+v", reports)
	}
	mismatch, signed := reports[0], reports[1]
	if mismatch.SubmissionID != ready || mismatch.From != "2026-11-18" || mismatch.To != "2026-11-20" ||
		mismatch.SubmissionStatus != "ready" || mismatch.Failure != "" || len(mismatch.Mismatches) != 1 ||
		mismatch.ReviewURL == nil || *mismatch.ReviewURL != p.links[ready] {
		t.Fatalf("minute_mismatch report = %+v", mismatch)
	}
	if m := mismatch.Mismatches[0]; m.Device.Credited != 60 || m.Server.Label != "idle" || m.Server.Credited != 0 ||
		!m.Minute.Equal(time.Date(2026, 11, 19, 9, 15, 0, 0, time.UTC)) {
		t.Fatalf("mismatched minute = %+v", m)
	}
	if signed.SubmissionID != failed || signed.SubmissionStatus != "failed" || !strings.Contains(signed.Failure, `"laptop"`) ||
		signed.Mismatches == nil || len(signed.Mismatches) != 0 || signed.ReviewURL != nil {
		t.Fatalf("signed_evidence_mismatch report = %+v", signed)
	}
}
