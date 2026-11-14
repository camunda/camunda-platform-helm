# Makefile for managing the Helm charts
MAKEFLAGS += --silent
SHELL := /bin/bash
chartPath := $(if $(chartPath),$(chartPath),charts/camunda-platform-*)
chartVersion = $(shell grep -Po '(?<=^version: ).+' $(chartPath)/Chart.yaml)
releaseName = camunda-platform-test
# renovate: datasource=npm depName=@bitnami/readme-generator-for-helm
readmeGeneratorVersion = 2.7.2

.PHONY: install.readme-generator
install.readme-generator:
	npm install -g @bitnami/readme-generator-for-helm@$(readmeGeneratorVersion)

promtoolVersion = 3.5.0
promtoolSha256Amd64 = e811827af26d822afb09a4f28314f61b618b12cff5369835a67f674d8b46f39a
promtoolSha256Arm64 = 173389cc42bf09c4e6e54cb53fa07a5a835d7c261e14775d2183181d6e385d1c
promtoolInstallDir ?= $(HOME)/.local/bin

# tools.promtool-install: install the pinned promtool, which the PrometheusRule unit tests run
.PHONY: tools.promtool-install
tools.promtool-install:
	set -euo pipefail; \
	case "$$(uname -m)" in \
		x86_64) arch=amd64; sha="$(promtoolSha256Amd64)";; \
		aarch64|arm64) arch=arm64; sha="$(promtoolSha256Arm64)";; \
		*) echo "unsupported architecture $$(uname -m)" >&2; exit 1;; \
	esac; \
	name="prometheus-$(promtoolVersion).linux-$${arch}"; \
	tmp="$$(mktemp -d)"; trap 'rm -rf "$${tmp}"' EXIT; \
	wget -q -O "$${tmp}/prom.tgz" "https://github.com/prometheus/prometheus/releases/download/v$(promtoolVersion)/$${name}.tar.gz"; \
	echo "$${sha}  $${tmp}/prom.tgz" | sha256sum -c -; \
	tar -xzf "$${tmp}/prom.tgz" -C "$${tmp}" "$${name}/promtool"; \
	mkdir -p "$(promtoolInstallDir)"; \
	install -m 0755 "$${tmp}/$${name}/promtool" "$(promtoolInstallDir)/promtool"; \
	"$(promtoolInstallDir)/promtool" --version | head -n 1

#########################################################
######### Go.
#########################################################

#
# Tests.

#
# Binaries.
#
.PHONY: build.prepare-helm-values
build.prepare-helm-values:
	cd scripts/prepare-helm-values && go mod tidy && go build .

.PHONY: build.deploy-camunda
build.deploy-camunda:
	cd scripts/deploy-camunda && go mod tidy && go build .

.PHONY: install.prepare-helm-values
install.prepare-helm-values:
	cd scripts/prepare-helm-values && go mod tidy && go install .

.PHONY: install.deploy-camunda
install.deploy-camunda:
	cd scripts/deploy-camunda && go mod tidy && go install .

.PHONY: build.vault-secret-mapper
build.vault-secret-mapper:
	cd scripts/vault-secret-mapper && go mod tidy && go build .

.PHONY: install.vault-secret-mapper
install.vault-secret-mapper:
	cd scripts/vault-secret-mapper && go mod tidy && go install .

.PHONY: build.ci-result-cache
build.ci-result-cache:
	cd scripts/ci-result-cache && go mod tidy && go build .

.PHONY: test.ci-result-cache
test.ci-result-cache:
	cd scripts/ci-result-cache && go test -race ./...

.PHONY: test.issue-author run.issue-author run.issue-triage
test.issue-author:
	cd scripts/issue-author && go test -race ./...

run.issue-author:
	@cd scripts/issue-author && go run .

run.issue-triage:
	@cd scripts/issue-author && go run . triage

.PHONY: install.ci-result-cache
install.ci-result-cache:
	cd scripts/ci-result-cache && go mod tidy && go install .

.PHONY: build.release-tools
build.release-tools:
	cd scripts/release-tools && go mod tidy && go build .

.PHONY: build.zone-aware-migration
build.zone-aware-migration:
	cd scripts/zone-aware-migration && go build .

.PHONY: test.zone-aware-migration
test.zone-aware-migration:
	cd scripts/zone-aware-migration && go test -race ./...
	$(chartPath)/test/integration/scenarios/zone-aware-migration/verify-zone-aware-migration.sh

.PHONY: build.networkpolicy-enforcement
build.networkpolicy-enforcement:
	cd scripts/networkpolicy-enforcement && go build .

