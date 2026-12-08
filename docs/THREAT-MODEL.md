# Threat model: Logbook (20 Nov 2026, updated 8 Dec 2026)

## 1. What we're building

```
 device (untrusted by the server)            │  server (trusted)                │  third parties
                                             │                                  │
 editor plugins ─► wakatime-cli ─► agent ────┼─► API (TLS) ─► Postgres          │
 AI harness hooks ─────────────►   (Go)      │       │                          │
 OS idle/focus, git ───────────►   SQLite    │       ├─► River jobs ────────────┼─► Hackatime (import, OAuth)
                                   + keys    │       │                          │   HCA (sign-in)
                         └─ mirror ──────────┼───────┼──────────────────────────┼─► Hackatime (heartbeats)
                                             │       └─► program + admin API ◄──┼── program backends, reviewers,
                                             │                                  │   Fraud Squad
 browser: web UI (static site) ──────────────┼─► API                            │
   ├─► loopback agent (submit, with a grant) │                                  │
   └─► the user's Slack photo ───────────────┼──────────────────────────────────┼─► Cachet
```

There are five trust boundaries:
- **B1** device ↔ server;
- **B2** browser ↔ server;
- **B3** server ↔ third parties (HCA, Hackatime, GitHub), and browser ↔ Cachet for the signed-in user's Slack photo;
- **B4** program clients ↔ program API, and Fraud Squad tokens and server-admin keys ↔ admin API;
- **B5** the Logbook web page ↔ the loopback agent, for submitting from the website.

## 2. What can go wrong (STRIDE)

| Boundary | Spoofing | Tampering | Repudiation | Info disclosure | DoS | Elevation |
|---|---|---|---|---|---|---|
| B1 device→server | Stolen API key used to log time for someone else | Modified agent invents minutes; evidence edited after the fact | User denies having sent hours | Raw activity, prompts or code leaving the device | Heartbeat floods | n/a |
| B2 browser | Session theft, OAuth CSRF | CSRF on mutations | Reviewer denies a decision; maker admin denies a ban | Private profiles or projects leaking; IDOR on submissions; Slack IDs tying usernames to Slack accounts | Expensive dashboard queries | User reaches reviewer, maker-admin or admin actions |
| B3 third parties | Forged OAuth callbacks | Hackatime returns unexpected data during import | n/a | OAuth tokens leaking from the DB; Cachet seeing who loads a Slack photo | Hackatime rate limits stalling imports | Over-broad scopes |
| B4 programs | Rogue OAuth client; an applicant attaching someone else's review link | n/a | n/a | A program reading users who never authorised it (accepted for approved Fraud Squad tokens, below); probing who made a submission | Scraping the stats endpoints | A `read` token used for admin data |
| B5 web page→agent | A local program or another website posing as the Logbook page | An upload that differs from the preview | n/a | Another website reading the agent's status or a preview | n/a | A local program making the agent upload without the user |

## 3. Mitigations

