#!/bin/sh
# Prints the fingerprint of docs/design/design.pen as saved on disk (headless pen CLI, no save()).
# Compare its "fingerprint" line with fingerprint.js run through Pencil MCP execute on the open editor.
# Exit 2 = the check did not run (tool error), never a mismatch.
set -eu
root=$(git rev-parse --show-toplevel)
here=$(dirname "$0")
out="$root/.dsh/.state/design/fingerprint"
mkdir -p "$out"
snippet=$(cat "$here/fingerprint.js")
case $snippet in *"'"*) echo "fingerprint-disk: fingerprint.js must not contain a single quote" >&2; exit 2 ;; esac
log=$(printf '%s\n' "execute({ input: '$snippet' })" "exit()" |
  pen interactive --out "$out/scratch.pen" --in "$root/docs/design/design.pen" 2>&1) || true
line=$(printf '%s\n' "$log" | grep -o 'fingerprint -\{0,1\}[0-9]\{1,\} -\{0,1\}[0-9]\{1,\} [0-9]\{1,\}' || true)
if [ -z "$line" ]; then
  printf 'fingerprint-disk: no fingerprint line (tool error, not a failed check 2(b)). pen output:\n%s\n' "$log" >&2
  exit 2
fi
printf '%s\n' "$line"
