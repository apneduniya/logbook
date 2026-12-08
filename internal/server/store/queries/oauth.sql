-- Queries for internal/server/oauth: apps and their members, consent
-- requests, grants, codes and tokens (ADR 0021). Reads of a user's data are
-- scoped to that user_id; writes to an app are scoped to its owner_id.

-- name: OAuthAppCountOwned :one
SELECT count(*) FROM oauth_apps WHERE owner_id = $1 AND deleted_at IS NULL;

-- name: OAuthAppInsert :one
-- Returns no row when the slug is taken (by any app, deleted ones included).
INSERT INTO oauth_apps (owner_id, name, slug, redirect_uris, homepage_url, public, secret_hash, scopes,
                        secret_rotated_at, created_at, updated_at)
VALUES (sqlc.arg(owner_id), sqlc.arg(name), sqlc.arg(slug), sqlc.arg(redirect_uris)::text[],
        sqlc.arg(homepage_url), sqlc.arg(public), sqlc.narg(secret_hash),
        sqlc.arg(scopes)::text[], sqlc.narg(secret_rotated_at)::timestamptz, sqlc.arg(created_at), sqlc.arg(created_at))
ON CONFLICT (slug) DO NOTHING
RETURNING *;

-- name: OAuthAppByID :one
-- A live app with its owner's username, for client authentication and
-- the authorize endpoint.
SELECT a.*, u.username AS owner_username
FROM oauth_apps a
JOIN users u ON u.id = a.owner_id
WHERE a.id = $1 AND a.deleted_at IS NULL;

-- name: OAuthAppForMember :one
-- A live app as one of its members sees it. No row: no such app, deleted,
-- or the user isn't a member.
SELECT a.*, m.role, o.username AS owner_username
FROM oauth_apps a
JOIN app_members m ON m.app_id = a.id AND m.user_id = sqlc.arg(user_id)
JOIN users o ON o.id = a.owner_id
WHERE a.id = sqlc.arg(id) AND a.deleted_at IS NULL;

-- name: OAuthAppsForMember :many
-- Live apps the user owns or reviews for, newest first.
SELECT a.*, m.role, o.username AS owner_username
FROM oauth_apps a
JOIN app_members m ON m.app_id = a.id AND m.user_id = sqlc.arg(user_id)
JOIN users o ON o.id = a.owner_id
WHERE a.deleted_at IS NULL
ORDER BY a.created_at DESC, a.id;

-- name: OAuthAppsForReview :many
-- Live apps with one verification status, for the maker Admin panel: the
-- queue ('pending') or the apps whose verification can be revoked
-- ('verified'), with their Fraud Squad roster.
SELECT a.id, a.name, a.slug, a.homepage_url, a.redirect_uris, a.scopes,
       a.created_at, a.verification_status, a.verification_note, a.rejected_at,
       u.username AS owner_username, u.email AS owner_email,
       coalesce((SELECT array_agg(f.slack_id ORDER BY f.slack_id) FROM fraud_squad_members f WHERE f.app_id = a.id),
                '{}')::text[] AS fraud_slack_ids
FROM oauth_apps a
JOIN users u ON u.id = a.owner_id
WHERE a.deleted_at IS NULL AND a.verification_status = sqlc.arg(status)
ORDER BY a.created_at, a.id;

-- name: OAuthAppLockForReview :one
-- Locks a live app for a maker admin's decision or revocation until the
-- transaction ends, as ownedApp locks it for its owner's writes (FOR NO
-- KEY UPDATE, so token inserts can still check their foreign key), with
-- what the maker admin reviewed.
SELECT id, name, homepage_url, redirect_uris, scopes, verification_status FROM oauth_apps
WHERE id = $1 AND deleted_at IS NULL
FOR NO KEY UPDATE;

-- name: OAuthAppLockForClientToken :one
-- A live app's secret and verification, locked FOR SHARE until the
-- transaction ends, for issuing a client-credentials token. A maker admin's
-- decision or revocation, an owner's edit and a deletion take the app FOR
-- NO KEY UPDATE, so each either commits first, and the issue sees the app
-- as it is now, or waits for the issue and then revokes its token.
SELECT secret_hash, verification_status FROM oauth_apps
WHERE id = $1 AND deleted_at IS NULL
FOR SHARE;

