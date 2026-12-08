package submissions_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/oauth"
	"github.com/apneduniya/logbook/pkg/submission"
)

// reportRow is a submission's integrity report as stored.
type reportRow struct {
	Finding         string
	MismatchMinutes int
	Status          string
	PartsVersion    int
	Note            string
}

// report reads the integrity report of a submission; ok is false when
// there is none.
func (e *env) report(id uuid.UUID) (r reportRow, ok bool) {
	e.t.Helper()
	err := e.st.Pool.QueryRow(context.Background(), `SELECT finding, mismatch_minutes, status, parts_version, reviewer_note
		FROM integrity_reports WHERE submission_id = $1`, id).Scan(&r.Finding, &r.MismatchMinutes, &r.Status, &r.PartsVersion, &r.Note)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return reportRow{}, false
		}
		e.t.Fatal(err)
	}
	return r, true
}

// A submission whose replayed minutes differ from what the device claimed
// opens one integrity report for maker admins. Checking the same packet
// again never opens it twice or reopens a dismissed one; a new part (a new
// packet version) reopens it.
func TestMismatchOpensAReport(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	// The device claims less than its own log replays to at 09:15.
	w.exec(`UPDATE credited_minutes SET credited = 1 WHERE device_id = $1 AND minute = $2 AND project = 'app' AND credited > 1`,
		w.a.id, at(9, 15))
	created, _ := w.submit("terra")
	w.verify(created.ID)
	if s := w.status(created.ID); s != "ready" {
		t.Fatalf("status = %s", s)
	}
	r, ok := w.report(created.ID)
	if !ok || r.Finding != "minute_mismatch" || r.MismatchMinutes != 1 || r.Status != "open" || r.PartsVersion != 1 {
		t.Fatalf("report = %+v, %v", r, ok)
	}

	again := func() {
		t.Helper()
		w.exec(`UPDATE submissions SET status = 'verifying' WHERE id = $1`, created.ID)
		w.verify(created.ID)
	}
	again()
	if n := w.count(`SELECT count(*) FROM integrity_reports`); n != 1 {
		t.Fatalf("%d reports after checking the same packet again", n)
	}
	w.exec(`UPDATE integrity_reports SET status = 'dismissed', reviewer_note = 'Looked fine', reviewed_at = now() WHERE submission_id = $1`, created.ID)
	again()
	if r, _ := w.report(created.ID); r.Status != "dismissed" {
		t.Fatalf("checking the same packet again reopened the report: %+v", r)
	}

	part := mustJSON(t, submission.Part{DeviceID: w.b.id.String(), Blocks: []submission.Block{}, Minutes: []submission.PartMinute{}})
	w.expect(call{method: http.MethodPost, target: "/api/v1/submissions/" + created.ID.String() + "/parts", user: w.alice,
		body: part, gz: true}, http.StatusAccepted)
	w.verify(created.ID)
	if r, _ := w.report(created.ID); r.Status != "open" || r.PartsVersion != 2 || r.Note != "" || r.MismatchMinutes != 1 {
		t.Fatalf("a new packet version didn't reopen the report: %+v", r)
	}
}

// An honest submission opens no report; a part that doesn't match its
// device's signed records fails the submission and opens one.
func TestSignedEvidenceMismatchOpensAReport(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	honest, _ := w.submit("terra")
	w.verify(honest.ID)
	if _, ok := w.report(honest.ID); ok {
		t.Fatal("an honest submission opened a report")
	}

	body := mustJSON(t, submission.Upload{Project: "app", From: submittedDay, To: submittedDay, Program: "terra",
		Part: w.a.part(t, partOpts{project: "app", tamper: true})})
	tampered := decode[accepted](t, w.create(body, http.StatusAccepted))
	w.verify(tampered.ID)
	r, ok := w.report(tampered.ID)
	if w.status(tampered.ID) != "failed" || !ok || r.Finding != "signed_evidence_mismatch" || r.MismatchMinutes != 0 || r.Status != "open" {
		t.Fatalf("status %s, report = %+v, %v", w.status(tampered.ID), r, ok)
	}
}

