package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
)

// AppReview is the information shown to the small Logbook app-review
// panel. It contains registration details, never credentials.
type AppReview struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	HomepageURL        string    `json:"homepage_url"`
	RedirectURIs       []string  `json:"redirect_uris"`
	Scopes             []string  `json:"scopes"`
	VerificationStatus string    `json:"verification_status"`
	VerificationNote   string    `json:"verification_note"`
	OwnerUsername      string    `json:"owner_username"`
	OwnerEmail         string    `json:"owner_email"`
	CreatedAt          time.Time `json:"created_at"`
}

// FraudRequest is a program's separate request for Fraud Squad access.
type FraudRequest struct {
	ID                uuid.UUID  `json:"id"`
	AppID             uuid.UUID  `json:"app_id"`
	AppName           string     `json:"app_name"`
	AppSlug           string     `json:"app_slug"`
	Organization      string     `json:"organization"`
	Purpose           string     `json:"purpose"`
	SlackIDs          []string   `json:"slack_ids"`
	ApplicantUsername string     `json:"applicant_username,omitempty"`
	ApplicantEmail    string     `json:"applicant_email,omitempty"`
	Status            string     `json:"status"`
	DecisionNote      string     `json:"decision_note"`
	CreatedAt         time.Time  `json:"created_at"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
}

// OAuthAppReviewQueue returns registrations awaiting a decision.
func (s *Service) OAuthAppReviewQueue(ctx context.Context) ([]AppReview, error) {
	rows, err := s.st.OAuthAppReviewQueue(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing OAuth apps for review: %w", err)
	}
	out := make([]AppReview, len(rows))
	for i, r := range rows {
		out[i] = AppReview{
			ID: r.ID, Name: r.Name, Slug: r.Slug, HomepageURL: r.HomepageUrl,
			RedirectURIs: r.RedirectUris, Scopes: r.Scopes, VerificationStatus: r.VerificationStatus,
			VerificationNote: r.VerificationNote, OwnerUsername: r.OwnerUsername,
			OwnerEmail: r.OwnerEmail, CreatedAt: r.CreatedAt,
		}
	}
	return out, nil
}

// RequestOAuthAppVerification moves an unverified or rejected app into the
// maker-admin review queue. Registration by itself never requests review.
func (s *Service) RequestOAuthAppVerification(ctx context.Context, owner, appID uuid.UUID) (App, error) {
	var out App
	err := s.st.InTx(ctx, func(q *db.Queries) error {
		cur, err := ownedApp(ctx, q, owner, appID)
		if err != nil {
			return err
		}
		if cur.VerificationStatus != "unverified" && cur.VerificationStatus != "rejected" {
			return ErrVerificationRequestUnavailable
		}
		now := s.now()
		a, err := q.OAuthAppRequestVerification(ctx, db.OAuthAppRequestVerificationParams{
			ID: appID, OwnerID: owner, RequestedAt: now,
		})
		if store.IsNotFound(err) {
			return ErrVerificationRequestUnavailable
		}
		if err != nil {
			return fmt.Errorf("requesting OAuth app verification: %w", err)
		}
		out = toApp(a, RoleOwner, cur.OwnerUsername)
		return audit(ctx, q, owner, "oauth_app.verification_request", appID, map[string]any{"slug": a.Slug})
	})
	return out, err
}

// ReviewOAuthApp records a verification decision and who made it. A maker
// admin can't decide on an app they own or review for (ErrOwnDecision).
func (s *Service) ReviewOAuthApp(ctx context.Context, reviewer, appID uuid.UUID, status, note string) error {
	status, note, err := reviewDecision(status, note)
	if err != nil {
		return err
	}
	if status != "verified" && status != "rejected" {
		return fmt.Errorf("%w: OAuth app decision must be verified or rejected", ErrInvalid)
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		if err := notAMember(ctx, q, reviewer, appID); err != nil {
			return err
		}
		app, err := q.OAuthAppSetVerification(ctx, db.OAuthAppSetVerificationParams{
			ID: appID, Status: status, Note: note, ReviewerID: pgUUID(reviewer), ReviewedAt: now,
		})
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("recording OAuth app verification: %w", err)
		}
		if status == "rejected" {
			if err := q.OAuthGrantsRevokeApp(ctx, db.OAuthGrantsRevokeAppParams{RevokedAt: now, AppID: appID}); err != nil {
				return fmt.Errorf("revoking grants for rejected OAuth app: %w", err)
			}
			if err := q.OAuthRequestsDeleteForApp(ctx, appID); err != nil {
				return fmt.Errorf("deleting pending requests for rejected OAuth app: %w", err)
			}
			if err := q.OAuthCodesBurnForApp(ctx, db.OAuthCodesBurnForAppParams{UsedAt: now, AppID: appID}); err != nil {
				return fmt.Errorf("burning codes for rejected OAuth app: %w", err)
			}
			if _, err := q.OAuthTokensRevokeApp(ctx, db.OAuthTokensRevokeAppParams{RevokedAt: now, AppID: appID}); err != nil {
				return fmt.Errorf("revoking tokens for rejected OAuth app: %w", err)
			}
			if err := q.FraudMembersDeleteApp(ctx, appID); err != nil {
				return fmt.Errorf("removing Fraud Squad members from rejected OAuth app: %w", err)
			}
			if err := q.OAuthAppRevokeFraudReview(ctx, db.OAuthAppRevokeFraudReviewParams{UpdatedAt: now, ID: appID}); err != nil {
				return fmt.Errorf("removing Fraud Squad scope from rejected OAuth app: %w", err)
			}
		}
		return audit(ctx, q, reviewer, "oauth_app.verify", appID, map[string]any{"status": status, "note": note, "slug": app.Slug})
	})
}

// FraudApplication returns the latest request for an app; nil means the
// owner has not applied yet. Other app members cannot read it.
func (s *Service) FraudApplication(ctx context.Context, owner, appID uuid.UUID) (*FraudRequest, error) {
	r, err := s.st.FraudApplicationForOwner(ctx, db.FraudApplicationForOwnerParams{UserID: owner, AppID: appID})
	if store.IsNotFound(err) {
		// Check ownership separately so a non-owner does not learn whether
		// another app has a Fraud Squad application.
		member, memberErr := memberApp(ctx, s.st, owner, appID)
		if memberErr != nil {
			return nil, memberErr
		}
		if member.Role != RoleOwner {
			return nil, ErrNotOwner
		}
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading Fraud Squad application: %w", err)
	}
	return &FraudRequest{
		ID: r.ID, AppID: r.AppID, Organization: r.Organization, Purpose: r.Purpose,
		SlackIDs: r.RequestedSlackIds, Status: r.Status, DecisionNote: r.DecisionNote,
		CreatedAt: r.CreatedAt, ReviewedAt: r.ReviewedAt,
	}, nil
}

// SubmitFraudApplication creates an application for an app owner. The
// Slack IDs are only checked for their form here: checking them against the
// app's members would tell the owner whose Slack ID is whose (they choose
// the members). The maker admin's approval checks that each one belongs to
// a current member.
func (s *Service) SubmitFraudApplication(ctx context.Context, owner, appID uuid.UUID, organization, purpose string, slackIDs []string) (FraudRequest, error) {
	organization, err := cleanApplicationText(organization, 120, "organization")
	if err != nil {
		return FraudRequest{}, err
	}
	purpose, err = cleanApplicationText(purpose, 2000, "purpose")
	if err != nil {
		return FraudRequest{}, err
	}
	slackIDs, err = cleanSlackIDs(slackIDs)
	if err != nil {
		return FraudRequest{}, err
	}
	now := s.now()
	var out FraudRequest
	err = s.st.InTx(ctx, func(q *db.Queries) error {
		if _, err := ownedApp(ctx, q, owner, appID); err != nil {
			return err
		}
		latest, err := q.FraudApplicationForOwner(ctx, db.FraudApplicationForOwnerParams{UserID: owner, AppID: appID})
		if err == nil && latest.Status == "pending" {
			return ErrFraudApplicationPending
		}
		if err != nil && !store.IsNotFound(err) {
			return fmt.Errorf("checking previous Fraud Squad applications: %w", err)
		}
		r, err := q.FraudApplicationInsert(ctx, db.FraudApplicationInsertParams{
			AppID: appID, Organization: organization, Purpose: purpose, SlackIds: slackIDs,
			SubmittedBy: owner, CreatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("creating Fraud Squad application: %w", err)
		}
		out = FraudRequest{ID: r.ID, AppID: r.AppID, Organization: r.Organization, Purpose: r.Purpose,
			SlackIDs: r.RequestedSlackIds, Status: r.Status, DecisionNote: r.DecisionNote, CreatedAt: r.CreatedAt}
		return audit(ctx, q, owner, "fraud_squad.apply", appID, map[string]any{"application_id": r.ID, "slack_ids": slackIDs})
	})
	if err != nil {
		return FraudRequest{}, err
	}
	return out, nil
}

// FraudApplicationQueue returns the pending requests for staff review.
func (s *Service) FraudApplicationQueue(ctx context.Context) ([]FraudRequest, error) {
	rows, err := s.st.FraudApplicationsForReview(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing Fraud Squad applications: %w", err)
	}
	out := make([]FraudRequest, len(rows))
	for i, r := range rows {
		out[i] = FraudRequest{
			ID: r.ID, AppID: r.AppID, AppName: r.AppName, AppSlug: r.AppSlug,
			Organization: r.Organization, Purpose: r.Purpose, SlackIDs: r.RequestedSlackIds,
			ApplicantUsername: r.ApplicantUsername, ApplicantEmail: r.ApplicantEmail,
			Status: r.Status, DecisionNote: r.DecisionNote, CreatedAt: r.CreatedAt, ReviewedAt: r.ReviewedAt,
		}
	}
	return out, nil
}

// ReviewFraudApplication records a staff decision. Approval atomically
// grants the app's fraud_review scope and replaces its Slack-ID membership.
// A maker admin can't decide on an application they sent, for an app they
// belong to, or naming their own Slack ID (ErrOwnDecision).
func (s *Service) ReviewFraudApplication(ctx context.Context, reviewer, requestID uuid.UUID, status, note string) error {
	status, note, err := reviewDecision(status, note)
	if err != nil {
		return err
	}
	if status != "approved" && status != "rejected" {
		return fmt.Errorf("%w: Fraud Squad decision must be approved or rejected", ErrInvalid)
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		pending, err := q.FraudApplicationForDecision(ctx, requestID)
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("reading Fraud Squad application: %w", err)
		}
		if pending.SubmittedBy == reviewer {
			return ErrOwnDecision
		}
		if err := notAMember(ctx, q, reviewer, pending.AppID); err != nil {
			return err
		}
		mine, err := q.UserSlackID(ctx, reviewer)
		if err != nil {
			return fmt.Errorf("reading the reviewer's Slack ID: %w", err)
		}
		if mine != "" && slices.Contains(pending.RequestedSlackIds, strings.ToUpper(mine)) {
			return ErrOwnDecision
		}
		r, err := q.FraudApplicationSetDecision(ctx, db.FraudApplicationSetDecisionParams{
			ID: requestID, Status: status, Note: note, ReviewerID: pgUUID(reviewer), ReviewedAt: &now,
		})
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("recording Fraud Squad decision: %w", err)
		}
		app, err := q.OAuthAppByID(ctx, r.AppID)
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("reading app for Fraud Squad decision: %w", err)
		}
		if status == "approved" {
			if app.VerificationStatus != "verified" {
				return fmt.Errorf("%w: verify the OAuth app before approving Fraud Squad access", ErrInvalid)
			}
			members, err := q.AppMembers(ctx, app.ID)
			if err != nil {
				return fmt.Errorf("checking approved Slack IDs: %w", err)
			}
			eligible := make(map[string]bool, len(members))
			for _, m := range members {
				if m.SlackID != "" {
					eligible[strings.ToUpper(m.SlackID)] = true
				}
			}
			for _, id := range r.RequestedSlackIds {
				if !eligible[id] {
					return fmt.Errorf("%w: Slack ID %s isn't linked to a current member of the app", ErrInvalid, id)
				}
			}
			if err := q.FraudMembersDeleteApp(ctx, app.ID); err != nil {
				return fmt.Errorf("replacing Fraud Squad membership: %w", err)
			}
			for _, id := range r.RequestedSlackIds {
				if err := q.FraudMemberInsert(ctx, db.FraudMemberInsertParams{
					AppID: app.ID, SlackID: id, ApplicationID: r.ID, AddedAt: now,
				}); err != nil {
					return fmt.Errorf("adding approved Fraud Squad member: %w", err)
				}
			}
			if err := q.OAuthAppGrantFraudReview(ctx, db.OAuthAppGrantFraudReviewParams{ID: app.ID, UpdatedAt: now}); err != nil {
				return fmt.Errorf("granting Fraud Squad OAuth scope: %w", err)
			}
		}
		return audit(ctx, q, reviewer, "fraud_squad.review", app.ID, map[string]any{
			"application_id": r.ID, "status": status, "note": note, "slack_ids": r.RequestedSlackIds,
		})
	})
}

// notAMember is ErrOwnDecision when user owns or reviews for the app.
func notAMember(ctx context.Context, q db.Querier, user, appID uuid.UUID) error {
	_, err := q.OAuthAppForMember(ctx, db.OAuthAppForMemberParams{UserID: user, ID: appID})
	switch {
	case err == nil:
		return ErrOwnDecision
	case store.IsNotFound(err):
		return nil
	}
	return fmt.Errorf("checking the reviewer's membership: %w", err)
}

// AuditFraudRead records one read through a Fraud Squad OAuth token. Values
// are bounded so search terms and unusually long paths cannot grow the audit
// table without limit.
func (s *Service) AuditFraudRead(ctx context.Context, userID, appID, tokenID uuid.UUID, subjects []uuid.UUID, method, path string, params map[string]string, status int) error {
	if len(method) > 16 {
		method = method[:16]
	}
	path = cutAuditString(path, 1024)
	params = boundedAuditParams(params)
	b, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("encoding Fraud Squad audit parameters: %w", err)
	}
	if status < -1<<31 || status > 1<<31-1 {
		return fmt.Errorf("fraud squad response status %d is outside int32 range", status)
	}
	if err := s.st.FraudAPIReadInsert(ctx, db.FraudAPIReadInsertParams{
		ActorUserID: pgtype.UUID{Bytes: userID, Valid: true}, OauthAppID: appID, OauthTokenID: tokenID,
		Method: method, Path: path, Params: b, Subjects: subjects, Status: int32(status),
	}); err != nil {
		return fmt.Errorf("writing Fraud Squad read audit: %w", err)
	}
	return nil
}

func boundedAuditParams(params map[string]string) map[string]string {
	const maxBytes = 4096
	const maxValue = 1024
	out := make(map[string]string)
	keys := slices.Sorted(maps.Keys(params))
	used := 2 // braces
	for _, key := range keys {
		value := cutAuditString(params[key], maxValue)
		pair, err := json.Marshal(map[string]string{key: value})
		if err != nil || used+len(pair) > maxBytes {
			continue
		}
		used += len(pair)
		out[key] = value
	}
	return out
}

func cutAuditString(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	return value[:limit]
}

func reviewDecision(status, note string) (string, string, error) {
	if status != "verified" && status != "rejected" && status != "approved" {
		return "", "", fmt.Errorf("%w: decision must be approved or rejected", ErrInvalid)
	}
	note = strings.TrimSpace(note)
	if !utf8.ValidString(note) || utf8.RuneCountInString(note) > 1000 || strings.IndexFunc(note, unicode.IsControl) >= 0 {
		return "", "", fmt.Errorf("%w: decision note must be at most 1000 characters without control characters", ErrInvalid)
	}
	return status, note, nil
}

func cleanApplicationText(raw string, maxRunes int, field string) (string, error) {
	value := strings.TrimSpace(raw)
	if !utf8.ValidString(value) || value == "" || utf8.RuneCountInString(value) > maxRunes || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("%w: %s must be 1-%d characters without control characters", ErrInvalid, field, maxRunes)
	}
	return value, nil
}

func cleanSlackIDs(ids []string) ([]string, error) {
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if !slackIDRe.MatchString(id) {
			return nil, fmt.Errorf("%w: select valid Slack member IDs", ErrInvalid)
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if len(out) == 0 || len(out) > MaxReviewers+1 {
		return nil, fmt.Errorf("%w: choose between 1 and %d Slack IDs", ErrInvalid, MaxReviewers+1)
	}
	return out, nil
}
