package submitgrant

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/apneduniya/logbook/internal/server/httpapi"
)

// Per-user rate limits: a page asks for a grant per click, and an agent
// redeems one per preview or confirm, so both are far below these.
const (
	issueBurst      = 30 // refilled at 30 a minute
	redeemBurst     = 60 // refilled at 60 a minute
	limiterMaxUsers = 10_000
	limiterIdleTTL  = 10 * time.Minute
)

// Handler serves the grant routes.
type Handler struct {
	svc            *Service
	requireSession httpapi.Middleware
	requireAPIKey  httpapi.Middleware
	issueLimit     httpapi.Middleware
	redeemLimit    httpapi.Middleware
}

// NewHandler returns a Handler. requireSession must authenticate the
// browser session and enforce CSRF on POST; requireAPIKey must
// authenticate the agent's API key. Both put an httpapi.CurrentUser on the
// context.
func NewHandler(svc *Service, requireSession, requireAPIKey httpapi.Middleware) *Handler {
	issue := httpapi.NewRateLimiter(issueBurst/60.0, issueBurst, limiterMaxUsers, limiterIdleTTL)
	redeem := httpapi.NewRateLimiter(redeemBurst/60.0, redeemBurst, limiterMaxUsers, limiterIdleTTL)
	return &Handler{
		svc: svc, requireSession: requireSession, requireAPIKey: requireAPIKey,
		issueLimit:  issue.Middleware(httpapi.UserKey),
		redeemLimit: redeem.Middleware(httpapi.UserKey),
	}
}

// Register mounts the routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/me/submission-grants", httpapi.Chain(httpapi.Handle(h.issue), h.requireSession, h.issueLimit))
	mux.Handle("POST /api/v1/submission-grants/redeem", httpapi.Chain(httpapi.Handle(h.redeem), h.requireAPIKey, h.redeemLimit))
}

// scopeRequest is the body of an issue request, and part of a redeem one.
type scopeRequest struct {
	Action  string `json:"action"`
	Project string `json:"project"`
	From    string `json:"from"`
	To      string `json:"to"`
	Program string `json:"program"`
}

func (r scopeRequest) parse() (Scope, error) {
	return ParseScope(r.Action, r.Project, r.From, r.To, r.Program)
}

type redeemRequest struct {
	Grant string `json:"grant"`
	scopeRequest
}

func (h *Handler) issue(w http.ResponseWriter, r *http.Request) error {
	u, ok := httpapi.UserFrom(r.Context())
	if !ok {
		return httpapi.Errorf(http.StatusUnauthorized, nil, "not signed in")
	}
	var req scopeRequest
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	sc, err := req.parse()
	if err != nil {
		return mapError(err)
	}
	g, err := h.svc.Issue(r.Context(), u.ID, sc)
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	httpapi.WriteJSON(w, http.StatusCreated, g)
	return nil
}

func (h *Handler) redeem(w http.ResponseWriter, r *http.Request) error {
	u, ok := httpapi.UserFrom(r.Context())
	if !ok {
		return httpapi.Errorf(http.StatusUnauthorized, nil, "unauthorized")
	}
	var req redeemRequest
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	sc, err := req.parse()
	if err != nil {
		return mapError(err)
	}
	if err := h.svc.Redeem(r.Context(), u.ID, req.Grant, sc); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrInvalid):
		return httpapi.Errorf(http.StatusBadRequest, err, "%s", strings.TrimPrefix(err.Error(), ErrInvalid.Error()+": "))
	case errors.Is(err, ErrOtherAccount), errors.Is(err, ErrRefused):
		return httpapi.Errorf(http.StatusForbidden, err, "%s", err.Error())
	}
	return err
}
