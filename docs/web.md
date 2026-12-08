# Web UI

The browser app at `https://logbook.boogles.dev`. Code: `web/`. Design: `web/DESIGN.md`, the slate look the owner accepted on 2026-12-08. Hosting and origins: ADR 0011.

## Stack

- SvelteKit 3 with Svelte 5 runes, TypeScript (strict), Tailwind 4. Built with Bun.
- `@sveltejs/adapter-static` with an `index.html` fallback. Every route is client-rendered (`ssr = false` in the root layout). The build is plain files on Cloudflare Pages (ADR 0018), with no functions and nothing billable.
- One build-time setting: `LOGBOOK_API_URL`, the API origin (`https://api.logbook.boogles.dev`). It must be `https://`, or `http://localhost` / `127.0.0.1` for development.
- Fonts are self-hosted, so no third-party font requests:
  - Geist for UI text;
  - Geist Mono for numbers and labels;
  - Departure Mono (SIL OFL) for page titles and a few marks.
- `marked` and `DOMPurify` render the editor guides ("Docs" below). There is no other UI framework.

## Talking to the API

- Every call goes to `LOGBOOK_API_URL` with `credentials: 'include'`, so the browser sends the host-only `logbook_session` cookie of the API domain (same site, ADR 0011).
- `GET /api/v1/session` runs once on load and decides signed-in or signed-out. Its `csrf_token` is kept in memory only, never in storage, and sent as `X-CSRF-Token` on every `POST`, `PATCH` and `DELETE`.
- **Sign in** and **link Hackatime** are full-page navigations to `/auth/login?next=<path>` and `/auth/hackatime/link`, never `fetch`. Sign out is `DELETE /api/v1/session` with the CSRF header. `POST /auth/logout` can't be called cross-origin, because CORS covers `/api/` only.
- **Errors:**
  - A `401` from any `/api/v1/me` call means the session ended: the app clears its user and shows the signed-out home.
  - A `429` shows "too many requests, try again in N s" from `Retry-After`.
  - Any other error shows the server's `{"error"}` message in the panel that asked. Nothing fails silently.
- **Live:** `EventSource` on `/api/v1/me/live` (with credentials) while the tab is visible, closed when hidden. Each `minutes` event refetches what the page shows, at most once every 5 seconds. Home reuses summaries that end before today, and the project list, for 5 minutes, so a refresh asks only for today, the summary ending today and the current week. A first load of All Time asks for today, each year since 2024, the project list and the current week, plus at most 11 summaries for the past weeks: one per past week with time, or one per project active in them when that is fewer.

## Pages

