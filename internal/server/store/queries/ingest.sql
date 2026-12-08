-- Queries for internal/server/ingest. Every query is scoped to one user_id.

-- name: LockUserIngest :exec
-- Serialises ingest batches for one user until the transaction ends.
-- 1001 namespaces the lock so it can't collide with other advisory locks.
SELECT pg_advisory_xact_lock(1001, hashtext(sqlc.arg(user_id)::uuid::text));

-- name: InsertHeartbeats :many
-- Inserts a batch in one round trip. rows is a JSON array of objects whose
-- keys match the column list below (fields_hash hex-encoded, time RFC 3339).
-- Duplicates are skipped; projects rows are created for new project names.
-- Returns the time of each heartbeat that was actually inserted.
WITH inserted AS (
    INSERT INTO heartbeats (
        user_id, time, fields_hash, source, entity, type, category, project, branch,
        language, editor, plugin, machine, operating_system, user_agent, is_write,
        lines, lineno, cursorpos, line_additions, line_deletions, project_root_count,
        dependencies, ai_model, ai_session, ai_input_tokens, ai_output_tokens,
        ai_prompt_length, ai_line_changes, human_line_changes
    )
    SELECT
        sqlc.arg(user_id)::uuid, b.time, decode(b.fields_hash, 'hex'), sqlc.arg(source)::text,
        b.entity, b.type, b.category, b.project, b.branch, b.language, b.editor, b.plugin,
        b.machine, b.operating_system, b.user_agent, b.is_write, b.lines, b.lineno,
        b.cursorpos, b.line_additions, b.line_deletions, b.project_root_count,
        coalesce(b.dependencies, '{}'), b.ai_model, b.ai_session, b.ai_input_tokens,
        b.ai_output_tokens, b.ai_prompt_length, b.ai_line_changes, b.human_line_changes
    FROM jsonb_to_recordset(sqlc.arg(rows)::jsonb) AS b(
        time timestamptz, fields_hash text, entity text, type text, category text,
        project text, branch text, language text, editor text, plugin text,
        machine text, operating_system text, user_agent text, is_write boolean,
        lines integer, lineno integer, cursorpos integer, line_additions integer,
        line_deletions integer, project_root_count integer, dependencies text[],
        ai_model text, ai_session text, ai_input_tokens bigint, ai_output_tokens bigint,
        ai_prompt_length integer, ai_line_changes integer, human_line_changes integer
    )
    ON CONFLICT (user_id, fields_hash, time) DO NOTHING
    RETURNING heartbeats.time, heartbeats.project
),
new_projects AS (
    INSERT INTO projects (user_id, name)
    SELECT DISTINCT sqlc.arg(user_id)::uuid, i.project
    FROM inserted i
    WHERE i.project <> ''
    ON CONFLICT (user_id, name) DO NOTHING
)
SELECT inserted.time FROM inserted;

-- name: UpgradeImportedHeartbeats :many
-- Gives the batch's source (editor or agent) to stored heartbeats from the
-- Hackatime import that the batch holds again (same fields hash and time):
-- Logbook has now received them itself. InsertHeartbeats skips them as
-- duplicates, so without this their minutes would stay imported. rows is
-- the array InsertHeartbeats takes. Returns the time of each heartbeat it
-- changed. Each batch row is one primary-key probe on (user_id, time), in
-- the one partition that holds its time.
UPDATE heartbeats h
SET source = sqlc.arg(source)::text
FROM jsonb_to_recordset(sqlc.arg(rows)::jsonb) AS b(time timestamptz, fields_hash text)
WHERE h.user_id = sqlc.arg(user_id)::uuid
  AND h.fields_hash = decode(b.fields_hash, 'hex')
  AND h.time = b.time
  AND h.source = 'import'
  AND sqlc.arg(source)::text IN ('editor', 'agent')
RETURNING h.time;

-- name: FirstHeartbeatTime :one
-- The user's earliest heartbeat, or NULL. Reads one row from the oldest
-- non-empty partition via the (user_id, time) primary key.
SELECT time FROM heartbeats WHERE user_id = sqlc.arg(user_id)::uuid ORDER BY time LIMIT 1;

