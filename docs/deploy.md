# Deploying this release

The release that ships agent v0.3.0 changes the server, the web app and the agent together: rules v2, submitting from the website, app verification, Fraud Squad access through OAuth, anonymous review with the submitter check, and Logbook's own bans. Do these steps in order.

The commands are for a server run with the repository's `deploy/compose.prod.yml`, which builds the server image from the checkout. Run them from the repository root on the server's host, with `deploy/.env` next to the compose file, checked out at the release commit (the pull request's head). Steps 1 to 4 come before the pull request is merged: merging deploys the web within minutes (ADR 0018), and the server goes first (step 6).

If you run the server another way, such as with your own compose file, do the same steps with it, and give the server every variable `deploy/compose.prod.yml` passes it, `LOGBOOK_ADMIN_PANEL_SLACK_IDS` included: Compose passes a container only the variables its file lists, whatever the `.env` holds. If your file runs a prebuilt image, build one from the release commit (`docker build -f deploy/Dockerfile -t logbook-server:<commit> .`) and point the file at its tag.

1. **Back up the database.** The server migrates when it starts (step 4), and rolling back drops what the migrations add (below).

   ```sh
   docker compose -f deploy/compose.prod.yml exec -T postgres pg_dump -U logbook -Fc logbook > logbook-before-v0.3.0.dump
   ```

2. **Allow the `slack_id` scope on the Hack Club Auth app.** The new server asks HCA for `email name slack_id`. auth.hackclub.com shows its own error page for a scope the app doesn't allow, and doesn't send the browser back, so until the scope is allowed nobody could sign in ([auth.md](api/auth.md#get-authlogin)). The running server asks only for `email name`, so allowing the scope first changes nothing for it. If you can't allow it before deploying, set `LOGBOOK_HCA_SLACK_ID=false` in `deploy/.env`: sign-in then asks only for `email name`, and accounts get no Slack ID, so the Admin panel works only for the `admin` role and bans by Slack ID and Fraud Squad rosters wait. Once the scope is allowed, remove the setting, restart the server, and people get their Slack ID the next time they sign in.

3. **Name the maker admins.** Set `LOGBOOK_ADMIN_PANEL_SLACK_IDS` in `deploy/.env` to their Slack member IDs (`U` and 8 to 12 letters or digits), separated by commas; `deploy/compose.prod.yml` passes it to the server. It is optional (the release's only other new setting is `LOGBOOK_HCA_SLACK_ID`, step 2): accounts with the `admin` role (`logbook-server admin grant <username>`) are maker admins too. The server reads it when it starts and won't start with a malformed ID. A listed person gets the Admin panel once they sign in again, which links their Slack ID to their account.

4. **Deploy the server,** built from the release commit:

   ```sh
   docker compose -f deploy/compose.prod.yml up -d --build server
   ```

   Before it serves, it runs migrations 00011 to 00017:
   - 00011 adds the operating system and an imported flag to the per-minute rollups and rebuilds their primary key in one transaction (about 15 s for 828,000 rows), while the API is down;
   - 00012 to 00016 add Slack IDs, the AI tool of agent minutes, app verification and Fraud Squad access (apps that already exist stay verified, with `profile` and `read`), verification requests, and bans with integrity reports;
   - 00017 adds submission grants.

5. **Rebuild the rollups, once.**

   ```sh
   docker compose -f deploy/compose.prod.yml run --rm server rebuild-rollups
   ```

   It recomputes every user's rollups from their stored heartbeats. It is exact, safe while the server runs, and leaves every minute's total as it was. Until it has run, older minutes show the operating system `Unknown` and no imported Hackatime time (`hackatime_seconds` 0).

6. **Deploy the web** as soon as the new server answers, without waiting for step 5: merge the pull request into `main`, which deploys the web within minutes (ADR 0018), or run `make web-deploy` from the release commit to deploy it at once.
   - Until it is live, the previous web can't open review links. Its review page reads the submitter (`submission.user`) and the Hackatime trust panel (`packet.trust`), which the new server no longer sends reviewers (ADR 0023), so it fails on every link.
   - The web goes after the server because it needs the new routes: its app pages ask for the app's Fraud Squad application, which the previous server doesn't have, so owners would see "There's no app here", and the Admin panel calls the new review routes.
   - Until agent v0.3.0 is released (step 8), project pages in Chrome, Edge and Firefox still show "Use the agent on this computer". A v0.2.0 agent can't take submissions from the website, so the page then says that this needs agent v0.3.0 or later and points to the `logbook submit` command, which works with v0.2.0. It doesn't suggest reinstalling, which would install v0.2.0 again. Nothing can be submitted from the page before v0.3.0.

7. **Update the docs site.** `docs.logbook.boogles.dev` is built from the `docs/site` branch, which still describes the previous release. The in-app docs link these pages of it, and say that the docs site can describe the previous release for a while:
   - `users/install` and `users/troubleshooting`: v0.2.0's macOS install failure is fixed in v0.3.0;
   - `users/coming-from-hackatime` and `users/privacy`: reviews no longer show the Hackatime link, agent minutes name their AI tool, hours can be submitted from the website, the sidebar's Slack photo comes from Cachet, and investigators on a Fraud Squad roster a maker admin approved, like server admins, can read any account's activity, file paths included, read-only and with every read recorded;
   - `reviewers/open-a-review-link`, `read-the-hours`, `decide` and `paste-into-airtable`: no submitter or TRUST panel, the Submitter check on the rail, earlier submissions, one generic message when approving is blocked;
   - `programs/oauth`, `register-an-app`, `add-reviewers` and `api-reference`: verification before `read` and submissions, scopes fixed at registration, a program ID that can't be edited, My OAuth Apps in the sidebar, submissions without `user` or `trust`, the submitter check;
   - `fraud-squad/verify-a-bundle`, `audit-log` and `get-an-admin-key`: `fraud_review` tokens, the new audit actions, and Fraud Squad no longer needing an admin key.

   The pages it doesn't link need the same pass: the rest of the reviewers, programs and fraud-squad pages, and `users/what-counts`, `submit` and `dashboard`. The site's screenshot seed asks an unverified app for `profile read`, which this server refuses: ask for `profile`, or verify the app.

8. **Release agent v0.3.0.** The agent goes last because it counts with rules v2: a server that doesn't know v2 refuses v2 minutes, which the agent then holds, and v2 evidence days, which stops the device's chain.

   First freeze rules v2, in the release commit on `main`. From this release on, agents sign minutes with v2 and the server re-checks them with the same engine, so its results must never change again ([STRUGGLE-RULES.md](STRUGGLE-RULES.md#freezing-a-shipped-version)):
   - add `RulesVersion` (`v2`) to `ShippedRulesVersions` in `pkg/struggle/versions.go`;
   - pin its golden files: add a `v2` entry with an empty digest to `shippedGoldenDigests` (`pkg/struggle/golden_test.go`), `shippedRunDigests` (`pkg/replay/replay_test.go`) and `shippedRowsDigests` (`pkg/submission/rows_test.go`), run `go test ./pkg/struggle ./pkg/replay ./pkg/submission`, and copy into each entry the digest its failure prints; then the tests pass, and `-update` no longer rewrites `testdata/v2`, `run_v2.golden` or `rows_v2.golden`;
   - check: `go test -count=1 -run TestReleaseRulesVersionShipped ./pkg/struggle -release` passes. `release.yml` runs the same check and publishes nothing when the agent's rules version isn't frozen.

   Then tag `v0.3.0` on `main` and push the tag. `release.yml` tests, builds and publishes the binaries, and the install scripts fetch the latest release. Then check:
   - `logbook install` finishes on macOS (v0.2.0's rolled itself back);
   - `logbook status` shows `(can submit hours from the Logbook website)` after the version;
   - in Chrome against production, a project page's Preview submission, Confirm and submit, and Copy link.

   Last, point the docs site's `fraud-squad/verify-a-bundle` page at v0.3.0 (its download links and `git checkout`): `logbook verify` from v0.2.0 fails every bundle that holds a v2 minute (`unknown rules version: "v2"`), so Fraud Squad members and reviewers need v0.3.0 or later ([submit.md](agent/submit.md#logbook-verify)).

## Rolling back

Until agent v0.3.0 is out, the server can go back to the previous release. Once v0.3.0 agents exist, the previous server refuses their v2 minutes and evidence days, so fix forward instead.

1. **Stop the server.** Stay on this release's checkout until step 2 is done: migrating down needs its migration files.

   ```sh
   docker compose -f deploy/compose.prod.yml stop server
   ```

2. **Migrate the database down to 10.** The server only migrates up, so this runs goose, at the version in `go.mod`, in the Go image `deploy/Dockerfile` builds with. The container shares the Postgres container's network, and Postgres trusts connections from inside its own container, so the command needs no password and can only reach this compose file's database. Building goose takes a minute or two; the build tags leave out its other database drivers.

   ```sh
   docker run --rm --network "container:$(docker compose -f deploy/compose.prod.yml ps -q postgres)" \
     -v "$PWD/migrations:/migrations:ro" golang:1.27.4-alpine \
     go run -tags 'no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
     github.com/pressly/goose/v3/cmd/goose@v3.30.1 -dir /migrations \
     postgres 'postgres://logbook@127.0.0.1:5432/logbook?sslmode=disable' down-to 10
   ```

   It ends by printing `current version: 10`. That drops what this release added: Slack IDs, agent minutes' AI tool, app verification, Fraud Squad access, bans, integrity reports and grants. 00011's Down merges rollup rows that differ only by operating system, so the previous server's ingest works again.

3. **Start the previous server.** Check out the commit it was built from, then run `docker compose -f deploy/compose.prod.yml up -d --build server`.

Roll the web back with the server. The previous web works with the previous server, and the new one doesn't (step 6): revert the release's merge on `main`, which deploys the previous web within minutes, or run `make web-deploy` from the commit `main` was at before the merge.

## Development databases

Migrations 00011, 00014, 00015, 00016 and 00017 changed before this release. A database upgraded from main (migration 10) is fine, but a development database that ran an earlier copy of any of them needs a reset: `docker compose -f deploy/compose.dev.yml down -v`, then `make db-up`. Otherwise the server starts and then fails on columns that the earlier copy didn't add (for example `oauth_apps.rejected_at` from 00015).
