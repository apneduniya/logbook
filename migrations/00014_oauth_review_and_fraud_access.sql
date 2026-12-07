-- +goose Up
-- +goose StatementBegin

-- Slack IDs from Hack Club Auth identify reviewers without relying on a
-- user supplied username. Empty is reserved for accounts created before the
-- provider returned the optional slack_id field.
CREATE UNIQUE INDEX users_slack_id_unique_idx ON users (slack_id) WHERE slack_id <> '';

-- An OAuth app chooses the ordinary user scopes at registration. Fraud
-- review is never selectable at registration; it is added only after the
-- separate, staff-approved Fraud Squad application.
ALTER TABLE oauth_apps ADD COLUMN scopes text[] NOT NULL DEFAULT ARRAY['profile', 'read']::text[];
ALTER TABLE oauth_apps ADD CONSTRAINT oauth_apps_scopes_check CHECK (
    cardinality(scopes) BETWEEN 1 AND 3
    AND scopes @> ARRAY['profile']::text[]
    AND scopes <@ ARRAY['profile', 'read', 'fraud_review']::text[]
);
-- Existing registered apps keep working. New apps start unverified and
-- owners explicitly request review before asking for activity-reading scopes.
ALTER TABLE oauth_apps ADD COLUMN verification_status text NOT NULL DEFAULT 'verified'
    CHECK (verification_status IN ('unverified', 'verified', 'rejected'));
ALTER TABLE oauth_apps ALTER COLUMN verification_status SET DEFAULT 'unverified';
ALTER TABLE oauth_apps ADD COLUMN verification_note text NOT NULL DEFAULT '';
ALTER TABLE oauth_apps ADD COLUMN verified_by uuid REFERENCES users (id) ON DELETE SET NULL;
ALTER TABLE oauth_apps ADD COLUMN verified_at timestamptz;

-- Program owners apply separately for Fraud Squad access and name the
-- Hack Club Slack accounts that may receive the fraud_review scope.
CREATE TABLE fraud_squad_applications (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    app_id              uuid NOT NULL REFERENCES oauth_apps (id) ON DELETE CASCADE,
    organization        text NOT NULL CHECK (char_length(organization) BETWEEN 1 AND 120),
    purpose             text NOT NULL CHECK (char_length(purpose) BETWEEN 1 AND 2000),
    -- At most every member of the app: its owner and 50 reviewers.
    requested_slack_ids text[] NOT NULL CHECK (cardinality(requested_slack_ids) BETWEEN 1 AND 51),
    submitted_by        uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    -- revoked: approved, then ended by a maker admin or an edit of the app.
    status              text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'revoked')),
    decision_note       text NOT NULL DEFAULT '',
    reviewed_by         uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),
    reviewed_at         timestamptz
);
CREATE INDEX fraud_squad_applications_queue_idx ON fraud_squad_applications (status, created_at);
CREATE INDEX fraud_squad_applications_app_idx ON fraud_squad_applications (app_id, created_at DESC);

-- Current approved Slack membership for an app. Approval replaces this
-- set atomically, so removed people lose authorization immediately.
CREATE TABLE fraud_squad_members (
    app_id          uuid NOT NULL REFERENCES oauth_apps (id) ON DELETE CASCADE,
    slack_id        text NOT NULL CHECK (slack_id ~ '^U[A-Z0-9]{8,12}$'),
    application_id  uuid NOT NULL REFERENCES fraud_squad_applications (id) ON DELETE CASCADE,
    added_at        timestamptz NOT NULL,
    PRIMARY KEY (app_id, slack_id)
);
CREATE INDEX fraud_squad_members_application_idx ON fraud_squad_members (application_id);

-- OAuth Fraud Squad API reads are audited separately from server admin-key
-- reads. The user, app, token, target users, query details and result status
-- remain attributable after a token is revoked. Parameters and path are
-- capped as admin.read rows cap them, and the flags say when anything was
-- cut. Each read also writes a fraud_squad.read audit_log row per user it
-- read, pointing here, so user/audit_log lists it.
CREATE TABLE fraud_api_reads (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id    uuid REFERENCES users (id) ON DELETE SET NULL,
    oauth_app_id     uuid NOT NULL,
    oauth_token_id   uuid NOT NULL,
    method           text NOT NULL,
    path             text NOT NULL,
    path_truncated   boolean NOT NULL DEFAULT false,
    params           jsonb NOT NULL DEFAULT '{}'::jsonb,
    params_truncated boolean NOT NULL DEFAULT false,
    subjects         uuid[] NOT NULL DEFAULT '{}'::uuid[],
    status           integer NOT NULL DEFAULT 0,
    created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX fraud_api_reads_actor_idx ON fraud_api_reads (actor_user_id, created_at DESC);
CREATE INDEX fraud_api_reads_app_idx ON fraud_api_reads (oauth_app_id, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE fraud_api_reads, fraud_squad_members, fraud_squad_applications;
ALTER TABLE oauth_apps DROP COLUMN verified_at, DROP COLUMN verified_by, DROP COLUMN verification_note,
    DROP COLUMN verification_status, DROP CONSTRAINT oauth_apps_scopes_check, DROP COLUMN scopes;
DROP INDEX users_slack_id_unique_idx;

-- +goose StatementEnd
