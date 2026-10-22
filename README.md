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
$env:MICROJIRA_PASSWORD = "<password>"       # PowerShell
```

```sh
export MICROJIRA_PASSWORD=<password>          # Git Bash
```

### Dev mode

```sh
go tool task dev
```

`dev` runs two commands in parallel:

- `dev:api` — air rebuilds and restarts the Go server on `:8080` when a `.go` or `.sql` file changes
  (`.air.toml`); the dev binary is written to `tmp/`.
- `dev:web` — Vite on `:5173` with hot reload; it proxies `/api` to `:8080`.

Open <http://localhost:5173>. Data lives in `./data` unless `MICROJIRA_DATA_DIR` says otherwise.
In dev mode `http://localhost:8080` answers the API and a stub page only, because the dev binary
has no SPA inside.

### Production build

```sh
go tool task build
```

`build` runs `npm run build` and then compiles `web/dist` into the binary: `bin/microjira`
(`bin\microjira.exe` on Windows). Node is not needed at run time.

```sh
MICROJIRA_PASSWORD=<password> ./bin/microjira
```

Open <http://localhost:8080>: the same binary serves the SPA, its hashed assets and every
client-side route.

Run `go tool task verify` (lint, tests, build) before every commit.

## Deploy with Docker

One container serves the Instance on plain HTTP over the LAN or a VPN (ADR 0005). The image is
built on the host, so no image registry is needed.

### Requirements

- Docker with Compose v2 on a linux/amd64 or linux/arm64 host.
- Port 8080 reachable from the devices that open the Instance.

### First start

```sh
git clone <repository> microjira
cd microjira
cp compose.example.yaml compose.yaml
mkdir data
```

Set the Owner password in `compose.yaml` with `MICROJIRA_PASSWORD`, or comment that line out and
point `MICROJIRA_PASSWORD_FILE` at a mounted secret file. The password is the only required
variable.

On a Linux host or a NAS, give `./data` to the user the container runs as:
`sudo chown 65532:65532 data`. Alternatively uncomment `user:` in `compose.yaml` and set it to
`id -u`:`id -g` of the owner of `data`. A bind mount keeps the host owner, the container runs as
UID 65532, and the writable-data-dir check stops the start with a message that names the UID, so the
container never becomes healthy. Docker Desktop on Windows and macOS needs neither step.

```sh
docker compose up -d --build
docker compose ps
```

`docker compose ps` shows `healthy` once the health check has passed. Open `http://<host>:8080`.

### Data directory

Keep `./data` on a local disk of the host, not on NFS or SMB: SQLite locking does not work there,
and the server warns about it at start. The container runs as UID 65532. Either give the directory to
that UID with `sudo chown -R 65532:65532 data`, or set `user: "<uid>:<gid>"` in `compose.yaml` to the
owner of `data` (a Synology NAS user is often `1026:100`; `id` shows the value). The wrong owner
stops the start with a message that names the UID.

### Environment variables

| Variable | Default | Meaning |
|---|---|---|
| `MICROJIRA_DATA_DIR` | `/data` in the image (`./data` outside it) | data directory; the image sets it, `compose.yaml` does not |
| `MICROJIRA_LISTEN_ADDR` | `:8080` | HTTP listen address; the container always uses `:8080` |
| `MICROJIRA_PASSWORD` / `MICROJIRA_PASSWORD_FILE` | — (one is required) | Owner password; `_FILE` reads the file and trims one trailing newline |
| `MICROJIRA_TELEGRAM_TOKEN` / `MICROJIRA_TELEGRAM_TOKEN_FILE` | empty = Bot disabled | Bot token |
| `MICROJIRA_TELEGRAM_API_URL` | empty = official | custom Bot API server URL |
| `MICROJIRA_TRUSTED_PROXIES` | empty | comma-separated CIDRs whose `X-Forwarded-For` / `X-Forwarded-Proto` are trusted |
| `MICROJIRA_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `MICROJIRA_LOG_FORMAT` | `text` | `text` or `json` |
| `HTTPS_PROXY`, `NO_PROXY` | — | standard; used for Telegram calls |

A wrong value stops the start with one log line that names the variable. The password and the Bot
token are environment variables only: the UI never shows them (P-18).

### Public URL

The first login stores the browser address as «Адрес приложения». Change it in «Настройки» to an
address that the phone can open over the LAN or a VPN, because the Bot's «Открыть» buttons use it.
Plain HTTP works (ADR 0005). Behind an HTTPS reverse proxy, set `MICROJIRA_TRUSTED_PROXIES` to the
proxy's CIDR.

### Telegram

1. In BotFather send `/newbot`, choose a name and a username, and copy the token.
2. Send `/setjoingroups`, choose the bot, and choose `Disable`.
3. Put the token into `MICROJIRA_TELEGRAM_TOKEN` (or `MICROJIRA_TELEGRAM_TOKEN_FILE`) and run
   `docker compose up -d`.
4. In «Настройки» press «Подключить Telegram», open the link or scan the QR code, and press Start.
5. Check the link with «Отправить тест».

The container needs outgoing HTTPS to `api.telegram.org`; route it through a proxy with
`HTTPS_PROXY` and list the local addresses in `NO_PROXY`. `MICROJIRA_TELEGRAM_API_URL` points the
Bot at a self-hosted Bot API server.

### CLI in the container

The runtime image is distroless: it has no shell. Run a subcommand with
`docker exec microjira /microjira <command>`, for example
`docker exec microjira /microjira backup --out /data/backup.tar` (see "Backup and restore").

`seed` (P-22, only on an empty database) needs the server stopped, because `serve` holds the
`.lock`:

```sh
docker compose stop
docker compose run --rm microjira seed
docker compose up -d
```

### Update

```sh
git pull
docker compose up -d --build
```

Pending migrations run at start, after a `pre-migrate-*.db` copy in `data/backups/`. An older binary
refuses a database written by a newer one.

### Multi-arch build

`go tool task docker` builds the image for linux/amd64 and linux/arm64 from the native builder
stages, so the arm64 image needs no emulation.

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
