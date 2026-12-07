-- +goose Up
ALTER TABLE user_minutes
    ADD COLUMN operating_system text NOT NULL DEFAULT 'Unknown';

-- True when only heartbeats from the Hackatime import reach into the minute
-- (see internal/server/ingest/rollup). Filled in by the rollup.
ALTER TABLE user_minutes
    ADD COLUMN imported boolean NOT NULL DEFAULT false;

-- Heartbeats already retain the operating system. Use the most common
-- heartbeat OS within each old minute rollup so existing dashboards retain
-- their history without adding or removing seconds.
WITH per_minute AS (
    SELECT user_id, date_trunc('minute', time) AS minute, project, language, editor, category,
           mode() WITHIN GROUP (ORDER BY operating_system) AS operating_system
    FROM heartbeats
    WHERE operating_system <> ''
    GROUP BY user_id, date_trunc('minute', time), project, language, editor, category
)
UPDATE user_minutes AS minutes
SET operating_system = per_minute.operating_system
FROM per_minute
WHERE per_minute.user_id = minutes.user_id
  AND per_minute.minute = minutes.minute
  AND per_minute.project = minutes.project
  AND per_minute.language = minutes.language
  AND per_minute.editor = minutes.editor
  AND per_minute.category = minutes.category;

ALTER TABLE user_minutes
    DROP CONSTRAINT user_minutes_pkey;

ALTER TABLE user_minutes
    ADD PRIMARY KEY (user_id, minute, project, language, editor, operating_system, category, label);

-- +goose Down
ALTER TABLE user_minutes
    DROP CONSTRAINT user_minutes_pkey;

ALTER TABLE user_minutes
    DROP COLUMN operating_system,
    DROP COLUMN imported;

ALTER TABLE user_minutes
    ADD PRIMARY KEY (user_id, minute, project, language, editor, category, label);