-- name: ListRollupHeartbeats :many
-- Reads the heartbeats a rollup recompute needs. The ranges are inclusive and
-- never overlap, so no row is returned twice. The read is driven from the
-- ranges: each one gets its own index range scan on (user_id, time) with
-- runtime partition pruning, so a batch spread over months reads only the
-- few minutes around each heartbeat, not everything in between.
SELECT h.time, h.fields_hash, h.source, h.project, h.language, h.editor, h.operating_system, h.category
FROM (
    -- Two set-returning functions in one SELECT list are zipped row by row.
    SELECT unnest(sqlc.arg(range_starts)::timestamptz[]) AS lo,
           unnest(sqlc.arg(range_ends)::timestamptz[]) AS hi
) r
CROSS JOIN LATERAL (
    SELECT hb.time, hb.fields_hash, hb.source, hb.project, hb.language, hb.editor, hb.operating_system,
           hb.category
    FROM heartbeats hb
    WHERE hb.user_id = sqlc.arg(user_id)::uuid
      AND hb.time >= r.lo
      AND hb.time <= r.hi
    -- OFFSET 0 stops the planner flattening this subquery into a plain join
    -- (which scans every partition for the user and filters afterwards), so
    -- it stays a parameterised scan per range. Checked with EXPLAIN ANALYZE
    -- on 200k seeded heartbeats: one pkey range scan per range, every other
    -- partition "never executed".
    OFFSET 0
) h
UNION
-- The latest heartbeat before each range, so the first heartbeat in a range
-- knows its gap (a long break is credited 2 minutes, a first-ever heartbeat 0).
SELECT p.time, p.fields_hash, p.source, p.project, p.language, p.editor, p.operating_system, p.category
FROM (
    SELECT unnest(sqlc.arg(range_starts)::timestamptz[]) AS lo
) r2
CROSS JOIN LATERAL (
    SELECT hb.time, hb.fields_hash, hb.source, hb.project, hb.language, hb.editor, hb.operating_system,
           hb.category
    FROM heartbeats hb
    WHERE hb.user_id = sqlc.arg(user_id)::uuid
      AND hb.time < r2.lo
    ORDER BY hb.time DESC, hb.fields_hash DESC
    LIMIT 1
) p
ORDER BY time, fields_hash;

-- name: ReplaceUserMinutes :exec
-- Makes the 'you' rows inside the given windows equal to the supplied set in
-- one round trip: upserts the fresh rows and deletes every other 'you' row in
-- the windows. Both parts see the same snapshot and touch disjoint rows.
WITH fresh AS (
    -- Several set-returning functions in one SELECT list are zipped row by row.
    SELECT
        unnest(sqlc.arg(minutes)::timestamptz[]) AS minute,
        unnest(sqlc.arg(projects)::text[]) AS project,
        unnest(sqlc.arg(languages)::text[]) AS language,
        unnest(sqlc.arg(editors)::text[]) AS editor,
        unnest(sqlc.arg(operating_systems)::text[]) AS operating_system,
        unnest(sqlc.arg(categories)::text[]) AS category,
        unnest(sqlc.arg(seconds)::smallint[]) AS seconds,
        unnest(sqlc.arg(imported)::boolean[]) AS imported
),
upserted AS (
    INSERT INTO user_minutes (
        user_id, minute, project, language, editor, operating_system, category, label, seconds, imported
    )
    SELECT sqlc.arg(user_id)::uuid, f.minute, f.project, f.language, f.editor, f.operating_system,
           f.category, 'you', f.seconds, f.imported
    FROM fresh f
    ON CONFLICT (user_id, minute, project, language, editor, operating_system, category, label)
    DO UPDATE SET seconds = EXCLUDED.seconds, imported = EXCLUDED.imported
    -- Skip unchanged rows: most minutes of a recomputed window keep their
    -- value, and rewriting them would only produce dead tuples and WAL.
    WHERE (user_minutes.seconds, user_minutes.imported) IS DISTINCT FROM (EXCLUDED.seconds, EXCLUDED.imported)
)
DELETE FROM user_minutes um
USING (
    SELECT unnest(sqlc.arg(window_starts)::timestamptz[]) AS lo,
           unnest(sqlc.arg(window_ends)::timestamptz[]) AS hi
) w
WHERE um.user_id = sqlc.arg(user_id)::uuid
  AND um.label = 'you'
  AND um.minute >= w.lo
  AND um.minute < w.hi
  AND NOT EXISTS (
      SELECT 1 FROM fresh f
      WHERE f.minute = um.minute AND f.project = um.project AND f.language = um.language
        AND f.editor = um.editor AND f.operating_system = um.operating_system AND f.category = um.category
  );

-- name: SumUserMinutesByGroup :many
-- Totals a user's 'you' seconds in [start_time, end_time) per rollup group.
SELECT project, language, editor, operating_system, category, sum(seconds)::bigint AS seconds
FROM user_minutes
WHERE user_id = sqlc.arg(user_id)
  AND label = 'you'
  AND minute >= sqlc.arg(start_time)
  AND minute < sqlc.arg(end_time)
GROUP BY project, language, editor, operating_system, category;

-- name: LastHeartbeatTime :one
SELECT time FROM heartbeats WHERE user_id = sqlc.arg(user_id)::uuid ORDER BY time DESC LIMIT 1;

-- name: ListUserIDsWithHeartbeats :many
SELECT id FROM users u WHERE EXISTS (SELECT 1 FROM heartbeats h WHERE h.user_id = u.id) ORDER BY id;
