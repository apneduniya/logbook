# Submissions and review API

How a user submits a project's hours, how the server re-checks them, and what reviewers read (ADR 0019, ADR 0020). Packages: `internal/server/submissions` (upload, storage, the re-check and retention jobs, serving the packet, decisions, each program's inbox), `pkg/submission` (the wire types below, the verifier, the cap, the packet builder and the offline bundle check, shared with the agent and `logbook verify`), `pkg/replay`, `pkg/evidence`.

## Conventions

As in [devices.md](devices.md): API-key auth for the agent, session auth (plus `X-CSRF-Token` on writes) for the browser, errors as `{"error": "message"}`. Times are RFC 3339 UTC; days are `YYYY-MM-DD` UTC.

- A submission `{id}` that isn't a UUID, doesn't exist, or isn't the caller's is `404 {"error": "submission not found"}`.
- **Rate limits** per user: `POST /api/v1/submissions` and `POST /api/v1/submissions/{id}/parts` share a burst of 10, refilled at 10 per hour. `GET /api/v1/me/submissions/plan`: a burst of 60, refilled at 1 per second. `POST /api/v1/review/{token}/decision`: a burst of 30, refilled at 30 per minute. `GET /api/v1/review/{token}`: per IP, a burst of 120, refilled at 120 per minute. `GET /api/v1/submissions*`: per token, a burst of 600, refilled at 600 per minute (ADR 0021). The submitter check: a burst of 120, refilled at 120 per hour, per member and per program app (see "The submitter check"). Over the limit: `429` with `Retry-After`.
- **CORS:** the agent's routes (`/api/v1/me/submissions/plan`, `POST /api/v1/submissions*`) and the program's client-credentials routes (`GET /api/v1/submissions*`) answer no CORS; the review link, decisions and the user's and members' lists keep the web origin's CORS.
- Every answer that can carry a review link (`/api/v1/me/submissions*`, the program lists, `POST /api/v1/submissions`) is `Cache-Control: no-store`. No log line records a review token: every request under `/api/v1/review/` (matched on the cleaned path, in any case) is logged as `/api/v1/review/{token}/…`, whether a route answered it or not (a CORS preflight, a `404`, a `405`, a redirect), and so is the path of a `5xx`'s error line (`httpapi.LoggedPath`). The one exception is a request that matched one of the maker Admin panel's routes, which start with a literal segment (`/api/v1/review/oauth-apps…`, [programs.md](programs.md#oauth-app-verification-and-fraud-squad-requests)): it holds no token and is logged as it is.

## Status values

| `status` | Meaning |
|---|---|
| `verifying` | Uploaded; the re-check job hasn't finished |
| `ready` | Re-checked; the packet is built. Counts can include `mismatch` and `unbacked` minutes |
| `failed` | The bundle was invalid (a proof didn't match, a block is missing). `error` says why. Nothing is shown to reviewers |
| `withdrawn` | The submitter withdrew it before any decision |

Decision values: `approved`, `adjusted`, `rejected`, or `null` when none.

---

## `GET /api/v1/me/submissions/plan`

Auth: API key. What the agent needs to build a bundle.

Query: `project` (required), `from`, `to` (days, inclusive; at most 92 days).

`200`:
```json
{
  "project": "terra-bot",
  "from": "2026-11-01", "to": "2026-11-20",
  "devices": [
    {"id": "<uuid>", "name": "laptop", "sealed_through": "2026-11-24", "this_device": true, "revoked": false}
  ],
  "minutes": [
    {"device_id": "<uuid>", "minute": "2026-11-03T14:21:00Z", "project": "terra-bot",
     "label": "you", "credited": 60, "cuts": [], "flags": [], "rules_version": "v1",
     "computed_at": "2026-11-03T14:30:00Z", "snapshot": 48213}
  ]
}
```
- `submission.Plan` in Go. `minutes` are the rows the server holds for this project and range, every device and every label (cut and idle rows too), sorted by (device, minute). Rows stored before ADR 0017 have no key: `computed_at` and `snapshot` are `null`, and they can't be backed.
- `devices` are the devices with a row in the range, by id; `sealed_through` is the latest day the device has an evidence record for (any record), or `null` for a device that has sealed no day; `revoked` is true for a revoked device.
- `project` is normalised as credited minutes store it (control characters removed, surrounding space trimmed), and must then be 1–256 bytes.
- Optional query `device`: the agent's own device id. `this_device` is true for that device; it only helps the agent print which minutes it can back. Naming another user's device reveals nothing: every read is the caller's.
- `400` when `to` is after the `sealed_through` of some unrevoked device with rows in the range, saying the day the range can end on (the earliest `sealed_through` of those devices), or when such a device has sealed no day yet. Every unrevoked device with rows counts, whatever its rows' labels: their idle and cut rows are re-checked too. A revoked device can't seal any more days, so it never holds a range back: its rows on days it didn't seal are frozen and stay `unbacked`. The message says so, since a device that was replaced (a reinstall, a lost laptop) seals nothing more until the user revokes it.
- Optional query `submission`: the id of one of the caller's submissions. The plan is then that submission's **frozen** rows (every device) and the devices that have them, so a part built from it (`logbook submit … --add <id>`) lists no row the server didn't freeze. `project`, `from` and `to` must be the submission's (`400` naming them otherwise); the range isn't checked against sealed days (the freeze did that). `404` when it isn't the caller's submission (or isn't a UUID), and `409` as `POST /api/v1/submissions/{id}/parts` gives it when the submission takes no more parts.

## `POST /api/v1/submissions`

Auth: API key. `Content-Encoding: gzip` required; at most 32 MiB compressed and 256 MiB decompressed.

```json
{
  "project": "terra-bot",
  "from": "2026-11-01", "to": "2026-11-20",
  "program": "terra",
  "part": {
    "device_id": "<uuid>",
    "blocks": [
      {"day": "2026-11-03", "buckets": 812,
       "opened": [{"i": 0, "key": 0, "salt": "<hex>", "lines": ["{\"s\":48001,\"t\":\"…\",\"type\":\"repo\",\"v\":{…}}"]}],
       "edges": [{"i": 140, "key": 29361719, "bucket_hash": "<hex>"}],
       "hashes": ["<hex>", "…"]}
    ],
    "minutes": [{"minute": "2026-11-03T14:21:00Z", "computed_at": "…", "snapshot": 48213}]
  }
}
```
- `submission.Upload` and `submission.Part` in Go; `submission.Upload.Validate` is the synchronous shape check.
- `program` is optional: a public program's slug (ADR 0021). It is left out, not `""`, when there is none.
- `part.device_id` is a lowercase UUID.
- `blocks` follow ADR 0019 point 5: opened buckets with salt and lines, edge leaves, and subtree hashes. Each is its evidence `day` next to the proof's fields (`buckets`, `opened`, `edges`, `hashes`); at most one per day.
- `part.minutes` lists the minutes this part backs, each `{minute, computed_at, snapshot}`: whole UTC minutes, at most once each, with `minute` in `[computed_at − 60 min, computed_at)` and `snapshot ≥ 0`. Each must be a frozen row of that device with exactly that key, or the part is malformed. The server freezes **all** rows from the plan (every device) and the project's capped seconds per minute when it creates the submission; a minute not listed in any part is `unbacked`.
- The server checks synchronously, in this order: the body (gzip, size, JSON), `Upload.Validate`, the project, the range, the part's device (one of the caller's devices, revoked ones included: their evidence was signed before revocation), that every block's `day` has a stored evidence record with block fields, the program (a live public app a maker admin verified), and the Hackatime trust gate. Then, in one repeatable-read transaction, it checks the range against every device with rows (as the plan does), freezes the rows, the capped seconds and the cap inputs, stores the part, writes the audit entry and queues the re-check. Proofs themselves are checked by the job.
- **Trust gate (ADR 0020):** a linked account's stored trust level decides. When it was last read more than 24 hours ago (or never), it is re-read from Hackatime first (the trust refresher, with a 10-second timeout, keeping `red` sticky); if Hackatime can't be reached the last known level decides. `red` is refused; every other level, and no link at all, may submit. The unmasked level is stored with the submission (`trust_at_submission`, `null` without a link).
- The body may take up to 10 minutes to arrive (the server's usual 30-second read timeout is extended for uploads).
- **Upload memory:** decoding a body holds several times its decompressed size (about 1.3 GB at the 256 MiB limit), so uploads (this route and `/parts`) pass a gate: one upload per user at a time (another while one runs is `429` with `Retry-After: 60`); the compressed body is read in full first; then it waits for one of 2 decode slots server-wide (`submissions.DecodeSlots`, shared with the re-check job: see "The re-check job"), and after a minute (`HandlerOptions.UploadWait`) it is refused with `503` and `Retry-After: 60`. A malformed body costs the same until it is decoded.

| Status | Body | When |
|---|---|---|
| `202` | `{"id": "<uuid>", "status": "verifying", "review_url": "https://logbook.boogles.dev/r/<token>"}` | Accepted. Audited as `submission.create` (project, range, program, device and trust level; never the token). |
| `400` | error | Bad JSON or gzip, data after the JSON value, a shape error (`Upload.Validate`), a range ending after a device's sealed day, an unknown device, or a block with no stored evidence record. |
| `403` | `{"error": "your Hackatime account is banned, so you can't submit hours"}` | Linked Hackatime account is `red` (ADR 0020). |
| `404` | `{"error": "program not found"}` | Unknown, deleted, non-public or unverified program. |
| `409` | `{"error": "no counted minutes in this range"}` | No row of the project in the range has credit. |
| `413` | `{"error": "request body too large"}` | Over 32 MiB as sent or 256 MiB decompressed, found while the body streams. |
| `415` | error | No `Content-Encoding: gzip`. |
| `429` | error | The upload rate limit, or another upload of the user's is still in progress. |
| `503` | error | Every decode slot stayed busy (with uploads or re-checks) for a minute. |

`review_url` is on the web UI's origin. The token is 128 random bits, base64url without padding (22 characters). It is returned in full here, to the submitter on `GET /api/v1/me/submissions*`, and to the program (its members' inbox and its client-credentials token), which pastes it into Airtable and decides through it. Once withdrawn, `review_url` is `null` everywhere.

## `POST /api/v1/submissions/{id}/parts`

Auth: API key. Same body as `part` above, from another device of the same user, gzip as above. The same synchronous checks apply (device, blocks, trust gate, the upload gate), and one more: every minute the part lists must be a frozen row of its device in this submission with the same key (`submission.CheckListed`, the re-check's own rule), or it is refused with `400` before it is stored. Such a part would otherwise fail the whole submission in the re-check, other devices' verified minutes included. The part is stored, the status goes back to `verifying`, `version` goes up by one, and the re-check runs again for the whole submission.

| Status | Body | When |
|---|---|---|
| `202` | `{"id": "<uuid>", "status": "verifying"}` | Accepted. |
| `400` | error | As above, or the part lists a minute that isn't a frozen row of its device with that key. |
| `403`, `413`, `415`, `429`, `503` | error | As above. |
| `404` | `{"error": "submission not found"}` | Not one of the caller's submissions. |
| `409` | error | A decision exists, the submission was withdrawn or failed (submit again), its stored parts were deleted by retention (the re-check of the whole submission needs them; submit again), or that device already has a part. |

The agent (`logbook submit … --add <id>`) accepts `200`, `201`, `202` or `204`, with the body of `POST /api/v1/submissions` or none, and sends the same `Content-Encoding: gzip` and size limits.

## The agent's side

[docs/agent/submit.md](../agent/submit.md) settles what `logbook submit` and `logbook verify` do with these endpoints: the agent lists in its part only minutes whose rows share one key whose window holds the minute and that `crediting.BuildProofs` backs, and with `--add` only the submission's frozen rows (its plan with `submission=<id>`), so a part it builds never fails the submission; prints which other projects' rows and repo folders the part reveals before asking, refuses a range ending today, and maps `401`/`403`/`400`/`404`/`409`/`413`/`429` to plain messages. It never retries an upload by itself.

## `GET /api/v1/me/submissions`

Auth: session. `{"submissions": [...]}`, the user's submissions, newest first, each:

```json
{"id": "…", "project": "terra-bot", "from": "2026-11-01", "to": "2026-11-20",
 "program": {"slug": "terra", "name": "Terra"}, "status": "ready", "error": "…",
 "counted_seconds": 44640, "raw_seconds": 61200, "minutes": {"verified": 744, "mismatch": 0, "unbacked": 0},
 "decision": {"value": "adjusted", "approved_seconds": 40000, "reason": "…", "by": "reviewer-username", "at": "…"},
 "review_url": "https://logbook.boogles.dev/r/<token>", "created_at": "…"}
```
- `program` is `null` without one. A deleted program keeps its slug and name.
- `error` is only present on `failed`: one short plain sentence, such as `The evidence from "laptop" doesn't match its signed records.` (see "The re-check job"). It never holds hashes or keys; the server logs those.
- `counted_seconds`, `raw_seconds` and `minutes` are 0 until the submission is `ready`.
- `decision` is the latest, or `null`. `approved_seconds` is `null` except for `adjusted`; `by` is `null` once the reviewer's account is gone.
- `review_url` is `null` once withdrawn.

## `GET /api/v1/me/submissions/{id}`

Auth: session. The same object plus `packet` (below), `null` unless the submission is `ready`.

## `DELETE /api/v1/me/submissions/{id}`

Auth: session + CSRF. Withdraws: status becomes `withdrawn`, the review link answers `410`, the stored parts (the raw rows) are deleted, and the packet, frozen rows and counts stay. `204`; withdrawing again is a no-op `204`. `409 {"error": "a decision has been recorded; it can't be withdrawn"}` once decided. Audited as `submission.withdraw`. A re-check already running when it is withdrawn doesn't write its result.

## `GET /api/v1/review/{token}`

Auth: none (the token is the credential). `Cache-Control: no-store`, `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex`.

This ordinary first review is anonymous (ADR 0023). It includes project, dates, credited time, and the evidence needed to decide, but never the submitter's Logbook username, display name, Slack ID, Hackatime ID, Hackatime link state, or Hackatime trust level. Device names are replaced with generic labels and operating systems are omitted. The server still applies eligibility rules when a reviewer records a decision; a blocked approval gets a generic message. A program ties a link to its applicant with the submitter check, which answers only yes or no. Person-level investigation belongs to the separate audited Fraud Squad API and requires its approved `fraud_review` scope.

**Changed on 8 Dec 2026 (ADR 0023):** the review link, the program's inbox and `GET /api/v1/submissions/{id}` no longer return `user` (`username`, `display_name`, `hackatime_id`) or the packet's `trust`, and device names are generic. An integration that read them binds links with the submitter check instead, and reads its applicant's Hackatime link through the applicant's own OAuth grant (`GET /api/v1/authenticated/me`, [programs.md](programs.md)).

`200`:
```json
{
  "submission": {"id": "…", "project": "terra-bot", "from": "…", "to": "…", "status": "ready",
                 "program": {"slug": "terra", "name": "Terra"}, "created_at": "…", "version": 1},
  "packet": {
    "rules_version": "v1",
    "counted_seconds": 44640,
    "raw_seconds": 61200,
    "raw_ai_seconds": 9000,
    "one_third_rule_seconds": 55200,
    "minutes": {"verified": 744, "mismatch": 0, "unbacked": 0},
    "devices": [{"name": "Device 1", "os": "", "gaps": ["2026-11-07"]}],
    "made_of": {"editing": 21000, "with_ai": 17640, "other": 6000},
    "cuts": [{"code": "idle", "rule": "Nobody was at the keyboard and no AI agent was working", "seconds": 9000,
              "ranges": [["2026-11-03T15:02:00Z", "2026-11-03T15:20:00Z"]]}],
    "flags": [{"code": "low_signal", "rule": "Credited without an OS input signal, from editor activity alone", "minutes": 12,
               "ranges": [["…", "…"]]}],
    "days": [{"day": "2026-11-03", "strip": "yyyyaaaii…", "counted_seconds": 14400, "raw_seconds": 18000,
              "commits": [{"at": "…", "hash": "1a2b3c4", "files": 3, "added": 120, "removed": 14, "url": "https://github.com/…/commit/…"}]}],
    "ai_sessions": [{"harness": "claude-code", "model": "…", "from": "…", "to": "…", "prompts": 14, "turns": 14, "counted_seconds": 3300, "agent_alone_seconds": 600}],
    "mismatches": [{"minute": "…", "device": {"label": "you", "credited": 60, "cuts": []}, "server": {"label": "idle", "credited": 0, "cuts": ["idle"]}}],
    "justification": "Tracked with Logbook (rules v1). 12.4 h counted of 17.0 h at the keyboard …",
    "raw_rows_deleted_after": "2027-11-25"
  },
  "decision": {"value": "adjusted", "approved_seconds": 40000, "reason": "…", "by": "reviewer-username", "at": "…"},
  "prior_submissions": [
    {"from": "…", "to": "…", "status": "ready", "counted_seconds": 36000,
     "decision": {"value": "adjusted", "approved_seconds": 30000}, "created_at": "…"}
  ],
  "prior_submissions_elsewhere": 1
}
```
**The submitter's history.** `prior_submissions` and `prior_submissions_elsewhere` are present once the submission is `ready` and addressed to a program (`[]` and `0` when there is none; absent otherwise):
- `prior_submissions`: the same submitter's earlier submissions (created before this one) of the same project to **this same program**, not withdrawn, newest first: dates, status, counted seconds, the latest decision's value and approved seconds (`decision` is `null` without one), and when it was submitted. Never the other submission's review link, its reviewer, its decision reason, or any submitter identity.
- `prior_submissions_elsewhere`: only how many earlier non-withdrawn submissions of the same project went to **other programs**. Their names, dates and decisions stay with those programs.
- Submissions made outside Logbook can't appear: imported Hackatime heartbeats don't say where they were submitted.

**The packet.** The review link and the program's `GET /api/v1/submissions/{id}` serve it without `trust` and with generic device labels (above); the submitter's own `GET /api/v1/me/submissions/{id}` serves it whole. The underlying packet is `submission.Packet`, built by `submission.BuildPacket` (pure, so re-running the job gives the same packet). Field by field:
- `strip`: one character per minute of the UTC day, for every day of the range: `y` counted, `a` AI ran alone, `c` cut (counted label but 0 credit), `i` idle or nothing, `u` counted but unbacked, `m` mismatch. Precedence: `m` when any of the minute's frozen rows mismatches; else, when the minute is counted (capped seconds above 0, or a row with credit), `u` if a row with credit is unbacked and `y` otherwise; else `c` for a `you` row with no credit and a cut; else `a` for an `agent` row; else `i`.
- `counted_seconds` and everything derived from it use the frozen **capped** seconds (ADR 0020). Each day also has its own `counted_seconds` and `raw_seconds`.
- `trust`, in the submitter's own response only: their Hackatime trust level, masked as Hackatime masks it publicly (`yellow` and `unknown` show as `blue`). The stored packet has `at_submission` and `hackatime_linked` (whether Hackatime was linked at submission). `now`, `checked_at` and `hackatime_linked_now` are read when the response is made. `hackatime_account_changed` is set only when Hackatime was linked at submission: `true` when the submitter is now linked to another Hackatime account, so `now` is that account's level.
- `rules_version` is the frozen rows' rules version (several are joined with `, `).
- `minutes` counts distinct submitted minutes, every label (cut and idle minutes too, since the re-check verifies cuts as well): a minute is `mismatch` when any of its rows (one per device) mismatches, else `unbacked` when any is unbacked, else `verified`.
- `devices` are the devices with frozen rows. In the ordinary review response, each device is assigned a generic label and its operating system is omitted. `gaps` are the range's days, from the device's first sealed day on, that it has no evidence record for (every day when it has sealed none).
- `justification` is built when the response is made (it contains the link) by `submission.Justification`; it isn't stored. Its form: "Tracked with Logbook (rules v1). 12.4 h counted of 17.0 h at the keyboard; the one-third AI rule would give 15.3 h. All 2,431 minutes re-computed on our server from signed device logs. Review: <link>", or, with mismatched or unbacked minutes, "1,000 of 2,236 minutes re-computed on our server from signed device logs; 2 differ from the device's result and 1,234 are not yet backed by evidence."
- `raw_rows_deleted_after` is also set when served.
- `one_third_rule_seconds` = `raw_seconds − raw_ai_seconds + raw_ai_seconds / 3`, rounded down. `raw_*` come from heartbeats for the same project and days, the same way `/api/v1/me/summary` counts time at the keyboard.
- `made_of` splits `counted_seconds` by the revealed rows of each counted minute: `editing` (a human heartbeat for the project in the minute), else `with_ai` (an AI event of the project in the minute, such as a prompt, a permission answer or the agent working while the person watches, or a turn of a session of the project open into it: its last event before the minute is under 10 minutes earlier and isn't `turn_end` or `session_end`), else `other`. Each device row reads only its own revealed rows with `seq ≤ H`, attributed to projects exactly as the engine does (`struggle.RepoMap` at `H`). A minute with rows on several devices takes the best of them; unbacked rows reveal nothing, so a minute with only unbacked rows goes to `other`.
- `cuts` and `flags` summarise the frozen rows' codes (the device's values, mismatched rows included), each with its rule in plain words (`submission.CutRules`, `submission.FlagRules`) and its minutes merged into `[start, end)` ranges. A cut's `seconds` is 60 per minute it marks. `multi_device` (ADR 0014) is added from the frozen cap inputs: submitted minutes in which two or more devices credited time, to any project.
- `commits` are this project's git commit events (by the event's own project name) with a hash of 7 to 64 lowercase hex digits, from the revealed rows, once per hash (the earliest), by time; `hash` is the first 7 characters. `url` only when the project's `repo_url` is `https://github.com/<owner>/<repo>` (optionally `.git` or a trailing slash, no query).
- `ai_sessions` are the project's AI sessions with an event in the range, from each device's revealed AI events attributed with the mapping at the device's highest backed key, sorted by start. `prompts` counts `prompt_submit` events and `turns` `turn_end` events; `model` is the latest named. A session's minutes are the minutes of its events, plus every minute from an event that doesn't end a turn to the session's next event when that is at most 10 minutes later; `counted_seconds` sums their capped seconds and `agent_alone_seconds` is 60 per one of them with an `agent` row.
- `mismatches` lists at most 200, newest first (ties by device). `server` is the replay's row for the project, or `{"label": "idle", "credited": 0, "cuts": []}` when the replay has none.
- Never in the packet: file paths, other projects, prompt hashes, session ids, device ids.

The `submission` object: `version` identifies the packet: it starts at 1 and goes up by one with each part added (a re-check of the same version gives the same packet). It contains no submitter identity or Hackatime account ID. `program` is `null` without one (a deleted program keeps its slug and name). It never carries the failure reason, an unmasked trust level, or a device ID.

| Status | When |
|---|---|
| `200` | `ready`: `submission`, `packet` and `decision` (`null` when none). `failed`: `submission` (status `failed`) with `packet` and `decision` `null`; the reason is shown only to the submitter. |
| `202` | Still `verifying` (body has `submission` only). |
| `404` | Unknown or malformed token. |
| `410` | Withdrawn. |

Every answer, errors and `429` included, carries the three headers above.

## `POST /api/v1/review/{token}/decision`

Auth: session + CSRF; the caller must be a member (owner or reviewer, ADR 0021) of the submission's program while the app is live, and not its submitter. Membership is the `oauth` package's (`GetApp`), and is checked again in the transaction that records the decision: after locking the submission (`FOR UPDATE`), the app is locked `FOR SHARE` and the membership read. Removing a member and deleting the app lock the app `FOR NO KEY UPDATE`, so a reviewer removed while their decision is being recorded is removed after it, and one removed before is refused (`403`).

```json
{"value": "adjusted", "approved_seconds": 40000, "reason": "Two days of idle editor time", "version": 1}
```
- `approved`: no other field (`approved_seconds` or a non-blank `reason` is `400`). `adjusted`: `approved_seconds` from 0 to below the frozen `counted_seconds`, and a `reason`. `rejected`: a `reason`, no `approved_seconds`. A reason is trimmed, then 1–500 characters.
- `version` is optional: the review's `submission.version` the reviewer read. When given and a part has been added since, the decision is `409` ("reload it"). The web UI sends it. Without it the decision applies to the packet as it is when recorded.
- Eligibility is rechecked server-side before approval or adjustment, including refreshing Hackatime trust when needed: approving or adjusting is refused while the submitter's linked Hackatime account is banned, while they aren't linked to the Hackatime account they submitted under, or while their Logbook account is banned (ADR 0024). The Logbook ban is read in the transaction that records the decision, with the account's row locked, so a ban can't commit in between. A failed check returns one generic eligibility message; the review response does not disclose the submitter's Hackatime link, account, trust details or ban. Rejection remains available. Person-level investigation details are reserved for the separately approved and audited Fraud Squad API.
- Adds a decision; the newest is the one shown. Every decision is kept (`submission_decisions`) and audited (`submission.decide`, by the reviewer, with the value, approved seconds, reason, counted seconds, program and the submitter's trust level).
- Raw rows are then kept for a year after the newest decision.

| Status | When |
|---|---|
| `200` | Recorded; `{"decision": {"value", "approved_seconds", "reason", "by", "at"}}`. |
| `400` | The body breaks the rules above. |
| `403` | Not a member, the submitter, a submission with no program (it takes no decisions), or a deleted program. |
| `404` | Unknown token. |
| `409` | Status isn't `ready`, the given `version` is no longer current, or current eligibility checks prevent approval or adjustment (`{"error": "current eligibility checks prevent approving or adjusting these hours; reject them or ask the submitter to contact program support"}`, whatever the reason). |
| `410` | Withdrawn. |

## The program's inbox

The submissions addressed to a program, newest first, as in `GET /api/v1/me/submissions` but without submitter identity or `error`. The packet endpoint is anonymous like the review link: it omits Hackatime trust/link state and uses generic device labels. Query: `status` (`verifying`, `ready`, `failed`, `withdrawn`), `decision` (`approved`, `adjusted`, `rejected`, or `none` for no decision yet), `limit` (1–500, default 100) and `offset` (0–1,000,000); anything else is `400`.

| Call | Auth | What |
|---|---|---|
| `GET /api/v1/me/apps/{id}/submissions` | session; a member (owner or reviewer) of the live app | `{"submissions": [...]}`. `404 {"error": "not found"}` for anyone else, as on every `/api/v1/me/apps/{id}…` call |
| `GET /api/v1/submissions` | the app's own client-credentials token with scope `submissions` (`oauth.RequireScope`) | `{"submissions": [...]}` of that app only |
| `GET /api/v1/submissions/{id}` | as above | One submission with `packet` (as served on the review link, justification included; `null` unless `ready`) and, once `ready`, the submitter's history as on the review link (`prior_submissions`, `prior_submissions_elsewhere`). `404` unless it is addressed to the token's app |

The lists carry no history. Session cookies, API keys and user-granted tokens never pass the client-credentials routes (`401`, or `403 insufficient_scope` for a user's token), and a client token never passes the session routes.

## The submitter check

Reviews are anonymous, so a program can't read who made a submission. It can ask whether a submission is a given account's, and hear only yes, no, or, for a Slack ID the submitter hasn't linked, can't tell (ADR 0023). That is how it ties a review link an applicant pasted into its form to that applicant: see [the YSWS guide](../integrations/ysws.md#bind-a-review-link-to-its-applicant).

| Call | Auth | Asks about |
|---|---|---|
| `POST /api/v1/review/{token}/submitter-check` | session + CSRF; a member (owner or reviewer) of the submission's live program | the submission of a review link |
| `POST /api/v1/submissions/{id}/submitter-check` | the program app's own client-credentials token with scope `submissions` | one submission addressed to that app |

```json
{"username": "orpheus"}
```
or
```json
{"slack_id": "U0123ABCD45"}
```
- Exactly one of `username` (a Logbook username, compared without case) or `slack_id` (a Slack member ID the account linked through Hack Club Auth, compared in upper case).
- `200 {"match": true}` or `200 {"match": false}`; nothing else about the account. Asked by `slack_id` about a submission whose account hasn't linked a Slack ID, the answer is `200 {"match": null}`: Logbook can't tell. That is no evidence against the applicant: an account links its Slack ID only when its holder signs in through Hack Club Auth, so most older accounts and agent-only accounts have none. Ask again by Logbook username (from the applicant's OAuth connection) before refusing a link. Treat only `true` as a match.
- `400` for a body without exactly one well-formed field. The review-link route: `401` signed out, `403` for anyone but the program's members (the submitter included) or a submission with no program, `404` for an unknown token, `410` once withdrawn. The client route: `401` without a token, `403 insufficient_scope` for a user's token, `404` unless the submission is addressed to the token's app.
- **Rate limit:** a burst of 120, refilled at 120 per hour, per member and per program app. Every token of an app shares the app's budget, since an app can get new tokens at will. Over it: `429` with `Retry-After`.
- **CORS:** the review-link route keeps the web origin's CORS, as the review link does; the program's route answers none, as its other client-credentials routes don't.
- **Audit:** every answered check writes `submission.submitter_check` about the submission, by the member (or with no actor for the app's token), with `program_id`, `via` (`member` or `program token`), what was asked (`username` or `slack_id`) and `match` (`null` for can't tell). A program probing many accounts shows there.

## The re-check job (River, queue `submissions`)

For each part, `submission.VerifyPart(part, device, frozen rows of the device)`:
1. Load **every** stored `evidence_days` record of the part's device that has block fields (ADR 0019), with its chain hash and signature, and the device's public key. Each record's signature must verify and each must link to the one before it (`prev_chain_hash` is its chain hash and `seq_from` its `seq_to`). Every block in the part must match one record, by day; verify its proof against `content_hash` (ADR 0019).
2. Decode the opened lines with `pkg/evidence`. Reject the part if a line doesn't decode, its `seq` is outside the block's `(seq_from, seq_to]`, a repo row is outside the repo bucket (key `0`) or another row isn't in the minute bucket of its time, or sequence numbers don't increase within a bucket. Every minute in `part.minutes` must be a frozen row of the device with the same key.
3. Group the part's minutes by key. A minute is `unbacked` unless every block whose signed time span overlaps its window `[T − 120 min, T)` and whose `seq_from` is below `H` proves completeness for that window, and the repo bucket of `H`'s block is opened. For each key and rules version, build the engine input with `pkg/replay` from the opened minute rows with `seq ≤ H` in the window and the repo rows with `seq ≤ H` of `H`'s block's repo bucket (reduced to the highest `seq` per path), and run `pkg/struggle` at the minute's recorded rules version, once per key. Compare label, project, credit and cuts with the frozen rows (`replay.Same`; flags are advisory).
4. Mark each frozen row `verified` or `mismatch`; rows of devices with no part stay `unbacked`.

An unbacked row carries why (`submission.Reason*`): no part from its device yet; stored before computation keys; not listed in its device's part; no sealed block holds `H`; the repo bucket of `H`'s block isn't opened; its window isn't proven complete; or the chain's earliest record links to an earlier one and starts above sequence 0 (it follows a day stored before ADR 0019, so rows the run read may be in no record). A device's first record may start above 0 with no previous chain hash: that is a takeover baseline (ADR 0019 point 4), and rows below it aren't required.

Then check the cap (`submission.CheckCap`), build the packet and set `ready`. A part that fails step 1 or 2 (a bad signature or chain, a proof that doesn't verify, a listed minute that isn't frozen with that key), or a rules version the server can't run, sets the submission to `failed` with the reason; it never makes minutes unbacked. The job is idempotent: re-running it gives the same packet.

How the server runs it (`submissions.Checker.Verify`, job kind `submission_verify`, up to 10 attempts, 15 minutes each):
- It works only on a `verifying` submission. Devices are those with frozen rows or a part, by id; each one's records come from the ledger (`ledger.Service.Days`, every stored day: records with block fields go to the verifier, every day counts for the packet's `gaps`).
- The packet's inputs: the frozen capped seconds and cap inputs, the revealed rows of each part, raw seconds per UTC day of the project from `user_minutes` (label `you`, and its `ai coding` category for `raw_ai_seconds`), the project's `repo_url`, and the trust level stored at submission, masked.
- Memory: it reads, decodes and verifies one part at a time, in device order, and drops each decoded part before reading the next; only its row results and revealed rows are kept for the packet. Each part is read and decoded within one of the same decode slots uploads use (`submissions.DecodeSlots`, 2 server-wide, passed to both `Options.DecodeSlots` and `CheckerOptions.DecodeSlots`), so at most 2 parts are decoded at once across uploads and re-checks. The job waits for a slot for as long as it may run instead of failing. The result is the same as checking every part at once.
- A `failed` reason is one of three plain sentences: `The evidence from "<device name>" doesn't match its signed records.` (a part failed step 1 or 2, or its rules version can't run), `The evidence sent with it was deleted before it could be checked.` (retention or a withdrawal removed a part's raw rows), or `The counted time sent with it doesn't add up when Logbook recounts it.` (the cap or the packet doesn't recompute). What exactly failed (the block, minute, hash or key) is logged at info level as `submission failed its check` with the submission id, never stored or shown. A recount failure is logged at error level instead, as `submission recount failed on the server's own frozen data`: its inputs are rows, capped seconds and cap inputs the server froze itself, so it points at the server, not the submitter. Database or ledger errors are retried by River instead.
- **Integrity reports (ADR 0024):** a part that doesn't match its device's signed records (`signed_evidence_mismatch`), and a `ready` packet with mismatched minutes (`minute_mismatch`, with their count), open one report about the submission for the maker Admin panel ("Integrity reports and bans" below). A recount failure never does. Checking the same `parts_version` again never opens a second report or reopens a closed one; a new part (a new `parts_version`) whose check finds a mismatch again reopens it. A report about an account that is banned by then (a submission still being checked when its submitter was banned) is stored closed, `ban_applied`, as the ban closed the account's other reports; the account's row is locked while the report is written, as a ban locks it before closing reports, so the two can't cross and leave one open. A report is a flag for a person to review, never a ban by itself.
- Each part added bumps the submission's `parts_version`. A run writes its result (every frozen row's `result`, `reason` and the server's row on a mismatch; the packet; the counts) only while the submission is still `verifying` at the version it read, so a run overtaken by a newer part or by a withdrawal changes nothing; the newer part's own job writes. Jobs aren't unique, so two runs of one version write the same result.

## Integrity reports and bans

The maker Admin panel's routes (ADR 0024, web UI `/apps/review`). Auth: session (plus `X-CSRF-Token` on writes) of a maker admin: an account with the `admin` role, which only the server's command line grants, or one whose linked Slack ID is in `LOGBOOK_ADMIN_PANEL_SLACK_IDS`. Anyone else gets `401` signed out and `403 {"error": "this account cannot access the Logbook admin panel"}` signed in, before anything is read or changed. Every answer is `Cache-Control: no-store`.

| Call | What |
|---|---|
| `GET /api/v1/review/integrity-reports` | `{"reports": [...]}`, the open reports, oldest first: `{"id", "submission_id", "user_id", "username", "slack_id" ("" when none), "project", "mismatch_minutes", "finding" ("minute_mismatch" or "signed_evidence_mismatch"), "created_at", "from", "to", "program" ("" when none), "submission_status", "failure", "mismatches", "review_url"}`. With it, the evidence a maker admin judges the report by: the submission's days, program and status now; `failure`, the reason a failed check gave, which names the device whose evidence didn't match its signed records (`""` unless failed); `mismatches`, the packet's newest mismatched minutes as the review link lists them (`[{"minute", "device": {"label", "credited", "cuts"}, "server": {…}}]`, empty unless the packet is ready); and `review_url`, the submission's review link, which shows the rest as program reviewers see it (`null` once withdrawn). What exactly failed (hashes, keys, blocks) stays in the server's log |
| `POST /api/v1/review/integrity-reports/{id}/dismiss` | `{"note": "…"}` (1–500 characters, required): closes an open report as `dismissed` with the note. `200 {"status": "dismissed"}`; `404` unless it is open; `403` for a report about the caller's own account, which another maker admin decides. Audited `integrity_report.dismiss` about the account |
| `GET /api/v1/review/bans` | `{"accounts": [...]}`, the banned accounts, newest first: `{"id", "username", "slack_id", "ban_reason", "banned_at"}` |
| `POST /api/v1/review/users/ban` | Bans an account (below). `200 {"account": {…as in the list}}` |
| `POST /api/v1/review/users/unban` | `{"username": "…"}` or `{"slack_id": "…"}`: lifts a ban. `200 {"status": "unbanned"}` |

**Banning.** The body names the account with exactly one of `username`, `slack_id` (a Slack member ID, any case) or `report_id` (an open integrity report: the account it is about, which needn't have a Slack ID), and gives a `reason` (1–500 characters), which the account holder sees.
- In one transaction, with the account's row locked before anything else of it: the account is marked banned with the reason; its API keys and OAuth grants are revoked, its unused authorization codes burned and its OAuth user tokens revoked; every open report about it is closed as `ban_applied` with the reason as its note. Audited `user.ban` with the username, Slack ID, reason, report id and how many reports it closed.
- From then on its session reaches only `GET`/`DELETE /api/v1/session` and `POST /auth/logout` (`403 {"error": "this Logbook account is restricted"}` elsewhere), its keys and tokens are refused, and approving or adjusting its pending submissions is refused with the generic eligibility `409`. A ban doesn't touch the program apps the account owns: they serve other people.
- `400` without exactly one well-formed account or without a reason; `404 {"error": "user not found"}` for an unknown username or Slack ID, `404` for a report that isn't open, including one dismissed while the ban ran (nothing changes); `403 {"error": "admin accounts cannot be banned here"}` for an account with the `admin` role or a configured maker admin's Slack ID, however it is named; `409 {"error": "user is already banned"}`.

**Unbanning** clears the ban (audited `user.unban`) but restores nothing a ban revoked: the account holder makes new API keys and allows their apps again. `400` without exactly one of `username` or `slack_id` (a report can't name the account here), `404` for an unknown account, `409 {"error": "user is not banned"}`.

## Retention

A periodic job (`submission_raw_retention`, every 6 hours, queue `submissions`) deletes the stored parts (the revealed raw rows) of submissions whose newest decision, or creation when there is none, is more than a year old: `data` becomes `null` and `raw_deleted_at` is set. It locks each such submission `FOR UPDATE` before deleting, as a decision does, so a decision being recorded makes it wait, and the new deadline is then checked again: that submission's parts stay. The packet, frozen rows, cap inputs and decisions stay while the account exists. Withdrawal deletes the parts at once.

## The verification bundle

`GET /api/admin/v1/submissions/{id}/bundle` (ADR 0022) exports, gzip-compressed, the JSON that `logbook verify` checks with `submission.CheckBundle` (`submission.Bundle` in Go):

```json
{
  "format": "logbook-submission-bundle-v1",
  "submission": {"id": "<uuid>", "project": "terra-bot", "from": "2026-11-01", "to": "2026-11-20", "created_at": "…"},
  "devices": [
    {"id": "<uuid>", "name": "laptop", "public_key": "<standard base64 of the 32-byte key>",
     "evidence_days": [{"day": "2026-11-03", "prev_chain_hash": "…", "content_hash": "…", "chain_hash": "…",
                        "signature": "<standard base64>", "rules_version": "v1", "event_counts": {"activity": 9120},
                        "seq_from": 48001, "seq_to": 58075, "buckets": 612,
                        "time_from": "2026-11-03T07:58:00Z", "time_to": "2026-11-03T22:41:00Z"}]}
  ],
  "parts": [{"device_id": "<uuid>", "blocks": ["…"], "minutes": ["…"]}],
  "minutes": [{"device_id": "<uuid>", "minute": "…", "project": "terra-bot", "label": "you", "credited": 60,
               "cuts": [], "flags": [], "rules_version": "v1", "computed_at": "…", "snapshot": 48213}],
  "capped": [{"minute": "…", "seconds": 60}],
  "cap_inputs": [{"device_id": "<uuid>", "minute": "…", "project": "terra-bot", "credited": 60}]
}
```
- `devices` are every device with a frozen row or a part. `evidence_days` are each device's every stored record with block fields, in the JSON of `POST /api/v1/devices/{id}/evidence-days` plus the stored chain hash and signature.
- `parts` are the parts exactly as uploaded (at most one per device); `minutes` the frozen rows; `capped` the frozen capped seconds, one per minute of the frozen rows; `cap_inputs` every `credited_minutes` row of the user at those minutes, any project, any device, whatever its credit.
- The server builds it from what it stored: the frozen rows, capped seconds and cap inputs as frozen, the stored parts, and each device's records and key read as the re-check reads them. The admin route streams it with `submissions.Checker.WriteBundle`, which copies each stored part's JSON out of its gzip one part at a time without decoding it (so no decode slot and at most one stored part in memory); `Checker.Bundle` builds the same value in memory, for tests. Neither checks a caller; the admin route must. `Checker.CheckBundle` says before the response starts whether the parts were deleted (withdrawal or retention): `submissions.ErrEvidenceDeleted`, which the route answers `410`. The end-to-end test (`internal/e2e`) downloads it from the admin route, runs `logbook verify`'s check on the file and gets the packet's counts.
- `CheckBundle` verifies each part as the job does, marks rows of devices with no part `unbacked`, and checks the cap (`submission.CheckCap`, which the re-check runs too, so the server and `logbook verify` refuse the same bundles): the frozen rows are unique per device and minute and among the cap inputs with the same credit; every cap input lies at a minute of a frozen row and credits 0 to 60 s; every cap input of the submitted project is a frozen row (so the project's credit in a minute comes only from frozen rows, each `verified`, `mismatch` or `unbacked` on its own, and the minute's capped seconds never exceed what they credit); and `capped` is exactly the cap recomputed from the inputs (`submission.Cap`, the `credited_project_minutes` rule: a project's credit summed over devices, and when the minute's total over every project and device is above 60, `credit × 60 / total` rounded down), so every capped minute has a frozen row. It reports the packet's `minutes` counts and `counted_seconds`.

## Storage

Migration `00016_account_integrity_bans.sql` adds the ban (`banned_at`, `ban_reason`, `banned_by`) to `users`, and `integrity_reports`: one per submission (finding, mismatch minutes, the `parts_version` it was found at, status `open`, `dismissed` or `ban_applied`, and who closed it, when and with what note).

Migration `00008_submissions.sql`:
- `submissions`: id, user, project, range (`from_day`, `to_day`), program (`program_app_id`, set to `null` only if the app's row is ever removed), status, `error`, token SHA-256 (unique, the lookup) and AES-256-GCM token (the server key, the submission id as associated data), unmasked trust level at submission (`null` without a link), packet (`jsonb`, no link in it), minute counts, `counted_seconds`, `raw_seconds`, `parts_version`, and the created, verified, latest decision and withdrawn times. Indexed by (user, created) and (program, created).
- `submission_minutes`: the frozen device rows (device, minute, label, credit, cuts, flags, rules version, key; the project is the submission's), with `result` (`verified`, `mismatch`, `unbacked`, `null` while verifying), `reason` for unbacked rows and the server's label, credit and cuts on a mismatch.
- `submission_capped`: the frozen capped seconds per minute for the project, one per minute of the frozen rows (0 included), as `credited_project_minutes` gives them.
- `submission_cap_inputs`: every `credited_minutes` row of the user (any project, any device, whatever its credit) at the submitted minutes, frozen, so the cap can be recomputed offline.
- `submission_parts`: device (one part per device), the part's JSON gzip-compressed (`bytea`, `null` once the raw rows are deleted), its compressed size, uploaded time, raw rows deleted time.
- `submission_decisions`: every decision (value, approved seconds, reason, reviewer, time), newest wins.

The freeze is one repeatable-read transaction: the rows, cap inputs and capped seconds come from one snapshot, together with the range check, the stored part, the audit entry and the queued job.
