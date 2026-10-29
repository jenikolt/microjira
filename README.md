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

### E2E

```sh
go tool task e2e              # build bin/microjira, then every Playwright spec in web/e2e/
```

`e2e` is not part of `verify`. Run `go tool task setup` once first: it installs the Playwright
Chromium. Global setup starts four server instances from `bin/microjira` on ports 18480–18483 (they
must be free; `go tool task dev` does not use them), with fresh data dirs under the git-ignored
`tmp/microjira-e2e/`, and removes them at the end. Failure traces land in the git-ignored
`web/test-results/`.

```sh
go tool task screenshots      # build, then only the screenshot spec
```

`screenshots` writes one PNG per built frame variant of `docs/design/README.md` (brief §13) into
the git-ignored `web/e2e/__screens__/`, named `<ID>.<desktop|mobile>.<light|dark>.png`. The real
binary runs on the real clock, so dates differ from the mockup frames (`go tool task
mockups:shots`); the layout should not. Planned frames (State `(phase X)`) are skipped until their
phase letter is in `BUILT_PHASES` of `web/e2e/frames.ts`.

### Макеты

The mockup app in `web/mockups/` (ADR 0008) holds the design frames of `docs/design/brief.md`
§13. A frame is a real page of the product (`web/src`) rendered on the demo data of
`docs/spec/seed.md`, at the fixed moment Wed 2026-10-14 11:00 Europe/Moscow, with no server and no
database. Nothing you do in a frame is saved: a reload starts it again.

#### Open the gallery

```sh
go tool task mockups          # the gallery on http://localhost:5174
```

The port is fixed (`strictPort`): if 5174 is busy, the command fails. The gallery shows one row
per frame in brief §13 order and four columns: desktop light, desktop dark, mobile light, mobile
dark (desktop 1440×900, mobile 390×844). An empty cell (—) means the frame has no such variant.
The filter takes an ID prefix (`2`, `21-board`) or a phase letter (`C1`); the slider sets the
zoom (10–60%). Filter and zoom stay in the browser (`localStorage`).

A gallery cell is a thumbnail, not a live frame: a JPEG of the variant viewport that the dev
server captures in a headless Chromium with the same code as `mockups:shots` (the play steps with
real input, the same settle delays). Only the viewer runs a frame live.

- The dev server keeps the thumbnails in `web/mockups/__thumbs__/` (one `<ID> <D|M> <light|dark>.jpg`
  per variant and `index.json`); git ignores the folder, and it survives a restart. Delete it to
  start again.
- A thumbnail is captured when it is missing (the gallery asks for every missing one when it
  opens; the first run of all variants takes a minute or two), when the viewer opens its variant,
  and on «Refresh thumbnails». Nothing checks whether a thumbnail is stale: after a change, open
  the viewer of the frame or press the button.
- «Refresh thumbnails» recaptures the variants the filter shows (all of them with an empty
  filter) and shows `done / total` while it runs. A cell without a file shows its frame name
  and «capturing…» while the queue runs.
- Hover a cell for its capture time (`captured HH:MM`, with the date when it is not today). A
  red `!` on a cell means a problem in its last capture (a `[mockups]` warning, a page error, a
  timeout); hover it for the lines. Each problem is also printed in the terminal of
  `go tool task mockups` with the prefix `[thumbnails]`. A failed capture keeps the old thumbnail.

#### View one frame

- Click a cell to open the viewer (`#/view/<ID>/<variant>`): the live frame in an iframe of its
  variant size. Here you can click, type and hover as in the real app.
- The viewer bar has the previous and the next frame variant (also the ← and → keys), a link back
  to the gallery and `open alone`, which opens the frame page in a new tab.
- The variant is part of the URL (`d-light`, `d-dark`, `m-light`, `m-dark`); the viewer bar steps through
  the variants in gallery order.
- The frame page is `frame.html?frame=<ID>&variant=<slug>`, for example
  `http://localhost:5174/frame.html?frame=20-board-work&variant=d-dark`. Parameters:
  - `frame`: a frame ID of the registry; an unknown ID shows `Unknown frame "<ID>"`.
  - `variant`: `d-light`, `d-dark`, `m-light` or `m-dark`; default: the first variant of the frame.
    It sets the color scheme only. The device size comes from the window or iframe, so open the
    page in a window of 390 px width to see the mobile layout.
  - `play=0`: skip the play steps of the frame (clicks and hovers that reach its state, such as
    an open menu). `mockups:shots` uses it and runs the steps itself.

#### Frames, fixtures and recorded data