| Path | Who | Shows | API |
|---|---|---|---|
| `/` signed out | anyone | What Logbook does (philosophy, features, editors, setup, FAQ); "Start tracking", which signs in with Hack Club; an example dashboard of a made-up account, labelled as an example | none |
| `/` signed in | user | The dashboard, for every account: Total time ("Words" below); a filter menu (date range, project, language, OS, editor, category); project durations; language, editor, OS and category pies; the project timeline (12 weeks); the coding streak; the coding rhythm. The range is All Time (the default: from the first day with data, at most back to 1 January 2024, where Logbook's history starts), the last 7 or 30 days, or the last year. Until the first device registers, an "Install the agent" panel with the install command | `GET /api/v1/me/today`, `GET /api/v1/me/summary` (All Time: one per calendar year; the timeline: the current week, then one per past week with time or one per project active in those weeks, whichever is fewer, and one for the past weeks when the range doesn't cover them), `GET /api/v1/me/projects`, `GET /api/v1/me/devices`, `POST /api/v1/api_keys`, live |
| `/docs`, `/docs/[section]` | anyone | Logbook's own docs ("Docs" below): an overview (quick start, how counting works), getting started, configuration, OAuth with the reviewer, program and Fraud Squad guides, and troubleshooting. Short, and linking to the full docs site | none |
| `/docs/editors/[slug]` | anyone | One of 73 editor setup guides, adapted from Hackatime's, with a searchable list of them | none |
| `/projects` | user | All projects as cards: tracked time (counted plus agent alone) and keyboard time, last active, hidden or archived | `GET /api/v1/me/projects` |
| `/projects/[name]` | user | One project: tracked, counted ("human"), agent-alone ("AI") and keyboard time; the all-time keyboard total split into Hackatime-imported and Logbook-tracked seconds; the last 30 days by day, languages; "Submit these hours" ("Submissions" below); settings (GitHub repo, hidden, archived) | `GET /api/v1/me/projects/{name}`, `GET /api/v1/me/summary?project=`, `GET /api/v1/programs`, `POST /api/v1/me/submission-grants` and the local agent's status and submission routes, `PATCH` |
| `/u/[username]` | public | Public profile: totals, top projects, languages; live while open | `GET /api/v1/users/{username}/profile`, public live |
| `/settings` | user | Appearance (palette and mode, saved in this browser); profile (Slack ID, display name, time zone, public or private); install keys (`#install`); computers (`#devices`); Hackatime link; apps with access (`#apps`); sign out | session, profile, api_keys, devices, hackatime, grants |
| `/submissions` | user | Their submissions ("Submissions" below): project, dates, program, status, counted hours, evidence counts, decision; filter All · Verifying · Undecided · Decided; copy the review link; withdraw before a decision | `GET /api/v1/me/submissions`, `DELETE /api/v1/me/submissions/{id}` |
| `/r/[token]` | anyone with the link | Anonymous review: headline time, evidence, cuts and flags, day strips and commits, AI sessions, mismatches, the submitter's earlier submissions of the project to this program and only a count of those to other programs (the review API's `prior_submissions` and `prior_submissions_elsewhere`, [submissions.md](api/submissions.md)), justification, and decision. No submitter identity or Hackatime trust data. Program members also get approve / adjust / reject and the submitter check. `noindex` | `GET /api/v1/review/{token}`, `POST …/decision`, `POST …/submitter-check`, `GET /api/v1/me/apps` (signed in) |
| `/apps` | user | The apps they own or review for, each with how many submissions wait for review; "Register an app". My OAuth Apps in the sidebar | `GET /api/v1/me/apps`, `GET …/{id}/submissions?status=ready&decision=none` per app |
| `/apps/new` | user | Register an app: name (the program ID is made from it and can't change), homepage, redirect URIs (1–5), `profile` and optional `read` scopes, takes submissions or not, confidential or public client | `POST /api/v1/me/apps` |
| `/apps/[id]` | members | The app as a record ("Apps" below): facts, its verification, credentials (client id, the secret shown once after register or rotate), the inbox, reviewers; owners also ask for verification, edit, rotate, add and remove reviewers, apply for Fraud Squad access, and delete | `GET`/`PATCH`/`DELETE /api/v1/me/apps/{id}`, `POST …/secret`, `POST …/verification-request`, `…/members`, `…/submissions`, `…/fraud-application` |
| `/apps/review` | maker admins: role `admin`, or a linked Slack ID in `LOGBOOK_ADMIN_PANEL_SLACK_IDS` | The Admin panel (ADR 0024): the integrity inbox (reports from server re-checks, to ban from or dismiss), a ban by username or Slack ID, the active bans to lift, OAuth app verification, verified apps whose verification or Fraud Squad access can be revoked, and Fraud Squad applications. Every action asks once inline before it acts; a ban, a dismissal and a revocation ask for their reason. Decisions do not grant investigator scope or roster membership to the admin | `GET /api/v1/review/integrity-reports`, `POST …/{id}/dismiss`, `GET /api/v1/review/bans`, `POST /api/v1/review/users/ban` and `…/unban`, `GET`/`POST /api/v1/review/oauth-apps` (`?status=verified` for the verified apps; `…/{id}/revoke-verification` and `…/{id}/revoke-fraud-access`), `GET`/`POST /api/v1/review/fraud-applications`; decisions use the `/decision` subroute |
| `/oauth/authorize` | user | Consent ("Consent" below): the app, its owner, what each requested scope lets it read, where you go back to; Allow / Deny. Unverified apps can request only `profile`; `fraud_review` appears only after separate approval. `noindex` | `GET`/`POST /api/v1/oauth/requests/{id}` |
| `/banned` | a banned account | The ban notice with the maker admin's reason, and Sign out. While banned, every other page sends the account here; anyone who isn't banned is sent home. `/banned?preview=1` shows the notice in development builds only | `GET`/`DELETE /api/v1/session` |

**Navigation.** The signed-in sidebar (`Header.svelte`, sections in `#lib/sections.ts`) links Home, Projects, Submissions, Docs, Settings, Admin (maker admins only) and My OAuth Apps; the current one is filled. The photo and name at the top open the user's public profile; the agent's state and Logout are at the bottom. From 721 to 900 px it is a rail of icons, and under 721 px a top bar with the sections in a scrolling row. `/docs` has its own shell instead, and the consent page and `/banned` only the wordmark.

## Submissions

Submitting runs in the local agent (`logbook submit`, [docs/agent/submit.md](agent/submit.md)), because only the computer holding the signed log can build the evidence. The project page can also start it through the running agent ([From the website](agent/submit.md#from-the-website)); the API key and the evidence stay on that computer.

- **"Submit these hours"** on `/projects/[name]` defaults to the 30 UTC days ending yesterday. The user can change the range and choose a public program (if the list fails, the page takes a program's short name). The `logbook submit` command for that range is always shown, to copy. If there are no credited minutes, the page explains that AI activity is shown separately and only credited minutes can be submitted.
- **In this browser:** when the agent on this computer lists `browser_submit` in its status (v0.3.0 and later), the page offers "Preview submission". For each step it gets a single-use grant from the server (`POST /api/v1/me/submission-grants`, [submission-grants.md](api/submission-grants.md)), then calls `POST /local/v1/submissions/preview` or `/confirm` on `http://127.0.0.1:47231`, which the build CSP allows. The agent lists what it will send; nothing uploads until the user confirms, and the upload is exactly what was previewed. The review link that comes back is copied (Copy link), never printed, next to a link to Submissions. Otherwise the page says why not: the agent can't take submissions from this website (it is older than v0.3.0, not signed in, or paired with another server; `logbook status` shows its version and, from v0.3.0, the reason), it isn't running, the browser blocked local network access, or this is Safari, which can't reach the agent from a website. None of these tells anyone to reinstall, so they hold before v0.3.0 is released too. The page reads the agent's status by itself only when the browser already allows local network access; otherwise the user first clicks "Use the agent on this computer". See [the local API](agent/core.md#loopback-api).
- **`/submissions`** is a run list (`SubmissionRow`): a status glyph, the project over its dates and program, counted hours with their evidence, the decision stamp or status word, then **Copy link** and **Withdraw**. A row with a review link opens its review page.
  - The filter (`Segmented`, with counts): All; Verifying; Undecided (re-checked, no decision yet); Decided. Failed and withdrawn submissions show under All only.
  - Copy link is offered while the link works and there is something to review (not on failed or withdrawn submissions). The link is copied, never printed.
  - Withdraw asks once inline ("Withdraw it? The link stops working.") and is offered until there is a decision, failed submissions included, since withdrawing deletes the rows they uploaded. A `409` (decided meanwhile) shows the server's sentence by the row.
  - A failed row shows the server's `error` under it.
  - While any submission is verifying, the page asks again every 10 s and reloads when the set of verifying submissions changes.
  - Empty: `( NO SUBMISSIONS YET )` and a link to projects, where a submission can be prepared.
- **Settings → Apps with access** (`#apps`, so the consent page can link to it): "You've given 2 apps access.", then one row per grant with the app's identicon (seeded by its slug), name, owner, what it reads ("profile and activity", from its scopes) and since when, and Revoke, which asks once. Revoking stops the app's tokens at once. With none, one sentence says when apps appear here.

## Review page

`/r/[token]` is public: the token is the credential, so it works signed out (with the public header) and signed in (with the sidebar). It reads like an audited timesheet, top to bottom: SUBMISSION (project, dates, program, version, rules, devices, how long raw logs are kept), HOURS (counted, at the keyboard and the one-third AI rule, in programs' one-decimal hours, then the evidence sentence with a `VERIFIED` tag or `2 DIFFER · 1,234 UNBACKED` linking to the list), MADE OF, EARLIER SUBMISSIONS (the submitter's earlier ones of this project to this program, from the review API's `prior_submissions`: dates, outcome and counted time, without submitter or reviewer identity, then how many went to other programs; shown only when the server sends the history), CUTS AND FLAGS, DAYS, AI SESSIONS and NOT VERIFIED. The page does not show the submitter's identity or Hackatime account/trust information. On desktop, the side rail holds JUSTIFICATION, DECISION and, for program members, SUBMITTER: the submitter check, which asks whether the submission is a given Logbook username's or Slack ID's and shows only yes or no. Its failures, a `401` included, show in the panel and never sign the member out.

- **Times are UTC** everywhere on the page, and say so: the packet's days and strips are UTC days, and reviewers sit in many time zones.
- **States:**
  - `202` verifying: one panel with the meta and a `( VERIFYING )` spinner (the one use of the accent here, because it is live). The page asks again every 10 s and reloads when it's done.
  - `404` and `410` (withdrawn): a plain sentence each.
  - `failed`: a sentence for reviewers. The submitter, and only them, also sees the reason, read from `GET /api/v1/me/submissions/{id}`.
- **Who may decide.** The review endpoint doesn't say. Signed in, the page reads `GET /api/v1/me/apps` and treats the viewer as a member when one of their apps has the submission's program slug. The submitter is never a member here, even if they are one, because the server refuses their decision. The server checks membership again on every decision, so this only decides which controls to show.
- **Deciding.** Each control asks once, inline:
  - Approve takes no reason, because the API refuses one.
  - Adjust takes hours (decimal, below the counted time) and a reason.
  - Reject takes a reason.

  Reasons are 1–500 characters; the fields are checked on submit. Every decision sends the `version` the page read. A `409` for a newer version says "checked again since you read it" and offers Reload. Other `403`/`409` answers (not a member or current eligibility checks prevent approval) show the server's generic message by the control. Hackatime account and trust details stay private; Logbook checks eligibility on the server. A `401` doesn't sign the app out or leave the page: the reason stays and a "Sign in again" button appears (`Api.decide`, and the membership read, pass `keepSession`). After a decision, members can record a new one; the newest counts.
- **Phones:** one column. For members the decision moves up under the hours.
- **The token is never printed.** It isn't in the title or any link the page renders. The justification is copied in full but shown with its link masked (`/r/AbCd••••`). The page sets `<meta name="robots" content="noindex">` and `<meta name="referrer" content="no-referrer">`, and `static/_headers` sends `X-Robots-Tag: noindex` and `Referrer-Policy: no-referrer` for `/r/*`. Commit links go to GitHub only, checked again in the browser.
- **Sign-in from a review link** passes `/r/<token>` as `next` to `/auth/login`. That is first-party (the API stores it with the login state and logs paths without query strings), and it's the only way back to the link after signing in.

## Apps

An app is also a program (docs/api/programs.md). `/apps/[id]` is a record page, after Linear's app page: what the app is, apart from how it authenticates.

New apps start unverified: people can grant them only `profile`, and they can't take submissions. The owner registers `profile` and optional `read` and asks for verification on the app's page; a maker admin verifies or rejects it in the Admin panel (`/apps/review`), and can take a verification back later. Changing the name, homepage or redirect URIs sends the app back to unverified and ends every grant and token it holds, Fraud Squad access included; turning submissions on or off doesn't. Fraud Squad access is a separate application: an organization, a purpose and the investigators' Slack IDs, which a maker admin approves only for a verified app and only when every ID belongs to a current member. Each investigator must still consent to the app's `fraud_review` scope; that token gives audited, read-only investigation API access. Maker admins can't decide on apps or applications they are part of, and deciding adds nobody to a roster. Details: [programs.md](api/programs.md#oauth-app-verification-and-fraud-squad-requests).

- **Layout:** the title line (the slug's identicon, the name, who made it and your role), then FACTS (program ID, homepage, redirect URIs, whether it takes submissions, client type, verification) beside CREDENTIALS on the 8/4 grid, the INBOX across the page, then REVIEWERS, the owner's FRAUD SQUAD ACCESS and DELETE APP. On phones it is one column; reviewers get the inbox first, because it is what they come for.
- **Owner-only actions are hidden** for reviewers, not disabled: Edit, Rotate secret, adding and removing reviewers, Delete app. The API refuses them anyway (`403`).
- **The form** (register and edit) uses the Settings `.row` layout. The program ID (the slug) is made from the name as it is typed and can't be edited; it is the stable identifier participants choose when submitting to the program. Redirect URIs are 1–5 fields with "Add another"; blank fields are dropped. Fields are checked on submit and once left, with the API's rules (`#lib/apps.ts`, unit-tested): `https://`, or `http://` only on `localhost` and `127.0.0.1`, no user info, fragment or spaces. The server's answers get plain sentences (a taken program ID goes under the name). The program ID, client type and scopes can't change after register, so the edit form leaves the first two out and shows the scopes fixed.
- **The client secret** is shown once, masked until "Show" (`CopyField`), right after register or rotate, with "Copy it now. Logbook keeps only a hash, so it can't be shown again." The register page hands it to the app's page in memory (`#lib/secret.ts`): the first read takes it, so a reload or a later visit shows only "Set <date> UTC". Rotate, Remove and Delete ask once inline (`ConfirmButton`).
- **The inbox** lists anonymous `SubmissionRow`s without a submitter column. A `Segmented` filter picks To review (ready with no decision yet; the default), Verifying, Approved, Adjusted, Rejected or All, 100 at a time with "Show 100 more". Each row opens its review page; "Copy link" copies the review link for the program's tracker, which is never printed; "Check" opens the submitter check under the row, one row at a time. It loads by itself, so a filter change doesn't reload the page, and it has loading, empty (per filter) and error states.
- **Fraud Squad access** is an owner-only panel on the app page. It takes the organization, the purpose and the investigators' Slack IDs, and sends them for maker-admin review. The owner asks each member for the Slack ID their Settings show: the member list shows nobody's Slack ID but your own. After a decision, owners can edit and send an updated request; pending requests are locked, and an approved roster stays active until an update is approved.
- **Navigation:** My OAuth Apps in the sidebar; the Admin panel is Admin, for maker admins.
- Loads depend on `logbook:apps` (`APPS` in `#lib/apps.ts`), not `ME`, so live minute events don't reset a form being typed.

## Consent

`/oauth/authorize` is where the API's `GET /oauth/authorize` sends the browser. The page has only the wordmark in its header (`PublicHeader bare`), signed in or not, so the choice is the only thing on it.

- **The sheet** (about 520 px, centred): the app's identicon → yours, "**Stardance** by fiona-hackworth wants to:", one row per scope with the server's own description, "Either way, you go back to `stardance.example`" (both answers redirect there), then **Allow** (solid ink, the second primary) and Deny (secondary, the same height). Under it: who you're signed in as, "A maker admin checks an app before it can read your activity, but only allow apps you trust", and where to remove access (Settings → Apps with access, `/settings#apps`). The panel's meta is when the request expires, in your time zone.
- **States:**
  - `?error=invalid_client` or `invalid_redirect_uri`: "This app's link is broken. Tell the program." and why, with no buttons and no redirect.
  - No `?request=`: a sentence, no buttons.
  - Signed out: "Sign in with Hack Club", which comes straight back to this address (the request id travels in `next`, first-party).
  - `already_granted`: approved without asking; the page says so while it leaves.
  - `404` (unknown, expired, answered, someone else's), on load or on answering: "This request has ended", with no buttons.
- **Leaving:** Allow and Deny post `{approve}`, then set `window.location` to the returned `redirect`, but only after checking it is `http(s)` with the request's own redirect URI's origin and path (`safeRedirect`). Anything else shows a sentence and goes nowhere.

## Docs

`/docs` is public and leaves the app shell for its own (`DocsShell`): a top bar with the wordmark and a search of the editor guides, a rail of sections and guides, the article, and a rail with "On this page", Edit on GitHub and Copy as Markdown. The owner decided on 2026-12-08 to keep these docs in the app and short, linking to the full docs site (`https://docs.logbook.boogles.dev`) where it says more.

- **Sections** (`/docs/[section]`): the overview (quick start, how counting works under rules v2 and v1, sources), getting started, configuration, OAuth with the guides for reviewers, programs and Fraud Squad, and troubleshooting. Their text is in `#lib/docs/pages.ts`. They link the docs site pages listed in `pages.spec.ts`, and the repository's docs for the rest. The site is built from the `docs/site` branch, which still describes the previous release until it is updated ([deploy.md](deploy.md), step 7), so a page that links it says, under its intro, that the site can describe the previous release for a while and that the page is current where they differ.
- **Editor guides** (`/docs/editors/[slug]`): Hackatime's 73 editor guides at commit `bc3ba23` (MIT), adapted for Logbook in the source files (`src/lib/docs/hackatime/README.md` says how). Setup steps install the Logbook agent and show `~/.wakatime.cfg` exactly as the installer writes it; no guide points `api_url` or a key at Hackatime. Guides for editors whose plugins can't reach the agent say so. Credits to plugin authors are kept as written. `render-hackatime-guide.ts` turns the MDX into Markdown without changing words; `marked` renders it and DOMPurify sanitizes the HTML. Screenshots are served from `static/hackatime-docs` and come in light and dark pairs; CSS shows the one matching `data-color-mode`. A test renders every guide and checks all of this.

## Shared components

In `web/src/lib/components`, each with a header comment listing its props:

- `MinuteStrip`: a stretch of minutes in the packet's alphabet. It has commit ticks with a hover, focus or tap detail and a hidden table of runs. It also draws the signed-out home's example hour.
- `CopyField`: a value and a Copy button, with an optional masked value and Show (one-time secrets), a fixed `display` (review links) and prose wrapping.
- `DecisionStamp`: the inverted-ink verdict.
- `ReasonConfirm`: ConfirmButton with a reason and optional hours.
- `SubmissionRow` and `SubmissionListHead`: the run-list row for `/submissions` and an app's inbox.
- `SubmissionSubmitterCheck`: the submitter check, on the review page's rail and under an inbox row.

The pure logic behind them is unit-tested: `#lib/strip.ts` (runs), `#lib/review.ts` (packet to view model, who is viewing, decision errors, the earlier submissions, the submitter check's question, answer and errors), `#lib/reason.ts` (field checks) and `#lib/submissions.ts` (row words).

## Words

These match the API's kinds of time (ADR 0014, [docs/api/stats.md](api/stats.md)):

- **Counted** is credited time from the agent (`credited_*`).
- **At the keyboard** is raw time from editor heartbeats (`seconds`, `total_seconds`).
- **Agent alone** and **idle** are the agent's `agent` and `idle` minutes (`credited_labels`).
- **Imported** is Hackatime history: a project's `hackatime_seconds`, the minutes that only imported heartbeats reach. It never includes a minute Logbook received a heartbeat for.

**Total time** on Home is counted time plus agent-alone time, each minute once, and on All Time imported time as well. "Today, you've logged" is the same sum for today, without the import. A cut minute keeps its `you` label but counts 0, so these read `credited_seconds`, not the labels. Accepted by the owner on 2026-12-08.

When `credited_*` is `null` (no device ever registered), nothing is counted yet:

- Total time and "you've logged" are time at the keyboard, which already includes any imported history, so nothing raw is called counted.
- Home shows an "Install the agent" panel above the dashboard, with the install command. It waits for the agent's first upload, then the home reloads without it.
- The streak counts days with 15 minutes at the keyboard, so it shows without a device too.

## Known limits

- **Total time on All Time can count a minute twice:** a minute an agent labelled `agent` from AI events alone, while another editor's heartbeats for it reached Logbook only through the Hackatime import, is both agent-alone and imported time ([stats.md](api/stats.md#projects)).
- **All Time starts on 1 January 2024 at the earliest,** where the Hackatime import and agent minutes start. Heartbeats dated earlier, which only a backdated upload can make, don't show. An exact start would need the server's date of first activity.
- **Home keeps two layout bugs from the dashboard it was ported from,** for parity:
  - The timeline's week labels overlap at 390 px.
  - At 1280 px, "Operating systems" wraps and the Categories legend's duration is clipped.

## Security (threat-model delta)

- **XSS:** Svelte escapes all text. The one `{@html}` is the editor guide page (`/docs/editors/[slug]`): its Markdown is bundled with the app, never from users or the API, and its HTML goes through DOMPurify first.
  - Project names, display names and repo URLs come from users and are rendered as text only.
  - Links to repos are built only from the `https://github.com/<owner>/<repo>` form the API enforces, and only rendered after the app checks they start with `https://github.com/`.
- **CSP:** SvelteKit writes it into each page as a `<meta>` tag at build time (`vite.config.ts`):
  - `default-src 'self'`; `script-src 'self'` and the hashes of SvelteKit's inline boot script; `style-src 'self' 'unsafe-inline'` (Svelte's `style:` directives); `font-src 'self'`; `base-uri 'none'`; `object-src 'none'`;
  - `img-src 'self' data: https://cachet.dunkirk.sh https://avatars.slack-edge.com`: the signed-in user's Slack photo, loaded by Slack ID from Cachet, which redirects to Slack's CDN ("Third parties" below);
  - `connect-src 'self'`, the API origin and the local agent (`http://127.0.0.1:47231`, `http://localhost:47231`), for submitting from the project page;
  - `form-action 'self'` and the API origin.
- **Headers:** `static/_headers` adds what a meta tag can't (Cloudflare Pages): `frame-ancestors 'none'` and `X-Frame-Options: DENY`, `Strict-Transport-Security`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Content-Type-Options: nosniff`, and `Permissions-Policy` off for camera, microphone and geolocation.
- **API keys:** a new key is shown once, held only in component state, and gone on navigation. It is never written to storage or the URL. The install command shows the key masked until "Show" is pressed, and "Copy" copies the full command.
- **Redirects:** the `next` path sent to `/auth/login` is the current path only. The API validates it again.
- **Review tokens and secrets:** a review link is copied, never printed in full (lists copy it; the review page masks it inside the justification). A client secret is shown only once, masked until "Show", right after create or rotate. It goes from the register page to the app's page in memory only (`#lib/secret.ts`), never in storage, history state or the URL.
- **Consent:** the browser is sent only to an `http(s)` redirect with the request's own redirect URI's origin and path. `static/_headers` sends `X-Robots-Tag: noindex` for `/oauth/*`.
- **Third parties:** no analytics, third-party scripts or fonts. The one third party is Cachet (`cachet.dunkirk.sh`, a Hack Club community service), which serves the signed-in user's Slack photo in the sidebar: its URL carries their Slack ID, so Cachet sees the Slack ID and the viewer's IP address. It redirects to `avatars.slack-edge.com`. Without a Slack ID, or if it fails, the sidebar shows the identicon and nothing is requested. The in-app privacy docs say this. Accepted with the look on 2026-12-08.
