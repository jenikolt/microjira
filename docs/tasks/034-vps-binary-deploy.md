# 034 — VPS binary deploy and the SPA build-stamp guard

## Context

The Instance is deployed twice: the Docker path of 029 (image, compose example, README "Deploy with Docker") and the Owner's VPS, where a single `microjira` binary runs under systemd without Docker. The second path has no command and no guide, so its update was done by hand: build, copy the binary, restart.

On 2026-10-19 that VPS showed a permanent «Доступна новая версия» banner, and «Обновить» could not clear it. The cause was in the build, not in the browser: the binary reported `a61ea07-dirty` (the `git describe` of the build), while the SPA embedded in it came from an older `web/dist` and carried the stamp `de0a2b9-dirty`. `isNewVersion` of 031 compares the SPA's `VITE_APP_VERSION` build stamp with the `version` of `getMeta`; a reload returns the same embedded SPA, so the difference is permanent and the banner can never clear. Rebuilding `web/dist` and the binary from one `VERSION` fixed the deployment.

`web/dist` is git-ignored build output. `go tool task build` (001, 031) rebuilds the SPA before the Go build, and the Dockerfile (029) passes one `VERSION` to both stages, but every other `go build -tags embedspa` embeds whatever `web/dist` holds — silently. That is the gap this task closes: one documented Linux build command, and a binary that refuses to serve a SPA from another version.

## Goal

A VPS update is one command, `go tool task build:linux`, that rebuilds the SPA and cross-compiles the binary from one version string. A binary whose embedded SPA has no build stamp, or a stamp other than its own `main.version`, does not start: one ERROR line names both versions and `go tool task build`, and the process exits 1.

## Dependencies

- 001, 005, 029 and 031 are `done`. Assumed facts:
  - `Taskfile.yml` (001, 031): the top-level `vars.VERSION` is `git describe --tags --always --dirty`; `build` runs `task: build:web` and then `go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version={{.VERSION}}" -o bin/microjira{{exeExt}} ./cmd/microjira`; `build:web` runs `npm run build` in `web/` with `env: VITE_APP_VERSION: '{{.VERSION}}'`.
  - `web/package.json` (003): `"build": "vite build"`; Vite 8.3.4 empties `web/dist` at the start of a build.
  - `web/embed.go` (005): `//go:build embedspa`, `//go:embed all:dist`, `DistFS() fs.FS`; `web/embed_stub.go` (`!embedspa`) returns an `emptyFS` whose every `Open` reports `fs.ErrNotExist`. The `web` package has no test file today.
  - `cmd/microjira/main.go` (001, 005): `var version = "dev"` is set by `-X main.version`; `runServe` loads the configuration, builds `app.NewLogger(stdout, cfg)` and calls `app.Serve(ctx, cfg, logger, version)`; `run(ctx, args, stdout, stderr) int` is the testable entry of `main_test.go`.
  - `internal/app/app.go` (001, 002): `Serve` opens the data directory first and writes the `listening` line with the version; `NewLogger` writes to the `io.Writer` it is given.
  - `internal/spa/spa.go` (005): serves the embedded SPA with A-7 cache headers; `isFilePath` treats a name that contains a dot below the root as a file, so a `version.txt` at the root of the dist is served as a file and not as the `index.html` shell.
  - `web/vitest.config.ts` (032): `include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.mjs']`; `web/scripts/check-cyrillic.mjs` and its test show the shape of a Node script in this repo: named exports, `main()` guarded by `import.meta.url === pathToFileURL(process.argv[1]).href`, the test imports the exports.
  - `README.md` (029): "Deploy with Docker" sits between "Production build" and "Backup and restore". `docs/spec/architecture.md`: A-4 lists the commands, A-16 the build and Docker rules. A-2 pins Node 24.21.0 and Go 1.27.2; no version changes here.
  - `Dockerfile` (029): the `web` stage runs `RUN VITE_APP_VERSION=$VERSION npm run build` and the `build` stage gets the same `VERSION`; the image takes `web/dist` as the SPA. `.dockerignore` excludes `web/dist/`.
- If an earlier task used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `web/scripts/write-version.mjs` and its test: the stamp file of the SPA build.
- `web/package.json`: `build` writes the stamp after `vite build`.
- `web/embed.go` and `web/embed_stub.go`: `SPAVersion() (string, bool)`.
- `internal/app`: `CheckBuildVersion(binaryVersion, spaVersion string) error` and its unit tests.
- `cmd/microjira`: the guard in `runServe`.
- `Taskfile.yml`: `LINUX_ARCH` and `build:linux`.
- `docs/spec/architecture.md`: A-4 and A-16.
- `README.md`: "Deploy on a VPS without Docker".
- The task index.

## Out of scope

- The banner copy, its behavior and P-19 (031): `AppBanners.tsx`, `isNewVersion`, `reloadPage`, `web/src/**` do not change.
- The Docker image, `compose.example.yaml`, the `docker` and `docker:smoke` tasks (029): the stamp flows through the unchanged Dockerfile.
- API, `api/openapi.yaml` and every generated file.
- The Owner's VPS, its systemd unit and its data: this task ships the command and the guard; the Owner deploys.
- CI, git hooks, release artifacts, and `verify` starting to need Docker or a Linux host.

