# Connect a YSWS form or dashboard to Logbook

This guide describes the integration idea: keep the YSWS's own website, intake form, and dashboard, while using Logbook for project time and evidence-backed review. It also says which pieces Logbook supports now and which still need implementation.

## The short version

1. A participant links Hackatime to Logbook once, in their Logbook settings. Logbook imports their history and checks Hackatime trust.
2. The participant clicks **Connect Logbook** in the YSWS form and consents to the YSWS app's Logbook OAuth request.
3. The form can show the participant's Logbook projects and time, then save the chosen project and date range with the YSWS application.
4. For evidence-backed review, the participant submits through the Logbook agent. Logbook verifies the evidence and returns a review link for the YSWS record.
5. Program reviewers use the submission inbox and review link. Fraud Squad uses its separate, audited `fraud_review` access when an investigation needs more evidence.

The intended change for a YSWS is small: keep its form and dashboard, point its time-provider integration at Logbook, and add a Logbook consent button plus a project picker. The application must still send the participant through Logbook's supported submission flow to create a verified review packet. Before it counts a review link a participant attached, the YSWS checks with Logbook that the link is theirs ([below](#bind-a-review-link-to-its-applicant)).

## Three separate connections

There are three connections, and they should not be combined:

| Connection | What the user is authorizing | Scope |
|---|---|---|
| Participant → Logbook → Hackatime | Logbook links the participant's existing Hackatime account, imports history, and reads trust. The participant does this in Logbook settings. | Logbook requests `profile read` from Hackatime. The token is held by Logbook, not by the YSWS website. See [the Hackatime link API](../api/hackatime.md). |
| Participant → YSWS app → Logbook | The YSWS app reads the participant's Logbook identity, projects, and activity for its form or dashboard. | The app requests `profile read` from Logbook. `profile` identifies the participant; `read` allows projects and activity. |
| YSWS backend → Logbook | The program reads submissions addressed to its app. | Its confidential app requests a client-credentials token with `submissions`. This is server-to-server and is never sent to the browser. |

Logbook has no `ysws` or `form` scope. Scopes control which API data a user grants; they do not define the questions in a program's form or decide which staff member can review a submission. The one investigation scope, `fraud_review`, is apart from these: only approved Fraud Squad members grant it ([below](#apply-for-fraud-squad-access)).

## Add “Connect Logbook” to an existing YSWS

### 1. Register the program app

In Logbook, register an app for the YSWS and add the website's exact OAuth callback URL. Select the user scopes the form needs: `profile` is required; add `read` to show project and time data. A new app starts unverified: people can grant it only `profile`, and it can't take submissions. Ask for verification on the app's page; once a maker admin verifies it in Logbook's Admin panel, people can also grant `read`. Changing the app's name, homepage or redirect URIs later sends it back for verification and ends every grant and token it holds. Mark the program `public` if participants should be able to select it when submitting; only a verified app takes submissions. This is separate from the OAuth client type: a `confidential` app keeps its secret on the backend; a public OAuth client has no secret and must use PKCE. The owner can add program reviewers by Logbook username. See [Apps (programs)](../api/programs.md#apps-programs).

Keep the app's client secret on the YSWS backend. A browser-only app must be registered as a public client and use PKCE. Logbook checks the callback URL exactly.

### 2. Start user consent from the form

Add a **Connect Logbook** button. It should navigate the browser to Logbook's `/oauth/authorize` endpoint with the app's `client_id`, its registered `redirect_uri`, `response_type=code`, a random one-use `state`, and the requested scopes `profile read`. Use PKCE with `S256` for a public client. For example, build the URL with a URL API so the scopes and callback are encoded correctly:

```js
const authorize = new URL(`${LOGBOOK_API_ORIGIN}/oauth/authorize`);
authorize.searchParams.set("client_id", clientId);
authorize.searchParams.set("redirect_uri", callbackUrl);
authorize.searchParams.set("response_type", "code");
authorize.searchParams.set("scope", "profile read");
authorize.searchParams.set("state", state);
if (codeChallenge) {
  authorize.searchParams.set("code_challenge", codeChallenge);
  authorize.searchParams.set("code_challenge_method", "S256");
}
window.location.assign(authorize);
```