```text
fixtures/requests.json --(mockups:fixtures: real Go router + seed)--> fixtures/recorded/<instance>/
frames/*.ts (FrameDef: id, variants, url, instance, overrides, play) --> frame.html --> web/src routes
```

- The frame page replaces the network: every `/api/v1/...` read is answered from
  `web/mockups/fixtures/recorded/<instance>/`. The instance is `seed` (the demo dataset),
  `fresh` (an empty Instance) or a scenario such as `agenda-completed` (the seed, then «Готово» on
  every Agenda Task). A write is a no-op; a request with no
  recording logs a console warning with the prefix `[mockups]`.
- `instances` in `fixtures/requests.json` declares each instance: `name`, `seed` (`true` runs
  the demo dataset first) and optional `setup`, API calls (`method`, `path` with placeholders,
  optional `body`) that run after the seed and must answer 2xx. A scenario adds steps; it never
  changes the seed itself. A new instance name also goes into `Instance` in
  `web/mockups/src/frames/types.ts`.
- `fixtures/requests.json` lists the recorded requests. To add one, add an entry
  (`instance`, `method`, `path`; `{project:Работа}`, `{task:…}`, `{column:Дом/Сделать}` and
  `{attachment:…}` stand for ids) and run:

```sh
go tool task mockups:fixtures # rewrites web/mockups/fixtures/recorded/ from the server code
```

  Run it after a change of the API or of the demo data, and commit the result. The output is
  deterministic: a second run changes nothing.
- The frame page runs the product routes of `web/src/router.tsx` in a memory router, so the URL
  bar of the browser does not change when you navigate inside a frame.

#### Add a frame

1. Add a `FrameDef` to a list in `web/mockups/src/frames/` and put the list into `frames` in
   `registry.ts` in brief §13 order (`registry.test.ts` checks the order against the frame table
   of `docs/design/README.md`):
   - `id`: the frozen brief §13 ID, for example `20-board-work`;
   - `variants`: any of `D/L`, `D/D`, `M/L`, `M/D`;
   - `url`: the product route; `<Работа>` stands for the id of the Project (Task, Attachment,
     Column) of that name, as in `/projects/<Работа>`;
   - `instance`: an instance of `requests.json`; optional `timeZone` (default `Europe/Moscow`),
     `phases` (for the gallery filter), `overrides` (a status, delay, `retryAfterSeconds`,
     another recording or a JSON `body` for one request, for example an error or a loading
     state), `network: 'offline'` (the network goes off after the first render) and `play`
     (steps `click`, `hover`, `type` on a target found by `role` and `name`, `text`, `label` or
     `css`; `device: 'D'` or `'M'` limits a step to the desktop or mobile variants, and
     `force: true` on a click skips the Playwright actionability checks of `mockups:shots`).
   - a design-only sheet (such as `39-card-states`) sets `element`, a lazy import of its own
     component, which the frame page renders with the product providers instead of the routes.
2. If the frame needs an answer that is not recorded yet, add the request to
   `fixtures/requests.json` and run `go tool task mockups:fixtures`.
3. Open the gallery and check the cell, then run `mockups:shots`.

A planned feature that the product does not have yet is an override: a file at
`web/mockups/planned/src/<path>` replaces `web/src/<path>` in the mockup build only (the product
build never sees it). Inside the override, `@product/<path>` imports the original module, so the
override can re-export it and add the planned UI. An override must export every name of the
module it replaces; `web/mockups/src/planned.test.ts` checks it.

#### Static build

```sh
go tool task mockups:build    # the static gallery in web/mockups/dist/
```

`web/mockups/dist/` is a plain folder of files with relative URLs. Any static web server can
serve it from any path, over plain HTTP on a LAN address too (ADR 0005); open `index.html`.
The static gallery has no thumbnails (they come from the dev server): each cell shows its frame
name and the toolbar says «Thumbnails need `go tool task mockups`»; the viewer works as in the
dev gallery.
For the dev gallery on the LAN, Vite listens on `localhost` only by default; use the static
build for other devices.

#### Screenshots

```sh
go tool task mockups:shots    # build, then one PNG per frame variant
```

It builds the app, serves it on a free port from 5175, opens every registered variant in
Chromium at its viewport, color scheme and time zone, runs the play steps and writes
`web/mockups/__screens__/<ID> <D|M> <light|dark>.png`. The folder is emptied on each run and is
git-ignored; the repo keeps no PNG. The run fails (exit 1) on a `[mockups]` warning or a page
error.

#### Known quirk