-- name: OAuthAppRevokeVerification :exec
-- Takes a verified app back to rejected. It gets no user tokens until a
-- maker admin verifies it again (rejected_at).
UPDATE oauth_apps
SET verification_status = 'rejected', verification_note = sqlc.arg(note),
    verified_by = sqlc.narg(reviewer_id), verified_at = NULL, rejected_at = sqlc.arg(revoked_at)::timestamptz,
    scopes = array_remove(scopes, 'fraud_review'), updated_at = sqlc.arg(revoked_at)::timestamptz
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: OAuthAppSetVerification :one
-- A maker admin's decision. Rejecting sets rejected_at, so the app gets no
-- user tokens until a maker admin verifies it, which clears it.
UPDATE oauth_apps
SET verification_status = sqlc.arg(status), verification_note = sqlc.arg(note),
    verified_by = sqlc.narg(reviewer_id),
    verified_at = CASE WHEN sqlc.arg(status) = 'verified' THEN sqlc.arg(reviewed_at)::timestamptz ELSE NULL END,
    rejected_at = CASE WHEN sqlc.arg(status) = 'rejected' THEN sqlc.arg(reviewed_at)::timestamptz ELSE NULL END,
    updated_at = sqlc.arg(reviewed_at)::timestamptz
WHERE id = sqlc.arg(id) AND deleted_at IS NULL AND verification_status = 'pending'
RETURNING *;

-- name: OAuthAppRequestVerification :one
-- Queues the app for review. The note stays: after a rejection it is why,
-- for the owner and the next maker admin.
UPDATE oauth_apps
SET verification_status = 'pending', verified_by = NULL,
    verified_at = NULL, updated_at = sqlc.arg(requested_at)::timestamptz
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
  AND verification_status IN ('unverified', 'rejected')
RETURNING *;

-- name: OAuthAppGrantFraudReview :execrows
-- Adds fraud_review to a live verified app. 0 rows: deleted or not verified.
UPDATE oauth_apps
SET scopes = CASE WHEN scopes @> ARRAY['fraud_review']::text[] THEN scopes
                  ELSE array_append(scopes, 'fraud_review') END,
    updated_at = sqlc.arg(updated_at)::timestamptz
WHERE id = sqlc.arg(id) AND deleted_at IS NULL AND verification_status = 'verified';

-- name: OAuthAppRevokeFraudReview :exec
UPDATE oauth_apps
SET scopes = array_remove(scopes, 'fraud_review'), updated_at = sqlc.arg(updated_at)::timestamptz
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: FraudApplicationInsert :one
INSERT INTO fraud_squad_applications (app_id, organization, purpose, requested_slack_ids, submitted_by, created_at)
VALUES (sqlc.arg(app_id), sqlc.arg(organization), sqlc.arg(purpose), sqlc.arg(slack_ids)::text[],
        sqlc.arg(submitted_by), sqlc.arg(created_at))
RETURNING *;

-- name: FraudApplicationsForReview :many
SELECT f.*, a.name AS app_name, a.slug AS app_slug, u.username AS applicant_username,
       u.email AS applicant_email
FROM fraud_squad_applications f
JOIN oauth_apps a ON a.id = f.app_id
JOIN users u ON u.id = f.submitted_by
WHERE f.status = 'pending' AND a.deleted_at IS NULL
ORDER BY f.created_at, f.id;

-- name: FraudApplicationForOwner :one
SELECT f.* FROM fraud_squad_applications f
JOIN oauth_apps a ON a.id = f.app_id
JOIN app_members m ON m.app_id = a.id AND m.user_id = sqlc.arg(user_id) AND m.role = 'owner'
WHERE f.app_id = sqlc.arg(app_id) AND a.deleted_at IS NULL
ORDER BY f.created_at DESC LIMIT 1;

-- name: FraudApplicationAppID :one
-- The app an application is for, read without a lock so the app can be
-- locked before the application.
SELECT app_id FROM fraud_squad_applications WHERE id = $1;

-- name: FraudApplicationForDecision :one
-- A pending application, locked until the transaction ends so its decision
-- is made on what was read. The caller has locked its app first.
SELECT * FROM fraud_squad_applications WHERE id = $1 AND status = 'pending' FOR UPDATE;

