# 0021: Our own OAuth provider, programs, and the Hackatime-shaped program API

- Status: accepted
- Date: 2026-11-25
- Amended: 2026-12-08, accepted by the owner: app verification, Fraud Squad access through OAuth, and Slack identity (below)
- Settles: the open follow-up in ADR 0008 (the OAuth provider library)

## Context

ADR 0008 decided that programs read hours through the same calls they use with Hackatime: OAuth2 with scopes `profile read`, `GET /api/v1/authenticated/me`, `GET /api/v1/authenticated/projects` (the project picker), `GET /api/v1/users/:id/stats` and `trust_factor`. Sixteen of the 27 program repos surveyed use that OAuth flow; 25 read `users/:id/stats` (research, 19 Nov). None of it exists on our server yet.

Programs also need a place for their reviewers (ADR 0020 decisions) and a way to receive submissions.

Hackatime's provider is Doorkeeper. Its tokens last 16 years and are stored in plain text (Hackatime issues #1629, #1630). Programs never refresh tokens.

## Decision

### Library: none; a small provider in `internal/server/oauth`

We implement the authorization-code grant ourselves (RFC 6749 §4.1, PKCE per RFC 7636), plus client credentials (§4.4) for a program's own API calls. That's a few hundred lines on top of what `internal/server/auth` already does for sessions and API keys.
- `ory/fosite` had no release in over a year when checked, and is far larger than the two grants we need. `zitadel/oidc` is maintained but brings OpenID Connect, which no program uses.
- Every security property is pinned by tests: exact redirect URI match, single-use codes, PKCE, client authentication, scope checks, token hashing, and another-user and another-client access.

### Apps are programs

- Any signed-in user can register an app at `/apps/new`, as on Hackatime. It has a name, a slug, one or more redirect URIs (exact match; `https://`, or `http://localhost` / `127.0.0.1` for development), and a homepage URL.
- The client secret is shown once, then stored as a SHA-256 hash. It can be rotated.
- **An app is also a program.** Its owner can add **reviewers** by Logbook username. Owner and reviewers are the program's members (ADR 0020 decisions). A user can't add themselves to someone else's program.
- An app can be marked `public` by its owner, so users can pick it when submitting (`--program <slug>`), once a maker admin has verified it (below).

### Grants and tokens

- **Authorization code:** `GET /oauth/authorize` (on the API origin) checks the client, redirect URI, scope and PKCE parameters, then sends the browser to the web UI's consent page. The consent page shows the app, its owner and what each scope allows, and posts the approval (session + CSRF) to `POST /api/v1/oauth/authorize`, which returns the redirect with a code.
  - Codes are 256-bit random, stored hashed, single use, valid 10 minutes, bound to client, redirect URI, user, scope and PKCE challenge.
  - PKCE is required for public clients (no secret) and optional for confidential ones (Doorkeeper doesn't require it, and existing programs don't send it).
  - A user who already granted the same scopes to the same app is sent straight back, as Doorkeeper does.
- **Client credentials:** a program authenticates as itself to list and read submissions addressed to it.
- **Tokens:** opaque 256-bit, stored as SHA-256 hashes. Access tokens last one year; we also return a refresh token (programs that ignore it re-authorise once a year). `POST /oauth/revoke` (RFC 7009). Users see and revoke their grants in `/settings`.
- **Scopes:** `profile` (default; `authenticated/me`), `read` (projects, stats, heartbeats). Client credentials get `submissions`. The one other scope is `fraud_review`, for Fraud Squad (below).

### Amendment, 2026-12-08: verification, Fraud Squad access and Slack identity

The owner accepted these on 2026-12-08. Exact calls are in `docs/api/programs.md` and `docs/api/auth.md`.

**App verification.** An owner chooses `profile` and optionally `read` when registering an app; scopes can't change later (an app that needs another scope is registered again). New apps start unverified and can be granted only `profile`. The owner asks for verification; a maker admin verifies or rejects the app. Only a verified app can be granted `read` or get client-credentials tokens, and only a verified `public` app is a program: listed for the submit picker and able to receive submissions. The name, redirect URIs and homepage are what a maker admin verified, so changing any of them sends the app back to unverified and revokes every grant, code and token of the app; turning submissions on or off doesn't. A maker admin can also revoke a verified app's verification later, which does the same. A rejected app, or one whose verification was revoked, gets no user tokens at all, not even `profile`, until a maker admin verifies it; editing it or asking again doesn't lift that, and the rejection note stays for the owner and the next maker admin. Its client stays valid, so its owner learns why (`unauthorized_client`) rather than seeing failed client authentication. Apps registered before this amendment were migrated as verified with `profile` and `read`.

**Fraud Squad access.** An app's owner applies separately, with an organization, a purpose and the Slack IDs of the people who need access. A maker admin approves only for a verified app whose every requested Slack ID belongs to a current member. Approval adds `fraud_review` to the app and replaces its roster. Each person on the roster then consents to the app themselves, and the program's backend holds the token. `fraud_review` is a user scope, never given to client credentials. A token with it reads everything the read-only admin API serves, about any user (ADR 0022). Logbook rechecks the app's verification and scope, the roster and the person's current membership whenever a `fraud_review` code or token is issued and on every admin API request. Removing a member takes them off the roster and revokes their grant and tokens for the app at once. A maker admin can revoke an app's Fraud Squad access, and its users consent again if it is approved again. Every read is audited under the investigator (ADR 0022). The scope doesn't make anyone an admin, create an admin key or allow a write.

