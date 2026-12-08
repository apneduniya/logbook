package ingest_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/ingest"
	"github.com/apneduniya/logbook/internal/server/ingest/rollup"
	"github.com/apneduniya/logbook/pkg/wire"
)

// base is a day before now, so random timelines stay in the past.
var base = time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)

func TestIngestDeduplicatesResentBatches(t *testing.T) {
	svc, st, pub := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	batch := randomTimeline(rand.New(rand.NewPCG(1, 1)), base, 50)

	n, err := svc.Ingest(ctx, user, batch, ingest.SourceEditor)
	if err != nil || n != 50 {
		t.Fatalf("first Ingest() = %d, %v; want 50, nil", n, err)
	}
	before := minutesOf(t, st, user)

	// Resend the whole batch, plus an in-batch repeat.
	n, err = svc.Ingest(ctx, user, append(slices.Clone(batch), batch[0]), ingest.SourceEditor)
	if err != nil || n != 0 {
		t.Fatalf("resent Ingest() = %d, %v; want 0, nil", n, err)
	}
	if got := countRows(t, st, "SELECT count(*) FROM heartbeats WHERE user_id = $1", user); got != 50 {
		t.Fatalf("heartbeats stored = %d, want 50", got)
	}
	if after := minutesOf(t, st, user); !reflect.DeepEqual(before, after) {
		t.Fatal("resending a batch changed the rollups")
	}
	if calls := pub.Calls(); len(calls) != 1 {
		t.Fatalf("publisher called %d times, want 1 (duplicates change nothing)", len(calls))
	}
}

func TestIngestOutOfOrderMatchesInOrder(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()

	for seed := range uint64(5) {
		rng := rand.New(rand.NewPCG(seed, 99))
		timeline := randomTimeline(rng, base, 300)

		inOrder := newUser(t, st, "UTC")
		for chunk := range slices.Chunk(timeline, wire.MaxBulkHeartbeats) {
			if _, err := svc.Ingest(ctx, inOrder, chunk, ingest.SourceEditor); err != nil {
				t.Fatal(err)
			}
		}

		shuffled := slices.Clone(timeline)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		outOfOrder := newUser(t, st, "UTC")
		for len(shuffled) > 0 {
			n := min(len(shuffled), 1+rng.IntN(wire.MaxBulkHeartbeats))
			if _, err := svc.Ingest(ctx, outOfOrder, shuffled[:n], ingest.SourceImport); err != nil {
				t.Fatal(err)
			}
			shuffled = shuffled[n:]
		}

		for _, u := range []uuid.UUID{inOrder, outOfOrder} {
			if n := countRows(t, st, "SELECT count(*) FROM heartbeats WHERE user_id = $1", u); n != len(timeline) {
				t.Fatalf("seed %d: stored %d heartbeats, want %d", seed, n, len(timeline))
			}
		}
		want := expectedMinutes(timeline, false)
		if got := minutesOf(t, st, inOrder); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: in-order rollups differ from a full recompute", seed)
		}
		if got := minutesOf(t, st, outOfOrder); !reflect.DeepEqual(got, expectedMinutes(timeline, true)) {
			t.Fatalf("seed %d: out-of-order rollups differ from in-order ones", seed)
		}
		assertMinuteCap(t, want)
	}
}

