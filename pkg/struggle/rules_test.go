package struggle

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/apneduniya/logbook/pkg/wire"
)

var t0 = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

func at(d time.Duration) time.Time { return t0.Add(d) }

func TestRepoIndexProject(t *testing.T) {
	idx := newRepoIndex([]Repo{
		{Path: "/home/sam/app", Project: "app"},
		{Path: "/home/sam/app/vendor/lib/", Project: "lib"},
		{Path: `C:\Users\Sam\code\web`, Project: "web"},
		{Path: "/home/sam/app", Project: "aaa"}, // same path: the smaller name wins
		{Path: "", Project: "ignored"},
		{Path: "/x", Project: ""},
	})
	tests := []struct {
		path, want string
	}{
		{"/home/sam/app", "aaa"},
		{"/home/sam/app/main.go", "aaa"},
		{"/home/sam/app/vendor/lib/x.go", "lib"},
		{"/home/sam/apple/main.go", ""},
		{"/home/sam", ""},
		{`c:\users\sam\code\web\src\index.ts`, "web"},
		{`C:/Users/Sam/code/web`, "web"},
		{`C:/Users/Sam/code/website`, ""},
		{"", ""},
		{"/x/y", ""},
	}
	for _, tt := range tests {
		if got := idx.project(tt.path); got != tt.want {
			t.Errorf("project(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

// RepoMap is the engine's own rule: the repo path first, else the event's
// project name, normalised.
func TestRepoMapProject(t *testing.T) {
	m := NewRepoMap([]Repo{{Path: "/home/sam/app", Project: " app "}})
	tests := []struct{ path, fallback, want string }{
		{"/home/sam/app/main.go", "other", "app"},
		{"/elsewhere/x.go", " other\t", "other"},
		{"/elsewhere/x.go", "<<LAST_PROJECT>>", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		if got := m.Project(tt.path, tt.fallback); got != tt.want {
			t.Errorf("Project(%q, %q) = %q, want %q", tt.path, tt.fallback, got, tt.want)
		}
	}
}

func TestSplitSeconds(t *testing.T) {
	tests := []struct {
		name   string
		counts []projectCount
		want   []projectCount
	}{
		{"one project", []projectCount{{"a", 4}}, []projectCount{{"a", 60}}},
		{"3:2", []projectCount{{"a", 3}, {"b", 2}}, []projectCount{{"a", 36}, {"b", 24}}},
		{"even three-way", []projectCount{{"a", 1}, {"b", 1}, {"c", 1}}, []projectCount{{"a", 20}, {"b", 20}, {"c", 20}}},
		{"remainder by size", []projectCount{{"a", 1}, {"b", 2}, {"c", 4}}, []projectCount{{"a", 9}, {"b", 17}, {"c", 34}}},
		{"remainder tie by name", []projectCount{{"a", 1}, {"b", 1}, {"c", 1}, {"d", 1}, {"e", 1}, {"f", 1}, {"g", 1}},
			[]projectCount{{"a", 9}, {"b", 9}, {"c", 9}, {"d", 9}, {"e", 8}, {"f", 8}, {"g", 8}}},
		{"tiny share dropped", []projectCount{{"a", 200}, {"b", 1}}, []projectCount{{"a", 60}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitSeconds(60, tt.counts)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			sum := 0
			for _, c := range got {
				sum += c.count
			}
			if sum != 60 {
				t.Fatalf("sum %d", sum)
			}
		})
	}
}

func TestTouched(t *testing.T) {
	tl := &timeline{base: t0, n: 10}
	tests := []struct {
		name   string
		a, b   time.Duration
		lo, hi int
	}{
		{"inside one minute", 10 * time.Second, 20 * time.Second, 0, 1},
		{"zero length", 90 * time.Second, 90 * time.Second, 1, 2},
		{"ends on a boundary", 30 * time.Second, 2 * time.Minute, 0, 2},
		{"crosses", 50 * time.Second, 130 * time.Second, 0, 3},
		{"clipped", -5 * time.Minute, 30 * time.Minute, 0, 10},
		{"reversed", 5 * time.Minute, time.Minute, 0, 0},
		{"before the timeline", -5 * time.Minute, -3 * time.Minute, 0, 0},
	}
	for _, tt := range tests {
		if lo, hi := tl.touched(at(tt.a), at(tt.b)); lo != tt.lo || hi != tt.hi {
			t.Errorf("%s: touched = [%d,%d), want [%d,%d)", tt.name, lo, hi, tt.lo, tt.hi)
		}
	}
}

func TestFloorMinutes(t *testing.T) {
	for d, want := range map[time.Duration]int{
		0: 0, 59 * time.Second: 0, time.Minute: 1, -time.Second: -1, -time.Minute: -1, -61 * time.Second: -2,
	} {
		if got := floorMinutes(d); got != want {
			t.Errorf("floorMinutes(%v) = %d, want %d", d, got, want)
		}
	}
}

func ai(d time.Duration, kind wire.AIEventKind, session string) aiEvent {
	return aiEvent{t: at(d), kind: kind, session: session, project: "app"}
}

func TestBuildTurns(t *testing.T) {
	type want struct {
		start, end time.Duration
		prompt     bool
		busy       int // busy spans
	}
	tests := []struct {
		name    string
		events  []aiEvent
		horizon time.Duration
		want    []want
	}{
		{
			name: "prompt to turn_end",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIToolStart, "s"),
				ai(2*time.Minute, wire.AIToolEnd, "s"), ai(3*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, 3 * time.Minute, true, 1}},
		},
		{
			name: "permission wait splits busy time",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIPermissionAsk, "s"),
				ai(5*time.Minute, wire.AIToolEnd, "s"), ai(6*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, 6 * time.Minute, true, 2}},
		},
		{
			name: "next prompt ends the turn (interrupted)",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIToolStart, "s"),
				ai(2*time.Minute, wire.AIPromptSubmit, "s"), ai(3*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, 2 * time.Minute, true, 1}, {2 * time.Minute, 3 * time.Minute, true, 1}},
		},
		{
			name: "no events for more than 10 minutes ends the turn at its last event",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIToolStart, "s"),
				ai(12*time.Minute, wire.AIToolStart, "s"), ai(13*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, time.Minute, true, 1}, {12 * time.Minute, 13 * time.Minute, false, 1}},
		},
		{
			name:    "open turn near the horizon runs to the horizon",
			events:  []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIToolStart, "s")},
			horizon: 5 * time.Minute,
			want:    []want{{0, 5 * time.Minute, true, 1}},
		},
		{
			name:    "open turn long before the horizon timed out",
			events:  []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(time.Minute, wire.AIToolStart, "s")},
			horizon: time.Hour,
			want:    []want{{0, time.Minute, true, 1}},
		},
		{
			name:    "turn_end and session_start outside a turn are ignored",
			events:  []aiEvent{ai(0, wire.AITurnEnd, "s"), ai(time.Minute, wire.AISessionStart, "s")},
			horizon: time.Hour,
			want:    nil,
		},
		{
			// Copilot sends no tool_start, or the prompt is before the
			// caller's data: the agent is mid-turn.
			name: "tool_end outside a turn opens an inferred turn",
			events: []aiEvent{ai(0, wire.AITurnEnd, "s"), ai(time.Minute, wire.AIToolEnd, "s"),
				ai(6*time.Minute, wire.AIToolEnd, "s"), ai(7*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{time.Minute, 7 * time.Minute, false, 1}},
		},
		{
			name: "session_start doesn't keep a turn running",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "s"), ai(5*time.Minute, wire.AISessionStart, "s"),
				ai(12*time.Minute, wire.AISessionStart, "s"), ai(14*time.Minute, wire.AIToolEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, 0, true, 1}, {14 * time.Minute, 14 * time.Minute, false, 1}},
		},
		{
			name: "a decided ask outside a turn opens a running turn",
			events: []aiEvent{func() aiEvent {
				e := ai(0, wire.AIPermissionAsk, "s")
				e.decided = true
				return e
			}(), ai(3*time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, 3 * time.Minute, false, 1}},
		},
		{
			// The prompt is before the caller's data: the agent is mid-turn,
			// waiting, and the next event answers.
			name:    "permission ask outside a turn opens a waiting turn",
			events:  []aiEvent{ai(0, wire.AIPermissionAsk, "s"), ai(time.Minute, wire.AITurnEnd, "s")},
			horizon: time.Hour,
			want:    []want{{0, time.Minute, false, 1}},
		},
		{
			name: "sessions are independent",
			events: []aiEvent{ai(0, wire.AIPromptSubmit, "b"), ai(30*time.Second, wire.AIPromptSubmit, "a"),
				ai(time.Minute, wire.AITurnEnd, "b"), ai(2*time.Minute, wire.AITurnEnd, "a")},
			horizon: time.Hour,
			want:    []want{{0, time.Minute, true, 1}, {30 * time.Second, 2 * time.Minute, true, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildTurns(tt.events, at(tt.horizon))
			if len(got) != len(tt.want) {
				t.Fatalf("got %d turns, want %d: %+v", len(got), len(tt.want), got)
			}
			for i, w := range tt.want {
				g := got[i]
				if !g.start.Equal(at(w.start)) || !g.end.Equal(at(w.end)) || g.prompt != w.prompt ||
					len(g.busySpans()) != w.busy || len(g.events) == 0 || g.events[0].project != "app" {
					t.Errorf("turn %d = %+v (busy %v), want %+v", i, g, g.busySpans(), w)
				}
			}
		})
	}
}

