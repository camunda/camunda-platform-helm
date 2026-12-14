# deploy-camunda

`deploy-camunda` is a Go/Cobra CLI that stands up Camunda 8 Self-Managed on
a Kubernetes cluster from this repository's Helm charts. It hides the
scenario/flow/values-file wiring that CI uses so you can deploy a full
Camunda cluster with one command instead of tracing a workflow file.

## Overview

The tool exposes the scenario catalog that Camunda CI already exercises
(`charts/<version>/test/ci/registry/scenarios/*.yaml`). The mental model is:

> **Pick a registry scenario, configure your cluster and credentials, then
> deploy its declared values layers, companion charts and pre-install hook.**

Scenarios are the source of truth for a "what does a Camunda deployment
of type X look like" question. Each one declares:

- an identity provider (`keycloak`, `oidc`, `oidc-qa`, `basic`, `auth0`);
  `oidc-qa` (the `qa-entra` scenario on charts 8.8 to 8.11) provisions its own
  Entra login app and
  runs only through `matrix run --include-disabled`, so a direct
  `deploy-camunda` with it exits with an error,
- a persistence backend (`elasticsearch`, `opensearch`, `rdbms`, …),
- one or more flows (`install`, `upgrade-minor`, `modular-upgrade-minor`),
- the platforms it runs on (`gke`, `eks`), and
- companion charts it needs (Keycloak, PostgreSQL, Elasticsearch, …).

For a single deployment, use `deploy-camunda --scenario <name>` with the
exact `name` declared in the selected chart's registry. For matrix execution,
use `deploy-camunda matrix run --shortname-filter <shortname> --shortname-exact`.
Selection flags (`--identity`, `--persistence`, `--features`) override the
named scenario or compose values directly; free-form composition does not
automatically discover companion charts or hooks.

Who this is for: reliability engineers, load-test engineers, and any
external Camunda team who needs a repeatable "give me a working Camunda"
button without becoming a Helm-values expert.

## Prerequisites

Before your first run:

- **`kubectl`** on your PATH. Set the intended context in a shell variable and verify it directly,
  for example `CTX=gke_camunda-distribution_europe-west1-b_distro-ci` followed by
  `kubectl --context "$CTX" cluster-info`. Pass the same context explicitly to the deploy, watcher,
  and diagnostic commands rather than relying on the mutable current context.
- **Helm 3.x** on your PATH (`helm version`).
- **`deploy-camunda` binary installed** — from the repo root:

  ```bash
  make install.deploy-camunda   # installs into $GOPATH/bin via `go install .`
  # or, without installing globally:
  make build.deploy-camunda     # produces ./scripts/deploy-camunda/deploy-camunda
  ```

- **Docker Hub credentials (optional but recommended).** Docker Hub
  applies anonymous pull-rate limits per source IP and CI nodes hit
  them regularly. Set `DOCKERHUB_USERNAME` / `DOCKERHUB_PASSWORD` in
  your environment (or via `--dockerhub-username` / `--dockerhub-password`)
  and pass `--ensure-docker-hub` so the pull secret is created in the
  namespace before pods try to pull.
