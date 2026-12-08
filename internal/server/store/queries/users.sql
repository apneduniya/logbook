-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: GetUserByHCAID :one
SELECT * FROM users WHERE hca_id = $1;

-- name: UserSlackID :one
SELECT slack_id FROM users WHERE id = $1;

-- Logbook bans (ADR 0024). A maker admin names the account by username, by
-- linked Slack ID or by an open integrity report. The name is read without
-- a lock; the account is then locked by id (UserLockForBan) before anything
-- else is, its reports included.

-- name: UserIDByUsername :one
SELECT id FROM users WHERE username = sqlc.arg(username);

-- name: UserIDBySlackID :one
-- slack_id is compared in upper case; an account without one has ''.
SELECT id FROM users WHERE upper(slack_id) = sqlc.arg(slack_id) AND slack_id <> '';

-- name: IntegrityReportOpenUser :one
-- The account an open integrity report is about. Not locked: the ban checks
-- that the report was still open when it closed it (IntegrityReportsCloseForBan).
SELECT user_id FROM integrity_reports WHERE id = $1 AND status = 'open';

-- name: UserLockForBan :one
-- An account's ban state, locked until the transaction ends. A ban and an
-- unban take it first, before the account's keys, grants, codes, tokens or
-- reports; a decision on the account's submission (SubmissionSubmitterBanned)
-- and an API key's creation take it too.
SELECT id, username::text AS username, slack_id, role, banned_at, ban_reason
FROM users WHERE id = $1 FOR UPDATE;

-- name: UserLockAgainstBan :exec
-- Locks an account against a ban until the transaction ends, for a
-- revocation that then locks the account's API keys, grants, codes or
-- tokens and names the account in an audit row. FOR KEY SHARE, the lock
-- that row's foreign key takes anyway, conflicts only with FOR UPDATE: a
-- ban, which locks the account before those rows, commits first or waits.
SELECT 1 FROM users WHERE id = $1 FOR KEY SHARE;

-- name: UserBanSet :one
UPDATE users
SET banned_at = sqlc.arg(banned_at)::timestamptz,
    ban_reason = sqlc.arg(ban_reason), banned_by = sqlc.arg(banned_by)
WHERE id = sqlc.arg(id) AND role <> 'admin' AND banned_at IS NULL
RETURNING id, username::text AS username, slack_id, role, banned_at, ban_reason;

-- name: UserBanClear :one
UPDATE users
SET banned_at = NULL, ban_reason = '', banned_by = NULL
WHERE id = sqlc.arg(id) AND banned_at IS NOT NULL AND role <> 'admin'
RETURNING id;

-- name: IntegrityReportsCloseForBan :many
-- Closes every open report about a banned account, with the ban's reason
-- as the note, and returns their ids: the inbox holds only reports a maker
-- admin can act on.
UPDATE integrity_reports
SET status = 'ban_applied', reviewer_note = sqlc.arg(reviewer_note),
    reviewed_by = sqlc.arg(reviewed_by), reviewed_at = sqlc.arg(reviewed_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND status = 'open'
RETURNING id;

-- name: UsersListBanned :many
SELECT id, username::text AS username, slack_id, role, banned_at, ban_reason
FROM users WHERE banned_at IS NOT NULL ORDER BY banned_at DESC, id;

-- name: APIKeysRevokeUser :execrows
UPDATE api_keys SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: InsertAuditLog :exec
INSERT INTO audit_log (actor_user_id, action, subject_type, subject_id, data)
VALUES ($1, $2, $3, $4, $5);
