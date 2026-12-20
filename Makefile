.PHONY: build run dev dev-all test lint clean contracts contracts-check error-contract-check observability-check v13-reliability-observability-check v13-capacity-check v13-capacity-drill appearance-delivery-check docker-deploy-check line-endings-check docs-links readme-check version-check architecture-check database-er database-er-check reliability-check outbox-check failure-injection-check v12-failure-injection-check structured-thread-check mutual-aid-check secondhand-check identity-email-check identity-challenge-check identity-registration-check identity-session-check identity-recovery-check identity-admin-account-check email-delivery-check category-hierarchy-check frontend-budget data-governance-check generated-files-check v1-database-baseline-check v12-01a-authorization-audit-drill v12-01a-plugin-version-drill v12-01a-active-version-drill v12-01a-exit-drill v11-attachment-migration-check v11-asset-governance-migration-check v14-baseline-check v14-storage-check v14-schedule-check v14-documents-check v13-baseline-check database-check backup restore-drill release-check migrate-up migrate-down migrate-reset migrate-status migrate-check docker-up docker-infra-up docker-tools-up docker-down docker-dev-build docker-dev-up docker-dev-rebuild docker-dev-down docker-dev-test docker-deploy-init docker-deploy-build docker-deploy-up docker-deploy-down web-dev web-build admin-dev admin-build docs-dev docs-build

# 构建
build:
	go build -o bin/campusos-server ./cmd/server/main.go

# 运行
run: build
	./bin/campusos-server

# 开发热重载
dev:
	air

dev-all:
	./scripts/start-dev.sh

# 测试
test:
	go test ./... -v -count=1

# 测试覆盖率
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# 代码检查
lint:
	golangci-lint run ./...

contracts:
	go run ./cmd/campusos-contracts --write

contracts-check: plugin-v5-check v12-principal-contract-check v12-thread-policy-contract-check v12-thread-owner-read-contract-check v12-board-delegation-contract-check v12-plugin-v5-shape-contract-check v12-plugin-v5-consumes-contract-check v12-plugin-v5-provides-contract-check v12-plugin-v5-resource-install-contract-check v12-plugin-v5-config-contract-check v12-resource-policy-contract-check v12-identity-domains-contract-check v12-plugin-v5-manifest-contract-check v12-plugin-v5-dispatch-contract-check v12-plugin-v5-events-contract-check v12-scope-delegation-contract-check v12-integration-access-contract-check v12-g1-replacement-map-check v12-g1-exit-check
	node scripts/check-v12-03b-installation-contract.mjs
	node scripts/check-v12-integration-runtime-contract.mjs
	node scripts/check-v12-g1-current-compat.mjs
	go run ./cmd/campusos-contracts --check
	go run ./cmd/campusos-capability-contract

.PHONY: v12-principal-contract-check
v12-principal-contract-check:
	node scripts/check-v12-principal-contract.mjs

.PHONY: v12-integration-access-contract-check
v12-integration-access-contract-check:
	node scripts/check-v12-integration-access-contract.mjs

.PHONY: v12-thread-policy-contract-check
v12-thread-policy-contract-check:
	node scripts/check-v12-thread-policy-contract.mjs

.PHONY: v12-thread-owner-read-contract-check
v12-thread-owner-read-contract-check:
	node scripts/check-v12-thread-owner-read-contract.mjs

.PHONY: v12-board-delegation-contract-check
v12-board-delegation-contract-check:
	node scripts/check-v12-board-delegation-contract.mjs

.PHONY: v12-plugin-v5-shape-contract-check
v12-plugin-v5-shape-contract-check:
	node scripts/check-v12-plugin-v5-shape-contract.mjs

.PHONY: v12-plugin-v5-consumes-contract-check
v12-plugin-v5-consumes-contract-check:
	node scripts/check-v12-plugin-v5-consumes-contract.mjs

.PHONY: v12-plugin-v5-provides-contract-check
v12-plugin-v5-provides-contract-check:
	node scripts/check-v12-plugin-v5-provides-contract.mjs

.PHONY: v12-plugin-v5-resource-install-contract-check
v12-plugin-v5-resource-install-contract-check:
	node scripts/check-v12-plugin-v5-resource-install-contract.mjs

.PHONY: v12-plugin-v5-config-contract-check
v12-plugin-v5-config-contract-check:
	node scripts/check-v12-plugin-v5-config-contract.mjs

.PHONY: v12-resource-policy-contract-check
v12-resource-policy-contract-check:
	node scripts/check-v12-resource-policy-contract.mjs

.PHONY: v12-identity-domains-contract-check
v12-identity-domains-contract-check:
	node scripts/check-v12-identity-domains-contract.mjs

.PHONY: v12-plugin-v5-manifest-contract-check
v12-plugin-v5-manifest-contract-check:
	node scripts/check-v12-plugin-v5-manifest-contract.mjs