- **Operator CRDs pre-installed (optional).** If your scenario relies on
  an operator-managed dependency — for example, the ECK operator
  provisioning an Elasticsearch cluster — install the operator's CRDs
  before running `deploy-camunda`. For ECK, follow Elastic's
  "Cloud on Kubernetes → Install" documentation (search "ECK operator
  install").
  See [Using operators](#using-operators) for how to wire an
  operator-provisioned dependency into a scenario.

## Quick start

The minimum path from nothing to a running Camunda cluster:

```bash
# 1. Install the binary.
make install.deploy-camunda

# 2. Bootstrap a config file. Interactive; ends with a doctor checklist.
deploy-camunda config init
#   or, non-interactively, drop the annotated starter into place:
deploy-camunda config init --from-example getting-started

# 3. Edit .deploy-camunda.yaml.
#    - set `kubeContext` to your cluster context
#    - set `ingressBaseDomain` to your ingress DNS zone
#    - set `chartPath` to the version you want (e.g. charts/camunda-platform-8.9)

# 4. Verify preflight is green.
deploy-camunda doctor

# 5. Deploy the default scenario (keycloak + elasticsearch).
deploy-camunda
```

`deploy-camunda` reads your `.deploy-camunda.yaml` on every run — you
don't need to repeat the flags on the command line. Precedence is
`CLI flag  >  active profile in config file  >  root config  >  defaults`,
so ad-hoc overrides still work when you need them. `matrix run` and
`matrix list` resolve infra (`platform`, `repoRoot`, `kubeContext`,
`ingressBaseDomain`, `envFile`, docker and vault settings) with the same rule,
adding the `matrix:` per-platform/per-version maps between the CLI flags and
the profile and the `matrix:` scalars between the profile and the root config.
Root-level and `matrix:` `platform`, `repoRoot`, `kubeContext`,
`ingressBaseDomain` and `envFile` are deprecated and log a warning; set them in
a `deployments.<name>` profile instead. For a matching registry
scenario, its declaration supplies the defaults. Older entries that omit
identity or persistence retain the name-derived default for that field.
Heuristic name matching is otherwise used when the chart has no registry or
the scenario name is unmatched. The reserved `keycloak-original` legacy alias
also retains name-based behavior, with warnings identifying registry values
not applied; select its registry variants explicitly through `matrix run`.

Feature overrides replace the declared list: `--features=` or `features: []`
clears it. Explicit `false` overrides, such as `--qa=false`, also take
precedence.
Differences from the registry are logged with the declared and
effective values. Invalid registry data or an unsupported flow/platform
combination fails instead of silently falling back.

For example, deploy the `optimize-tls` scenario, including its TLS values
layer, Keycloak/Elasticsearch/PostgreSQL companion charts and keystore hook:

```bash
deploy-camunda --chart-path charts/camunda-platform-8.10 \
  --scenario optimize-tls --platform gke \
  --namespace optimize-tls-test --release integration
```

Supply credentials and ingress settings through your config/environment.
`--render-templates` resolves the same values but does not run hooks or install
companion charts. Registry resolution applies to single-scenario deployments;
comma-separated scenarios retain their existing name-based behavior. Use
`matrix run` for topologies and scenarios requiring additional lifecycle stages.

To run a specific canonical scenario by shortname (equivalent to what
CI does), use `matrix run`:

```bash
deploy-camunda matrix run \
  --repo-root . \
  --versions 8.10 \
  --shortname-filter optls --shortname-exact \
  --flow-filter install --platform gke \
  --ingress-base-domain <your-ingress-zone>
```

(Note the plural `--versions` — accepts a comma-separated list.)

## Local kind

`--local-preset kind` (config key `localPreset: kind`) adds a built-in values
file that turns off the Prometheus ServiceMonitor, the ingresses and Optimize,
and sets a default hostname (see below). It is opt-in: without it the values
chain and the environment are unchanged.

> **Status on kind.** A rehearsal on 9 Dec 2026 reported that 8.10 and 8.11
> `elasticsearch-basic` deployed on kind. That run is reported, not re-checked
> here. Each point below is marked **observed**
> (ran, or read in the code), **reported** or **inferred** (not run). The
> context name `kind-kind` is kind's default for a cluster named `kind`;
> nothing in deploy-camunda sets or checks it (`--kube-context` is passed
> through, `cmd/root.go:140`). Use `kubectl config get-contexts` to find yours.

With `--local-preset` set, a direct `--scenario` deploy gets no infra layer
(see "Node label" below), so no node label is needed:

```bash
deploy-camunda config init
deploy-camunda deploy scenario elasticsearch-basic --chart-version 8.10 \
  --kube-context kind-kind -n camunda --local-preset kind
```

`deploy scenario` picks the chart path and the scenario from the builtin
catalogue. `elasticsearch-basic` exists in several chart versions, so pass
`--chart-version` or use the `<version>/<name>` form
(`8.10/elasticsearch-basic`, `catalogue/find.go:26`). It refuses `--chart-path`
and `--scenario` (`cmd/deploy_scenario.go`). The direct form still works:

```bash
deploy-camunda --chart-path charts/camunda-platform-8.10 \
  --scenario elasticsearch-basic \
  --kube-context kind-kind --namespace camunda \
  --local-preset kind --skip-dependency-update=false
```

Chart dependencies: `deploy scenario` runs `helm dependency update` by
default, unless you pass `--skip-dependency-update` or set
`skipDependencyUpdate` in the config file (#8147, `cmd/deploy_scenario.go`;
not yet merged, so this needs #8147 on your branch). The root form with
`--chart-path` keeps the root default, `--skip-dependency-update=true`
(`cmd/root.go:99`): on a fresh checkout `charts/<version>/charts/` is empty,
so pass `--skip-dependency-update=false` as above, or run
`make helm.dependency-update chartPath=charts/camunda-platform-8.10` first.
Without either, helm stops with
`found in Chart.yaml, but missing in charts/ directory: common` (observed).

Flags used here, all defined in `cmd/root.go`: `--chart-path` (88),
`-n/--namespace` (91), `-r/--release` (93), `-s/--scenario` (94),
`--platform` (97, default `gke`), `--skip-dependency-update` (99),
`--local-preset` (125), `--kube-context` (140). Add `--compact-output` (151)
for a short deploy plan instead of the full flag dump and a one-line error for
flag mistakes. `--chart-version` is defined on `deploy scenario` only
(`cmd/deploy_scenario.go:66`). There is no `--infra-type` flag on the deploy
command; it exists only on `prepare-values` (`cmd/prepare_values.go:108`).

`--compact-output` (`cmd/root.go:151`, default `false`, also accepted by
`deploy scenario`) shortens the deploy output (`cmd/root.go:249-253`):

- Instead of the full flag dump, it prints a `Deploy plan:` with the
  scenario, chart, namespace, context and values files
  (`cmd/compact_output.go:82`).
- Helm and other command output is hidden. It prints
  `Deploying <release> to <namespace> ...`, then either
  `Deploy succeeded in <time> (<n> lines of command output hidden)` or
  `Deploy failed after <time>: <error>` followed by the last lines of command
  output (`cmd/compact_helm.go:47-63`).
- A flag mistake prints a one-line `Error:` plus
  `Run 'deploy-camunda --help' for usage.` instead of the full usage
  (`cmd/root.go:465-466`). `--compact-output` and `--compact-output=true`
  enable this; anything after `--` is ignored (`cmd/compact_output.go:35`).

How the pieces fit (observed in the code):

- The preset is `deploy/data/local-preset-kind.yaml`. It goes in front of
  `--extra-values` (`deploy/local_preset.go:58`, `deploy/values.go:884`), and
  extra values come after the scenario layers (`deploy/chain.go:36`). Your own
  `--extra-values` still win over the preset.
- Hostname: the scenario base layer needs `$CAMUNDA_HOSTNAME`
  (`charts/camunda-platform-8.10/test/integration/scenarios/chart-full-setup/values/base.yaml:11`).
  If nothing sets it, the values step stops with `missing required environment
  variables: CAMUNDA_HOSTNAME` (`prepare-helm-values/pkg/values/processor.go:261`).
  With `--local-preset kind` it defaults to `camunda.localtest.me`
  (`deploy/local_preset.go:36`, `deploy/values.go:422`). It is the lowest
  source: `CAMUNDA_HOSTNAME` from your shell or `.env` (`deploy/values.go:427`,
  `deploy/values.go:440`) and a resolved ingress hostname
  (`deploy/values.go:457`) still win. You do not need `--ingress-hostname`.
  If your profile has an `ingressBaseDomain` (`config init` asks for one),
  `--ingress-hostname` is refused (`config/merge.go:498`).
- Keep the default `--platform gke` (`cmd/root.go:97`). `kind` is not a
  platform: `--platform kind` fails with `invalid --test-platform value "kind":
  must be one of: eks, gke` (observed). Platforms come from
  `values/platform/*.yaml` in the chart, and the 8.10 `gke.yaml` is `{}`.
- Node label: a single `--scenario` deploy resolves the scenario from the
  registry (`cmd/root.go:222`), which sets the infra type from the scenario's
  `infra-type` map for the platform, except under any `--local-preset`, where
  it sets none (`matrix/registry.go:382`, `matrix/registry.go:406-411`). For 8.10
  `elasticsearch-basic` that is `gke: distroci`
  (`charts/camunda-platform-8.10/test/ci/registry/scenarios/elasticsearch-basic.yaml:13`).
  The infra type adds `values-infra-distroci.yaml`, which sets
  `nodeSelector: {workload: distroci}` and matching tolerations
  (`camunda-core/pkg/scenarios/scenarios.go:192`), and the same selector is
  passed to the Elasticsearch companion chart (`deploy/deploy.go:425`,
  `pkg/deployer/helm.go:504`). Without `--local-preset` and without a node
  labelled `workload=distroci`, the preflight warns
  (`deploy/preflight.go:780`) and those pods stay Pending. With
  `--local-preset kind` none of this applies (unit test:
  `TestResolveScenarioLocalPresetDropsInfraLayer` in `matrix/registry_test.go`): the resolved layers end at
  `values/platform/gke.yaml` and the log shows `infraType=` (observed in a
  `--render-templates` run).
- Without the ExternalSecret CRD, the deploy logs a warning and skips
  ExternalSecrets (`camunda-core/pkg/kube/kube.go:855`).
- The preflight reads the preset too, so it does not ask for the ServiceMonitor
  CRD (`deploy/preflight.go:150`).
- `-r/--release` is optional: without it the deploy warns and names the
  release `integration`. A single-scenario deploy always uses the release name
  `integration` (`deploy/scenario.go:153`).

Observed and inferred:

- Observed: unit tests (`deploy/local_preset_test.go`) show the values files
  in order for 8.10 `elasticsearch-basic` with and without the preset, and the
  hostname order.
- Reported, not re-checked here: an earlier kind run of 8.10
  `elasticsearch-basic` needed the three overrides in the preset, and an
  offline `--render-templates` run rendered no Ingress, no ServiceMonitor and
  no Optimize.
- Reported, not re-checked here: a 9 Dec 2026 rehearsal deployed 8.10 and
  8.11 `elasticsearch-basic` on kind with `--local-preset kind`.
- Inferred, not run: that `kind-kind` is your context name, and that other
  chart versions or scenarios work. Scenarios with Keycloak, OIDC, TLS or companion
  charts may need more than this preset.

## Scenario catalog

Scenarios live under
`charts/<chart-version>/test/ci/registry/scenarios/`, one YAML per
scenario definition. Each YAML declares `name`, `identity`, `persistence`,
`flows`, `platforms`, and the companion chart `dependencies` it needs.

The most common starting points on chart 8.10:

| Scenario file | Best for | Identity | Persistence | Flows |
|---|---|---|---|---|
| `keycloak-original-install-tier1.yaml` | **Default "I want a Camunda cluster" — Keycloak + bundled Elasticsearch.** | keycloak | elasticsearch | install |
| `elasticsearch.yaml` | Slightly modernised variant of the above. | keycloak | elasticsearch | install |
| `elasticsearch-basic.yaml` | **Simplest possible — basic auth, no Keycloak. Good for local dev.** | basic | elasticsearch | install |
| `opensearch.yaml` | OpenSearch instead of Elasticsearch (bundled, no TLS). | keycloak | opensearch-embedded | install |
| `opensearch-self-signed.yaml` | OpenSearch with an in-scenario TLS trust chain. | keycloak | opensearch-self-signed | install |
| `rdbms.yaml` | Secondary-storage RDBMS (PostgreSQL) alongside Elasticsearch. | keycloak | rdbms | install |
| `rdbms-external.yaml` | RDBMS pointing at a cluster you provision separately. | keycloak | rdbms-external | install |
| `rdbms-self-signed.yaml` | RDBMS with self-signed PostgreSQL TLS. | keycloak | rdbms-self-signed | install |
| `oidc.yaml` | External OIDC IdP (Entra) instead of Keycloak. | oidc | elasticsearch | upgrade-minor |
| `auth0.yaml` | Auth0 as the IdP. | auth0 | elasticsearch | install |
| `keycloak-mt.yaml` | Multi-tenancy enabled. | keycloak | elasticsearch | upgrade-minor |
| `keycloak-rba.yaml` | Role-based authorization enabled. | keycloak | elasticsearch | upgrade-minor |
| `documentstore.yaml` | Document store feature enabled. | keycloak | elasticsearch | install [^flow-empty] |
| `gateway-keycloak.yaml` | Gateway-API based Keycloak (post-deploy hook installs the CRD). | keycloak | elasticsearch | install |
| `orchestration-tls.yaml` | Full mTLS between orchestration components. | keycloak | elasticsearch | install |
| `no-secondary-storage.yaml` | Camunda without an Elasticsearch back-end. | keycloak | no-elasticsearch | install |
| `alwaysgreen.yaml` | Canary/smoke scenario. | keycloak | elasticsearch | install |
| `physicaltenants.yaml` | Multi-release topology (5 releases: hub, 1 orchestration, 3 optimize). Shortname `ptnt`. Tier 2. | keycloak | elasticsearch | install |

[^flow-empty]: `documentstore.yaml` declares `flows: [""]`, which the
    runner normalises to `install` — see `matrix/runner.go`.

The `qa-*` variants (many of them) mirror these onto the QA node pool
(via `nodeSelector` / `tolerations` in the companion values files under
`test/integration/companion-values/`) and are typically run only by CI.

**"I am a bank of X type" mental model.** Pick the scenario closest to
your production shape and layer overrides on top — don't try to compose
one from scratch:

- *"I want the plainest Camunda I can get."* → `elasticsearch-basic`.
- *"I use Keycloak."* → `keycloak-original-install-tier1`.
- *"I use Entra ID / another OIDC provider."* → `oidc`.
- *"I use PostgreSQL as secondary storage."* → `rdbms` or `rdbms-external`.
- *"I use OpenSearch with our own certs."* → `opensearch-self-signed`.
- *"I need multi-tenancy."* → `keycloak-mt`.
- *"I have my own backends (operators, managed cloud DBs, third-party IdP) and just want the Camunda chart."* → `--persistence elasticsearch-external` + your identity flavour; see [Skip companion Helm releases entirely](#skip-companion-helm-releases-entirely-bring-your-own-backends) below.

Full list (47 scenarios on 8.10):

```bash
ls charts/camunda-platform-8.10/test/ci/registry/scenarios/
```

### Topology scenarios (multi-release)

A topology scenario is a single matrix entry that fans out to N Helm releases, each in its own namespace, following a declared dependency order. Each release's `CAMUNDA_HOSTNAME` is set automatically from its resolved host; Optimize releases share the Hub hostname. Preflight validation reports all unpreparable releases in one invocation, and missing secret-mapping variables emit one summary line per release.

Four topology scenarios exist on chart 8.10:
- `mns` (`multinamespace`)
- `mns2` (`multinamespace-2orch`)
- `mnop` (`multinamespace-optimize`)
- `ptnt` (`physicaltenants`)

`ptnt` deploys 5 releases: 1 hub, 1 orchestration, and 3 optimize (default plus two per-tenant). The shortname `ptnt` is not guessable from "physicaltenants".

`deploy-camunda matrix list --versions 8.10` shows the `SHORT` column but not per-release counts. `physicaltenants` is tier 2, so `matrix list --tier 1` hides it. To preview release counts, run with `--dry-run`:

```bash
# Preview topology fan-out (prints e.g. "8.10/physicaltenants (ptnt): 5 releases")
deploy-camunda matrix run --repo-root . --versions 8.10 \
  --shortname-filter ptnt --shortname-exact --dry-run
```

`matrix run` has no `--ttl` flag — that flag exists only on the root `deploy-camunda` command. For a matrix or topology run, set `DEPLOY_CAMUNDA_TTL=8h` in the environment (default 60m).

Deploy `ptnt` to GKE:

```bash
deploy-camunda matrix run --repo-root . --versions 8.10 \
  --shortname-filter ptnt --shortname-exact --flow-filter install --platform gke \
  --ingress-base-domain-gke <your-zone> --namespace-prefix <prefix> \
  --ensure-docker-registry --timeout 15 --yes
```

## Customising a scenario

Three layers of override, in increasing scope:

### 1. Override values for the Camunda platform chart

Use `--extra-values` (`extraValues:` in the config file) to append your
own values file to the merge. It's applied **last**, so it wins over
scenario defaults:

```bash
deploy-camunda \
  --shortname-filter keycloak-original \
  --extra-values ./my-overrides.yaml
```

Or in `.deploy-camunda.yaml`:

```yaml
deployments:
  local-dev:
    identity: keycloak
    persistence: elasticsearch
    extraValues:
      - ./my-overrides.yaml
```

For chart-root overlays (files named `values-<name>.yaml` at the top of
`charts/camunda-platform-<v>/`), use `--values-preset` (comma-separated
or repeatable), e.g. `--values-preset enterprise,digest`.

To swap one component's image, pass `--image-override component=registry/repository:tag`
(or `@sha256:…`), e.g. `--image-override orchestration=registry.camunda.cloud/team-camunda/camunda:8.10.0-SNAPSHOT`.
It ranks above every values file, and any pinned digest for that component is dropped. A values
file that changes only an image's registry or repository must also set a tag or digest;
`--allow-digest-shadow` keeps the pinned digest instead (e.g. for a pull-through mirror).

### 2. Override values for a companion chart (Elasticsearch, Keycloak, …)

Companion charts (external persistence and IdP) use their own values
files at `test/integration/companion-values/`. The starting files —
`elasticsearch.yaml`, `keycloak.yaml`, `postgresql.yaml`, `opensearch.yaml`
— are the ones a scenario picks up by default. To override, either edit
the values file directly (fine for local testing) or add a new variant
alongside and reference it from a new scenario (see below).

Example: change Elasticsearch replica count.
Edit `test/integration/companion-values/elasticsearch.yaml`:

```yaml
replicas: 3
```

`deploy-camunda` picks it up on the next run — no CLI flag needed.
See [`test/integration/companion-values/README.md`](../../test/integration/companion-values/README.md)
for which files are external-user defaults vs CI-only variants.

### 3. Add a new scenario

To add a scenario for a shape you frequently deploy:

1. Create `charts/<v>/test/ci/registry/scenarios/<my-scenario>.yaml`:

   ```yaml
   name: my-scenario
   auth: keycloak
   flows:
     - install
   identity: keycloak
   persistence: elasticsearch
   platforms:
     - gke
   infra-type:
     gke: distroci
   dependencies:
     - keycloak
     - elasticsearch
     - postgresql
   ```
2. If it needs a values overlay unique to your setup, add one under
   `charts/<v>/test/integration/scenarios/chart-full-setup/values/` and
   reference it via the registry entry's identity/persistence keys.
3. Re-run `make go.update-registry-golden` to refresh the CI registry
   snapshot so `TestRegistryGolden` (`matrix/registry_golden_test.go`)
   stays green. `TestRegistryValidator*` in `matrix/registry_test.go`
   checks values-layer paths, lifecycle references, upgrade compatibility,
   and orphan resources. Topology releases use the same values-layer checks;
   `TestTopologyValidate*` in `matrix/topology_test.go` covers their local
   requirements and cross-release references.
4. Re-run `make go.update-catalogue-golden` (or
   `cd scripts/deploy-camunda && go test ./catalogue/ -run TestBuiltinCatalogueGolden -update-golden`)
   to refresh `catalogue/testdata/builtin_catalogue.golden`, the builtin
   Recipe view of every chart version's registry. Adding, removing or
   reordering a `manifest.yaml` row changes it, and so does editing a
   scenario's flows, platforms, auth, identity, persistence, features,
   extra values or infra type. `TestBuiltinCatalogueGolden` in
   `catalogue/builtin_test.go` fails until it is refreshed.

`deploy-camunda matrix run --shortname-filter my-scenario` now picks it
up. When you're done iterating, if it's useful to more than one person,
send a PR.

## Using operators

Some persistence and IdP options are best provisioned by a Kubernetes
**operator** (e.g. the Elastic ECK operator instead of the bundled
`elastic/elasticsearch` Helm chart). deploy-camunda exposes three
lifecycle hook types so a scenario can wire an operator-managed
dependency without leaking that logic into the platform chart.

### Skip companion Helm releases entirely (bring your own backends)

Works whether your backends are:

- **Kubernetes operators** in-cluster (ECK Elasticsearch, CNPG
  PostgreSQL, Zalando Postgres, Strimzi, …),
- **Managed cloud services** (AWS RDS / Aurora, Google Cloud SQL,
  Elastic Cloud, Azure Database), or
- **Third-party IdPs** (Auth0, Okta, Microsoft Entra, external Keycloak).

If the endpoints your Camunda chart needs are already reachable from the
cluster network, compose the deploy locally — no shipped scenario
needed. The building blocks are all in the chart already:

- **`--persistence elasticsearch-external`** — points the chart at any
  external Elasticsearch (operator-managed, managed cloud, or bare
  metal) via env vars
  (`EXTERNAL_ELASTICSEARCH_HOST/PORT/SCHEME`). Also disables the chart's
  `identity`, `camundaHub`, and `webModeler` components — each of those
  bundles its own PostgreSQL, which you don't want in a
  bring-your-own-infra deploy.
- **`--identity basic`** — no IdP. Simplest possible.
- **`--identity oidc`** — external OIDC (Entra by default; use
  `--extra-values` to override the issuer URLs for a different IdP).

Live-verified end-to-end recipe (basic auth, plain `deploy-camunda`, no
`matrix run`, no companion Helm releases):

```bash
# Point at your external ES (operator, managed service, whichever).
export EXTERNAL_ELASTICSEARCH_HOST=my-eck-cluster-es-http.eck.svc
export EXTERNAL_ELASTICSEARCH_PORT=9200
export EXTERNAL_ELASTICSEARCH_SCHEME=https

# Author a one-off overlay if you want anything scenario-shaped
# (extra-values, custom OIDC endpoints, …). Skip if you don't need it.

deploy-camunda \
  --repo-root . \
  --chart-path charts/camunda-platform-8.10 \
  --identity basic \
  --persistence elasticsearch-external \
  --test-platform gke \
  --namespace my-hcs-only \
  --release camunda \
  --ingress-base-domain <your-zone>
```

Result: one Helm release (the Camunda chart), three pods —
`connectors`, `optimize`, `zeebe`. No `identity` / `camundaHub` /
`web-modeler` (each needs its own PG). No companion Helm releases from
`test/integration/companion-values/`.

For OIDC (Entra) instead of basic auth, swap `--identity basic` for
`--identity oidc` and set `ENTRA_APP_*` env vars (see the wiring
reference below).

For anything more complex than "point at a running ES" — e.g. an
in-scenario `pre-install` hook that provisions the ECK `Elasticsearch`
CR from within the deploy flow — see the lifecycle-hooks pattern below.

### Wiring external endpoints — env-var reference

Each external component reads a fixed set of env vars (from `.env`, process
env, or per-entry `ExtraEnv` overrides). Set them before running
`deploy-camunda`. `deploy-camunda config env --show-origin` prints which
layer each variable resolved from.

**Elasticsearch** (`persistence: elasticsearch-external`):

| Var | Example | Notes |
|---|---|---|
| `EXTERNAL_ELASTICSEARCH_HOST` | `my-cluster-es-http.eck.svc` | ECK service DNS, or any reachable ES hostname. |
| `EXTERNAL_ELASTICSEARCH_PORT` | `9200` | The ES HTTP port your endpoint listens on. |
| `EXTERNAL_ELASTICSEARCH_SCHEME` | `http` or `https` | `https` if your operator terminates TLS on the ES service. |

**PostgreSQL** (`persistence: rdbms-external` — used for secondary storage):

| Var | Example | Notes |
|---|---|---|
| `POSTGRESQL_JDBC_URL` | `jdbc:postgresql://mypg.cnpg.svc:5432/postgres` | Base JDBC URL; the shipped `rdbms-external.yaml` persistence layer appends `/${GITHUB_WORKFLOW_JOB_ID}` for CI isolation. Override with an `--extra-values` layer to drop the suffix when deploying interactively. |
| `RDBMS_POSTGRESQL_USERNAME` | `camunda` | Role with `CREATEDB` or an existing database referenced by the URL. |
| `RDBMS_POSTGRESQL_PASSWORD` | *(random)* | `deploy-camunda config init` scaffolds a random value if you want a local dev credential. |

**External Keycloak** (`identity: keycloak-external`):

| Var / flag | Example | Notes |
|---|---|---|
| `CAMUNDA_KEYCLOAK_HOST` / `--keycloak-host` | `keycloak.internal.example.com` | Fully-qualified host reachable from Camunda pods and from user browsers (issuer URLs are baked from it). |
| `CAMUNDA_KEYCLOAK_PROTOCOL` / `--keycloak-protocol` | `https` | Default: `https`. |
| `CAMUNDA_KEYCLOAK_REALM` / `--keycloak-realm` | `camunda-platform` | Auto-generated if unset — set explicitly if pointing at a pre-provisioned realm. |

**OIDC** (`identity: oidc` — Entra-flavoured by default):

The shipped `oidc.yaml` layer hard-codes Microsoft Entra URLs. If you have
a generic OIDC IdP (Auth0, Okta, self-hosted Keycloak as an IdP, …),
override with an `--extra-values` overlay that replaces the `issuer`,
`authUrl`, `jwksUrl`, `tokenUrl`, and `publicIssuerUrl` fields under
`global.identity.auth`. Env vars used by the Entra path:

| Var | Notes |
|---|---|
| `ENTRA_APP_DIRECTORY_ID` | Tenant / directory GUID. |
| `ENTRA_APP_CLIENT_ID` | Registered application (client) GUID. |
| `ENTRA_APP_CLIENT_SECRET` | Client secret for the identity component. |
| `ENTRA_APP_OBJECT_ID` | Object ID used for initial-claim seed. |

With `identity: oidc-qa` (`matrix run --include-disabled`), these variables
hold the parent app. deploy-camunda uses it to register a login app
`camunda-oidc-<namespace>` for each deployment. The parent app needs these
Microsoft Graph application permissions, with admin consent:

| Permission | Used to |
|---|---|
| `Application.ReadWrite.OwnedBy` | Create the login app, set its redirect URIs, scope and app role, rotate its secret, create its service principal, and delete it at cleanup. |
| `Application.Read.All` | Read the service principals of Microsoft Graph and of the parent app. |
| `DelegatedPermissionGrant.ReadWrite.All` | Grant admin consent for the login app's delegated scopes. |
| `AppRoleAssignment.ReadWrite.All` | Assign the login app's `camunda.api.access` role to the parent app. |

For a fully generic OIDC IdP the cleanest path is to author a companion
values file (e.g. `custom-oidc.yaml`) and reference it via
`extraValues:` in your config profile.

### Lifecycle hooks

Every scenario or flow can declare one of four hooks. Hook **bodies**
live in `charts/<v>/test/ci/registry/hooks/<hook-id>.yaml` as either a
set of `fixtures:` (YAML manifests server-side-applied by the runner)
or a `script:` (bash run with a curated env). Scenarios reference a
hook by its **string ID**, not by inlining the struct:

```yaml
# in charts/<v>/test/ci/registry/scenarios/<my-scenario>.yaml
pre-install: eck-elasticsearch     # ← bare string, matches hooks/eck-elasticsearch.yaml
```

All four run **inside the deploy for a single matrix entry**, scoped
to that entry's namespace:

| Hook | When it runs | Declared at | Typical use |
|---|---|---|---|
| `pre-install` | After namespace + pull-secret creation, before `helm install` of the Camunda chart. | Scenario (`charts/<v>/test/ci/registry/scenarios/<name>.yaml`) | Provision external infra the chart depends on — a CNPG cluster, a TLS keystore, a JKS. |
| `post-infra` | After the runner has stood up companion Helm releases (Keycloak, ES, PG) and they're ready, but before the Camunda chart install. | Scenario | Bootstrap seed data into the companion infra (e.g. a Keycloak realm before the chart binds to it). |
| `post-deploy` | After the Camunda chart's `helm install` returns successfully. | Scenario | Register CRDs whose types the chart itself brings — the `gateway-keycloak` scenario uses this to apply a Gateway API `ProxySettingsPolicy`. |
| `pre-upgrade` | Between step 1 and step 2 of a two-step upgrade flow. | Flow (`charts/<v>/test/ci/registry/manifest.yaml` under `integration.flows.<flow>`) | Delete stateful resources that must be recreated on upgrade (e.g. StatefulSets + PVCs on major version bumps). |

Hooks are executed by
[`scripts/deploy-camunda/matrix/lifecycle_hook.go`](matrix/lifecycle_hook.go).
Environment exposed to each hook type differs:

- **Script hooks** (`script: my-hook.sh`): receive `TEST_NAMESPACE`,
  `KUBE_CONTEXT`, `NAMESPACE`, `RELEASE_NAME`, plus the passthrough vars
  the runner surfaces to every hook: `RDBMS_POSTGRESQL_USERNAME`,
  `RDBMS_POSTGRESQL_PASSWORD`, `GITHUB_WORKFLOW_JOB_ID`,
  `POSTGRESQL_JDBC_URL`.
- **Fixture hooks** (`fixtures: [x.yaml]`): manifests get
  `$NAMESPACE` / `$RELEASE_NAME` substituted before server-side apply,
  plus the same passthrough list. They don't see `TEST_NAMESPACE` or
  `KUBE_CONTEXT` — the runner supplies the target context directly.

### S3-compatible document-store acceptance (8.10)

The tier-2 `docs3` scenario provisions a namespace-local S3-compatible store
(Garage) with an ephemeral documents bucket. Its blocking post-deploy hook checks
upload, download, and deletion through Orchestration, plus signed-URL access
directly against the store. The fixture uses test-only credentials and is not
exposed through ingress. The full-platform Playwright suite is skipped for this
Orchestration-only scenario.

```bash
deploy-camunda matrix run --versions 8.10 --shortname-filter docs3 --shortname-exact \
  --flow-filter install --platform gke --namespace-prefix docs3-check \
  --ingress-base-domain-gke ci.distro.ultrawombat.com

# Re-run the acceptance check against an existing scenario namespace.
deploy-camunda acceptance documentstore-s3-compatible \
  --namespace docs3-check-810-docs3-inst-gke --release integration
```

The check uses the scenario's basic-auth `demo` user. Both services are reached
through temporary port-forwards; store requests retain the signed Host header.
Delete the scenario namespace after testing to remove its fixtures and data.

### Wiring the Elastic (ECK) operator as a fixture

There is no ECK-backed persistence scenario shipped today (all 8.10
Elasticsearch scenarios use the `elastic/elasticsearch` Helm chart).
The path to add one:

1. Install the ECK operator + CRDs once, cluster-wide. This is a
   prerequisite; deploy-camunda does not manage the operator itself.
   Follow Elastic's "Cloud on Kubernetes → Install" documentation.
2. Add a fixture manifest under
   `charts/<v>/test/integration/scenarios/common/resources/` that
   declares the `Elasticsearch` custom resource your scenario needs.
   Use `$NAMESPACE` / `$RELEASE_NAME` for substitution:

   ```yaml
   # charts/<v>/test/integration/scenarios/common/resources/eck-elasticsearch.yaml
   apiVersion: elasticsearch.k8s.elastic.co/v1
   kind: Elasticsearch
   metadata:
     name: $RELEASE_NAME
     namespace: $NAMESPACE
   spec:
     version: 8.14.0
     nodeSets:
       - name: default
         count: 1
         config:
           node.store.allow_mmap: false
   ```
3. Declare the hook that applies that fixture — the hook **body** lives
   in a dedicated file under `hooks/`, not inline in the scenario:

   ```yaml
   # charts/<v>/test/ci/registry/hooks/eck-elasticsearch.yaml
   fixtures:
     - eck-elasticsearch.yaml
   description: |
     Provisions an ECK-managed Elasticsearch cluster in the scenario
     namespace before helm-installing the Camunda chart. Requires the
     ECK operator's CRDs to be installed cluster-wide already.
   ```
4. Reference the hook by ID from your new scenario file:

   ```yaml
   # charts/<v>/test/ci/registry/scenarios/elasticsearch-eck.yaml
   name: elasticsearch-eck
   auth: keycloak
   flows: [install]
   identity: keycloak
   persistence: elasticsearch-external
   platforms: [gke]
   infra-type:
     gke: distroci
   dependencies:
     - keycloak
     - postgresql
   pre-install: eck-elasticsearch     # string ID → hooks/eck-elasticsearch.yaml
   ```
5. Point the Camunda chart at the ECK service via a companion values
   file overlay (`persistence: elasticsearch-external`).

For a full worked example of a load-tested ECK setup, see
[camunda/camunda#57203](https://github.com/camunda/camunda/pull/57203)
(Jonathan Ballet — load-test docs including ES operator usage).

### Testing an operator-scenario locally

Pre-install hooks are **synchronous and fail-fast**: the runner
executes them before `helm install` and aborts the deploy if a hook
returns non-zero. However, because operators provision their custom
resources asynchronously, the runner's server-side apply of a fixture
returns as soon as the CR is accepted — well before the operator has
finished provisioning it. If your Camunda chart install races the
provisioning, either:

- add a readiness gate **inside the hook** (a `script:` hook that polls
  `kubectl wait --for=jsonpath='{.status.health}'=green
  Elasticsearch/$RELEASE_NAME -n $NAMESPACE`), or
- ship an `initContainer` on the chart's dependent components that
  polls the operator resource until it's ready.

The runner logs from `lifecycle_hook.go` show applied resources under
the `hook:` log prefix.

## Registry & credentials

Two registries commonly show up on a Camunda deploy: **Docker Hub**
(for community images pulled by `docker.io`) and **Harbor / Nexus /
Camunda Harbor** (for internal images pulled by `registry.camunda.cloud`).

### Docker Hub

Anonymous rate limits will bite in shared clusters. Supply credentials
one of these ways (first non-empty wins):

- `--dockerhub-username` / `--dockerhub-password` CLI flags
- `DOCKERHUB_USERNAME` / `DOCKERHUB_PASSWORD` env
- `TEST_DOCKER_USERNAME` / `TEST_DOCKER_PASSWORD` env (CI legacy names)

Set `--ensure-docker-hub` (or `ensureDockerHub: true` in the config file)
so the runner creates a pull secret in the target namespace before
pods try to pull.

### Harbor / Camunda Cloud

For images from `registry.camunda.cloud` (Harbor):

- `--docker-username` / `--docker-password` CLI flags
- `HARBOR_USERNAME` / `HARBOR_PASSWORD` env
- `TEST_DOCKER_USERNAME_CAMUNDA_CLOUD` / `TEST_DOCKER_PASSWORD_CAMUNDA_CLOUD` env
- `NEXUS_USERNAME` / `NEXUS_PASSWORD` env

Set `--ensure-docker-registry` (or `ensureDockerRegistry: true`) to
create the Harbor pull secret. `deploy-camunda doctor` reports both
registries' credentials as ✓/✗ and only fails when the matching
`--ensure-docker-*` flag makes the pull secret mandatory. In
`matrix run`, topology entries always create the Harbor pull secret
regardless of `--ensure-docker-registry`, since they pull Camunda images
from Harbor.

### Persisting credentials

Never commit credentials to `.deploy-camunda.yaml`. For local use, store
them once in macOS Keychain, Linux Secret Service, or Windows Credential
Manager:

```bash
deploy-camunda credentials configure --registry harbor
deploy-camunda credentials configure --registry dockerhub
deploy-camunda credentials status
```

The password/token prompt disables terminal echo. Use a Harbor robot
credential and a Docker Hub access token rather than account passwords.
Headless CI continues to use environment variables; unavailable desktop
keyrings, and corrupt or incomplete entries, are treated as not
configured during implicit lookup. `deploy-camunda credentials status`
still surfaces such entries; run `deploy-camunda credentials delete
--registry <harbor|dockerhub>` to reset a bad one.

Credential precedence is CLI/config pair, environment or `.env` pair,
then OS keyring. `deploy-camunda config env --show-origin`
prints which layer each variable resolved from — process env vs `.env`
vs per-entry override.

## Environment & secret model

For configuration fields (chart, namespace, platform, kube-context, …):

```
CLI flags  >  active deployment in config file  >  root config  >  built-in defaults
```

The config file is resolved in this order (first that exists wins):

1. `--config <path>` if given
2. `.deploy-camunda.yaml` in the current directory
3. `.deploy-camunda.yaml` in the repo root
4. `~/.config/camunda/deploy.yaml`

`CAMUNDA_*` environment variables override config-file values (e.g.
`CAMUNDA_PLATFORM`, `CAMUNDA_LOG_LEVEL`).

For **environment variables** substituted into scenario values files
(`$VAR` / `${VAR}` placeholders) and packed into secrets:

```
process environment  <  .env file  <  per-entry overrides (ExtraEnv)
```

Later layers win. `deploy-camunda config env --show-origin` prints
exactly which layer each variable resolved from. The `.env` file is
read without mutating your shell, and `config init` /
`--interactive` / `--auto-generate-secrets` write back to it
format-preservingly (comments and ordering are kept).

> Never commit `.env`. Generate it on demand (`config init`,
> `--auto-generate-secrets`, or `scripts/render-e2e-env.sh`).

### Vault secret mapping

`--vault-secret-mapping` (or the `vaultSecretMapping` config field)
lists which env vars get packed into a Kubernetes `Secret`. Format:

```
vault/path VAR1,VAR2 | ALIAS1,ALIAS2;
vault/path VAR3;
```

- Unset vars are **omitted with a warning** (the Secret simply lacks
  those keys). Pass `--strict-secrets` to fail instead — useful in CI
  so an incomplete Secret never ships and surfaces later as a
  crashing pod.
- `deploy-camunda doctor` lists any mapping vars that are currently unset.

The mapping used by `--auto-generate-secrets` / `config init` is data,
not code — edit
[`deploy/data/test-secret-mapping.yaml`](deploy/data/test-secret-mapping.yaml)
to change which variables are scaffolded, no Go changes required.

### Companion-chart env vars

Some scenarios deploy companion charts whose values files require
their own env vars — `RDBMS_POSTGRESQL_USERNAME` /
`RDBMS_POSTGRESQL_PASSWORD` for the `elasticsearch`/`rdbms` family, for
example. The preflight validates these too (the "companion env vars"
check), so a missing `RDBMS_POSTGRESQL_*` is reported up front rather
than failing partway through value preparation. `config init` offers
to scaffold local dev credentials, and `doctor --fix` prompts for any
that are still missing.

### Deploy-computed variables

Some `$PLACEHOLDER`s in scenario values are filled in by the deploy
machinery itself, not by you: `CAMUNDA_HOSTNAME`, `KEYCLOAK_REALM`,
the `*_INDEX_PREFIX` vars, `FLOW`, `KEYCLOAK_EXT_*`, `VENOM_CLIENT_ID`,
`CONNECTORS_CLIENT_ID`. The preflight evaluates placeholders against
the same environment the deploy will build (`buildScenarioEnv`), so
these are correctly recognised as satisfied and never flagged — only
variables you actually need to provide are reported.

### Layered values are scanned in full

A scenario's values are composed from layers — `base` + `identity/<id>`
+ `persistence/<backend>` + `platform/<p>` + `features/<f>`. The
preflight resolves the same layered set the deploy composes and scans
every layer for placeholders, so a `$VAR` introduced by a persistence
or identity layer (e.g. `$VENOM_CLIENT_ID` in
`values/persistence/elasticsearch.yaml`) is caught up front rather
than surfacing mid-deploy.

## CI vs local usage

Some files in the repo look tempting to edit but are consumed by CI
and should be left alone by external users. The three that trip people
up:

| File | Audience | External users |
|---|---|---|
| `.deploy-camunda.yaml.template` (repo root) | Advanced reference — every field, plus matrix config. | Read for reference; copy the [`getting-started`](examples/getting-started.deploy-camunda.yaml) starter instead. |
| `charts/chart-versions.yaml` | CI/release tooling + Renovate. | Read via `deploy-camunda matrix list`; never edit. |
| `charts/<v>/test/ci-test-config.yaml` | GitHub Actions unit-test workflow. | Never edit. |

Everything under `scripts/deploy-camunda/examples/` is for external
users to copy. Everything under `charts/<v>/test/ci/registry/` is
part of the scenario catalog — external users add new scenarios there
by PR, but should not edit existing entries without owning the change.

## Troubleshooting

The three issues that come up most often on first contact:

### `docker.io` anonymous rate limit / `TooManyRequests`

Symptom: pods stuck in `ImagePullBackOff` with
`toomanyrequests: You have reached your unauthenticated pull rate limit`.

Fix: pass Docker Hub credentials **and** `--ensure-docker-hub` so the
runner creates a pull secret in the target namespace:

```bash
DOCKERHUB_USERNAME=... DOCKERHUB_PASSWORD=... \
deploy-camunda matrix run \
  --repo-root . --versions 8.10 --shortname-filter keycloak-original \
  --ingress-base-domain <zone> --ensure-docker-hub
```

Or persist the credentials in `.env` (via `deploy-camunda config init`)
and put `ensureDockerHub: true` in the deployment profile in
`.deploy-camunda.yaml`.

### Ingress domain not found / `CAMUNDA_HOSTNAME` empty

Symptom: preflight reports `CAMUNDA_HOSTNAME` unresolved, or Keycloak
issues callbacks to `null` / `localhost`.

Fix: `--ingress-base-domain` (or `ingressBaseDomain:` in the config
file) is required, and how the runner turns it into a hostname
depends on which subcommand you're using:

- **`deploy-camunda matrix run`** auto-uses each matrix entry's
  namespace as the subdomain, so `CAMUNDA_HOSTNAME` becomes
  `<namespace>.<ingress-base-domain>` automatically.
- **Root `deploy-camunda`** (single deploy) requires **both**
  `ingressSubdomain` and `ingressBaseDomain` — see
  [`config/merge.go`'s `ResolveIngressHostname`](config/merge.go). Set
  either both fields, or `ingressHostname` as a full FQDN override.

Set the base domain to the DNS zone your cluster's ingress controller
serves — for example `ci.distro.ultrawombat.com` in Camunda CI or
`apps.mycompany.example` in your own cluster.

### Operator CRDs missing

Symptom: `no matches for kind "Elasticsearch" in version
"elasticsearch.k8s.elastic.co/v1"` (or similar) when the deploy
applies a pre-install fixture.

Fix: install the operator + CRDs cluster-wide **before** running
`deploy-camunda`. Operators are a
[prerequisite](#prerequisites), not something deploy-camunda
provisions for you. See [Using operators](#using-operators) for how
to wire an operator-provisioned dependency into a scenario.

### Image cannot be pulled — the deploy aborts instead of timing out

Symptom: the deploy stops after ~1 minute with

```
helm upgrade --install aborted early: unresolvable container image:
image "registry.camunda.cloud/vendor-ee/postgresql:15.18.0-debian-12-r17" for
container "postgresql" in pod "integration-postgresql-0" cannot be pulled ...
```

This is deliberate. An image the registry will not serve cannot become
available inside the Helm timeout, so waiting the remaining 19 minutes only
buys a `context deadline exceeded` that names neither the image nor the
reason. Two guards produce this:

- **Preflight (before any cluster mutation).** When the resolved values chain
  includes the enterprise overlay (`values-enterprise.yaml`, reached as
  `values/features/enterprise.yaml`), every image it pins completely
  (`registry` + `repository` + `tag`) is resolved on `linux/amd64` — the index
  *and* the per-platform child manifest it references. An index-only probe
  passes when the child is missing, which is the exact failure mode of
  [#6804](https://github.com/camunda/camunda-platform-helm/issues/6804).
  Scenarios without the overlay make no registry calls at all.

  Only one condition fails the preflight: the registry serves the index and then
  denies the child that index advertises. Anything that merely prevents the
  check from running — no Docker binary, no credentials, no network — is a
  warning, because it says nothing about the images.
- **In-flight guard (during `helm --wait`).** Pods are polled every 15s.
  When the same container reports `ErrImagePull`/`ImagePullBackOff` with a
  `not found` / `manifest unknown` registry message on two consecutive
  polls, the wait is aborted and the error names the pod, container and
  image.

Auth failures are *not* treated as terminal — they are covered by the
credential preflight and a retry can still fix them.

The same index-and-child probe runs standalone as `deploy-camunda
check-enterprise-images`, which gates `values-enterprise.yaml` pull requests and
runs daily against the real registry
([workflow](../../.github/workflows/check-values-enterprise.yaml)). It differs
from the preflight in one respect: there Docker and credentials are guaranteed,
so an image it cannot verify fails the run instead of warning.

Neither guard can make a broken deploy succeed; they only shorten one that
was already doomed. To opt out:

```bash
# skip the preflight registry round-trips
export DEPLOY_CAMUNDA_SKIP_IMAGE_MANIFEST_CHECK=true
# let the wait run to its timeout instead of aborting
export DEPLOY_CAMUNDA_IMAGE_PULL_GUARD=off
```

### Running pods remain unready

When Helm reports a wait timeout during install or upgrade, including waits
implied by `--atomic`, the error includes a best-effort summary of running,
unready containers belonging to that release: namespace,
pod, container, restart count, and a readiness-failure indicator with reason
`Unhealthy` when a matching event is available. Free-form event messages are
omitted. Main and companion releases use the same reporting path.
Template, authorization, and other unrelated Helm failures do not trigger collection.
Collection has a five-second budget and preserves the original Helm error if
the Kubernetes API or events are unavailable. It does not shorten the Helm
timeout, infer dependency failures, or require the separate `watch` command.

### General diagnostics

Two commands cover most first-pass debugging:

- `deploy-camunda doctor` — read-only preflight checklist: config,
  kube-context reachability, docker creds, vault-mapping vars,
  scenario `$PLACEHOLDER`s, companion vars. `--fix` prompts for
  missing vars and writes them to `.env`. Exits non-zero on any ✗.
  `--format json` (default `text`) prints one `deploy-camunda/v1`
  `Result` envelope instead: every check in `outputs.checks`, unset
  variable names in `outputs.missingEnv`, each ✗ in `errors`, and
  `slots: []`. Values of secrets are never included. Not combinable
  with `--fix`.
- `deploy-camunda config env --show-origin` — effective env table
  with source per key; secrets masked unless `--unmask`.

For a full command reference and operational patterns, see
[`../../SKILLS.md`](../../SKILLS.md).

## Command reference

| Command | Purpose |
| --- | --- |
| `deploy-camunda` | Deploy a single scenario using the active profile in `.deploy-camunda.yaml` (or CLI flags). |
| `deploy-camunda matrix list` | Preview the matrix of `(version, scenario, flow)` combinations without deploying. |
| `deploy-camunda matrix run` | Deploy every entry the matrix would generate (filter with `--versions`, `--shortname-filter`, `--flow-filter`). |
| `deploy-camunda config init` | Interactive first-run setup (wizard). |
| `deploy-camunda config init --from-example <name>` | Non-interactively drop an embedded starter file into place. |
| `deploy-camunda config init --non-interactive` | Verify an existing config file + run `doctor` without any prompting. Suitable for CI. |
| `deploy-camunda config init --list-examples` | List the embedded starter templates. |
| `deploy-camunda doctor [--fix] [--format text\|json]` | Preflight checklist. |
| `deploy-camunda config env [--show-origin] [--unmask]` | Show effective env variables with provenance. |
| `deploy-camunda config set/get/list/use/create/show` | Manage deployment profiles. |
| `deploy-camunda watch --namespace <ns> --kube-context <ctx>` | Poll a running deploy and diagnose CrashLoopBackOff / ImagePullBackOff live. Use the same explicit context as the deploy. |

### Matrix flags reference

| Flag | Default | Purpose |
| --- | --- | --- |
| `--scenario-filter` | `""` | Filter scenarios by substring match (comma-separated for multiple). |
| `--shortname-exact` | `false` | Treat `--shortname-filter` values as exact matches instead of substrings. |
| `--format` | `"table"` | Output format for `matrix list` (`table`, `json`). |
| `--tier` | `0` | Filter entries by tier (1=PR CI, 2=merge-queue only, 0=all). |
| `--dry-run` | `false` | Log what would be deployed without touching the cluster. |
| `--coverage` | `false` | Show layer-breakdown report of tested configurations without deploying. |
| `--test-e2e` | `false` | Run e2e tests after each deployment. |
| `--test-all` | `false` | Run all e2e tests after each deployment. |
| `--stop-on-failure` | `false` | Stop matrix execution on first failure instead of draining remaining entries. |
| `--kube-context` | `""` | Default Kubernetes context for all platforms. |
| `--kube-context-gke` | `""` | Kubernetes context for GKE entries. |
| `--kube-context-eks` | `""` | Kubernetes context for EKS entries. |
| `--ingress-base-domain-gke` | `""` | Ingress base domain for GKE entries (e.g. `ci.distro.ultrawombat.com`). |
| `--ingress-base-domain-eks` | `""` | Ingress base domain for EKS entries (e.g. `distribution.aws.camunda.cloud`). |
| `--max-parallel` | `1` | Maximum number of matrix entries to deploy concurrently. |
| `--env-file-8.6` | `""` | Path to `.env` file for 8.6 entries. |
| `--env-file-8.7` | `""` | Path to `.env` file for 8.7 entries. |
| `--env-file-8.8` | `""` | Path to `.env` file for 8.8 entries. |
| `--env-file-8.9` | `""` | Path to `.env` file for 8.9 entries. |
| `--skip-dependency-update` | `false` | Skip `helm dependency update` before deploying. |
| `--use-vault-backed-secrets` | `false` | Use vault-backed external secrets for all platforms. |
| `--use-vault-backed-secrets-gke` | `false` | Use vault-backed external secrets for GKE entries. |
| `--use-vault-backed-secrets-eks` | `false` | Use vault-backed external secrets for EKS entries. |
| `--upgrade-from-version` | `""` | Override auto-resolved base chart version for upgrade flows (e.g. `13.5.0`). |
| `--use-latest` | `false` | Use `values-latest.yaml` from chart root instead of `values-digest.yaml`. |
| `--use-qa` | `false` | Force `base-qa` layer inclusion for all entries regardless of scenario config. |
| `--force-image-overrides` | `false` | Bypass OCI immutability guard to allow chart-root image overlays when `--chart-ref` is set. |
| `--yes` | `false` | Skip confirmation prompts (e.g. e2e threshold warning). |
| `--log-dir` | `""` | Write logs to directory and display live status table. |
| `--extra-helm-arg` | `[]` | Extra argument appended to every helm command (repeatable). |
| `--extra-helm-set` | `[]` | Extra helm `--set key=value` applied to every entry (repeatable or comma-separated). |
| `--chart-ref` | `""` | Override chart source with an OCI reference or `.tgz` archive path. |
| `--chart-version` | `""` | Chart version to install when `--chart-ref` is set. |
| `--wait-ingress-ready` | `false` | Fail entry if ingress host is not publicly DNS-resolvable and HTTP-reachable after deploy. |
| `--ingress-ready-timeout` | `8` | Timeout in minutes for `--wait-ingress-ready`. With `--wait-ingress-ready`, a value below `1` is an error. |

## Watch internals

`deploy-camunda watch` usage lives in `.claude/skills/deploy-camunda/SKILL.md`. This section documents the mechanics.

**What the watcher does each tick:**

1. `kubectl get pods,events,pvcs -n <ns> -o json` + `helm status -o json`.
2. Pipes the snapshot JSON to the agent CLI (`claude` or `opencode`, whichever is on `PATH`) in headless mode with the `debug-failing-pods` skill prompt. The watcher does not call any API directly — it uses that CLI's existing auth and model configuration.
3. Parses the verdict JSON. Acts on `recommended_action`:
   - `wait` — keep polling silently.
   - `investigate` — print diagnosis, keep polling.
   - `abort` — print diagnosis; auto-exit non-zero only if `confidence` is at or above `--abort-confidence` (default 0 disables auto-abort).

The watcher does not observe the deploy process itself. It can only infer progress from resources in
the selected cluster and namespace. Repeated empty snapshots or `release not found` messages can
mean the deploy is blocked before Helm, including while waiting for ExternalSecrets. Confirm that
the watcher uses the deploy's exact context, inspect the deploy output, and check namespace events.
Use `--abort-confidence 0.85` when the watcher should stop on a high-confidence terminal diagnosis.

**Verdict schema** (the skill must produce exactly this shape):

```json
{
  "diagnosis": "<one paragraph>",
  "causal_chain": ["t+12s FailedMount(secret/...)", "t+30s CrashLoopBackOff"],
  "confidence": 0.92,
  "recommended_action": "abort",
  "evidence": ["pod=keycloak-0", "event=FailedMount"]
}
```

**Eval workflow.** When `--corpus-dir` is set, every tick is persisted as a JSON file containing the snapshot, raw agent output, and parsed verdict. Replay a saved corpus to regression-test prompt or model changes:

```bash
deploy-camunda watch replay ~/eval/snapshots
# Prints a per-tick diff between recorded and freshly-replayed verdicts.
# Exits non-zero (with --strict, default) if any action class regresses.
```

Build the corpus by running `watch --corpus-dir` on at least 5 deliberately broken installs (delete a referenced secret, mistype an image tag, undersize a quota, set too-small JVM heap, break a CRD reference) before promoting auto-abort to actionable.
