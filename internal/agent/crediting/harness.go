package crediting

import (
	"cmp"
	"slices"
	"time"

	"github.com/apneduniya/logbook/pkg/struggle"
	"github.com/apneduniya/logbook/pkg/wire"
)

const agentTurnTimeout = 10 * time.Minute

type harnessProjectEvent struct {
	at      time.Time
	project string
}

type harnessTurn struct {
	harness wire.Harness
	start   time.Time
	end     time.Time
	events  []harnessProjectEvent
}

type harnessSession struct {
	turn     *harnessTurn
	last     time.Time
	waiting  bool
	finished []harnessTurn
}

// aiHarnessForMinute attributes an already-labelled agent minute to the
// harness whose active turn names its project. It stores only the harness
// name with the minute; event payloads remain local.
func aiHarnessForMinute(in struggle.Input, minute time.Time, project string) string {
	events := slices.Clone(in.AI)
	slices.SortStableFunc(events, func(a, b wire.AIEvent) int {
		return cmp.Or(a.Time.Compare(b.Time), aiKindRank(a.Kind)-aiKindRank(b.Kind),
			cmp.Compare(string(a.Harness), string(b.Harness)), cmp.Compare(a.SessionID, b.SessionID))
	})
	repos := struggle.NewRepoMap(in.Repos)
	sessions := map[string]*harnessSession{}
	var order []string
	closeTurn := func(s *harnessSession, at time.Time) {
		if s.turn == nil {
			return
		}
		s.turn.end = at
		s.finished = append(s.finished, *s.turn)
		s.turn = nil
		s.waiting = false
	}
	for _, event := range events {
		if event.Kind == wire.AISessionStart {
			continue
		}
		key := string(event.Harness) + "/" + event.SessionID
		s := sessions[key]
		if s == nil {
			s = &harnessSession{}
			sessions[key] = s
			order = append(order, key)
		}
		if s.turn != nil && event.Time.Sub(s.last) > agentTurnTimeout {
			closeTurn(s, s.last)
		}
		newAsk := event.Kind == wire.AIPermissionAsk && event.Decision == ""
		if s.waiting && !newAsk {
			s.waiting = false
		}
		switch {
		case event.Kind == wire.AIPromptSubmit:
			closeTurn(s, event.Time)
			s.turn = &harnessTurn{harness: event.Harness, start: event.Time}
		case isAgentMidTurn(event.Kind) && s.turn == nil:
			s.turn = &harnessTurn{harness: event.Harness, start: event.Time}
		case newAsk && !s.waiting:
			s.waiting = true
		}
		if s.turn != nil {
			if p := repos.Project(event.Cwd, event.Project); p != "" {
				s.turn.events = append(s.turn.events, harnessProjectEvent{at: event.Time, project: p})
			}
			if event.Kind == wire.AITurnEnd || event.Kind == wire.AISessionEnd {
				closeTurn(s, event.Time)
			}
		}
		s.last = event.Time
	}

	horizon := in.DataEnd
	if horizon.IsZero() || horizon.Before(in.Window.To) {
		horizon = in.Window.To
	}
	for _, event := range events {
		if event.Time.After(horizon) {
			horizon = event.Time
		}
	}
	for _, key := range order {
		s := sessions[key]
		if s.turn != nil {
			end := horizon
			if horizon.Sub(s.last) > agentTurnTimeout {
				end = s.last
			}
			closeTurn(s, end)
		}
	}

	start, end := minute.UTC(), minute.UTC().Add(time.Minute)
	var bestAt time.Time
	var best wire.Harness
	for _, key := range order {
		for _, turn := range sessions[key].finished {
			if !turn.start.Before(end) || !turn.end.After(start) || !supportedHarness(turn.harness) {
				continue
			}
			from := start.Add(-agentTurnTimeout)
			var latest harnessProjectEvent
			for _, named := range turn.events {
				if !named.at.Before(from) && named.at.Before(end) && named.project == project && named.at.After(latest.at) {
					latest = named
				}
			}
			if latest.at.IsZero() {
				continue
			}
			if latest.at.After(bestAt) || (latest.at.Equal(bestAt) && (best == "" || turn.harness < best)) {
				bestAt, best = latest.at, turn.harness
			}
		}
	}
	return string(best)
}

func isAgentMidTurn(kind wire.AIEventKind) bool {
	return kind == wire.AIToolStart || kind == wire.AIToolEnd || kind == wire.AIPermissionAsk
}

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

func supportedHarness(h wire.Harness) bool {
	switch h {
	case wire.HarnessClaudeCode, wire.HarnessCodex, wire.HarnessGeminiCLI,
		wire.HarnessOpenCode, wire.HarnessCursor, wire.HarnessCopilot:
		return true
	default:
		return false
	}
}
