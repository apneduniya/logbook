package crediting

import (
	"cmp"
	"slices"
	"sort"
	"time"

	"github.com/apneduniya/logbook/pkg/struggle"
	"github.com/apneduniya/logbook/pkg/wire"
)

// turnTimeout ends a turn with no events for this long, as in the engine
// (docs/STRUGGLE-RULES.md, "Turns and agent busy").
const turnTimeout = 10 * time.Minute

// harnessIndex names the AI tool (harness) behind each agent minute of one
// engine run. Only the harness's name is stored with the minute and
// uploaded; event payloads stay local. It rebuilds the run's agent turns
// the way the engine does (pkg/struggle buildTurns): sessions keyed by
// harness and session id, a turn from a prompt or a first mid-turn event to
// turn_end, session_end, the next prompt or a 10-minute gap, and busy
// except while waiting on a permission ask. It is built once per run, so
// looking a minute up costs a binary search per turn, not a sort of every
// AI event.
type harnessIndex struct {
	turns []harnessTurn
}

type harnessTurn struct {
	harness wire.Harness
	// busy are the spans the agent worked in: the turn minus its waits.
	busy []timeSpan
	// named holds, per project, the times of the turn's events naming it,
	// in order.
	named map[string][]time.Time
}

// timeSpan is a closed time range [from, to].
type timeSpan struct{ from, to time.Time }

// openTurn is a turn while its session's events are read.
type openTurn struct {
	harnessTurn
	start    time.Time
	waits    []timeSpan
	waitFrom time.Time
	waiting  bool
}

// newHarnessIndex builds the index from the run's input.
func newHarnessIndex(in struggle.Input) *harnessIndex {
	events := in.AI
	byTime := func(a, b wire.AIEvent) int {
		return cmp.Or(a.Time.Compare(b.Time), cmp.Compare(aiKindRank(a.Kind), aiKindRank(b.Kind)),
			cmp.Compare(a.Harness, b.Harness), cmp.Compare(a.SessionID, b.SessionID))
	}
	if !slices.IsSortedFunc(events, byTime) { // the log reads them in time order
		events = slices.Clone(events)
		slices.SortStableFunc(events, byTime)
	}
	repos := struggle.NewRepoMap(in.Repos)
	projects := map[[2]string]string{} // (cwd, project) -> resolved, as a session repeats them
	projectOf := func(e wire.AIEvent) string {
		k := [2]string{e.Cwd, e.Project}
		p, ok := projects[k]
		if !ok {
			p = repos.Project(e.Cwd, e.Project)
			projects[k] = p
		}
		return p
	}
	x := &harnessIndex{}
	type sessionKey struct {
		harness wire.Harness
		id      string
	}
	type session struct {
		open *openTurn
		last time.Time
	}
	sessions := map[sessionKey]*session{}
	var order []sessionKey
	closeTurn := func(s *session, at time.Time) {
		if t := s.open; t != nil {
			if t.waiting {
				t.waits = append(t.waits, timeSpan{t.waitFrom, at})
			}
			t.busy = busySpans(t.start, at, t.waits)
			x.turns = append(x.turns, t.harnessTurn)
			s.open = nil
		}
	}
	for _, e := range events {
		if e.Kind == wire.AISessionStart {
			continue // neither starts, extends nor ends a turn
		}
		key := sessionKey{e.Harness, e.SessionID}
		s := sessions[key]
		if s == nil {
			s = &session{}
			sessions[key] = s
			order = append(order, key)
		}
		if s.open != nil && e.Time.Sub(s.last) > turnTimeout {
			closeTurn(s, s.last)
		}
		newAsk := e.Kind == wire.AIPermissionAsk && e.Decision == ""
		if t := s.open; t != nil && t.waiting && !newAsk {
			t.waits = append(t.waits, timeSpan{t.waitFrom, e.Time}) // the person answered
			t.waiting = false
		}
		switch {
		case e.Kind == wire.AIPromptSubmit:
			closeTurn(s, e.Time)
			s.open = newOpenTurn(e)
		case midTurn(e.Kind) && s.open == nil:
			s.open = newOpenTurn(e)
			s.open.waiting, s.open.waitFrom = newAsk, e.Time
		case newAsk && !s.open.waiting:
			s.open.waiting, s.open.waitFrom = true, e.Time
		}
		if p := projectOf(e); s.open != nil && p != "" {
			s.open.named[p] = append(s.open.named[p], e.Time)
		}
		if e.Kind == wire.AITurnEnd || e.Kind == wire.AISessionEnd {
			closeTurn(s, e.Time)
		}
		s.last = e.Time
	}
	horizon := dataEnd(in)
	for _, key := range order {
		s := sessions[key]
		if s.open != nil && horizon.Sub(s.last) > turnTimeout {
			closeTurn(s, s.last)
		}
		closeTurn(s, horizon) // still running at the end of the data
	}
	return x
}

