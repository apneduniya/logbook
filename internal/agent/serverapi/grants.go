package serverapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// GrantTimeout bounds redeeming a submission grant.
const GrantTimeout = 30 * time.Second

// ErrGrantRefused means the server refused a submission grant: unknown,
// expired, already used, issued for another request, or for another
// account than the API key's. The error says which.
var ErrGrantRefused = errors.New("the Logbook server refused the request from the page")

// GrantRedemption is the body of POST /api/v1/submission-grants/redeem: a
// grant the web app passed to the agent, and the step and request the
// agent is about to run for it.
type GrantRedemption struct {
	Grant string `json:"grant"`
	// Action is "preview" or "confirm".
	Action  string `json:"action"`
	Project string `json:"project"`
	From    string `json:"from"`
	To      string `json:"to"`
	Program string `json:"program"`
}

// RedeemGrant spends a submission grant with the agent's API key (ADR
// 0009, "Browser submissions"). It returns nil only when the server
// accepted it: issued to the key's user, for exactly this step and
// request, and not used before. A refusal is ErrGrantRefused with the
// server's reason, and a rejected key ErrKeyRejected.
func (c *Client) RedeemGrant(ctx context.Context, t Target, g GrantRedemption) error {
	ctx, cancel := context.WithTimeout(ctx, GrantTimeout)
	defer cancel()
	_, err := c.post(ctx, t, "/api/v1/submission-grants/redeem", g, nil, http.StatusNoContent)
	var e *Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &e) && e.Kind == KindRevoked: // 403 with a JSON error
		return fmt.Errorf("%w: %s", ErrGrantRefused, e.Message)
	case errors.As(err, &e) && e.Kind == KindAuth:
		return ErrKeyRejected
	}
	return fmt.Errorf("asking the server to check the request from the page: %w", err)
}
