-- Queries for the stats, projects and profiles packages.
-- Aggregates read user_minutes only, never heartbeats (ADR 0002).
-- Credited time is label = 'you'; other labels are reported separately.

-- name: StatsUserTimezone :one
SELECT timezone FROM users WHERE id = $1;

-- name: StatsBreakdown :many
-- One pass over the range, returned as (dimension, key, seconds) rows.
-- Days are local dates in the given IANA time zone.
WITH m AS (
    SELECT project, language, editor, operating_system, category, label,
           (minute AT TIME ZONE sqlc.arg(tz)::text)::date AS day,
           EXTRACT(ISODOW FROM minute AT TIME ZONE sqlc.arg(tz)::text)::int AS weekday,
           EXTRACT(HOUR FROM minute AT TIME ZONE sqlc.arg(tz)::text)::int AS hour,
           sum(seconds)::bigint AS seconds
    FROM user_minutes
    WHERE user_id = sqlc.arg(user_id)
      AND minute >= sqlc.arg(from_time)
      AND minute < sqlc.arg(to_time)
      AND (sqlc.narg(project)::text IS NULL OR project = sqlc.narg(project)::text)
    GROUP BY 1, 2, 3, 4, 5, 6, 7, 8, 9
)
SELECT 'label'::text AS dimension, m.label::text AS key, sum(m.seconds)::bigint AS seconds
FROM m GROUP BY m.label
UNION ALL
SELECT 'project'::text, m.project::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.project
UNION ALL
SELECT 'language'::text, m.language::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.language
UNION ALL
SELECT 'editor'::text, m.editor::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.editor
UNION ALL
SELECT 'operating_system'::text, m.operating_system::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.operating_system
UNION ALL
SELECT 'category'::text, m.category::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.category
UNION ALL
SELECT 'day'::text, to_char(m.day, 'YYYY-MM-DD'), sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.day
UNION ALL
SELECT 'rhythm'::text, ((m.weekday - 1) * 24 + m.hour)::text, sum(m.seconds)::bigint
FROM m WHERE m.label = 'you' GROUP BY m.weekday, m.hour;

-- name: StatsQualifyingDays :many
-- Local dates on which the user was credited at least min_seconds.
SELECT to_char((minute AT TIME ZONE sqlc.arg(tz)::text)::date, 'YYYY-MM-DD')::text AS day
FROM user_minutes
WHERE user_id = sqlc.arg(user_id) AND label = 'you'
GROUP BY (minute AT TIME ZONE sqlc.arg(tz)::text)::date
HAVING sum(seconds) >= sqlc.arg(min_seconds)::bigint
ORDER BY (minute AT TIME ZONE sqlc.arg(tz)::text)::date;

-- name: StatsQualifyingDaysBetween :many
-- Like StatsQualifyingDays, but only for minutes in [from_time, to_time).
-- Callers pass whole local days so each day's sum is complete.
SELECT to_char((minute AT TIME ZONE sqlc.arg(tz)::text)::date, 'YYYY-MM-DD')::text AS day
FROM user_minutes
WHERE user_id = sqlc.arg(user_id) AND label = 'you'
  AND minute >= sqlc.arg(from_time)
  AND minute < sqlc.arg(to_time)
GROUP BY (minute AT TIME ZONE sqlc.arg(tz)::text)::date
HAVING sum(seconds) >= sqlc.arg(min_seconds)::bigint
ORDER BY (minute AT TIME ZONE sqlc.arg(tz)::text)::date;

-- name: ProjectsMinuteTotals :many
-- Per (project, language): credited seconds and last activity of any label.
SELECT project, language,
       coalesce(sum(seconds) FILTER (WHERE label = 'you'), 0)::bigint AS seconds,
       max(minute)::timestamptz AS last_minute
FROM user_minutes
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(project)::text IS NULL OR project = sqlc.narg(project)::text)
GROUP BY project, language;

