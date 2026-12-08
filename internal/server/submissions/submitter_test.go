package submissions_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// checkByToken asks, as user, whether the submission of a review link is
// the account body names.
func (w *world) checkByToken(user uuid.UUID, token, body string, want int) []byte {
	w.t.Helper()
	return w.expect(call{method: http.MethodPost, target: "/api/v1/review/" + token + "/submitter-check", user: user,
		body: []byte(body)}, want)
}

// checkByID asks, as app's client-credentials token, the same of one of its
// submissions.
func (w *world) checkByID(app uuid.UUID, id, body string, want int) []byte {
	w.t.Helper()
	return w.expect(call{method: http.MethodPost, target: "/api/v1/submissions/" + id + "/submitter-check", app: app,
		body: []byte(body)}, want)
}

func match(t *testing.T, b []byte) bool {
	t.Helper()
	m, ok := decode[map[string]bool](t, b)["match"]
	if !ok {
		t.Fatalf("no match in %s", b)
	}
	return m
}

// A program's members, on the review link, and its own client token, by
// id, can check whether a submission is a given username's or Slack ID's,
// and hear only yes or no. Nobody else can ask, and every check is
// audited with what was asked.
func TestSubmitterCheck(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	other := w.program(w.mallory, "other", true)
	created, token := w.submit("terra")
	w.verify(created.ID)
	id := created.ID.String()

	// Before alice links Slack, no Slack ID is hers.
	if match(t, w.checkByToken(w.rita, token, `{"slack_id": "U0ALICE0001"}`, http.StatusOK)) {
		t.Fatal("an account without a Slack ID matched one")
	}
	w.exec(`UPDATE users SET slack_id = 'U0ALICE0001' WHERE id = $1`, w.alice)
	w.exec(`UPDATE users SET slack_id = 'U0BOB000001' WHERE id = $1`, w.bob)
	for body, want := range map[string]bool{
		`{"username": "alice"}`:                       true,
		`{"username": " ALICE "}`:                     true,
		`{"username": "bob"}`:                         false,
		`{"username": "nobody"}`:                      false,
		`{"slack_id": "U0ALICE0001"}`:                 true,
		`{"slack_id": "u0alice0001"}`:                 true,
		`{"slack_id": "U0BOB000001"}`:                 false,
		`{"username": "", "slack_id": "U0ALICE0001"}`: true,
	} {
		for _, member := range []uuid.UUID{w.fiona, w.rita} {
			if got := match(t, w.checkByToken(member, token, body, http.StatusOK)); got != want {
				t.Errorf("member %v asks %s: match = %v, want %v", member, body, got, want)
			}
		}
		if got := match(t, w.checkByID(w.terra, id, body, http.StatusOK)); got != want {
			t.Errorf("the program token asks %s: match = %v, want %v", body, got, want)
		}
	}

	// Malformed questions answer nothing.
	for _, body := range []string{`{}`, `{"username": "alice", "slack_id": "U0ALICE0001"}`, `{"username": "a b"}`,
		`{"slack_id": "alice"}`, `{"username": "alice"`} {
		w.checkByToken(w.rita, token, body, http.StatusBadRequest)
		w.checkByID(w.terra, id, body, http.StatusBadRequest)
	}
	// Only the program's members and its own token may ask: not another
	// program's owner, not the submitter, not a stranger, not signed out.
	for _, u := range []uuid.UUID{w.mallory, w.alice, w.bob} {
		w.checkByToken(u, token, `{"username": "alice"}`, http.StatusForbidden)
	}
	w.checkByToken(uuid.Nil, token, `{"username": "alice"}`, http.StatusUnauthorized)
	w.checkByToken(w.rita, strings.Repeat("A", len(token)), `{"username": "alice"}`, http.StatusNotFound)
	w.checkByID(other, id, `{"username": "alice"}`, http.StatusNotFound)
	w.checkByID(w.terra, "not-a-uuid", `{"username": "alice"}`, http.StatusNotFound)
	w.expect(call{method: http.MethodPost, target: "/api/v1/submissions/" + id + "/submitter-check", body: []byte(`{"username": "alice"}`)},
		http.StatusUnauthorized)

	// A submission with no program takes no checks; a withdrawn one's link
	// is gone, as for every other call on it.
	created, noProgram := w.submit("")
	w.verify(created.ID)
	w.checkByToken(w.rita, noProgram, `{"username": "alice"}`, http.StatusForbidden)
	created, gone := w.submit("terra")
	w.expect(call{method: http.MethodDelete, target: "/api/v1/me/submissions/" + created.ID.String(), user: w.alice}, http.StatusNoContent)
	w.checkByToken(w.rita, gone, `{"username": "alice"}`, http.StatusGone)

	// Audited: who asked (a member, or the program's token), what, and the
	// answer.
	var checks int
	for _, a := range w.audit(w.rita) {
		if a.Action == "submission.submitter_check" {
			checks++
			if a.SubjectID != id || !strings.Contains(a.Data, `"via": "member"`) {
				t.Fatalf("rita's audit entry = %+v", a)
			}
		}
	}
	if checks != 9 {
		t.Fatalf("rita has %d audited checks, want 9", checks)
	}
	if n := w.count(`SELECT count(*) FROM audit_log WHERE action = 'submission.submitter_check' AND actor_user_id IS NULL
		AND subject_id = $1 AND data->>'via' = 'program token' AND data->>'program_id' = $2`, id, w.terra.String()); n != 8 {
		t.Fatalf("%d audited checks by the program token, want 8", n)
	}
	if n := w.count(`SELECT count(*) FROM audit_log WHERE action = 'submission.submitter_check'
		AND lower(data->>'username') = 'alice' AND (data->>'match')::boolean`); n != 6 {
		t.Fatalf("%d audited matches for alice, want 6", n)
	}
}

// Checks are limited to a burst of 120 per member and per program app,
// whichever token the app uses: an app can mint new tokens at will.
func TestSubmitterCheckRateLimit(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	created, token := w.submit("terra")
	w.verify(created.ID)
	id := created.ID.String()
	byToken := call{method: http.MethodPost, target: "/api/v1/review/" + token + "/submitter-check", user: w.rita,
		body: []byte(`{"username": "alice"}`)}
	byID := func() call {
		return call{method: http.MethodPost, target: "/api/v1/submissions/" + id + "/submitter-check", app: w.terra,
			token: uuid.New(), body: []byte(`{"username": "bob"}`)}
	}
	for range 120 {
		w.expect(byToken, http.StatusOK)
		w.expect(byID(), http.StatusOK)
	}
	for _, c := range []call{byToken, byID()} {
		rec := w.do(c)
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
			t.Fatalf("check 121 at %s = %d %s", c.target, rec.Code, rec.Body)
		}
	}
	// Another member has a budget of their own.
	w.checkByToken(w.fiona, token, `{"username": "alice"}`, http.StatusOK)
}
