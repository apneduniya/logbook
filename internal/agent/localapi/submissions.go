package localapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// SubmissionRequest is the user's project and UTC date range, selected in
// the Logbook web app. Evidence stays on this device until the user confirms.
type SubmissionRequest struct {
	Project string `json:"project"`
	From    string `json:"from"`
	To      string `json:"to"`
	Program string `json:"program"`
}

// SubmissionRunner previews or uploads a request using the local device's
// signed evidence and credentials.
type SubmissionRunner func(context.Context, SubmissionRequest, bool) (string, error)

type submissionReply struct {
	Summary string `json:"summary"`
}

func (s *Server) submitPreview(w http.ResponseWriter, r *http.Request) {
	s.runSubmission(w, r, true)
}

func (s *Server) submitConfirm(w http.ResponseWriter, r *http.Request) {
	s.runSubmission(w, r, false)
}

func (s *Server) runSubmission(w http.ResponseWriter, r *http.Request, preview bool) {
	if s.opt.Submit == nil {
		writeError(w, http.StatusServiceUnavailable, "submission is unavailable")
		return
	}
	var in SubmissionRequest
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "send project and date range as JSON")
		return
	}
	if err := d.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "send one JSON object")
		return
	}
	if strings.TrimSpace(in.Project) == "" || in.From == "" || in.To == "" {
		writeError(w, http.StatusBadRequest, "project and both dates are required")
		return
	}
	summary, err := s.opt.Submit(r.Context(), in, preview)
	if err != nil {
		s.opt.Logger.WarnContext(r.Context(), "browser submission request failed", "preview", preview, "err", err)
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, submissionReply{Summary: summary})
}
