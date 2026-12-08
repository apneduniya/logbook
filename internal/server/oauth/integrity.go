package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
	"github.com/google/uuid"
)

// IntegrityReport is a server-replayed mismatch waiting for maker review.
// It intentionally contains a summary, not evidence patterns that could be
// used to tune a modified client around the checks.
type IntegrityReport struct {
	ID              uuid.UUID `json:"id"`
	SubmissionID    uuid.UUID `json:"submission_id"`
	UserID          uuid.UUID `json:"user_id"`
	Username        string    `json:"username"`
	SlackID         string    `json:"slack_id"`
	Project         string    `json:"project"`
	MismatchMinutes int32     `json:"mismatch_minutes"`
	Finding         string    `json:"finding"`
	CreatedAt       time.Time `json:"created_at"`
}

// BannedAccount is a Logbook account restriction managed by maker admins.
type BannedAccount struct {
	ID        uuid.UUID  `json:"id"`
	Username  string     `json:"username"`
	SlackID   string     `json:"slack_id"`
	BanReason string     `json:"ban_reason"`
	BannedAt  *time.Time `json:"banned_at"`
}

// IntegrityReportQueue returns replay mismatches awaiting admin review.
func (s *Service) IntegrityReportQueue(ctx context.Context) ([]IntegrityReport, error) {
	rows, err := s.st.IntegrityReportsForReview(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing integrity reports: %w", err)
	}
	out := make([]IntegrityReport, len(rows))
	for i, row := range rows {
		out[i] = IntegrityReport{
			ID: row.ID, SubmissionID: row.SubmissionID, UserID: row.UserID,
			Username: row.Username, SlackID: row.SlackID, Project: row.Project,
			MismatchMinutes: row.MismatchMinutes, Finding: row.Finding, CreatedAt: row.CreatedAt,
		}
	}
	return out, nil
}

// BannedAccounts returns active Logbook bans for the maker-admin panel.
func (s *Service) BannedAccounts(ctx context.Context) ([]BannedAccount, error) {
	rows, err := s.st.UsersListBanned(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing banned accounts: %w", err)
	}
	out := make([]BannedAccount, len(rows))
	for i, row := range rows {
		out[i] = BannedAccount{ID: row.ID, Username: row.Username, SlackID: row.SlackID,
			BanReason: row.BanReason, BannedAt: row.BannedAt}
	}
	return out, nil
}

// BanUser restricts a Logbook account identified by Slack ID. If reportID is
// set, the report must belong to that account and still be open. The report
// is evidence for a human review, never a ban trigger by itself.
func (s *Service) BanUser(ctx context.Context, reviewer uuid.UUID, slackID, reason string, reportID uuid.UUID) (BannedAccount, error) {
	ids, err := cleanSlackIDs([]string{slackID})
	if err != nil {
		return BannedAccount{}, err
	}
	reason, err = cleanApplicationText(reason, 500, "ban reason")
	if err != nil {
		return BannedAccount{}, err
	}
	now := s.now()
	var out BannedAccount
	err = s.st.InTx(ctx, func(q *db.Queries) error {
		target, err := q.UserBySlackID(ctx, ids[0])
		if store.IsNotFound(err) {
			return ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("looking up Slack ID for account restriction: %w", err)
		}
		if target.Role == "admin" {
			return ErrCannotBanAdmin
		}
		if target.BannedAt != nil {
			return ErrUserAlreadyBanned
		}
		if _, err := q.UserBanSet(ctx, db.UserBanSetParams{
			ID: target.ID, BannedAt: now, BanReason: reason, BannedBy: pgUUID(reviewer),
		}); store.IsNotFound(err) {
			return ErrUserAlreadyBanned
		} else if err != nil {
			return fmt.Errorf("applying account restriction: %w", err)
		}
		if _, err := q.APIKeysRevokeUser(ctx, db.APIKeysRevokeUserParams{UserID: target.ID, RevokedAt: now}); err != nil {
			return fmt.Errorf("revoking account API keys: %w", err)
		}
		// Grants, then codes, then tokens: the order RevokeGrant takes them in.
		if _, err := q.OAuthGrantsRevokeUser(ctx, db.OAuthGrantsRevokeUserParams{UserID: target.ID, RevokedAt: now}); err != nil {
			return fmt.Errorf("revoking account OAuth grants: %w", err)
		}
		if _, err := q.OAuthCodesBurnForUser(ctx, db.OAuthCodesBurnForUserParams{UserID: target.ID, UsedAt: now}); err != nil {
			return fmt.Errorf("burning account OAuth codes: %w", err)
		}
		if _, err := q.OAuthTokensRevokeUser(ctx, db.OAuthTokensRevokeUserParams{UserID: pgUUID(target.ID), RevokedAt: now}); err != nil {
			return fmt.Errorf("revoking account OAuth tokens: %w", err)
		}
		if reportID != uuid.Nil {
			if _, err := q.IntegrityReportSetBanned(ctx, db.IntegrityReportSetBannedParams{
				ID: reportID, UserID: target.ID, ReviewedBy: pgUUID(reviewer), ReviewedAt: now, ReviewerNote: reason,
			}); store.IsNotFound(err) {
				return ErrNotFound
			} else if err != nil {
				return fmt.Errorf("closing integrity report: %w", err)
			}
		}
		if err := auditAccount(ctx, q, reviewer, target.ID, "user.ban", map[string]any{
			"slack_id": target.SlackID, "reason": reason, "report_id": optionalUUID(reportID),
		}); err != nil {
			return err
		}
		out = BannedAccount{ID: target.ID, Username: target.Username, SlackID: target.SlackID,
			BanReason: reason, BannedAt: &now}
		return nil
	})
	return out, err
}

