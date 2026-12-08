// Package ingest accepts WakaTime-format heartbeats (ADR 0005), stores them
// deduplicated, and keeps the per-minute rollups in user_minutes up to date.
// It also serves the WakaTime status-bar endpoint, which reads those rollups.
//
// It owns: the heartbeat endpoints and their wakatime-cli contract, heartbeat
// normalisation and validation, the insert-and-recompute transaction, and the
// "today" status bar. It does not own authentication (the API-key middleware
// is injected), dashboards or program stats (internal/server/stats), live
// fan-out (it only calls a Publisher), or the duration rule itself, which
// lives in the pure package ingest/rollup (see its doc for the rule, the
// 60-second cap, how empty projects and operating systems are named, and
// which minutes count as imported).
//
// # One batch, one transaction
//
// Service.Ingest validates each heartbeat, then in a single transaction:
//
//  1. takes a per-user advisory lock (pg_advisory_xact_lock), so concurrent
//     batches for one user serialise and never recompute the same minutes
//     from different snapshots;
//  2. inserts the batch in one statement (ON CONFLICT (user_id, fields_hash,
//     time) DO NOTHING) that also creates projects rows for new names;
//  3. when the batch came from an editor or the agent and holds heartbeats
//     already stored from the Hackatime import, gives them the batch's
//     source: Logbook has now received them itself (the agent mirrors
//     heartbeats to Hackatime, so an import can store one before the
//     agent's upload arrives);
//  4. reads every heartbeat in the windows around the inserted and upgraded
//     heartbeats in one query;
//  5. replaces the 'you' rows of user_minutes in those windows in one
//     statement.
//
// After commit it calls Publisher.MinutesChanged with the span of the
// recomputed windows. A batch that inserts and upgrades nothing (all
// duplicates or all invalid) changes no rollups and publishes nothing.
//
// # Heartbeat fields
//
// The HTTP layer only reads the headers wakatime-cli sends (User-Agent,
// X-Machine-Name) into a Client; the service applies one attribution rule to
// every caller, including the Hackatime importer, which passes no Client.
// Matching Hackatime, user_agent comes from the body's user_agent, then the
// body's plugin, then the User-Agent header; the editor and OS that user
// agent names win over the body, and its plugin token fills an empty plugin;
// X-Machine-Name wins over the body's machine. Every string has NUL bytes
// removed (Postgres can't store them), project names have control
// characters stripped and are trimmed, the placeholders "<<LAST_PROJECT>>",
// "<<LAST_LANGUAGE>>" and "<<LAST_BRANCH>>" become "" (so their time counts
// as Unknown/Other and no project is created for them), empty category
// becomes "coding" and empty type becomes "file".
//
// The operating system is stored as the user agent or the body named it,
// because the fields hash covers it. Rollups name it by useragent.OS, the
// lowercase form a user agent gives ("windows" for a body's "Windows",
// "macos" for "Darwin"), so one OS never splits into two rollup keys.
package ingest
