package submissions_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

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
