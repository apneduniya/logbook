package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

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
	// RejectedAt is when a maker admin last rejected the app or revoked its
	// verification, null once one verifies it: a pending app with it was
	// rejected before, and VerificationNote says why.
	RejectedAt    *time.Time `json:"rejected_at"`
	OwnerUsername string     `json:"owner_username"`
	OwnerEmail    string     `json:"owner_email"`
	// FraudSlackIDs is the app's approved Fraud Squad roster.
	FraudSlackIDs []string  `json:"fraud_slack_ids"`
	CreatedAt     time.Time `json:"created_at"`
	// Version names the name, homepage, redirect URIs and scopes shown
	// here (appVersion). A decision sends it back, and is refused when the
	// app no longer has them.
	Version string `json:"version"`
}

// appVersion names what a maker admin reviews of an app: its name,
// homepage, redirect URIs and scopes. It is opaque to clients.
func appVersion(name, homepage string, redirectURIs, scopes []string) string {
	// Strings and slices of strings always encode, so the error is nil.
	b, _ := json.Marshal([]any{name, homepage, redirectURIs, scopes})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:16])
}

// AppDecision is a maker admin's decision on an app waiting for review.
type AppDecision struct {
	// Status is verified or rejected.
	Status string
	// Note is shown to the app's owner.
	Note string
	// Version is the AppReview.Version the maker admin reviewed.
	Version string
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

// reviewStatuses are the verification statuses the maker Admin panel lists
// apps by: the queue, and the decided apps whose verification can be
// revoked or requested again.
var reviewStatuses = []string{"pending", "verified", "rejected"}

// OAuthAppsForReview lists live apps with one verification status for the
// maker Admin panel, oldest first.
func (s *Service) OAuthAppsForReview(ctx context.Context, status string) ([]AppReview, error) {
	if !slices.Contains(reviewStatuses, status) {
		return nil, fmt.Errorf("%w: status must be pending, verified or rejected", ErrInvalid)
	}
	rows, err := s.st.OAuthAppsForReview(ctx, status)
	if err != nil {
		return nil, fmt.Errorf("listing OAuth apps for review: %w", err)
	}
	out := make([]AppReview, len(rows))
	for i, r := range rows {
		out[i] = AppReview{
			ID: r.ID, Name: r.Name, Slug: r.Slug, HomepageURL: r.HomepageUrl,
			RedirectURIs: r.RedirectUris, Scopes: r.Scopes, VerificationStatus: r.VerificationStatus,
			VerificationNote: r.VerificationNote, RejectedAt: r.RejectedAt, OwnerUsername: r.OwnerUsername,
			OwnerEmail: r.OwnerEmail, FraudSlackIDs: r.FraudSlackIds, CreatedAt: r.CreatedAt,
			Version: appVersion(r.Name, r.HomepageUrl, r.RedirectUris, r.Scopes),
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
// The decision applies to the version of the app the maker admin reviewed:
// ErrAppChanged when the app's name, homepage, redirect URIs or scopes
// changed since (the owner edited it and asked again), ErrNotFound when it
// isn't waiting for review any more.
func (s *Service) ReviewOAuthApp(ctx context.Context, reviewer, appID uuid.UUID, d AppDecision) error {
	status, note, err := reviewDecision(d.Status, d.Note)
	if err != nil {
		return err
	}
	if status != "verified" && status != "rejected" {
		return fmt.Errorf("%w: OAuth app decision must be verified or rejected", ErrInvalid)
	}
	if d.Version == "" {
		return fmt.Errorf("%w: version is required: send the version of the app you reviewed", ErrInvalid)
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		cur, err := lockForReview(ctx, q, appID)
		if err != nil {
			return err
		}
		if cur.VerificationStatus != "pending" {
			return ErrNotFound
		}
		if err := notAMember(ctx, q, reviewer, appID); err != nil {
			return err
		}
		if appVersion(cur.Name, cur.HomepageUrl, cur.RedirectUris, cur.Scopes) != d.Version {
			return ErrAppChanged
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
			if _, err := revokeAllAccess(ctx, q, appID, reviewer, note, now); err != nil {
				return err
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
//
// The app is locked first (lockForReview), then the application, then the
// roster, the package's lock order: every revocation, edit and member
// removal locks the app before the roster too, so none of them can commit
// between this check that the app is verified and the roster it writes,
// nor deadlock with it.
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
		appID, err := q.FraudApplicationAppID(ctx, requestID)
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("reading Fraud Squad application: %w", err)
		}
		app, err := lockForReview(ctx, q, appID)
		if err != nil {
			return err
		}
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
		errNotVerified := fmt.Errorf("%w: verify the OAuth app before approving Fraud Squad access", ErrInvalid)
		if status == "approved" {
			if app.VerificationStatus != "verified" {
				return errNotVerified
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
			granted, err := q.OAuthAppGrantFraudReview(ctx, db.OAuthAppGrantFraudReviewParams{ID: app.ID, UpdatedAt: now})
			if err != nil {
				return fmt.Errorf("granting Fraud Squad OAuth scope: %w", err)
			}
			if granted == 0 {
				// The app's lock keeps it as checked above; this only makes
				// sure fraud_review never goes to an app that isn't verified.
				return errNotVerified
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
