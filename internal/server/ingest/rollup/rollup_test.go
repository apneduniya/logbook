package rollup

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

func at(d time.Duration) time.Time { return t0.Add(d) }

var (
	keyA     = Key{Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: UnknownOperatingSystem, Category: "coding"}
	keyB     = Key{Project: "beta", Language: "Rust", Editor: "neovim", OperatingSystem: UnknownOperatingSystem, Category: "debugging"}
	keyLinux = Key{Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: "linux", Category: "coding"}
	keyMac   = Key{Project: "alpha", Language: "Go", Editor: "vscode", OperatingSystem: "macos", Category: "coding"}
)

// hb is a heartbeat Logbook received itself; imp one from the Hackatime import.
func hb(d time.Duration, k Key) Heartbeat { return Heartbeat{Time: at(d), Key: k} }

func imp(d time.Duration, k Key) Heartbeat { return Heartbeat{Time: at(d), Key: k, Imported: true} }

// everything is one window wide enough to hold every test's heartbeats.
var everything = []Range{{Start: t0.Add(-time.Hour), End: t0.Add(48 * time.Hour)}}

func TestCompute(t *testing.T) {
	s := time.Second
	tests := []struct {
		name string
		hbs  []Heartbeat
		want []Row
	}{
		{
			name: "single heartbeat credits nothing",
			hbs:  []Heartbeat{hb(0, keyA)},
			want: nil,
		},
		{
			name: "gap is credited to the later heartbeat",
			hbs:  []Heartbeat{hb(0, keyA), hb(30*s, keyB)},
			want: []Row{{Minute: at(0), Key: keyB, Seconds: 30}},
		},
		{
			name: "gap of exactly the timeout counts and splits across minutes",
			hbs:  []Heartbeat{hb(0, keyA), hb(2*time.Minute, keyA)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 60}, {Minute: at(time.Minute), Key: keyA, Seconds: 60}},
		},
		{
			// Hackatime's LEAST(gap, 2 minutes): a break still credits 2 minutes,
			// placed just before the later heartbeat.
			name: "gap over the timeout credits the timeout",
			hbs:  []Heartbeat{hb(0, keyA), hb(2*time.Minute+s, keyA)},
			want: []Row{
				{Minute: at(0), Key: keyA, Seconds: 59},
				{Minute: at(time.Minute), Key: keyA, Seconds: 60},
				{Minute: at(2 * time.Minute), Key: keyA, Seconds: 1},
			},
		},
		{
			name: "span is split at the minute boundary",
			hbs:  []Heartbeat{hb(50*s, keyA), hb(80*s, keyA)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 10}, {Minute: at(time.Minute), Key: keyA, Seconds: 20}},
		},
		{
			name: "same time heartbeats credit zero to the first",
			hbs:  []Heartbeat{hb(0, keyB), hb(0, keyA), hb(20*s, keyA)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 20}},
		},
		{
			name: "empty project and operating system roll up as Unknown",
			hbs:  []Heartbeat{hb(0, keyA), hb(10*s, Key{Language: "Go"})},
			want: []Row{{Minute: at(0), Key: Key{Project: UnknownProject, Language: "Go", OperatingSystem: UnknownOperatingSystem}, Seconds: 10}},
		},
		{
			name: "rows are split by operating system",
			hbs:  []Heartbeat{hb(0, keyLinux), hb(20*s, keyMac), hb(40*s, keyLinux), hb(45*s, keyA)},
			want: []Row{
				{Minute: at(0), Key: keyA, Seconds: 5},
				{Minute: at(0), Key: keyLinux, Seconds: 20},
				{Minute: at(0), Key: keyMac, Seconds: 20},
			},
		},
		{
			name: "groups in one minute share it and sum to the wall clock",
			hbs:  []Heartbeat{hb(0, keyA), hb(20*s, keyB), hb(40*s, keyA), hb(60*s, keyB)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 20}, {Minute: at(0), Key: keyB, Seconds: 40}},
		},
		{
			name: "fractional seconds round with largest remainder",
			hbs: []Heartbeat{
				hb(0, keyA), hb(20500*time.Millisecond, keyB), hb(41*s, keyA), hb(60*s, keyB),
			},
			// keyB: 20.5 + 19 = 39.5, keyA: 20.5; total 60. Equal remainders go
			// to the first key in sort order.
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 21}, {Minute: at(0), Key: keyB, Seconds: 39}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compute(tt.hbs, everything)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Compute() =\n%v\nwant\n%v", got, tt.want)
			}
			assertCap(t, got)
		})
	}
}

