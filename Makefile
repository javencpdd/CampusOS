# The site, optional machine client and desktop have separate dependency trees.
.DEFAULT_GOAL := build
SITE_BIN := build/site/bin
PG_TEST := ./scripts/with-test-postgres.sh
GO_TEST_FLAGS ?= -race -timeout 25m -count=1 -p 6 -parallel 3

.PHONY: build server-build mcp install web-build admin-build web-dev admin-dev docs-dev docs-build docs-browser
build: server-build web-build admin-build

server-build:
	go build -o $(SITE_BIN)/server ./cmd/server
	go build -o $(SITE_BIN)/campusosctl ./cmd/campusosctl

mcp:
	go build -trimpath -o build/machine/campusos-mcp ./cmd/campusos-mcp

install:
	cd apps && pnpm install --frozen-lockfile

web-build:
	cd apps && pnpm --filter @campusos/web build

admin-build:
	cd apps && pnpm --filter @campusos/admin build

web-dev:
	cd apps/web && pnpm dev

admin-dev:
	cd apps/admin && pnpm dev

docs-dev:
	cd docs-site && pnpm dev

docs-build:
	cd docs-site && pnpm build

docs-browser: docs-build
	node tests/browser/docs/check.mjs

.PHONY: contracts contracts-check architecture-check database-check database-er-check lineages
contracts:
	go run ./tools/eventgen -write
	go run ./tools/contracts -write
	python3 -B tools/personalapi/generate.py --write

contracts-check:
	go run ./tools/eventgen
	go run ./tools/contracts
	python3 -B tools/personalapi/generate.py
	python3 -B -m unittest discover -s tests/inference

.PHONY: model-check
model-check:
	python3 -B -m unittest discover -s tests/inference
	$(PG_TEST) go test -count=1 -run '^TestInferenceLocalExample$$' ./tests/integration/http

.PHONY: desktop-integration
desktop-integration:
	cd apps/windows && dotnet build tests/Checks -c Release -p:RestoreLockedMode=true
	CAMPUSOS_RUN_DESKTOP=1 $(PG_TEST) go test -count=1 -run '^TestPersonalDesktop$$' ./tests/integration/http

.PHONY: source-kits
source-kits: windows-kit-test
	python3 -B -m unittest tools.sourcekit.test_catalog
	python3 -B -m tools.sourcekit.catalog

.PHONY: windows-kit-test
windows-kit-test:
	python3 -B -m unittest discover -s tools/windowskit -p 'test_*.py'

.PHONY: windows-kit
windows-kit: windows-kit-test
	python3 -B tools/windowskit/export.py

.PHONY: windows-kit-check
windows-kit-check: windows-kit-test
	python3 -B tools/windowskit/rebuild.py

.PHONY: plugin-kit
plugin-kit: windows-kit-test
	python3 -B tools/windowskit/export.py --plugin

.PHONY: plugin-kit-check
plugin-kit-check: windows-kit-test
	python3 -B tools/windowskit/check_plugin.py

.PHONY: windows-check
windows-check: windows-kit-test
	python3 -B tests/windows/check.py --version 1.0.0.0

.PHONY: admin-kit admin-kit-check
admin-kit:
	python3 -B tools/adminpack/kit.py

admin-kit-check:
	python3 -B tools/adminpack/check_kit.py

.PHONY: personal-kit
personal-kit:
	python3 -B tools/personalapi/kit.py

.PHONY: personal-kit-check
personal-kit-check:
	python3 -B tools/personalapi/check_kit.py

.PHONY: personal-check
personal-check: contracts-check personal-kit-check
	cd sdk/personal-api/dotnet && dotnet build Walkthrough -c Release
	cd sdk/personal-api/dotnet && dotnet pack CampusOS.Personal -c Release --no-build
	python3 -B tests/personal/package.py
	python3 -B contracts/http/examples/personal-v1/mock_site.py --check
	python3 -B contracts/http/examples/personal-v1/mock_site.py --check-access
	python3 -B contracts/http/examples/personal-v1/mock_site.py -- python3 -B contracts/http/examples/personal-v1/search.py
	python3 -B tests/personal/transport.py
	CAMPUSOS_RUN_PERSONAL_SDK=1 $(PG_TEST) go test -count=1 -run '^TestPersonalSDK$$' ./tests/integration/http

architecture-check: contracts-check catalog-check
	go test ./tools/architecture
	go run ./tools/architecture
	node --test tools/architecture/typescript.test.mjs
	node tools/architecture/typescript.mjs

.PHONY: catalog-check database-er
catalog-check:
	python3 -B -m unittest scripts/test_schema_catalog.py
	python3 -B scripts/schema_catalog.py

database-er:
	python3 -B scripts/schema_catalog.py --write

database-check database-er-check: catalog-check
	$(PG_TEST) go test -count=1 ./tests/integration/bootstrap ./internal/operations/bootstrap ./migrations/modular

lineages: server-build
	bash tests/integration/bootstrap/check-lineages.sh

.PHONY: test browser ui-test skill-check check package export release-check
test:
	$(PG_TEST) go test $(GO_TEST_FLAGS) ./...