func newOpenTurn(e wire.AIEvent) *openTurn {
	return &openTurn{harnessTurn: harnessTurn{harness: e.Harness, named: map[string][]time.Time{}}, start: e.Time}
}

// busySpans is [start, end] minus the waits, as the engine's busySpans.
func busySpans(start, end time.Time, waits []timeSpan) []timeSpan {
	var out []timeSpan
	from := start
	for _, w := range waits {
		if w.from.After(from) {
			out = append(out, timeSpan{from, w.from})
		}
		from = w.to
	}
	if !from.After(end) {
		out = append(out, timeSpan{from, end})
	}
	return out
}

// dataEnd is how far the run's data reaches, as the engine counts it: the
// latest of the window's end, DataEnd and every event.
func dataEnd(in struggle.Input) time.Time {
	end := in.Window.To.UTC().Truncate(time.Minute)
	later := func(t time.Time) {
		if t.After(end) {
			end = t
		}
	}
	later(in.DataEnd)
	for _, e := range in.AI {
		later(e.Time)
	}
	for _, s := range in.Activity {
		later(s.Time)
	}
	for _, h := range in.Heartbeats {
		later(h.Time)
	}
	return end
}

// harness returns the harness of agent minute m in project: of the turns of
// a supported harness busy in the minute, the one with the latest event
// naming project at most 10 minutes before the minute's start and before its
// end; ties go to the smaller name. It is "" when no such turn names the
// project.
func (x *harnessIndex) harness(m time.Time, project string) string {
	start, end := m.UTC(), m.UTC().Add(time.Minute)
	var best wire.Harness
	var bestAt time.Time
	for _, t := range x.turns {
		if !supportedHarness(t.harness) || !t.busyIn(start, end) {
			continue
		}
		times := t.named[project]
		i := sort.Search(len(times), func(i int) bool { return !times[i].Before(end) })
		if i == 0 || times[i-1].Before(start.Add(-turnTimeout)) {
			continue
		}
		if at := times[i-1]; best == "" || at.After(bestAt) || (at.Equal(bestAt) && t.harness < best) {
			best, bestAt = t.harness, at
		}
	}
	return string(best)
}

// busyIn reports whether a busy span touches the minute [start, end), by the
// engine's rule: a span ending exactly at start doesn't, unless it has no
// length.
func (t harnessTurn) busyIn(start, end time.Time) bool {
	for _, s := range t.busy {
		if s.from.Before(end) && (s.to.After(start) || (s.to.Equal(start) && s.from.Equal(s.to))) {
			return true
		}
	}
	return false
}

// midTurn reports an event an agent sends only while working on a turn.
func midTurn(kind wire.AIEventKind) bool {
	return kind == wire.AIToolStart || kind == wire.AIToolEnd || kind == wire.AIPermissionAsk
}

// aiKindRank orders events that share a timestamp along a turn's lifecycle,
// as the engine does.
func aiKindRank(kind wire.AIEventKind) int {
	switch kind {
	case wire.AISessionStart:
		return 0
	case wire.AIPromptSubmit:
		return 1
	case wire.AIToolStart:
		return 2
	case wire.AIPermissionAsk:
		return 3
	case wire.AIToolEnd:
		return 4
	case wire.AITurnEnd:
		return 5
	case wire.AISessionEnd:
		return 6
	default:
		return 7
	}
}

// supportedHarness reports a harness the server stores (ADR 0009); a turn
// of any other is never named.
func supportedHarness(h wire.Harness) bool {
	switch h {
	case wire.HarnessClaudeCode, wire.HarnessCodex, wire.HarnessGeminiCLI,
		wire.HarnessOpenCode, wire.HarnessCursor, wire.HarnessCopilot:
		return true
	default:
		return false
	}
}
