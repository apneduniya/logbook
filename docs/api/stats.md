# Stats, projects, profiles and live API

The JSON API the web UI uses for the dashboard, project pages, profiles and
live updates. Packages: `internal/server/stats`, `internal/server/projects`,
`internal/server/profiles` and `internal/server/live`.

## Conventions

- **Auth:**
  - **session** means a signed-in browser session cookie.
  - Requests that change state (PATCH) also need the `X-CSRF-Token` header.
  - Without a session the response is `401 {"error": "not signed in"}`.
  - **public** means no auth is needed.
- **Errors** are `{"error": "message"}`. Any 5xx is `{"error": "internal error"}`.
- **Times** are RFC 3339 in UTC. **Dates** are `YYYY-MM-DD` local dates in the user's time zone (`timezone` on their profile).
- **Kinds of time** (ADR 0014):
  - **Raw time** comes from editor heartbeats (the Hackatime-equivalent rollup): time on minutes labelled `you`. Every plain `seconds`, `total_seconds`, `all_time_seconds` and `last_7_days_seconds` field is raw time, exactly as before. Raw agent and idle time appear only under `labels`.
  - **Credited time** comes from the Logbook agent's struggle engine (`credited_*` fields). For each minute it is the sum over the user's devices and projects, capped at 60 s; when the cap applies, each project gets its share, rounded down.
  - **Agent time** (`ai_seconds` and `ai_editors`) also comes from the agent: 60 s for every minute that any of the user's devices labelled `agent`. A minute counts once, however many devices report it, and also when another device credited `you` time in it. It is never credited.
  - Every `credited_*` field is `null` when the user has never registered a device ("no evidence"), and a number (possibly `0`) once they have, even if all their devices are revoked. Agent time is `0` or `[]` without a device.
