-- +goose Up
-- Maker-admin bans apply to a Logbook account, separately from Hackatime
-- trust (ADR 0024). Replayed submission mismatches create reviewable
-- reports; they never ban an account automatically. A recount that fails
-- on the server's own frozen data is the server's fault, so it is logged
-- for operators and never becomes a report.
ALTER TABLE users
    ADD COLUMN banned_at timestamptz,
    ADD COLUMN ban_reason text NOT NULL DEFAULT '',
    ADD COLUMN banned_by uuid REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT users_ban_reason_check CHECK (
        (banned_at IS NULL AND ban_reason = '') OR
        (banned_at IS NOT NULL AND btrim(ban_reason) <> '')
    );

CREATE UNIQUE INDEX users_slack_id_casefold_unique_idx ON users (upper(slack_id)) WHERE slack_id <> '';
CREATE INDEX users_banned_idx ON users (banned_at) WHERE banned_at IS NOT NULL;

CREATE TABLE integrity_reports (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id    uuid NOT NULL UNIQUE REFERENCES submissions (id) ON DELETE CASCADE,
    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    parts_version    integer NOT NULL CHECK (parts_version > 0),
    mismatch_minutes integer NOT NULL CHECK (mismatch_minutes >= 0),
    finding          text NOT NULL CHECK (finding IN ('minute_mismatch', 'signed_evidence_mismatch')),
    status           text NOT NULL DEFAULT 'open'
                     CHECK (status IN ('open', 'dismissed', 'ban_applied')),
    reviewer_note    text NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL,
    reviewed_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at      timestamptz,
    CHECK ((finding = 'minute_mismatch' AND mismatch_minutes > 0) OR
           (finding <> 'minute_mismatch' AND mismatch_minutes = 0))
);
CREATE INDEX integrity_reports_open_idx ON integrity_reports (created_at DESC, id)
    WHERE status = 'open';
CREATE INDEX integrity_reports_user_open_idx ON integrity_reports (user_id)
    WHERE status = 'open';

-- +goose Down
DROP TABLE integrity_reports;
DROP INDEX users_banned_idx;
DROP INDEX users_slack_id_casefold_unique_idx;
ALTER TABLE users DROP CONSTRAINT users_ban_reason_check,
    DROP COLUMN banned_by, DROP COLUMN ban_reason, DROP COLUMN banned_at;