.PHONY: test.networkpolicy-enforcement
test.networkpolicy-enforcement: build.networkpolicy-enforcement
	cd scripts/networkpolicy-enforcement && go test ./...
	CHART_DIR=$(CURDIR)/charts/camunda-platform-8.11 scripts/networkpolicy-enforcement/networkpolicy-enforcement $(networkPolicyArgs)

# test.deploy-camunda-credential-stores: run the credential reconcile scripts
# against real PostgreSQL, Elasticsearch, and Keycloak containers (needs docker).
.PHONY: test.deploy-camunda-credential-stores
test.deploy-camunda-credential-stores:
	cd scripts/deploy-camunda && go test -tags integration ./credentials -run 'TestPsqlScript|TestEsScript|TestKeycloakBootstrapReset' -count=1 -timeout 20m -v

.PHONY: install.release-tools
install.release-tools:
	cd scripts/release-tools && go mod tidy && go install .

.PHONY: build.dx-tooling
build.dx-tooling:
	make build.prepare-helm-values
	make build.deploy-camunda
	make build.vault-secret-mapper
	make build.release-tools

# diagnostics.print: dump namespace state (pods, events, PVCs, Services, endpoints,
# pod describe+logs) for a failing deploy. namespace= is required.
.PHONY: diagnostics.print
diagnostics.print:
	cd scripts/deploy-camunda && go run . diagnostics print --namespace $(namespace) --include-ready

.PHONY: install.dx-tooling
install.dx-tooling:
	make install.prepare-helm-values
	make install.deploy-camunda
	make install.vault-secret-mapper
	make install.release-tools

define go_test_run
	find $(chartPath) -name "go.mod" -exec dirname {} \; |\
	while read chart_dir; do\
		echo "\n[$@] Chart dir: $${chart_dir}";\
		cd $$(git rev-parse --show-toplevel);\
		cd "$${chart_dir}";\
		$(1);\
	done
endef

.PHONY: .helm-version-check
.helm-version-check:
	@pinned=$$(awk '$$1 == "helm" {print $$2}' .tool-versions); \
	actual=$$(helm version --template '{{.Version}}' 2>/dev/null); \
	if [ "$${actual#v}" != "$${pinned}" ]; then \
		echo "ERROR: helm on PATH ($$(command -v helm)) is '$${actual}', .tool-versions pins '$${pinned}'." >&2; \
		echo "       Run 'make tools.install' and put ~/.camunda-tools/bin before any other helm on PATH." >&2; \
		exit 1; \
	fi

# go.test: runs the tests without updating the golden files (runs checks against golden files)
.PHONY: go.test
go.test: .helm-version-check helm.dependency-update
	@$(call go_test_run, go test ./...)
	@echo "\n[$@] deploy-camunda: topology dispatch, values/preflight, registry validator + snapshot drift"
	# The matrix leg is intentionally cross-version: it walks all charts/*/test/ci/ regardless of chartPath.
	@cd scripts/deploy-camunda && go test -timeout 5m ./cmd/... ./credentials/... ./deploy/... ./entra/... ./matrix/... ./pkg/deployer/...
	@cd scripts/vault-secret-mapper && go test -timeout 2m ./...

# go.test-golden-updated: runs the tests with updating the golden files
.PHONY: go.test-golden-updated
go.test-golden-updated: .helm-version-check helm.dependency-update
	@$(call go_test_run, go test ./... -args -update-golden)

.PHONY: go.update-golden-only-cleanup
go.update-golden-only-cleanup: .helm-version-check helm.dependency-update
	@$(call go_test_run, (\
		echo "Delete golden files ..."; \
		find . -name "*golden*.yaml" -delete; \
		echo "Generate golden files ..."; \
		go test ./...$(APP) -run '^TestGolden.+$$' -args -update-golden \
	))

.PHONY: go.update-golden-only-lite
go.update-golden-only-lite: .helm-version-check
	@$(call go_test_run, go test ./...$(APP) -run '^TestGolden.+$$' -args -update-golden)
	@$(MAKE) go.update-registry-golden

# go.update-registry-golden: refresh charts/<v>/test/ci/registry-snapshot.yaml for every
# chart version that has a composable registry. Runs the matrix-package golden test
# in update mode, which writes the compiled CITestConfig view back to disk.
.PHONY: go.update-registry-golden
go.update-registry-golden:
	@echo "\n[$@] Updating registry snapshots in charts/<v>/test/ci/registry-snapshot.yaml"
	@cd scripts/deploy-camunda && go test ./matrix/ -run TestRegistryGolden -update-golden