func TestComputeMarksImportedMinutes(t *testing.T) {
	s, m := time.Second, time.Minute
	tests := []struct {
		name string
		hbs  []Heartbeat
		want []Row
	}{
		{
			name: "only imported heartbeats",
			hbs:  []Heartbeat{imp(0, keyA), imp(30*s, keyA)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 30, Imported: true}},
		},
		{
			name: "a received heartbeat reaching into the minute makes all of it Logbook's",
			hbs:  []Heartbeat{imp(0, keyA), imp(20*s, keyA), hb(40*s, keyB)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 20}, {Minute: at(0), Key: keyB, Seconds: 20}},
		},
		{
			// The received heartbeat at 1:30 reaches back to 0:50 (minutes 0
			// and 1); the imported one at 3:30 reaches back 2 minutes, to 1:30.
			name: "only the minutes a received heartbeat reaches into are Logbook's",
			hbs:  []Heartbeat{imp(50*s, keyA), hb(90*s, keyA), imp(210*s, keyA)},
			want: []Row{
				{Minute: at(0), Key: keyA, Seconds: 10},
				{Minute: at(m), Key: keyA, Seconds: 60},
				{Minute: at(2 * m), Key: keyA, Seconds: 60, Imported: true},
				{Minute: at(3 * m), Key: keyA, Seconds: 30, Imported: true},
			},
		},
		{
			// A heartbeat reaches back, never forward: the received heartbeat
			// at 0:00 is the first, so it reaches nothing.
			name: "imported time after a received heartbeat stays imported",
			hbs:  []Heartbeat{hb(0, keyA), imp(90*s, keyA)},
			want: []Row{
				{Minute: at(0), Key: keyA, Seconds: 60, Imported: true},
				{Minute: at(m), Key: keyA, Seconds: 30, Imported: true},
			},
		},
		{
			// The Hackatime copy of a heartbeat Logbook received sits at the
			// same instant. Whichever copy comes first in the timeline is
			// credited; the minutes are Logbook's either way.
			name: "an imported copy credited before the received one",
			hbs:  []Heartbeat{hb(0, keyA), imp(90*s, keyA), hb(90*s, keyB)},
			want: []Row{{Minute: at(0), Key: keyA, Seconds: 60}, {Minute: at(m), Key: keyA, Seconds: 30}},
		},
		{
			name: "an imported copy after the received one",
			hbs:  []Heartbeat{hb(0, keyA), hb(90*s, keyB), imp(90*s, keyA)},
			want: []Row{{Minute: at(0), Key: keyB, Seconds: 60}, {Minute: at(m), Key: keyB, Seconds: 30}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compute(tt.hbs, everything)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Compute() =\n%v\nwant\n%v", got, tt.want)
			}
			assertCap(t, got)
		})
	}
}

func TestComputeClipsToWindows(t *testing.T) {
	hbs := []Heartbeat{hb(0, keyA), hb(90*time.Second, keyA), hb(150*time.Second, keyA)}
	windows := []Range{{Start: at(time.Minute), End: at(2 * time.Minute)}}
	got := Compute(hbs, windows)
	want := []Row{{Minute: at(time.Minute), Key: keyA, Seconds: 60}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Compute() = %v, want %v", got, want)
	}
}

func TestRoundMinuteScalesOverlapsToSixty(t *testing.T) {
	tests := []struct {
		name   string
		groups map[Key]time.Duration
		want   map[Key]int16
	}{
		{
			name:   "two machines claiming 45s each scale to 30s each",
			groups: map[Key]time.Duration{keyA: 45 * time.Second, keyB: 45 * time.Second},
			want:   map[Key]int16{keyA: 30, keyB: 30},
		},
		{
			name:   "proportions are kept",
			groups: map[Key]time.Duration{keyA: 90 * time.Second, keyB: 30 * time.Second},
			want:   map[Key]int16{keyA: 45, keyB: 15},
		},
		{
			name: "rounding never pushes a full minute over sixty",
			groups: map[Key]time.Duration{
				keyA: 30500 * time.Millisecond, keyB: 29500 * time.Millisecond,
			},
			want: map[Key]int16{keyA: 31, keyB: 29},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := roundMinute(t0, tt.groups)
			got := map[Key]int16{}
			for _, r := range rows {
				got[r.Key] = r.Seconds
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("roundMinute() = %v, want %v", got, tt.want)
			}
			assertCap(t, rows)
		})
	}
}

func TestWindows(t *testing.T) {
	m := time.Minute
	tests := []struct {
		name  string
		times []time.Time
		want  []Range
	}{
		{name: "none", times: nil, want: nil},
		{
			name:  "one heartbeat covers two minutes either side, whole minutes",
			times: []time.Time{at(30 * time.Second)},
			want:  []Range{{Start: at(-2 * m), End: at(3 * m)}},
		},
		{
			name:  "close heartbeats merge regardless of order",
			times: []time.Time{at(6 * m), at(0)},
			want:  []Range{{Start: at(-2 * m), End: at(9 * m)}},
		},
		{
			name:  "distant heartbeats stay separate",
			times: []time.Time{at(0), at(24 * time.Hour)},
			want: []Range{
				{Start: at(-2 * m), End: at(3 * m)},
				{Start: at(24*time.Hour - 2*m), End: at(24*time.Hour + 3*m)},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Windows(tt.times)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Windows() = %v, want %v", got, tt.want)
			}
			for i := 1; i < len(got); i++ {
				_, prevTo := ReadRange(got[i-1])
				from, _ := ReadRange(got[i])
				if !from.After(prevTo) {
					t.Fatalf("read ranges %d and %d overlap", i-1, i)
				}
			}
		})
	}
}

