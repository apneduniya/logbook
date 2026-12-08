package serverapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestRedeemGrant(t *testing.T) {
	g := GrantRedemption{Grant: "g", Action: "preview", Project: "terra bot", From: "2026-11-01", To: "2026-11-20", Program: "terra"}
	srv, rec := submitServer(t, http.StatusNoContent, "", nil)
	if err := New(srv.Client(), "ua").RedeemGrant(t.Context(), Target{BaseURL: srv.URL, APIKey: "k"}, g); err != nil {
		t.Fatal(err)
	}
	var sent GrantRedemption
	if err := json.Unmarshal([]byte(rec.body), &sent); err != nil || sent != g {
		t.Fatalf("sent %s, %v", rec.body, err)
	}
	if rec.method != http.MethodPost || rec.path != "/api/v1/submission-grants/redeem" || rec.auth != "Bearer k" {
		t.Fatalf("request = %+v", rec)
	}

	tests := []struct {
		name   string
		status int
		body   string
		want   error
		text   string
	}{
		{"refused", 403, `{"error":"the submission grant is for a different Logbook account than this agent's API key"}`, ErrGrantRefused, "different Logbook account"},
		{"key rejected", 401, `{"error":"invalid API key"}`, ErrKeyRejected, ""},
		{"school filter", 403, `<html>blocked</html>`, nil, "check the request"},
		{"server down", 503, ``, nil, "check the request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := submitServer(t, tt.status, tt.body, nil)
			err := New(srv.Client(), "ua").RedeemGrant(t.Context(), Target{BaseURL: srv.URL, APIKey: "k"}, g)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) || (tt.want == nil && errors.Is(err, ErrGrantRefused)) ||
				!strings.Contains(err.Error(), tt.text) {
				t.Fatalf("RedeemGrant = %v, want %v with %q", err, tt.want, tt.text)
			}
		})
	}
}
