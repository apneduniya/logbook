# Threat model: Logbook (20 Nov 2026)

## 1. What we're building

```
 device (untrusted by the server)            │  server (trusted)                │  third parties
                                             │                                  │
 editor plugins ─► wakatime-cli ─► agent ────┼─► API (TLS) ─► Postgres          │
 AI harness hooks ─────────────►   (Go)      │       │                          │
 OS idle/focus, git ───────────►   SQLite    │       ├─► River jobs ────────────┼─► Hackatime (import, OAuth)
                                   + keys    │       ├─► web UI (embedded)      │   HCA (sign-in)
                         └─ mirror ──────────┼───────┼──────────────────────────┼─► Hackatime (heartbeats)
                                             │       └─► program API ◄──────────┼── program backends, reviewers,
                                             │                                  │   Fraud Squad
```

There are four trust boundaries:
- **B1** device ↔ server;
- **B2** browser ↔ server;
- **B3** server ↔ third parties (HCA, Hackatime, GitHub);
- **B4** program clients ↔ program API.

## 2. What can go wrong (STRIDE)

| Boundary | Spoofing | Tampering | Repudiation | Info disclosure | DoS | Elevation |
|---|---|---|---|---|---|---|
| B1 device→server | Stolen API key used to log time for someone else | Modified agent invents minutes; evidence edited after the fact | User denies having sent hours | Raw activity, prompts or code leaving the device | Heartbeat floods | n/a |
| B2 browser | Session theft, OAuth CSRF | CSRF on mutations | Reviewer denies a decision | Private profiles or projects leaking; IDOR on submissions | Expensive dashboard queries | User reaches reviewer or admin actions |
| B3 third parties | Forged OAuth callbacks | Hackatime returns unexpected data during import | n/a | OAuth tokens leaking from the DB | Hackatime rate limits stalling imports | Over-broad scopes |
| B4 programs | Rogue OAuth client | n/a | n/a | A program reading users who never authorised it | Scraping the stats endpoints | A `read` token used for admin data |

## 3. Mitigations