// TestIncrementalMatchesFullRecompute simulates the ingest loop: heartbeats
// arrive in random batches and order, each batch recomputes only its
// windows, and the final table must equal a recompute from scratch.
func TestIncrementalMatchesFullRecompute(t *testing.T) {
	for seed := range uint64(50) {
		rng := rand.New(rand.NewPCG(seed, 7))
		all := randomHeartbeats(rng, 200)
		want := Compute(sorted(all), everything)

		shuffled := slices.Clone(all)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

		table := map[time.Time][]Row{}
		var stored []Heartbeat
		for len(shuffled) > 0 {
			n := min(len(shuffled), 1+rng.IntN(30))
			batch := shuffled[:n]
			shuffled = shuffled[n:]
			stored = append(stored, batch...)

			times := make([]time.Time, len(batch))
			for i, h := range batch {
				times[i] = h.Time
			}
			var prevFirst *time.Time
			if prev := sorted(stored[:len(stored)-n]); len(prev) > 0 {
				prevFirst = &prev[0].Time
			}
			windows := Windows(AffectedTimes(times, prevFirst))
			for m := range table {
				if inWindows(windows, m) {
					delete(table, m)
				}
			}
			for _, r := range Compute(readable(sorted(stored), windows), windows) {
				table[r.Minute] = append(table[r.Minute], r)
			}
		}

		var got []Row
		for _, rows := range table {
			got = append(got, rows...)
		}
		slices.SortFunc(got, func(a, b Row) int {
			if c := a.Minute.Compare(b.Minute); c != 0 {
				return c
			}
			return a.Key.compare(b.Key)
		})
		if !reflect.DeepEqual(got, want) {
			gm, wm := map[Row]bool{}, map[Row]bool{}
			for _, r := range got {
				gm[r] = true
			}
			for _, r := range want {
				wm[r] = true
			}
			for r := range gm {
				if !wm[r] {
					t.Logf("extra %v", r)
				}
			}
			for r := range wm {
				if !gm[r] {
					t.Logf("missing %v", r)
				}
			}
			t.Fatalf("seed %d: incremental rollup differs from full recompute", seed)
		}
		assertCap(t, got)
	}
}

// readable keeps only what the database query returns: the heartbeats inside
// the windows' read ranges plus the latest heartbeat before each range, so the
// test proves those reads are enough. hbs must be sorted.
func readable(hbs []Heartbeat, windows []Range) []Heartbeat {
	keep := make([]bool, len(hbs))
	for _, w := range windows {
		from, to := ReadRange(w)
		prev := -1
		for i, h := range hbs {
			if h.Time.Before(from) {
				prev = i
				continue
			}
			if !h.Time.After(to) {
				keep[i] = true
			}
		}
		if prev >= 0 {
			keep[prev] = true
		}
	}
	var out []Heartbeat
	for i, h := range hbs {
		if keep[i] {
			out = append(out, h)
		}
	}
	return out
}

func randomHeartbeats(rng *rand.Rand, n int) []Heartbeat {
	keys := []Key{keyA, keyB, keyMac, {Project: "", Language: "Python", Editor: "vim", Category: "coding"}}
	out := make([]Heartbeat, n)
	cur := t0
	for i := range out {
		// Mostly short gaps, sometimes a break longer than the timeout, and
		// sometimes a second heartbeat at the same instant (a Hackatime copy
		// of a heartbeat Logbook received). About a third are imported.
		gap := time.Duration(rng.IntN(90_000)) * time.Millisecond
		switch rng.IntN(10) {
		case 0:
			gap = time.Duration(rng.IntN(600)) * time.Second
		case 1:
			gap = 0
		}
		cur = cur.Add(gap)
		out[i] = Heartbeat{Time: cur, Key: keys[rng.IntN(len(keys))], Imported: rng.IntN(3) == 0}
	}
	return out
}

func sorted(hbs []Heartbeat) []Heartbeat {
	out := slices.Clone(hbs)
	// Ties break on the key, standing in for the fields_hash order the database uses.
	slices.SortFunc(out, func(a, b Heartbeat) int {
		if c := a.Time.Compare(b.Time); c != 0 {
			return c
		}
		return a.Key.compare(b.Key)
	})
	return out
}

func assertCap(t *testing.T, rows []Row) {
	t.Helper()
	perMinute := map[time.Time]int{}
	for _, r := range rows {
		if r.Seconds <= 0 {
			t.Fatalf("row with %d seconds: %+v", r.Seconds, r)
		}
		perMinute[r.Minute] += int(r.Seconds)
	}
	for m, s := range perMinute {
		if s > 60 {
			t.Fatalf("minute %v holds %d seconds", m, s)
		}
	}
}
