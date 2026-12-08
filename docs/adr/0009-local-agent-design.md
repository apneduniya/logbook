# 0009: Local agent design

- Status: accepted
- Date: 2026-11-20
- Amended: 2026-12-08, accepted by the owner: the website can start a submission through the agent ("Browser submissions" below)

## Context

The agent (`cmd/logbook`) runs on teenagers' laptops, often 10-year-old Windows machines. It has to:
- pass editor heartbeats on to Logbook and mirror them to Hackatime (ADR 0005);
- sense activity (ADR 0007);
- record AI harness events and git activity;
- keep evidence locally (ADR 0006).

It must install without admin rights, never slow down editors or AI tools, and cross-compile from Linux.

## Decision

**Binary.** A single static Go binary (`CGO_ENABLED=0`) per OS and architecture. OS APIs are called without cgo:
- Windows: `golang.org/x/sys/windows` with lazy DLLs;
- macOS: `github.com/ebitengine/purego` for CoreGraphics and AppKit;
- Linux: D-Bus via `github.com/godbus/dbus/v5`, and X11 via a pure-Go client.

**Files.**
- Data lives in `os.UserConfigDir()/logbook/`:
  - `config.json`, mode 0600;
  - `logbook.db`, a SQLite database using `modernc.org/sqlite` with WAL mode;
  - `agent.log`, rotated.
- The local database holds:
  - the upload and mirror queues;
  - activity samples, AI events and git events (raw, never uploaded in step 2);
  - settings.

**Process.**
- `logbook run` is the long-running daemon. It's started at login by an autostart entry the installer writes:
  - Windows: an `HKCU\...\Run` registry value;
  - macOS: a LaunchAgent plist;
  - Linux: a systemd `--user` unit, falling back to XDG autostart.
- No tray icon in V1: on macOS and Linux it would need cgo. The daemon serves a local status page instead.

**Local HTTP server** on `127.0.0.1:47231` (configurable).
- WakaTime-compatible endpoints: `/api/v1/users/current/heartbeats(.bulk)` and `/statusbar/today`.
  - The installer points `api_url` in `~/.wakatime.cfg` here and sets `api_key` to the user's Logbook key.
  - The user's original Hackatime key and URL are saved in the agent config, for mirroring.
  - The original `.wakatime.cfg` is backed up and restored on uninstall.
- `POST /local/v1/events` takes AI, activity and git events from hook commands. It requires the random local token from `config.json` in the `X-Logbook-Token` header.
- `GET /` serves the status page.
- Every request's `Host` header must be `127.0.0.1:<port>` or `localhost:<port>`, which blocks DNS rebinding. Browser requests need the token, which blocks CSRF from web pages. Since the amendment, the Logbook website may also call two submission routes, each with a grant from the server (below).

**Uploads.**
- Heartbeats are queued in SQLite and uploaded to the Logbook server in batches of up to 100 every ~10 s.
- A separate queue mirrors heartbeats to Hackatime, unless the user turns mirroring off.
- Both queues back off exponentially with jitter and survive restarts.
- A 4xx response other than 429 drops the item and logs it; 5xx responses and network errors retry.

**Hook commands.** `logbook hook <harness> <event>` is what AI harnesses run on their hooks. It:
- reads the harness's JSON from stdin;
- extracts **metadata only**: event type, time, session id, cwd → project, tool name, model, and prompt *length* (never prompt text, file contents or tool output);
- posts it to the local server with a 300 ms timeout;
- always exits 0 quickly, so the harness is never blocked or broken. If the daemon is down, the event is appended to a spool file that the daemon picks up later.

**Sensors** run inside the daemon:
- idle seconds and the focused app, every 5 s (ADR 0007);
- git: for active projects, new commits (hash, time, files changed, insertions and deletions, author is the user) and the working tree's diff size, every 60 s, by running the system `git` with a timeout.

**Installing.**
- `logbook install` does everything idempotently: writes config, rewrites `.wakatime.cfg`, installs hooks into the detected harnesses, sets up autostart and starts the daemon.
- `logbook uninstall` reverses all of it.
- `logbook login --key <api-key>` (device pairing comes later with the web UI).
- `logbook status` and `logbook doctor` help with troubleshooting.

**Shared types.** The types the daemon and hook commands exchange (`wire.AIEvent`, `wire.ActivitySample`, `wire.GitEvent`) live in `pkg/wire`. Step 4 uploads them inside evidence bundles.

## Amendment, 2026-12-08: Browser submissions

The owner accepted this on 2026-12-08. Details are in `docs/agent/submit.md` ("From the website"), `docs/agent/core.md` ("Loopback API") and `docs/api/submission-grants.md`.

**What changes.** The website can start a submission through the user's running agent, so nobody needs a terminal to submit. The project page talks to the loopback agent directly. The agent still builds the evidence, holds the API key and does the upload. This reverses two rules: the loopback server refused every other origin, and the user confirmed an upload in the agent's terminal (`logbook submit`, ADR 0020).

**Who may ask.**
- Only the Logbook website paired with the agent's server (its API host without the `api.` label), with CORS, on three routes: the status, of which it reads only the version and capabilities, and the preview and confirm routes. Every other route still refuses every other origin, and the loopback and `Host` checks stay.
- `Origin` isn't authentication: any program on the computer can send it. So each preview or confirm carries a **grant**. The page gets it from the server with the user's session and CSRF token. It is 256 random bits, stored as a hash, for one user, one step and one exact request (project, range and program), and it can be redeemed once within 5 minutes. The agent redeems it with its own API key before it does anything, and the server refuses a grant of another account. So no program on the computer can make the agent preview or upload without the user's web session, and an agent signed in to another account than the browser does nothing.

**Consent.** The user's consent is the confirm click on the page that shows what will be revealed, in place of the terminal's `[y/N]`. The page shows the same summary `logbook submit` prints: other projects' rows by name, repo folders, unbacked minutes. A confirm names its preview, and the agent uploads only a body that is byte for byte the one previewed, once. A preview is built in memory and never written to disk.

**What stays.** `logbook submit` is unchanged, and the page always shows its command as well. It is the only way for released v0.2.0 agents, for Safari (which can't reach loopback from an https page), for an agent on another port, and for a server whose website origin can't be derived.

**Accepted risk.** A script running on the Logbook website itself (an XSS bug, or a compromised dependency or deploy) holds the user's session, so it could get grants and preview and confirm without the user's click. Before, a compromised site could only show a wrong command that the user had to run and confirm. The limits: current Chrome, Edge and Firefox let the site reach the agent only once the user has allowed it local network access, the upload is the agent's own evidence for the user's own account, reviewers see only the review packet (no file paths, other projects or prompt hashes), and the user can withdraw a submission until it is decided.

## Consequences

- No cgo means simple cross-compiling, and no compiler is needed on users' machines.
- On Wayland, the focused app is often unavailable; the agent records it as `unknown` and relies on idle time plus heartbeats.
- If someone kills the daemon, editor heartbeats wait in wakatime-cli's offline queue and hook events in the spool file, so nothing is lost.
- CI must build all OS targets and run the OS-specific tests on Windows and macOS runners.