On the first page load after a fresh `go tool task mockups`, Vite can answer 504 "Outdated
Optimize Dep" once while it pre-bundles. The page reloads by itself, or reload it; the static build does not have this.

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

## Deploy on a VPS without Docker

One `microjira` binary runs as a service on a Linux host. It holds the SPA, so the host needs no Go,
no Node and no web server. The example below uses systemd; on another service manager keep the same
user, environment and command.

### Build

On the development machine (Go and Node, see "Development"):

```sh
go tool task build:linux
```

`build:linux` rebuilds the SPA and then cross-compiles `bin/microjira-linux-amd64` with the same
version string. For an arm64 host run `go tool task build:linux LINUX_ARCH=arm64`; the file is then
`bin/microjira-linux-arm64`. Copy the file to the host, for example with
`scp bin/microjira-linux-amd64 <host>:/tmp/microjira`.

### Install

On the host, as root:

```sh
useradd --system --home-dir /var/lib/microjira --shell /usr/sbin/nologin microjira
install -d -o microjira -g microjira -m 0750 /var/lib/microjira
install -m 0755 /tmp/microjira /usr/local/bin/microjira
install -m 0600 /dev/null /etc/microjira.env
```

The data directory belongs to the user that runs the service: the writable-data-dir check stops the
start with a message that names the UID otherwise. Keep it on a local disk, not on NFS or SMB (see
"Data directory").

Put the variables of "Environment variables" into `/etc/microjira.env`, one `NAME=value` per line.
The password is the only required one:

```sh
MICROJIRA_PASSWORD=<password>
# MICROJIRA_TELEGRAM_TOKEN=<token>
```

`/etc/systemd/system/microjira.service`:

```ini
[Unit]
Description=microjira
After=network-online.target
Wants=network-online.target

[Service]
User=microjira
Group=microjira
EnvironmentFile=/etc/microjira.env
Environment=MICROJIRA_DATA_DIR=/var/lib/microjira
Environment=MICROJIRA_LISTEN_ADDR=0.0.0.0:8080
ExecStart=/usr/local/bin/microjira serve
Restart=always

[Install]
WantedBy=multi-user.target
```

```sh
systemctl daemon-reload
systemctl enable --now microjira
curl http://127.0.0.1:8080/healthz
```

`/healthz` answers `{"status":"ok","version":"…"}`. Open `http://<host>:8080`. Run the CLI as the
service user, for example
`sudo -u microjira MICROJIRA_DATA_DIR=/var/lib/microjira microjira backup --out /var/lib/microjira/backup.tar`.

### Update

On the development machine:

```sh
git pull
go tool task build:linux
scp bin/microjira-linux-amd64 <host>:/tmp/microjira
```

On the host, keep the previous binary next to the new one:

```sh
systemctl stop microjira
cp /usr/local/bin/microjira /usr/local/bin/microjira.prev
install -m 0755 /tmp/microjira /usr/local/bin/microjira
systemctl start microjira
curl http://127.0.0.1:8080/healthz
```

`/healthz` shows the new version. Pending migrations run at start, after a `pre-migrate-*.db` copy in
`/var/lib/microjira/backups/`.

### Roll back

```sh
systemctl stop microjira
cp /usr/local/bin/microjira.prev /usr/local/bin/microjira
systemctl start microjira
curl http://127.0.0.1:8080/healthz
```

An older binary refuses a database that a newer one has migrated. When the update ran a migration,
restore its `pre-migrate-*.db` copy before the start, as in "Restore an automatic copy"; changes made
after the update are then lost.

### Version check

`serve` refuses to start when the SPA inside the binary has no build stamp or a stamp other than the
binary version, and logs one line such as

```
level=ERROR msg="build version mismatch" error="embedded SPA version \"de0a2b9\" does not match binary version \"a61ea07\": run go tool task build"
```

Such a binary was built without rebuilding the SPA first (a plain `go build -tags embedspa` over an
old `web/dist`). `go tool task build:linux` is the fix. `journalctl -u microjira` shows the line.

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

### Cycle data in backups

The Cycle («Настройки» → «Цикл», off by default) is stored in the database like every other record and is
not encrypted at rest (ADR 0007). Every backup holds it: the automatic copies, the `pre-migrate-*` copies
and the full archives. «Удалить все данные цикла» deletes it from the database at once and compacts the
file, but older backups keep it: an automatic copy until it rotates out (up to 7 days), a `pre-migrate-*`
copy or a downloaded archive until it is deleted. Keep backups where only the Owner can read them, and open
the Instance over HTTPS (a reverse proxy, see "Public URL") or through a VPN.