| Threat | Mitigation | Status |
|---|---|---|
| Stolen API key | Per-device keys, stored only as hashes on the server, revocable from the dashboard; the device signs evidence with its own ed25519 key | planned (step 1–2) |
| Invented minutes | Server re-runs the struggle engine on submitted evidence; plausibility checks (overlapping devices, > 24 h/day, implausibly regular patterns); review flags; Hackatime trust level gate | planned (step 4–5) |
| Evidence edited afterwards | Daily signed hash chain uploaded before submission (ADR 0006) | planned (step 4) |
| Repudiation | Append-only audit log for submissions, reviewer decisions, project reassignments, key changes | planned (step 1, 5) |
| Raw data leaving device | Only labelled minutes and hashes are uploaded by default; bundle is previewed by the user (the preview file is written 0600); privacy page lists every field sent | planned (step 2, 4) |
| Heartbeat floods / scraping | Per-key and per-IP rate limits; body size limits; bulk batch cap (WakaTime's is 25) | planned (step 1) |
| Submission uploads, re-checks or admin reads exhausting memory | Decoding a part holds several times its decompressed size (up to 256 MiB), so one upload per user at a time, the compressed body (at most 32 MiB) read before it waits, and at most 2 parts decoded at once server-wide, by uploads, the re-check job and the admin API's evidence reads together (one shared set of decode slots); a body or an evidence read that waits a minute gets `503`, and the job waits. The re-check reads and decodes a submission's parts one at a time, dropping each before the next, so a retried job with 20 large parts never holds more than one. The admin bundle export decodes nothing: it streams each stored part's JSON out of its gzip, one part at a time, and at most 4 exports run at once server-wide (another gets `503`), since each holds a stored part while its client reads | step 5 (ADR 0020, 0022) |
| Session theft / CSRF | Server-side sessions with hashed ids; `HttpOnly; Secure; SameSite=Lax` cookies; CSRF token on all state-changing browser requests; OAuth `state` + PKCE | planned (step 1) |
| Local programs driving the agent | The loopback API answers only loopback peers with a loopback `Host` and refuses other websites' origins. The project page's submission routes also need a single-use grant that the server issues to the user's web session and redeems only for an agent with the same account's key, so another account, a sandboxed app or a container on the computer can't start a preview or an upload; a confirm uploads only the body previewed, after the page has shown the same summary the terminal would. Script on the Logbook website itself is trusted with this (accepted risk, ADR 0009) | step 5 (ADR 0009) |
| IDOR | Every query that reads a user's data is scoped to that user; ownership is checked in the service layer; tests for cross-user access | planned (step 1) |
| Privilege escalation | Roles (`user`, `reviewer` per program, `admin`) are checked in middleware and again in services | planned (step 1, 5) |
| Token leakage | Third-party tokens encrypted with AES-GCM using a key from env; our API keys and OAuth tokens stored as SHA-256 hashes (an open issue on Hackatime); least-privilege scopes | planned (step 1) |
| Import stalls | River retries with backoff, per-user import state, resumable day cursors | planned (step 1) |
| Review link leaks | 128-bit tokens looked up by hash, kept only encrypted; pages `noindex`, `no-referrer`; the packet holds no file paths, other projects or prompt hashes; withdrawable until a decision; no log line records the token (every path under `/api/v1/review/` is logged as `/api/v1/review/{token}/…`, preflights, 404s and 5xx error lines included, except the maker Admin panel's routes, which matched a route starting with a literal segment and hold no token) | step 5 (ADR 0020) |
| Dodging a Hackatime ban after submitting | The submission stores the Hackatime account (user id) linked when it was made; approving or adjusting is refused (`409`) while the submitter is banned now or isn't linked to that same account (unlinked, or switched to another one, which Hackatime linking allows until the stored level is `red`, up to a day late); rejecting stays allowed. Ordinary reviewers receive no trust/account-link details or specific gate reason; investigation access stays with the separate audited Fraud Squad path. | step 5 (ADRs 0020, 0023) |
| Forged or replayed submission | Every revealed minute bucket is proven against the signed daily root, and each replay window is proven complete (ADR 0019); every counted minute is re-run on the server at its recorded key; mismatches shown to reviewers; the cap is recomputed from the frozen cap inputs, and the project's inputs must be its frozen rows, so counted seconds never rest on credit no frozen row carries (server and `logbook verify` alike) | step 5 |
| Over-sharing in a bundle | Only rows inside the replay windows are revealed; the agent lists other projects' rows by name before upload and asks to confirm | step 5 |
| Claiming someone else's submission | Review links are anonymous bearer links, so an applicant could paste a friend's into a program's form. The program binds each link to its applicant with the submitter check: its members or its own client token ask whether the submission is a given username's or linked Slack ID's and hear only yes or no, with the identity taken from the program's own sign-in or the applicant's OAuth grant. Checks are audited with what was asked and limited per member and per app (not per token), so probing for who made a submission is slow and visible | step 5 (ADR 0023) |
| Modified client caught by the re-check | A replayed mismatch or a part that doesn't match its signed records opens an integrity report for maker admins; a recount failure, the server's own inconsistency, is logged for operators instead. Only a person bans, with a reason, from the admin role or a configured maker-admin Slack ID; a ban locks the account first, revokes its API keys, OAuth grants, codes and tokens, restricts its session, and refuses approving or adjusting its pending hours with the generic eligibility answer. Bans, unbans and dismissals are audited | step 5 (ADR 0024) |
| Self-approval / fake reviewers | Decisions only from program members, never the submitter, with membership checked under the program's lock in the transaction that records the decision (a removed reviewer can't decide); every decision audited | step 5 |
| OAuth abuse (B4) | Exact redirect URIs, single-use hashed codes, PKCE for public clients, hashed tokens, scopes checked per endpoint, per-user grants revocable; tests for another user's and another client's data | step 5 (ADR 0021) |
| Admin and Fraud Squad credential theft | Server-admin keys are made only on the server's command line (`logbook-server admin key create`, printed once, refused for a non-admin), separate from user keys (`lba_` prefix, 256 random bits), stored only as SHA-256 and compared in constant time, revocable, and refused as soon as the user's role isn't `admin`. Fraud Squad access uses user OAuth tokens with `fraud_review`, requires app verification and an explicit selected Slack ID, and rechecks membership on every request; it cannot write or create admin keys. Only bearer credentials are read. Failed authentication is rate limited. Both paths are read-only. Admin-key calls write `admin.read`; Fraud Squad OAuth reads write `fraud_api_reads` with user, app, token, parameters, status and subjects; command-line actions are audited too | step 5 (ADR 0022) |
| Supply chain | Pinned dependency versions, `go.sum` committed, `govulncheck` and `golangci-lint` in CI, signed release checksums | planned (step 0, 6) |

## 4. Did we do a good job?

Review after each build step and before the pilot.

**Accepted risk:** a determined user with a modified agent can fabricate activity in real time. No passive tracker can fully prevent that; we make it detectable rather than impossible.

## Data handled

- **Hack Club identity:** HCA id, name and email. Email is never shown publicly.
- **Hackatime OAuth tokens:** encrypted at rest.
- **Heartbeats:** project, language, editor, file paths. File paths are hashed for public views.
- **Labelled minutes, submission bundles** (only those the user chose to upload), **reviewer decisions**.

No government IDs and no payment data. Prompts and code reach the server only inside a bundle the user has submitted, and are deleted when the program's review closes plus 90 days.
