#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEMP_DIR="$(mktemp -d)"
NATIVE_TEST_PID=""
cleanup() {
  if [[ -n "$NATIVE_TEST_PID" ]]; then
    kill "$NATIVE_TEST_PID" 2>/dev/null || true
    wait "$NATIVE_TEST_PID" 2>/dev/null || true
  fi
  rm -rf "$TEMP_DIR"
}
trap cleanup EXIT

mkdir -p "$TEMP_DIR/bin"
cat >"$TEMP_DIR/bin/docker" <<'EOF'
#!/usr/bin/env bash
if [[ -n "${MOCK_DOCKER_LOG:-}" ]]; then
  printf '%s\n' "$*" >>"$MOCK_DOCKER_LOG"
fi
if [[ -n "${MOCK_MANAGED_CONFIG_LOG:-}" ]]; then
  printf '%s\n' "managed=${CAMPUSOS_DEV_MANAGED_ENV_FILE:-}" >>"$MOCK_MANAGED_CONFIG_LOG"
fi
case "${1:-} ${2:-}" in
  "compose version"|"info ") exit 0 ;;
esac
if [[ "${1:-}" == "compose" ]]; then
  if [[ "$*" == *" ps --services --status running api web admin docs plugin-ui"* ]] \
    && [[ "${MOCK_DOCKER_APPS_RUNNING:-false}" == "true" ]]; then
    printf 'api\nweb\nadmin\ndocs\nplugin-ui\n'
  elif [[ "$*" == *" ps -q postgres"* ]] && [[ "${MOCK_DOCKER_POSTGRES_RUNNING:-false}" == "true" ]]; then
    printf 'owned-postgres\n'
  fi
  exit 0
fi
exit 1
EOF
chmod +x "$TEMP_DIR/bin/docker"
cat >"$TEMP_DIR/bin/lsof" <<'EOF'
#!/usr/bin/env bash
exit 1
EOF
chmod +x "$TEMP_DIR/bin/lsof"

NEW_ENV="$TEMP_DIR/new.env"
PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$NEW_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/init.out"
test -f "$NEW_ENV"
grep -q 'Created local Docker development configuration' "$TEMP_DIR/init.out"

LEGACY_ENV="$TEMP_DIR/legacy.env"
cat >"$LEGACY_ENV" <<'EOF'
JWT_SECRET=legacy-shared-jwt
EMAIL_PROVIDER=smtp
EMAIL_SMTP_HOST=smtp.legacy.test
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USERNAME=legacy@example.test
EMAIL_SMTP_PASSWORD=legacy-secret-not-for-output
EMAIL_SMTP_FROM=legacy@example.test
EMAIL_SMTP_STARTTLS=true
DATABASE_DSN=postgres://must-not-be-imported.invalid/campusos
EOF
IMPORTED_ENV="$TEMP_DIR/imported.env"
PATH="$TEMP_DIR/bin:$PATH" \
  CAMPUSOS_DOCKER_DEV_ENV="$IMPORTED_ENV" \
  CAMPUSOS_DOCKER_DEV_IMPORT_SOURCE="$LEGACY_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/import.out"
grep -q 'Imported .* shared runtime setting(s)' "$TEMP_DIR/import.out"
grep -q '^JWT_SECRET=legacy-shared-jwt$' "$IMPORTED_ENV"
grep -q '^EMAIL_SMTP_HOST=smtp.legacy.test$' "$IMPORTED_ENV"
grep -q '^EMAIL_SMTP_PASSWORD=legacy-secret-not-for-output$' "$IMPORTED_ENV"
if grep -q '^DATABASE_DSN=' "$IMPORTED_ENV"; then
  echo "Legacy database DSN must not be imported into Docker development configuration." >&2
  exit 1
fi
if grep -q 'legacy-secret-not-for-output' "$TEMP_DIR/import.out"; then
  echo "Imported SMTP password was exposed in setup output." >&2
  exit 1
fi

PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$NEW_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/fake.out"
grep -q 'no verification email is sent' "$TEMP_DIR/fake.out"

INVALID_ENV="$TEMP_DIR/invalid.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$INVALID_ENV"
sed -i 's/^EMAIL_PROVIDER=.*/EMAIL_PROVIDER=smtp/' "$INVALID_ENV"
if PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$INVALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/invalid.out" 2>&1; then
  echo "SMTP configuration without host/from unexpectedly passed." >&2
  exit 1
fi
grep -q 'EMAIL_SMTP_HOST and EMAIL_SMTP_FROM are required' "$TEMP_DIR/invalid.out"

CONFLICT_ENV="$TEMP_DIR/conflict.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$CONFLICT_ENV"
sed -i 's/^CAMPUSOS_DEV_ADMIN_PORT=.*/CAMPUSOS_DEV_ADMIN_PORT=3000/' "$CONFLICT_ENV"
if PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$CONFLICT_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/conflict.out" 2>&1; then
  echo "Conflicting development ports unexpectedly passed." >&2
  exit 1
