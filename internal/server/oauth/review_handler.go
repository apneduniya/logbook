package oauth

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/httpapi"
)

func (h *Handler) adminPanelUser(r *http.Request) (uuid.UUID, error) {
	u, ok := httpapi.UserFrom(r.Context())
	if !ok {
		return uuid.Nil, httpapi.Errorf(http.StatusUnauthorized, nil, "not signed in")
	}
	if !h.isAdminPanelUser(u) {
		return uuid.Nil, httpapi.Errorf(http.StatusForbidden, nil, "this account cannot access the Logbook admin panel")
	}
	return u.ID, nil
}

func (h *Handler) reviewAccess(w http.ResponseWriter, r *http.Request) error {
	u, ok := httpapi.UserFrom(r.Context())
	if !ok {
		return httpapi.Errorf(http.StatusUnauthorized, nil, "not signed in")
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"can_access_admin_panel": h.isAdminPanelUser(u)})
	return nil
}

func (h *Handler) getFraudApplication(w http.ResponseWriter, r *http.Request) error {
	user, err := currentUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	application, err := h.svc.FraudApplication(r.Context(), user, id)
	if err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]*FraudRequest{"application": application})
	return nil
}

func (h *Handler) submitFraudApplication(w http.ResponseWriter, r *http.Request) error {
	user, err := currentUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req struct {
		Organization string   `json:"organization"`
		Purpose      string   `json:"purpose"`
		SlackIDs     []string `json:"slack_ids"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	application, err := h.svc.SubmitFraudApplication(r.Context(), user, id, req.Organization, req.Purpose, req.SlackIDs)
	if err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusCreated, map[string]FraudRequest{"application": application})
	return nil
}

func (h *Handler) reviewOAuthApps(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.adminPanelUser(r); err != nil {
		return err
	}
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	apps, err := h.svc.OAuthAppsForReview(r.Context(), status)
	if err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string][]AppReview{"apps": apps})
	return nil
}

func (h *Handler) decideOAuthApp(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req struct {
		Status  string `json:"status"`
		Note    string `json:"note"`
		Version string `json:"version"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.ReviewOAuthApp(r.Context(), reviewer, id, AppDecision{
		Status: req.Status, Note: req.Note, Version: req.Version,
	}); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": req.Status})
	return nil
}

// revocation is the body of a maker admin's revocation: why, shown to the
// app's owner.
type revocation struct {
	Note string `json:"note"`
}

func (h *Handler) revokeOAuthAppVerification(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req revocation
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.RevokeOAuthAppVerification(r.Context(), reviewer, id, req.Note); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "rejected"})
	return nil
}

func (h *Handler) revokeFraudAccess(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req revocation
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.RevokeFraudAccess(r.Context(), reviewer, id, req.Note); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
	return nil
}

func (h *Handler) reviewFraudApplications(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.adminPanelUser(r); err != nil {
		return err
	}
	applications, err := h.svc.FraudApplicationQueue(r.Context())
	if err != nil {
		return err
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string][]FraudRequest{"applications": applications})
	return nil
}

func (h *Handler) decideFraudApplication(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.ReviewFraudApplication(r.Context(), reviewer, id, req.Status, req.Note); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": req.Status})
	return nil
}

func (h *Handler) integrityReports(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.adminPanelUser(r); err != nil {
		return err
	}
	reports, err := h.svc.IntegrityReportQueue(r.Context(), h.reviewLinks)
	if err != nil {
		return err
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string][]IntegrityReport{"reports": reports})
	return nil
}

func (h *Handler) dismissIntegrityReport(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var req struct {
		Note string `json:"note"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.DismissIntegrityReport(r.Context(), reviewer, id, req.Note); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "dismissed"})
	return nil
}

func (h *Handler) bannedAccounts(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.adminPanelUser(r); err != nil {
		return err
	}
	accounts, err := h.svc.BannedAccounts(r.Context())
	if err != nil {
		return err
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string][]BannedAccount{"accounts": accounts})
	return nil
}

func (h *Handler) banUser(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	var req struct {
		Username string     `json:"username"`
		SlackID  string     `json:"slack_id"`
		ReportID *uuid.UUID `json:"report_id"`
		Reason   string     `json:"reason"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	who := BanTarget{Username: req.Username, SlackID: req.SlackID}
	if req.ReportID != nil {
		who.ReportID = *req.ReportID
	}
	account, err := h.svc.BanUser(r.Context(), reviewer, who, req.Reason, h.isAdminPanelSlackID)
	if err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]BannedAccount{"account": account})
	return nil
}

func (h *Handler) unbanUser(w http.ResponseWriter, r *http.Request) error {
	reviewer, err := h.adminPanelUser(r)
	if err != nil {
		return err
	}
	var req struct {
		Username string `json:"username"`
		SlackID  string `json:"slack_id"`
	}
	if err := httpapi.DecodeJSON(w, r, &req); err != nil {
		return err
	}
	if err := h.svc.UnbanUser(r.Context(), reviewer, BanTarget{Username: req.Username, SlackID: req.SlackID}); err != nil {
		return mapError(err)
	}
	noStore(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"status": "unbanned"})
	return nil
}
