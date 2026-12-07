-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: GetUserByHCAID :one
SELECT * FROM users WHERE hca_id = $1;

-- name: UserSlackID :one
SELECT slack_id FROM users WHERE id = $1;

-- name: UserBySlackID :one
SELECT id, username::text AS username, slack_id, role, banned_at, ban_reason
FROM users
WHERE upper(slack_id) = sqlc.arg(slack_id) AND slack_id <> ''
FOR UPDATE;

-- name: UserBanSet :one
UPDATE users
SET banned_at = sqlc.arg(banned_at)::timestamptz,
    ban_reason = sqlc.arg(ban_reason), banned_by = sqlc.arg(banned_by)
WHERE id = sqlc.arg(id) AND role <> 'admin' AND banned_at IS NULL
RETURNING id, username::text AS username, slack_id, role, banned_at, ban_reason;

-- name: UserBanClear :one
UPDATE users
SET banned_at = NULL, ban_reason = '', banned_by = NULL
WHERE upper(slack_id) = sqlc.arg(slack_id) AND banned_at IS NOT NULL AND role <> 'admin'
RETURNING id, username::text AS username, slack_id, role, banned_at, ban_reason;

-- name: UsersListBanned :many
SELECT id, username::text AS username, slack_id, role, banned_at, ban_reason
FROM users WHERE banned_at IS NOT NULL ORDER BY banned_at DESC, id;

-- name: APIKeysRevokeUser :execrows
UPDATE api_keys SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: InsertAuditLog :exec
INSERT INTO audit_log (actor_user_id, action, subject_type, subject_id, data)
VALUES ($1, $2, $3, $4, $5);
