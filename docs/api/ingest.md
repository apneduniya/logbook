# Ingest API

WakaTime-compatible heartbeat ingest (ADR 0005) and the status-bar total. Package `internal/server/ingest`.

Every route exists under two prefixes:

- `/api/v1`: WakaTime's layout. Set `api_url = https://<host>/api/v1` in `~/.wakatime.cfg`.
- `/api/hackatime/v1`: Hackatime's layout, so a user can change only the host in an existing Hackatime `api_url`.

The two behave the same except for the success status of the single-heartbeat endpoint.

## Authentication

All routes require a Logbook API key (`RequireAPIKey`), sent the way wakatime-cli sends it: `Authorization: Basic base64(<key>)`, or `Authorization: Bearer <key>`. A missing or invalid key returns `401 {"error": "unauthorized"}`.

## Rate limit

Limits are per user and per server process, with separate buckets:

- Heartbeat routes: a burst of 120 requests, refilled at 2 per second.
- Status bar: a burst of 30 requests, refilled at 1 every 2 seconds.

Over the limit: `429 {"error": "Too many requests, try again later"}` with `Retry-After: 60`. wakatime-cli puts heartbeats back in its offline queue and retries later. Per-IP limits, if any, belong to the router middleware, not this module.

## Request headers

wakatime-cli sends these, and the server uses them:

| Header | Use |
|---|---|
| `User-Agent` | Used as the heartbeat's `user_agent` when the body has neither `user_agent` nor `plugin`. |
| `X-Machine-Name` | Query-escaped hostname. Overrides the body's `machine`. |
| `X-Logbook-Source: agent` | Set by the Logbook agent; marks heartbeats as `source = agent` instead of `editor`. |

The heartbeat's `user_agent` is the body's `user_agent`, else the body's `plugin`, else the `User-Agent` header (cut to 256 bytes). It is parsed (format `wakatime/<v> (<os>-<kernel>-<arch>) <runtime> <editor>/<v> <editor>-wakatime/<v>`). The editor and operating system it names override the body's `editor` and `operating_system`, and the plugin token fills an empty `plugin`. This matches Hackatime, and the same rule applies to imported heartbeats.

## Heartbeat object

WakaTime's format plus Hackatime's AI fields (`pkg/wire.Heartbeat`). Unknown fields are ignored.

| Field | Type | Notes |
|---|---|---|
| `entity` | string | Required, at most 1024 bytes |
| `time` | number | Required. Unix seconds with fraction; not before 2013 and at most 1 hour in the future |
| `type` | string | Default `file` |
| `category` | string | Default `coding` |
| `project`, `branch`, `language`, `editor`, `plugin`, `machine`, `operating_system`, `user_agent` | string | At most 256 bytes each |
| `is_write` | bool | |
| `lines`, `lineno`, `cursorpos`, `line_additions`, `line_deletions`, `project_root_count` | int | 0 to 2147483647 |
| `dependencies` | string[] | At most 100, each at most 256 bytes |
| `ai_model`, `ai_session` | string | At most 256 bytes |
| `ai_input_tokens`, `ai_output_tokens` | int | Not negative |
| `ai_prompt_length` | int | 0 to 2147483647 |
| `ai_line_changes`, `human_line_changes` | int | Net line delta, negative when lines were removed: -2147483648 to 2147483647 |

The server removes NUL bytes from every string, strips control characters from `project`, and trims it. It stores `operating_system` as sent; totals use its lowercase name (see the status bar below). The placeholders `<<LAST_PROJECT>>`, `<<LAST_LANGUAGE>>` and `<<LAST_BRANCH>>` are stored as empty strings, so that time counts under `Unknown` (project) and no project is created for them. Heartbeats are deduplicated per user on all their fields: resending one is accepted and reported with the same `id`, but stored once.

Request bodies are limited to 1 MiB.

## POST `/api/v1/users/current/heartbeats`

Also `POST /api/hackatime/v1/users/current/heartbeats`. Stores one heartbeat.

**Request:** one heartbeat object, or an array containing exactly one.

**Response:** `201 Created` under `/api/v1` (WakaTime) or `202 Accepted` under `/api/hackatime/v1` (Hackatime):

```json
{
  "data": {
    "id": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
    "entity": "/home/me/app/main.go",
    "type": "file",
    "category": "coding",
    "time": 1763546400.123456,
    "project": "app",
    "branch": "main",
    "language": "Go",
    "editor": "vscode",
    "machine": "my-laptop",
    "operating_system": "linux",
    "user_agent": "wakatime/v1.102.1 (linux-6.8.0-x86_64) go1.23.4 vscode/1.95.3 vscode-wakatime/24.9.1",
    "is_write": true
  }
}
```

`id` is the hex SHA-256 fields hash of the stored heartbeat.

**Errors:**