# go.update-golden-only: update the golden files only without the rest of the tests
.PHONY: go.update-golden-only
go.update-golden-only: .helm-version-check helm.dependency-update go.update-golden-only-lite

# go.fmt: runs the gofmt in order to format all go files
.PHONY: go.fmt
go.fmt:
	@$(call go_test_run, go fmt ./...)
	@diff=$$(git status --porcelain | grep -F ".go" || true)
	@if [ -n "$${diff}" ]; then\
		echo "Some files are not following the go format ($${diff}), run gofmt and fix your files.";\
		exit 1;\
	fi

goScriptModules = $(shell find scripts -name go.mod -exec dirname {} \; | sort)
lintBase ?= origin/main

define go_scripts_run
	failed=""; \
	for module in $(goScriptModules); do \
		echo "[$@] $${module}"; \
		(cd "$${module}" && $(1)) || failed="$${failed} $${module}"; \
	done; \
	if [ -n "$${failed}" ]; then echo "[$@] failed:$${failed}" >&2; exit 1; fi
endef

.PHONY: go.lint
go.lint:
	@$(call go_scripts_run,golangci-lint run --new-from-merge-base=$(lintBase) ./...)

.PHONY: go.test-scripts
go.test-scripts:
	@$(call go_scripts_run,go test -race -count=1 -vet=all ./...)

.PHONY: go.complexity
go.complexity:
	@cd scripts/complexity-gate && go run . --repo-root ../.. --base $(lintBase)

#
# Helpers.

# go.addlicense-install: installs the addlicense tool
.PHONY: go.addlicense-install
go.addlicense-install:
	go install github.com/google/addlicense@v1.0.0

# go.addlicense-files: lists the go files the license targets operate on.
# Fails when the set is empty, so a bad chartPath or a moved test tree
# surfaces as an error instead of a vacuous pass.
.PHONY: go.addlicense-files
go.addlicense-files:
	@files=$$(find $(chartPath)/test -name '*.go' -not -path '*/node_modules/*' 2>/dev/null); \
	if [ -z "$$files" ]; then \
		echo "ERROR: no in-scope .go files under '$(chartPath)/test' - refusing to report success." >&2; \
		exit 1; \
	fi; \
	echo "$$files"

# go.addlicense-run: adds license headers to go files
.PHONY: go.addlicense-run
go.addlicense-run:
	@files=$$($(MAKE) --no-print-directory go.addlicense-files chartPath='$(chartPath)') || exit 1; \
	echo "$$files" | tr '\n' '\0' | xargs -0 addlicense -c 'Camunda Services GmbH' -l apache

# go.addlicense-check: checks that the go files contain license header
.PHONY: go.addlicense-check
go.addlicense-check:
	@files=$$($(MAKE) --no-print-directory go.addlicense-files chartPath='$(chartPath)') || exit 1; \
	echo "$$files" | tr '\n' '\0' | xargs -0 addlicense -check -l apache

# go.license-verify: verifies every tracked .go and .sh file carries an Apache 2.0
# header. addlicense -check only detects an absent header and accepts any license
# text that is present, so this covers the license type it cannot.
.PHONY: go.license-verify
go.license-verify:
	@cd scripts/license-check && go run . --repo-root ../..

#########################################################
######### Tools
#########################################################

# The tool installer comes from camunda/infraex-common-config. Use the commit that
# .pre-commit-config.yaml pins, so Renovate updates one copy only.
TOOLS_INSTALLER_REF ?= $(shell sed -n 's|^ *rev: \([0-9a-f]\{40\}\).*|\1|p' .pre-commit-config.yaml | head -n 1)

# Install the tools of .tool-versions from their vendors' release pages, without asdf.
# The tools go to ~/.camunda-tools/bin: add that folder to PATH.
.PHONY: tools.install
tools.install:
	@set -eo pipefail; \
	dir="$${CAMUNDA_TOOLS_DIR:-$$HOME/.camunda-tools}/installer-$(TOOLS_INSTALLER_REF)"; \
	if [ ! -x "$$dir/tooling/install-tools.sh" ]; then \
		rm -rf "$$dir" "$$dir.tmp"; \
		mkdir -p "$$dir.tmp"; \
		curl -fsSL "https://github.com/camunda/infraex-common-config/archive/$(TOOLS_INSTALLER_REF).tar.gz" | tar -xz --strip-components=1 -C "$$dir.tmp"; \
		mv "$$dir.tmp" "$$dir"; \
	fi; \
	"$$dir/tooling/install-tools.sh" -f .tool-versions