- **CORS:** browsers on the web origin (`LOGBOOK_WEB_URL`) may call these endpoints with credentials (ADR 0011; see [auth.md](auth.md#cors)).
- Every `/me` endpoint reads and writes only the signed-in user's data.

---

## Stats

### `GET /api/v1/me/summary`

Auth: session.

| Query | Required | Meaning |
|---|---|---|
| `start` | no | First local date (inclusive). Default: `end` minus 6 days |
| `end` | no | Last local date (inclusive). Default: today in the user's time zone |
| `project` | no | Only count this project (exact name, ≤ 256 bytes). Absent means all projects |

The range can be at most 366 days.

`200`:

```json
{
  "start": "2026-11-14",
  "end": "2026-11-20",
  "timezone": "Asia/Kolkata",
  "total_seconds": 12345,
  "labels": { "you": 12345, "agent": 3600, "idle": 600 },
  "credited_seconds": 9876,
  "credited_labels": { "you": 11400, "agent": 4200, "idle": 300 },
  "multi_device_minutes": 0,
  "projects":   [{ "name": "logbook", "seconds": 10000, "credited_seconds": 8000, "ai_seconds": 1200 }],
  "languages":  [{ "name": "Go", "seconds": 9000 }],
  "editors":    [{ "name": "vscode", "seconds": 12345 }],
  "ai_editors": [{ "name": "claude-code", "seconds": 1200 }],
  "operating_systems": [{ "name": "linux", "seconds": 12345 }],
  "categories": [{ "name": "coding", "seconds": 12000 }],
  "coding_rhythm": [{ "weekday": 0, "hour": 0, "seconds": 0 },
                    { "weekday": 0, "hour": 1, "seconds": 600 }],
  "days": [{ "date": "2026-11-14", "seconds": 0, "credited_seconds": 0, "ai_seconds": 0 },
           { "date": "2026-11-15", "seconds": 1800, "credited_seconds": 1500, "ai_seconds": 300 }]
}
```

- `total_seconds`, `labels`, `languages`, `editors`, `operating_systems`, `categories`, `coding_rhythm` and every plain `seconds` are raw time (see Conventions).
  - `editors` is raw time per editor. Agent time never appears in it, even for an AI tool with an editor's name (`cursor`).
  - `operating_systems` is raw time per operating system, as each heartbeat's user agent or body named it, in lowercase (`linux`, `macos`, `windows`, ...). A body's name is mapped the way a user agent's is, so `Windows` counts as `windows` and `Darwin` as `macos`. Heartbeats with none count under `Unknown`.
  - `coding_rhythm` is raw time per weekday and hour in the user's time zone. It always has all 168 entries, zeros included, in order from Monday 00:00. `weekday` is 0 for Monday through 6 for Sunday; `hour` is 0 through 23.
- `credited_seconds` is the agent's credited time in the range (see Conventions).
- `credited_labels` counts the minutes the agent reported, 60 s each, by label. A minute is counted once, under its strongest label across devices and projects (`you`, then `agent`, then `idle`).
- `multi_device_minutes` counts minutes in which two or more devices credited `you` time (the `multi_device` flag). They are capped, not added.
- Agent time (see Conventions):
  - `projects[].ai_seconds` counts the minutes labelled `agent` for that project, and `days[].ai_seconds` those on that local date.
  - `ai_editors` is agent time per AI tool (`claude-code`, `codex`, `gemini-cli`, `opencode`, `cursor` or `copilot`). Each minute counts once, under the tool of the minute's most recently uploaded agent row. Minutes from agents that don't report a tool are left out.
- `projects` includes projects that have only credited or agent time (`seconds: 0`). Each project has `credited_seconds`.
- With `project`, credited and agent time count only that project. The 60-second cap on credited time is still worked out over every project of the minute.
- `projects` is sorted by tracked time, largest first: the larger of `seconds` and `credited_seconds`, plus `ai_seconds`; then by name. The other lists are sorted by `seconds`, largest first, then by name. Lists are `[]` when empty.
- `days` has one entry for every date in the range, with zeros filled in.
- A day is a local calendar day, so a DST change day has 23 or 25 hours.

Errors:
- `400` when `start` or `end` isn't a valid date, `start` is after `end`, the range is longer than 366 days, or `project` is invalid.
- `401` without a session.

### `GET /api/v1/me/today`

Auth: session. Returns today's summary in the user's time zone, plus their streak.

`200`: the same fields as the summary (with `start` and `end` both today), plus:

```json
{ "streak": { "current": 4, "longest": 21 } }
```

- A day counts towards a streak when it has at least 15 minutes of raw time.
- `current` counts back from today. If today hasn't reached 15 minutes yet, it counts back from yesterday, so the streak isn't broken before the day ends.
- `longest` covers all of the user's history. The server caches each user's qualifying days and re-reads only the days whose minutes changed, so polling this endpoint is cheap.

Errors: `401`.

---

## Projects

A project appears once it has tracked time or saved settings.

`Project` object:

```json
{
  "name": "logbook",
  "total_seconds": 36000,
  "hackatime_seconds": 12000,
  "logbook_seconds": 24000,
  "credited_seconds": 30000,
  "ai_seconds": 1200,
  "last_activity": "2026-11-20T10:31:00Z",
  "languages": [{ "name": "Go", "seconds": 30000 }],
  "repo_url": "https://github.com/apneduniya/logbook",
  "hidden": false,
  "archived": false
}
```

- `total_seconds` is all-time raw time (see Conventions).
- `hackatime_seconds` and `logbook_seconds` split `total_seconds` minute by minute, and always add up to it:
  - `hackatime_seconds` is the time in minutes Logbook didn't track itself: minutes that only heartbeats from the Hackatime import reach into, and that none of the user's devices credited time in or labelled `agent`, for any project. Each heartbeat reaches back to the latest earlier heartbeat, at most 2 minutes: the span the duration rule credits (see [ingest.md](ingest.md#how-time-is-counted)).
  - `logbook_seconds` is the rest: minutes that a heartbeat Logbook received itself, from an editor plugin or the agent, reaches into, and minutes the agent counted.
  - A minute Logbook received a heartbeat for counts as Logbook's even when Hackatime's copy of that heartbeat was imported too, before or after Logbook received it.
  - The agent counts minutes from what it sees on its own device, not from the heartbeats Logbook stores, so it can count a minute that only another computer's heartbeats reach, through the import. That minute is Logbook's too.
  - So `hackatime_seconds` holds no minute already in the user's credited or agent time: adding it to them counts every minute once. A minute the agent cut to 0 s, or labelled `idle`, isn't counted, so its imported time stays in `hackatime_seconds`.
- `credited_seconds` is all-time human time credited by the agent, capped at 60 s per minute (`null` without a device).
- `ai_seconds` is 60 s for every minute that any of the user's devices labelled `agent` for this project. A minute counts once, however many devices report it, and also when another device credited `you` time in it. It is `0` without a device.
- A project with agent time and no raw time is listed too, with `total_seconds: 0` and its `ai_seconds` set.
- `last_activity` is the end of the last tracked minute of any label, from heartbeats or the agent. It is `null` when the project has settings but no tracked time.
- `hidden` projects are left out of the public profile entirely, including its totals and languages.

### `GET /api/v1/me/projects`

Auth: session. `200`: `{"projects": [Project, ...]}`, most recently active first. Projects with no activity come last, sorted by name.

Errors: `401`.

### `GET /api/v1/me/projects/{name}`

Auth: session. URL-encode `{name}`, for example `a%2Fb` for `a/b`. `200`: `Project`.

Errors:
- `400` when the name is empty or longer than 256 bytes.
- `401` without a session.
- `404` when the user has no such project. This includes another user's project.

### `PATCH /api/v1/me/projects/{name}`

Auth: session + CSRF. Body: any subset of the fields below. Absent or `null` fields are left unchanged.

```json
{ "repo_url": "https://github.com/owner/repo", "hidden": true, "archived": false }
```

- `repo_url` must be exactly `https://github.com/<owner>/<repo>`, with no trailing slash, path, query or fragment. `""` clears it.

`200`: the updated `Project`. Each change is written to the audit log (`project.update`, with the old and new values).

Errors:
- `400` for an invalid `repo_url`, an empty patch, or invalid JSON.
- `401` without a session.
- `404` when the user has no such project.
- `413` when the body is larger than 1 MiB.

---

## Profiles

### `GET /api/v1/users/{username}/profile`

Auth: public. `{username}` is case-insensitive.

`200`:

```json
{
  "username": "alice",
  "display_name": "Alice",
  "avatar_url": "https://...",
  "member_since": "2026-11-01T08:00:00Z",
  "totals": { "all_time_seconds": 360000, "last_7_days_seconds": 36000,
              "credited_all_time_seconds": 300000, "credited_last_7_days_seconds": 30000 },
  "projects": [
    { "name": "logbook", "repo_url": "https://github.com/apneduniya/logbook",
      "total_seconds": 300000, "last_7_days_seconds": 30000,
      "credited_seconds": 250000, "credited_last_7_days_seconds": 25000 }
  ],
  "languages": [{ "name": "Go", "seconds": 250000 }]
}
```

- `projects` lists the top 10 non-hidden projects by all-time raw time, then credited time.
- The `credited_*` fields are `null` when the user has never registered a device. Hidden projects contribute nothing to them either.
- `last_7_days` is the last 168 hours, not 7 calendar days.
- Email, HCA id and time zone are never included.

- Time totals can lag by up to 30 seconds (they are cached per user). Privacy changes apply at once: a private profile returns `404` on the next request, and a project hidden through `PATCH /api/v1/me/projects/{name}` disappears at once.

Errors:
- `404 {"error": "not found"}`. The response is identical whether the user doesn't exist, the username is malformed, or the profile is private.
- `429 {"error": "too many requests"}` with `Retry-After` when the client (IP address) is over the rate limit.

### `GET /api/v1/me/profile`

Auth: session.

`200`:

```json
{
  "username": "alice",
  "display_name": "Alice",
  "avatar_url": "https://...",
  "timezone": "Asia/Kolkata",
  "profile_public": true,
  "member_since": "2026-11-01T08:00:00Z"
}
```

Errors: `401`.

### `PATCH /api/v1/me/profile`

Auth: session + CSRF. Body: any subset of the fields below. Absent fields are left unchanged.

```json
{ "display_name": "Alice", "timezone": "Asia/Kolkata", "profile_public": false }
```

- `display_name` is trimmed and can be at most 64 characters. Control characters and bidirectional-override characters are rejected. `""` is allowed.
- `timezone` must be an IANA zone name, such as `Asia/Kolkata` or `UTC`. `Local` is rejected.

`200`: the updated profile, in the same shape as `GET /api/v1/me/profile`. Each change is audited (`profile.update`).

Setting `profile_public` to `false` takes effect at once: the public profile returns `404`, and any open public live streams for the user are closed.

Errors:
- `400` for an invalid field, an empty patch, or invalid JSON.
- `401` without a session.
- `413` when the body is too large.

---

## Live updates (Server-Sent Events)

Use `EventSource`. Streams carry notifications only. When one arrives, refetch the data you show (summary, today, profile).

- A `retry` hint (5 s) is sent first, then `event: ready` with `data: {}`.
- A `: keepalive` comment is sent every 25 s.
- The server ends a stream after 30 minutes. `EventSource` reconnects on its own, and authentication is checked again on reconnect.
- If the client is slow, several changes are merged into one event, so updates are never queued up or lost.

### `GET /api/v1/me/live`

Auth: session.

```
event: minutes
data: {"from":"2026-11-20T10:00:00Z","to":"2026-11-20T10:05:00Z"}
```

`from` and `to` cover every minute that changed since the last event (`to` is exclusive).

Errors:
- `401` without a session.
- `429` when the user already has 5 streams open.
- `503` when the server is at its stream limit or shutting down.

### `GET /api/v1/users/{username}/live`

Auth: public. Only for public profiles.

```
event: minutes
data: {}
```

- The event carries no time range or project.
- It is sent only when what the public profile shows has changed, including credited time. Time in hidden projects, and agent or idle time, never triggers it.
- The server checks for changes at most once a minute per stream, so viewers refetch the profile at most once a minute.
- The stream is closed when the profile is made private.

Errors:
- `404` (same as the profile endpoint).
- `429` when 100 viewers are already watching this profile, when this client (IP address) already has 20 public streams open, or when the client is over the per-IP request rate limit (with `Retry-After`).
- `503` when the server is at its public stream limit or shutting down. Public streams have their own limit, so they never stop signed-in users from opening `/api/v1/me/live`.
