# Submission grants API

How the web app starts a submission through the user's own agent (ADR 0009, "Browser submissions"). Before it asks the loopback agent to preview or confirm a submission, the page gets a grant here with the user's session. It passes the grant to the agent, and the agent redeems it with its own API key before it does anything. So no program on the user's computer can make the agent preview or upload without the user's web session, and the agent acts only for the account its key belongs to. Package: `internal/server/submitgrant`. The agent's side is in [docs/agent/submit.md](../agent/submit.md#from-the-website).

## Conventions

- **Session auth** (plus `X-CSRF-Token`) for the browser, **API-key auth** for the agent, as in [devices.md](devices.md). Errors are `{"error": "message"}`. Bodies are JSON, at most 1 MiB.
- **A grant** is 256 random bits in unpadded base64url (43 characters). The server keeps only its SHA-256. It is for one user, one action (`preview` or `confirm`) and one exact request: project, first and last day, and program. It can be redeemed once, within 5 minutes. Expired grants are deleted every hour.
- **The request** is checked as `logbook submit` checks it: `project` is 1–256 bytes after normalising (as heartbeats are), `from` and `to` are `YYYY-MM-DD` UTC days, `to` isn't before `from`, and the range is at most 92 days. `program` is a program's slug or `""` for none, at most 64 bytes, with no control characters. Whether the program exists is checked later, by the upload.
- **Rate limits** per user: issuing, a burst of 30, refilled at 30 per minute; redeeming, a burst of 60, refilled at 60 per minute. Over a limit: `429` with `Retry-After`.
- **CORS:** issuing keeps the web origin's CORS; redeeming answers none, since browsers never call it.

---

## `POST /api/v1/me/submission-grants`

Auth: session and `X-CSRF-Token`. Issues a grant for one step.

```json
{ "action": "preview", "project": "terra bot", "from": "2026-11-01", "to": "2026-11-30", "program": "terra" }
```

| Status | Body | When |
|---|---|---|
| `201` | `{"grant": "<43 characters>", "expires_at": "2026-12-08T09:05:00Z"}` | Issued. `Cache-Control: no-store`. The grant is shown only here. |
| `400` | error | Invalid field or JSON (`action must be "preview" or "confirm"`, `project must be 1-256 bytes`, `from "2026-11-31" is not a day`, `120 days, at most 92`, …). |
| `401` | error | Not signed in. |
| `403` | error | No CSRF token, or the account is restricted. |

The page asks for a new grant for each step: one to preview, then one to confirm.

## `POST /api/v1/submission-grants/redeem`

Auth: API key (the agent's). Spends a grant for the step the agent is about to run. The body is the grant and the same fields it was issued for:

```json
{ "grant": "<43 characters>", "action": "preview", "project": "terra bot", "from": "2026-11-01", "to": "2026-11-30", "program": "terra" }
```

| Status | Body | When |
|---|---|---|
| `204` | none | Redeemed: the grant was issued to the key's user, for exactly this action and request, within 5 minutes, and not redeemed before. It can't be redeemed again. |
| `400` | error | Invalid field or JSON, as for issuing. |
| `401` | error | The API key was rejected. |
| `403` | `{"error": "the submission grant is for a different Logbook account than this agent's API key"}` | The grant belongs to another user: the agent is signed in to another account than the page. |
| `403` | `{"error": "the submission grant is invalid, expired or already used; start again from the Logbook page"}` | Any other grant that doesn't qualify: unknown, malformed, expired, already redeemed, or issued for another action or request. |

A refused attempt doesn't spend the grant, so a grant sent with another account's key still works for its owner's agent.
