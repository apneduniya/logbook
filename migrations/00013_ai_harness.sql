-- Keep the AI harness name beside agent-labelled minute totals. No prompt,
-- code, or session payload is sent with this aggregate dimension.
-- +goose Up
ALTER TABLE credited_minutes
    ADD COLUMN ai_harness text NOT NULL DEFAULT ''
    CHECK (ai_harness = '' OR (label = 'agent' AND ai_harness IN (
        'claude-code', 'codex', 'gemini-cli', 'opencode', 'cursor', 'copilot'
    )));

-- +goose Down
ALTER TABLE credited_minutes DROP COLUMN ai_harness;