ui-test:
	cd apps && pnpm -r --if-present run test

browser: web-build admin-build
	cd tests/browser && pnpm check
	CAMPUSOS_RUN_BROWSER=1 $(PG_TEST) go test -v -count=1 -timeout 35m ./tests/browser

skill-check:
	python3 -I -B -m unittest discover -s skills/sources/campusos-dev-nocommit/scripts -p 'test_*.py'
	python3 -I -B -m unittest discover -s skills/sources/campusos-docker-development/scripts -p 'test_*.py'

check: build mcp architecture-check lineages test browser ui-test theme-test version-check docs-links readme-check line-endings-check docker-dev-test docker-deploy-check skill-check

package: contracts-check
	go run ./tools/release build $(RELEASE_FLAGS)

export: contracts-check
	go run ./tools/release export $(RELEASE_FLAGS)

release-check:
	python3 -B tests/release/gate.py "$(RELEASE_DIR)" --checksum "$(RELEASE_CHECKSUM)" $(RELEASE_CHECK_FLAGS)

.PHONY: qqbot-check line-endings-check docs-links readme-check version-check docker-storage
qqbot-check:
	node integrations/napcat-campusos/tools/catalog.mjs --check
	node --test integrations/napcat-campusos/tests/*.test.mjs
	python3 -m unittest scripts/test_napcat_group.py

line-endings-check:
	python3 scripts/check-line-endings.py --include-untracked

docs-links:
	python3 -B -m unittest scripts/test_doc_links.py
	python3 -B scripts/check-doc-links.py
	python3 -B skills/sources/campusos-skill-repository-sync/scripts/sync_skill_bridges.py --root . --check

readme-check:
	python3 skills/sources/campusos-readme-update/scripts/audit_readme_structure.py --root . --require-all-docs
	python3 skills/sources/campusos-readme-update/scripts/check_readme_links.py --root . README.md docs/README.md

version-check:
	python3 -m unittest scripts/test_version_sync.py
	python3 scripts/check-version-sync.py


.PHONY: docker-dev-up docker-dev-down docker-dev-build docker-dev-rebuild docker-dev-test docker-deploy-check
docker-storage:
	python3 scripts/docker-storage.py inventory

docker-dev-up:
	./scripts/docker-dev.sh up

docker-dev-down:
	./scripts/docker-dev.sh down

docker-dev-build:
	./scripts/docker-dev.sh build

docker-dev-rebuild:
	./scripts/docker-dev.sh rebuild

docker-dev-test:
	python3 -B -m unittest scripts/test_docker_storage.py scripts/test_docker_dev.py

docker-deploy-check:
	python3 -B -m unittest discover -s tests/release -p 'test_*.py'

.PHONY: performance
performance: web-build admin-build
	cd tests/browser && pnpm check
	CAMPUSOS_PERFORMANCE=1 GOMAXPROCS=4 ./scripts/with-test-postgres.sh go test -v -count=1 ./tools/performance
	CAMPUSOS_PERFORMANCE=1 CAMPUSOS_HEADED=1 CAMPUSOS_RUN_BROWSER=1 ./scripts/with-test-postgres.sh go test -v -count=1 -timeout 35m ./tests/browser

.PHONY: list-performance
list-performance:
	CAMPUSOS_PERFORMANCE=1 GOMAXPROCS=4 ./scripts/with-test-postgres.sh go test -v -count=1 -run '^TestListPlan$$' ./internal/domains/community/internal/postgres

.PHONY: search-performance
search-performance:
	CAMPUSOS_PERFORMANCE=1 GOMAXPROCS=4 ./scripts/with-test-postgres.sh go test -v -count=1 -run '^TestKnowledgePlans$$' ./internal/domains/knowledge/internal/postgres

.PHONY: theme theme-test
theme:
	node tools/theme/kit.mjs

theme-test:
	go test -count=1 ./sdk/theme ./tools/theme
	node tools/theme/kit.mjs --test

.PHONY: access-visual
access-visual: web-build admin-build
	cd tests/browser && pnpm check
	python3 -B tests/visual/access.py
	node tests/browser/visual/access.mjs

.PHONY: visual
visual: web-build admin-build
	cd tests/browser && pnpm check
	CAMPUSOS_RUN_BROWSER=1 CAMPUSOS_SCREENSHOTS="$(CURDIR)/build/theme-captures" ./scripts/with-test-postgres.sh go test -count=1 -timeout 8m -run '^TestBrowser$$/^visual$$' ./tests/browser
	python3 tests/visual/report.py build/theme-captures
	node tests/browser/visual/review.mjs

# Keep documented task names usable during the command transition. There is
# only one implementation, one package graph and one migration lineage.
.PHONY: modular-build modular-web modular-admin modular-architecture
modular-build: server-build
modular-web: web-build
modular-admin: admin-build
modular-architecture: architecture-check
COMPAT := mcp install test contracts contracts-check browser check package export performance list-performance search-performance theme theme-test visual
.PHONY: $(addprefix modular-,$(COMPAT))
$(addprefix modular-,$(COMPAT)): modular-%: %
