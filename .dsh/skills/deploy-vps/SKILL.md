---
name: deploy-vps
description: Update the running microjira Instance on the Owner's VPS (one binary under systemd, no Docker) - run the gate, build the SPA and a linux binary from one version string, back up the previous binary and data, swap the binary, restart the service, wait for /healthz, roll back on failure and report. Use for "обнови приложение на сервере", "update the server", "/deploy-vps", "deploy to VPS".
whenToUse: The Owner asks to update or redeploy the Instance on the VPS, or a finished change must reach that host.
---

# Deploy the microjira Instance on the VPS

The Instance is deployed twice (034): the Docker path of 029 and the Owner's VPS, where a single
`/usr/local/bin/microjira` binary runs under systemd without Docker. This skill owns the second path.
`README.md` gets the Owner-facing "Deploy on a VPS without Docker" section in 034; until then this
skill is the procedure. Merging, rebasing and pushing stay with the Owner (AGENTS.md).

## Facts

| Item | Value |
|---|---|
| Host | not in the repo: `MICROJIRA_VPS_HOST`, `--host`, or the `ip:` line of `.tmp/vps_access.txt` (gitignored) |
| SSH | key auth as `root` by default (`MICROJIRA_VPS_USER`, `--user`); never a password prompt |
| Service | `microjira.service`, `ExecStart=/usr/local/bin/microjira serve`, `Restart=always` |
| Data | `/var/lib/microjira` (SQLite + attachments + backups); `/etc/microjira.env` holds the password and the Bot token |
| Port | plain HTTP `:8080` (ADR 0005); `/healthz` answers `{"status":"ok","version":"<build>"}` |
| Version | `git describe --tags --always --dirty`; `-X main.version` and `VITE_APP_VERSION` must be the same string (031) |
| Update | binary swap + `systemctl restart`; migrations run at start with a pre-migrate copy, and an older binary refuses a database written by a newer one |

## Procedure

1. Make sure the checkout is `main`, clean, and the change is merged.
2. Run the updater from the repository root:

   ```sh
   bash .dsh/skills/deploy-vps/scripts/update-vps.sh
   ```

   Options: `--dry-run` (checks and plan only), `--skip-verify`, `--binary PATH` (deploy an existing
   linux binary), `--force` (same version), `--host`, `--user`, `--arch`.

3. The script does, in order:
   - preflight: clean tree, version, SSH access, current version and `/healthz`, at least 100 MB free;
   - gate: `go tool task verify` (unless `--skip-verify`);
   - build: `go tool task build:web`; check that the SPA bundle carries `$VERSION`; then
     `CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -tags embedspa,timetzdata -trimpath
     -ldflags "-X main.version=$VERSION" -o bin/microjira-linux-$ARCH ./cmd/microjira`;
   - backup on the VPS in `/root/microjira-deploy-<YYYYmmdd-HHMM>-pre-<oldversion>/`: the running
     binary and its sha256, `data-pre-update.tar` from `microjira backup` (a consistent database
     snapshot), and `data-dir.tar.gz` of `/var/lib/microjira`;
   - upload the binary with `scp` and compare its sha256 on the host;
   - install through rename (`cp` to `microjira.new`, then `mv`) so the running executable is never
     truncated, then `systemctl restart microjira`;
   - wait up to 30 s for `/healthz` to report the new version; on failure reinstall the previous
     binary, restart, print the status and the last journal lines, and exit 1;
   - post checks: `systemctl is-active`, `NRestarts`, memory, new SPA asset names, ERROR/WARN count
     in the journal, database size, and a public `http://<host>:8080/healthz` when `curl` exists.
4. Report to the Owner: version from -> to, binary size and sha256, backup directory, health line,
   new asset names and the rollback command. Say that an open browser tab shows the «Доступна новая
   версия» banner and «Обновить» fetches the new SPA.
5. Visual check when the change is visual: open `http://<host>:8080` or capture a screenshot; an
   agent without image input must not claim that the UI looks right.

## Rollback

A successful deploy is kept. To go back by hand:

```sh
ssh <user>@<host> 'cp <deploy-dir>/microjira-<oldversion> /usr/local/bin/microjira.new &&
  chmod 0755 /usr/local/bin/microjira.new &&
  mv -f /usr/local/bin/microjira.new /usr/local/bin/microjira &&
  systemctl restart microjira'
```

The database is not reverted: migrations run forward only and an older binary refuses a newer
database. Restore `data-pre-update.tar` only when the schema really must go back; restoring data is
the Owner's decision (AGENTS.md, Ambiguity).

## Rules

- Deploy only a clean, committed tree. The version string is the commit identity; a dirty build
  cannot be reproduced and the SPA banner can stick.
- Never put the host, the password or the Bot token into the repository. `.tmp/` is gitignored and
  the script only reads its `ip:` line.
- The gate is `go tool task verify`; `--skip-verify` is for a redeploy of an unchanged commit.
- `--binary` trusts the caller: the script cannot read the embedded SPA stamp, so use it to redeploy
  a known artifact, not to skip the gate for new code.
- The first connection must accept the host key (`ssh <host> true`). `BatchMode=yes` turns an
  unknown key into a clear failure instead of a prompt.
- On the Windows dev machine the DSH sandbox blocks writes to `web/dist`, `bin` and generated code,
  and it blocks Git Bash itself. Run the script once with a wider sandbox permission; that is the
  environment, not a script failure.
- 034 is still `todo`: there is no `go tool task build:linux` and no SPA build-stamp guard yet. The
  script reproduces both. When 034 lands, replace the build block with `go tool task build:linux`
  and the stamp check with the binary's own guard; keep the backup, swap, health and rollback steps.
