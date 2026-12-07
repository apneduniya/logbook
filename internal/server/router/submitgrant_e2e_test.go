package router_test

import (
	"net/http"
	"testing"
)

// apiKey makes an API key for user, as the web UI's settings page does.
func (s *server) apiKey(user *browser) string {
	s.t.Helper()
	b := s.expect(request{method: http.MethodPost, target: "/api/v1/api_keys", browser: user, body: `{"name": "laptop"}`}, http.StatusCreated)
	return decode[map[string]any](s.t, b)["key"].(string)
}

// TestSubmissionGrantFlow runs a grant through the real routes (ADR 0009,
// "Browser submissions"): the web app asks for it with its session and
// CSRF token, from the web origin; the agent redeems it once with the same
// user's API key, on a route browsers never call.
func TestSubmissionGrantFlow(t *testing.T) {
	s := newServer(t)
	orpheus, fiona := s.signIn("orpheus"), s.signIn("fiona")
	orpheusKey, fionaKey := s.apiKey(orpheus), s.apiKey(fiona)
	const scope = `"action": "confirm", "project": "logbook", "from": "2026-06-01", "to": "2026-06-30", "program": ""`
	const issue, redeem = "/api/v1/me/submission-grants", "/api/v1/submission-grants/redeem"

	noCSRF := &browser{id: orpheus.id, cookie: orpheus.cookie}
	s.expect(request{method: http.MethodPost, target: issue, browser: noCSRF, body: `{` + scope + `}`}, http.StatusForbidden)
	s.expect(request{method: http.MethodPost, target: issue, bearer: orpheusKey, body: `{` + scope + `}`}, http.StatusUnauthorized)

	rec := s.do(request{method: http.MethodPost, target: issue, browser: orpheus, body: `{` + scope + `}`, origin: webOrigin})
	if rec.Code != http.StatusCreated || rec.Header().Get("Access-Control-Allow-Origin") != webOrigin {
		t.Fatalf("issue = %d %s, CORS %q", rec.Code, rec.Body, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	grant := decode[map[string]any](t, rec.Body.Bytes())["grant"].(string)
	body := `{"grant": "` + grant + `", ` + scope + `}`

	s.expect(request{method: http.MethodPost, target: redeem, bearer: fionaKey, body: body}, http.StatusForbidden)
	s.expect(request{method: http.MethodPost, target: redeem, browser: orpheus, body: body}, http.StatusUnauthorized)
	rec = s.do(request{method: http.MethodPost, target: redeem, bearer: orpheusKey, body: body, origin: webOrigin})
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("redeem = %d %s, CORS %q", rec.Code, rec.Body, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	s.expect(request{method: http.MethodPost, target: redeem, bearer: orpheusKey, body: body}, http.StatusForbidden)
}
