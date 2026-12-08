package submissions

import (
	"errors"
	"testing"
)

// A question names exactly one account in a valid form, and matches only
// that account: usernames without case, Slack IDs in upper case. A Slack ID
// asked of an account that linked none can't be told either way.
func TestSubmitterQuery(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		q               SubmitterQuery
		invalid         bool
		username, slack string
		// answer is "yes", "no" or "can't tell".
		answer string
	}{
		{name: "the username", q: SubmitterQuery{Username: "alice"}, username: "alice", answer: "yes"},
		{name: "the username in another case", q: SubmitterQuery{Username: " Alice "}, username: "alice", answer: "yes"},
		{name: "another username", q: SubmitterQuery{Username: "alicia"}, username: "alice", answer: "no"},
		{name: "a username of an account without Slack", q: SubmitterQuery{Username: "alice"}, username: "alice", slack: "", answer: "yes"},
		{name: "the Slack ID", q: SubmitterQuery{SlackID: "U0ALICE0001"}, slack: "U0ALICE0001", answer: "yes"},
		{name: "the Slack ID in lower case", q: SubmitterQuery{SlackID: " u0alice0001"}, slack: "U0ALICE0001", answer: "yes"},
		{name: "another Slack ID", q: SubmitterQuery{SlackID: "U0BOB000001"}, slack: "U0ALICE0001", answer: "no"},
		{name: "a Slack ID of an account with none", q: SubmitterQuery{SlackID: "U0ALICE0001"}, slack: "", answer: "can't tell"},
		{name: "a Slack ID against the username", q: SubmitterQuery{SlackID: "U0ALICE0001"}, username: "U0ALICE0001", answer: "can't tell"},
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
			got := "can't tell"
			if a := q.answer(tc.username, tc.slack); a != nil && *a {
				got = "yes"
			} else if a != nil {
				got = "no"
			}
			if got != tc.answer {
				t.Fatalf("answer(%q, %q) = %s, want %s", tc.username, tc.slack, got, tc.answer)
			}
		})
	}
}
