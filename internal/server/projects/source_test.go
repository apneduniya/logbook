package projects_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/ingest"
	"github.com/apneduniya/logbook/internal/server/projects"
	"github.com/apneduniya/logbook/internal/server/store/seedtest"
	"github.com/apneduniya/logbook/pkg/wire"
)

// heartbeatsEvery returns n heartbeats on project, 30 s apart from start.
func heartbeatsEvery(start time.Time, n int, project string) []wire.Heartbeat {
	out := make([]wire.Heartbeat, n)
	for i := range out {
		at := start.Add(time.Duration(i) * 30 * time.Second)
		out[i] = wire.Heartbeat{
			Entity: "/src/" + project + "/main.go", Type: "file", Category: "coding",
			Time: float64(at.Unix()), Project: project, Language: "Go", Editor: "vscode",
		}
	}
	return out
}

// TestProjectsSourceSplit checks hackatime_seconds and logbook_seconds on the
// project list, the project page and the PATCH response: imported minutes
// count as Hackatime's, a minute Logbook received a heartbeat for counts as
// Logbook's even when Hackatime's copy of that heartbeat is imported too,
// and another user's imports never show.
func TestProjectsSourceSplit(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	carol := seedtest.User(t, f.st, "carol", "UTC", true)
	dave := seedtest.User(t, f.st, "dave", "UTC", true)
	clock := func() time.Time { return time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC) }
	svc := ingest.New(f.st, nil, ingest.WithClock(clock))
	add := func(user uuid.UUID, source string, hbs []wire.Heartbeat) {
		t.Helper()
		if _, err := svc.Ingest(ctx, user, hbs, source); err != nil {
			t.Fatal(err)
		}
	}
	day := func(d int) time.Time { return time.Date(2026, 11, d, 9, 0, 0, 0, time.UTC) }

	// Imported history: 21 heartbeats 30 s apart, 600 s (the first credits 0).
	add(carol, ingest.SourceImport, heartbeatsEvery(day(10), 21, "logbook"))
	// Logbook's own heartbeats two days later: 2 minutes for the break, then
	// 10 × 30 s. Hackatime's copies of them arrive with a later import.
	received := heartbeatsEvery(day(12), 11, "logbook")
	add(carol, ingest.SourceEditor, received)
	copies := make([]wire.Heartbeat, len(received))
	for i, h := range received {
		h.Machine = "copied-by-hackatime"
		copies[i] = h
	}
	add(carol, ingest.SourceImport, copies)
	add(carol, ingest.SourceEditor, heartbeatsEvery(day(14), 5, "site"))
	// Dave imports history on a project with the same name.
	add(dave, ingest.SourceImport, heartbeatsEvery(day(10), 11, "logbook"))

	type split struct{ total, hackatime, logbook int64 }
	of := func(p projects.Project) split { return split{p.TotalSeconds, p.HackatimeSeconds, p.LogbookSeconds} }
	carolWant := map[string]split{"logbook": {1020, 600, 420}, "site": {240, 0, 240}}

	list := decode[struct{ Projects []projects.Project }](t, f.do(t, http.MethodGet, "/api/v1/me/projects", carol, "")).Projects
	if len(list) != len(carolWant) {
		t.Fatalf("carol's projects = %+v", list)
	}
	for _, p := range list {
		if got := of(p); got != carolWant[p.Name] {
			t.Errorf("list %s = %+v, want %+v", p.Name, got, carolWant[p.Name])
		}
	}
	for name, want := range carolWant {
		rec := f.do(t, http.MethodGet, "/api/v1/me/projects/"+name, carol, "")
		if got := of(decode[projects.Project](t, rec)); got != want {
			t.Errorf("get %s = %+v, want %+v", name, got, want)
		}
	}
	rec := f.do(t, http.MethodPatch, "/api/v1/me/projects/logbook", carol, `{"archived":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status = %d: %s", rec.Code, rec.Body)
	}
	if got := of(decode[projects.Project](t, rec)); got != carolWant["logbook"] {
		t.Errorf("patch response = %+v, want %+v", got, carolWant["logbook"])
	}

	// Dave sees only his own import under the same name.
	rec = f.do(t, http.MethodGet, "/api/v1/me/projects/logbook", dave, "")
	if got, want := of(decode[projects.Project](t, rec)), (split{300, 300, 0}); got != want {
		t.Errorf("dave's logbook = %+v, want %+v", got, want)
	}

	// Both fields are always present, also when nothing was imported.
	rec = f.do(t, http.MethodGet, "/api/v1/me/projects/site", carol, "")
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["hackatime_seconds"] != float64(0) || raw["logbook_seconds"] != float64(240) {
		t.Errorf("site = %s", rec.Body)
	}
}

// TestProjectsSameHeartbeatsImportedAndReceived checks the split when the
// same heartbeats (same fields) reach Logbook through the Hackatime import
// and directly, in either order: their time is Logbook's.
func TestProjectsSameHeartbeatsImportedAndReceived(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	clock := func() time.Time { return time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC) }
	svc := ingest.New(f.st, nil, ingest.WithClock(clock))
	hbs := heartbeatsEvery(time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC), 21, "logbook")
	for _, tt := range []struct{ name, first, second string }{
		{"importfirst", ingest.SourceImport, ingest.SourceEditor},
		{"receivedfirst", ingest.SourceEditor, ingest.SourceImport},
	} {
		user := seedtest.User(t, f.st, tt.name, "UTC", true)
		for _, source := range []string{tt.first, tt.second} {
			if _, err := svc.Ingest(ctx, user, hbs, source); err != nil {
				t.Fatal(err)
			}
		}
		p := decode[projects.Project](t, f.do(t, http.MethodGet, "/api/v1/me/projects/logbook", user, ""))
		if p.TotalSeconds != 600 || p.HackatimeSeconds != 0 || p.LogbookSeconds != 600 {
			t.Errorf("%s: total %d, hackatime %d, logbook %d; want 600, 0, 600",
				tt.name, p.TotalSeconds, p.HackatimeSeconds, p.LogbookSeconds)
		}
	}
}

// TestProjectsImportedMinutesTheAgentCounted checks that hackatime_seconds
// leaves out imported minutes that the user's devices already count: a
// minute credited to any project, or labelled agent. A minute cut to 0 or
// labelled idle isn't counted, so its imported time stays Hackatime's;
// a minute several rows count is left out once; and another user's agent
// minutes change nothing.
func TestProjectsImportedMinutesTheAgentCounted(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	erin := seedtest.User(t, f.st, "erin", "UTC", true)
	frank := seedtest.User(t, f.st, "frank", "UTC", true)
	clock := func() time.Time { return time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC) }
	svc := ingest.New(f.st, nil, ingest.WithClock(clock))
	at := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	minute := func(n int) time.Time { return at.Add(time.Duration(n) * time.Minute) }
	// A second computer's editor reported 10:00-10:10 to Hackatime only: ten
	// imported minutes of 60 s on bot, for both users.
	for _, user := range []uuid.UUID{erin, frank} {
		if _, err := svc.Ingest(ctx, user, heartbeatsEvery(at, 21, "bot"), ingest.SourceImport); err != nil {
			t.Fatal(err)
		}
	}
	laptop := seedtest.Device(t, f.st, erin, "laptop")
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(0), 3, seedtest.Credited{Project: "bot", Label: "agent"})
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(3), 2, seedtest.Credited{Project: "bot", Seconds: 40})
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(5), 1, seedtest.Credited{Project: "bot", Seconds: 0})
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(6), 1, seedtest.Credited{Project: "bot", Label: "idle"})
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(7), 1, seedtest.Credited{Project: "site", Label: "agent"})
	// Minutes several rows count are still counted once.
	desktop := seedtest.Device(t, f.st, erin, "desktop")
	seedtest.CreditedSpan(t, f.st, erin, desktop, minute(0), 4, seedtest.Credited{Project: "bot", Label: "agent"})
	seedtest.CreditedSpan(t, f.st, erin, laptop, minute(3), 1, seedtest.Credited{Project: "site", Seconds: 20})
	franksDevice := seedtest.Device(t, f.st, frank, "desktop")
	seedtest.CreditedSpan(t, f.st, frank, franksDevice, minute(8), 2, seedtest.Credited{Project: "bot", Label: "agent"})

	type split struct{ total, hackatime, logbook int64 }
	of := func(p projects.Project) split { return split{p.TotalSeconds, p.HackatimeSeconds, p.LogbookSeconds} }
	// 10:00-10:04 and 10:07 are counted; 10:05, 10:06, 10:08 and 10:09 stay imported.
	want := split{600, 240, 360}
	list := decode[struct{ Projects []projects.Project }](t, f.do(t, http.MethodGet, "/api/v1/me/projects", erin, "")).Projects
	i := slices.IndexFunc(list, func(p projects.Project) bool { return p.Name == "bot" })
	if i < 0 || of(list[i]) != want {
		t.Errorf("list = %+v, want bot %+v", list, want)
	}
	if got := of(decode[projects.Project](t, f.do(t, http.MethodGet, "/api/v1/me/projects/bot", erin, ""))); got != want {
		t.Errorf("get bot = %+v, want %+v", got, want)
	}
	// Frank's own agent minutes count for him only: 10:08 and 10:09.
	if got, want := of(decode[projects.Project](t, f.do(t, http.MethodGet, "/api/v1/me/projects/bot", frank, ""))), (split{600, 480, 120}); got != want {
		t.Errorf("frank's bot = %+v, want %+v", got, want)
	}
}

// TestProjectsAISeconds checks ai_seconds: each minute that any device
// labelled agent for the project counts once, a project with only agent
// minutes is listed, and another user's agent minutes never count.
func TestProjectsAISeconds(t *testing.T) {
	f := setup(t)
	base := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	laptop := seedtest.Device(t, f.st, f.a, "laptop")
	desktop := seedtest.Device(t, f.st, f.a, "desktop")
	// 09:00-09:04 on the laptop and 09:03-09:06 on the desktop: 7 minutes.
	seedtest.CreditedSpan(t, f.st, f.a, laptop, base, 5, seedtest.Credited{Label: "agent"})
	seedtest.CreditedSpan(t, f.st, f.a, desktop, base.Add(3*time.Minute), 4, seedtest.Credited{Label: "agent"})
	seedtest.CreditedSpan(t, f.st, f.a, laptop, base.Add(5*time.Hour), 3, seedtest.Credited{Project: "bot", Label: "agent"})
	bobDevice := seedtest.Device(t, f.st, f.b, "bob")
	seedtest.CreditedSpan(t, f.st, f.b, bobDevice, base, 30, seedtest.Credited{Label: "agent"})

	got := decode[struct{ Projects []projects.Project }](t, f.do(t, http.MethodGet, "/api/v1/me/projects", f.a, "")).Projects
	byName := map[string]projects.Project{}
	for _, p := range got {
		byName[p.Name] = p
	}
	if p := byName["logbook"]; p.AISeconds != 420 || p.TotalSeconds != 2400 {
		t.Errorf("logbook = %+v, want ai_seconds 420 beside its raw 2400", p)
	}
	bot := byName["bot"]
	wantLast := base.Add(5*time.Hour + 3*time.Minute)
	if bot.AISeconds != 180 || bot.TotalSeconds != 0 || credited(bot) != int64(0) || bot.LastActivity == nil || !bot.LastActivity.Equal(wantLast) {
		t.Errorf("bot = %+v (credited %v), want ai_seconds 180, last activity %v", bot, credited(bot), wantLast)
	}
	if got[0].Name != "bot" {
		t.Errorf("most recently active first: got %s first", got[0].Name)
	}
	if p := byName["a/b"]; p.AISeconds != 0 {
		t.Errorf("a/b ai_seconds = %d, want 0", p.AISeconds)
	}

	rec := f.do(t, http.MethodGet, "/api/v1/me/projects/logbook", f.b, "")
	if p := decode[projects.Project](t, rec); p.AISeconds != 1800 {
		t.Errorf("bob's logbook ai_seconds = %d, want his own 1800", p.AISeconds)
	}
}
