#!/bin/sh
# Build microjira and update the Owner's VPS Instance (single binary, systemd).
# Run from the repository root. The procedure is described in
# .dsh/skills/deploy-vps/SKILL.md.

set -u

usage() {
	cat <<'EOF'
Usage: bash .dsh/skills/deploy-vps/scripts/update-vps.sh [options]

Build the SPA and the linux binary, back up the running Instance, swap the
binary under systemd, wait for /healthz and roll back on failure.

Options:
  --host HOST       VPS address; default: MICROJIRA_VPS_HOST, then .tmp/vps_access.txt
  --user USER       SSH user; default: MICROJIRA_VPS_USER or root
  --arch ARCH       linux architecture; default: MICROJIRA_VPS_ARCH or amd64
  --binary PATH     deploy an existing linux binary; skip verify and build
  --skip-verify     skip `go tool task verify`
  --force           deploy even when the server already runs this version
  --dry-run         check everything and print the plan; change nothing
  --help            print this message

The tree must be clean: the deployed version is `git describe --tags --always`.
EOF
}

die() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

step() {
	printf '==> %s\n' "$*"
}

REPO_ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || {
	printf 'error: not inside a git repository\n' >&2
	exit 1
}
cd "$REPO_ROOT" || exit 1

HOST=${MICROJIRA_VPS_HOST:-}
SSH_USER=${MICROJIRA_VPS_USER:-root}
ARCH=${MICROJIRA_VPS_ARCH:-amd64}
NEW_BINARY=
SKIP_VERIFY=0
FORCE=0
DRY_RUN=0

while [ $# -gt 0 ]; do
	case "$1" in
	--host)
		[ $# -ge 2 ] || die "--host needs a value"
		HOST=$2
		shift 2
		;;
	--user)
		[ $# -ge 2 ] || die "--user needs a value"
		SSH_USER=$2
		shift 2
		;;
	--arch)
		[ $# -ge 2 ] || die "--arch needs a value"
		ARCH=$2
		shift 2
		;;
	--binary)
		[ $# -ge 2 ] || die "--binary needs a value"
		NEW_BINARY=$2
		shift 2
		;;
	--skip-verify)
		SKIP_VERIFY=1
		shift
		;;
	--force)
		FORCE=1
		shift
		;;
	--dry-run)
		DRY_RUN=1
		shift
		;;
	--help | -h)
		usage
		exit 0
		;;
	*)
		usage >&2
		die "unknown option: $1"
		;;
	esac
done

for tool in git ssh scp awk sed grep sha256sum; do
	command -v "$tool" >/dev/null 2>&1 || die "required command not found: $tool"
done

if [ -z "$HOST" ] && [ -f .tmp/vps_access.txt ]; then
	HOST=$(awk -F': *' '$1 == "ip" { print $2; exit }' .tmp/vps_access.txt)
fi
[ -n "$HOST" ] || die "no VPS host: pass --host or set MICROJIRA_VPS_HOST"

TARGET=$SSH_USER@$HOST

VERSION=$(git describe --tags --always --dirty)
case "$VERSION" in
*-dirty) die "the working tree is dirty ($VERSION): commit before deploying" ;;
esac
[ -z "$(git status --porcelain)" ] || die "the working tree is not clean: commit or stash before deploying"

BRANCH=$(git rev-parse --abbrev-ref HEAD)
[ "$BRANCH" = "main" ] || step "warning: deploying branch $BRANCH, not main"

# --- remote helpers ----------------------------------------------------------

run_remote() {
	ssh -o BatchMode=yes -o ConnectTimeout=20 "$TARGET" "$@"
}

run_remote_script() {
	ssh -o BatchMode=yes -o ConnectTimeout=20 "$TARGET" sh -s -- "$@"
}

# --- preflight ---------------------------------------------------------------

step "checking SSH access to $TARGET"
run_remote true >/dev/null 2>&1 ||
	die "cannot ssh to $TARGET with key auth; accept the host key once with: ssh $TARGET true"

OLD_VERSION=$(run_remote '/usr/local/bin/microjira version' 2>/dev/null | tr -d '\r') ||
	die "cannot read /usr/local/bin/microjira version on $TARGET"
OLD_HEALTH=$(run_remote 'curl -fsS --max-time 5 http://127.0.0.1:8080/healthz' 2>/dev/null | tr -d '\r') || OLD_HEALTH=
step "server runs $OLD_VERSION; healthz: ${OLD_HEALTH:-unavailable}"

FREE_KB=$(run_remote "df -Pk / | awk 'NR==2 { print \$4 }'" 2>/dev/null | tr -d '\r')
case "$FREE_KB" in
'' | *[!0-9]*) die "cannot read free disk space on $TARGET" ;;
esac
[ "$FREE_KB" -gt 102400 ] || die "less than 100 MB free on the VPS root ($FREE_KB KB)"