func TestBuildTurnsPermissionAndTurnEnd(t *testing.T) {
	m := time.Minute
	decided := ai(3*m, wire.AIPermissionAsk, "s")
	decided.decided = true
	events := []aiEvent{
		ai(0, wire.AIPromptSubmit, "s"), ai(m, wire.AIPermissionAsk, "s"),
		decided, // OpenCode's reply: ends the wait, is not a new ask
		ai(5*m, wire.AIToolStart, "s"), ai(6*m, wire.AITurnEnd, "s"),
		ai(6*m+10*time.Second, wire.AIPromptSubmit, "s"), ai(7*m, wire.AITurnEnd, "s"),
	}
	turns := buildTurns(events, at(time.Hour))
	if len(turns) != 2 {
		t.Fatalf("got %d turns", len(turns))
	}
	first, second := turns[0], turns[1]
	if len(first.waits) != 1 || !first.waits[0].to.Equal(at(3*m)) {
		t.Fatalf("waits %v, want one ending at the reply", first.waits)
	}
	if len(first.answers) != 1 || !first.answers[0].t.Equal(at(3*m)) {
		t.Fatalf("answers %v, want the reply", first.answers)
	}
	if first.afterTurnEnd || !second.afterTurnEnd || !second.prevTurnEnd.Equal(at(6*m)) {
		t.Fatalf("afterTurnEnd: first %v, second %v at %v", first.afterTurnEnd, second.afterTurnEnd, second.prevTurnEnd)
	}
}

