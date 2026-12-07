package submissions

import (
	"errors"
	"testing"
)

// A question names exactly one account in a valid form, and matches only
// that account: usernames without case, Slack IDs in upper case, and never
// an account that linked no Slack ID.
func TestSubmitterQuery(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		q               SubmitterQuery
		invalid         bool
		username, slack string
		match           bool
	}{
		{name: "the username", q: SubmitterQuery{Username: "alice"}, username: "alice", match: true},
		{name: "the username in another case", q: SubmitterQuery{Username: " Alice "}, username: "alice", match: true},
		{name: "another username", q: SubmitterQuery{Username: "alicia"}, username: "alice"},
		{name: "the Slack ID", q: SubmitterQuery{SlackID: "U0ALICE0001"}, slack: "U0ALICE0001", match: true},
		{name: "the Slack ID in lower case", q: SubmitterQuery{SlackID: " u0alice0001"}, slack: "U0ALICE0001", match: true},
		{name: "another Slack ID", q: SubmitterQuery{SlackID: "U0BOB000001"}, slack: "U0ALICE0001"},
		{name: "a Slack ID of an account with none", q: SubmitterQuery{SlackID: "U0ALICE0001"}, slack: ""},
		{name: "a Slack ID against the username", q: SubmitterQuery{SlackID: "U0ALICE0001"}, username: "U0ALICE0001"},
		{name: "nothing", q: SubmitterQuery{Username: "  "}, invalid: true},
		{name: "both", q: SubmitterQuery{Username: "alice", SlackID: "U0ALICE0001"}, invalid: true},
		{name: "a username with a space", q: SubmitterQuery{Username: "al ice"}, invalid: true},
		{name: "a one-letter username", q: SubmitterQuery{Username: "a"}, invalid: true},
		{name: "a Slack channel id", q: SubmitterQuery{SlackID: "C0ALICE0001"}, invalid: true},
		{name: "a short Slack ID", q: SubmitterQuery{SlackID: "U0ALICE"}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			q, err := tc.q.clean()
			if tc.invalid {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("clean() = %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := q.matches(tc.username, tc.slack); got != tc.match {
				t.Fatalf("matches(%q, %q) = %v, want %v", tc.username, tc.slack, got, tc.match)
			}
		})
	}
}