if [ "$OLD_VERSION" = "$VERSION" ] && [ "$FORCE" = 0 ] && [ -z "$NEW_BINARY" ]; then
	step "the server already runs $VERSION; nothing to do (use --force to redeploy)"
	exit 0
fi

if [ "$DRY_RUN" = 1 ]; then
	if [ -n "$NEW_BINARY" ] && [ ! -f "$NEW_BINARY" ]; then
		die "binary not found: $NEW_BINARY"
	fi
	step "dry run: would deploy $VERSION to $TARGET, replacing $OLD_VERSION"
	if [ -z "$NEW_BINARY" ]; then
		step "dry run: would run the gate (unless --skip-verify), build the SPA and the linux/$ARCH binary"
	else
		step "dry run: would use the existing binary: $NEW_BINARY"
	fi
	step "dry run: would back up the Instance under /root, upload the binary, restart microjira and wait for /healthz"
	exit 0
fi

# --- build -------------------------------------------------------------------

if [ -n "$NEW_BINARY" ]; then
	[ -f "$NEW_BINARY" ] || die "binary not found: $NEW_BINARY"
	step "using an existing binary: $NEW_BINARY (verify and build skipped)"
else
	command -v go >/dev/null 2>&1 || die "required command not found: go"
	if [ "$SKIP_VERIFY" = 0 ]; then
		step "running the gate: go tool task verify"
		go tool task verify || die "go tool task verify failed: nothing was deployed"
	fi
	step "building the SPA (VITE_APP_VERSION=$VERSION)"
	go tool task build:web || die "the SPA build failed: nothing was deployed"
	grep -qaF "$VERSION" web/dist/assets/*.js ||
		die "the SPA build carries no $VERSION stamp: check web/dist and VITE_APP_VERSION"
	step "cross-compiling linux/$ARCH"
	CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH \
		go build -tags embedspa,timetzdata -trimpath \
		-ldflags "-X main.version=$VERSION" \
		-o "bin/microjira-linux-$ARCH" ./cmd/microjira ||
		die "go build failed: nothing was deployed"
	NEW_BINARY="bin/microjira-linux-$ARCH"
fi

BINARY_SHA=$(sha256sum "$NEW_BINARY" | awk '{ print $1 }')
BINARY_BYTES=$(wc -c <"$NEW_BINARY" | tr -d ' ')
step "binary: $NEW_BINARY ($BINARY_BYTES bytes, sha256 $BINARY_SHA)"

# --- backup ------------------------------------------------------------------

step "creating the pre-update backup on the VPS"
DEPLOY_DIR=$(run_remote_script <<'REMOTE'
set -eu
ts=$(date -u +%Y%m%d-%H%M)
oldver=$(/usr/local/bin/microjira version)
dir=/root/microjira-deploy-${ts}-pre-${oldver}
mkdir -p "$dir"
cp -a /usr/local/bin/microjira "$dir/microjira-${oldver}"
sha256sum /usr/local/bin/microjira | awk '{ print $1 }' > "$dir/sha256-old.txt"
/usr/local/bin/microjira version > "$dir/version-old.txt"
pw=$(sed -n 's/^MICROJIRA_PASSWORD=//p' /etc/microjira.env)
tok=$(sed -n 's/^MICROJIRA_TELEGRAM_TOKEN=//p' /etc/microjira.env)
MICROJIRA_PASSWORD="$pw" \
MICROJIRA_TELEGRAM_TOKEN="$tok" \
MICROJIRA_DATA_DIR=/var/lib/microjira \
	/usr/local/bin/microjira backup --out "$dir/data-pre-update.tar" 2>/dev/null
tar -tf "$dir/data-pre-update.tar" > "$dir/tar-list.txt"
tar -czf "$dir/data-dir.tar.gz" -C /var/lib/microjira .
echo "DEPLOY_DIR=$dir"
REMOTE
) || die "the pre-update backup failed: nothing was deployed"
DEPLOY_DIR=$(printf '%s\n' "$DEPLOY_DIR" | sed -n 's/^DEPLOY_DIR=//p' | tail -n 1 | tr -d '\r')
[ -n "$DEPLOY_DIR" ] || die "the pre-update backup reported no directory: nothing was deployed"
step "backup: $DEPLOY_DIR"

# --- upload ------------------------------------------------------------------

REMOTE_BIN=$DEPLOY_DIR/microjira-$VERSION
step "uploading the binary to $TARGET:$REMOTE_BIN"
scp -o BatchMode=yes -o ConnectTimeout=20 "$NEW_BINARY" "$TARGET:$REMOTE_BIN" ||
	die "scp failed: nothing was deployed"
REMOTE_SHA=$(run_remote "sha256sum $REMOTE_BIN | awk '{ print \$1 }'" 2>/dev/null | tr -d '\r')
[ "$REMOTE_SHA" = "$BINARY_SHA" ] ||
	die "checksum mismatch after upload: local $BINARY_SHA, remote ${REMOTE_SHA:-none}: nothing was deployed"

# --- install, restart, health, rollback --------------------------------------

step "installing the binary and restarting microjira"
CHECKS_FILE=$(mktemp) || die "mktemp failed"
if ! run_remote_script "$REMOTE_BIN" "$VERSION" "$OLD_VERSION" "$DEPLOY_DIR" >"$CHECKS_FILE" 2>&1 <<'REMOTE'
set -eu
newbin=$1
newver=$2
oldver=$3
dir=$4

put_binary() {
	cp "$1" /usr/local/bin/microjira.new
	chmod 0755 /usr/local/bin/microjira.new
	chown root:root /usr/local/bin/microjira.new
	mv -f /usr/local/bin/microjira.new /usr/local/bin/microjira
}

rollback() {
	echo "ROLLBACK: $1" >&2
	put_binary "$dir/microjira-$oldver"
	systemctl restart microjira || true
	sleep 2
	systemctl status microjira --no-pager | head -n 15 >&2 || true
	journalctl -u microjira -n 30 --no-pager >&2 || true
	exit 1
}

put_binary "$newbin"
systemctl restart microjira || rollback "systemctl restart failed"

healthy=0
i=0
while [ "$i" -lt 30 ]; do
	sleep 1
	if curl -fsS --max-time 2 http://127.0.0.1:8080/healthz >/tmp/microjira-deploy-health.json 2>/dev/null; then
		if grep -q "$newver" /tmp/microjira-deploy-health.json; then
			healthy=1
			break
		fi
	fi
	i=$((i + 1))
done
[ "$healthy" -eq 1 ] || rollback "health check did not report $newver after ${i}s"

echo "HEALTH=$(cat /tmp/microjira-deploy-health.json)"
echo "ACTIVE=$(systemctl is-active microjira)"
echo "BIN_VERSION=$(/usr/local/bin/microjira version)"
echo "RESTARTS=$(systemctl show microjira -p NRestarts --value)"
echo "MEMORY=$(systemctl show microjira -p MemoryCurrent --value)"
echo "ASSETS=$(curl -s http://127.0.0.1:8080/ | grep -o 'assets/index-[^"]*' | sort -u | tr '\n' ' ')"
echo "ERRORS=$(journalctl -u microjira --since -2min --no-pager | grep -ciE 'level=(ERROR|WARN)' || true)"
echo "DB_BYTES=$(stat -c %s /var/lib/microjira/microjira.db 2>/dev/null || wc -c < /var/lib/microjira/microjira.db)"
rm -f /tmp/microjira-deploy-health.json
REMOTE
then
	cat "$CHECKS_FILE" >&2
	rm -f "$CHECKS_FILE"
	die "the deploy failed on the VPS; the previous binary was restored"
fi
CHECKS=$(cat "$CHECKS_FILE")
rm -f "$CHECKS_FILE"

field() {
	printf '%s\n' "$CHECKS" | sed -n "s/^$1=//p" | tail -n 1
}

SERVER_VERSION=$(field BIN_VERSION)
[ "$SERVER_VERSION" = "$VERSION" ] ||
	die "the server reports $SERVER_VERSION after the update, expected $VERSION"

if command -v curl >/dev/null 2>&1; then
	PUBLIC_HEALTH=$(curl -fsS --max-time 10 "http://$HOST:8080/healthz" 2>/dev/null | tr -d '\r') || PUBLIC_HEALTH=
	case "$PUBLIC_HEALTH" in
	*"$VERSION"*) step "public health check: $PUBLIC_HEALTH" ;;
	*) step "warning: the public health check did not report $VERSION: ${PUBLIC_HEALTH:-no answer}" ;;
	esac
fi

step "deployed $OLD_VERSION -> $VERSION on $TARGET"
cat <<EOF
  health:   $(field HEALTH)
  service:  $(field ACTIVE), restarts: $(field RESTARTS), memory: $(field MEMORY) bytes
  errors:   $(field ERRORS) journal lines with ERROR/WARN since the restart
  assets:   $(field ASSETS)
  database: $(field DB_BYTES) bytes
  backup:   $DEPLOY_DIR
  rollback: ssh $TARGET 'cp $DEPLOY_DIR/microjira-$OLD_VERSION /usr/local/bin/microjira.new &&
            chmod 0755 /usr/local/bin/microjira.new &&
            mv -f /usr/local/bin/microjira.new /usr/local/bin/microjira &&
            systemctl restart microjira'
EOF