func TestTurnRuleSpanAndProjectAt(t *testing.T) {
	tr := turn{start: t0, end: at(2 * time.Hour), events: []projectEvent{
		{at(time.Minute), "a"}, {at(40 * time.Minute), "b"},
	}}
	if s := tr.ruleSpan(); !s.from.Equal(t0) || !s.to.Equal(at(turnRuleReach)) {
		t.Fatalf("ruleSpan %v", s)
	}
	short := turn{start: t0, end: at(5 * time.Minute)}
	if s := short.ruleSpan(); !s.to.Equal(at(5 * time.Minute)) {
		t.Fatalf("short ruleSpan %v", s)
	}
	tests := []struct {
		a, b time.Duration
		want string
		ok   bool
	}{
		{0, 10 * time.Minute, "a", true},
		{30 * time.Minute, 50 * time.Minute, "b", true},
		{50 * time.Minute, 60 * time.Minute, "", false},
		{0, 40 * time.Minute, "a", true}, // b is at the end, which is excluded
	}
	for _, tt := range tests {
		if p, _, ok := tr.projectAt(at(tt.a), at(tt.b)); p != tt.want || ok != tt.ok {
			t.Errorf("projectAt(%v, %v) = %q %v, want %q %v", tt.a, tt.b, p, ok, tt.want, tt.ok)
		}
	}
}

// promptTurn is a turn started by a prompt.
func promptTurn(start, end time.Duration, chars int, hash string) turn {
	return turn{session: "s", start: at(start), end: at(end), prompt: true, chars: chars, hash: hash}
}

func TestLoopSpans(t *testing.T) {
	m := time.Minute
	tests := []struct {
		name  string
		turns []turn
		hbs   []heartbeat
		cut   []time.Duration // start of each cut turn
	}{
		{"two sends are fine", []turn{promptTurn(0, m, 40, "h"), promptTurn(2*m, 3*m, 40, "h")}, nil, nil},
		{"third send is cut", []turn{promptTurn(0, m, 40, "h"), promptTurn(2*m, 3*m, 40, "h"), promptTurn(4*m, 5*m, 40, "h")}, nil, []time.Duration{4 * m}},
		{"outside 30 minutes", []turn{promptTurn(0, m, 40, "h"), promptTurn(20*m, 21*m, 40, "h"), promptTurn(31*m, 32*m, 40, "h")}, nil, nil},
		{"exactly 30 minutes counts", []turn{promptTurn(0, m, 40, "h"), promptTurn(20*m, 21*m, 40, "h"), promptTurn(30*m, 31*m, 40, "h")}, nil, []time.Duration{30 * m}},
		{"no hash never loops", []turn{promptTurn(0, m, 40, ""), promptTurn(2*m, 3*m, 40, ""), promptTurn(4*m, 5*m, 40, "")}, nil, nil},
		{"unknown length still loops", []turn{promptTurn(0, m, 0, "h"), promptTurn(2*m, 3*m, 0, "h"), promptTurn(4*m, 5*m, 0, "h")}, nil, []time.Duration{4 * m}},
		{"short prompts are left to rubber_stamp", []turn{promptTurn(0, m, 8, "h"), promptTurn(2*m, 3*m, 8, "h"), promptTurn(4*m, 5*m, 8, "h")}, nil, nil},
		{"other sessions don't count", []turn{promptTurn(0, m, 40, "h"), {session: "t", start: at(2 * m), end: at(3 * m), prompt: true, chars: 40, hash: "h"}, promptTurn(4*m, 5*m, 40, "h")}, nil, nil},
		{"editing in between resets the count", []turn{promptTurn(0, m, 40, "h"), promptTurn(2*m, 3*m, 40, "h"), promptTurn(4*m, 5*m, 40, "h"), promptTurn(6*m, 7*m, 40, "h")},
			[]heartbeat{{t: at(3*m + 30*time.Second)}}, nil},
		{"AI edits in between don't", []turn{promptTurn(0, m, 40, "h"), promptTurn(2*m, 3*m, 40, "h"), promptTurn(4*m, 5*m, 40, "h")},
			[]heartbeat{{t: at(3*m + 30*time.Second), ai: true}}, []time.Duration{4 * m}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []time.Duration
			for _, s := range loopSpans(tt.turns, tt.hbs) {
				got = append(got, s.from.Sub(t0))
			}
			if !slices.Equal(got, tt.cut) {
				t.Fatalf("cut %v, want %v", got, tt.cut)
			}
		})
	}

	long := []turn{promptTurn(0, m, 40, "h"), promptTurn(2*m, 3*m, 40, "h"), promptTurn(4*m, 3*time.Hour, 40, "h")}
	if s := loopSpans(long, nil); len(s) != 1 || !s[0].to.Equal(at(4*m+turnRuleReach)) {
		t.Fatalf("long looping turn cut %v, want up to turnRuleReach after its prompt", s)
	}
}