func TestIngestConcurrentBatchesForOneUser(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	timeline := randomTimeline(rand.New(rand.NewPCG(3, 3)), base, 400)

	// Interleave so every batch touches every other batch's windows.
	batches := make([][]wire.Heartbeat, 8)
	for i, h := range timeline {
		batches[i%len(batches)] = append(batches[i%len(batches)], h)
	}
	var wg sync.WaitGroup
	errs := make(chan error, len(batches))
	for _, b := range batches {
		wg.Go(func() {
			if _, err := svc.Ingest(ctx, user, b, ingest.SourceEditor); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if got, want := minutesOf(t, st, user), expectedMinutes(timeline, false); !reflect.DeepEqual(got, want) {
		t.Fatal("concurrent batches produced different rollups from a full recompute")
	}
}

func TestIngestRollupRules(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	m := func(d time.Duration) time.Time { return base.Add(d) }
	hbs := []wire.Heartbeat{
		// Hackatime's rule: each heartbeat is credited min(gap since the
		// previous one, 2m) for its own project, just before it.
		beat(m(50*time.Second), "alpha"),  // first ever: 0
		beat(m(80*time.Second), ""),       // 30s Unknown, split 10s / 20s across 09:00 and 09:01
		beat(m(180*time.Second), "alpha"), // 100s alpha: 40s in 09:01, 60s in 09:02
		beat(m(480*time.Second), "alpha"), // gap 5m: 2m alpha in 09:06 and 09:07
	}
	if _, err := svc.Ingest(ctx, user, hbs, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	row := func(d time.Duration, project string, sec int16) minuteRow {
		return minuteRow{
			Minute: m(d), Project: project, Language: "Go", Editor: "vscode", OperatingSystem: "Unknown",
			Category: "coding", Label: "you", Seconds: sec,
		}
	}
	want := []minuteRow{
		row(0, "Unknown", 10),
		row(time.Minute, "Unknown", 20),
		row(time.Minute, "alpha", 40),
		row(2*time.Minute, "alpha", 60),
		row(6*time.Minute, "alpha", 60),
		row(7*time.Minute, "alpha", 60),
	}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("user_minutes =\n%+v\nwant\n%+v", got, want)
	}
}

func TestIngestReportsInvalidItemsWithoutFailingTheBatch(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	neg := -1
	noEntity := beat(base.Add(time.Second), "alpha")
	noEntity.Entity = " "
	future := beat(now.Add(2*time.Hour), "alpha")
	badLine := beat(base.Add(3*time.Second), "alpha")
	badLine.Lineno = &neg
	nul := beat(base.Add(4*time.Second), "al\x00pha")
	// wakatime-cli sends line changes as net deltas, negative when an edit
	// removes lines; they are valid.
	removed, humanRemoved := -5, -3
	shrink := beat(base.Add(5*time.Second), "alpha")
	shrink.AILineChanges, shrink.HumanLineChanges = &removed, &humanRemoved

	res, err := svc.IngestBatch(ctx, user, []wire.Heartbeat{
		beat(base, "alpha"), noEntity, future, badLine, nul, shrink,
	}, ingest.SourceEditor, ingest.Client{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Inserted != 3 {
		t.Fatalf("Inserted = %d, want 3", res.Inserted)
	}
	for i, wantErr := range []bool{false, true, true, true, false, false} {
		item := res.Items[i]
		if gotErr := item.Err != nil; gotErr != wantErr {
			t.Fatalf("item %d err = %v, want error %v", i, item.Err, wantErr)
		}
		if item.Err != nil && !errors.Is(item.Err, wire.ErrInvalidHeartbeat) {
			t.Fatalf("item %d err = %v, want wire.ErrInvalidHeartbeat", i, item.Err)
		}
		if (item.ID == "") != wantErr {
			t.Fatalf("item %d ID = %q", i, item.ID)
		}
	}
	if got := res.Items[4].Heartbeat.Project; got != "alpha" {
		t.Fatalf("NUL byte not stripped: project %q", got)
	}
}

func TestIngestRejectsUnknownSource(t *testing.T) {
	svc, st, _ := newService(t)
	user := newUser(t, st, "UTC")
	_, err := svc.Ingest(context.Background(), user, []wire.Heartbeat{beat(base, "a")}, "browser")
	if !errors.Is(err, ingest.ErrInvalidSource) {
		t.Fatalf("Ingest() err = %v, want ErrInvalidSource", err)
	}
}

func TestIngestCreatesProjects(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	other := newUser(t, st, "UTC")
	hbs := []wire.Heartbeat{beat(base, "alpha"), beat(base.Add(time.Second), "beta"), beat(base.Add(2*time.Second), " \tbeta\n"), beat(base.Add(3*time.Second), "")}
	if _, err := svc.Ingest(ctx, user, hbs, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	rows, err := st.Pool.Query(ctx, "SELECT name FROM projects WHERE user_id = $1 ORDER BY name", user)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	rows.Close()
	if !reflect.DeepEqual(names, []string{"alpha", "beta"}) {
		t.Fatalf("projects = %v, want [alpha beta]", names)
	}
	if n := countRows(t, st, "SELECT count(*) FROM projects WHERE user_id = $1", other); n != 0 {
		t.Fatalf("other user has %d projects", n)
	}
}

func TestIngestNeverTouchesAnotherUsersRollups(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	alice, bob := newUser(t, st, "UTC"), newUser(t, st, "UTC")
	aliceBeats := randomTimeline(rand.New(rand.NewPCG(5, 5)), base, 100)
	if _, err := svc.Ingest(ctx, alice, aliceBeats, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	before := minutesOf(t, st, alice)

	// Bob's heartbeats interleave Alice's exactly in time, including one
	// identical to hers (same fields, so the same fields_hash and time).
	bobBeats := randomTimeline(rand.New(rand.NewPCG(6, 6)), base, 100)
	bobBeats = append(bobBeats, aliceBeats[10])
	n, err := svc.Ingest(ctx, bob, bobBeats, ingest.SourceEditor)
	if err != nil || n != 101 {
		t.Fatalf("bob Ingest() = %d, %v; want 101 (dedup is per user)", n, err)
	}
	if after := minutesOf(t, st, alice); !reflect.DeepEqual(before, after) {
		t.Fatal("another user's heartbeats changed this user's rollups")
	}
	if got, want := minutesOf(t, st, bob), expectedMinutes(bobBeats, false); !reflect.DeepEqual(got, want) {
		t.Fatal("bob's rollups include data that isn't his")
	}
}

func TestIngestPublishesChangedRange(t *testing.T) {
	svc, st, pub := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	first, last := base.Add(30*time.Second), base.Add(3*time.Hour)

	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{beat(last, "a"), beat(first, "a")}, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	want := []published{{UserID: user, From: base.Add(-2 * time.Minute), To: base.Add(3*time.Hour + 3*time.Minute)}}
	if got := pub.Calls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("MinutesChanged calls = %+v, want %+v", got, want)
	}

	// Nothing new: no event.
	invalid := beat(base, "a")
	invalid.Entity = ""
	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{beat(first, "a"), invalid}, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	if got := pub.Calls(); len(got) != 1 {
		t.Fatalf("MinutesChanged called %d times, want 1", len(got))
	}
}

func TestIngestWithoutPublisher(t *testing.T) {
	_, st, _ := newService(t)
	svc := ingest.New(st, nil, ingest.WithClock(clock))
	user := newUser(t, st, "UTC")
	if n, err := svc.Ingest(context.Background(), user, []wire.Heartbeat{beat(base, "a")}, ingest.SourceAgent); err != nil || n != 1 {
		t.Fatalf("Ingest() = %d, %v", n, err)
	}
}

func BenchmarkIngest100(b *testing.B) {
	svc, st, _ := newService(b)
	ctx := context.Background()
	user := newUser(b, st, "UTC")
	rng := rand.New(rand.NewPCG(9, 9))
	origin := now.Add(-300 * 24 * time.Hour)
	start := origin
	b.ReportAllocs()
	for b.Loop() {
		batch := randomTimeline(rng, start, wire.MaxBulkHeartbeats)
		start = batch[len(batch)-1].Timestamp()
		if start.After(now.Add(-24 * time.Hour)) {
			start = origin // wrap: later batches become duplicates of earlier ones
		}
		if _, err := svc.Ingest(ctx, user, batch, ingest.SourceEditor); err != nil {
			b.Fatal(err)
		}
	}
}

// expectedMinutes is a full recompute of hbs, all imported or none, with the
// pure rollup package. hbs must have distinct times.
func expectedMinutes(hbs []wire.Heartbeat, imported bool) []minuteRow {
	rhbs := make([]rollup.Heartbeat, len(hbs))
	for i, h := range hbs {
		rhbs[i] = rollup.Heartbeat{
			Time: h.Timestamp(),
			Key: rollup.Key{
				Project: h.Project, Language: h.Language, Editor: h.Editor,
				OperatingSystem: h.OperatingSystem, Category: h.Category,
			},
			Imported: imported,
		}
	}
	slices.SortFunc(rhbs, func(a, b rollup.Heartbeat) int { return a.Time.Compare(b.Time) })
	all := []rollup.Range{{Start: rhbs[0].Time.Add(-time.Hour), End: rhbs[len(rhbs)-1].Time.Add(time.Hour)}}
	var out []minuteRow
	for _, r := range rollup.Compute(rhbs, all) {
		out = append(out, minuteRow{
			Minute: r.Minute, Project: r.Key.Project, Language: r.Key.Language, Editor: r.Key.Editor,
			OperatingSystem: r.Key.OperatingSystem, Category: r.Key.Category, Label: "you",
			Seconds: r.Seconds, Imported: r.Imported,
		})
	}
	return out
}

func assertMinuteCap(t *testing.T, rows []minuteRow) {
	t.Helper()
	per := map[time.Time]int{}
	for _, r := range rows {
		per[r.Minute] += int(r.Seconds)
	}
	for m, s := range per {
		if s > 60 {
			t.Fatalf("minute %v holds %d seconds", m, s)
		}
	}
}

// Importing older history after newer heartbeats exist turns the old first
// heartbeat into a normal one, so it gains the 2-minute break credit even
// though it lies far outside the imported heartbeat's own window.
func TestIngestOlderHistoryCreditsOldFirstHeartbeat(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	today := beat(base.Add(3*time.Hour), "alpha")
	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{today}, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	if got := minutesOf(t, st, user); len(got) != 0 {
		t.Fatalf("first-ever heartbeat credited %+v, want nothing", got)
	}
	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{beat(base, "old")}, ingest.SourceImport); err != nil {
		t.Fatal(err)
	}
	row := func(d time.Duration) minuteRow {
		return minuteRow{
			Minute: base.Add(d), Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: "Unknown",
			Category: "coding", Label: "you", Seconds: 60,
		}
	}
	want := []minuteRow{row(3*time.Hour - 2*time.Minute), row(3*time.Hour - time.Minute)}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("user_minutes =\n%+v\nwant\n%+v", got, want)
	}
}

func TestRebuildUserMatchesIngest(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	var received, imported []wire.Heartbeat
	for i := range 40 {
		h := beat(base.Add(time.Duration(i*i)*7*time.Second), "alpha")
		h.OperatingSystem = []string{"linux", "macos", ""}[i%3]
		if i%4 == 0 {
			imported = append(imported, h)
		} else {
			received = append(received, h)
		}
	}
	if _, err := svc.Ingest(ctx, user, received, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Ingest(ctx, user, imported, ingest.SourceImport); err != nil {
		t.Fatal(err)
	}
	want := minutesOf(t, st, user)
	if !slices.ContainsFunc(want, func(r minuteRow) bool { return r.Imported }) ||
		!slices.ContainsFunc(want, func(r minuteRow) bool { return r.OperatingSystem == "macos" }) {
		t.Fatalf("setup: want imported minutes and several operating systems, got %+v", want)
	}
	if _, err := st.Pool.Exec(ctx, "DELETE FROM user_minutes WHERE user_id = $1", user); err != nil {
		t.Fatal(err)
	}
	n, err := svc.RebuildAll(ctx)
	if err != nil || n != 1 {
		t.Fatalf("RebuildAll() = %d, %v", n, err)
	}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("rebuilt user_minutes =\n%+v\nwant\n%+v", got, want)
	}
}

// The operating system each heartbeat ends up with (from its user agent, its
// body, or none) splits the minute's rows, with "Unknown" for none.
func TestIngestRollsUpOperatingSystems(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	s := time.Second
	fromAgent := beat(base.Add(30*s), "alpha")
	fromAgent.UserAgent = "wakatime/v1.102.1 (linux-6.8.0-x86_64) go1.23.4 vscode/1.95.3 vscode-wakatime/24.9.1"
	fromBody := beat(base.Add(50*s), "alpha")
	fromBody.OperatingSystem = "macos"
	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{
		beat(base, "alpha"), fromAgent, fromBody, beat(base.Add(60*s), "alpha"),
	}, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	row := func(os string, sec int16) minuteRow {
		return minuteRow{
			Minute: base, Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: os,
			Category: "coding", Label: "you", Seconds: sec,
		}
	}
	want := []minuteRow{row("Unknown", 10), row("linux", 30), row("macos", 20)}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("user_minutes =\n%+v\nwant\n%+v", got, want)
	}
}

// An operating system named only in the heartbeat body rolls up under the
// lowercase name a user agent gives it, so one OS never splits in two. The
// stored heartbeat keeps the name as sent, because its fields hash covers it.
func TestIngestRollsUpOperatingSystemsInLowercase(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	s := time.Second
	fromBody := func(d time.Duration, os string) wire.Heartbeat {
		h := beat(base.Add(d), "alpha")
		h.UserAgent, h.OperatingSystem = "Mozilla/5.0", os // names no OS
		return h
	}
	fromAgent := beat(base.Add(40*s), "alpha")
	fromAgent.UserAgent = "wakatime/v1.102.1 (windows-10.0.22631-x86_64) go1.23.4 vscode/1.95.3 vscode-wakatime/24.9.1"
	hbs := []wire.Heartbeat{
		fromBody(0, "Windows"), fromBody(20*s, "Windows"), fromAgent, fromBody(50*s, "Darwin"), fromBody(60*s, "UNKNOWN"),
	}
	if _, err := svc.Ingest(ctx, user, hbs, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	row := func(os string, sec int16) minuteRow {
		return minuteRow{
			Minute: base, Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: os,
			Category: "coding", Label: "you", Seconds: sec,
		}
	}
	want := []minuteRow{row("Unknown", 10), row("macos", 10), row("windows", 40)}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("user_minutes =\n%+v\nwant\n%+v", got, want)
	}
	if n := countRows(t, st, "SELECT count(*) FROM heartbeats WHERE user_id = $1 AND operating_system = 'Windows'", user); n != 2 {
		t.Fatalf("stored heartbeats named Windows = %d, want 2 (as sent)", n)
	}
	if err := svc.RebuildUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
		t.Fatalf("rebuilt user_minutes =\n%+v\nwant\n%+v", got, want)
	}
}

// A minute is imported while only imported heartbeats reach into it. A
// heartbeat Logbook receives later turns the minutes it reaches into into
// Logbook's, even when their seconds stay the same, and the Hackatime copy
// of that heartbeat changes nothing.
func TestIngestMarksImportedMinutes(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	user := newUser(t, st, "UTC")
	s := time.Second
	row := func(d time.Duration, sec int16, imported bool) minuteRow {
		return minuteRow{
			Minute: base.Add(d), Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: "Unknown",
			Category: "coding", Label: "you", Seconds: sec, Imported: imported,
		}
	}
	check := func(step string, want ...minuteRow) {
		t.Helper()
		if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: user_minutes =\n%+v\nwant\n%+v", step, got, want)
		}
	}

	var history []wire.Heartbeat
	for i := range 4 {
		history = append(history, beat(base.Add(time.Duration(i)*30*s), "alpha"))
	}
	if _, err := svc.Ingest(ctx, user, history, ingest.SourceImport); err != nil {
		t.Fatal(err)
	}
	check("imported history", row(0, 60, true), row(time.Minute, 30, true))

	// It reaches back from 1:15 to 1:00, so minute 1 is Logbook's from now on.
	received := beat(base.Add(75*s), "alpha")
	if _, err := svc.Ingest(ctx, user, []wire.Heartbeat{received}, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	check("heartbeat Logbook received", row(0, 60, true), row(time.Minute, 30, false))

	copied := received
	copied.Machine = "copied-by-hackatime" // a different fields hash at the same instant
	if n, err := svc.Ingest(ctx, user, []wire.Heartbeat{copied}, ingest.SourceImport); err != nil || n != 1 {
		t.Fatalf("Ingest() = %d, %v; want 1 new", n, err)
	}
	check("its Hackatime copy", row(0, 60, true), row(time.Minute, 30, false))
}

// The same heartbeat (same fields, so one stored row) can reach Logbook
// through the Hackatime import and directly, in either order: the agent
// mirrors heartbeats to Hackatime, and an import can run before its upload
// to Logbook. It counts as received either way, so its minutes are never
// left imported. A received heartbeat keeps the source it came with first.
func TestIngestSameHeartbeatImportedAndReceived(t *testing.T) {
	svc, st, pub := newService(t)
	ctx := context.Background()
	hbs := sameHeartbeats()
	row := func(d time.Duration, sec int16) minuteRow {
		return minuteRow{
			Minute: base.Add(d), Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: "Unknown",
			Category: "coding", Label: "you", Seconds: sec,
		}
	}
	want := []minuteRow{row(0, 60), row(time.Minute, 30)}

	tests := []struct {
		name          string
		first, second string
		wantSource    string
		wantPublished bool // whether the second batch changed any minutes
	}{
		{"imported, then received from an editor", ingest.SourceImport, ingest.SourceEditor, ingest.SourceEditor, true},
		{"imported, then received from the agent", ingest.SourceImport, ingest.SourceAgent, ingest.SourceAgent, true},
		{"received, then imported", ingest.SourceEditor, ingest.SourceImport, ingest.SourceEditor, false},
		{"received from an editor, then from the agent", ingest.SourceEditor, ingest.SourceAgent, ingest.SourceEditor, false},
	}
	for _, tt := range tests {
		user := newUser(t, st, "UTC")
		if n, err := svc.Ingest(ctx, user, hbs, tt.first); err != nil || n != len(hbs) {
			t.Fatalf("%s: first Ingest() = %d, %v; want %d new", tt.name, n, err, len(hbs))
		}
		published := len(pub.Calls())
		if n, err := svc.Ingest(ctx, user, hbs, tt.second); err != nil || n != 0 {
			t.Fatalf("%s: second Ingest() = %d, %v; want 0 new", tt.name, n, err)
		}
		if got := countRows(t, st, "SELECT count(*) FROM heartbeats WHERE user_id = $1 AND source = $2",
			user, tt.wantSource); got != len(hbs) {
			t.Errorf("%s: heartbeats with source %s = %d, want all %d", tt.name, tt.wantSource, got, len(hbs))
		}
		if got := minutesOf(t, st, user); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: user_minutes =\n%+v\nwant\n%+v", tt.name, got, want)
		}
		if got := len(pub.Calls()) > published; got != tt.wantPublished {
			t.Errorf("%s: second batch published a change = %v, want %v", tt.name, got, tt.wantPublished)
		}
	}
}

// A batch can mix copies of imported heartbeats with new heartbeats far
// from them: both sets of minutes are recomputed, as if Logbook had
// received everything directly.
func TestIngestUpgradesImportedHeartbeatsBesideNewOnes(t *testing.T) {
	svc, st, _ := newService(t)
	ctx := context.Background()
	hbs := sameHeartbeats()
	var later []wire.Heartbeat
	for _, h := range hbs {
		h.Time += float64(26 * time.Hour / time.Second)
		later = append(later, h)
	}
	all := append(slices.Clone(hbs), later...)

	user := newUser(t, st, "UTC")
	if _, err := svc.Ingest(ctx, user, hbs, ingest.SourceImport); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.Ingest(ctx, user, all, ingest.SourceEditor); err != nil || n != len(later) {
		t.Fatalf("Ingest() = %d, %v; want %d new", n, err, len(later))
	}
	direct := newUser(t, st, "UTC")
	if _, err := svc.Ingest(ctx, direct, all, ingest.SourceEditor); err != nil {
		t.Fatal(err)
	}
	if got, want := minutesOf(t, st, user), minutesOf(t, st, direct); !reflect.DeepEqual(got, want) {
		t.Fatalf("user_minutes =\n%+v\nwant, as if received directly,\n%+v", got, want)
	}
}

// sameHeartbeats is four heartbeats on alpha, 30 s apart from base.
func sameHeartbeats() []wire.Heartbeat {
	var hbs []wire.Heartbeat
	for i := range 4 {
		hbs = append(hbs, beat(base.Add(time.Duration(i)*30*time.Second), "alpha"))
	}
	return hbs
}
