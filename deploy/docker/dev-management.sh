#!/bin/bash
# Only the development server receives these optional settings. Never source
# user configuration, log a line or pass a value in the command arguments.
set -euo pipefail
readonly config="$1"
readonly setting_pattern='^CAMPUSOS_(ADMIN_EXTENSION_KEYS|MODEL_CATALOG|MAIL_RELAY|REGISTRATION|(MODEL_TOKEN|MAIL_TOKEN|MAIL_SEAL)_[A-Z0-9_]{1,48})='
shift
declare -A provided=()
while IFS= read -r line || [[ -n "$line" ]]; do
    line=${line%$'\r'}
    if [[ -z "$line" || "$line" == "#"* ]]; then
        continue
    fi
    if [[ ! "$line" =~ $setting_pattern ]]; then
        echo "Invalid dev management setting name." >&2
        exit 2
    fi
    key=${line%%=*}
    if [[ -n "${provided[$key]:-}" ]]; then
        echo "Duplicate dev management setting." >&2
        exit 2
    fi
    provided[$key]=1
    export "$line"
done < "$config"
exec "$@"