func TestRubberStampSpans(t *testing.T) {
	m, s := time.Minute, time.Second
	// stamps builds a first turn and n replies, each sent gap after the
	// previous turn's turn_end.
	stamps := func(n int, gap time.Duration, chars int, turnLen time.Duration) []turn {
		ts := []turn{promptTurn(0, m, 200, "first")}
		for i := range n {
			prev := ts[len(ts)-1].end
			start := prev.Sub(t0) + gap
			tr := promptTurn(start, start+turnLen, chars, "s"+strings.Repeat("x", i))
			tr.afterTurnEnd, tr.prevTurnEnd = true, prev
			ts = append(ts, tr)
		}
		return ts
	}
	interrupted := stamps(4, 5*s, 3, m)
	interrupted[2].afterTurnEnd = false
	tests := []struct {
		name  string
		turns []turn
		hbs   []heartbeat
		want  int // cut spans
	}{
		{"two stamps are not a streak", stamps(2, 5*s, 3, m), nil, 0},
		{"three stamps cut the 2nd and 3rd", stamps(3, 5*s, 3, m), nil, 2},
		{"five stamps cut all but the first", stamps(5, 5*s, 3, m), nil, 4},
		{"slow replies are not stamps", stamps(4, 20*s, 3, m), nil, 0},
		{"long prompts are not stamps", stamps(4, 5*s, 26, m), nil, 0},
		{"unknown length is not a stamp", stamps(4, 5*s, 0, m), nil, 0},
		{"no turn_end before is not a stamp", interrupted, nil, 0},
		{"editing in between breaks it", stamps(3, 10*s, 3, m), []heartbeat{{t: at(m + 3*s)}}, 0},
		{"AI edits in between don't", stamps(3, 10*s, 3, m), []heartbeat{{t: at(m + 3*s), ai: true}}, 2},
		{"a streak spread over more than 30 minutes is not one", stamps(3, 5*s, 3, 16*m), nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rubberStampSpans(tt.turns, tt.hbs); len(got) != tt.want {
				t.Fatalf("got %d spans %v, want %d", len(got), got, tt.want)
			}
		})
	}

	// The second stamp's turn is cut retroactively only within lookaheadClip
	// before the third stamp, and every cut ends turnRuleReach after its prompt.
	long := []turn{promptTurn(0, m, 200, "first")}
	for _, r := range [][2]time.Duration{{m + 5*s, 2 * m}, {2*m + 5*s, 27 * m}, {27*m + 5*s, 28 * m}} {
		tr := promptTurn(r[0], r[1], 3, "")
		tr.afterTurnEnd, tr.prevTurnEnd = true, long[len(long)-1].end
		long = append(long, tr)
	}
	spans := rubberStampSpans(long, nil)
	if want := long[3].start.Add(-lookaheadClip); len(spans) != 2 || !spans[0].from.Equal(want) || !want.After(long[2].start) {
		t.Fatalf("retroactive cut %v, want from %v", spans, want)
	}
	if !spans[1].to.Equal(long[3].end) {
		t.Fatalf("third stamp cut %v", spans[1])
	}
}

