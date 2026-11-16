#!/usr/bin/env bash
# Container-side Linux helper, shared by every host platform.
set -euo pipefail
export LC_ALL=C
umask 077
file="${1:?log path required}"
limit="${CAMPUSOS_LOG_MAX_BYTES:-10485760}"
keep="${CAMPUSOS_LOG_KEEP:-3}"
[[ "$limit" =~ ^[1-9][0-9]{0,8}$ && "$keep" =~ ^[1-9][0-9]?$ ]] || {
  echo 'Invalid file log retention settings' >&2; exit 2;
}
[[ ! -L "$file" && ( ! -e "$file" || -f "$file" ) ]] || exit 2
mkdir -p "$(dirname "$file")"
size=0
[[ ! -f "$file" ]] || size="$(wc -c < "$file")"
exec 3>>"$file"
rotate() {
  exec 3>&-
  local n
  for ((n=keep; n>1; n--)); do
    [[ ! -L "$file.$n" && ! -L "$file.$((n-1))" ]] || exit 2
    [[ ! -f "$file.$((n-1))" ]] || mv -f -- "$file.$((n-1))" "$file.$n"
  done
  [[ ! -L "$file.1" ]] || exit 2
  mv -f -- "$file" "$file.1"
  exec 3>>"$file"
  size=0
}
while IFS= read -r line || [[ -n "$line" ]]; do
  printf '%s\n' "$line"
  bytes=$((${#line}+1))
  (( size == 0 || size+bytes <= limit )) || rotate
  # Preserve the full line on stdout; bound unusually large single file records.
  if (( bytes > limit )); then
    if (( limit == 1 )); then line=''; else line="${line: -$((limit-1))}"; fi
    bytes="$limit"
  fi
  printf '%s\n' "$line" >&3
  size=$((size+bytes))
done