| Status | When |
|---|---|
| 400 | Body isn't JSON, isn't an object or array, is an empty array, has more than one heartbeat, or the heartbeat is invalid (message says which field) |
| 401 | No valid API key |
| 413 | Body over 1 MiB |
| 429 | Rate limited |

## POST `/api/v1/users/current/heartbeats.bulk`

Also `POST /api/hackatime/v1/users/current/heartbeats.bulk`. This is the endpoint wakatime-cli uses.

**Request:** an array of 1 to 100 heartbeat objects (a single object is accepted as an array of one).

**Response:** `201 Created`, with one `[body, status]` pair per heartbeat, in request order:

```json
{
  "responses": [
    [{"data": {"id": "3f39...", "entity": "/tmp/main.go", "...": "..."}}, 201],
    [{"error": "invalid heartbeat: entity is required"}, 400]
  ]
}
```

- `201`: stored (or already stored). `data` is the same object the single endpoint returns.
- `400`: this heartbeat is invalid. wakatime-cli drops it instead of retrying. The other heartbeats are still stored.

**Errors (whole request):**

| Status | When |
|---|---|
| 400 | Body isn't JSON, isn't an array or object, is empty, or has more than 100 heartbeats (`"Too many heartbeats in a single request (max 100)"`) |
| 401 | No valid API key |
| 413 | Body over 1 MiB |
| 429 | Rate limited |
| 500 | Database failure; nothing from the batch was stored. wakatime-cli re-queues the batch |

## GET `/api/v1/users/current/statusbar/today`

Also `GET /api/hackatime/v1/users/current/statusbar/today`. Today's coding time in the user's timezone (`users.timezone`; UTC if unknown), from the per-minute rollups. Used by `wakatime-cli --today` and editor status bars.

**Response:** `200 OK`, WakaTime's shape:

```json
{
  "cached_at": "2026-11-19T12:00:00Z",
  "data": {
    "categories": [
      {"decimal": "1.02", "digital": "1:01:00", "hours": 1, "minutes": 1, "name": "Coding",
       "percent": 100, "seconds": 0, "text": "1 hr 1 min", "total_seconds": 3660}
    ],
    "dependencies": [],
    "editors": [{"name": "vscode", "...": "..."}],
    "grand_total": {"decimal": "1.02", "digital": "1:01", "hours": 1, "minutes": 1,
                    "text": "1 hr 1 min", "total_seconds": 3660},
    "languages": [{"name": "Go", "...": "..."}],
    "machines": [],
    "operating_systems": [{"name": "linux", "...": "..."}],
    "projects": [
      {"decimal": "1.00", "digital": "1:00:00", "hours": 1, "minutes": 0, "name": "logbook",
       "percent": 98.36, "seconds": 0, "text": "1 hr", "total_seconds": 3600},
      {"name": "Unknown", "percent": 1.64, "total_seconds": 60, "...": "..."}
    ],
    "range": {"date": "2026-11-19", "start": "2026-11-18T18:30:00Z", "end": "2026-11-19T18:29:59Z",
              "text": "Thu Nov 19th 2026", "timezone": "Asia/Kolkata"}
  },
  "has_team_features": false
}
```

- Every list is an array, never `null`. Lists are sorted by time, longest first.
- `machines` and `dependencies` are always empty: rollups don't keep them.
- `operating_systems` groups the time by each heartbeat's operating system, in lowercase as its user agent or body named it (`linux`, `macos`, `windows`, ...). A body's name is mapped the way a user agent's is, so `Windows` counts as `windows` and `Darwin` as `macos`. Heartbeats with none count under `Unknown`.
- Heartbeats without a project are counted under `Unknown`; an empty language is `Other`, an empty editor `Unknown`.
- `text` follows WakaTime: `2 hrs 17 mins`, `1 hr`, `49 mins`, `7 secs`; `0 secs` when there's no activity.

**Errors:** `401` without a valid API key, or if the key's user no longer exists. `429` when rate limited.

## How time is counted

See `internal/server/ingest/rollup/doc.go`. In short:

- Each heartbeat is credited the gap since the user's previous heartbeat (across all machines), at most 2 minutes, placed just before it. A longer break still credits 2 minutes, as in Hackatime.
- Time is stored per minute and per project, language, editor, operating system and category, never more than 60 seconds per minute. Heartbeats without a project or operating system count under `Unknown`.
- Each minute also records whether it is imported: whether only heartbeats from the Hackatime import reach into it. A heartbeat reaches back over the span it is credited; heartbeats at the same instant share it. Project responses report imported time, less the minutes the agent counted, as `hackatime_seconds` ([stats.md](stats.md#projects)).
- A heartbeat can reach Logbook both directly and through the import: the agent mirrors heartbeats to Hackatime, and an import can run before the agent's upload arrives. It is stored once and counts as received, whichever copy came first: when the direct copy arrives after the imported one, the stored heartbeat takes its source (`editor` or `agent`) and the minutes it reaches into are no longer imported.
