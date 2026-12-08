-- Queries for internal/server/submitgrant: the short-lived grants the web
-- app gets for one browser submission step and the user's agent redeems
-- (ADR 0009, "Browser submissions").

-- name: SubmitGrantInsert :exec
INSERT INTO submission_grants (token_hash, user_id, action, project, from_day, to_day, program, created_at, expires_at)
VALUES (sqlc.arg(token_hash), sqlc.arg(user_id), sqlc.arg(action), sqlc.arg(project),
        sqlc.arg(from_day), sqlc.arg(to_day), sqlc.arg(program),
        sqlc.arg(created_at)::timestamptz, sqlc.arg(expires_at)::timestamptz);

-- name: SubmitGrantRedeem :execrows
-- Spends a grant: one that this user holds for exactly this action and
-- request, not yet redeemed and not expired. 0 rows otherwise.
UPDATE submission_grants SET redeemed_at = sqlc.arg(now)::timestamptz
WHERE token_hash = sqlc.arg(token_hash)
  AND user_id = sqlc.arg(user_id)
  AND action = sqlc.arg(action)
  AND project = sqlc.arg(project)
  AND from_day = sqlc.arg(from_day)
  AND to_day = sqlc.arg(to_day)
  AND program = sqlc.arg(program)
  AND redeemed_at IS NULL
  AND expires_at > sqlc.arg(now)::timestamptz;

-- name: SubmitGrantOwner :one
-- The user a grant was issued to, to tell a grant of another account
-- apart from one that is unknown, used or expired.
SELECT user_id FROM submission_grants WHERE token_hash = $1;

-- name: SubmitGrantsDeleteExpired :execrows
DELETE FROM submission_grants WHERE expires_at <= sqlc.arg(now)::timestamptz;
