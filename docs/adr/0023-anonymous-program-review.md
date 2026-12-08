# 0023: Anonymous program review, separate from Fraud Squad

- Status: accepted by the owner on 2026-12-08
- Date: 2026-12-06
- Amends: ADR 0020 ("The review link", "Decisions")

## Context

Program reviewers need enough evidence to decide whether submitted project hours meet their program's rules. They don't need the submitter's Logbook identity, Hackatime account ID, Hackatime link state or trust status. The review URL is a bearer link that gets copied into a YSWS form, Airtable or a staff channel, so anything in its response is visible to anyone who receives the link.

A program still has to know that a link belongs to the applicant who pasted it. Without that, an applicant could attach a friend's link, or one seen in a shared tracker, and the reviewer would approve someone else's hours for them.

Fraud Squad investigations may need person-level history and broader account information. That is a different role, and it uses the separately approved, user-consented, read-only and audited `fraud_review` API.

## Decision

- The first program review is about the submitted project: dates, time totals, and the evidence needed to decide.
- The review link, the program's inbox and the program's one-submission endpoint return no submitter identity and no Hackatime account, link or trust information. Device names become generic labels and operating systems are left out.
- Keep Hackatime trust refresh and account-link checks on the server. They still gate approval or adjustment, but ordinary reviewers receive a generic explanation when the gate blocks a decision.
- Keep the owner-only Fraud Squad application on the OAuth app page. Owners enter the Slack IDs their members give them (owners never see other members' Slack IDs). Every requested ID must be linked to a current app member. Maker-admin approval is required for the initial roster and every change; a pending request cannot be edited, and an approved roster remains active while an update is pending.
- Only the approved and individually consented Fraud Squad API may return person-level investigation data. Admin-panel rights do not automatically grant that scope or investigator membership.
- **Logbook bans** (ADR 0024) gate approving and adjusting on the server too, with the same generic message, so the review stays anonymous about them.
- **Binding a link to its applicant: the submitter check.** A program's members, on the review link, and the program's own client-credentials token, by submission id, can ask whether a submission was made by a given Logbook username or by the account with a given linked Slack ID. The answer is only match or no match, or, asked by Slack ID when the submitter's account has linked none, can't tell: most accounts link their Slack ID only at their next Hack Club Auth sign-in, so a missing one is no evidence against the applicant, and the program asks again by username. Each check is audited with what was asked and the answer, and limited to a burst of 120, refilled at 120 an hour, per member and per program app. A program binds a link by asking with an identity it already trusts: the Slack ID from its own Hack Club sign-in, or the Logbook username from the applicant's OAuth connection (`GET /api/v1/authenticated/me`), never a name the applicant typed. The integration guide (docs/integrations/ysws.md) gives the steps.
- **History.** Once a submission is ready, its review shows the submitter's earlier submissions of the same project to the same program, with their dates, status, counted time and decision, and only a count of the earlier ones to other programs. One program never learns another program's name, dates or decisions, and nobody holding a link learns them either.
- A program that requires a linked Hackatime account reads it from its applicant's own OAuth connection (`logbook.hackatime_id` and `trust_factor` on `authenticated/me`), not from the review.

## Considered

- **An app-scoped opaque submitter id** in program responses, matching a value `authenticated/me` would return to the same app. It needs a per-app secret or table, works only for applicants who connected the app, and lets reviewers link every submission of one person within a program. The check needs neither and works with the Slack ID most programs already have.
- **Showing the submitter to authenticated members only.** It brings back the identity and trust signals this decision removes from the first review.

## Consequences

- A reviewer judges project time and evidence without seeing who submitted or their Hackatime details.
- The submission service still stores the submitter ID and trust inputs to enforce ownership, eligibility, and audit rules; these remain server-side.
- Owners can request or update an investigator roster from the app page. Slack IDs are checked against the app's linked members when approved and whenever the access is used.
- Fraud Squad remains a separate, narrow, auditable path; it does not give server-admin access.
- A program can bind each pasted link to its applicant, but can't discover who made a submission it has no candidate for, except by guessing, which the rate limit bounds and the audit log shows.
- This is a breaking change for program integrations: `user` (`username`, `display_name`, `hackatime_id`) and the packet's `trust` are gone from program responses since 8 Dec 2026, and docs/api/submissions.md says so. Integrations move to the submitter check and the applicant's OAuth connection.
- The anonymity is partial by design: commit links in the packet still name the GitHub repository the submitter chose for the project.
