package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/apneduniya/logbook/internal/server/store"
	"github.com/apneduniya/logbook/internal/server/store/db"
	"github.com/apneduniya/logbook/pkg/submission"
)

// IntegrityReport is a server-replayed mismatch waiting for maker review,
// with the evidence a maker admin judges it by before banning: the
// submission, the plain reason a failed check gave, the minutes that came
// out differently and the review link, which shows the rest as program
// reviewers see it. What exactly failed (hashes, keys, blocks) stays in the
// server's log.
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
	// From and To are the submission's first and last day; Program the
	// name of the program it went to, "" for none.
	From    string `json:"from"`
	To      string `json:"to"`
	Program string `json:"program"`
	// SubmissionStatus is the submission's status now: ready, failed,
	// verifying (a part was added since) or withdrawn.
	SubmissionStatus string `json:"submission_status"`
	// Failure is the reason a failed check gave, naming the device whose
	// evidence didn't match its signed records; "" unless failed.
	Failure string `json:"failure"`
	// Mismatches are the newest mismatched minutes of the packet: what the
	// device said and what the server's replay got. Empty unless ready.
	Mismatches []submission.PacketMismatch `json:"mismatches"`
	// ReviewURL is the submission's review link, null once withdrawn.
	ReviewURL *string `json:"review_url"`
}

// ReviewLinks gives the review links of submissions, by id, for the
// integrity inbox; *submissions.Service implements it. Withdrawn
// submissions have none.
type ReviewLinks interface {
	ReviewLinks(ctx context.Context, submissions []uuid.UUID) (map[uuid.UUID]string, error)
}

// BannedAccount is a Logbook account restriction managed by maker admins.
type BannedAccount struct {
	ID        uuid.UUID  `json:"id"`
	Username  string     `json:"username"`
	SlackID   string     `json:"slack_id"`
	BanReason string     `json:"ban_reason"`
	BannedAt  *time.Time `json:"banned_at"`
}