-- name: FraudApplicationSetDecision :one
UPDATE fraud_squad_applications
SET status = sqlc.arg(status), decision_note = sqlc.arg(note),
    reviewed_by = sqlc.arg(reviewer_id), reviewed_at = sqlc.arg(reviewed_at)
WHERE id = sqlc.arg(id) AND status = 'pending'
RETURNING *;

-- name: FraudApplicationsRevokeApproved :exec
-- Marks the app's approved application revoked once its roster is gone, so
-- the owner doesn't see access as approved. reviewer_id is null when the
-- owner's edit of the app ended it.
UPDATE fraud_squad_applications
SET status = 'revoked', decision_note = sqlc.arg(note),
    reviewed_by = sqlc.narg(reviewer_id), reviewed_at = sqlc.arg(revoked_at)
WHERE app_id = sqlc.arg(app_id) AND status = 'approved';

-- name: FraudMembersDeleteApp :exec
DELETE FROM fraud_squad_members WHERE app_id = $1;

-- name: FraudMemberInsert :exec
INSERT INTO fraud_squad_members (app_id, slack_id, application_id, added_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (app_id, slack_id) DO UPDATE
SET application_id = EXCLUDED.application_id, added_at = EXCLUDED.added_at;

-- name: FraudMemberAllowed :one
-- Whether the user may use the app's Fraud Squad access now: their linked
-- Slack ID is on the app's approved roster and they are still a member of
-- the app. Checked on every authorize, consent, code exchange, refresh and
-- admin API request.
SELECT EXISTS (
    SELECT 1 FROM fraud_squad_members f
    JOIN users u ON u.id = sqlc.arg(user_id) AND u.slack_id <> '' AND upper(u.slack_id) = f.slack_id
    JOIN app_members m ON m.app_id = f.app_id AND m.user_id = u.id
    WHERE f.app_id = sqlc.arg(app_id)
);

-- name: FraudMemberDeleteUser :execrows
-- Takes the user's linked Slack ID off the app's Fraud Squad roster.
DELETE FROM fraud_squad_members f
USING users u
WHERE f.app_id = sqlc.arg(app_id) AND u.id = sqlc.arg(user_id)
  AND u.slack_id <> '' AND f.slack_id = upper(u.slack_id);

-- name: FraudMembersForApp :many
SELECT slack_id, added_at FROM fraud_squad_members WHERE app_id = $1 ORDER BY slack_id;

-- name: OAuthAppLockOwned :one
-- Locks a live app owned by owner_id against other changes to it for the
-- rest of the transaction. FOR NO KEY UPDATE, not FOR UPDATE: a token
-- insert's foreign key check takes FOR KEY SHARE on the app, and must not
-- wait here while it holds a grant that app deletion then waits for.
SELECT id FROM oauth_apps
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
FOR NO KEY UPDATE;

-- name: OAuthAppUpdate :one
-- A change to what a maker admin verified (name, redirect URIs, homepage)
-- sends the app back to unverified and takes its Fraud Squad scope away. A
-- rejection stays (rejected_at), with its note.
UPDATE oauth_apps
SET name = sqlc.arg(name), redirect_uris = sqlc.arg(redirect_uris)::text[],
    homepage_url = sqlc.arg(homepage_url), public = sqlc.arg(public),
    scopes = array_remove(scopes, 'fraud_review'),
    verification_status = 'unverified', verified_by = NULL, verified_at = NULL,
    verification_note = CASE WHEN rejected_at IS NULL THEN '' ELSE verification_note END,
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
RETURNING *;

-- name: OAuthAppSetPublic :one
-- Changes only whether the app takes submissions. That changes nothing a
-- maker admin verified, so the app keeps its verification and its access.
UPDATE oauth_apps SET public = sqlc.arg(public), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
RETURNING *;

-- name: OAuthAppSetSecret :one
-- Replaces a confidential app's secret. No row for public apps.
UPDATE oauth_apps
SET secret_hash = sqlc.arg(secret_hash), secret_rotated_at = sqlc.arg(rotated_at)::timestamptz,
    updated_at = sqlc.arg(rotated_at)::timestamptz
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
  AND secret_hash IS NOT NULL
RETURNING *;

-- name: OAuthAppDelete :one
UPDATE oauth_apps
SET deleted_at = sqlc.arg(deleted_at)::timestamptz, public = false, updated_at = sqlc.arg(deleted_at)::timestamptz
WHERE id = sqlc.arg(id) AND owner_id = sqlc.arg(owner_id) AND deleted_at IS NULL
RETURNING *;

-- name: PublicPrograms :many
-- The programs people can submit to: live apps their owners made public
-- and a maker admin verified.
SELECT slug, name, homepage_url FROM oauth_apps
WHERE public AND verification_status = 'verified' AND deleted_at IS NULL
ORDER BY lower(name), slug;

-- name: AppMemberInsert :execrows
-- Adds a member. 0 rows: already a member.
INSERT INTO app_members (app_id, user_id, role, added_by, created_at)
VALUES (sqlc.arg(app_id), sqlc.arg(user_id), sqlc.arg(role), sqlc.narg(added_by), sqlc.arg(created_at))
ON CONFLICT (app_id, user_id) DO NOTHING;

-- name: AppMembers :many
-- An app's members, owner first, then reviewers in the order they were added.
SELECT u.id AS user_id, u.username, m.role, m.created_at, a.username AS added_by_username,
       u.slack_id
FROM app_members m
JOIN users u ON u.id = m.user_id
LEFT JOIN users a ON a.id = m.added_by
WHERE m.app_id = $1
ORDER BY m.role = 'owner' DESC, m.created_at, u.username;

-- name: AppReviewerCount :one
SELECT count(*) FROM app_members WHERE app_id = $1 AND role = 'reviewer';

-- name: AppReviewerDelete :one
-- Removes a reviewer. The owner can't be removed. No row: not a reviewer.
DELETE FROM app_members
WHERE app_id = sqlc.arg(app_id) AND user_id = sqlc.arg(user_id) AND role = 'reviewer'
RETURNING user_id;

-- name: OAuthRequestInsert :exec
INSERT INTO oauth_requests (id_hash, app_id, user_id, redirect_uri, scopes, state,
                            code_challenge, code_challenge_method, created_at, expires_at)
VALUES (sqlc.arg(id_hash), sqlc.arg(app_id), sqlc.narg(user_id), sqlc.arg(redirect_uri),
        sqlc.arg(scopes)::text[], sqlc.arg(state), sqlc.arg(code_challenge),
        sqlc.arg(code_challenge_method), sqlc.arg(created_at), sqlc.arg(expires_at));

-- name: OAuthRequestClaim :one
-- Returns an unexpired pending request for user_id, binding it to that user
-- if nobody has opened it yet. No row: unknown, expired or another user's.
UPDATE oauth_requests
SET user_id = sqlc.arg(user_id)
WHERE id_hash = sqlc.arg(id_hash) AND expires_at > sqlc.arg(now)::timestamptz
  AND (user_id IS NULL OR user_id = sqlc.arg(user_id))
RETURNING *;

-- name: OAuthRequestConsume :one
-- Removes and returns a pending request, as OAuthRequestClaim matches it.
DELETE FROM oauth_requests
WHERE id_hash = sqlc.arg(id_hash) AND expires_at > sqlc.arg(now)::timestamptz
  AND (user_id IS NULL OR user_id = sqlc.arg(user_id))
RETURNING *;

-- name: OAuthGrantForUpdate :one
SELECT * FROM oauth_grants WHERE user_id = $1 AND app_id = $2 FOR UPDATE;

-- name: OAuthGrantForShare :one
-- Locks the grant against revocation (whose UPDATE waits on it) while a
-- token is issued from it, without blocking other readers or refreshes.
SELECT * FROM oauth_grants WHERE user_id = $1 AND app_id = $2 FOR SHARE;

-- name: OAuthGrantActive :one
SELECT * FROM oauth_grants WHERE user_id = $1 AND app_id = $2 AND revoked_at IS NULL;

-- name: OAuthGrantUpsert :exec
INSERT INTO oauth_grants (user_id, app_id, scopes, created_at, updated_at)
VALUES (sqlc.arg(user_id), sqlc.arg(app_id), sqlc.arg(scopes)::text[], sqlc.arg(now), sqlc.arg(now))
ON CONFLICT (user_id, app_id) DO UPDATE
    SET scopes = EXCLUDED.scopes, updated_at = EXCLUDED.updated_at, revoked_at = NULL,
        created_at = CASE WHEN oauth_grants.revoked_at IS NULL THEN oauth_grants.created_at
                          ELSE EXCLUDED.created_at END;

-- name: OAuthGrantsForUser :many
-- The user's active grants to live apps, newest first.
SELECT g.app_id, g.scopes, g.created_at, g.updated_at,
       a.name AS app_name, a.slug AS app_slug, a.homepage_url, o.username AS owner_username
FROM oauth_grants g
JOIN oauth_apps a ON a.id = g.app_id AND a.deleted_at IS NULL
JOIN users o ON o.id = a.owner_id
WHERE g.user_id = $1 AND g.revoked_at IS NULL
ORDER BY g.updated_at DESC, g.app_id;

-- name: OAuthGrantRevoke :one
UPDATE oauth_grants SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND app_id = sqlc.arg(app_id) AND revoked_at IS NULL
RETURNING *;

-- name: OAuthGrantsRevokeApp :exec
UPDATE oauth_grants SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND revoked_at IS NULL;

-- name: OAuthCodeInsert :exec
INSERT INTO oauth_codes (code_hash, app_id, user_id, redirect_uri, scopes, code_challenge,
                         code_challenge_method, family_id, created_at, expires_at)
VALUES (sqlc.arg(code_hash), sqlc.arg(app_id), sqlc.arg(user_id), sqlc.arg(redirect_uri),
        sqlc.arg(scopes)::text[], sqlc.arg(code_challenge), sqlc.arg(code_challenge_method),
        sqlc.arg(family_id), sqlc.arg(created_at), sqlc.arg(expires_at));

-- name: OAuthCodeOwner :one
-- A code's user and family, read without a lock so the user and the family
-- can be locked before the code.
SELECT user_id, family_id FROM oauth_codes WHERE code_hash = $1;

-- name: OAuthUserLockForIssue :one
-- Locks the user against a ban until the transaction ends, and says whether
-- one is applied. Every grant, code and token issued for a user takes it
-- first, before any grant, family, code or token lock: a ban takes the
-- user FOR UPDATE, so it either waits for the issue to commit and then
-- revokes what it issued, or commits first and the issue sees the ban.
SELECT (banned_at IS NOT NULL)::boolean AS banned FROM users WHERE id = $1 FOR SHARE;

-- name: OAuthCodeForUpdate :one
SELECT * FROM oauth_codes WHERE code_hash = $1 FOR UPDATE;

-- name: OAuthCodeMarkUsed :exec
UPDATE oauth_codes SET used_at = sqlc.arg(used_at)::timestamptz
WHERE code_hash = sqlc.arg(code_hash) AND used_at IS NULL;

-- name: OAuthCodesBurnForGrant :exec
-- Marks the user's unused codes for the app as used, so none can be exchanged.
UPDATE oauth_codes SET used_at = sqlc.arg(used_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND app_id = sqlc.arg(app_id) AND used_at IS NULL;

-- name: OAuthCodesBurnForApp :exec
UPDATE oauth_codes SET used_at = sqlc.arg(used_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND used_at IS NULL;

-- name: OAuthRequestsDeleteForApp :exec
DELETE FROM oauth_requests WHERE app_id = $1;

-- name: OAuthRequestsDeleteFraudReview :exec
-- The app's pending consent requests that ask for fraud_review.
DELETE FROM oauth_requests WHERE app_id = $1 AND 'fraud_review' = ANY(scopes);

-- name: OAuthGrantsDropFraudReview :exec
-- Takes fraud_review out of every grant to the app, so a user consents
-- again before the app gets it back.
UPDATE oauth_grants
SET scopes = array_remove(scopes, 'fraud_review'), updated_at = sqlc.arg(updated_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND 'fraud_review' = ANY(scopes);

-- name: OAuthCodesBurnFraudReview :exec
-- The app's unused codes that carry fraud_review.
UPDATE oauth_codes SET used_at = sqlc.arg(used_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND used_at IS NULL AND 'fraud_review' = ANY(scopes);

-- name: OAuthTokensRevokeFraudReview :execrows
-- The app's live tokens that carry fraud_review.
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND revoked_at IS NULL AND 'fraud_review' = ANY(scopes);

-- name: OAuthTokenInsert :one
INSERT INTO oauth_tokens (access_hash, refresh_hash, app_id, user_id, scopes, family_id,
                          created_at, expires_at, refresh_expires_at)
VALUES (sqlc.arg(access_hash), sqlc.narg(refresh_hash), sqlc.arg(app_id), sqlc.narg(user_id),
        sqlc.arg(scopes)::text[], sqlc.arg(family_id), sqlc.arg(created_at), sqlc.arg(expires_at),
        sqlc.narg(refresh_expires_at)::timestamptz)
RETURNING id;

-- name: OAuthTokenByAccess :one
-- A usable access token: unrevoked, unexpired, of a live app. A user's
-- token needs the user unbanned now, and a client-credentials token (no
-- user) needs its app verified now, whatever was revoked when. username and
-- role are null for client-credentials tokens.
SELECT t.id, t.app_id, t.user_id, t.scopes, u.username, u.role
FROM oauth_tokens t
JOIN oauth_apps a ON a.id = t.app_id AND a.deleted_at IS NULL
LEFT JOIN users u ON u.id = t.user_id
WHERE t.access_hash = sqlc.arg(access_hash) AND t.revoked_at IS NULL
  AND t.expires_at > sqlc.arg(now)::timestamptz
  AND (t.user_id IS NULL OR u.banned_at IS NULL)
  AND (t.user_id IS NOT NULL OR a.verification_status = 'verified');

-- name: OAuthGrantsRevokeUser :execrows
-- Every grant the user gave, for a ban: after an unban the user consents
-- again before an app gets a code without asking.
UPDATE oauth_grants SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: OAuthTokensRevokeUser :execrows
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: OAuthCodesBurnForUser :execrows
UPDATE oauth_codes SET used_at = sqlc.arg(used_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND used_at IS NULL;

-- name: IntegrityReportsForReview :many
-- The open reports, oldest first, with what a maker admin judges one by:
-- the submission (project, days, program, status), the plain reason a
-- failed check gave, and the mismatched minutes its packet lists, as the
-- review link shows them.
SELECT r.id, r.submission_id, r.user_id, r.mismatch_minutes, r.finding, r.created_at,
       s.project, to_char(s.from_day, 'YYYY-MM-DD') AS from_day, to_char(s.to_day, 'YYYY-MM-DD') AS to_day,
       s.status AS submission_status, s.error AS failure,
       (CASE WHEN jsonb_typeof(s.packet->'mismatches') = 'array' THEN s.packet->'mismatches'
             ELSE '[]'::jsonb END)::jsonb AS mismatches,
       coalesce(a.name, '')::text AS program,
       u.username::text AS username, u.slack_id
FROM integrity_reports r
JOIN submissions s ON s.id = r.submission_id
JOIN users u ON u.id = r.user_id
LEFT JOIN oauth_apps a ON a.id = s.program_app_id
WHERE r.status = 'open'
ORDER BY r.created_at, r.id;

-- name: IntegrityReportDismiss :one
UPDATE integrity_reports
SET status = 'dismissed', reviewer_note = sqlc.arg(reviewer_note),
    reviewed_by = sqlc.arg(reviewed_by), reviewed_at = sqlc.arg(reviewed_at)::timestamptz
WHERE id = sqlc.arg(id) AND status = 'open'
RETURNING id, user_id;

-- name: OAuthTokenOwnerByRefresh :one
-- The app, user and family of a refresh token, read without a lock so the
-- grant and the family can be locked before the token.
SELECT app_id, user_id, family_id FROM oauth_tokens WHERE refresh_hash = $1;

-- name: OAuthFamilyLock :exec
-- Serialises issuing a token into a family with revoking the family and
-- with cleanup deleting its dead rows, until the transaction ends: a
-- revocation or cleanup that waited here then sees every token the issuer
-- added. Taken after the grant and before any code or token row. 1002
-- namespaces the lock (ingest uses 1001).
SELECT pg_advisory_xact_lock(1002, hashtext(sqlc.arg(family_id)::uuid::text));

-- name: OAuthTokenByRefreshForUpdate :one
SELECT * FROM oauth_tokens WHERE refresh_hash = $1 FOR UPDATE;

-- name: OAuthTokenRevoke :exec
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE id = sqlc.arg(id) AND revoked_at IS NULL;

-- name: OAuthTokenUserByHash :one
-- The user of the app's token whose access or refresh token hashes to hash
-- (null for a client-credentials token), read without a lock so the user
-- can be locked before the token. No row: unknown or another app's.
SELECT user_id FROM oauth_tokens
WHERE app_id = sqlc.arg(app_id) AND (access_hash = sqlc.arg(hash) OR refresh_hash = sqlc.arg(hash));

-- name: OAuthTokenRevokeByHash :one
-- Revokes the app's token whose access or refresh token hashes to hash.
-- No row: unknown, another app's, or already revoked.
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND (access_hash = sqlc.arg(hash) OR refresh_hash = sqlc.arg(hash))
  AND revoked_at IS NULL
RETURNING id, user_id;

-- name: OAuthTokensRevokeFamily :execrows
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE family_id = sqlc.arg(family_id) AND revoked_at IS NULL;

-- name: OAuthTokensRevokeGrant :execrows
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE user_id = sqlc.arg(user_id) AND app_id = sqlc.arg(app_id) AND revoked_at IS NULL;

-- name: OAuthTokensRevokeApp :execrows
UPDATE oauth_tokens SET revoked_at = sqlc.arg(revoked_at)::timestamptz
WHERE app_id = sqlc.arg(app_id) AND revoked_at IS NULL;

-- name: OAuthDeleteExpiredRequests :execrows
DELETE FROM oauth_requests WHERE expires_at <= $1;

-- name: OAuthCleanupFamilies :many
-- Families with a code that expired before code_before or a token dead
-- (both halves expired, or revoked) since before token_before: the
-- candidates for cleanup, which decides each one under its family lock.
SELECT c.family_id FROM oauth_codes c WHERE c.expires_at <= sqlc.arg(code_before)::timestamptz
UNION
SELECT t.family_id FROM oauth_tokens t
WHERE (t.expires_at <= sqlc.arg(token_before)::timestamptz
       AND (t.refresh_expires_at IS NULL OR t.refresh_expires_at <= sqlc.arg(token_before)::timestamptz))
   OR t.revoked_at <= sqlc.arg(token_before)::timestamptz;

-- name: OAuthFamilyDeleteDeadCodes :execrows
-- The family's codes that expired before `before`, unless a token of the
-- family is still usable at `now`: a used code is the record that replaying
-- it must revoke the family, so it is kept while there is something to
-- revoke. The caller holds the family lock, so no token is being issued.
DELETE FROM oauth_codes c
WHERE c.family_id = sqlc.arg(family_id)
  AND c.expires_at <= sqlc.arg(before)::timestamptz
  AND NOT EXISTS (
      SELECT 1 FROM oauth_tokens t
      WHERE t.family_id = sqlc.arg(family_id) AND t.revoked_at IS NULL
        AND (t.expires_at > sqlc.arg(now)::timestamptz OR t.refresh_expires_at > sqlc.arg(now)::timestamptz));

-- name: OAuthFamilyDeleteDeadTokens :execrows
-- The family's tokens dead since before `before` (both halves expired, or
-- revoked), unless a token of the family is still usable at `now`: a rotated
-- refresh token is the record that replaying it must revoke the family. The
-- caller holds the family lock.
DELETE FROM oauth_tokens d
WHERE d.family_id = sqlc.arg(family_id)
  AND ((d.expires_at <= sqlc.arg(before)::timestamptz
        AND (d.refresh_expires_at IS NULL OR d.refresh_expires_at <= sqlc.arg(before)::timestamptz))
       OR d.revoked_at <= sqlc.arg(before)::timestamptz)
  AND NOT EXISTS (
      SELECT 1 FROM oauth_tokens t
      WHERE t.family_id = sqlc.arg(family_id) AND t.revoked_at IS NULL
        AND (t.expires_at > sqlc.arg(now)::timestamptz OR t.refresh_expires_at > sqlc.arg(now)::timestamptz));
