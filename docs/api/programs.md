# Programs, OAuth and the Hackatime-shaped program API

How a YSWS program connects to Logbook (ADR 0008, ADR 0021). Packages: `internal/server/oauth` (apps and their members, consent, codes, tokens, grants and the bearer middleware), `internal/server/programapi` (the Hackatime-shaped read endpoints, using `internal/server/stats` for streaks), `internal/server/submissions` (the submissions addressed to a program, [submissions.md](submissions.md#the-programs-inbox)). Package `internal/server/router` wires them together: it adapts OAuth access tokens and user API keys to the program API's `Authenticator` and registers every route.

For a practical migration guide—including participant consent, the project picker, Logbook's browser submission flow, and review pipeline—see [YSWS integration: use Logbook in your form or dashboard](../integrations/ysws.md). Third-party YSWS forms can connect with OAuth and use the project API; signed evidence submission is completed from Logbook's own website or the agent CLI.

**Compatibility rule:** where a call exists on Hackatime, its path, parameters, status codes and JSON shape match Hackatime at commit `43bde10` exactly (`app/controllers/api/v1/stats_controller.rb`, `app/controllers/api/v1/authenticated/*`, `app/controllers/api/v1/my/heartbeats_controller.rb`, `app/services/project_stats_query.rb`, `lib/wakatime_service.rb`, `config/initializers/doorkeeper.rb`). Fields we add are extra keys that existing clients ignore. Contract tests in `internal/server/programapi/testdata/hackatime/` pin each request a program repo makes (Stardance, Flavortown, Save Point, Crossroads, Ari, the 11 project-picker repos) with its full response; run `go test ./internal/server/programapi -run Contract -update` to rewrite them after a deliberate change.

## Apps (programs)

Session auth (`RequireSession`: cookie only; bearer tokens and API keys get `401`); writes need CSRF. These are browser endpoints with the usual `/api/` CORS (auth.md). An app is also a program: its owner and reviewers are its **members** (ADR 0020 decisions).

| Call | What |
|---|---|
| `GET /api/v1/me/apps` | `{"apps": [App]}`: live apps the user owns or reviews for, newest first |
| `POST /api/v1/me/apps` | `{name, slug, redirect_uris[], homepage_url, public, confidential, scopes[]}`. `profile` is required; add `read` only when the app needs activity data. Omitted scopes default to `profile`. `201` with the app plus `client_secret` (shown once; only SHA-256 is stored). New apps are unverified. `confidential` defaults to `true`; `false` makes a public client (no secret, PKCE required). Max 10 live apps per owner (`409`). Audited `app.create` |
| `POST /api/v1/me/apps/{id}/verification-request` | Owner only. Explicitly queues an unverified or rejected app for maker-admin review. Returns `202` with the app; `409` if it is already pending or verified. A rejected app keeps its `verification_note` and `rejected_at` while it waits, so the owner and the next maker admin see why it was rejected. Audited `oauth_app.verification_request` |
| `GET /api/v1/me/apps/{id}` | Members. One app |
| `PATCH /api/v1/me/apps/{id}` | Owner only. Any of `name`, `redirect_uris`, `homepage_url`, `public`. `slug`, `confidential` and `scopes` can't change (`400`). Changing `name`, `redirect_uris` or `homepage_url` sends the app back to `unverified` and ends all access through it (below); changing only `public` keeps both. An edit doesn't lift a rejection (below). Audited `app.update` with `tokens_revoked` |
| `POST /api/v1/me/apps/{id}/secret` | Owner only. Rotates the secret: `200` with the app plus the new `client_secret`, shown once. The old secret stops working at once; issued tokens stay valid. `409` for a public client. Audited `app.secret_rotate` |
| `DELETE /api/v1/me/apps/{id}` | Owner only. `204`. Revokes every token, unused code, pending request and grant of the app, and drops it from `/api/v1/programs`. Submissions keep the program's name but lose decisions-in-progress rights. Audited `app.delete` |
| `GET /api/v1/me/apps/{id}/members` | Members. `{"members": [{username, slack_id, role, added_at, added_by}]}`, owner first. `slack_id` is filled only on the caller's own row; every other row has `""`, whoever asks. |
| `POST /api/v1/me/apps/{id}/members` | Owner only. `{username}` (case-insensitive) becomes a `reviewer`: `201` with the member. `404` unknown user, `409` already a member or 50 reviewers already. Audited `app.member_add` |
| `DELETE /api/v1/me/apps/{id}/members/{username}` | Owner only. `204`. The owner can't be removed (`400`). The member also leaves the app's Fraud Squad roster, and their grant to the app, unused codes and tokens are revoked, so they reconnect to the app if they use it. Audited `app.member_remove` with `fraud_roster_removed` and `tokens_revoked` |
| `GET /api/v1/me/apps/{id}/submissions` | Members. Submissions addressed to the program, newest first, filter `status`, `decision`, paged by `limit` and `offset` ([submissions.md](submissions.md#the-programs-inbox)) |
| `GET /api/v1/programs` | No auth, limited per IP. `{"programs": [{slug, name, homepage_url}]}`: live public apps a maker admin verified, by name, for the submit picker. Only these apps can be sent a submission |
| `GET /api/v1/me/apps/{id}/fraud-application` | Owner only. Latest Fraud Squad request or `{"application": null}` |
| `POST /api/v1/me/apps/{id}/fraud-application` | Owner only. `{organization, purpose, slack_ids[]}`: 1–51 Slack member IDs (`U` and 8–12 letters or digits, any case; stored upper case). Only their form is checked here. `201` pending application; a second pending application is `409` |

Nobody reads another member's Slack ID from the member list, the owner included: an owner can add any user as a reviewer without asking them, so showing IDs there would let anyone link usernames to Slack accounts. For the same reason, sending an application doesn't check whether its Slack IDs belong to members, which would answer the same question. The owner asks each person for the Slack ID shown in their Logbook Settings. The maker admin's approval checks that every ID belongs to a current member, and refuses the approval (`400`) if one doesn't.

New OAuth apps start `unverified` and do not enter the review queue automatically. The owner explicitly requests verification from the app page; requested apps enter `pending` and appear in the maker-admin queue. Until verified, authorization consent can grant only `profile`; a maker admin's verification enables the app's registered `read` scope. An app a maker admin rejected, or whose verification they revoked, gets no user tokens at all until a maker admin verifies it (`rejected_at` is set until then): `GET /oauth/authorize` sends the browser back to the redirect URI with `error=unauthorized_client`, and no consent, code exchange or refresh issues anything. Editing the app or asking for verification again doesn't lift that. The client itself stays valid, so its owner hears why and `POST /oauth/revoke` still works. An app that isn't verified (never verified, or rejected) is also not a program: it isn't listed in `/api/v1/programs`, a submission can't be addressed to it even when it is `public`, and it gets no client-credentials token. Owners choose ordinary scopes during app registration and cannot change scopes through `PATCH`; an app that needs another scope is registered again. The name, redirect URIs and homepage are what a maker admin verified, so changing any of them resets the app to `unverified`, revokes every grant, unused code, consent request and token of the app (client-credentials tokens included) and ends its Fraud Squad access (its application becomes `revoked`). Turning submissions on or off (`public`) changes none of that.

Configure maker Admin panel identities with `LOGBOOK_ADMIN_PANEL_SLACK_IDS`, a comma-separated list of linked Hack Club Slack IDs; accounts with the `admin` role are maker admins too. Those users see **Admin** and can verify/reject OAuth apps or decide separate Fraud Squad access applications. This is not Fraud Squad membership: deciding an application does not add the admin to its roster or grant them the `fraud_review` scope; each person on the roster consents to the approved app themselves.

A maker admin can't decide for themselves. Verifying or rejecting an app they own or review for, approving or rejecting a Fraud Squad application they sent, for an app they belong to, or naming their own Slack ID, and dismissing an integrity report about their own account ([submissions.md](submissions.md#integrity-reports-and-bans)), is `403`. Another maker admin decides those.

`App`:
```json
{"id": "6f1c…", "client_id": "6f1c…", "name": "Stardance", "slug": "stardance",
 "redirect_uris": ["https://stardance.example/auth/hackatime/callback"], "homepage_url": "https://stardance.example",
 "public": true, "confidential": true, "scopes": ["profile", "read"], "verification_status": "unverified", "verification_note": "", "rejected_at": null,
 "role": "owner", "owner_username": "fiona-hackworth",
 "created_at": "2026-11-25T12:00:00Z", "updated_at": "2026-11-25T12:00:00Z", "secret_rotated_at": "2026-11-25T12:00:00Z"}
```

- `client_id` is the app's `id`.
- `name`: 1–64 characters, no control characters.
- `slug`: 2–40 of `a-z0-9-`, unique across all apps ever made: a deleted app keeps its slug, so nobody can take over a program's name.
- `redirect_uris`: 1–5, absolute, no fragment or user info; `https://`, or `http://localhost` / `http://127.0.0.1` with any port. Stored as given and matched exactly, character for character.
- `homepage_url`: optional, same scheme rules.
- Access: a user who isn't a member gets `404` for every `/api/v1/me/apps/{id}…` call (the response doesn't say whether the app exists); a reviewer gets `403` for owner-only writes. Nobody can add themselves to someone else's app, because only the owner adds members.

## OAuth 2

Our own provider (ADR 0021), shaped like Hackatime's Doorkeeper so existing OmniAuth and hand-written clients work unchanged.

**Secrets.** Client secrets (`lbs_…`), access tokens (`lbo_…`), refresh tokens (`lbr_…`), codes and consent request ids are 256 random bits, base64url. Only their SHA-256 is stored; secrets are compared in constant time.

**Scopes.**

| Scope | Granted by | Access |
|---|---|---|
| `profile` | User | The user's authenticated profile. Required for app registration and the default request. |
| `read` | User | The user's project and activity data in the Hackatime-shaped program API. The app must be verified, and the user must consent. |
| `submissions` | App itself, using client credentials | The app's own YSWS submission inbox. This is not a user scope and cannot be combined with user authorization. |
| `fraud_review` | User; only after a separate Fraud Squad application has been approved | Read-only investigation endpoints under `/api/admin/v1/`, about any Logbook user: accounts and emails, raw heartbeats with file paths, devices, credited minutes, submissions and evidence. Requires a verified app and a user who is a current member of it and whose linked Slack ID is in its approved roster. Every read is audited under that user. The consent page says all of this. |

An OAuth app can request only `profile` and optionally `read` when it is created. The `fraud_review` scope is added only after a maker admin approves a separate application from the app owner. It is unavailable to client-credentials tokens. Users can grant/revoke scopes in OAuth consent and their connected-app settings.

### OAuth app verification and Fraud Squad requests

These are the maker Admin panel's routes. They require a signed-in Logbook session and CSRF protection on writes; every one but `access` answers maker admins only, and anyone else signed in gets `403`. The panel's ban and integrity-report routes (`/api/v1/review/integrity-reports*`, `/api/v1/review/bans`, `/api/v1/review/users/ban` and `unban`) follow the same rule (ADR 0024).

| Call | What |
|---|---|
| `GET /api/v1/review/access` | `{"can_access_admin_panel": true|false}` for the signed-in user |
| `GET /api/v1/review/oauth-apps?status=` | Maker admins only. `{"apps": [{id, name, slug, homepage_url, redirect_uris, scopes, verification_status, verification_note, rejected_at, owner_username, owner_email, fraud_slack_ids, created_at, version}]}`, oldest first: live apps with that verification status, `pending` (the default: owners requested verification), `verified` or `rejected`. A pending app with `rejected_at` was rejected before, and `verification_note` says why. `fraud_slack_ids` is the app's approved Fraud Squad roster. `version` is an opaque name for the app's name, homepage, redirect URIs and scopes as listed |
| `POST /api/v1/review/oauth-apps/{id}/decision` | `{status: "verified"|"rejected", note, version}` on a `pending` app (else `404`), where `version` is the one listed with the details the maker admin reviewed (`400` without it). A decision applies only to those details: if the owner changed the name, homepage or redirect URIs and asked again since, it is refused with `409 {"error": "the app changed since you loaded it; review it again"}` and the app stays `pending`. Verifying enables the selected ordinary scopes and clears `rejected_at`. Rejecting revokes every grant, unused code, consent request and token of the app, ends its Fraud Squad access and stops it getting user tokens until it is verified. Audited `oauth_app.verify` |
| `POST /api/v1/review/oauth-apps/{id}/revoke-verification` | `{note}` (1–1,000 characters, shown to the owner). Takes a `verified` app back to `rejected` (`409` if it isn't verified): every grant, unused code, consent request and token of the app stops working, client-credentials tokens included, its Fraud Squad access ends, and it gets no user tokens until it is verified again. The owner can request verification again. Audited `oauth_app.verification_revoke` |
| `POST /api/v1/review/oauth-apps/{id}/revoke-fraud-access` | `{note}`, as above. Ends the app's Fraud Squad access (`409` if it has none): the app loses `fraud_review` and its roster, `fraud_review` leaves every grant to it, and every unused code, consent request and token carrying it stops working. The app keeps its verification and its users' other access. Its approved application becomes `revoked` with the note; the owner can apply again, and investigators consent again. Audited `fraud_squad.revoke` |
| `GET /api/v1/review/fraud-applications` | Maker admins only. `{"applications": [{id, app_id, app_name, app_slug, organization, purpose, slack_ids, applicant_username, applicant_email, status, decision_note, created_at}]}`: the pending applications, oldest first |
| `POST /api/v1/review/fraud-applications/{id}/decision` | `{status: "approved"|"rejected", note}` on a pending application (else `404`). Approval requires a verified OAuth app and that every requested Slack ID belongs to a current member (`400` otherwise); it atomically grants `fraud_review` to the app and replaces its roster with the requested Slack IDs. Audited `fraud_squad.review` |

An application's `status` is `pending`, `approved`, `rejected` or `revoked`: approved, then ended by a maker admin (above) or by an edit of the app, which also ends Fraud Squad access.

The app owner submits through `GET/POST /api/v1/me/apps/{id}/fraud-application`. They provide an organization and purpose, then the Slack IDs of the people who may use Fraud Squad access: members of the app, who tell the owner their Slack ID (the owner can include their own). Every ID must belong to a current app member with Hack Club Auth `slack_id` linked when a maker admin approves. A pending request cannot be edited; after a decision, the owner can send an updated request. The existing approved roster stays active until an update is approved, and approving replaces it.

A person on the roster still has to consent to the app with `fraud_review` themselves. Their linked Slack ID must be on the roster and they must still be a member of the app whenever a `fraud_review` code or token is issued to them (consent, authorize, exchange, refresh) and on every admin API request. Removing a member from the app also takes their Slack ID off the roster and revokes their grant, unused codes and tokens for the app, so it takes effect at once.

Fraud Squad OAuth tokens may call the existing read-only `/api/admin/v1/` endpoints. They do not grant server-admin commands, an admin key, browser review-panel access, or write access. Each successful or failed read is stored in `fraud_api_reads` with the acting user, app and token, target users, request parameters and status, and listed in the read users' `user/audit_log`. See [Admin API](admin.md#audit).

### `GET /oauth/authorize`

On the API origin; no CORS. Query: `client_id`, `redirect_uri` (required), `response_type=code`, `scope` (space-separated; default `profile`), `state` (returned as is, up to 2048 bytes), optional `code_challenge` + `code_challenge_method=S256` (required when the app has no secret). Limited to 120 a minute per IP.

- Unknown or deleted client, or a `redirect_uri` that isn't exactly one of the app's: `302` to the web UI's error page `{LOGBOOK_WEB_URL}/oauth/authorize?error=invalid_client` (or `invalid_redirect_uri`). Never to the unverified URI.
- Other errors: `302` to `redirect_uri` with `error`, `error_description` and `state` (RFC 6749 §4.1.2.1): `unsupported_response_type`, `unauthorized_client` (a maker admin rejected the app, or revoked its verification, and hasn't verified it since), `invalid_scope`, or `invalid_request` (a public client without `code_challenge`; a method other than `S256`, including a challenge without a method, which RFC 7636 reads as `plain`; a malformed challenge; `state` over 2048 bytes).
- If the browser has a session whose user already granted at least these scopes to this app, the code is issued straight away (`302` to `redirect_uri?code=…&state=…`), as Doorkeeper does. A banned account's session counts as signed out here, and a banned account is never issued a code or token (auth.md).
- Otherwise `302` to `{LOGBOOK_WEB_URL}/oauth/authorize?request=<id>`: a 10-minute pending request, stored server side. If the user is signed out, the web UI sends them to sign in first. A request started with a session belongs to that user; one started signed out belongs to the first signed-in user who opens it. Nobody else can read or decide it (`404`).

### `GET /api/v1/oauth/requests/{id}`

Session. The pending request for the consent page:
```json
{"app": {"id": "6f1c…", "name": "Stardance", "slug": "stardance", "homepage_url": "https://stardance.example", "owner_username": "fiona-hackworth"},
 "scopes": [{"name": "profile", "description": "See your basic profile: …"}, {"name": "read", "description": "See your coding activity: …"}],
 "redirect_uri": "https://stardance.example/auth/hackatime/callback", "already_granted": false, "expires_at": "2026-11-25T12:10:00Z"}
```
`already_granted` is true when the user granted these scopes to the app before (for example, they signed in after starting); the page may then approve without asking. `404` for unknown, expired, decided or other users' requests, and when the app was deleted or no longer registers the request's `redirect_uri` (the owner removed it after the request started).

### `POST /api/v1/oauth/requests/{id}`

Session + CSRF. `{"approve": true|false}` (required). Returns `{"redirect": "<redirect_uri>?code=…&state=…"}` or, when denied, `{"redirect": "<redirect_uri>?error=access_denied&error_description=…&state=…"}`. Single use (`404` after). Approving records the grant (its scopes add to any granted before) and is audited `oauth.grant`. `404`, with nothing recorded, when the app was deleted or no longer registers the request's `redirect_uri`: the browser is never sent, even with `access_denied`, to a URI the app doesn't register now.

Codes are single use, valid 10 minutes, and bound to the app, user, redirect URI, scopes and PKCE challenge.

### `POST /oauth/token`

No CORS. Form-encoded; a flat JSON object is also accepted, as Doorkeeper (Rails) does. Query parameters are ignored. Client authentication by HTTP Basic (`client_id:client_secret`, each form-encoded per RFC 6749 §2.3.1) or `client_id`/`client_secret` in the body; when an `Authorization` header is present it is the only one read. A public client sends only `client_id` and must not send a secret.

- `grant_type=authorization_code`: `code`, `redirect_uri` (exactly the one used to authorize; also still registered), `code_verifier` when a challenge was sent. Any attempt by the code's own client uses the code up, right or wrong. Presenting a used code again revokes every token issued from it and their refreshes (RFC 6749 §4.1.2). A `code_verifier` for a code that had no challenge is refused. Another client's attempt fails without using the code.
- `grant_type=refresh_token`: `refresh_token`, optional `scope` (the same or fewer scopes). Returns a new access and refresh token and revokes the old pair. Presenting a rotated refresh token again revokes the whole family, even while another refresh of the family is in flight. Refresh tokens last 2 years from issue.

Used codes and rotated refresh tokens are kept for as long as any token issued from the same code is still usable, so a replay at any point in the family's life revokes it. Once nothing in the family is usable, a code is deleted 24 hours after it expired and a token 30 days after it expired or was revoked. Cleanup judges each family under the same lock a refresh or code exchange holds while it issues into the family, so a family is never judged dead while its next token is being issued. There is no absolute limit: a family that keeps being refreshed keeps one row per rotation for as long as it lives, because deleting an old refresh token while its descendants work would let it be replayed without revoking them.
- `grant_type=client_credentials`: confidential apps a maker admin verified only (`unauthorized_client` otherwise). `scope` empty or `submissions`. The token acts as the app, has no refresh token and lasts 1 hour (ADR 0021 doesn't set it; a short life costs the program nothing, because it can always ask again). The app's verification is checked again as the token is stored, against any decision, revocation, edit or deletion committing at the same time, and on every request the token makes: once the app isn't verified, the token gets `401`.

A user grant that was revoked, or an app that was deleted, makes every grant type fail.

`200` (Doorkeeper's shape; `Cache-Control: no-store`):
```json
{"access_token": "lbo_…", "token_type": "Bearer", "expires_in": 31536000, "refresh_token": "lbr_…", "scope": "profile read", "created_at": 1795000000}
```
Errors per RFC 6749 §5.2, as `{"error": "…", "error_description": "…"}`: `invalid_request`, `invalid_grant`, `invalid_scope`, `unauthorized_client`, `unsupported_grant_type` with `400`; `invalid_client` with `401` (plus `WWW-Authenticate: Basic` when Basic was used); `server_error` with `500`.

### `POST /oauth/revoke`

RFC 7009. No CORS. Same body and client authentication as `/oauth/token`, with `token` (and an optional `token_type_hint`, ignored). Bad client authentication is `401 invalid_client`; otherwise always `200 {}`. Only a token issued to the calling client is revoked, and revoking either the access or the refresh token revokes both. Audited `oauth.revoke` when a token was revoked.

### User grants

Session; `DELETE` needs CSRF. Browser endpoints with the usual `/api/` CORS.

- `GET /api/v1/me/grants`: `{"grants": [{app_id, app_name, app_slug, homepage_url, owner_username, scopes, created_at, updated_at}]}`, the user's active grants to live apps, newest first.
- `DELETE /api/v1/me/grants/{app_id}`: `204`. Every token and unused code the app holds for this user stops working at once, and the next authorize asks again. A code exchange or refresh running at the same moment is ordered against the revoke (the exchange locks the code, the refresh locks the grant), so a token it issues is revoked too. `404` if there is no active grant. Audited `oauth.revoke`.

### Bearer tokens

An access token is sent as `Authorization: Bearer lbo_…` (the only form accepted, as Doorkeeper's `from_bearer_authorization`; never in the query string). Refresh tokens and client secrets are never accepted as one, and OAuth tokens are never accepted by session or API-key endpoints (the web UI's `/api/v1/me/*`, ingest, the agent's routes): those answer `401`.

- **The program API** (below) answers in Hackatime's shapes: on `authenticated/*` a missing or invalid token (unknown, expired, revoked, of a revoked grant, or of a deleted app) is `401` and a token without the call's scope `403`, both with an empty body and Doorkeeper's `WWW-Authenticate: Bearer realm="Doorkeeper", error="invalid_token"` (or `"insufficient_scope"`); on `users/{id}/*` a token that doesn't verify or lacks `read` is ignored. A client-credentials token has no user, so the program API treats it as invalid: `401` on `authenticated/*` and `my/heartbeats`, anonymous on `users/{id}/*`.
- **Logbook's own bearer endpoints** (the program's submission calls, [submissions.md](submissions.md#the-programs-inbox)) use `oauth.RequireScope`: `401` with `WWW-Authenticate: Bearer realm="logbook", error="invalid_token"`, or `403` with `error="insufficient_scope"`, each with a JSON `{"error": "…"}` body. A client-credentials token only ever passes `submissions`.

The server (`internal/server/router`) hands the program API an adapter over `oauth.Service.AuthenticateBearer` and `auth.Service.APIKeyOwner`; `internal/server/router/e2e_test.go` runs the whole flow (register, consent, exchange, read, revoke, client credentials) on the real handler.

## The program API

Bearer token from OAuth, or none where marked public. Package `internal/server/programapi`; the server (`internal/server/router`) injects an `Authenticator` that resolves OAuth access tokens a user granted (package `oauth`; client-credentials tokens resolve to nothing) and user API keys (package `auth`).

**No CORS.** Programs call this API from their servers, and Hackatime's open CORS is not carried over: `authenticated/*`, `my/*` and the `users/{id}/` calls below (`stats`, `trust_factor`, `heartbeats/*`, `projects*`, `project/*`) answer no CORS, preflights included, so a browser page on any origin, ours included, can't read them. The web UI's own `users/{username}/profile` and `/live` keep CORS for the web origin (auth.md).

**Credentials, per call, as on Hackatime:**
- `authenticated/*` (Doorkeeper): only `Authorization: Bearer <access token>`. No token, an unknown, expired or revoked one, or an API key: `401` with an empty body and `WWW-Authenticate: Bearer realm="Doorkeeper", error="invalid_token", …`. A token without the call's scope: `403`, empty body, `error="insufficient_scope"`. A token in the query string isn't read.
- `users/{id}/*` (stats controller): `Authorization: Bearer` with a user API key or an OAuth token that has `read` (Hackatime's `api_user_from_credentials(oauth_scopes: ["read"])`). A credential that doesn't verify, or lacks `read`, is ignored (the call goes on as anonymous); it never causes a `401`. Basic auth isn't read here.
- `my/heartbeats`: a user API key as `Bearer` or `Basic base64(key)`, or an OAuth token with `read`. Otherwise `401 {"error": "Unauthorized"}`.
- User API keys are accepted on exactly these two families because Hackatime accepts its own API key there (Stardance reads `users/my/stats` and `my/heartbeats` with the user's key). They are never accepted on `authenticated/*`.
- **Red users** (Hackatime trust `red`): Hackatime treats their credentials as absent (`api_access_restricted?`), so `authenticated/projects` and `my/heartbeats` answer `401 {"error": "Unauthorized"}` and `users/{id}/*` treats them as anonymous. `authenticated/me` still answers, as on Hackatime.

**User ids.** Hackatime ids are integers, and typed clients (including our own Hackatime client) decode `id` as one. Every user gets a numeric `public_id` (a `bigint` identity column starting at `100000001`, never reused, so it can't collide with a Hackatime id a program stored earlier), and every Hackatime-shaped response puts it in `id` (`data.user_id` as a string in stats, as Hackatime does). A path identifier is resolved as Hackatime does at `43bde10` (`StatsController#set_user`, `User.lookup_by_identifier`):
1. on the stats-controller endpoints (`stats`, `heartbeats/spans`, `projects`, `project/{name}`, `projects/details`), `my` is the user of the credential (a `read` token or an API key); without one, `404 {"error": "User not found"}`. Not on `trust_factor`, where `my` names nobody (Hackatime's `trust_factor` doesn't run `set_user`);
2. digits only: `public_id`, and if no user has it, a username equal to those digits;
3. otherwise a username (case-insensitive).

An identifier that names nobody, or can't be a username: `404 {"error": "User not found"}`.

Compatibility exceptions, documented and covered by tests: Slack ids and HCA ids aren't accepted in V1 (Logbook shows a linked Slack ID only to its holder and maker admins, ADR 0021), so Crossroads, which looks users up by Slack id, needs a small patch. `my` is reserved and can't be a username (sign-up skips it; the database refuses it).

**Hidden projects** are invisible to programs on every call, even with the user's own token: left out of lists, totals, `filter_by_project` results, spans and heartbeats. Heartbeats sent without a project are reported as `Unknown`; hiding `Unknown` hides them everywhere too, heartbeats and spans included.

**Time.** "Raw" is time at the keyboard from the heartbeat rollup (`user_minutes`, label `you`, the Hackatime-equivalent figure), except on stats requests that filter heartbeats (below); "counted" is capped credited time from `credited_project_minutes` (ADR 0014). A user who never ran the agent has `credited_seconds: 0`. Range bounds: minutes starting in `[start, end)`; heartbeats (spans, counts, `my/heartbeats` rows) with `start <= time <= end`.

**The `logbook` extension.** Any Hackatime-shaped response may carry one extra top-level object, `logbook`, which Hackatime clients ignore. Its fields, all optional: `username`, `hackatime_id`, `trust_verified`, `notes` (list of strings). `authenticated/me` carries `username`, `hackatime_id` and `trust_verified`; `trust_factor` and the stats body carry `trust_verified`, and `notes` when a breakdown is raw time. The `total_seconds=true` body has no extension beyond its two extra numbers.

**Trust.** `trust_level` and `trust_value` follow Hackatime's enum (`blue` 0, `red` 1, `green` 2, `yellow` 3). Responses to programs are masked as Hackatime masks them publicly (`yellow` reads as `blue`). A user with no Hackatime link, or a link whose level we couldn't read (`unknown`, after a rejected token), reads as `blue`, Hackatime's level for an account nobody has judged; `red` stays `red` once seen. Responses carrying a trust level add `logbook.trust_verified` (false for those two cases). The unmasked level is used only inside Logbook (ADR 0020, the admin API). Every level Logbook reads, when the user links Hackatime and on each trust refresh, is kept in `hackatime_trust_history` (one row per stretch of an unchanged level, with when it was first read, `first_checked_at`, and its `checked_at` moved forward on each repeat; the admin API shows the newest 25 as Hackatime's `trust_logs`).

| Call | Scope | Notes |
|---|---|---|
| `GET /api/v1/authenticated/me` | `profile` | Hackatime's shape; `id` is the numeric `public_id`. Adds the `logbook` object (above) |
| `GET /api/v1/authenticated/projects` | `read` | Hackatime's shape (`name`, `total_seconds`, `most_recent_heartbeat`, `languages`, `archived`). Adds `credited_seconds`, `raw_seconds`, `repo_url`. Hidden projects are left out |
| `GET /api/v1/users/{id}/stats` | public if the profile is public, else `read` from that user | Below |
| `GET /api/v1/users/{id}/trust_factor` | public | `{"trust_level", "trust_value"}`, masked (above) |
| `GET /api/v1/users/{id}/heartbeats/spans` | as stats | Hackatime's shape; raw heartbeats |
| `GET /api/v1/users/{id}/projects`, `GET /api/v1/users/{id}/project/{name}`, `GET /api/v1/users/{id}/projects/details` | as stats | Hackatime's shapes (`stats_controller.rb`); counted time unless `raw=true`, with `credited_seconds` and `raw_seconds` added |
| `GET /api/v1/my/heartbeats` | `read`, or the user's API key | Hackatime's shape |
| `GET /api/v1/submissions` | `submissions` (client credentials) | The program's submissions, as in `GET /api/v1/me/apps/{id}/submissions` |
| `GET /api/v1/submissions/{id}` | `submissions` | One submission with its packet and decision |

"As stats": public when the profile is public, else a credential of that same user (above). A private profile read by anyone else: `403 {"error": "user has disabled public stats"}`.

### `GET /api/v1/authenticated/me`

```json
{"id": 100000001, "emails": ["orpheus@example.com"], "slack_id": null, "github_username": "orpheus-gh",
 "trust_factor": {"trust_level": "green", "trust_value": 2},
 "logbook": {"username": "orpheus", "hackatime_id": 4242, "trust_verified": true}}
```

- `emails` is the user's HCA email (the `profile` scope shares it, as on Hackatime). `slack_id` is always `null`. `github_username` is the GitHub username Hackatime reported when the user linked it, else `null`.
- The trust level is always masked: Logbook has no "verified confidential apps" (Hackatime shows those the raw level).
- `logbook.hackatime_id` is left out when the user hasn't linked Hackatime.

### `GET /api/v1/authenticated/projects`

`{"projects": [...]}`, largest `total_seconds` first. Parameters as Hackatime's `ProjectStatsQuery`: `start`/`start_date` (default: all time), `end`/`end_date` (default: now; unparsable values fall back to the default), `projects` (comma list), `include_archived=true`; plus `raw=true`. A project is listed when it has raw or counted time in the range. `most_recent_heartbeat` is the last heartbeat; for a project the agent credited without editor heartbeats it is the end of the last credited minute. `languages` are raw, alphabetical.

### `GET /api/v1/users/{id}/projects`, `/project/{name}`, `/projects/details`

- `projects`: `{"projects": ["name", ...]}`, names with raw or counted time in the discovery range (`since`/`start`/`start_date`, default the start of the UTC day 30 days ago; `until`/`until_date`/`end`/`end_date`, default now), archived included, sorted by name.
- `project/{name}`: one row (below), or `404 {"error": "found nuthin"}`.
- `projects/details`: `{"projects": [row, ...]}`, filtered by `projects` (comma list); archived projects left out.
- Rows, in Hackatime's key order: `name`, `total_seconds` (counted unless `raw=true`), `languages`, `repo_url` (or `null`), `total_heartbeats`, `first_heartbeat`, `last_heartbeat`, `most_recent_heartbeat` (`YYYY-MM-DDTHH:MM:SSZ`), `archived`, then `credited_seconds`, `raw_seconds`. Range: `start`/`start_date` (default a year ago) to `end`/`end_date` (default now).

### `GET /api/v1/users/{id}/heartbeats/spans`

`{"spans": [{"start_time", "end_time", "duration"}]}`, Unix seconds, from raw heartbeats exactly as Hackatime's `to_span`: a span ends where the next heartbeat is more than 120 s away, and every span but the last gets that 120 s tail. Parameters: `start_date`/`end_date` (as stats; `422` when unparsable), `project` (one name, or `project[]=a&project[]=b`), else `filter_by_project` (comma list).

### `GET /api/v1/my/heartbeats`

`{"start_time", "end_time", "total_seconds", "heartbeats": [...]}` plus `credited_seconds` and `raw_seconds`. `start_time`/`end_time` default to the start and end of today (UTC) and render as `2026-06-10T00:00:00.000Z`. Heartbeats are oldest first, in Hackatime's model shape (`id`, `user_id` = public id, `time` in Unix seconds, `entity`, `type`, `category`, `project`, …, `source_type` `direct_entry` or `wakapi_import` for imported history; empty text fields are `null`). `total_seconds` is counted time unless `raw=true`. Differences: at most 25,000 heartbeats are listed (Hackatime has no cap), with `logbook.notes` saying so when cut; an unparsable time is `422 {"error": "Invalid start_time"}` where Hackatime fails with a `500`.

### Caching

Responses about a range that ended before the request (`users/{id}/*` with an `end_date`/`end` in the past) carry `Cache-Control: private, max-age=300`; everything else carries `no-store`. `trust_factor` and error responses carry no `Cache-Control`.

### `GET /api/v1/users/{id}/stats`

`{id}`: a username or user id. Parameters as on Hackatime: `start_date`, `end_date`, `features` (`projects`, `languages`, …), `filter_by_project` (comma list), `filter_by_category`, `total_seconds=true`, `no_ai_coding`, `test_param`, `limit`; plus ours:

- `raw=true`: `total_seconds` (and every per-item `total_seconds`) is time at the keyboard instead of counted time.

Rules:
- Without `raw=true`, the top-level `total_seconds` and every project's `total_seconds` are counted (credited) time from `credited_project_minutes`. Counted time is kept per project only, so **languages, editors, operating systems, machines and categories are always time at the keyboard**, from heartbeats, with or without `raw=true`. `logbook.notes` says so whenever such a breakdown is in the response. `filter_by_category` and `no_ai_coding` therefore change only raw figures.
- `total_seconds=true` returns `{"total_seconds": N, "credited_seconds": N, "raw_seconds": N}`.
- Otherwise the Hackatime body `{"data": {...}, "trust_factor": {...}, "logbook": {...}}`, with `data.credited_seconds` and `data.raw_seconds` added, and `credited_seconds`/`raw_seconds` on each project.
- A private profile without a `read` token from that user: Hackatime's `403` body.

Details that follow Hackatime exactly (pinned by the contract goldens):
- `start_date`/`end_date`: dates (`2025-12-15`, midnight UTC), RFC 3339 times or `YYYY-MM-DD HH:MM[:SS]` (UTC). An offset may also be written without a colon (`+0530`) or after a space, and a trailing ` UTC` is accepted, so Ruby's `Time#to_s` (`2026-06-10 10:00:00 UTC`, `2026-06-10 10:00:00 +0000`), which Ruby clients send when they put a `Time` in a query, parses as on Hackatime. The same forms apply to every time parameter on the program API. Defaults: ten years ago and the end of today (UTC). Unparsable: `422 {"error": "Invalid start_date"}`. Bounds are truncated to whole seconds.
- `features`: a comma list; Hackatime builds only `languages` and `projects` (others are ignored). Absent means `languages`; present but empty means neither.
- `filter_by_project`: a comma list, or `filter_by_project[]=a&filter_by_project[]=b` (Rails splits an array on `,` elements; Stardance sends that). Blank or absent means no filter. A value of only commas (`filter_by_project=,`) is an empty filter that matches nothing, as Ruby's `",".split(",")` is `[]`: totals are `0`, `projects` is empty, and `features=projects` still adds `unique_total_seconds: 0`. The same holds for `filter_by_category` and for spans' `filter_by_project`.
- `test_param=true`: raw time leaves out the categories `browsing`, `meeting` and `communicating`. `no_ai_coding=true` also leaves out `ai coding` (with or without `test_param`): compared case-insensitively on the summary and with `test_param`, but exactly (`AI Coding` still counts) on `total_seconds=true` without `test_param`, as on Hackatime.
- `filter_by_category` applies only to `total_seconds=true` without `test_param`, as on Hackatime (the summary path ignores it).
- Raw time of a filtered request (`filter_by_project`, `filter_by_category`, `test_param` or `no_ai_coding`) is computed as Hackatime computes it: the heartbeats are filtered first, then each is credited its gap to the previous filtered heartbeat, at most 120 s (the first 0), over heartbeats with `start <= time < end`. So alpha at 09:00 and 09:02 with beta at 09:01 is 120 s for `filter_by_project=alpha`, not the 60 s the rollup gives alpha. With `test_param`, the total is boundary-aware as Hackatime's is: the latest filtered heartbeat before `start` starts the first gap, and heartbeats at `end` count. The breakdown rows of a filtered request share that one timeline (each heartbeat's gap goes to its own project and language). Each row keeps fractional seconds until it is summed, then is rounded once, half to even, as Hackatime rounds; the total is rounded once from the unrounded sum, so rows can differ from it by rounding (a second or so). Hackatime measures each row on that row's own heartbeats instead. Requests without a filter, and counted time always, read the rollups.
- `limit`: keep the first N rows of each breakdown; `0`, negative or absent means all.
- `data`: `username` (display name, else username), `user_id` (public id as a string), `is_coding_activity_visible`, `is_other_usage_visible`, `status: "ok"`, `start`, `end` (`YYYY-MM-DDTHH:MM:SSZ`), `range: "all_time"`, `human_readable_range: "All Time"`, `total_seconds`, `daily_average` (total divided by whole days in the range, integer), `human_readable_total` and `human_readable_daily_average` (`5h 10m 10s`, `""` for zero), then `languages` and/or `projects`, `unique_total_seconds` (when `features` mentions `projects` and `filter_by_project` is set), `streak` (the current streak from package `stats`: local days with at least 15 minutes).
- Breakdown rows: `name` (`Other` for an empty name), `total_seconds`, `text` (`5h 10m`), `hours`, `minutes`, `percent` (two decimals), `digital` (`HH:MM:SS`); languages add `color`, always Hackatime's default `#888888` (we don't ship GitHub's linguist colours); projects add `credited_seconds` and `raw_seconds`. Language rows and percentages are raw; project rows are counted (raw with `raw=true`), with percentages of the reported total, and include every project with raw or counted time.
- `unique_total_seconds`: without `raw=true`, the counted time of the filtered projects (already capped at 60 s per minute across projects, so nothing is counted twice); with `raw=true`, exactly Hackatime's `unique_heartbeat_seconds`: the filtered projects' `coding` heartbeats with `start <= time <= end`, in order, summing each gap to the previous one that is above 0 and at most 120 s, truncated to whole seconds (two heartbeats ten minutes apart are 0).

## Rate limits

Per token, or per IP for public calls: a burst of 600, refilled at 600 per minute. `/oauth/token` and `/oauth/revoke` share a budget of 60 per minute per client and caller network (IPv4 address or IPv6 `/64`): the client id is public, so keying on it alone would let anyone use up a program's budget. `/oauth/authorize`: 120 per minute per IP. `/api/v1/programs`: the public budget of 120 per minute per IP. Over the limit: `429` with `Retry-After` and `{"error": "too many requests"}`.

On the program API, a request whose credential verifies is limited by that credential (a bucket per token or API key); anything else, including a made-up token, by the client (one IPv4 address or IPv6 `/64`). One limiter covers all program API calls.
