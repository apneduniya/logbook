# Submitting hours and checking a submission

The agent's side of ADR 0020: `logbook submit` uploads one device's evidence for a project's minutes, and `logbook verify` checks a whole submission offline. The website can start the same submission through the running agent ([below](#from-the-website)). The server's side, the wire types and the review packet are in [docs/api/submissions.md](../api/submissions.md).

| Package | Owns |
|---|---|
| `internal/agent/submit` | Which of this device's minutes a part lists and why the others can't be backed, the summary shown before uploading, the confirmation, refusing ranges that can't be submitted yet. `Build` makes the part and its summary in memory; `Run` adds the confirmation and the upload |
| `internal/agent/websubmit` | Submissions the website starts: redeeming the page's grant, the previews (only a digest of each body) and uploading exactly what was previewed |
| `internal/agent/audit` | `logbook verify`: reading a bundle and the step-by-step report. Imports only `pkg/` (a test enforces it) |
| `internal/agent/serverapi` | `Plan`, `Submit`, `AddPart`, `RedeemGrant`: the calls, gzip, timeouts and error mapping |
| `internal/agent/crediting` | `BuildProofs` (see [crediting.md](crediting.md#proofs)) |
| `pkg/submission` | The wire types, the verifier, the cap and `CheckBundle` |

## `logbook submit`

```
logbook submit <project> --from YYYY-MM-DD --to YYYY-MM-DD [--program <slug>] [--yes] [--preview FILE] [--add <submission-id>]
```

The project may come before or after the flags. Days are UTC and inclusive, at most 92.

1. **Checks before anything is sent.** The agent must be signed in, have a local log and a registered, unrevoked device for the configured server. A bad range says why: a day that isn't `YYYY-MM-DD`, `--to` before `--from`, or more than 92 days ("the range is 324 days; submit at most 92 days at a time"). A range ending today or later is refused: "today's evidence is sealed after midnight UTC; end it on <yesterday> or earlier". Without `--yes` or `--preview`, stdin must be a terminal, or submit refuses before calling the server: there would be no way to confirm. A terminal is a character device, or on Windows the named pipe a Cygwin or MSYS2 terminal (mintty, as in Git Bash) gives native programs instead of a console (`\msys-…-ptyN-from-master` and the like).
2. **Plan.** `GET /api/v1/me/submissions/plan?project=…&from=…&to=…&device=<this device>`, plus `&submission=<id>` with `--add`. The server's `400` for a range a device hasn't sealed is shown with its reason. The agent also refuses when the plan names an unrevoked device whose `sealed_through` is before `--to` (or `null`), naming the device and saying that if it's no longer in use (lost, replaced or reinstalled) revoking it on the dashboard lets the range through, its minutes there staying unbacked. A revoked device never holds a range back. An empty plan stops with "nothing to submit".
3. **Which minutes this part lists.** For each of this device's minutes in the plan: listed when every row of it has the same computation key `(T, H)`, the minute is in `[T − 60 min, T)`, and `BuildProofs` backs the key. Otherwise it isn't listed (the server shows it unbacked), counted under one reason:
   - computed before minutes recorded how they were computed (no key);
   - its rows were computed at different keys, or its key's window doesn't hold it (listing either would make the server fail the whole part, so the agent never does);
   - its evidence can't be proven from this device's log (every key `BuildProofs` leaves unbacked).

   Only keys of minutes that pass the first checks are given to `BuildProofs`, so no window is opened for a minute the part won't list.
4. **Summary**, printed before any upload or preview:
   - minutes this device backs, the days they're on and how many have credit, and the sealed blocks that prove them;
   - this device's minutes it can't back, by reason;
   - minutes of other devices (by name): they stay "not yet backed by evidence" until each runs `logbook submit … --add <id>`;
   - every row the opened buckets reveal, by project: the submitted project's, then each **other project's** rows inside the replay windows, by name (`(no project)` for events with none), with heartbeats, AI events and git events counted separately. Events are attributed as the engine does (`struggle.RepoMap`) with the repo mapping at the highest key the part backs; git events by their own project name. Activity samples and Claude Code active-time rows belong to no project and are counted on their own;
   - the repo folders and their projects from the opened repo buckets;
   - what is never included: prompt text, code, keystrokes and file contents (the agent never records them). It also says AI events carry a prompt's length and its keyed hash, because the signed lines can't be edited without breaking the proof.
5. **Confirmation.** "Upload this to <server>? [y/N]". Only `y` or `yes` (any case, surrounding spaces ignored) uploads; anything else, or end of input, cancels with nothing uploaded. `--yes` skips the question.
6. **Upload.** The body is the JSON of `submission.Upload` (or, with `--add`, of `submission.Part` alone), checked with its `Validate` first, then gzip-compressed and sent with `Content-Encoding: gzip`. A body over 256 MiB uncompressed or 32 MiB compressed is refused before sending ("submit a shorter range"). On success it prints the submission id, its status, the review link and, when other devices have minutes, the exact `--add` command to run on them. Uploads are never retried automatically, so a network failure can't create two submissions.

`--preview FILE` runs steps 1 to 4 and writes the exact, uncompressed request body to FILE (mode 0600: it holds the revealed rows), then stops. The body goes to a new 0600 file in FILE's folder that is then renamed over FILE, so an existing FILE never keeps a mode that lets other local users read it (on Windows, the file gets its folder's permissions). Nothing is uploaded and no confirmation is needed.

`--add <submission-id>` uploads this device's part of an existing submission to `POST /api/v1/submissions/{id}/parts`. Its plan is the submission's own frozen rows (`submission=<id>`), not the rows the server holds now, so the part never lists a row that reached the server after the freeze (a device that uploaded late) or one outside the submission's range: the server would refuse such a part (`400`). Give the same project and range as the submission; the plan's `400` names them otherwise, and a submission that takes no more parts (decided, withdrawn, failed, or its evidence deleted after a year) stops at the plan with the server's `409`, naming the submission. `--program` can't be combined with it. A device that can back none of the submission's minutes has nothing to add and stops with an error.

### Server answers

| Answer | Shown as |
|---|---|
| `401` | the server rejected the API key; run `logbook login` |
| `403` (JSON) | your Hackatime account is banned, so you can't submit hours |
| `400` (JSON) | the server refused the submission (or "can't take this range"), with the server's reason |
| `404` (JSON) | not found (an unknown program or submission), with the reason |
| `409` (JSON) | conflict: nothing to submit, a decision already recorded, or this device's part already added |
| `413` | too large; submit a shorter range |
| `429` | too many submissions (or another upload of yours is still in progress); try again in <Retry-After> |
| network error, `5xx` (`503` when the server is busy with other uploads), a redirect, or any answer without the server's JSON error body (a school filter's HTML `403`) | the error, "nothing was submitted; try again later" |