**The maker Admin panel.** Users with the `admin` role, or whose linked Slack ID is in `LOGBOOK_ADMIN_PANEL_SLACK_IDS`, verify apps and decide Fraud Squad applications in the web UI, with a session and CSRF. Panel access grants no roster membership or `fraud_review`. A maker admin can't decide on an app they own or review for, an application they sent, or one naming their own Slack ID; another maker admin decides those. A decision applies to the details the maker admin reviewed: it carries their version, and is refused if the owner changed the app and asked again since. Owners never see other members' Slack IDs: an owner can add anyone as a reviewer without asking, so showing them would let anyone link usernames to Slack accounts. The panel also holds Logbook's account bans and integrity reports (ADR 0024).

**Slack identity.** Sign-in asks Hack Club Auth for `slack_id` as well as `email` and `name`, and stores the Slack ID on the account, in upper case and unique. It is the maker-admin identity, the Fraud Squad roster key and how a maker admin names an account to ban. It is shown only to the account holder and to maker admins. Allowing `slack_id` on the HCA app is a deploy step; until it's done, the server runs with `LOGBOOK_HCA_SLACK_ID=false`, sign-in asks for `email name` only (auth.hackclub.com would otherwise stop it on an error page), and accounts have no Slack ID. A Slack ID another account already holds is not linked again.

**What this changes.** The original decision fixed the V1 scopes at `profile`, `read` and `submissions` ("nothing else in V1"), let any registered app be granted `read`, and revoked nothing when an app was edited. Sign-in used to ask HCA only for `email` and `name`, the minimum ADR 0004 calls for; it now asks for `slack_id` too, because the maker-admin identity and the rosters need it. ADR 0022's admin API, reached before only with command-line admin keys, now also takes `fraud_review` tokens.

### The program API (Hackatime-shaped)

Same paths, parameters and response shapes as Hackatime for what programs actually call (exact list and contract tests in `docs/api/programs.md`):
- `GET /api/v1/authenticated/me`, `GET /api/v1/authenticated/projects`
- `GET /api/v1/users/{id}/stats` with `start_date`, `end_date`, `features=projects`, `total_seconds`, `filter_by_project`, `filter_by_category`, `no_ai_coding`, `test_param`
- `GET /api/v1/users/{id}/trust_factor`, `GET /api/v1/users/{id}/heartbeats/spans`, `GET /api/v1/users/{id}/projects`, `…/project/{name}`, `…/projects/details`, `GET /api/v1/my/heartbeats`

**What `total_seconds` means:** counted (credited) time, as ADR 0008 says. `?raw=true` gives time at the keyboard instead. Every response also carries `credited_seconds` and `raw_seconds` side by side, so a program can show both. A user with no agent has `credited_seconds: 0` and `raw_seconds` from their heartbeats: a program asking for counted time gets zero rather than an unchecked number.

**Who `{id}` is:** Hackatime's ids are integers, and typed clients decode them as such, so every user gets a numeric `public_id` that Hackatime-shaped responses use as `id`. A path id is resolved as Hackatime resolves it: `my` (the token's user) on the stats endpoints, then digits (`public_id`, falling back to a numeric username), then a username. Slack ids aren't supported in V1. Stats are public when the user's profile is public (Hackatime's rule for public stats); otherwise they need a `read` token from that user.

**Counted time is per project.** Credited minutes have no language or editor, so counted figures exist for totals and projects only. Language, editor and category breakdowns are always time at the keyboard, and the response says so.

**Trust:** `trust_factor` carries the user's Hackatime trust level when linked, masked as Hackatime masks it publicly (`yellow` reads as `blue`), and `blue` when not linked or unreadable (`red` is sticky), so programs that gate on Hackatime bans keep working. Banned users can't submit (ADR 0020). Logbook's own account bans are ADR 0024; nothing is issued to a banned account through this provider.

### Rate limits

Per token, or per IP for public reads: a burst of 600, refilled at 600 a minute. That's enough for a program backend syncing its users every few minutes. Stats responses for closed date ranges are cacheable (`Cache-Control: private, max-age=300`).

## Consequences

- A program that reads Hackatime's base URL from config switches by changing it, re-registering its OAuth app with us, and asking users to connect once. The 18 that hardcode the host need a small patch, which we'll write for the pilot program.
- We own the OAuth code and its tests. If a well-maintained library appears that fits, swapping it in doesn't change the API.
- Identity keyed on Hackatime ids (Telescreen, Lapse, the handbook's "Submitter Hackatime ID") still points at Hackatime. Users who linked Hackatime have their Hackatime id on `authenticated/me` (`hackatime_id`), so programs can join the two.
- Since the amendment, a new program waits for a maker admin before it can read activity or take submissions, and fixing a typo in its name or redirect URIs disconnects every user until it is verified again. Programs registered before the amendment keep working.
- Program backends can hold `fraud_review` tokens that read any user, not only their own participants, for a year at a time. The limits are a verified app, a roster approved by an uninvolved maker admin, each investigator's current membership and own consent, read-only access, full auditing, and revocation by the owner (removing a member) or a maker admin.