| Threat | Mitigation | Status |
|---|---|---|
| Stolen API key | Per-device keys, stored only as hashes on the server, revocable from the dashboard; the device signs evidence with its own ed25519 key | planned (step 1–2) |
| Invented minutes | Server re-runs the struggle engine on submitted evidence; plausibility checks (overlapping devices, > 24 h/day, implausibly regular patterns); review flags; Hackatime trust level gate | planned (step 4–5) |
| Evidence edited afterwards | Daily signed hash chain uploaded before submission (ADR 0006) | planned (step 4) |
| Repudiation | Append-only audit log for submissions, reviewer decisions, project reassignments, key changes | planned (step 1, 5) |
| Raw data leaving device | Only labelled minutes and hashes are uploaded by default, and for an `agent` minute the name of the AI tool that worked in it (ADR 0006); bundle is previewed by the user (the preview file is written 0600; a preview from the website stays in memory); privacy page lists every field sent | planned (step 2, 4) |
| Heartbeat floods / scraping | Per-key and per-IP rate limits; body size limits; bulk batch cap (WakaTime's is 25) | planned (step 1) |
| Submission uploads, re-checks or admin reads exhausting memory | Decoding a part holds several times its decompressed size (up to 256 MiB), so one upload per user at a time, the compressed body (at most 32 MiB) read before it waits, and at most 2 parts decoded at once server-wide, by uploads, the re-check job and the admin API's evidence reads together (one shared set of decode slots); a body or an evidence read that waits a minute gets `503`, and the job waits. The re-check reads and decodes a submission's parts one at a time, dropping each before the next, so a retried job with 20 large parts never holds more than one. The admin bundle export decodes nothing: it streams each stored part's JSON out of its gzip, one part at a time, and at most 4 exports run at once server-wide (another gets `503`), since each holds a stored part while its client reads | step 5 (ADR 0020, 0022) |
| Session theft / CSRF | Server-side sessions with hashed ids; `HttpOnly; Secure; SameSite=Lax` cookies; CSRF token on all state-changing browser requests; OAuth `state` + PKCE | planned (step 1) |
| Local programs or websites driving the agent | The loopback API answers only loopback peers with a loopback `Host` and refuses other websites' origins. The project page's submission routes also need a single-use grant that the server issues to the user's web session and redeems only for an agent with the same account's key, so another account, a sandboxed app or a container on the computer can't start a preview or an upload; a confirm uploads only the body previewed, after the page has shown the same summary the terminal would. Script on the Logbook website itself is trusted with this (accepted risk, ADR 0009) | step 5 (ADR 0009) |
| IDOR | Every query that reads a user's data is scoped to that user; ownership is checked in the service layer; tests for cross-user access | planned (step 1) |
| Privilege escalation | Roles (`user`, `reviewer` per program, `admin`) are checked in middleware and again in services | planned (step 1, 5) |
| Token leakage | Third-party tokens encrypted with AES-GCM using a key from env; our API keys, OAuth tokens and submission grants stored as SHA-256 hashes (an open issue on Hackatime); least-privilege scopes | planned (step 1) |
| Import stalls | River retries with backoff, per-user import state, resumable day cursors | planned (step 1) |
| Review link leaks | 128-bit tokens looked up by hash, kept only encrypted; pages `noindex`, `no-referrer`; the packet holds no submitter identity (ADR 0023), file paths, other projects or prompt hashes; withdrawable until a decision; no log line records the token (every path under `/api/v1/review/` is logged as `/api/v1/review/{token}/…`, preflights, 404s and 5xx error lines included, except the maker Admin panel's routes, which matched a route starting with a literal segment and hold no token) | step 5 (ADRs 0020, 0023) |
| Dodging a Hackatime ban after submitting | The submission stores the Hackatime account (user id) linked when it was made; approving or adjusting is refused (`409`) while the submitter is banned now or isn't linked to that same account (unlinked, or switched to another one, which Hackatime linking allows until the stored level is `red`, up to a day late); rejecting stays allowed. Ordinary reviewers receive no trust/account-link details or specific gate reason; investigation access stays with the separate audited Fraud Squad path. | step 5 (ADRs 0020, 0023) |
| Forged or replayed submission | Every revealed minute bucket is proven against the signed daily root, and each replay window is proven complete (ADR 0019); every counted minute is re-run on the server at its recorded key; mismatches shown to reviewers; the cap is recomputed from the frozen cap inputs, and the project's inputs must be its frozen rows, so counted seconds never rest on credit no frozen row carries (server and `logbook verify` alike) | step 5 |
| Over-sharing in a bundle | Only rows inside the replay windows are revealed; the agent lists other projects' rows by name before upload, in the terminal or on the project page, and asks to confirm | step 5 |
| Claiming someone else's submission | Review links are anonymous bearer links, so an applicant could paste a friend's into a program's form. The program binds each link to its applicant with the submitter check: its members or its own client token ask whether the submission is a given username's or linked Slack ID's and hear only yes or no (or can't tell, for a Slack ID asked of an account that linked none, which tells a reviewer only that the submitter hasn't linked Slack), with the identity taken from the program's own sign-in or the applicant's OAuth grant. Checks are audited with what was asked and limited per member and per app (not per token), so probing for who made a submission is slow and visible | step 5 (ADR 0023) |
| Modified client caught by the re-check | A replayed mismatch or a part that doesn't match its signed records opens an integrity report for maker admins; a recount failure, the server's own inconsistency, is logged for operators instead. A report never bans by itself: a maker admin sees its evidence (the minutes that differ, the failed check's reason and the review link) and bans with a reason, naming the account by report, username or Slack ID, and can't ban an `admin` or a configured maker admin. A ban locks the account first, revokes its API keys, OAuth grants, codes and tokens, restricts its session, and refuses approving or adjusting its pending hours with the generic eligibility answer, so programs aren't told. The program apps the account owns keep working; stopping one is a separate maker-admin action. Bans, unbans and dismissals are audited | step 5 (ADR 0024) |
| Self-approval / fake reviewers | Decisions only from program members, never the submitter, with membership checked under the program's lock in the transaction that records the decision (a removed reviewer can't decide); every decision audited | step 5 |
| OAuth abuse (B4) | Exact redirect URIs, single-use hashed codes, PKCE for public clients, hashed tokens, scopes checked per endpoint, per-user grants revocable; an app gets `read`, submissions and client credentials only once a maker admin has verified it, and changing its name, redirect URIs or homepage revokes everything it holds until it is verified again; a rejected app gets no user tokens at all until it is verified; client-credentials tokens are issued under the app's lock and need the app verified on every request; tests for another user's and another client's data | step 5 (ADR 0021) |
| Maker Admin panel | Maker admins are accounts with the `admin` role, set only on the server's command line, or whose linked Slack ID is in `LOGBOOK_ADMIN_PANEL_SLACK_IDS`, which the server reads from its environment when it starts (it refuses to start with a malformed ID); no request changes either. The panel's routes need a session, CSRF on writes and maker-admin access, checked before anything is read (`403` otherwise). A maker admin can't decide on an app they belong to, or on a Fraud Squad application for such an app, sent by them or naming their Slack ID, nor dismiss an integrity report about their own account; revocations aren't restricted, since they only remove access. A decision on an app names the version of its name, homepage, redirect URIs and scopes the maker admin was shown, and is refused (`409`) if the owner changed them and asked again meanwhile, so nobody verifies details they didn't see. Deciding adds nobody to a roster. Every action asks once in the page, and verifications, Fraud Squad decisions and revocations are audited, as bans are (above) | step 5 (ADRs 0021, 0024) |
| Admin and Fraud Squad credential theft | Server-admin keys are made only on the server's command line (`logbook-server admin key create`, printed once, refused for a non-admin), separate from user keys (`lba_` prefix, 256 random bits), stored only as SHA-256 and compared in constant time, revocable, and refused as soon as the user's role isn't `admin`. A Fraud Squad token is an investigator's own OAuth token with `fraud_review`, for an app a maker admin verified and approved for Fraud Squad, with a roster of the Slack IDs its owner typed in, each a current member's. Each investigator consents themselves, and the app's verification and scope, the roster and their membership are checked again whenever a `fraud_review` code or token is issued and on every request; removing the member, a maker admin's revocation or a ban ends access at once. Neither credential can write or create admin keys. Only bearer credentials are read, and failed authentication is rate limited. Admin-key calls write `admin.read`; Fraud Squad reads write `fraud_api_reads` and a `fraud_squad.read` row about each user read; command-line actions are audited too. **Accepted by the owner on 2026-12-08:** a program's backend holds `fraud_review` tokens that read any user, raw heartbeats with file paths included, for up to a year, and the roster behind them is approved from a maker admin's browser session | step 5 (ADRs 0021, 0022) |
| Slack IDs and Slack photos | Sign-in stores the Slack ID Hack Club Auth reports, in upper case. It links to one account only: an ID another account already holds isn't linked again, so maker-admin access, rosters and bans never move between accounts by themselves. Only its holder and maker admins see it: app members see only their own, `authenticated/me` always sends `slack_id: null`, and sending a Fraud Squad application checks only the IDs' form, so it can't tell an owner whose ID is whose. A Slack ID alone grants nothing. The web UI loads the signed-in user's own Slack photo from Cachet (`cachet.dunkirk.sh`, a Hack Club community service), which sees that Slack ID and the viewer's IP address; the CSP allows images from no other third party but Slack's CDN, where Cachet redirects, and the in-app privacy docs say so. Accepted with the new look on 2026-12-08 | step 5 (ADR 0021, docs/web.md) |
| Supply chain | Pinned dependency versions, `go.sum` committed, `govulncheck` and `golangci-lint` in CI, signed release checksums | planned (step 0, 6) |

## 4. Did we do a good job?

Review after each build step and before the pilot.

**Accepted risk:** a determined user with a modified agent can fabricate activity in real time. No passive tracker can fully prevent that; we make it detectable rather than impossible. Such an agent can also count its minutes with rules v1, which the server still accepts from any device for the released v0.2.0 agents; a cutoff date is an open decision (PRD).

The other accepted risks are in their rows above: script on the Logbook website driving the agent, Fraud Squad tokens on program backends, and Cachet seeing Slack IDs.

## Data handled

- **Hack Club identity:** HCA id, name, email and Slack ID. Email is never shown publicly; the Slack ID only to its holder and maker admins.
- **Hackatime OAuth tokens:** encrypted at rest.
- **Heartbeats:** project, language, editor, file paths. File paths are hashed for public views.
- **Labelled minutes** (with the AI tool of an `agent` minute), **submission bundles** (only those the user chose to upload), **reviewer decisions**.
- **Account integrity:** bans and their reasons (shown to the account holder), integrity reports, and a record of every Fraud Squad read.

No government IDs and no payment data. Prompts, code and keystrokes never reach the server: the agent doesn't record them. A submitted bundle holds the rows of its replay windows (file paths, prompt lengths and keyed prompt hashes among them), which are deleted one year after the program's latest decision, or after the submission when there is none (ADR 0020).
