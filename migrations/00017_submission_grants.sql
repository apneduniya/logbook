-- +goose Up
-- +goose StatementBegin

-- Submission grants (ADR 0009, "Browser submissions"). Before the web app
-- asks the user's loopback agent to preview or confirm a submission, it
-- gets a grant here with the user's session; the agent redeems the grant
-- with its own API key before it does anything. A grant is 256 random
-- bits, stored only as their SHA-256, for one user, one action and one
-- exact request (project, range and program). It can be redeemed once,
-- within five minutes. Expired grants are deleted.
CREATE TABLE submission_grants (
    token_hash   bytea PRIMARY KEY CHECK (length(token_hash) = 32),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    action       text NOT NULL CHECK (action IN ('preview', 'confirm')),
    project      text NOT NULL CHECK (octet_length(project) BETWEEN 1 AND 256),
    from_day     date NOT NULL,
    to_day       date NOT NULL CHECK (to_day >= from_day AND to_day - from_day < 92),
    program      text NOT NULL CHECK (octet_length(program) <= 64),
    created_at   timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL CHECK (expires_at > created_at),
    redeemed_at  timestamptz
);
CREATE INDEX submission_grants_expires_idx ON submission_grants (expires_at);
CREATE INDEX submission_grants_user_idx ON submission_grants (user_id);

-- +goose StatementEnd

-- +goose Down
DROP TABLE submission_grants;
