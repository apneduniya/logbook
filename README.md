# Logbook

**Coding time you can explain.** Logbook is an open-source coding time tracker for work done with or without AI. It records activity, shows time by project and tool, and explains why each minute was counted or removed.

Logbook is designed for people building projects and for programs that need a reviewable record of submitted hours. It supports WakaTime-compatible editor plugins and provides a Hackatime-shaped API for program integrations.

## What it does

- Tracks editor and AI-assisted activity in the background with the local Logbook agent.
- Separates human, AI-assisted, and idle time when the activity sources provide those signals.
- Shows coding time by project, language, editor, operating system, category, and day.
- Explains why time was excluded, such as inactivity or an agent working while the person is away.
- Lets a user choose a project and date range, inspect the evidence, and submit it for review.
- Gives reviewers a shareable page with the counted time, evidence, and reasons for adjustments.
- Supports OAuth apps and program APIs, with separate audited access for approved investigators.

## Privacy

Source code, prompts, and keystrokes stay on the user's computer during ordinary tracking. Logbook sends activity metadata needed to build the time record. Evidence is uploaded only when the user reviews and confirms a submission.

## How it works

```text
Editor plugins · AI harnesses · OS activity · Git
                         │
                         ▼
              Local Logbook agent (Go)
              SQLite evidence and crediting
                         │
                         ▼
               Logbook API (Go + Postgres)
                   │                │
                   ▼                ▼
             Web dashboard     Program API and
              and live view    submission reviews
```

The agent records activity locally and builds evidence. For a submission, the server rechecks the uploaded evidence against Logbook's public counting rules and creates a review page. See the [architecture](docs/ARCHITECTURE.md) and [product requirements](docs/PRD.md) for the design and scope.

## Run locally

### Requirements

- Docker with Docker Compose
- A Hack Club Auth OAuth app for browser sign-in
- Go 1.27.4 and Bun for development outside Docker

Create `deploy/.env` in the repository root. This file is ignored by Git and must stay local. Add the server encryption key and Hack Club Auth credentials:

```dotenv
LOGBOOK_ENCRYPTION_KEY=<base64-encoded random 32-byte key>
LOGBOOK_HCA_CLIENT_ID=<Hack Club Auth client ID>
LOGBOOK_HCA_CLIENT_SECRET=<Hack Club Auth client secret>
```

Set the Hack Club Auth callback URL to `http://localhost:8080/auth/callback`, and allow the app the `email`, `name` and `slack_id` scopes: sign-in asks for all three. If the app can't have `slack_id` yet, set `LOGBOOK_HCA_SLACK_ID=false`, or Hack Club Auth stops every sign-in on its own error page ([auth.md](docs/api/auth.md#get-authlogin)). To make people maker admins by their linked Slack IDs, optionally set `LOGBOOK_ADMIN_PANEL_SLACK_IDS` to a comma-separated list; accounts with the `admin` role are maker admins too. Admin panel access does not grant investigator access; Fraud Squad access requires its own approval and OAuth consent. For production, see [Deploying this release](docs/deploy.md).

To import existing Hackatime history, register a Hackatime OAuth app with callback URL `http://localhost:8080/auth/hackatime/callback` and add its credentials to `deploy/.env`:

```dotenv
LOGBOOK_HACKATIME_CLIENT_ID=<Hackatime OAuth client ID>
LOGBOOK_HACKATIME_CLIENT_SECRET=<Hackatime OAuth client secret>
```

Start the database, API, and web app from the repository root with `make dev-up`, or:

```sh
docker compose -f deploy/compose.devstack.yml up --build --wait
```

Open the web app at [http://localhost:5173](http://localhost:5173). The API is available at [http://localhost:8080](http://localhost:8080). Stop the stack with `make dev-down`, or:

```sh
docker compose -f deploy/compose.devstack.yml down
```

The development database lives in a Docker volume and remains available after the stack stops. For native Go and web development, see the [Makefile](Makefile) and [web development guide](web/README.md).

## Project layout

| Path | Purpose |
| --- | --- |
| `cmd/logbook` | Agent daemon and command-line tools |
| `cmd/logbook-server` | API server entry point |
| `internal/agent` | Local activity capture, evidence store, crediting, and upload |
| `internal/server` | Authentication, ingest, stats, program API, OAuth, admin, and review services |
| `pkg/struggle` | Pure minute-crediting rules |
| `pkg/evidence` and `pkg/submission` | Evidence encoding, verification, and review packet formats |
| `web` | SvelteKit dashboard and documentation |
| `migrations` | PostgreSQL schema migrations |
| `docs` | Product, API, agent, security, and architecture documentation |

## Checks

Run the Go checks with:

```sh
make check
```

Run the web checks with:

```sh
make web-check
```

Database-backed tests use PostgreSQL; `make db-up` starts only the development database (`deploy/compose.dev.yml`), with no `deploy/.env` needed. After changing SQL queries, regenerate the Go database layer with `make generate`.

## Documentation

- [Agent installation](docs/agent/install.md)
- [Agent behavior and local crediting](docs/agent/core.md)
- [AI harness setup](docs/agent/harness.md)
- [Submitting a project](docs/agent/submit.md)
- [Program integration](docs/integrations/ysws.md)
- [Program API and OAuth](docs/api/programs.md)
- [Submission and reviewer API](docs/api/submissions.md)
- [Web routes and behavior](docs/web.md)
- [Security and privacy threat model](docs/THREAT-MODEL.md)
- [Architecture decisions](docs/adr/)
- [Deploying this release](docs/deploy.md)

The in-app **Docs** section also includes setup guides for users, reviewers, program owners, and investigators.

## Contributing

Read [AGENTS.md](AGENTS.md) before making changes. It covers package boundaries, privacy and security expectations, database practices, formatting, and required checks.

## License

Logbook is licensed under the [GNU Affero General Public License v3.0](LICENSE).