fi
grep -q 'CAMPUSOS_DEV_ADMIN_PORT conflicts with CAMPUSOS_DEV_WEB_PORT' "$TEMP_DIR/conflict.out"

EXPOSED_ENV="$TEMP_DIR/exposed.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$EXPOSED_ENV"
sed -i 's/^CAMPUSOS_DEV_BIND=.*/CAMPUSOS_DEV_BIND=0.0.0.0/' "$EXPOSED_ENV"
if PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$EXPOSED_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/exposed.out" 2>&1; then
  echo "Non-loopback development bind unexpectedly passed." >&2
  exit 1
fi
grep -q 'CAMPUSOS_DEV_BIND must remain 127.0.0.1' "$TEMP_DIR/exposed.out"

LAN_WITHOUT_OPT_IN_ENV="$TEMP_DIR/lan-without-opt-in.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$LAN_WITHOUT_OPT_IN_ENV"
sed -i 's/^CAMPUSOS_DEV_WEB_BIND=.*/CAMPUSOS_DEV_WEB_BIND=0.0.0.0/' "$LAN_WITHOUT_OPT_IN_ENV"
if PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$LAN_WITHOUT_OPT_IN_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/lan-without-opt-in.out" 2>&1; then
  echo "LAN UI bind without explicit opt-in unexpectedly passed." >&2
  exit 1
fi
grep -q 'CAMPUSOS_DEV_WEB_BIND=0.0.0.0 requires CAMPUSOS_DEV_ALLOW_LAN=true' "$TEMP_DIR/lan-without-opt-in.out"

LAN_ENV="$TEMP_DIR/lan.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$LAN_ENV"
sed -i \
  -e 's/^CAMPUSOS_DEV_ALLOW_LAN=.*/CAMPUSOS_DEV_ALLOW_LAN=true/' \
  -e 's/^CAMPUSOS_DEV_WEB_BIND=.*/CAMPUSOS_DEV_WEB_BIND=0.0.0.0/' \
  -e 's/^CAMPUSOS_DEV_ADMIN_BIND=.*/CAMPUSOS_DEV_ADMIN_BIND=0.0.0.0/' \
  -e 's/^CAMPUSOS_DEV_DOCS_BIND=.*/CAMPUSOS_DEV_DOCS_BIND=0.0.0.0/' \
  -e 's/^CAMPUSOS_DEV_PLUGIN_UI_BIND=.*/CAMPUSOS_DEV_PLUGIN_UI_BIND=0.0.0.0/' \
  "$LAN_ENV"
PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$LAN_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/lan.out"
grep -q 'LAN exposure is enabled for 4 UI service(s)' "$TEMP_DIR/lan.out"

VALID_ENV="$TEMP_DIR/valid.env"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$VALID_ENV"
sed -i \
  -e 's/^EMAIL_PROVIDER=.*/EMAIL_PROVIDER=smtp/' \
  -e 's/^EMAIL_SMTP_HOST=.*/EMAIL_SMTP_HOST=smtp.example.test/' \
  -e 's/^EMAIL_SMTP_USERNAME=.*/EMAIL_SMTP_USERNAME=mailer@example.test/' \
  -e 's/^EMAIL_SMTP_PASSWORD=.*/EMAIL_SMTP_PASSWORD=do-not-print-this-secret/' \
  -e 's/^EMAIL_SMTP_FROM=.*/EMAIL_SMTP_FROM=mailer@example.test/' \
  "$VALID_ENV"
PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" setup >"$TEMP_DIR/smtp.out"
grep -q 'Email provider: smtp (smtp.example.test:587' "$TEMP_DIR/smtp.out"
if grep -q 'do-not-print-this-secret' "$TEMP_DIR/smtp.out"; then
  echo "SMTP password was exposed in setup output." >&2
  exit 1
fi

MOCK_DOCKER_LOG="$TEMP_DIR/docker.log" PATH="$TEMP_DIR/bin:$PATH" \
  MOCK_DOCKER_APPS_RUNNING=true CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" stop-apps >"$TEMP_DIR/stop-apps.out"
grep -q 'Stopping Docker development application services: api web admin docs plugin-ui' "$TEMP_DIR/stop-apps.out"
grep -q 'stop api web admin docs plugin-ui' "$TEMP_DIR/docker.log"

MOCK_DOCKER_LOG="$TEMP_DIR/docker.log" PATH="$TEMP_DIR/bin:$PATH" \
  CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" infra-up >"$TEMP_DIR/infra-up.out"
grep -q 'up -d --wait --wait-timeout 600 postgres redis nats' "$TEMP_DIR/docker.log"

# Exercise Docker-only migration dispatch without relying on the host's Go
# installation or a CLI left in the checkout.
mkdir -p "$TEMP_DIR/migration-repo/scripts" "$TEMP_DIR/migration-repo/deploy/docker" "$TEMP_DIR/docker-only-bin"
cp "$ROOT_DIR/scripts/docker-dev.sh" "$TEMP_DIR/migration-repo/scripts/"
cp "$ROOT_DIR/deploy/docker/.env.dev.example" "$TEMP_DIR/migration-repo/deploy/docker/"
for program in bash dirname awk sed uname id tr grep; do
  ln -s "$(command -v "$program")" "$TEMP_DIR/docker-only-bin/$program"