# This target will be mainly used in the CI to update the images tag from camunda-platform repo
.PHONY: tools.update-values-file-image-tag
tools.update-values-file-image-tag:
	@bash scripts/update-values-file-image-tag.sh

#########################################################
######### MCP
#########################################################

mcpPath := helm-values-mcp

.PHONY: mcp.deps
mcp.deps:
	cd $(mcpPath) && npm ci

.PHONY: mcp.build
mcp.build:
	cd $(mcpPath) && npm run build

.PHONY: mcp.test
mcp.test:
	cd $(mcpPath) && npm test

#########################################################
######### HELM
#########################################################

# helm.repos-add: add Helm repos needed by the charts
.PHONY: helm.repos-add
helm.repos-add:
	@for repo_args in \
		"camunda https://helm.camunda.io" ; \
	do \
		success=false; \
		for i in 1 2 3; do \
			if helm repo add $$repo_args --force-update; then \
				success=true; break; \
			fi; \
			if [ $$i -lt 3 ]; then \
				echo "⚠️  helm repo add $$repo_args failed (attempt $$i/3), retrying in 5s..." >&2; \
				sleep 5; \
			fi; \
		done; \
		if [ "$$success" != "true" ]; then \
			echo "❌ helm repo add $$repo_args failed after 3 attempts" >&2; \
			exit 1; \
		fi; \
	done
	@success=false; \
	for i in 1 2 3; do \
		if helm repo update; then \
			success=true; break; \
		fi; \
		if [ $$i -lt 3 ]; then \
			echo "⚠️  helm repo update failed (attempt $$i/3), retrying in 5s..." >&2; \
			sleep 5; \
		fi; \
	done; \
	if [ "$$success" != "true" ]; then \
		echo "❌ helm repo update failed after 3 attempts" >&2; \
		exit 1; \
	fi

# helm.dependency-update: update and downloads the dependencies for the Helm chart
.PHONY: helm.dependency-update
helm.dependency-update:
	find $(chartPath) -name Chart.yaml -exec dirname {} \; | while read chart_dir; do\
		echo "[$@] Chart dir: $${chart_dir}";\
		helm dependency update $${chart_dir} || exit 1;\
	done

# helm.install: install the local chart into the current kubernetes cluster/namespace
.PHONY: helm.install
helm.install: helm.dependency-update
	helm install $(releaseName) $(chartPath)

# helm.uninstall: uninstall the chart and removes all related pvc's
.PHONY: helm.uninstall
helm.uninstall:
	-helm uninstall $(releaseName)
	-kubectl delete pvc -l app.kubernetes.io/instance=$(releaseName)
	-kubectl delete pvc -l release=$(releaseName)

# helm.dry-run: run an install dry-run with the local chart
.PHONY: helm.dry-run
helm.dry-run: helm.dependency-update
	helm install $(releaseName) $(chartPath) --dry-run

# helm.template: show all rendered templates for the local chart
.PHONY: helm.template
helm.template: helm.dependency-update
	helm template $(releaseName) $(chartPath)

# helm.readme-update: generate readme from values file
.PHONY: helm.readme-update
helm.readme-update:
	set -x; for chart_dir in $(chartPath); do\
		[[ "$$(basename $${chart_dir})" != *camunda-platform* ]] && continue;\
		echo "\n[$@] Chart dir: $${chart_dir}";\
		readme-generator \
			--values "$${chart_dir}/values.yaml" \
			--readme "$${chart_dir}/README.md";\
	done

# helm.schema-update: generate schema from values file
.PHONY: helm.schema-update
# TODO: Once 8.7 is released, remove "alpha" name from the excluded versions.
helm.schema-update:
	for chart_dir in $(chartPath); do \
		excluded_charts="keycloak|postgres|elasticsearch"; \
		if echo "$${chart_dir}" | grep -qE "$${excluded_charts}"; then \
			echo "\n[$@] Chart dir: $${chart_dir}";\
			echo "[$@] This chart version shouldnt autogenerate schema"; \
			continue; \
		fi; \
		excluded_versions="camunda-platform-(8\.(2|3|4|5|6|7)|alpha)$$"; \
		if echo "$${chart_dir}" | grep -qE "$${excluded_versions}"; then \
			echo "\n[$@] Chart dir: $${chart_dir}";\
			echo "[$@] This chart version doesn't have schema"; \
			continue; \
		fi; \
		echo "\n[$@] Chart dir: $${chart_dir}"; \
		bash scripts/regenerate-values-schema.sh \
			"$${chart_dir}/values.yaml" \
			"$${chart_dir}/values.schema.extra.json" \
			"$${chart_dir}/values.schema.json"; \
		if [ -f "$${chart_dir}/values.unknown-keys.schema.json" ]; then \
			jq -c . "$${chart_dir}/values.schema.json" > "$${chart_dir}/values.unknown-keys.schema.json"; \
		fi; \
	done