// UnbanUser removes an active Logbook restriction by Slack ID. API keys and
// OAuth tokens revoked when the ban was applied remain revoked.
func (s *Service) UnbanUser(ctx context.Context, reviewer uuid.UUID, slackID string) error {
	ids, err := cleanSlackIDs([]string{slackID})
	if err != nil {
		return err
	}
	return s.st.InTx(ctx, func(q *db.Queries) error {
		target, err := q.UserBySlackID(ctx, ids[0])
		if store.IsNotFound(err) {
			return ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("looking up Slack ID for account unrestriction: %w", err)
		}
		if target.Role == "admin" {
			return ErrCannotBanAdmin
		}
		if target.BannedAt == nil {
			return ErrUserNotBanned
		}
		if _, err := q.UserBanClear(ctx, ids[0]); store.IsNotFound(err) {
			return ErrUserNotBanned
		} else if err != nil {
			return fmt.Errorf("removing account restriction: %w", err)
		}
		return auditAccount(ctx, q, reviewer, target.ID, "user.unban", map[string]any{"slack_id": target.SlackID})
	})
}

// DismissIntegrityReport closes a report after an admin decides no ban is
// warranted. A note is retained for the audit trail.
func (s *Service) DismissIntegrityReport(ctx context.Context, reviewer, reportID uuid.UUID, note string) error {
	note, err := cleanApplicationText(note, 500, "review note")
	if err != nil {
		return err
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		report, err := q.IntegrityReportDismiss(ctx, db.IntegrityReportDismissParams{
			ID: reportID, ReviewedBy: pgUUID(reviewer), ReviewedAt: now, ReviewerNote: note,
		})
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("dismissing integrity report: %w", err)
		}
		return auditAccount(ctx, q, reviewer, report.UserID, "integrity_report.dismiss", map[string]any{
			"report_id": report.ID, "note": note,
		})
	})
}

func auditAccount(ctx context.Context, q db.Querier, reviewer, userID uuid.UUID, action string, data map[string]any) error {
	encoded, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encoding account audit data: %w", err)
	}
	if err := q.InsertAuditLog(ctx, db.InsertAuditLogParams{
		ActorUserID: pgUUID(reviewer), Action: action, SubjectType: "user", SubjectID: userID.String(), Data: encoded,
	}); err != nil {
		return fmt.Errorf("writing account audit event %s: %w", action, err)
	}
	return nil
}

func optionalUUID(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return strings.TrimSpace(id.String())
}