done
ln -s "$TEMP_DIR/bin/docker" "$TEMP_DIR/docker-only-bin/docker"
MOCK_DOCKER_LOG="$TEMP_DIR/migrate-docker.log" MOCK_DOCKER_POSTGRES_RUNNING=true \
  PATH="$TEMP_DIR/docker-only-bin" CAMPUSOSCTL= CAMPUSOS_RESET_CONFIRM= CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$TEMP_DIR/migration-repo/scripts/docker-dev.sh" migrate check >"$TEMP_DIR/migrate.out"
grep -Fq 'run --rm --no-deps --pull never -T --entrypoint bash -e PSQL_MODE=host -e CAMPUSOS_RESET_CONFIRM= api' "$TEMP_DIR/migrate-docker.log"
grep -Fq 'campusos-migrate check' "$TEMP_DIR/migrate-docker.log"

# PowerShell is optional on a Linux development host; use the actual shell
# when available to verify the public Windows-compatible command contract.
if command -v pwsh >/dev/null 2>&1; then
  MOCK_DOCKER_LOG="$TEMP_DIR/migrate-powershell.log" MOCK_DOCKER_POSTGRES_RUNNING=true \
    PATH="$TEMP_DIR/bin:$PATH" CAMPUSOS_RESET_CONFIRM= CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
    pwsh -NoProfile -File "$ROOT_DIR/scripts/docker-dev.ps1" migrate check >"$TEMP_DIR/migrate-powershell.out"
  grep -Fq 'run --rm --no-deps --pull never -T --entrypoint bash -e PSQL_MODE=host -e CAMPUSOS_RESET_CONFIRM= api' "$TEMP_DIR/migrate-powershell.log"
  grep -Fq 'campusos-migrate check' "$TEMP_DIR/migrate-powershell.log"
fi

mkdir -p "$TEMP_DIR/native/scripts" "$TEMP_DIR/run"
cat >"$TEMP_DIR/native/scripts/start-dev.sh" <<'EOF'
#!/usr/bin/env bash
sleep 30
EOF
chmod +x "$TEMP_DIR/native/scripts/start-dev.sh"
"$TEMP_DIR/native/scripts/start-dev.sh" &
NATIVE_TEST_PID="$!"
printf '%s\n' "$NATIVE_TEST_PID" >"$TEMP_DIR/run/native-dev.pid"
CAMPUSOS_RUN_DIR="$TEMP_DIR/run" CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  PATH="$TEMP_DIR/bin:$PATH" MOCK_DOCKER_LOG="$TEMP_DIR/docker.log" \
  "$ROOT_DIR/scripts/docker-dev.sh" up >"$TEMP_DIR/native-to-docker.out"
wait "$NATIVE_TEST_PID" 2>/dev/null || true
if kill -0 "$NATIVE_TEST_PID" 2>/dev/null; then
  echo "Tracked native development process was not stopped." >&2
  exit 1
fi
NATIVE_TEST_PID=""
grep -q 'Stopping native CampusOS development services' "$TEMP_DIR/native-to-docker.out"
grep -q 'up -d --no-build --wait --wait-timeout 600' "$TEMP_DIR/docker.log"
test ! -e "$TEMP_DIR/run/native-dev.pid"

MOCK_DOCKER_LOG="$TEMP_DIR/rebuild-docker.log" PATH="$TEMP_DIR/bin:$PATH" \
  CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" rebuild >"$TEMP_DIR/rebuild.out"
grep -q 'Rebuilding Docker development application images before startup' "$TEMP_DIR/rebuild.out"
grep -q 'up -d --build --force-recreate --wait --wait-timeout 600 plugin-ui api web admin docs' "$TEMP_DIR/rebuild-docker.log"

# A custom deployment must never edit the standard deployment's environment.
MOCK_MANAGED_CONFIG_LOG="$TEMP_DIR/custom-managed.log" PATH="$TEMP_DIR/bin:$PATH" \
  CAMPUSOS_DOCKER_DEV_ENV="$VALID_ENV" \
  "$ROOT_DIR/scripts/docker-dev.sh" config >"$TEMP_DIR/custom-managed.out"
grep -qx 'managed=' "$TEMP_DIR/custom-managed.log"

# Standard local configuration maps to the fixed, bind-mounted container path.
MOCK_MANAGED_CONFIG_LOG="$TEMP_DIR/standard-managed.log" PATH="$TEMP_DIR/bin:$PATH" \
  CAMPUSOS_DOCKER_DEV_ENV="$ROOT_DIR/deploy/docker/.env.dev.local" \
  "$ROOT_DIR/scripts/docker-dev.sh" ps >"$TEMP_DIR/standard-managed.out"
grep -qx 'managed=/workspace/deploy/docker/.env.dev.local' "$TEMP_DIR/standard-managed.log"

echo "Docker development setup guidance tests passed."