## Files

| Path | Action | Purpose |
|---|---|---|
| `Taskfile.yml` | modify | `LINUX_ARCH` var and the `build:linux` task |
| `web/package.json` | modify | `build` runs `write-version.mjs` after `vite build` |
| `web/scripts/write-version.mjs` | create | write `web/dist/version.txt`; fail on a missing or blank `VITE_APP_VERSION` |
| `web/scripts/write-version.test.mjs` | create | unit tests of the script |
| `web/embed.go` | modify | `SPAVersion()` from the embedded stamp |
| `web/embed_stub.go` | modify | `SPAVersion()` returns `("", false)` |
| `internal/app/version.go` | create | `CheckBuildVersion` and its doc comment |
| `internal/app/version_test.go` | create | table tests of the rule |
| `cmd/microjira/main.go` | modify | the guard in `runServe` |
| `docs/spec/architecture.md` | modify | A-4 rows, A-16 stamp rule |
| `README.md` | modify | the VPS section |

Generated (do not edit): none. No dependency is added.

## Contracts

### The build stamp file

- `web/package.json` gets `"build": "vite build && node scripts/write-version.mjs"`.
- `web/scripts/write-version.mjs` exports `writeStamp(distDir, value)` and runs `main()` only when executed directly, like `check-cyrillic.mjs` does.
  - `main()` reads `process.env.VITE_APP_VERSION`, trims it, and writes `version.txt` in `web/dist` with the trimmed value and no trailing newline (Go trims whitespace anyway).
  - A missing or blank variable writes one line to stderr — `VITE_APP_VERSION is not set: run go tool task build` — writes no file and sets exit code 1.
  - The write happens after `vite build`, so a failed Vite build leaves no stamp.
- A plain `vite build` (without the task) leaves no stamp; the guard in `cmd/microjira` then refuses to start that binary.

### `web.SPAVersion() (string, bool)`

- `embedspa`: `fs.ReadFile(dist, "dist/version.txt")`, then `strings.TrimSpace`; returns `(stamp, true)`. A failed read returns `("", true)`: an embedded SPA without a stamp is a build error, not "no SPA".
- `!embedspa`: returns `("", false)`. The stub binary of `task dev` and every Go test has no SPA.

### `app.CheckBuildVersion(binaryVersion, spaVersion string) error`

- `spaVersion == binaryVersion && spaVersion != ""` → `nil`.
- `spaVersion == ""` → `fmt.Errorf("the embedded SPA has no build stamp: run go tool task build")`.
- otherwise → `fmt.Errorf("embedded SPA version %q does not match binary version %q: run go tool task build", spaVersion, binaryVersion)`.

`cmd/microjira` `runServe` calls it after the logger exists and before `app.Serve`, so a broken binary fails before the data directory opens:

```go
if spaVersion, embedded := web.SPAVersion(); embedded {
	if err := app.CheckBuildVersion(version, spaVersion); err != nil {
		logger.Error("build version mismatch", "error", err)

		return 1
	}
}
```

No other subcommand checks: `version`, `healthcheck`, `seed` and `backup` never serve the SPA. A stub build passes, so `go test ./...` and `task dev` are unaffected.

### `build:linux`

- A top-level `vars.LINUX_ARCH: amd64`, overridable on the command line: `go tool task build:linux LINUX_ARCH=arm64`.
- The task sets `CGO_ENABLED=0`, `GOOS=linux` and `GOARCH={{.LINUX_ARCH}}`, runs `task: build:web` first, then
  `go build -tags embedspa,timetzdata -trimpath -ldflags "-X main.version={{.VERSION}}" -o bin/microjira-linux-{{.LINUX_ARCH}} ./cmd/microjira`.
- The task is not a dependency of `verify` (A-4 keeps Docker out of the gate as well), but its Verify line runs once in this task.

### Docs

- A-4: the `build` row mentions the stamp file; a new `build:linux` row reads "rebuild the SPA, then cross-compile the binary for linux/<LINUX_ARCH, amd64 by default> with the same `VERSION`; the VPS binary deploy".
- A-16: one bullet: the SPA build writes `web/dist/version.txt` with `VITE_APP_VERSION`; `web/embed.go` embeds it; `microjira serve` refuses to start when an embedded SPA has no stamp or a stamp other than `main.version`. A stale `web/dist` is therefore a failed start, not a banner that never clears.
- README: a section "Deploy on a VPS without Docker" after "Deploy with Docker", with four parts:
  - **Build**: `go tool task build:linux` writes `bin/microjira-linux-amd64` (`LINUX_ARCH=arm64` for an arm64 host).
  - **Install**: a `microjira` service user, a data directory owned by it (the UID rule of 029), `/etc/microjira.env` with the A-5 variables, the binary at `/usr/local/bin/microjira`, a systemd unit example (`EnvironmentFile=`, `Environment=MICROJIRA_DATA_DIR=…`, `MICROJIRA_LISTEN_ADDR=0.0.0.0:8080`, `ExecStart=/usr/local/bin/microjira serve`, `Restart=always`), `systemctl enable --now microjira`, then `curl http://127.0.0.1:8080/healthz`.
  - **Update**: `git pull`, `go tool task build:linux`, stop the service, copy the binary while keeping the previous one, start it, check `/healthz`.
  - **Version check**: the server refuses to start when the embedded SPA stamp differs from the binary version; that is a binary built without `build:web`, and `go tool task build:linux` is the fix.