.PHONY: v12-plugin-v5-dispatch-contract-check
v12-plugin-v5-dispatch-contract-check:
	node scripts/check-v12-plugin-v5-dispatch-contract.mjs

.PHONY: v12-plugin-v5-events-contract-check
v12-plugin-v5-events-contract-check:
	node scripts/check-v12-plugin-v5-events-contract.mjs

.PHONY: v12-scope-delegation-contract-check
v12-scope-delegation-contract-check:
	node scripts/check-v12-scope-delegation-contract.mjs

.PHONY: v12-g1-replacement-map-check
v12-g1-replacement-map-check:
	node scripts/check-v12-04-cutover.mjs

.PHONY: v12-g1-exit-check
v12-g1-exit-check:
	node scripts/check-v12-g1-exit.mjs

.PHONY: plugin-v5-check
plugin-v5-check:
	go run ./cmd/campusos-plugin-v5-check -root plugins

.PHONY: qqbot-check
qqbot-check:
	node integrations/napcat-campusos/tools/catalog.mjs --check
	node --test integrations/napcat-campusos/tests/*.test.mjs
	python3 -m unittest scripts/test_napcat_group.py

.PHONY: capability-contract-write
capability-contract-write:
	go run ./cmd/campusos-capability-contract --write

error-contract-check:
	go test ./pkg/apperror ./pkg/response ./pkg/middleware -count=1
	python3 scripts/check-error-contracts.py

observability-check:
	go test ./pkg/observability ./internal/platform/observability -count=1
	go run ./cmd/campusos-contracts --check

v13-reliability-observability-check:
	bash scripts/check-v13-reliability-observability.sh

v13-capacity-check:
	bash scripts/check-v13-capacity-gate.sh

v13-capacity-drill:
	bash scripts/v13-capacity-drill.sh

appearance-delivery-check:
	bash scripts/check-v13-appearance-delivery.sh

docker-deploy-check:
	bash scripts/check-docker-deployment.sh

line-endings-check:
	python3 scripts/check-line-endings.py

docs-links:
	python3 scripts/check-doc-links.py

readme-check:
	python3 skills/sources/campusos-readme-update/scripts/audit_readme_structure.py --root .
	python3 skills/sources/campusos-readme-update/scripts/check_readme_links.py --root . README.md docs/README.md

version-check:
	python3 -m unittest scripts/test_version_sync.py
	python3 scripts/check-version-sync.py

architecture-check:
	python3 scripts/check-architecture-boundaries.py
	python3 scripts/check-frontend-boundaries.py
	python3 scripts/test-architecture-checks.py
	python3 skills/sources/campusos-data-architecture-sync/scripts/check_architecture_sync.py --root .
	python3 migrations/tools/generate_er.py --check
	python3 scripts/generate-architecture-schema.py --check
	python3 -m unittest scripts/test_architecture_schema.py

database-er:
	python3 migrations/tools/generate_er.py
	python3 scripts/generate-architecture-schema.py

database-er-check:
	python3 migrations/tools/generate_er.py --check
	python3 scripts/generate-architecture-schema.py --check

reliability-check:
	python3 scripts/check-reliability-boundaries.py

outbox-check:
	./scripts/check-outbox.sh

failure-injection-check:
	./scripts/check-failure-injection.sh

v12-failure-injection-check:
	./scripts/check-v12-failure-injection.sh

identity-email-check:
	./scripts/check-identity-email.sh

identity-challenge-check:
	./scripts/check-identity-challenge.sh

identity-registration-check:
	./scripts/check-identity-registration.sh

identity-session-check:
	./scripts/check-identity-session.sh

identity-recovery-check:
	./scripts/check-identity-recovery.sh

identity-admin-account-check:
	go test ./internal/modules/core/identity/... -count=1

email-delivery-check:
	./scripts/check-email-delivery.sh

category-hierarchy-check:
	./scripts/check-category-hierarchy.sh

structured-thread-check:
	./scripts/check-structured-thread.sh

mutual-aid-check:
	./scripts/check-mutual-aid.sh

secondhand-check:
	./scripts/check-secondhand.sh

frontend-budget:
	python3 scripts/check-frontend-bundles.py

data-governance-check:
	python3 scripts/check-data-governance.py
	python3 scripts/test-data-governance.py
	./scripts/test-v10-layout-migration.sh

generated-files-check:
	python3 scripts/check-generated-files.py

v1-database-baseline-check:
	bash scripts/test-v1-database-baseline.sh

v11-attachment-migration-check:
	bash scripts/test-v1-database-baseline.sh

v11-asset-governance-migration-check:
	bash scripts/test-v1-database-baseline.sh

v13-baseline-check:
	go test ./cmd/campusos-baseline -count=1
	go run ./cmd/campusos-baseline --root . >/dev/null

# v14 gates are small and composable: release-check invokes all of them, while
# developers can run the affected gate after a focused change.
v14-baseline-check:
	go test ./cmd/campusos-baseline -count=1
	go run ./cmd/campusos-baseline --root . >/dev/null

v14-storage-check:
	go test ./internal/modules/core/userstorage -count=1

v14-schedule-check:
	go test ./internal/modules/core/academicterm ./internal/modules/features/schedule -count=1

v14-documents-check:
	go test ./internal/modules/core/contenteditor ./internal/modules/features/personaldocuments -count=1

database-check:
	./scripts/database-check.sh all
	$(MAKE) v1-database-baseline-check

v12-01a-authorization-audit-drill:
	bash scripts/v12-01a-authorization-audit-drill.sh

v12-01a-plugin-version-drill:
	bash scripts/v12-01a-plugin-version-drill.sh

v12-01a-active-version-drill:
	bash scripts/v12-01a-active-version-drill.sh

v12-01a-exit-drill:
	bash scripts/v12-01a-exit-drill.sh

backup:
	./scripts/backup.sh

restore-drill:
	./scripts/restore-drill.sh

.PHONY: plugin-v5-release-check
plugin-v5-release-check:
	python3 scripts/check-v5-release-authors.py $(if $(V5_RELEASE_WORK),--work "$(V5_RELEASE_WORK)")

.PHONY: release-database-check
release-database-check:
	python3 scripts/check-release-database.py $(if $(RELEASE_DB_WORK),--work "$(RELEASE_DB_WORK)")

.PHONY: release-database-drill
release-database-drill:
	python3 scripts/test-release-database-gate.py $(if $(RELEASE_DB_DRILL_WORK),--work "$(RELEASE_DB_DRILL_WORK)")

.PHONY: release-capacity-check
release-capacity-check:
	python3 scripts/check-release-capacity.py $(if $(RELEASE_CAPACITY_WORK),--work "$(RELEASE_CAPACITY_WORK)")

.PHONY: release-restore-check
.PHONY: required-postgres-check required-plugin-runtime-check
required-postgres-check:
	python3 scripts/check-required-postgres.py

required-plugin-runtime-check:
	python3 scripts/check-required-postgres.py --plugin-runtime

release-restore-check:
	python3 scripts/check-release-restore.py $(if $(RELEASE_RESTORE_WORK),--work "$(RELEASE_RESTORE_WORK)")

.PHONY: release-restore-drill
release-restore-drill:
	python3 scripts/test-release-restore-gate.py $(if $(RELEASE_RESTORE_DRILL_WORK),--work "$(RELEASE_RESTORE_DRILL_WORK)")

.PHONY: release-restore-docker-check release-restore-docker-drill
release-restore-docker-check:
	python3 scripts/check-release-restore.py --backend docker $(if $(RELEASE_RESTORE_WORK),--work "$(RELEASE_RESTORE_WORK)")

release-restore-docker-drill:
	python3 scripts/test-release-restore-gate.py --backend docker $(if $(RELEASE_RESTORE_DRILL_WORK),--work "$(RELEASE_RESTORE_DRILL_WORK)")

.PHONY: release-browser-check
release-browser-check:
	python3 scripts/check-release-restore.py --browser $(if $(RELEASE_BROWSER_WORK),--work "$(RELEASE_BROWSER_WORK)")

release-check:
	./scripts/release-check.sh

# 清理
clean:
	rm -rf bin/ tmp/ coverage.out coverage.html

# 数据库迁移
migrate-up:
	./scripts/migrate.sh up

migrate-down:
	./scripts/migrate.sh down

migrate-reset:
	./scripts/migrate.sh reset

migrate-status:
	./scripts/migrate.sh status

migrate-check:
	./scripts/migrate.sh check

# Docker
docker-up:
	./scripts/docker-dev.sh infra-up

docker-infra-up: docker-up

docker-tools-up:
	./scripts/docker-dev.sh tools-up

docker-down:
	./scripts/docker-dev.sh down

docker-dev-build:
	./scripts/docker-dev.sh build

docker-dev-up:
	./scripts/docker-dev.sh up

docker-dev-rebuild:
	./scripts/docker-dev.sh rebuild

docker-dev-down:
	./scripts/docker-dev.sh down

docker-dev-test:
	./scripts/docker-dev.sh test

docker-deploy-init:
	./scripts/docker-deploy.sh init

docker-deploy-build:
	./scripts/docker-deploy.sh build

docker-deploy-up:
	./scripts/docker-deploy.sh up

docker-deploy-down:
	./scripts/docker-deploy.sh down

# 前端
web-dev:
	cd web && pnpm dev

web-build:
	cd web && pnpm build

admin-dev:
	cd admin && pnpm dev

admin-build:
	cd admin && pnpm build

docs-dev:
	cd docs-site && pnpm dev

docs-build:
	cd docs-site && pnpm build

# Read-only data/cache inventory; business volumes are never pruned.
docker-storage:
	python3 scripts/docker-storage.py inventory

docker-dev-backup:
	./scripts/docker-dev.sh backup

.PHONY: storage-layout
storage-layout:
	./bin/campusosctl storage layout --check
