# 0023: Anonymous program review, separate from Fraud Squad

- Status: accepted
- Date: 2026-12-06

## Context

Program reviewers need enough evidence to decide whether submitted project hours meet their program's rules. They do not need the submitter's Logbook identity, Hackatime account ID, Hackatime link state, or trust status. The review URL is a bearer link that can be copied into a YSWS form, Airtable, or a staff channel, so information in its response is visible to anyone who receives that link.

Fraud Squad investigations may need person-level history and broader account information. That is a different role and must use the separately approved, user-consented, read-only, audited `fraud_review` API.

## Decision

- Keep the first program review focused on the submitted project, dates, time totals, and evidence needed for a decision.
- Omit submitter identity and Hackatime account/trust information from the public review endpoint, program inbox responses, and program packet endpoint. Replace device names with generic labels and omit OS names.
- Keep Hackatime trust refresh and account-link checks on the server. They still gate approval or adjustment, but ordinary reviewers receive a generic explanation when the gate blocks a decision.
- Keep the owner-only Fraud Squad application on the OAuth app page. Owners enter the Slack IDs their members give them (owners never see other members' Slack IDs). Every requested ID must be linked to a current app member. Maker-admin approval is required for the initial roster and every change; a pending request cannot be edited, and an approved roster remains active while an update is pending.
- Only the approved and individually consented Fraud Squad API may return person-level investigation data. Admin-panel rights do not automatically grant that scope or investigator membership.

## Consequences

- A program reviewer can assess project time and evidence without seeing the submitter's name or Hackatime account details.
- The submission service still stores the submitter ID and trust inputs to enforce ownership, eligibility, and audit rules; these remain server-side.
- Owners can request or update an investigator roster from the app page. Slack IDs are checked against the app's linked members when approved and whenever the access is used.
- Fraud Squad remains a separate, narrow, auditable path; it does not give server-admin access.
