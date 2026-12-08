package localapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/apneduniya/logbook/internal/agent/devicekey"
	"github.com/apneduniya/logbook/internal/agent/serverapi"
	"github.com/apneduniya/logbook/internal/agent/websubmit"
)

// Routes the paired web origin may call (ADR 0009, "Browser submissions").
const (
	statusPath  = "/local/v1/status"
	previewPath = "/local/v1/submissions/preview"
	confirmPath = "/local/v1/submissions/confirm"
)

// GrantHeader carries the submission grant the web app got from the
// server for this one step.
const GrantHeader = "X-Logbook-Grant"

// CapabilityBrowserSubmit is listed in the status's capabilities when the
// web app can start submissions through this agent.
const CapabilityBrowserSubmit = "browser_submit"

// maxSubmissionBody bounds a preview or confirm request.
const maxSubmissionBody = 16 << 10

// Submitter runs the submissions the web app starts. *websubmit.Service
// satisfies it.
type Submitter interface {
	Preview(ctx context.Context, grant string, req websubmit.Request) (websubmit.Preview, error)
	Confirm(ctx context.Context, grant, previewID string, req websubmit.Request) (websubmit.Result, error)
}

// confirmRequest is the body of a confirm: the request again, and the
// preview it confirms.
type confirmRequest struct {
	websubmit.Request
	PreviewID string `json:"preview_id"`
}

var previewIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (s *Server) submitPreview(w http.ResponseWriter, r *http.Request) {
	grant, ok := grantFrom(w, r)
	if !ok {
		return
	}
	var in websubmit.Request
	if !decodeSubmission(w, r, &in) || !complete(w, in) {
		return
	}
	p, err := s.opt.Submitter.Preview(r.Context(), grant, in)
	if err != nil {
		s.submissionFailed(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) submitConfirm(w http.ResponseWriter, r *http.Request) {
	grant, ok := grantFrom(w, r)
	if !ok {
		return
	}
	var in confirmRequest
	if !decodeSubmission(w, r, &in) || !complete(w, in.Request) {
		return
	}
	if !previewIDRe.MatchString(in.PreviewID) {
		writeError(w, http.StatusBadRequest, "preview the submission first")
		return
	}
	res, err := s.opt.Submitter.Confirm(r.Context(), grant, in.PreviewID, in.Request)
	if err != nil {
		s.submissionFailed(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// grantFrom reads the grant header, answering 401 without one.
func grantFrom(w http.ResponseWriter, r *http.Request) (string, bool) {
	g := strings.TrimSpace(r.Header.Get(GrantHeader))
	if g == "" || len(g) > 256 {
		writeError(w, http.StatusUnauthorized, "start the submission from the Logbook website")
		return "", false
	}
	return g, true
}

// decodeSubmission reads one small JSON object with no unknown fields
// into v, answering 400 otherwise.
func decodeSubmission(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSubmissionBody))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "send the project, days and program as JSON")
		return false
	}
	if err := d.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "send one JSON object")
		return false
	}
	return true
}

// complete checks a request names a project and both days, answering 400
// otherwise. Package submit checks the rest.
func complete(w http.ResponseWriter, in websubmit.Request) bool {
	if strings.TrimSpace(in.Project) == "" || in.From == "" || in.To == "" {
		writeError(w, http.StatusBadRequest, "the project and both days are required")
		return false
	}
	return true
}

// submissionFailed answers a failed preview or confirm: 403 when the
// server refused the grant or the agent's key, 409 when the agent can't
// take it now (busy, not signed in or registered, a stale or changed
// preview), and 422 for anything submit refused, with its reason.
func (s *Server) submissionFailed(w http.ResponseWriter, r *http.Request, err error) {
	s.opt.Logger.WarnContext(r.Context(), "browser submission failed", "path", r.URL.Path, "err", err)
	status := http.StatusUnprocessableEntity
	switch {
	case errors.Is(err, serverapi.ErrGrantRefused), errors.Is(err, serverapi.ErrKeyRejected):
		status = http.StatusForbidden
	case errors.Is(err, websubmit.ErrBusy), errors.Is(err, websubmit.ErrStale), errors.Is(err, websubmit.ErrChanged),
		errors.Is(err, websubmit.ErrNotSignedIn), errors.Is(err, devicekey.ErrNotRegistered), errors.Is(err, devicekey.ErrRevoked):
		status = http.StatusConflict
	}
	writeError(w, status, err.Error())
}
