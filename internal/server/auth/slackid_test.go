package auth_test

import (
	"context"
	"testing"
)

// slackIDOf returns the Slack ID stored for an HCA identity.
func (e *env) slackIDOf(hcaID string) string {
	e.t.Helper()
	var id string
	if err := e.st.Pool.QueryRow(context.Background(), `SELECT slack_id FROM users WHERE hca_id = $1`, hcaID).Scan(&id); err != nil {
		e.t.Fatalf("reading %s's Slack ID: %v", hcaID, err)
	}
	return id
}

// HCA's Slack ID is stored in upper case, and only when it is a Slack member
// ID.
func TestSignInStoresSlackID(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct{ id, reported, want string }{
		{"ident!a", "U0123ABCDE", "U0123ABCDE"},
		{"ident!b", " u0456defgh ", "U0456DEFGH"},
		{"ident!c", "", ""},
		{"ident!d", "not a slack id", ""},
	} {
		e.login(fakeIdentity{ID: tc.id, FirstName: "Pat", SlackID: tc.reported})
		if got := e.slackIDOf(tc.id); got != tc.want {
			t.Errorf("%q stored as %q, want %q", tc.reported, got, tc.want)
		}
	}
}

// Two accounts reporting the same Slack ID both sign in: the first keeps
// it, the other signs in without it, never a 500 (oauth-9).
func TestSlackIDHeldByAnotherAccount(t *testing.T) {
	e := newEnv(t)
	e.login(fakeIdentity{ID: "ident!a", FirstName: "Ada", SlackID: "U0SHARED001"})
	existing := e.login(fakeIdentity{ID: "ident!c", FirstName: "Cy"})

	// A new account, in either case.
	e.login(fakeIdentity{ID: "ident!b", FirstName: "Bo", SlackID: "u0shared001"})
	// An existing account whose identity now reports it.
	again := e.login(fakeIdentity{ID: "ident!c", FirstName: "Cy", SlackID: "U0SHARED001"})
	if again.userID != existing.userID {
		t.Fatalf("existing account signed in as %s, want %s", again.userID, existing.userID)
	}
	for id, want := range map[string]string{"ident!a": "U0SHARED001", "ident!b": "", "ident!c": ""} {
		if got := e.slackIDOf(id); got != want {
			t.Errorf("%s's Slack ID = %q, want %q", id, got, want)
		}
	}
	// The holder keeps signing in with it.
	e.login(fakeIdentity{ID: "ident!a", FirstName: "Ada", SlackID: "U0SHARED001"})
}