The consent screen tells the participant which app is asking and what the scopes expose. If they deny, return them to the form with a clear reconnect option. The YSWS backend exchanges the returned code at `/oauth/token`; it stores any resulting token server-side and ties it to that participant's YSWS record. Never put a client secret or long-lived token in browser JavaScript or a URL.

### 3. Show the project picker and time

With the participant's Logbook access token, the YSWS backend can:

1. Read `/api/v1/authenticated/me` for the linked identity.
2. Read `/api/v1/authenticated/projects` to populate the project picker.
3. Read `/api/v1/users/{id}/stats` for the selected date range and project, passing `features=projects`, `filter_by_project=<selected-project>`, and `total_seconds=true` for Logbook's credited time. `raw=true` asks for time at the keyboard instead.

The YSWS form can save its own project record, the selected Logbook project name, the selected date range, and the participant's answers. Treat time displayed before submission as a preview: the server should verify the final time when it creates the review packet. Logbook's program endpoints are deliberately shaped like Hackatime's, so many existing integrations can switch their configured API base URL to Logbook and update their OAuth app registration. A program that hardcodes the Hackatime host needs a small API-client change. See [the program API](../api/programs.md#the-program-api).

## Send the project through Logbook's review pipeline

Participants can submit from Logbook's project page without opening a terminal: choose the date range and program, review the local agent's evidence preview, then confirm. The browser asks the agent running on that same computer to build the signed evidence packet. The agent uploads only after confirmation and returns a review link. This needs agent v0.3.0 or later and Chrome, Edge or Firefox; with an older agent, or in Safari, the page shows the command below instead, and it works everywhere:

```sh
logbook submit <logbook-project> --from YYYY-MM-DD --to YYYY-MM-DD --program <program-slug>
```

Logbook freezes the selected range, rechecks the evidence on its server, and returns a `review_url`. Participants can find the link under **Submissions**; a YSWS may save that URL beside its own form response and show it in its dashboard. Its backend can use a client-credentials token with `submissions` to list its inbox and read the packet. The review URL and inbox API are described in [Submissions and review](../api/submissions.md).

Before counting a pasted link, bind it to the participant: see the next section.

The form's project picker and OAuth connection do not, by themselves, upload signed device evidence. The local agent bridge is intentionally restricted to Logbook's own website origin; a third-party YSWS form cannot call it directly. The form can collect a project and date range, then direct participants to Logbook's project page to preview and submit. They can attach the returned review link to the YSWS response. A future server-to-server submission API would be needed for a YSWS form to create the evidence-backed packet itself.

## Bind a review link to its applicant

Reviews are anonymous: a review link doesn't say who made the submission. So before a YSWS counts a link that an applicant attached, its backend checks that the submission is that applicant's. Otherwise an applicant could attach a friend's link, or one they saw in a shared tracker, and get credit for someone else's hours.

1. **Take an identity you already trust.** Use the Slack ID from your own Hack Club sign-in, or the Logbook username from the applicant's Logbook OAuth connection (`GET /api/v1/authenticated/me`, field `logbook.username`). Never use a name the applicant typed into your form: someone attaching a friend's link would type the friend's name too.
2. **Read the link.** Take the token after `/r/` in the pasted URL and call `GET /api/v1/review/{token}`. Check that `submission.program.slug` is your program, and keep `submission.id`. A `404` means the link is wrong; a `410` means it was withdrawn.
3. **Ask Logbook**, with your app's client-credentials token (scope `submissions`):

   ```http
   POST /api/v1/submissions/{id}/submitter-check
   Content-Type: application/json

   {"slack_id": "U0123ABCD45"}
   ```

   or `{"username": "orpheus"}`. `{"match": true}` binds the link to the applicant. `{"match": false}` means it isn't theirs: don't count it. `{"match": null}` means Logbook can't tell: you asked by Slack ID and the submitter's account has no linked Slack ID, so ask again with their Logbook username. A `404` means the submission isn't addressed to your program.
4. **Keep the binding.** Store the submission id with the applicant's record, so your inbox and later decisions line up with it.

A Slack ID matches only if the applicant's Logbook account has linked it, which happens when they sign in to Logbook through Hack Club Auth. When a Slack ID check answers `false` or `null`, ask again with the Logbook username from their OAuth connection before you refuse the link.

