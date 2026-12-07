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
package oauth