## Steps

1. Create `web/scripts/write-version.mjs` and `web/scripts/write-version.test.mjs` as the Contracts say.
2. Change the `build` script in `web/package.json`.
3. Add `SPAVersion` to `web/embed.go` and `web/embed_stub.go`.
4. Create `internal/app/version.go` and `internal/app/version_test.go`.
5. Add the guard to `runServe` in `cmd/microjira/main.go`.
6. Add `LINUX_ARCH` and `build:linux` to `Taskfile.yml`.
7. Update `docs/spec/architecture.md` (A-4, A-16) and `README.md`.
8. Run the Verify commands. Then prove the guard with three runs and keep their output for the Report: a native embedspa build of a clean `web/dist` starts and serves the same string from `version`, `/healthz` and `/version.txt`; the same build with `web/dist/version.txt` overwritten (`wrong`) exits 1 with the mismatch line; with the file removed it exits 1 with the "no build stamp" line. Restore the dist with `go tool task build:web` after the two failure runs.
9. Append the Report (what changed, Decisions, the AC oracle table, the guard output) and set the status to `review` in the index.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | `go tool task build` produces a binary whose `version`, `GET /healthz` version and `GET /version.txt` are the same string, so `isNewVersion` is false and no new-version banner appears. | A-4 and A-16; the captured run in the Report; reviewer |
| AC-2 | An embedspa binary built from a `web/dist` with `version.txt` = `wrong` exits 1 on `serve` and prints one line with `wrong`, the real binary version and `go tool task build`. | A-16; the captured run; reviewer |
| AC-3 | An embedspa binary built from a `web/dist` without `version.txt` exits 1 and prints the "no build stamp" line. | A-16; the captured run; reviewer |
| AC-4 | A stub build (no `-tags embedspa`, what `task dev` and `go test ./...` use) starts and serves; the guard does not fire. | A-4 and A-16; `go tool task test`; the captured run; reviewer |
| AC-5 | `go tool task build:linux` writes `bin/microjira-linux-amd64` with `main.version` and the SPA stamp equal to `{{.VERSION}}`; on a Linux host that binary answers `/healthz` and `/version.txt` with that same string. | the task Contracts and A-4; the Owner's VPS deploy is the end-to-end proof |
| AC-6 | The Docker path is unchanged and still consistent: the `web` stage writes the stamp through `npm run build` with `VITE_APP_VERSION=$VERSION`, the `build` stage gets the same `VERSION`, and the `Dockerfile` does not change. | `Dockerfile` and the 029 Contracts/A-16; reviewer |
| AC-7 | The README section lets a reader build, install, update and roll back the binary deployment. | reviewer reads it; the Owner follows it on the next update |
| AC-8 | `go tool task verify` is green, `gen:check` is clean, no `web/src`, API or generated file changes, no dependency is added. | the command output |
| AC-9 | The A-4 and A-16 text and the code agree. | a reader of the spec against the diff (the reviewer on another model) |

## Verify

```
go tool task test:go:one PKG=./internal/app RUN=TestCheckBuildVersion
go tool task test:web:one FILE=scripts/write-version.test.mjs
go tool task build
go tool task build:linux
go tool task verify
```

The three guard runs of Step 8 are not part of `verify`: they overwrite and remove `web/dist/version.txt`, so `go tool task build:web` restores the dist afterwards.

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, generated code regenerated (none here), no dependency added, the Report written and the status set to `review`.

## Notes for the worker

- Do not touch `web/src/`, `AppBanners.tsx`, `isNewVersion`, `reloadPage`, `api/openapi.yaml`, the generated directories or the `Dockerfile`. The banner rule of 031 stays as it is; this task makes the two versions equal by construction and impossible to ship apart.
- Names: `SPAVersion`, `CheckBuildVersion`, `writeStamp`.
- `web/dist/version.txt` is served publicly at `/version.txt` with `Cache-Control: no-cache`, exactly as `/healthz` already exposes the version. That is accepted; record it under Decisions. Do not add a SPA route or UI for it.
- The guard runs before the data directory opens, so a broken binary fails without touching `data/` or `/var/lib`.
- With `-tags embedspa` and no `web/dist` the build already fails in 005; do not add a workaround.
- The mismatch proof uses a native build (`go build -tags embedspa,timetzdata -o tmp/microjira-mismatch.exe ./cmd/microjira`), because the development machine is Windows; the Linux artifact is built there, not run.
- Keep `verify` free of Docker and of `build:linux`: A-4's gate stays as it is.
- If the README unit would pin a path that is not true on a NAS or a non-systemd host, keep the section general and name systemd as one example; 029 already covers Docker and the NAS UID rule. Record the choice in the Report.
