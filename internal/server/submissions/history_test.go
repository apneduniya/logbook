package submissions_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// history is the review history as the review link and the program's
// one-submission endpoint serve it.
type history struct {
	Prior []struct {
		From           string `json:"from"`
		To             string `json:"to"`
		Status         string `json:"status"`
		CountedSeconds int64  `json:"counted_seconds"`
		Decision       *struct {
			Value           string `json:"value"`
			ApprovedSeconds *int64 `json:"approved_seconds"`
		} `json:"decision"`
		CreatedAt time.Time `json:"created_at"`
	} `json:"prior_submissions"`
	Elsewhere *int `json:"prior_submissions_elsewhere"`
}

// A review lists the submitter's earlier submissions of the project to the
// same program, newest first, with their decisions, and only counts the
// earlier ones to other programs: one program never learns another's name
// or decision (ADR 0023). Withdrawn submissions and those to no program
// don't count, and later ones aren't listed.
func TestReviewHistory(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	summer := w.program(w.mallory, "summer", true)
	next := func(program string) (accepted, string) {
		t.Helper()
		w.clock = w.clock.Add(time.Minute)
		created, token := w.submit(program)
		w.verify(created.ID)
		return created, token
	}
	first, firstToken := next("terra")
	w.decide(w.rita, firstToken, `{"value": "rejected", "reason": "Not this project"}`, http.StatusOK)
	elsewhere, _ := next("summer")
	next("")
	withdrawn, _ := next("summer")
	w.expect(call{method: http.MethodDelete, target: "/api/v1/me/submissions/" + withdrawn.ID.String(), user: w.alice}, http.StatusNoContent)
	current, token := next("terra")
	next("summer") // later: not listed anywhere above

	body := w.expect(call{target: "/api/v1/review/" + token}, http.StatusOK)
	h := decode[history](t, body)
	if len(h.Prior) != 1 || h.Elsewhere == nil || *h.Elsewhere != 1 {
		t.Fatalf("history = %s", body)
	}
	p := h.Prior[0]
	if p.From != submittedDay || p.To != submittedDay || p.Status != "ready" || p.Decision == nil ||
		p.Decision.Value != "rejected" || p.Decision.ApprovedSeconds != nil || p.CountedSeconds != w.counted(first.ID) {
		t.Fatalf("prior = %+v", p)
	}
	for _, hidden := range []string{"summer", "Summer", "Not this project", "rita", first.ID.String(), elsewhere.ID.String(), firstToken} {
		if strings.Contains(string(body), hidden) {
			t.Errorf("the review link shows %q", hidden)
		}
	}

	// The program's own token reads the same history.
	one := decode[history](t, w.expect(call{target: "/api/v1/submissions/" + current.ID.String(), app: w.terra}, http.StatusOK))
	if len(one.Prior) != 1 || *one.Elsewhere != 1 {
		t.Fatalf("the program API's history = %+v", one)
	}
	// Another program sees its own: summer's latest has two earlier
	// submissions to it (one withdrawn, so one) and terra's two elsewhere.
	inbox := decode[map[string][]detail](t, w.expect(call{target: "/api/v1/submissions?limit=1", app: summer}, http.StatusOK))["submissions"]
	latest := decode[history](t, w.expect(call{target: "/api/v1/submissions/" + inbox[0].ID.String(), app: summer}, http.StatusOK))
	if len(latest.Prior) != 1 || latest.Prior[0].Decision != nil || *latest.Elsewhere != 2 {
		t.Fatalf("summer's history = %+v", latest)
	}

	// The first submission has none, said as [] and 0, not left out.
	if b := string(w.expect(call{target: "/api/v1/review/" + firstToken}, http.StatusOK)); !strings.Contains(b, `"prior_submissions":[]`) ||
		!strings.Contains(b, `"prior_submissions_elsewhere":0`) {
		t.Fatalf("first review = %s", b)
	}
	// Lists, the submitter's own view and a submission still verifying
	// carry no history.
	for _, c := range []call{
		{target: "/api/v1/submissions", app: w.terra},
		{target: "/api/v1/me/apps/" + w.terra.String() + "/submissions", user: w.fiona},
		{target: "/api/v1/me/submissions/" + current.ID.String(), user: w.alice},
	} {
		if b := string(w.expect(c, http.StatusOK)); strings.Contains(b, "prior_submissions") {
			t.Errorf("%s carries history: %s", c.target, b)
		}
	}
	w.clock = w.clock.Add(time.Minute)
	_, verifying := w.submit("terra")
	if b := string(w.expect(call{target: "/api/v1/review/" + verifying}, http.StatusAccepted)); strings.Contains(b, "prior_submissions") {
		t.Fatalf("a verifying review carries history: %s", b)
	}
}
