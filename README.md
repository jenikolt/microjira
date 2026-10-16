# microjira

A self-hosted personal task tracker between a todo list and Jira, for one **Owner**. Projects are
kanban Boards with Owner-defined Columns; Tasks carry a Markdown Description, image Attachments, a
Deadline, an Estimate and Time entries; a Telegram Bot sends Reminders and a daily Digest. Go +
SQLite server, React + Mantine SPA embedded in one binary, deployed on a home server or NAS.

## Documents

- [AGENTS.md](AGENTS.md) — what microjira is, how to work on it, the Definition of Done.
- [DESCRIPTION.md](DESCRIPTION.md) — the short project description.
- [CONTEXT.md](CONTEXT.md) — the glossary; its terms are used everywhere.
- [docs/spec/](docs/spec/) — product rules (`product.md`), architecture conventions
  (`architecture.md`), the schema (`data-model.md`) and the demo dataset (`seed.md`).
- [docs/tasks/](docs/tasks/) — the task list, worked one file at a time.

## Development

Prerequisites:

- Go 1.24 or newer. The first command needs network once: `GOTOOLCHAIN=auto` downloads the
  toolchain that `go.mod` pins (go1.27.2).
- Node 24 (see `web/.node-version`); npm comes with it.

```sh
go tool task setup    # Go modules, the lint tool and `npm ci` in web/
```

Put the Owner password into the shell that runs the server. `dev:api` refuses to start without it,
and the server needs it from task 007 on:

```powershell
$env:MICJIRA_PASSWORD = "<password>"       # PowerShell
```

```sh
export MICJIRA_PASSWORD=<password>          # Git Bash
```

### Dev mode

```sh
go tool task dev
```

`dev` runs two commands in parallel:

- `dev:api` — air rebuilds and restarts the Go server on `:8080` when a `.go` or `.sql` file changes
  (`.air.toml`); the dev binary is written to `tmp/`.
- `dev:web` — Vite on `:5173` with hot reload; it proxies `/api` to `:8080`.

Open <http://localhost:5173>. Data lives in `./data` unless `MICJIRA_DATA_DIR` says otherwise.
In dev mode `http://localhost:8080` answers the API and a stub page only, because the dev binary
has no SPA inside.

### Production build

```sh
go tool task build
```

`build` runs `npm run build` and then compiles `web/dist` into the binary: `bin/microjira`
(`bin\microjira.exe` on Windows). Node is not needed at run time.

```sh
MICJIRA_PASSWORD=<password> ./bin/microjira
```

Open <http://localhost:8080>: the same binary serves the SPA, its hashed assets and every
client-side route.

Run `go tool task verify` (lint, tests, build) before every commit.