-- name: ProjectsSourceTotals :many
-- Compute the imported share of a project's raw activity. The project page
-- applies this ratio to the minute-capped total so source amounts still add
-- up exactly when several projects overlap a minute's 60-second cap.
WITH intervals AS (
    SELECT (CASE WHEN heartbeat.project = '' THEN 'Unknown' ELSE heartbeat.project END)::text AS project,
           heartbeat.source,
           extract(epoch FROM heartbeat.time -
               greatest(previous.time, heartbeat.time - interval '2 minutes')) AS seconds
    FROM heartbeats AS heartbeat
    CROSS JOIN LATERAL (
        SELECT prior.time
        FROM heartbeats AS prior
        WHERE prior.user_id = heartbeat.user_id
          AND (prior.time, prior.fields_hash) < (heartbeat.time, heartbeat.fields_hash)
        ORDER BY prior.time DESC, prior.fields_hash DESC
        LIMIT 1
    ) AS previous
    WHERE heartbeat.user_id = sqlc.arg(user_id)::uuid
      AND (CASE WHEN heartbeat.project = '' THEN 'Unknown' ELSE heartbeat.project END) = sqlc.arg(project)::text
      AND heartbeat.time > previous.time
)
SELECT project,
       coalesce(sum(seconds) FILTER (WHERE source = 'import') / nullif(sum(seconds), 0), 0)::float8
           AS imported_fraction
FROM intervals
GROUP BY project;

-- name: ProjectsAllSourceTotals :many
-- The same source split for every project in one pass, for the dashboard's
-- project list. Previous heartbeat is global to the user, matching the
-- per-project query above.
WITH ordered AS (
    SELECT (CASE WHEN project = '' THEN 'Unknown' ELSE project END)::text AS project, source, time,
           lag(time) OVER (ORDER BY time, fields_hash) AS previous_time
    FROM heartbeats
    WHERE user_id = sqlc.arg(user_id)::uuid
), intervals AS (
    SELECT project, source,
           extract(epoch FROM time -
               greatest(previous_time, time - interval '2 minutes')) AS seconds
    FROM ordered
    WHERE previous_time IS NOT NULL
      AND time > previous_time
)
SELECT project,
       coalesce(sum(seconds) FILTER (WHERE source = 'import') / nullif(sum(seconds), 0), 0)::float8
           AS imported_fraction
FROM intervals
GROUP BY project;

-- name: ProjectsSettingsList :many
SELECT * FROM projects WHERE user_id = $1;

-- name: ProjectsSettingsGet :one
SELECT * FROM projects WHERE user_id = $1 AND name = $2;

-- name: ProjectsSettingsEnsure :exec
-- Creates the settings row with defaults if it doesn't exist yet, so that
-- ProjectsSettingsGetForUpdate always has a row to lock.
INSERT INTO projects (user_id, name) VALUES ($1, $2)
ON CONFLICT (user_id, name) DO NOTHING;

-- name: ProjectsSettingsGetForUpdate :one
-- Locks the row until the transaction ends, so concurrent updates are
-- serialised and each audit entry sees the true previous values.
SELECT * FROM projects WHERE user_id = $1 AND name = $2 FOR UPDATE;

-- name: ProjectsSettingsUpsert :one
-- Partial update: a NULL argument keeps the current (or default) value.
INSERT INTO projects (user_id, name, repo_url, hidden, archived)
VALUES (
    sqlc.arg(user_id), sqlc.arg(name),
    coalesce(sqlc.narg(repo_url)::text, ''),
    coalesce(sqlc.narg(hidden)::boolean, false),
    coalesce(sqlc.narg(archived)::boolean, false)
)
ON CONFLICT (user_id, name) DO UPDATE SET
    repo_url   = coalesce(sqlc.narg(repo_url)::text, projects.repo_url),
    hidden     = coalesce(sqlc.narg(hidden)::boolean, projects.hidden),
    archived   = coalesce(sqlc.narg(archived)::boolean, projects.archived),
    updated_at = now()
RETURNING *;

-- name: ProfileGetByID :one
SELECT id, username::text AS username, display_name, avatar_url, timezone, profile_public, created_at
FROM users WHERE id = $1;

-- name: ProfileGetByIDForUpdate :one
-- Locks the user row until the transaction ends (see ProjectsSettingsGetForUpdate).
SELECT id, username::text AS username, display_name, avatar_url, timezone, profile_public, created_at
FROM users WHERE id = $1 FOR UPDATE;

-- name: ProfileGetByUsername :one
SELECT id, username::text AS username, display_name, avatar_url, timezone, profile_public, created_at
FROM users WHERE username = sqlc.arg(username)::citext;

