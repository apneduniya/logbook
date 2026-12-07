# ADR 0024: Account integrity review and bans

**Status:** Accepted

## Context

Logbook accepts client-computed credited minutes, but the server replays the
agent's signed evidence when a submission is checked. Differences can expose
modified clients or ordinary corruption and implementation bugs. A mismatch
alone is not enough to ban someone automatically. Maker admins need a visible,
audited way to review the signal, identify an account by its Hack Club Slack ID,
and apply or remove an account restriction.

## Decision

- A server replay mismatch or signed-evidence/recount failure creates one
  integrity report in the maker Admin inbox. A report is keyed by submission;
  a later packet version reopens it. The report shows a short finding summary
  and does not reveal detailed detector rules.
- Reports never ban accounts automatically. An authorized maker admin reviews
  a report and enters a Slack ID and a human-written reason to ban. Admin-role
  accounts and configured maker-admin Slack IDs cannot be banned through this
  panel. Admins can dismiss a report with a note.
- Active restrictions are stored on the Logbook user account. Applying one
  revokes API keys, OAuth user tokens and unexchanged authorization codes. The
  server blocks restricted accounts' session-protected API calls and refuses
  their API keys and OAuth user tokens. The session-status and sign-out routes
  remain available so the web app can show the restriction notice and let the
  account holder sign out.
- After sign-in, the web app routes a restricted account to `/banned`. The
  notice shows the admin's reason and explains that Logbook no longer accepts
  activity from that account. It uses a red warning treatment inspired by
  Hackatime's signed-in ban notice. Only development builds support
  `/banned?preview=1` for local visual review; production ignores that preview.
- Unbanning clears the account restriction but does not restore revoked API
  keys, OAuth tokens, or authorization codes. The account holder must create
  new credentials or grant access again.
- Ban, unban, report dismissal and report-linked bans are written to the
  append-only audit log.

## Consequences

- Mismatch reports are review signals, not findings of misconduct. Admins
  should inspect context before restricting an account.
- The Slack ID must belong to a Logbook account; an unknown ID cannot be banned.
- Bans apply to Logbook activity and credentials, independently of a linked
  Hackatime trust-level ban.
