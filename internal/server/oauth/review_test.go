package oauth_test

import (
	"fmt"
	"net/http"
	"testing"
)

// An application may name every member of an app: its owner and
// MaxReviewers reviewers. One more is refused with 400, never a 500 from
// the database.
func TestFraudApplicationSlackIDLimit(t *testing.T) {
	e := newEnv(t)
	owner := e.user("fiona")
	app := e.createApp(owner, "terra")
	ids := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("U%010d", i)
		}
		return out
	}
	send := func(n int) int {
		return e.do(http.MethodPost, "/api/v1/me/apps/"+app.ID+"/fraud-application", owner, mustJSON(map[string]any{
			"organization": "Fraud Squad", "purpose": "Checking hours", "slack_ids": ids(n),
		})).Code
	}
	if got := send(52); got != http.StatusBadRequest {
		t.Fatalf("52 Slack IDs = %d, want 400", got)
	}
	if got := send(51); got != http.StatusCreated {
		t.Fatalf("51 Slack IDs = %d, want 201", got)
	}
}
