package oauth

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
)

// RevokeOAuthAppVerification takes a verified app back to rejected, for a
// maker admin who finds it was wrongly verified. Every grant, unused code,
// pending consent request and token of the app stops working, client
// credentials included, and so does its Fraud Squad access. The owner can
// request verification again. ErrNotVerified when the app isn't verified.
// Audited oauth_app.verification_revoke.
func (s *Service) RevokeOAuthAppVerification(ctx context.Context, reviewer, appID uuid.UUID, note string) error {
	note, err := cleanApplicationText(note, 1000, "note")
	if err != nil {
		return err
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		app, err := lockForReview(ctx, q, appID)
		if err != nil {
			return err
		}
		if app.VerificationStatus != "verified" {
			return ErrNotVerified
		}
		if err := q.OAuthAppRevokeVerification(ctx, db.OAuthAppRevokeVerificationParams{
			Note: note, ReviewerID: pgUUID(reviewer), RevokedAt: now, ID: appID,
		}); err != nil {
			return fmt.Errorf("revoking OAuth app verification: %w", err)
		}
		n, err := revokeAllAccess(ctx, q, appID, reviewer, note, now)
		if err != nil {
			return err
		}
		return audit(ctx, q, reviewer, "oauth_app.verification_revoke", appID, map[string]any{
			"note": note, "tokens_revoked": n,
		})
	})
}

// RevokeFraudAccess ends an app's Fraud Squad access, for a maker admin:
// the app keeps its verification and its users' other access, but loses
// the fraud_review scope and its roster, and every code, consent request
// and token carrying fraud_review stops working. The owner can apply again.
// ErrNoFraudAccess when the app has none. Audited fraud_squad.revoke.
func (s *Service) RevokeFraudAccess(ctx context.Context, reviewer, appID uuid.UUID, note string) error {
	note, err := cleanApplicationText(note, 1000, "note")
	if err != nil {
		return err
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		app, err := lockForReview(ctx, q, appID)
		if err != nil {
			return err
		}
		if !slices.Contains(app.Scopes, ScopeFraudReview) {
			return ErrNoFraudAccess
		}
		n, err := endFraudAccess(ctx, q, appID, reviewer, note, now)
		if err != nil {
			return err
		}
		return audit(ctx, q, reviewer, "fraud_squad.revoke", appID, map[string]any{
			"note": note, "tokens_revoked": n,
		})
	})
}

// lockForReview locks a live app for a maker admin's change, or ErrNotFound.
func lockForReview(ctx context.Context, q *db.Queries, appID uuid.UUID) (db.OAuthAppLockForReviewRow, error) {
	app, err := q.OAuthAppLockForReview(ctx, appID)
	if store.IsNotFound(err) {
		return app, ErrNotFound
	}
	if err != nil {
		return app, fmt.Errorf("locking app: %w", err)
	}
	return app, nil
}

// revokeAllAccess ends all access through the app: its Fraud Squad approval
// (endFraudApproval, with reviewer and note), then every pending consent
// request, grant, unused code and token, client-credentials tokens
// included, in the package's lock order. It returns how many tokens it
// revoked. The caller holds the app's row lock.
//
// The requests go before the grants: consent (Decide) deletes its request
// and then locks the user's grant, so a transaction that locked a grant
// first and then waited for that request deadlocked with it.
func revokeAllAccess(ctx context.Context, q *db.Queries, appID, reviewer uuid.UUID, note string, now time.Time) (int64, error) {
	if err := endFraudApproval(ctx, q, appID, reviewer, note, now); err != nil {
		return 0, err
	}
	if err := q.OAuthRequestsDeleteForApp(ctx, appID); err != nil {
		return 0, fmt.Errorf("deleting pending requests: %w", err)
	}
	// Grants, then codes, then tokens: the order RevokeGrant takes them in.
	// A revoked grant's scopes, fraud_review included, are never used again:
	// consent after a revocation starts the grant over (recordGrant).
	if err := q.OAuthGrantsRevokeApp(ctx, db.OAuthGrantsRevokeAppParams{RevokedAt: now, AppID: appID}); err != nil {
		return 0, fmt.Errorf("revoking grants: %w", err)
	}
	if err := q.OAuthCodesBurnForApp(ctx, db.OAuthCodesBurnForAppParams{UsedAt: now, AppID: appID}); err != nil {
		return 0, fmt.Errorf("burning codes: %w", err)
	}
	n, err := q.OAuthTokensRevokeApp(ctx, db.OAuthTokensRevokeAppParams{RevokedAt: now, AppID: appID})
	if err != nil {
		return 0, fmt.Errorf("revoking tokens: %w", err)
	}
	return n, nil
}

// endFraudApproval takes the fraud_review scope off the app, marks its
// approved Fraud Squad application revoked with note and deletes its
// roster: the part of ending its Fraud Squad access that comes before
// requests, grants, codes and tokens in the package's lock order. reviewer
// is the maker admin, or uuid.Nil when the owner's edit of the app ended
// it. The caller holds the app's row lock.
func endFraudApproval(ctx context.Context, q *db.Queries, appID, reviewer uuid.UUID, note string, now time.Time) error {
	if err := q.OAuthAppRevokeFraudReview(ctx, db.OAuthAppRevokeFraudReviewParams{UpdatedAt: now, ID: appID}); err != nil {
		return fmt.Errorf("removing the fraud_review scope: %w", err)
	}
	if err := q.FraudApplicationsRevokeApproved(ctx, db.FraudApplicationsRevokeApprovedParams{
		Note: note, ReviewerID: pgUUID(reviewer), RevokedAt: &now, AppID: appID,
	}); err != nil {
		return fmt.Errorf("marking the Fraud Squad application revoked: %w", err)
	}
	if err := q.FraudMembersDeleteApp(ctx, appID); err != nil {
		return fmt.Errorf("removing the Fraud Squad roster: %w", err)
	}
	return nil
}

// endFraudAccess takes away the app's Fraud Squad access: its approval
// (endFraudApproval), fraud_review in its grants (users consent again if it
// comes back), and every pending consent request, unused code and token
// carrying fraud_review. It returns how many tokens it revoked. The caller
// holds the app's row lock.
func endFraudAccess(ctx context.Context, q *db.Queries, appID, reviewer uuid.UUID, note string, now time.Time) (int64, error) {
	if err := endFraudApproval(ctx, q, appID, reviewer, note, now); err != nil {
		return 0, err
	}
	if err := q.OAuthRequestsDeleteFraudReview(ctx, appID); err != nil {
		return 0, fmt.Errorf("deleting fraud_review consent requests: %w", err)
	}
	if err := q.OAuthGrantsDropFraudReview(ctx, db.OAuthGrantsDropFraudReviewParams{UpdatedAt: now, AppID: appID}); err != nil {
		return 0, fmt.Errorf("removing fraud_review from grants: %w", err)
	}
	if err := q.OAuthCodesBurnFraudReview(ctx, db.OAuthCodesBurnFraudReviewParams{UsedAt: now, AppID: appID}); err != nil {
		return 0, fmt.Errorf("burning fraud_review codes: %w", err)
	}
	n, err := q.OAuthTokensRevokeFraudReview(ctx, db.OAuthTokensRevokeFraudReviewParams{RevokedAt: now, AppID: appID})
	if err != nil {
		return 0, fmt.Errorf("revoking fraud_review tokens: %w", err)
	}
	return n, nil
}
