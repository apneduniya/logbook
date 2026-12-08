// Package submissions stores submissions of hours and serves their review
// (ADR 0020, docs/api/submissions.md):
//
//   - GET /api/v1/me/submissions/plan (API key): the rows the agent builds a
//     bundle for;
//   - POST /api/v1/submissions and POST /api/v1/submissions/{id}/parts (API
//     key, gzip): shape checks, the Hackatime trust gate, and, at creation,
//     freezing the rows, capped seconds and cap inputs from one snapshot;
//   - the re-check job (River queue "submissions", Checker.Verify): each part
//     verified with pkg/submission against the device's stored evidence
//     chain (package ledger) and public key, then the review packet; a part
//     that doesn't match its signed records, or minutes the replay counts
//     differently, open an integrity report for maker admins (ADR 0024);
//   - the review link: GET /api/v1/review/{token} (no auth), anonymous (ADR
//     0023), with the submitter's earlier submissions of the project to the
//     same program, and POST /api/v1/review/{token}/decision (a program
//     member, never the submitter; approving or adjusting is refused while
//     the submitter isn't eligible, a Logbook ban included);
//   - the submitter check: POST /api/v1/review/{token}/submitter-check (a
//     program member) and POST /api/v1/submissions/{id}/submitter-check
//     (the program's client-credentials token) answer only whether a
//     submission is a given username's or Slack ID's;
//   - the submitter's list, detail and withdrawal (/api/v1/me/submissions*);
//   - the program's inbox: GET /api/v1/me/apps/{id}/submissions (members)
//     and GET /api/v1/submissions[/{id}] (the app's client-credentials token
//     with scope submissions);
//   - the retention job that deletes stored parts one year after the latest
//     decision (or the submission, with none);
//   - the review links of the maker Admin panel's integrity inbox
//     (ReviewLinks, which package oauth asks after checking panel access);
//   - the audit entries submission.create, submission.withdraw,
//     submission.decide and submission.submitter_check.
//
// What a submission means (wire types, verifier, cap, packet) belongs to
// pkg/submission; this package only loads, stores and serves. It doesn't
// own evidence records (ledger), devices, program membership (oauth, whose
// GetApp it asks), Hackatime trust (hackatime, whose refresher it calls) or
// bans and the review of integrity reports (oauth).
//
// # Review tokens
//
// A review link carries a 128-bit random token. Only its SHA-256 is used to
// look it up, and an AES-256-GCM copy (secretbox, the submission id as
// associated data) lets the submitter and the program's members see the
// link again. The token is never logged, audited or stored in the packet.
package submissions
