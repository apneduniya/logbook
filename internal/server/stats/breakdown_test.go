package stats

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi/httpapitest"
	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/seedtest"
	"github.com/apneduniya/logbook/internal/server/store/storetest"
)

// setOS sets the operating system of userID's rollup rows for project.
func setOS(t *testing.T, st *store.Store, userID uuid.UUID, project, os string) {
	t.Helper()
	if _, err := st.Pool.Exec(context.Background(),
		`UPDATE user_minutes SET operating_system = $3 WHERE user_id = $1 AND project = $2`, userID, project, os); err != nil {
		t.Fatal(err)
	}
}

// setHarness sets the AI tool of a device's agent minutes for project.
func setHarness(t *testing.T, st *store.Store, deviceID uuid.UUID, project, harness string) {
	t.Helper()
	if _, err := st.Pool.Exec(context.Background(),
		`UPDATE credited_minutes SET ai_harness = $3 WHERE device_id = $1 AND project = $2 AND label = 'agent'`,
		deviceID, project, harness); err != nil {
		t.Fatal(err)
	}
}

// TestSummaryBreakdownsAndAgentTime pins the summary's operating systems,
// coding rhythm, agent time per project, day and AI tool, and the project
// order, and that none of them include another user's data.
func TestSummaryBreakdownsAndAgentTime(t *testing.T) {
	st := storetest.New(t)
	ctx := context.Background()
	kol := loc(t, "Asia/Kolkata")
	alice := seedtest.User(t, st, "alice", "Asia/Kolkata", true)
	bob := seedtest.User(t, st, "bob", "Asia/Kolkata", true)
	monday := mustDate(t, "2026-11-16")
	at := func(d Date, hour, minute int) time.Time {
		return d.Start(kol).Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	}
	tuesday := monday.AddDays(1)

	// Raw time: Monday 09:00 IST on Linux, Tuesday 10:00 on macOS in
	// Cursor, Tuesday 11:00 with no operating system.
	seedtest.Span(t, st, alice, at(monday, 9, 0), 10, seedtest.Minute{Project: "logbook"})
	seedtest.Span(t, st, alice, at(tuesday, 10, 0), 5, seedtest.Minute{Project: "site", Editor: "cursor"})
	seedtest.Span(t, st, alice, at(tuesday, 11, 0), 2, seedtest.Minute{Project: "notes", Editor: "zed"})
	setOS(t, st, alice, "logbook", "linux")
	setOS(t, st, alice, "site", "macos")
	// Agent time: 3 minutes of Codex on logbook, 10 minutes of the Cursor
	// agent on bot (with no raw time), and credited time on site.
	laptop := seedtest.Device(t, st, alice, "laptop")
	seedtest.CreditedSpan(t, st, alice, laptop, at(monday, 9, 0), 3, seedtest.Credited{Project: "logbook", Label: "agent"})
	seedtest.CreditedSpan(t, st, alice, laptop, at(tuesday, 12, 0), 10, seedtest.Credited{Project: "bot", Label: "agent"})
	seedtest.CreditedSpan(t, st, alice, laptop, at(tuesday, 10, 0), 5, seedtest.Credited{Project: "site", Seconds: 60})
	setHarness(t, st, laptop, "logbook", "codex")
	setHarness(t, st, laptop, "bot", "cursor")
	// Bob's data at the same times never shows up for Alice.
	seedtest.Span(t, st, bob, at(monday, 9, 0), 30, seedtest.Minute{Project: "logbook", Editor: "neovim"})
	setOS(t, st, bob, "logbook", "windows")
	bobs := seedtest.Device(t, st, bob, "bob")
	seedtest.CreditedSpan(t, st, bob, bobs, at(monday, 9, 0), 30, seedtest.Credited{Project: "logbook", Label: "agent"})
	setHarness(t, st, bobs, "logbook", "claude-code")

	svc := NewService(st)
	sum, err := svc.Summary(ctx, alice, monday.Start(kol), tuesday.AddDays(1).Start(kol), kol, Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Item{{"linux", 600}, {"macos", 300}, {"Unknown", 120}}; !equalItems(sum.OperatingSystems, want) {
		t.Errorf("OperatingSystems = %+v, want %+v", sum.OperatingSystems, want)
	}
	// Editors stay raw time; agent time per AI tool is listed apart, even
	// when a tool has an editor's name.
	if want := []Item{{"vscode", 600}, {"cursor", 300}, {"zed", 120}}; !equalItems(sum.Editors, want) {
		t.Errorf("Editors = %+v, want %+v", sum.Editors, want)
	}
	if want := []Item{{"cursor", 600}, {"codex", 180}}; !equalItems(sum.AIEditors, want) {
		t.Errorf("AIEditors = %+v, want %+v", sum.AIEditors, want)
	}

	// Projects by the larger of raw and credited time, plus agent time:
	// logbook 600 + 180, bot 0 + 600, site 300, notes 120.
	wantProjects := []struct {
		name                  string
		seconds, ai, credited int64
	}{
		{"logbook", 600, 180, 0},
		{"bot", 0, 600, 0},
		{"site", 300, 0, 300},
		{"notes", 120, 0, 0},
	}
	if len(sum.Projects) != len(wantProjects) {
		t.Fatalf("Projects = %+v", sum.Projects)
	}
	for i, w := range wantProjects {
		p := sum.Projects[i]
		if p.Name != w.name || p.Seconds != w.seconds || p.AISeconds != w.ai || val(p.CreditedSeconds) != w.credited {
			t.Errorf("Projects[%d] = %+v (credited %v), want %+v", i, p, val(p.CreditedSeconds), w)
		}
	}

	wantDays := []Day{
		{Date: "2026-11-16", Seconds: 600, CreditedSeconds: i64(0), AISeconds: 180},
		{Date: "2026-11-17", Seconds: 420, CreditedSeconds: i64(300), AISeconds: 600},
	}
	for i, w := range wantDays {
		d := sum.Days[i]
		if d.Date != w.Date || d.Seconds != w.Seconds || val(d.CreditedSeconds) != val(w.CreditedSeconds) || d.AISeconds != w.AISeconds {
			t.Errorf("Days[%d] = %+v, want %+v", i, d, w)
		}
	}

	// All 168 weekday hours, Monday first, in the user's time zone.
	if len(sum.CodingRhythm) != 7*24 {
		t.Fatalf("CodingRhythm has %d buckets, want 168", len(sum.CodingRhythm))
	}
	wantRhythm := map[[2]int]int64{{0, 9}: 600, {1, 10}: 300, {1, 11}: 120}
	var total int64
	for i, b := range sum.CodingRhythm {
		if b.Weekday != i/24 || b.Hour != i%24 {
			t.Fatalf("CodingRhythm[%d] = %+v, out of order", i, b)
		}
		if b.Seconds != wantRhythm[[2]int{b.Weekday, b.Hour}] {
			t.Errorf("CodingRhythm weekday %d hour %d = %d, want %d", b.Weekday, b.Hour, b.Seconds, wantRhythm[[2]int{b.Weekday, b.Hour}])
		}
		total += b.Seconds
	}
	if total != sum.TotalSeconds {
		t.Errorf("CodingRhythm adds up to %d, total is %d", total, sum.TotalSeconds)
	}

	// A project filter narrows agent time too.
	bot := "bot"
	filtered, err := svc.Summary(ctx, alice, monday.Start(kol), tuesday.AddDays(1).Start(kol), kol, Filter{Project: &bot})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Item{{"cursor", 600}}; !equalItems(filtered.AIEditors, want) || len(filtered.OperatingSystems) != 0 {
		t.Errorf("filtered AIEditors = %+v, OperatingSystems = %+v", filtered.AIEditors, filtered.OperatingSystems)
	}
}

// The JSON shape: ai_editors is an empty list, not null, for a user without
// a device, and coding_rhythm always has all 168 buckets.
func TestHandlerSummaryLists(t *testing.T) {
	st := storetest.New(t)
	u := seedtest.User(t, st, "alice", "UTC", true)
	seedtest.Span(t, st, u, utc(2026, 11, 16, 9, 0), 5, seedtest.Minute{}) // a Monday
	mux := http.NewServeMux()
	NewHandler(NewService(st), httpapitest.StubSession).Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httpapitest.Request(t, http.MethodGet, "/api/v1/me/summary?start=2026-11-16&end=2026-11-16", u, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body struct {
		AIEditors        []Item         `json:"ai_editors"`
		OperatingSystems []Item         `json:"operating_systems"`
		CodingRhythm     []RhythmBucket `json:"coding_rhythm"`
	}
	raw := rec.Body.Bytes()
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["ai_editors"]) != "[]" {
		t.Errorf("ai_editors = %s, want []", fields["ai_editors"])
	}
	if want := []Item{{"Unknown", 300}}; !equalItems(body.OperatingSystems, want) {
		t.Errorf("operating_systems = %+v, want %+v", body.OperatingSystems, want)
	}
	if len(body.CodingRhythm) != 168 || body.CodingRhythm[9].Seconds != 300 {
		t.Errorf("coding_rhythm = %d buckets, Monday 09:00 %+v", len(body.CodingRhythm), body.CodingRhythm[9])
	}
}
