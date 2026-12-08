package crediting

import (
	"fmt"
	"testing"
	"time"

	"github.com/apneduniya/logbook/pkg/struggle"
	"github.com/apneduniya/logbook/pkg/wire"
)

// hev is an AI event at 11:00 plus d of session s of harness h in project p.
func hev(h wire.Harness, s string, d time.Duration, kind wire.AIEventKind, p string) wire.AIEvent {
	return wire.AIEvent{Time: at("11:00").Add(d), Harness: h, SessionID: s, Kind: kind, Project: p}
}

// The harness of an agent minute is the one whose busy turn names the
// minute's project last, by the engine's turns.
func TestHarnessIndex(t *testing.T) {
	m := time.Minute
	cc, codex := wire.HarnessClaudeCode, wire.HarnessCodex
	turn := func(h wire.Harness, s, p string, from, to time.Duration) []wire.AIEvent {
		evs := []wire.AIEvent{hev(h, s, from, wire.AIPromptSubmit, p)}
		for x := from + 30*time.Second; x < to; x += m {
			evs = append(evs, hev(h, s, x, wire.AIToolStart, p), hev(h, s, x+time.Second, wire.AIToolEnd, p))
		}
		return append(evs, hev(h, s, to, wire.AITurnEnd, p))
	}
	cat := func(lists ...[]wire.AIEvent) []wire.AIEvent {
		var out []wire.AIEvent
		for _, l := range lists {
			out = append(out, l...)
		}
		return out
	}
	tests := []struct {
		name    string
		ai      []wire.AIEvent
		repos   []struggle.Repo
		minute  time.Duration // after 11:00
		project string
		want    wire.Harness
	}{
		{"one turn", turn(cc, "a", "app", 0, 20*m), nil, 5 * m, "app", cc},
		{"the minute's project decides", cat(turn(cc, "a", "app", 0, 20*m), turn(codex, "b", "lib", 0, 20*m)), nil, 5 * m, "lib", codex},
		{"the latest event wins", cat(turn(cc, "a", "app", 0, 20*m),
			[]wire.AIEvent{hev(codex, "b", 4*m, wire.AIPromptSubmit, "app"), hev(codex, "b", 5*m+40*time.Second, wire.AIToolStart, "app"),
				hev(codex, "b", 9*m, wire.AITurnEnd, "app")}), nil, 5 * m, "app", codex},
		{"a tie goes to the smaller name", []wire.AIEvent{
			hev(codex, "b", 0, wire.AIPromptSubmit, "app"), hev(cc, "a", 0, wire.AIPromptSubmit, "app"),
			hev(codex, "b", 9*m, wire.AITurnEnd, "app"), hev(cc, "a", 9*m, wire.AITurnEnd, "app")}, nil, 5 * m, "app", cc},
		{"a turn waiting on a permission ask isn't working", cat(
			[]wire.AIEvent{hev(cc, "a", 0, wire.AIPromptSubmit, "app"), hev(cc, "a", 4*m, wire.AIPermissionAsk, "app"),
				hev(cc, "a", 5*m+30*time.Second, wire.AIPermissionAsk, "app"), hev(cc, "a", 8*m, wire.AIToolEnd, "app"),
				hev(cc, "a", 9*m, wire.AITurnEnd, "app")},
			[]wire.AIEvent{hev(codex, "b", 2*m, wire.AIPromptSubmit, "app"), hev(codex, "b", 9*m, wire.AITurnEnd, "app")}),
			nil, 5 * m, "app", codex},
		{"an inferred turn opened by an ask is waiting", cat(
			[]wire.AIEvent{hev(cc, "a", 4*m, wire.AIPermissionAsk, "app"), hev(cc, "a", 8*m, wire.AITurnEnd, "app")},
			[]wire.AIEvent{hev(codex, "b", 2*m, wire.AIPromptSubmit, "app"), hev(codex, "b", 9*m, wire.AITurnEnd, "app")}),
			nil, 5 * m, "app", codex},
		{"a turn with no events for 10 minutes has ended", []wire.AIEvent{
			hev(cc, "a", 0, wire.AIPromptSubmit, "app"), hev(cc, "a", 12*m, wire.AITurnEnd, "app")}, nil, 5 * m, "app", ""},
		{"an event more than 10 minutes before the minute doesn't name it", cat(
			[]wire.AIEvent{hev(cc, "a", 0, wire.AIPromptSubmit, "app")},
			[]wire.AIEvent{hev(cc, "a", 8*m, wire.AIToolStart, "lib"), hev(cc, "a", 16*m, wire.AIToolEnd, "lib"),
				hev(cc, "a", 20*m, wire.AITurnEnd, "lib")}), nil, 12 * m, "app", ""},
		{"session_start neither starts nor extends a turn", []wire.AIEvent{
			hev(cc, "a", 0, wire.AISessionStart, "app"), hev(cc, "a", 4*m, wire.AISessionStart, "app")}, nil, 4 * m, "app", ""},
		{"a turn still running at the end of the data", []wire.AIEvent{
			hev(cc, "a", 50*m, wire.AIPromptSubmit, "app"), hev(cc, "a", 52*m, wire.AIToolStart, "app")}, nil, 59 * m, "app", cc},
		{"a harness the server doesn't store is never named", cat(turn(cc, "a", "app", 0, 20*m),
			turn("aider", "c", "app", 4*m, 20*m)), nil, 5 * m, "app", cc},
		{"projects come from the repo mapping", []wire.AIEvent{
			{Time: at("11:00"), Harness: codex, SessionID: "b", Kind: wire.AIPromptSubmit, Cwd: "/src/app/web", Project: "web"},
			{Time: at("11:09"), Harness: codex, SessionID: "b", Kind: wire.AITurnEnd}},
			[]struggle.Repo{{Path: "/src/app", Project: "app"}}, 5 * m, "app", codex},
		{"no project, no harness", turn(cc, "a", "", 0, 20*m), nil, 5 * m, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := struggle.Input{Window: struggle.Window{From: at("11:00"), To: at("12:00")}, DataEnd: at("12:00"),
				AI: tt.ai, Repos: tt.repos}
			if got := newHarnessIndex(in).harness(at("11:00").Add(tt.minute), tt.project); got != string(tt.want) {
				t.Fatalf("harness = %q, want %q", got, tt.want)
			}
		})
	}
}