`serverapi.SubmitError` carries both: `errors.Is` matches the reason (`ErrBanned`, `ErrRefused`, `ErrNotFound`, `ErrConflict`, `ErrTooLarge`, `ErrKeyRejected`) and `errors.As` finds the `*serverapi.Error` with the status and message.

A part's answer may be `200`, `201`, `202` or `204`, with the same body as `POST /api/v1/submissions` or none; the agent then prints the submission id it was given and, when the answer has no `review_url`, points to the dashboard.

### Timeouts

The plan call has 3 minutes (`serverapi.PlanTimeout`) and reads at most 256 MiB; uploads have 20 minutes (`UploadTimeout`). The command's HTTP client is the daemon's (proxy from the environment, no redirects for POST) with those limits, and waits up to 5 minutes for the server's first byte after the body is sent, since the server checks a large body's shape before answering.

## From the website

The project page's "Submit these hours" panel can run the same submission through the running agent, without a terminal (ADR 0009, "Browser submissions"; [docs/web.md](../web.md#submissions)). It needs:

- agent v0.3.0 or later (`logbook status` shows `Version: v0.3.0 (can submit hours from the Logbook website)`, or says why it can't), on the default local address `127.0.0.1:47231`;
- the agent signed in to the server whose website it is: the agent takes requests only from the web origin paired with its server URL (`config.WebOrigin`: the API host without its `api.` label);
- a browser that can reach the agent from an https page. Chrome, Edge and Firefox can, after asking the user for "local network access". Safari can't (it treats `http://127.0.0.1` as mixed content).

The page always shows the `logbook submit` command too. When the browser can't use the agent, the page says why next to the command: the agent can't take submissions from this website (older than v0.3.0, not signed in, or paired with another server; `logbook status` shows which from v0.3.0), it isn't running, the browser blocked local network access, or this is Safari.

1. **Is the agent there?** The page reads `GET /local/v1/status`. From the website it gets only `version` and `capabilities`, and it offers "Preview submission" only when `capabilities` lists `browser_submit`. A v0.2.0 agent refuses the website's origin outright; the page tells that apart from no agent at all, because a `no-cors` request still gets an (opaque) answer from it. The page reads the status by itself only when the browser already allows local network access, so it never makes the browser ask unprompted.
2. **Preview.** The page asks the server for a grant for `preview` and this exact project, range and program ([submission-grants.md](../api/submission-grants.md)), then posts the request to `POST /local/v1/submissions/preview` with the grant in `X-Logbook-Grant`. The agent (`websubmit`) first redeems the grant with its own API key. A grant of another account, for another step or request, already used or expired, is refused (`403`) before anything else happens. Then the agent runs steps 1 to 4 above in memory (`submit.Build`): nothing is uploaded, and nothing is written to disk. It keeps only the SHA-256 of the exact request body, under a random preview id, for 15 minutes (8 previews at most), and returns the id and the summary of step 4. The page shows that summary.
3. **Confirm.** The user's click on "Confirm and submit", under that summary, is the consent step 5 asks for in a terminal. The page gets a new grant for `confirm` and posts the same request with the preview id to `POST /local/v1/submissions/confirm`. The agent redeems the grant, takes the preview (it is used up whatever happens next, and one made for another request is refused), builds the part again and uploads it only when the body is byte for byte the one previewed. Otherwise it answers `409` and the user previews again. The upload is step 6, and it isn't stopped if the page closes.
4. **Answer.** `{"id", "status", "review_url", "add_command"}`. The review link is a credential: the page puts it behind a Copy link button and never prints it, and points to Submissions. `add_command` is there when other devices have minutes in the range.

One preview or confirm runs at a time. Answers: `401` without a grant; `403` when the server refused the grant or the API key; `409` when the agent can't take it now (another one running, not signed in, the device not registered or revoked, a preview that expired, was used or changed); `422` with submit's reason for anything else (a range not sealed yet, nothing to submit, the server's answers above). The routes and their origin checks are in [core.md](core.md#loopback-api).

## `logbook verify`

```
logbook verify [--key FINGERPRINT]... <bundle.json | bundle.json.gz>
```

Reads the verification bundle the admin API exports (gzip or plain JSON, told apart by the gzip header, not the file name; at most 1 GiB decompressed) and checks it with `pkg/` code only:

- per device: its signatures and chain (`submission.VerifyPart` with an empty part when the device uploaded none), then its part's proofs and replays (`VerifyPart`);
- the cap (`submission.CheckCap`);
- the whole bundle (`submission.CheckBundle`), whose answer decides.

Each minute is replayed with the rules version that computed it, so `logbook verify` needs a release that knows every version in the bundle: rules v1 since v0.2.0, rules v2 since v0.3.0. Fraud Squad members and reviewers checking bundles that hold minutes of agent v0.3.0 or later need `logbook` v0.3.0 or later. An older release fails such a bundle at the replay: v0.2.0 prints `proofs and replays FAIL` with `unknown rules version: "v2"`, and from v0.3.0 the failure says which rules version this build can't replay and to check the bundle with a release that knows it. Either way the CLI is too old; it isn't a sign that the bundle was tampered with.

The bundle carries the devices' public keys, and every signature is checked against them, so a bundle re-signed with substituted keys would check out too. The report therefore prints each device's key fingerprint (`evidence.KeyFingerprint`: the first 16 hex characters of the key's SHA-256, the same value as `key_fingerprint` in the device list), which the auditor compares with the `Key:` line of `logbook status` on that device. Each `--key` (repeatable, before or after the file) is such a fingerprint from outside the bundle: when any is given, every device's key must be one of them, or that device fails. Without `--key` the result says the keys weren't checked.

It prints each step as OK or FAIL with the reason, then the packet's minute counts (verified, mismatch, unbacked), unbacked rows by reason, the first 20 mismatches (device's credit next to the replay's), and the counted hours from the frozen capped seconds. It exits 1 when any check fails. Mismatched and unbacked minutes are reported, not failures: the reviewer decides on them, as on the review page.
