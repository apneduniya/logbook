# 0024: Account integrity review and bans

- Status: accepted by the owner on 2026-12-08
- Date: 2026-12-06
- Amends: ADR 0021 ("Logbook doesn't run its own ban list in V1") and ADR 0022 ("Bans stay in Hackatime"); the PRD's risk "Identity and bans"

## Context

Logbook accepts client-computed credited minutes, and the server replays the agent's signed evidence when a submission is checked. A difference can come from a modified client, but also from corruption or a bug. A mismatch alone isn't enough to ban someone. Maker admins need a visible, audited way to review the signal, name the account, and apply or lift a restriction.

Until now Logbook relied on Hackatime trust levels alone and kept no ban list of its own. A modified Logbook client is Logbook's problem to act on: Hackatime can't see it.

## Decision

- **Reports.** When the server's check finds a part that doesn't match its device's signed records, or a ready packet with minutes the replay counts differently, it opens one integrity report about the submission in the maker Admin panel. A report is keyed by submission; checking the same packet version again never opens a second one or reopens a closed one, and a new packet version (a part added) that still mismatches reopens it. A report about an account that is already banned is stored closed, as the ban closed its other reports. The panel shows each report with its evidence next to the ban action: the submission, the minutes that came out differently (what the device said and what the server got), the reason a failed check gave, and the submission's review link, which shows the rest as program reviewers see it. What exactly failed, with its hashes and keys, stays in the server's log.
- **Not every failure is the submitter's.** A recount of the cap or the packet runs on rows, capped seconds and cap inputs the server froze itself. When it fails, the submission fails, but the server logs it at error level for operators and opens no report.
- **Reports never ban by themselves.** A maker admin reviews a report and bans with a human-written reason, or dismisses it with a note. Maker admins can't be banned here, so a report about one is the only signal the others get: its subject can't dismiss it, and another maker admin decides. Maker admins are accounts with the `admin` role, which only the server's command line grants, and accounts whose linked Slack ID is in `LOGBOOK_ADMIN_PANEL_SLACK_IDS`.
- **Naming the account.** A ban names the account by Logbook username, by linked Slack ID, or by an open report, whose account it then is. Most accounts have no stored Slack ID until they sign in through Hack Club Auth again, and agent-only accounts never do, so a report or a username must be enough. An unban names the account by username or Slack ID. Accounts with the `admin` role and configured maker admins can't be banned here, however they are named.
- **What a ban does.** It is stored on the account. In one transaction, with the account's row locked before anything else of it, it revokes the account's API keys and OAuth grants, burns its unused authorization codes, revokes its OAuth user tokens, and closes every open report about the account with the ban's reason. A ban named by a report is refused if that report was dismissed meanwhile. The server then refuses the account's API keys and OAuth user tokens, and its session reaches only the session-status and sign-out routes, so the web app can show the notice and let the holder sign out. After sign-in, the web app routes a banned account to `/banned`, which shows the reason; only development builds honour `/banned?preview=1`.
- **Pending hours.** While the account is banned, approving or adjusting its submissions is refused with the same generic eligibility message as the Hackatime checks, and rejecting stays allowed. Programs aren't told why: the program inbox and `trust_factor` don't show Logbook bans, so anonymous review (ADR 0023) stays anonymous.
- **Apps the account owns keep working.** A ban is about the account's own activity and credentials. A program app serves other participants, so banning its owner doesn't revoke the app's client-credentials tokens or its users' grants. To stop an app, a maker admin rejects it or revokes its verification in the same panel (docs/api/programs.md), which revokes everything issued through it, and it gets no new user tokens until a maker admin verifies it, however its owner edits it or asks again.
- **Unbanning** lifts the restriction but restores none of the revoked keys, grants, codes or tokens. The account holder makes new API keys and allows their apps again.
- Bans, unbans and dismissals are written to the append-only audit log (`user.ban`, `user.unban`, `integrity_report.dismiss`). Every action in the panel asks once before it acts, and a ban asks for its reason.

## Consequences

- Logbook is now a second ban authority beside Hackatime, for evidence only Logbook can see. HQ hasn't agreed to it yet; the PRD lists that as a risk to settle before the pilot.
- Reports are review signals, not findings of misconduct. Admins look at the context before restricting an account, and recount failures never reach them.
- An account can be banned from its report even if it never linked Slack.
- Bans apply to Logbook activity and credentials, independently of a linked Hackatime account's trust level, and don't reach the programs an account owns.
- The routes, bodies and errors are in docs/api/submissions.md ("Integrity reports and bans").
