# 0022: A read-only admin API for Fraud Squad

- Status: accepted
- Date: 2026-11-25
- Amended: 2026-12-08, accepted by the owner: Fraud Squad tokens (OAuth `fraud_review`) also read this API (below)

## Context

Requirement 10 asks for hours "auditable by an external party". Fraud Squad and HQ audit hours after programs approve them, and their tools (Sidekick, Telescreen, Fallen, Ari) read Hackatime's admin API: `user/info`, `user/heartbeats` (paged, `has_more`), `user/projects`, `user/trust_logs` and a few searches (research, 19 Nov).

The strongest objection to client-side trackers is that their numbers are self-reported. The answer is that every counted minute can be traced to signed raw events, and Fraud Squad should be able to do that tracing themselves, not take our page's word for it.

## Decision

- **Who:** two credentials.
  - Admin keys, for users with `role = 'admin'`. The role is set only from the server's command line (`logbook-server admin grant <username>` / `revoke`), never through the API. In V1 that's us and whoever HQ names.
  - Since the amendment, Fraud Squad tokens: user OAuth tokens with `fraud_review` (ADR 0021), held by a program's backend. The investigator must be on the app's roster, approved by a maker admin who isn't involved, still be a member of the app, and have consented themselves. Such a token doesn't make anyone an admin or create an admin key.
- **How:** admin keys are made only on the server's command line (`logbook-server admin key create <username> <name>`), printed once, stored as SHA-256 hashes, prefixed `lba_` so they can't be confused with user keys. `admin key list` and `admin key revoke` likewise. Requests use `Authorization: Bearer <key>`, or `Bearer lbo_…` for a Fraud Squad token, whose app verification, scope, roster and the investigator's membership are checked on every request. Neither a browser session nor a user API key is ever accepted here as a credential, and neither can create an admin key.
- **Read-only.** Nothing here changes a user's data. Logbook's own account bans (ADR 0024) are applied in the maker Admin panel, not through this API.
- **Every call is audited** before anything is answered: an admin key's call writes `admin.read` rows; a Fraud Squad token's writes a `fraud_api_reads` row (investigator, app, token, endpoint, parameters, subjects, status, and flags for anything the caps cut) and a `fraud_squad.read` row about each user it read, so `user/audit_log` lists both kinds. Parameters are capped the same way for both, the API's own parameters first.
- **Endpoints** under `/api/admin/v1/` (shapes in `docs/api/admin.md`). Where Hackatime has the same call, the path, paging and field names match it, so Fraud Squad tools can point at us:
  - Hackatime's own calls, with its methods, parameters and envelopes: `user/info`, `user/info_batch`, `user/heartbeats`, `user/projects`, `user/trust_logs`, `user/get_user_by_email`, `user/search_fuzzy`. Fields we can't fill are `null`; our additions sit under a `logbook` key;
  - `user/devices`: devices, their evidence chains (days sealed, gaps, any conflicting upload refused);
  - `user/minutes`: credited minutes with label, cuts, flags, rules version and key, paged;
  - `user/submissions` and `submissions/{id}`: every submission with its verification and decisions;
  - `submissions/{id}/evidence`: the revealed raw rows of a submission, decoded, with each row's block and bucket;
  - `submissions/{id}/bundle`: everything needed to check a submission offline with `logbook verify` (ADR 0020): the parts as uploaded, the signed evidence records of the devices, their public keys, the frozen minutes and capped seconds, and the frozen cap inputs (every credited row of the user, any project or device, for the submitted minutes), all from the one snapshot taken at submission;
  - `user/audit_log`.
- **What admins can see that reviewers can't:** raw heartbeats (file paths included) and the revealed rows of other projects inside a submission's replay windows. The privacy page says so.

## Consequences

- Fraud Squad can rebuild any counted minute from the evidence itself, and see every case where the server's re-check disagreed with a device.
- Admin keys remain the most powerful credential we issue. They're hashed, revocable, separate from user keys, and every use is logged.
- The amendment reverses one rule of the original decision: that nothing a browser session can do leads to this API ("a stolen session gets nothing here"). A maker admin's session now approves a roster, and the roster's consent gives a program's backend a token that reads any user, raw heartbeats with file paths included, for up to a year. The owner accepted this on 2026-12-08 with these limits: a verified app, an uninvolved maker admin's approval, each investigator's current membership and own consent, read-only access, every read audited and listed in the read user's audit log, and revocation by the owner (removing a member) or by a maker admin (the app's Fraud Squad access, or its verification). A ban ends the investigator's tokens too.
- Write actions (for example marking a submission as fraudulent) are left for after the pilot, once Fraud Squad says what they need.