-- name: ProfileUpdate :one
-- Partial update: a NULL argument keeps the current value.
UPDATE users SET
    display_name   = coalesce(sqlc.narg(display_name)::text, display_name),
    timezone       = coalesce(sqlc.narg(timezone)::text, timezone),
    profile_public = coalesce(sqlc.narg(profile_public)::boolean, profile_public),
    updated_at     = now()
WHERE id = sqlc.arg(id)
RETURNING id, username::text AS username, display_name, avatar_url, timezone, profile_public, created_at;

-- name: ProfileTimezoneKnown :one
SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_timezone_names WHERE name = sqlc.arg(name)::text) AS known;

-- name: ProfilePublicTotals :many
-- Per (project, language) totals for a public profile, excluding hidden projects.
SELECT m.project, m.language, coalesce(p.repo_url, '')::text AS repo_url,
       coalesce(sum(m.seconds), 0)::bigint AS seconds,
       coalesce(sum(m.seconds) FILTER (WHERE m.minute >= sqlc.arg(since)), 0)::bigint AS recent_seconds
FROM user_minutes m
LEFT JOIN projects p ON p.user_id = m.user_id AND p.name = m.project
WHERE m.user_id = sqlc.arg(user_id)
  AND m.label = 'you'
  AND NOT coalesce(p.hidden, false)
GROUP BY m.project, m.language, p.repo_url;

-- name: StatsCreditedBreakdown :many
-- Credited time from the agent's labelled minutes in credited_minutes (see
-- ADR 0014) in [from_time, to_time), as (dimension, key, seconds) rows:
--   - credited: capped credited seconds in total (empty key);
--   - project: capped credited seconds per project;
--   - day: capped credited seconds per local day (YYYY-MM-DD);
--   - label: 60 s for every minute with any row, counted once under its
--     strongest label (you, then agent, then idle);
--   - multi_device: the number of minutes in which two or more devices
--     credited time labelled you (empty key).
-- With a project filter, only that project's rows count, but the 60-second
-- cap is still computed over every project of the minute.
WITH cp AS (
    SELECT v.minute, v.project, v.seconds
    FROM credited_project_minutes v
    WHERE v.user_id = sqlc.arg(user_id)
      AND v.minute >= sqlc.arg(from_time)
      AND v.minute < sqlc.arg(to_time)
      AND (sqlc.narg(project)::text IS NULL OR v.project = sqlc.narg(project)::text)
),
lm AS (
    SELECT c.minute,
           bool_or(c.label = 'you') AS has_you,
           bool_or(c.label = 'agent') AS has_agent,
           count(DISTINCT c.device_id) FILTER (WHERE c.label = 'you' AND c.credited > 0) AS you_devices
    FROM credited_minutes c
    WHERE c.user_id = sqlc.arg(user_id)
      AND c.minute >= sqlc.arg(from_time)
      AND c.minute < sqlc.arg(to_time)
      AND (sqlc.narg(project)::text IS NULL OR c.project = sqlc.narg(project)::text)
    GROUP BY c.minute
),
labelled AS (
    SELECT lm.minute,
           CASE WHEN lm.has_you THEN 'you' WHEN lm.has_agent THEN 'agent' ELSE 'idle' END AS label
    FROM lm
),
ai_editor AS (
    SELECT DISTINCT ON (c.minute) c.minute, c.ai_harness
    FROM credited_minutes c
    WHERE c.user_id = sqlc.arg(user_id)
      AND c.minute >= sqlc.arg(from_time)
      AND c.minute < sqlc.arg(to_time)
      AND c.label = 'agent'
      AND c.ai_harness <> ''
      AND (sqlc.narg(project)::text IS NULL OR c.project = sqlc.narg(project)::text)
    ORDER BY c.minute, c.updated_at DESC, c.ai_harness
)
SELECT 'credited'::text AS dimension, ''::text AS key, coalesce(sum(cp.seconds), 0)::bigint AS seconds
FROM cp
UNION ALL
SELECT 'project'::text, cp.project::text, sum(cp.seconds)::bigint
FROM cp GROUP BY cp.project
UNION ALL
SELECT 'day'::text, to_char((cp.minute AT TIME ZONE sqlc.arg(tz)::text)::date, 'YYYY-MM-DD'), sum(cp.seconds)::bigint
FROM cp GROUP BY (cp.minute AT TIME ZONE sqlc.arg(tz)::text)::date
UNION ALL
SELECT 'ai_project'::text, c.project::text, count(DISTINCT c.minute) * 60::bigint
FROM credited_minutes c
WHERE c.user_id = sqlc.arg(user_id)
  AND c.minute >= sqlc.arg(from_time)
  AND c.minute < sqlc.arg(to_time)
  AND c.label = 'agent'
  AND (sqlc.narg(project)::text IS NULL OR c.project = sqlc.narg(project)::text)
