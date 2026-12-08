-- Store the AI harness that produced an agent-labelled minute. This is only
-- a timing dimension; prompts and code remain in the local event log.
ALTER TABLE credited_minutes ADD COLUMN ai_harness TEXT NOT NULL DEFAULT '';