# helm.schema-validate-values: verify chart values files only use keys described by the schema.
# Self-contained: regenerates the schema from values.yaml + values.schema.extra.json into a
# temp file (does NOT trust or mutate the committed values.schema.json) and validates against
# it. Verification gate only — never adds additionalProperties:false to the shipped schema (#4564).
.PHONY: helm.schema-validate-values
helm.schema-validate-values:
	root="$$(git rev-parse --show-toplevel)"; \
	for chart_dir in $(chartPath); do \
		if [ ! -f "$${chart_dir}/values.schema.json" ]; then \
			echo "\n[$@] $${chart_dir}: no values.schema.json, skipping"; \
			continue; \
		fi; \
		echo "\n[$@] Chart dir: $${chart_dir}"; \
		abs="$${root}/$${chart_dir}"; \
		tmp_schema="$$(mktemp -t values-schema.XXXXXXXXXX)"; \
		bash scripts/regenerate-values-schema.sh \
			"$${abs}/values.yaml" \
			"$${abs}/values.schema.extra.json" \
			"$${tmp_schema}" || { rm -f "$${tmp_schema}"; exit 1; }; \
		files=""; \
		for f in values.yaml values-local.yaml values-enterprise.yaml values-bitnami-legacy.yaml; do \
			[ -f "$${abs}/$$f" ] && files="$${files} $${abs}/$$f"; \
		done; \
		( cd "$${root}/scripts/validate-values-schema" && \
			go run . --schema "$${tmp_schema}" --chart-dir "$${abs}" $${files} && \
			if [ -f "$${abs}/test/unit/deprecation/allowlist.yaml" ]; then \
				go run . --schema "$${tmp_schema}" --chart-dir "$${abs}" --previous-minor; \
			fi ); \
		status=$$?; \
		rm -f "$${tmp_schema}"; \
		[ $$status -eq 0 ] || exit $$status; \
	done

# helm.get-images: list all images in the chart.
.PHONY: helm.get-images
helm.get-images:
	export CHART_SOURCE="$(chartSource)"; \
	export CHART_VERSION="$(chartVersion)"; \
	export CHART_VALUES_DIR="$(chartPath)/"; \
	bash -x scripts/list-chart-images.sh;

#########################################################
######### Release
#########################################################

.PHONY: .release.bump-chart-version
.release.bump-chart-version:
	@bash scripts/bump-chart-version.sh

.PHONY: release.bump-chart-version-and-commit
release.bump-chart-version-and-commit: .release.bump-chart-version
	git add $(chartPath);\
	git commit -m "chore: bump camunda-platform chart version to $(chartVersion)"

.PHONY: release.generate-notes
release.generate-notes: install.release-tools
	set -e; \
	source=$$(git rev-parse --verify "$${sourceSHA:-HEAD}^{commit}"); \
	for chart_dir in $(chartPath); do\
		echo "\n[$@] Chart dir: $${chart_dir}";\
		previous=$$(git rev-parse --verify "$$(release-tools release-history --chart-yaml "$$chart_dir/Chart.yaml")^{commit}"); \
		git merge-base --is-ancestor "$$previous" "$$source"; \
		release-tools release-notes --main "$$chart_dir" --source "$$source" --previous-source "$$previous"; \
	done

.PHONY: release.generate-notes-footer
release.generate-notes-footer: install.release-tools helm.dependency-update
	for chart_dir in $(chartPath); do\
		echo "\n[$@] Chart dir: $${chart_dir}";\
		release-tools release-notes --footer "$${chart_dir}";\
	done

.PHONY: release.generate-and-commit
release.generate-and-commit: release.generate-notes
	git add $(chartPath);\
	git commit -m "chore: add generated files for camunda-platform $(chartVersion)"

.PHONY: release.set-prs-version-label
release.set-prs-version-label:
	@bash scripts/set-prs-version-label.sh

#########################################################
######### Precommit
#########################################################

.PHONY: precommit.chores
precommit.chores: .helm-version-check helm.readme-update helm.schema-update go.update-golden-only-lite