// IntegrityReportQueue returns the reports awaiting a maker admin's review,
// oldest first, with their evidence; links adds review links (nil leaves
// them out).
func (s *Service) IntegrityReportQueue(ctx context.Context, links ReviewLinks) ([]IntegrityReport, error) {
	rows, err := s.st.IntegrityReportsForReview(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing integrity reports: %w", err)
	}
	out := make([]IntegrityReport, len(rows))
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		out[i] = IntegrityReport{
			ID: row.ID, SubmissionID: row.SubmissionID, UserID: row.UserID,
			Username: row.Username, SlackID: row.SlackID, Project: row.Project,
			MismatchMinutes: row.MismatchMinutes, Finding: row.Finding, CreatedAt: row.CreatedAt,
			From: row.FromDay, To: row.ToDay, Program: row.Program,
			SubmissionStatus: row.SubmissionStatus, Failure: row.Failure,
		}
		if err := json.Unmarshal(row.Mismatches, &out[i].Mismatches); err != nil {
			return nil, fmt.Errorf("decoding the mismatches of submission %s: %w", row.SubmissionID, err)
		}
		ids[i] = row.SubmissionID
	}
	if links == nil || len(ids) == 0 {
		return out, nil
	}
	urls, err := links.ReviewLinks(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading review links: %w", err)
	}
	for i := range out {
		if u, ok := urls[out[i].SubmissionID]; ok {
			out[i].ReviewURL = &u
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

// BanTarget names the account a ban or an unban is for (ADR 0024): exactly
// one of a Logbook username, a linked Slack ID or, for a ban only, an open
// integrity report, whose account it then is. Accounts that never linked
// Slack can still be named by username or by their report.
type BanTarget struct {
	Username string
	SlackID  string
	ReportID uuid.UUID
}

// clean trims t and checks that it names one account: exactly one field
// set (a report only when reports is true) and a well-formed Slack ID.
func (t BanTarget) clean(reports bool) (BanTarget, error) {
	t.Username = strings.TrimSpace(t.Username)
	t.SlackID = strings.ToUpper(strings.TrimSpace(t.SlackID))
	named := 0
	for _, set := range []bool{t.Username != "", t.SlackID != "", t.ReportID != uuid.Nil} {
		if set {
			named++
		}
	}
	switch {
	case !reports && t.ReportID != uuid.Nil:
		return t, fmt.Errorf("%w: name the account by username or Slack ID", ErrInvalid)
	case named != 1 && reports:
		return t, fmt.Errorf("%w: give exactly one of username, slack_id or report_id", ErrInvalid)
	case named != 1:
		return t, fmt.Errorf("%w: give exactly one of username or slack_id", ErrInvalid)
	case t.SlackID != "" && !slackIDRe.MatchString(t.SlackID):
		return t, fmt.Errorf("%w: slack_id isn't a Slack member ID", ErrInvalid)
	}
	return t, nil
}

// account is the id of the account t names: ErrUserNotFound for an unknown
// username or Slack ID, ErrNotFound for a report that isn't open. Nothing
// is locked here: the caller locks the account next, before anything else.
func (t BanTarget) account(ctx context.Context, q *db.Queries) (uuid.UUID, error) {
	var id uuid.UUID
	var err error
	switch {
	case t.ReportID != uuid.Nil:
		id, err = q.IntegrityReportOpenUser(ctx, t.ReportID)
		if store.IsNotFound(err) {
			return uuid.Nil, ErrNotFound
		}
	case t.Username != "":
		id, err = q.UserIDByUsername(ctx, t.Username)
	default:
		id, err = q.UserIDBySlackID(ctx, t.SlackID)
	}
	if store.IsNotFound(err) {
		return uuid.Nil, ErrUserNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("finding the account to restrict: %w", err)
	}
	return id, nil
}

// BanUser restricts the account who names (ADR 0024). A report is evidence
// for a human review, never a ban trigger by itself; banning closes every
// open report about the account, with the reason as their note, and a ban
// named by a report needs that report still open then (ErrNotFound).
// Accounts with the admin role, and those whose Slack ID protected reports
// (the configured maker admins; nil protects none), can't be banned here
// (ErrCannotBanAdmin).
//
// The account's row is locked first (UserLockForBan), before any of its
// grants, codes, tokens, keys or reports, as every transaction that locks
// those locks the account first (the package's lock order). Then its OAuth
// grants, unused codes and tokens are revoked, in that order as RevokeGrant
// takes them, then its API keys, and its open reports are closed.
func (s *Service) BanUser(ctx context.Context, reviewer uuid.UUID, who BanTarget, reason string, protected func(slackID string) bool) (BannedAccount, error) {
	who, err := who.clean(true)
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
		id, err := who.account(ctx, q)
		if err != nil {
			return err
		}
		target, err := q.UserLockForBan(ctx, id)
		if err != nil {
			return fmt.Errorf("locking the account to restrict: %w", err)
		}
		if target.Role == "admin" || (protected != nil && target.SlackID != "" && protected(target.SlackID)) {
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
		if _, err := q.APIKeysRevokeUser(ctx, db.APIKeysRevokeUserParams{UserID: target.ID, RevokedAt: now}); err != nil {
			return fmt.Errorf("revoking account API keys: %w", err)
		}
		closed, err := q.IntegrityReportsCloseForBan(ctx, db.IntegrityReportsCloseForBanParams{
			UserID: target.ID, ReviewedBy: pgUUID(reviewer), ReviewedAt: now, ReviewerNote: reason,
		})
		if err != nil {
			return fmt.Errorf("closing integrity reports: %w", err)
		}
		if who.ReportID != uuid.Nil && !slices.Contains(closed, who.ReportID) {
			return ErrNotFound // dismissed since it was read: the transaction rolls back
		}
		if err := auditAccount(ctx, q, reviewer, target.ID, "user.ban", map[string]any{
			"username": target.Username, "slack_id": target.SlackID, "reason": reason,
			"report_id": optionalUUID(who.ReportID), "reports_closed": len(closed),
		}); err != nil {
			return err
		}
		out = BannedAccount{ID: target.ID, Username: target.Username, SlackID: target.SlackID,
			BanReason: reason, BannedAt: &now}
		return nil
	})
	return out, err
}

// UnbanUser removes the restriction of the account who names, by username
// or Slack ID. API keys, OAuth grants, codes and tokens revoked when the
// ban was applied stay revoked.
func (s *Service) UnbanUser(ctx context.Context, reviewer uuid.UUID, who BanTarget) error {
	who, err := who.clean(false)
	if err != nil {
		return err
	}
	return s.st.InTx(ctx, func(q *db.Queries) error {
		id, err := who.account(ctx, q)
		if err != nil {
			return err
		}
		target, err := q.UserLockForBan(ctx, id)
		if err != nil {
			return fmt.Errorf("locking the account to unrestrict: %w", err)
		}
		if target.Role == "admin" {
			return ErrCannotBanAdmin
		}
		if target.BannedAt == nil {
			return ErrUserNotBanned
		}
		if _, err := q.UserBanClear(ctx, target.ID); store.IsNotFound(err) {
			return ErrUserNotBanned
		} else if err != nil {
			return fmt.Errorf("removing account restriction: %w", err)
		}
		return auditAccount(ctx, q, reviewer, target.ID, "user.unban", map[string]any{
			"username": target.Username, "slack_id": target.SlackID,
		})
	})
}

// DismissIntegrityReport closes a report after an admin decides no ban is
// warranted. A note is retained for the audit trail. A maker admin can't
// dismiss a report about their own account (ErrOwnDecision): it is the one
// signal the other maker admins get about it, so another one decides.
func (s *Service) DismissIntegrityReport(ctx context.Context, reviewer, reportID uuid.UUID, note string) error {
	note, err := cleanApplicationText(note, 500, "review note")
	if err != nil {
		return err
	}
	now := s.now()
	return s.st.InTx(ctx, func(q *db.Queries) error {
		// A report's account never changes, so reading it unlocked is
		// enough; the dismissal below checks the report is still open.
		subject, err := q.IntegrityReportOpenUser(ctx, reportID)
		if store.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("reading integrity report: %w", err)
		}
		if subject == reviewer {
			return ErrOwnDecision
		}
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
