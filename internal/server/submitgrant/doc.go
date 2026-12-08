// Package submitgrant issues and redeems submission grants (ADR 0009,
// "Browser submissions"). The web app gets a grant, with the user's
// session and CSRF token, before it asks the user's loopback agent to
// preview or confirm a submission. The agent redeems the grant with its
// own API key before it does anything. So no program on the user's
// computer can make the agent preview or upload without the user's web
// session, and the agent acts only for the account its key belongs to.
//
// A grant is 256 random bits, stored only as their SHA-256, for one user,
// one action (preview or confirm) and one exact request (project, range
// and program). It can be redeemed once, within TTL.
//
// It owns POST /api/v1/me/submission-grants (session), POST
// /api/v1/submission-grants/redeem (API key) and deleting expired grants.
// It doesn't own authentication (the middleware is injected) or
// submissions themselves (package submissions).
package submitgrant