// A cap or packet that doesn't recompute fails the submission, but its
// inputs are what the server froze itself, so it is the server's fault:
// it is logged at error level for operators and opens no report about
// the submitter.
func TestRecountFailureIsTheServers(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	created, _ := w.submit("terra")
	w.exec(`UPDATE submission_capped SET seconds = seconds + 1 WHERE submission_id = $1 AND minute = $2`, created.ID, at(9, 30))
	w.verify(created.ID)
	d := decode[detail](t, w.expect(call{target: "/api/v1/me/submissions/" + created.ID.String(), user: w.alice}, http.StatusOK))
	if d.Status != "failed" || d.Error != "The counted time sent with it doesn't add up when Logbook recounts it." {
		t.Fatalf("detail = %+v", d)
	}
	if _, ok := w.report(created.ID); ok {
		t.Fatal("a recount failure opened a report about the submitter")
	}
	logs := w.logs.String()
	if !strings.Contains(logs, "level=ERROR") || !strings.Contains(logs, "recount failed") || !strings.Contains(logs, created.ID.String()) {
		t.Fatalf("the recount failure wasn't logged for operators:\n%s", logs)
	}
}

// A submission still being checked when its submitter is banned opens its
// report after the ban. The report used to wait in the inbox, where banning
// from it could only answer "already banned" and dismissing it recorded a
// dismissal for a banned account. It is now stored closed, as the ban
// closed the account's other reports (r2-integrity-report-after-ban).
func TestReportAboutABannedAccountIsClosed(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.exec(`UPDATE credited_minutes SET credited = 1 WHERE device_id = $1 AND minute = $2 AND project = 'app' AND credited > 1`,
		w.a.id, at(9, 15))
	created, _ := w.submit("terra")
	if _, err := w.oauth.BanUser(context.Background(), w.fiona, oauth.BanTarget{Username: "alice"}, "Modified client", nil); err != nil {
		t.Fatal(err)
	}
	w.verify(created.ID)
	r, ok := w.report(created.ID)
	if !ok || r.Status != "ban_applied" || r.MismatchMinutes != 1 || !strings.Contains(r.Note, "already banned") {
		t.Fatalf("report = %+v, %v; want it closed", r, ok)
	}
	if reports, err := w.oauth.IntegrityReportQueue(context.Background(), w.svc); err != nil || len(reports) != 0 {
		t.Fatalf("inbox = %+v, %v; want it empty", reports, err)
	}
}

// The re-check is about to store its report when a maker admin bans the
// submitter. The report is written under the account's lock, which the ban
// takes too, so the ban waits for it and then closes it with the others;
// before, the ban closed what was open, the report landed after it, and it
// stayed open.
func TestBanWhileTheReCheckOpensAReport(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.exec(`UPDATE credited_minutes SET credited = 1 WHERE device_id = $1 AND minute = $2 AND project = 'app' AND credited > 1`,
		w.a.id, at(9, 15))
	created, _ := w.submit("terra")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	g := w.gateAt(ctx, "BEFORE INSERT ON integrity_reports")
	defer g.release()
	checked := make(chan error, 1)
	go func() { checked <- w.checker.Verify(ctx, created.ID) }()
	g.waiting(1) // the re-check, about to store its report
	banned := make(chan error, 1)
	go func() {
		_, err := w.oauth.BanUser(ctx, w.fiona, oauth.BanTarget{Username: "alice"}, "Modified client", nil)
		banned <- err
	}()
	if err := behind(g, 2, banned); err != nil {
		t.Fatalf("the ban didn't wait for the report: %v", *err)
	}
	g.release()

	if err := <-checked; err != nil {
		t.Fatalf("re-check: %v", err)
	}
	if err := <-banned; err != nil {
		t.Fatalf("ban: %v", err)
	}
	if r, _ := w.report(created.ID); r.Status != "ban_applied" || r.Note != "Modified client" {
		t.Fatalf("report = %+v; want it closed by the ban", r)
	}
}

// The maker Admin panel's integrity inbox links each report to its
// submission's review link, the one the submitter and the program have;
// a withdrawn submission has none (r2-integrity-panel-no-evidence).
func TestReviewLinksForTheInbox(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	live, _ := w.submit("terra")
	gone, _ := w.submit("terra")
	w.expect(call{method: http.MethodDelete, target: "/api/v1/me/submissions/" + gone.ID.String(), user: w.alice}, http.StatusNoContent)
	links, err := w.svc.ReviewLinks(context.Background(), []uuid.UUID{live.ID, gone.ID, uuid.New()})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[live.ID] != live.ReviewURL {
		t.Fatalf("links = %v, want only %s's %s", links, live.ID, live.ReviewURL)
	}
}