GROUP BY c.project
UNION ALL
SELECT 'ai_day'::text,
       to_char((c.minute AT TIME ZONE sqlc.arg(tz)::text)::date, 'YYYY-MM-DD'),
       (count(DISTINCT c.minute) * 60)::bigint
FROM credited_minutes c
WHERE c.user_id = sqlc.arg(user_id)
  AND c.minute >= sqlc.arg(from_time)
  AND c.minute < sqlc.arg(to_time)
  AND c.label = 'agent'
  AND (sqlc.narg(project)::text IS NULL OR c.project = sqlc.narg(project)::text)
GROUP BY (c.minute AT TIME ZONE sqlc.arg(tz)::text)::date
UNION ALL
SELECT 'label'::text, labelled.label::text, (count(*) * 60)::bigint
FROM labelled GROUP BY labelled.label
UNION ALL
SELECT 'multi_device'::text, ''::text, count(*)::bigint
FROM lm WHERE lm.you_devices >= 2
UNION ALL
SELECT 'ai_editor'::text, ai_editor.ai_harness::text, (count(*) * 60)::bigint
FROM ai_editor GROUP BY ai_editor.ai_harness;

-- name: StatsUserHasDevices :one
-- Whether the user has ever registered a device. Without one there is no
-- evidence, and stats report credited time as null rather than 0.
SELECT EXISTS (SELECT 1 FROM devices WHERE user_id = $1) AS has_devices;

-- name: ProjectsCreditedTotals :many
-- All-time human-credit seconds and agent-only minutes per project, plus the
-- last minute any device reported for it.
WITH human AS (
    SELECT v.project, coalesce(sum(v.seconds), 0)::bigint AS seconds,
           max(v.minute)::timestamptz AS last_minute
    FROM credited_project_minutes v
    WHERE v.user_id = sqlc.arg(user_id)
      AND (sqlc.narg(project)::text IS NULL OR v.project = sqlc.narg(project)::text)
    GROUP BY v.project
), ai AS (
    SELECT c.project, (count(DISTINCT c.minute) * 60)::bigint AS ai_seconds,
           max(c.minute)::timestamptz AS last_minute
    FROM credited_minutes c
    WHERE c.user_id = sqlc.arg(user_id)
      AND c.label = 'agent'
      AND (sqlc.narg(project)::text IS NULL OR c.project = sqlc.narg(project)::text)
    GROUP BY c.project
), projects AS (
    SELECT project FROM human
    UNION
    SELECT project FROM ai
)
SELECT projects.project,
       coalesce(human.seconds, 0)::bigint AS seconds,
       coalesce(ai.ai_seconds, 0)::bigint AS ai_seconds,
       greatest(human.last_minute, ai.last_minute)::timestamptz AS last_minute
FROM projects
LEFT JOIN human USING (project)
LEFT JOIN ai USING (project);

-- name: ProfilePublicCredited :many
-- Per-project capped credited seconds for a public profile, all time and
-- since `since`, excluding hidden projects.
SELECT v.project, coalesce(p.repo_url, '')::text AS repo_url,
       coalesce(sum(v.seconds), 0)::bigint AS seconds,
       coalesce(sum(v.seconds) FILTER (WHERE v.minute >= sqlc.arg(since)), 0)::bigint AS recent_seconds
FROM credited_project_minutes v
LEFT JOIN projects p ON p.user_id = v.user_id AND p.name = v.project
WHERE v.user_id = sqlc.arg(user_id)
  AND NOT coalesce(p.hidden, false)
GROUP BY v.project, p.repo_url;