The answer is only yes or no; Logbook never tells you who made a submission. Every check is recorded with what was asked, and checks are limited to 120 an hour per app and per reviewer, so check each link once, when it arrives. Reviewers can make the same check by hand on the review page or from a row of the app's inbox (**Check**). A program that requires a linked Hackatime account reads it from the applicant's own connection: `logbook.hackatime_id` and `trust_factor` on `authenticated/me`. The review never shows it. See [the submitter check](../api/submissions.md#the-submitter-check).

## Normal review and Fraud Squad review

### Normal program reviewers

The app owner adds reviewers by Logbook username. Those reviewers see the program's own anonymous submission inbox and the evidence packet linked to each submission addressed to that program. They can approve, adjust the credited hours with a reason, or reject with a reason. The first review shows project/time/evidence, not the submitter's identity or Hackatime account/trust details. It does list the submitter's earlier submissions of the same project to your program, with their decisions, and how many went to other programs. Reviewers can check whether a submission is a given applicant's, yes or no only. App membership does not grant broad access to other users' time or raw investigation data. See [submission review](../api/submissions.md).

### Apply for Fraud Squad access

Fraud Squad access is a separate organization application attached to an OAuth app:

1. After registering the OAuth app, the owner opens its app page under **My OAuth Apps** and fills in **Fraud Squad access** with the organization and why it needs investigation access.
2. The owner enters the investigators' Slack IDs, one per line or comma-separated. Logbook shows no member's Slack ID to the owner, so each person reads theirs in their Logbook Settings and passes it on. Add each person as an app reviewer first: every ID must belong to a current app member who linked Slack through Hack Club Auth. Only the app owner sees this roster form.
3. The request appears in Logbook's **Admin** panel for maker admins. A maker admin approves or rejects it with an optional note, after checking that every ID belongs to a current member. Approval is allowed only after the OAuth app itself has been verified, and a maker admin can't decide an application for an app they belong to or one that names them.
4. Approval adds the `fraud_review` OAuth scope to that app and makes the requested Slack IDs its current authorized roster. It does not mint an admin key.
5. Each person on the roster signs in to the YSWS through Logbook OAuth and consents to `fraud_review`. The YSWS backend uses that person's OAuth access token for the read-only Fraud Squad API. The backend must store the token securely and must never put it in browser code.

After the request is decided, the owner can edit the organization, purpose, and Slack IDs and submit an updated application. A pending request cannot be edited. An approved roster stays active while an update is waiting; the new roster takes effect only after maker-admin approval. A rejected request can be edited and resubmitted.

For OAuth app verification and Fraud Squad application decisions, the server operator configures `LOGBOOK_ADMIN_PANEL_SLACK_IDS` as a comma-separated list of maker admin Slack IDs. These panel admins can decide an organization's separate application; that decision does not grant them investigator roster membership or the `fraud_review` scope. Investigators on the roster still sign in and consent one by one.

Fraud Squad API requests require a verified app, the `fraud_review` scope, a user OAuth token, and current membership by Slack ID. The server checks these on every request. The scope grants read-only access to Logbook's investigation endpoints, not mutation privileges. Every request is audited with the acting Slack-linked user, OAuth app and token, target users, parameters and result status. Removing a person from the approved roster, or from the app, blocks their next request. Rejecting the OAuth app, taking its verification back, or editing its name, homepage or redirect URIs revokes its tokens and ends its Fraud Squad access; a maker admin can also end Fraud Squad access alone.

Keep roles separate: normal program reviewers review their own submissions; Fraud Squad members on an approved roster use the additional audited investigation API. Do not place a server admin key in a YSWS site. API details are in [OAuth and programs](../api/programs.md#oauth-app-verification-and-fraud-squad-requests) and [the Admin API](../api/admin.md#auth).

## Reference implementation

[Pixl's Hackatime OAuth route](https://github.com/hackclub/pixl/blob/main/apps/server/src/routes/hackatime.ts) and [Hackatime API client](https://github.com/hackclub/pixl/blob/main/apps/server/src/hackatime/api.ts) show a participant linking Hackatime and the app retrieving project time. [Pixl's project route](https://github.com/hackclub/pixl/blob/main/apps/server/src/routes/projects.ts) shows the server refreshing selected project time when a project is shipped. Pixl then uses an internal staff dashboard for review, as described in its [developer guide](https://github.com/hackclub/pixl/blob/main/DEVELOPER.md).
