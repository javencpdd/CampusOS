---
name: campusos-docker-development
description: Diagnose and verify the isolated CampusOS Docker development environment on PowerShell and Bash. Use for first setup, developer ports, service status, reloads, credential separation, module caching and changes to compose.dev.yml, scripts/docker-dev.* or scripts/docker_dev.py.
---

# CampusOS Docker Development

> 更新时间：2027-01-01

Read the [development contract](references/docker-development-contract.md) and `docs-site/deployment/docker-development.md`. Check the working tree, Docker context, Compose availability, selected dev project and occupied ports. Keep unrelated projects and volumes untouched.

## Workflow

1. Identify whether the task concerns the dev stack or a verified release. Production settings live under `deploy/docker/modular`.
2. Use `./scripts/docker-dev.sh` or `.\scripts\docker-dev.ps1`. Both enter `scripts/docker_dev.py`. Check `config`, `ps`, `status` and the relevant service logs without copying secrets into output.
3. New isolated fixtures use a fresh `CAMPUSOS_DEV_HOME` and unique project name and ports. Existing projects retain their settings. Avoid printing generated credentials or reading arbitrary local dotenv files.
4. Source-only edits use Vite or the dev API watcher. Apply settings with `up`. Rebuild for dependency, workspace, base image and build-configuration changes. Investigate image pulls and dependency cache misses separately.
5. Run `make docker-dev-test docker-deploy-check` and relevant isolated HTTP/browser checks. Check Bash syntax and PowerShell parsing when changing launchers. Verify both platforms independently when available.
6. Update the Docker development guide, root quick start and relevant progress record. Report actual platforms, port bindings, preserved resources and any unavailable native test.
