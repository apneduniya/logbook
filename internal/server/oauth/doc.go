// Package oauth is Logbook's OAuth 2 provider (ADR 0021): the apps
// programs register, their members, the authorization-code grant with
// PKCE, refresh tokens, client credentials, revocation, and the grants a
// user has given. It also runs what maker admins decide about apps and
// accounts, in the maker Admin panel.
//
// It owns:
//   - /api/v1/me/apps* (session): apps, secret rotation, members,
//     verification requests and Fraud Squad applications. Only the owner
//     writes; reviewers read. At most MaxAppsPerUser live apps per owner.
//   - GET /api/v1/programs: public apps a maker admin verified, for the
//     submit picker.
//   - GET /oauth/authorize, GET and POST /api/v1/oauth/requests/{id}: the
//     consent flow. The consent page itself is on the web UI.
//   - POST /oauth/token and POST /oauth/revoke (RFC 6749, RFC 7009), with
//     Doorkeeper's response shapes.
//   - GET /api/v1/me/grants and DELETE /api/v1/me/grants/{app_id}.
//   - The maker Admin panel, /api/v1/review/* except the review links'
//     /api/v1/review/{token}* (package submissions): app verification and
//     its revocation, Fraud Squad applications and the revocation of an
//     app's Fraud Squad access, integrity reports and account bans
//     (integrity.go). Panel access is the admin role or a Slack ID in
//     LOGBOOK_ADMIN_PANEL_SLACK_IDS; a maker admin never decides on an app
//     or application that involves them.
//   - Who holds fraud_review: an app's approved Slack-ID roster, checked
//     with current app membership whenever a fraud_review code or token is
//     issued and on every admin API request (AuthenticateFraudReview).
//   - The bearer middleware (RequireScope, OptionalScope) that other
//     packages use to accept access tokens. It puts the user on the context
//     with httpapi.WithUser and the token with httpapi.WithOAuthToken.
//   - The audit entries app.create, app.update, app.secret_rotate,
//     app.delete, app.member_add, app.member_remove, oauth.grant,
//     oauth.revoke, oauth_app.verification_request, oauth_app.verify,
//     oauth_app.verification_revoke, fraud_squad.apply, fraud_squad.review,
//     fraud_squad.revoke, user.ban, user.unban and integrity_report.dismiss.
//
// It does not own sessions or API keys (package auth; its middleware is
// injected, and a ban only revokes keys through a query), the program API
// read endpoints, submissions and decisions, or the admin API and the
// auditing of Fraud Squad reads (package admin, which calls
// AuthenticateFraudReview).
//
// # Secrets
//
// Client secrets, codes, consent request ids, access and refresh tokens are
// 256-bit random values. Only their SHA-256 is stored, and each is shown
// once. Lookups are by hash; client secrets are compared in constant time.
//
// # Token families
//
// Every token issued from one authorization code, and every refresh of it,
// shares a family id. Presenting a used code or a rotated refresh token
// again revokes the whole family (RFC 6749 §4.1.2 and §10.4): one of the two
// presenters is an attacker, and we can't tell which.
//
// # Bans
//
// Nothing is issued to a banned account. Every grant, code and token is
// issued under the user's row lock (lockUnbanned), which a ban also takes,
// after checking the ban there; a ban revokes the account's grants, codes
// and tokens. An unban restores none of them.
//
// # Lock order
//
// Every transaction takes its locks in this order, skipping what it doesn't
// touch, so no two of them can deadlock:
//
//  1. Accounts (users): FOR UPDATE for a ban or an unban (UserLockForBan),
//     FOR SHARE to issue a grant, code or token (lockUnbanned), and FOR KEY
//     SHARE to revoke them (lockAccount: revoking a grant or a token, an
//     owner's write through ownedApp, and the member a removal is about).
//  2. The app (oauth_apps): FOR NO KEY UPDATE to change it (ownedApp,
//     lockForReview, a maker admin's decision), FOR SHARE to issue a
//     client-credentials token. Then its members.
//  3. Its Fraud Squad applications, then its roster (fraud_squad_members).
//  4. Consent requests: consent deletes its request before it locks the
//     grant, so ending an app's access deletes requests before grants too.
//  5. Grants: a refresh holds one FOR SHARE, consent FOR UPDATE.
//  6. The token family (OAuthFamilyLock).
//  7. Codes, then tokens.
//  8. API keys, then integrity reports (a ban's).
//  9. Audit rows, last.
//
// Writing an audit row, or any row with a foreign key to an account, locks
// that account FOR KEY SHARE, which conflicts only with a ban's or an
// unban's FOR UPDATE. A ban holds the account and then waits for its
// grants, codes, tokens, keys and reports. So no transaction locks an
// account, in any mode or through a row that names it, after it has locked
// one of that account's grants, codes, tokens, keys or reports: it locks
// the account first (step 1). An account a transaction only names, such as
// a member being added, can be locked when the row naming it is written.
// The one exception is the acting maker admin, whose account their audit
// row names last even if their own grant was revoked before it: a maker
// admin can't be banned, so nothing that holds their account FOR UPDATE
// waits for anything else. Package auth's API key revocation and the
// re-check's integrity reports (package submissions) lock the account
// first for the same reason.
package oauth
