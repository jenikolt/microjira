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

## Backup and restore

The Instance makes two kinds of backup (P-21).

### Automatic copies

`serve` copies the database once per local day at 03:00 in the Owner time zone, or at the first start
of the day when the server was down at 03:00. A failed copy is retried after an hour. The seven
newest copies are kept:

```
<data dir>/backups/microjira-YYYYMMDD-HHMM.db
```

An automatic copy holds the database only, not the Attachment files.

### Full archive

The full archive holds the database and every Attachment file:

- Settings → «Резервные копии» → «Скачать архив».
- `microjira backup --out backup.tar` on the host. It works while the server runs; with Docker, run
  it inside the container so that it reads the same data directory.

The archive is a tar file with this layout:

```
microjira.db
attachments/<taskId>/<attachmentId>.<ext>
```

### Restore a full archive

1. Stop the Instance.
2. Move the old data directory away and create an empty one.
3. `tar -xf backup.tar -C <data dir>`
4. Make the directory owned by the UID that runs microjira.
5. Start the Instance.

### Restore an automatic copy

1. Stop the Instance.
2. Replace `microjira.db` in the data directory with the copy.
3. Delete `microjira.db-wal` and `microjira.db-shm` if they exist.
4. Start the Instance.

An automatic copy holds no Attachment files: files uploaded after the copy have no row and the
startup sweep deletes them, and images deleted after the copy are missing. Restore a full archive to
get the files back too.
