#!/usr/bin/env bash
# Prepare only the dedicated host bind; never recursively change existing files.
set -euo pipefail
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKUP_DIR="$ROOT_DIR/backups/database/deploy"
for part in "$ROOT_DIR/backups" "$ROOT_DIR/backups/database" "$BACKUP_DIR"; do
  if [[ -L "$part" ]]; then echo 'Database backup directory must not be a symlink.' >&2; exit 2; fi
done
umask 077
mkdir -p "$BACKUP_DIR"
HOST_BACKUP_DIR="$BACKUP_DIR"
if command -v cygpath >/dev/null 2>&1; then HOST_BACKUP_DIR="$(cygpath -m "$BACKUP_DIR")"; fi
MSYS_NO_PATHCONV=1 docker run --rm --pull never --network none --read-only --user 0:0 \
  --cap-drop ALL --cap-add CHOWN --cap-add FOWNER --security-opt no-new-privileges:true \
  --mount "type=bind,source=$HOST_BACKUP_DIR,target=/backup" --entrypoint /bin/sh "$1" \
  -c 'chown 10001:10001 /backup && chmod 0700 /backup'