// Every minute the engine labels agent is attributed to the harness whose
// turn worked in it: Claude Code, then Codex, then Copilot (tool ends only),
// 20 minutes each, with nobody at the machine.
func TestHarnessOfEveryAgentMinute(t *testing.T) {
	harnesses := []wire.Harness{wire.HarnessClaudeCode, wire.HarnessCodex, wire.HarnessCopilot}
	in := struggle.Input{Window: struggle.Window{From: at("11:00"), To: at("12:00")}, DataEnd: at("12:00")}
	for i, h := range harnesses {
		from := time.Duration(i) * 20 * time.Minute
		in.AI = append(in.AI, hev(h, fmt.Sprint("s", i), from, wire.AIPromptSubmit, "app"))
		for x := from + 10*time.Second; x < from+20*time.Minute; x += 10 * time.Second {
			in.AI = append(in.AI, hev(h, fmt.Sprint("s", i), x, wire.AIToolEnd, "app"))
		}
	}
	rows := minuteRows(spanAt(at("12:00")), struggle.Compute(in), in)
	if len(rows) != 60 {
		t.Fatalf("%d rows, want the hour's 60", len(rows))
	}
	for _, r := range rows {
		want := harnesses[r.Minute.Sub(at("11:00"))/(20*time.Minute)]
		if r.Label != string(struggle.LabelAgent) || r.AIHarness != string(want) {
			t.Fatalf("%s: %s by %q, want agent by %q", r.Minute.Format("15:04"), r.Label, r.AIHarness, want)
		}
	}
}

func BenchmarkMinuteRowsHarness(b *testing.B) {
	in := struggle.Input{Window: struggle.Window{From: at("11:00"), To: at("12:00")}, DataEnd: at("12:00")}
	for x := time.Duration(0); x < time.Hour; x += time.Second / 4 {
		kind := wire.AIToolEnd
		if x%(10*time.Minute) == 0 {
			kind = wire.AIPromptSubmit
		}
		in.AI = append(in.AI, hev(wire.HarnessCodex, "s", x, kind, "app"))
	}
	res := struggle.Compute(in)
	s := spanAt(at("12:00"))
	b.ReportMetric(float64(len(in.AI)), "events")
	b.ResetTimer()
	for b.Loop() {
		minuteRows(s, res, in)
	}
}
