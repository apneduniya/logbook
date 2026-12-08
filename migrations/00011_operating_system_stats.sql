-- Two new rollup attributes (internal/server/ingest/rollup):
--   - operating_system, the heartbeat's operating system, joins the key;
--     heartbeats without one roll up under 'Unknown'.
--   - imported is true when only heartbeats from the Hackatime import reach
--     into the minute, so imported history can be told apart from time
--     Logbook received itself.
--
-- Both columns have constant defaults, which Postgres records without
-- rewriting the table, so the only slow step is rebuilding the primary key
-- index. Existing rows read 'Unknown' and false until
-- `logbook-server rebuild-rollups` recomputes them from the stored
-- heartbeats. Run it once after deploying: it is exact, and safe while the
-- server is serving.
--
-- Rolling back: run this Down before starting a server built without these
-- columns. That server's ingest upserts on the old key, which only exists
-- again once rows that differ by operating system are merged.

-- +goose Up
ALTER TABLE user_minutes
    ADD COLUMN operating_system text NOT NULL DEFAULT 'Unknown',
    ADD COLUMN imported boolean NOT NULL DEFAULT false,
    DROP CONSTRAINT user_minutes_pkey,
    ADD PRIMARY KEY (user_id, minute, project, language, editor, operating_system, category, label);

-- +goose Down
ALTER TABLE user_minutes DROP CONSTRAINT user_minutes_pkey;

-- Merge rows that differ only by operating system. A minute's rows add up
-- to at most 60 seconds, so every merged row still passes the seconds check.
WITH split AS (
    DELETE FROM user_minutes
    RETURNING user_id, minute, project, language, editor, category, label, seconds
)
INSERT INTO user_minutes (user_id, minute, project, language, editor, category, label, seconds)
SELECT user_id, minute, project, language, editor, category, label, sum(seconds)
FROM split
GROUP BY user_id, minute, project, language, editor, category, label;

ALTER TABLE user_minutes
    DROP COLUMN operating_system,
    DROP COLUMN imported,
    ADD PRIMARY KEY (user_id, minute, project, language, editor, category, label);
