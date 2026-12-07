# 0022: A read-only admin API for Fraud Squad

- Status: accepted
- Date: 2026-11-25

## Context

Requirement 10 asks for hours "auditable by an external party". Fraud Squad and HQ audit hours after programs approve them, and their tools (Sidekick, Telescreen, Fallen, Ari) read Hackatime's admin API: `user/info`, `user/heartbeats` (paged, `has_more`), `user/projects`, `user/trust_logs` and a few searches (research, 19 Nov).

The strongest objection to client-side trackers is that their numbers are self-reported. The answer is that every counted minute can be traced to signed raw events, and Fraud Squad should be able to do that tracing themselves, not take our page's word for it.

## Decision

- **Who:** server-admin key users must have `role = 'admin'`, managed only through the server command line. A separate OAuth Fraud Squad path allows only app-approved Slack IDs to make read-only investigation calls; it does not grant the `admin` role or an admin key.
- **How:** admin keys are made only on the server's command line (`logbook-server admin key create <username> <name>`), printed once, stored as SHA-256 hashes, prefixed `lba_` so they can't be confused with user keys. `admin key list` and `admin key revoke` likewise. Requests use `Authorization: Bearer <key>`. A separate `fraud_review` OAuth token is user-granted after the app passes verification and its organization application is approved; the server rechecks the user's selected Slack ID for every request. Neither path uses a browser session or a user tracking API key as a credential.
- **Read-only in V1.** Nothing here changes a user's data. Logbook's own bans (ADR 0024) are a maker-admin panel action, not part of this API.
- **Every call is audited:** admin-key calls write `admin.read`; Fraud Squad OAuth calls write `fraud_api_reads` with the user, app, token, endpoint, parameters, subjects and status.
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
- Admin keys remain the most powerful credential we issue. They're hashed, revocable, separate from user keys, and every use is logged. The Fraud Squad OAuth path is scoped to read-only investigation, limited to selected Slack IDs, and independently audited.
- Write actions (for example marking a submission as fraudulent) are left for after the pilot, once Fraud Squad says what they need.
