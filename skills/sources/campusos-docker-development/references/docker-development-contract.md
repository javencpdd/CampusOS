# Development stack contract

The repository owns `compose.dev.yml`, `deploy/docker/.env.dev.example`, `deploy/docker/Dockerfile.dev` and `deploy/docker/dev-api.sh`. The Python launcher is the shared command implementation. Docker must support Linux containers and Compose v2.

| Operation | Expected behavior |
| --- | --- |
| `setup` | Create private settings, an optional management template and two credentials in `deploy/docker/.site-dev/` or a dedicated `CAMPUSOS_DEV_HOME`. Do not replace existing secrets |
| `setup --start` in Bash, `setup -Start` in PowerShell | Prepare and start the stack |
| `admin-init operator 管理员` | Prompt for the first administrator password in the terminal |
| `config`, `ps`, `logs api`, `status` | Check configuration, service state, logs and migration status |
| `build`, `up`, `rebuild` | Build dependencies, start or apply settings, or rebuild and start |
| `down` | Stop this project while preserving its volumes |

The optional private `management.env` holds development-only admin public keys and a test model catalog and tokens. Only the server loads it. Use one literal entry per line and never source or display it. The four public Help excerpts and the example admin manifest are mounted read-only in Docs.

The services are `database`, `api`, `web`, `admin` and `docs`. Default developer loopback ports are 18100, 3000, 3001 and 3002 for API, forum, management and documentation. PostgreSQL has no public listener. The operator logs in at `/admin/`. Check `/readyz` for the API.

Use distinct settings, project names, volumes and ports for experiments. Keep shared or production databases out of the dev watcher. If the module proxy cannot be reached and the host has the exact Go toolchain and module cache, use `CAMPUSOS_DEV_GO_STAGE=api-local` in this project's settings and rebuild. Avoid changing machine-wide proxy, Docker daemon or firewall settings.