func TestRegularSpans(t *testing.T) {
	regular := func(n int, every time.Duration, jitter func(int) time.Duration) []time.Time {
		var ts []time.Time
		for i := range n {
			ts = append(ts, at(time.Duration(i)*every+jitter(i)))
		}
		return ts
	}
	none := func(int) time.Duration { return 0 }
	human := func(i int) time.Duration { return time.Duration((i*7919)%2000) * time.Millisecond }
	tests := []struct {
		name string
		ts   []time.Time
		want bool
	}{
		{"30 intervals exactly every 30 s", regular(31, 30*time.Second, none), true},
		{"29 intervals is too short", regular(30, 30*time.Second, none), false},
		{"human jitter", regular(60, 30*time.Second, human), false},
		{"small jitter (0.1 s) is still scripted", regular(40, 30*time.Second, func(i int) time.Duration { return time.Duration(i%2) * 100 * time.Millisecond }), true},
		{"throttle cadence (120 s) is ignored", regular(40, 120*time.Second, none), false},
		{"bulk duplicates are ignored", regular(40, 0, none), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := len(regularSpans(tt.ts, scriptedHBShortest, scriptedHBLongest)) > 0; got != tt.want {
				t.Fatalf("regular = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuietInstants(t *testing.T) {
	mk := func(sec float64, idle float64) sample {
		ts := at(time.Duration(sec * float64(time.Second)))
		d := time.Duration(idle * float64(time.Second))
		return sample{t: ts, idle: d, input: ts.Add(-d), hasInput: true}
	}
	samples := []sample{
		mk(5, 0.2), mk(10, 0.3), // continuous typing: never quiet
		mk(15, 4), mk(20, 9), // one input at 11 s, seen twice, quiet
		{t: at(25 * time.Second)}, // unusable reading
		mk(30, 1), mk(35, 6),      // input at 29 s, quiet
	}
	got := quietInstants(samples)
	want := []time.Time{at(11 * time.Second), at(29 * time.Second)}
	if !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestComputeEdgeCases(t *testing.T) {
	t.Run("empty or reversed window", func(t *testing.T) {
		for _, w := range []Window{{}, {From: at(time.Hour), To: t0}, {From: at(10 * time.Second), To: at(50 * time.Second)}} {
			res := Compute(Input{Window: w})
			if res.RulesVersion != RulesVersion || res.Minutes == nil || len(res.Minutes) != 0 {
				t.Fatalf("%v: got %+v", w, res)
			}
		}
	})
	t.Run("window is truncated to whole minutes and capped", func(t *testing.T) {
		p := prepare(Input{Window: Window{From: at(30 * time.Second), To: at(MaxWindow + time.Hour)}})
		if !p.from.Equal(t0) || !p.to.Equal(t0.Add(MaxWindow)) || p.tz != time.UTC {
			t.Fatalf("from %v to %v tz %v", p.from, p.to, p.tz)
		}
	})
	t.Run("unusable idle readings are not input", func(t *testing.T) {
		in := Input{Window: Window{From: t0, To: at(5 * time.Minute)}}
		for i := range 60 {
			in.Activity = append(in.Activity, wire.ActivitySample{
				Time: at(time.Duration(i) * 5 * time.Second), IdleSeconds: []float64{math.NaN(), -1, math.Inf(1)}[i%3], FocusKind: "editor",
			})
		}
		in.Heartbeats = []Heartbeat{{Time: at(time.Minute), Project: "app", IsWrite: true}}
		for _, m := range Compute(in).Minutes {
			if m.Label == LabelYou {
				t.Fatalf("%v credited from unusable idle readings", m.Minute)
			}
		}
	})
	t.Run("AI-attributed heartbeats are not presence on low-signal devices", func(t *testing.T) {
		in := Input{Window: Window{From: t0, To: at(10 * time.Minute)}}
		for i := range 20 {
			in.Heartbeats = append(in.Heartbeats, Heartbeat{Time: at(time.Duration(i) * 30 * time.Second), Project: "app", IsWrite: true, AI: true})
		}
		for _, m := range Compute(in).Minutes {
			if m.Label == LabelYou {
				t.Fatalf("%v credited from AI edits", m.Minute)
			}
		}
	})
	t.Run("paths never reach the output", func(t *testing.T) {
		in := Input{Window: Window{From: t0, To: at(5 * time.Minute)}}
		for i := range 60 {
			in.Activity = append(in.Activity, wire.ActivitySample{Time: at(time.Duration(i) * 5 * time.Second), IdleSeconds: 1, FocusKind: "editor"})
		}
		in.Heartbeats = []Heartbeat{{Time: at(time.Minute), Entity: "/home/sam/secret/main.go", IsWrite: true}}
		in.AI = []wire.AIEvent{{Time: at(2 * time.Minute), Kind: wire.AIPromptSubmit, Harness: wire.HarnessCodex, SessionID: "x", Cwd: "/home/sam/secret"}}
		for _, m := range Compute(in).Minutes {
			if strings.Contains(m.Project, "secret") || m.Project != "" {
				t.Fatalf("project %q leaked from a path", m.Project)
			}
		}
	})
	t.Run("prompts on low-signal stretches are not judged automated", func(t *testing.T) {
		in := Input{Window: Window{From: t0, To: at(10 * time.Minute)}}
		in.AI = []wire.AIEvent{
			{Time: at(time.Minute), Kind: wire.AIPromptSubmit, SessionID: "s", Harness: wire.HarnessClaudeCode, Project: "app"},
			{Time: at(5 * time.Minute), Kind: wire.AITurnEnd, SessionID: "s", Harness: wire.HarnessClaudeCode, Project: "app"},
		}
		for _, m := range Compute(in).Minutes {
			if slices.Contains(m.Flags, FlagAutomatedSession) {
				t.Fatalf("%v flagged automated without activity data", m.Minute)
			}
		}
	})
}

func TestPresenceStopsWhenRecentInputStops(t *testing.T) {
	// One input at 10:00:10, then the editor stays focused. Samples every
	// 5 s see idle < 30 s only through 10:00:35. There is no grace into
	// later minutes.
	in := Input{Window: Window{From: t0, To: at(10 * time.Minute)}}
	input := at(10 * time.Second)
	for x := t0.Add(-5 * time.Minute); x.Before(at(10 * time.Minute)); x = x.Add(5 * time.Second) {
		idle := 3600.0
		if !x.Before(input) {
			idle = x.Sub(input).Seconds()
		}
		in.Activity = append(in.Activity, wire.ActivitySample{Time: x, IdleSeconds: idle, FocusKind: "editor"})
	}
	in.Heartbeats = []Heartbeat{{Time: input, Project: "app", Entity: "/a.go", IsWrite: true}}
	var you []int
	for _, m := range Compute(in).Minutes {
		if m.Label == LabelYou {
			you = append(you, int(m.Minute.Sub(t0)/time.Minute))
		}
	}
	if want := []int{0}; !slices.Equal(you, want) {
		t.Fatalf("you minutes %v, want %v", you, want)
	}
}

// Each rule that v2 changed, on minute 10: the same input gives v1's label
// and v2's.
func TestRulesV1AndV2(t *testing.T) {
	m := time.Minute
	// samples is 5-second samples with the given focus, their idle time
	// counted from the latest of the input instants (none: an hour).
	samples := func(focus string, inputs ...time.Duration) []wire.ActivitySample {
		var out []wire.ActivitySample
		for x := -20 * m; x < 25*m; x += 5 * time.Second {
			idle := 3600.0
			for _, in := range inputs {
				if in <= x {
					idle = min(idle, (x - in).Seconds())
				}
			}
			out = append(out, wire.ActivitySample{Time: at(x), IdleSeconds: idle, FocusKind: focus})
		}
		return out
	}
	typing := func(from, to time.Duration) []time.Duration {
		var out []time.Duration
		for x := from; x < to; x += 2 * time.Second {
			out = append(out, x)
		}
		return out
	}
	edit := func(d time.Duration) Heartbeat {
		return Heartbeat{Time: at(d), Project: "app", Entity: "/w/app/a.go", IsWrite: true}
	}
	// agentTurn is a turn from t0 to +20 with a tool call every 30 s.
	agentTurn := func() []wire.AIEvent {
		ev := func(d time.Duration, k wire.AIEventKind) wire.AIEvent {
			return wire.AIEvent{Time: at(d), Kind: k, Harness: wire.HarnessClaudeCode, SessionID: "s", Project: "app"}
		}
		out := []wire.AIEvent{ev(0, wire.AIPromptSubmit)}
		for x := 30 * time.Second; x < 20*m; x += 30 * time.Second {
			out = append(out, ev(x, wire.AIToolStart), ev(x+time.Second, wire.AIToolEnd))
		}
		return append(out, ev(20*m, wire.AITurnEnd))
	}
	tests := []struct {
		name   string
		in     Input
		v1, v2 Label
	}{
		{"browser, the person's last own signal 5 minutes earlier",
			Input{Activity: samples("browser", typing(-20*m, 25*m)...), Heartbeats: []Heartbeat{edit(5 * m)}},
			LabelYou, LabelIdle},
		{"browser, the person's own signal in the minute",
			Input{Activity: samples("browser", typing(-20*m, 25*m)...), Heartbeats: []Heartbeat{edit(5 * m), edit(10*m + 30*time.Second)}},
			LabelYou, LabelYou},
		{"agent busy, input until a minute earlier",
			Input{Activity: samples("terminal", typing(-20*m, 9*m)...), AI: agentTurn()},
			LabelYou, LabelAgent},
		{"agent busy, input in the minute",
			Input{Activity: samples("terminal", append(typing(-20*m, 9*m), 10*m+20*time.Second)...), AI: agentTurn()},
			LabelYou, LabelYou},
		{"idle 29 s at the minute's first sample",
			Input{Activity: samples("editor", 9*m+31*time.Second), Heartbeats: []Heartbeat{edit(8 * m)}},
			LabelYou, LabelYou},
		{"idle 30 s at the minute's first sample",
			Input{Activity: samples("editor", 9*m+30*time.Second), Heartbeats: []Heartbeat{edit(8 * m)}},
			LabelYou, LabelIdle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.in.Window = Window{From: at(10 * m), To: at(11 * m)}
			for _, run := range []struct {
				res  Result
				want Label
			}{{ComputeV1(tt.in), tt.v1}, {Compute(tt.in), tt.v2}} {
				if got := labelAt(run.res, at(10*m)); got != run.want {
					t.Errorf("rules %s: minute 10 is %s, want %s", run.res.RulesVersion, got, run.want)
				}
			}
		})
	}
}

// On a device without an idle source, presence comes from human heartbeats
// that write or move. WakaTime plugins send one per file at most every 2
// minutes while someone types without saving, so under v2 a moving heartbeat
// counts for its own minute and the 2 after it; v1's 3-minute grace covered
// the same gaps. A minute whose activity sample reports the person away
// never takes presence from heartbeats.
func TestLowSignalHeartbeatCadence(t *testing.T) {
	tests := []struct {
		name   string
		every  time.Duration
		away   bool // an idle source reports the person away the whole time
		v1, v2 int  // credited minutes of the 30
	}{
		{"every minute", time.Minute, false, 30, 30},
		{"the plugins' 2-minute cadence", 2 * time.Minute, false, 30, 30},
		{"every 3 minutes", 3 * time.Minute, false, 30, 30},
		{"every 4 minutes leaves gaps under v2", 4 * time.Minute, false, 30, 22},
		{"an idle source wins over heartbeats", 2 * time.Minute, true, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Input{Window: Window{From: t0, To: at(30 * time.Minute)}}
			line := 10
			for x := at(-10 * time.Minute); x.Before(at(40 * time.Minute)); x = x.Add(tt.every) {
				line++
				l := line
				in.Heartbeats = append(in.Heartbeats, Heartbeat{Time: x, Project: "app", Entity: "/w/app/a.go", Lineno: &l})
			}
			if tt.away {
				for x := at(-20 * time.Minute); x.Before(at(40 * time.Minute)); x = x.Add(5 * time.Second) {
					in.Activity = append(in.Activity, wire.ActivitySample{Time: x, IdleSeconds: 3600, FocusKind: "editor"})
				}
			}
			for _, run := range []struct {
				res  Result
				want int
			}{{ComputeV1(in), tt.v1}, {Compute(in), tt.v2}} {
				you := 0
				for _, m := range run.res.Minutes {
					if m.Credited == 60 {
						you++
						if !slices.Contains(m.Flags, FlagLowSignal) {
							t.Errorf("rules %s: %s credited without low_signal", run.res.RulesVersion, m.Minute.Format("15:04"))
						}
					}
				}
				if you != run.want {
					t.Errorf("rules %s: %d credited minutes, want %d", run.res.RulesVersion, you, run.want)
				}
			}
		})
	}
}

// A stalled activity sensor records no sample: a failed idle read emits
// none and is retried after 30 s, and after repeated timeouts the agent
// stops trying for 5 minutes. Under v2 a minute with no sample of its own
// is low-signal, so while the person types through a stall, each of its
// minutes takes presence from a moving heartbeat in it or the 2 minutes
// before it and is flagged low_signal. v1 calls a minute low-signal only 2
// minutes from every sample, and its grace covers shorter stalls; it must
// not change. Minutes whose samples report the person away still decide by
// their samples, and with the person away a stall minute whose heartbeats
// don't move is cut as background_editor, as on a device without an idle
// source.
func TestSensorStall(t *testing.T) {
	m := time.Minute
	stallAt := 10 * m
	tests := []struct {
		name   string
		stall  time.Duration
		every  time.Duration // a moving heartbeat this often
		away   bool          // the samples around the stall see no input
		v1, v2 int           // credited minutes of the stall
	}{
		{"1 minute", m, 30 * time.Second, false, 1, 1},
		{"2 minutes", 2 * m, 30 * time.Second, false, 2, 2},
		{"3 minutes", 3 * m, 30 * time.Second, false, 3, 3},
		{"4 minutes: v1's grace runs out", 4 * m, 30 * time.Second, false, 3, 4},
		{"5 minutes, the probe chain's back-off", 5 * m, 30 * time.Second, false, 5, 5},
		{"10 minutes", 10 * m, 30 * time.Second, false, 10, 10},
		{"10 minutes, at the plugins' 2-minute cadence", 10 * m, 2 * m, false, 10, 10},
		{"3 minutes, the person away", 3 * m, 30 * time.Second, true, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Input{Window: Window{From: t0, To: at(30 * m)}}
			idle := 1.0
			if tt.away {
				idle = 3600
			}
			for x := at(-20 * m); x.Before(at(40 * m)); x = x.Add(5 * time.Second) {
				if !x.Before(at(stallAt)) && x.Before(at(stallAt+tt.stall)) {
					continue // the sensor records nothing
				}
				in.Activity = append(in.Activity, wire.ActivitySample{Time: x, IdleSeconds: idle, FocusKind: "editor"})
			}
			line := 10
			for x := at(-20 * m); x.Before(at(40 * m)); x = x.Add(tt.every) {
				l := line
				if !tt.away {
					line++ // the person types; away, the editor only sends heartbeats
				}
				in.Heartbeats = append(in.Heartbeats, Heartbeat{Time: x, Project: "app", Entity: "/w/app/a.go", Lineno: &l})
			}
			for _, run := range []struct {
				res  Result
				want int
			}{{ComputeV1(in), tt.v1}, {Compute(in), tt.v2}} {
				credited := 0
				for _, r := range run.res.Minutes {
					inStall := !r.Minute.Before(at(stallAt)) && r.Minute.Before(at(stallAt+tt.stall))
					if inStall && r.Credited == 60 {
						credited++
					}
					// Under v2 low_signal marks exactly the credited minutes
					// with no sample of their own.
					if run.res.RulesVersion == RulesVersion && r.Credited > 0 && inStall != slices.Contains(r.Flags, FlagLowSignal) {
						t.Errorf("rules v2: %s credited, in the stall %v, flags %v", r.Minute.Format("15:04"), inStall, r.Flags)
					}
				}
				if credited != run.want {
					t.Errorf("rules %s: %d of the stall's minutes credited, want %d", run.res.RulesVersion, credited, run.want)
				}
			}
			if !tt.away {
				return
			}
			cut := 0
			for _, r := range Compute(in).Minutes {
				inStall := !r.Minute.Before(at(stallAt)) && r.Minute.Before(at(stallAt+tt.stall))
				if inStall && slices.Equal(r.Cuts, []string{CutBackgroundEditor}) {
					cut++
				}
			}
			if want := int(tt.stall / m); cut != want {
				t.Errorf("rules v2: %d of the stall's minutes cut as background_editor, want %d", cut, want)
			}
		})
	}
}

func TestHorizon(t *testing.T) {
	sample := func(d time.Duration) wire.ActivitySample {
		return wire.ActivitySample{Time: at(d), IdleSeconds: 1, FocusKind: "editor"}
	}
	tests := []struct {
		name string
		in   Input
		want time.Duration
	}{
		{"window end", Input{Window: Window{From: t0, To: at(time.Hour)}}, time.Hour},
		{"DataEnd", Input{Window: Window{From: t0, To: at(time.Hour)}, DataEnd: at(90 * time.Minute)}, 90 * time.Minute},
		{"latest sample", Input{Window: Window{From: t0, To: at(time.Hour)}, Activity: []wire.ActivitySample{sample(80 * time.Minute)}}, 80 * time.Minute},
		{"latest heartbeat", Input{Window: Window{From: t0, To: at(time.Hour)}, Heartbeats: []Heartbeat{{Time: at(70 * time.Minute)}}}, 70 * time.Minute},
	}
	for _, tt := range tests {
		if got := prepare(tt.in).horizon; !got.Equal(at(tt.want)) {
			t.Errorf("%s: horizon %v, want %v", tt.name, got.Sub(t0), tt.want)
		}
	}
}

func TestHeartbeatMovement(t *testing.T) {
	line := func(n int) *int { return &n }
	m := time.Minute
	tests := []struct {
		name string
		hbs  []Heartbeat
		want []bool
	}{
		{"write", []Heartbeat{{Time: at(0), Entity: "a", IsWrite: true}}, []bool{true}},
		{"line change on the same file", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(m), Entity: "a", Lineno: line(2)}}, []bool{false, true}},
		{"same line", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(m), Entity: "a", Lineno: line(1)}}, []bool{false, false}},
		{"switching files is not movement", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(m), Entity: "b", Lineno: line(5)}, {Time: at(2 * m), Entity: "a", Lineno: line(1)}}, []bool{false, false, false}},
		{"returning to a file at another line", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(m), Entity: "b", Lineno: line(5)}, {Time: at(2 * m), Entity: "a", Lineno: line(9)}}, []bool{false, false, true}},
		{"positions older than 30 minutes are forgotten", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(31 * m), Entity: "a", Lineno: line(2)}}, []bool{false, false}},
		{"AI heartbeats never move", []Heartbeat{{Time: at(0), Entity: "a", Lineno: line(1)}, {Time: at(m), Entity: "a", Lineno: line(2), IsWrite: true, AI: true}}, []bool{false, false}},
	}
	for _, tt := range tests {
		var got []bool
		for _, h := range prepareHeartbeats(tt.hbs, newRepoIndex(nil)) {
			got = append(got, h.moved)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: moved %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestOverlapFraction(t *testing.T) {
	m := time.Minute
	tests := []struct {
		a, b time.Duration
		want float64
	}{
		{0, 10 * m, 1},
		{-5 * m, 5 * m, 0.5},
		{50 * m, 70 * m, 0.5},
		{-10 * m, -5 * m, 0},
		{5 * m, 5 * m, 1},
		{60 * m, 60 * m, 0},
	}
	for _, tt := range tests {
		if got := overlapFraction(at(tt.a), at(tt.b), t0, at(60*m)); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("overlap(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}
