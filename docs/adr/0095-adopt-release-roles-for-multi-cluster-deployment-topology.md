# Adopt release roles for multi-cluster deployment topology

- Status: accepted
- Date: 2026-07-29
- Decision-makers: Distribution team, Management Identity owners, Camunda Hub owners, Optimize owners

## Context and Problem Statement

The Camunda Platform Helm chart is an umbrella chart that can deploy management plane components
(Management Identity and Camunda Hub) and workload-plane components (Orchestration Cluster,
Connectors, and Optimize) in one release. Operators also need to run one shared management plane with
multiple independently deployed Orchestration Clusters. Namespace placement alone does not describe
that relationship: the Hub release must register clients and permissions, publish Camunda Hub
inventory, and provide a reachable Management Identity service, while each orchestration release must
retain its own authentication, storage, scaling, and lifecycle configuration.

Existing values support one remote workload through component-specific `alwaysRegister` switches and
manual Camunda Hub cluster inventory. Extending those singular switches for every additional cluster
would duplicate configuration across unrelated value trees and make the Hub and workload
releases disagree about cluster identity, endpoints, clients, audiences, roles, and secrets.

The chart therefore needs a durable contract that expresses how each Helm release participates in the
overall deployment, without coupling the contract to a particular namespace layout or requiring
imperative cluster discovery.

Physical Tenants add a fourth participant to that picture. An Orchestration Cluster can host several
tenants, and each tenant needs its own Optimize: Optimize reads exported records from one index
prefix, so one Optimize instance can serve exactly one tenant. Running those instances inside the
orchestration release would couple every tenant's Optimize lifecycle to the Orchestration Cluster's
StatefulSet, and the workload release would have to describe a set of tenants it does not own. A
release whose role is to run one Optimize against one tenant's storage is therefore a distinct
participant, not a variation of an orchestration release.

Tenant configuration itself is a separate question from topology. Under
[ADR 0091](0091-adopt-component-extraconfiguration-as-the-standard-application-configuration-mechanism.md)
a release's role is Tier 2 cross-component coordination, while a tenant's own settings are Tier 1
application configuration; the two therefore live in different places, and this ADR records that
boundary so it is not relitigated per feature.

### Applicability by version

The full contract applies to the Camunda 8.10 Helm chart and later chart versions that retain the
Hub/workload topology.

Camunda Hub 8.10 can manage Orchestration Clusters 8.7 through 8.10, so charts 8.7, 8.8, and 8.9
carry the subset of the contract that a workload release needs to connect to an 8.10 Hub release
(constraint 17). Hub mode and the cluster inventory stay in 8.10, because Camunda Hub does not exist
in the earlier charts.

The `optimize` role and the Physical Tenant constraints below apply from the 8.10 chart, where
Physical Tenants first ship.

## Decision Drivers

- **One authoritative inventory.** Management Identity registration and Camunda Hub inventory must be
  derived from the same cluster records so client, audience, role, and endpoint configuration cannot
  drift independently.
- **Independent workload releases.** Each Orchestration Cluster must remain deployable, scalable,
  upgradable, and removable without declaring sibling clusters or duplicating its component settings
  under a Hub-only abstraction.
- **Backward compatibility.** Existing combined releases and existing `alwaysRegister` and manual Hub
  inventory values must continue to render as before unless topology mode is explicitly selected.
- **Declarative GitOps operation.** Helm, Argo CD, and Flux must render the same desired resources from
  values alone. The contract must not depend on `.Release.IsUpgrade`, live-cluster `lookup`, or
  imperative discovery.
- **Security isolation.** Multiple clusters that share a management plane or secondary storage must be
  able to use distinct clients, audiences, roles, secrets, and storage prefixes.
- **Future packaging independence.** The relationship between Hub and workload releases must
  survive a future split of the umbrella chart into separately published charts.

## Considered Options

- **Keep manual component configuration only.** Continue using `alwaysRegister` switches, disabled
  component values in the Hub release, and manual `camundaHub.restapi.clusters`. Rejected
  because each additional cluster duplicates related state across multiple value trees and leaves no
  authoritative cluster record.
- **Discover releases from the Kubernetes API.** Have the Hub release or chart enumerate
  namespaces, labels, Services, or Helm releases. Rejected because rendering would depend on cluster
  access and timing, would differ between Helm and GitOps tools, and would require broad discovery
  permissions.
- **Place full component configuration in Hub topology records.** Make the Hub release
  own every workload's complete auth, storage, and runtime configuration. Rejected because workload
  releases would no longer be self-contained and every workload change would require coordinated
  Hub updates.
- **Adopt explicit release roles with Hub-owned cluster inventory (chosen).** Each release declares
  its role. The Hub release owns remote cluster records used for central registration and Hub
  inventory; orchestration releases retain their existing component values and connect either to
  the Hub service or directly to an external OIDC provider.

## Decision Outcome

Adopt an explicit release-role contract under `global.topology`, with one Hub release owning
cluster inventory and any number of independently configured orchestration releases.

The following constraints are normative:

1. **Release roles.** A release MUST use one of `combined`, `hub`, `orchestration`, or
   `optimize`. `combined` MUST remain the default and MUST preserve existing single-release
   behavior.
2. **Hub ownership.** A Hub release MUST run Management Identity and MAY run Camunda
   Hub. It MUST be the only release that declares `global.topology.clusters` for the deployment.
3. **Cluster records.** Each Hub cluster record MUST have a stable unique ID and MUST declare
   the enabled workload components, external identity, client and audience identifiers, role policy,
   endpoint inventory, and namespace/release information needed to derive defaults.
4. **Shared derivation.** Management Identity presets, permissions, roles, Keycloak client
   initialization, and generated Camunda Hub inventory MUST derive from the same cluster records.
   Explicit manual Hub inventory MAY override generated inventory for backward compatibility.
5. **Workload ownership.** An orchestration release MUST remain self-contained. Existing
   `orchestration`, `connectors`, `optimize`, authentication, persistence, and Kubernetes workload
   values remain authoritative. The release MUST NOT declare sibling orchestration clusters.
6. **Management Identity connection.** An orchestration release MUST disable its local Management
   Identity workload. It MAY omit `global.identity.service.url` when only Orchestration and
   Connectors authenticate, directly with an external OIDC provider. Optimize calls Management
   Identity to resolve permissions when it verifies a bearer token, so an orchestration release
   that enables Optimize MUST provide a reachable `optimize.identity.service.url` or
   `global.identity.service.url`.
   Authentication values in the workload release MUST match the corresponding Hub cluster record.
7. **OIDC topology.** Hub topology connections represented in Camunda Hub MUST use OIDC bearer
   tokens. Client IDs, audiences, role names, and generated Hub cluster IDs MUST be unique across
   built-in, legacy, custom, and topology-managed resources. When the identity provider is not
   Keycloak, a component MAY use its own client ID as its audience; Microsoft Entra ID v2.0 access
   tokens always carry the client ID of the API's app registration as the audience. With Keycloak,
   Management Identity creates the client and the audience as separate Keycloak clients, so they
   MUST differ.
8. **Namespace independence.** Generated service endpoints MAY use same-Kubernetes-cluster DNS
   defaults. Operators MUST be able to override every endpoint needed when those defaults are not
   routable. The topology contract describes release relationships, not a requirement to use specific
   namespace names.
9. **Storage isolation.** Orchestration releases that share Elasticsearch or OpenSearch MUST use
   distinct Orchestration Cluster, Legacy Zeebe Exporter, Optimize reader, and Optimize application
   index prefixes. The chart and documentation MUST not imply that authentication isolation also
   isolates storage.
10. **Declarative rendering.** Resource ownership and topology behavior MUST render deterministically
    from values. Templates MUST NOT use release-operation state or live-cluster discovery to decide
    which topology resources exist.
11. **Additive reconciliation.** Generated Identity and Keycloak initialization is additive. Removing
    a cluster record MUST NOT implicitly delete external clients, resource servers, permissions, or
    roles. Explicit cleanup remains an operator responsibility until managed deletion semantics are
    designed and approved separately.
12. **Compatibility.** Existing singular `alwaysRegister`, component authentication, and manual Hub
    inventory values remain supported. Any future removal MUST follow the
    [deprecation policy](../policies/breaking-changes.md#deprecation-policy).
13. **Packaging.** The public contract MUST describe deployment roles and connectivity rather than
    umbrella-chart internals so a future Hub/workload chart split can implement the same
    semantics without replacing the operator-facing model.

14. **Optimize role.** An `optimize` release MUST deploy Optimize and no other Camunda
    component, and every other component MUST be gated off by the role rather than by the operator
    disabling each one. It MUST NOT declare sibling clusters or tenants. It MUST be able to
    configure its own authentication and Management Identity connection on the `optimize`
    component, because a release that deploys one component has no meaningful release-shared
    `global` scope. It MUST have a resolvable Management Identity URL, an enabled secondary-storage
    backend of its own, and — when the chart renders that release's ingress or gateway — a context
    path, since the shared Ingress emits no Optimize rule without one.
15. **Physical Tenant configuration ownership.** A Physical Tenant's own configuration is
    application configuration and is Tier 1 under ADR 0091, so it MUST be supplied through
    `orchestration.extraConfiguration` and MUST NOT gain typed `values.yaml` keys. The chart MAY
    detect that tenants are declared in order to enforce constraints on its own inputs, and MUST
    then require OIDC authentication and an explicitly pinned issuer, because the Orchestration
    Cluster rejects a provider without `issuerUri` once tenants exist and the issuer cannot be
    derived from a network route. Detection MUST match every configuration form the application
    accepts, or a differently written file evades the check.
16. **Per-tenant Optimize identity.** A Hub cluster record MUST be able to describe one Optimize
    per Physical Tenant, each with its own client id and its own resource server, so that a token
    minted for one tenant's Optimize is not valid at another's. A deployment MAY still point several
    tenants at one shared audience, in which case those instances are separated by client identity
    only; neither the chart nor the documentation may describe that arrangement as authorization
    isolation. Constraint 9 already separates their storage, and storage isolation MUST NOT be read
    as implying authorization isolation either.
17. **Charts 8.7 through 8.9.** These charts MUST support only the `combined` and `orchestration`
    roles. An orchestration release on these charts MUST provide a reachable
    `global.identity.service.url` for the 8.10 Hub release. It MUST keep its version-specific
    workload components: the unified Orchestration Cluster in 8.8 and 8.9, and Zeebe, Zeebe Gateway,
    Operate, Tasklist, Connectors, and Optimize in 8.7. Hub inventory for an 8.7 release MUST use the legacy Operate, Tasklist, and
    Zeebe service endpoints and MUST NOT publish an Orchestration Admin component. CI MUST test one
    8.10 Hub release against 8.10, 8.9, 8.8, and 8.7 orchestration releases, each deployed from its
    own chart and values layers.

The initial chart implementation is scoped to fresh 8.10 topology deployments. Converting an existing
combined production release into split releases requires separate data, storage, and rollback planning
and is not defined by this ADR.

### Positive Consequences

- Management Identity and Camunda Hub consume one authoritative cluster inventory.
- Operators can add independently configured Orchestration Clusters without duplicating sibling state.
- Existing combined releases retain their default behavior.
- GitOps tools and Helm render the same topology resources.
- Client, role, endpoint, and storage isolation requirements become explicit and testable.
- The model can survive future chart decomposition.
- Every Orchestration Cluster version that Camunda Hub 8.10 supports has one tested workload-only
  deployment contract.

### Negative Consequences

- The Hub inventory introduces a durable public values API that must evolve compatibly.
- Additive Identity reconciliation leaves explicit cleanup work when clusters are removed or renamed.
- Cluster records duplicate a subset of workload authentication identifiers so Hub can register
  them; validation is required to prevent drift and collisions.
- Same-cluster service discovery is only a default. Cross-cluster routing, trust, and failure handling
  remain operator responsibilities unless separately standardized.
- Supporting more clusters increases Identity initialization state and Camunda Hub polling load;
  supported scale limits require operational validation.
- Per-tenant Optimize resource servers add another set of Identity records to reconcile per cluster,
  and a deployment that leaves tenants on one shared audience still gets client-identity separation
  only. That weaker arrangement is easy to reach by omission, so it needs to be visible in
  documentation rather than inferred from the presence of per-tenant records.
- A tenant's configuration lives in `extraConfiguration`, so the chart cannot validate it. Declaring
  any tenant also stops the default tenant inheriting the release's root exporters, which the chart
  previously hid by generating that block; a hand-written file must supply it, and omitting it stops
  the default tenant exporting silently.
- The `orchestration` role has version-specific implementation details, because 8.7 predates the
  unified Orchestration Cluster. Changes to the 8.10 inventory contract must keep the legacy 8.7
  endpoint mapping while 8.7 is supported.
- The backported role adds a public value to every supported patch line.

## Links

- Builds on [ADR 0026 — Hoist Identity authentication secrets to the parent chart to enable multi-namespace deployment](0026-hoist-identity-authentication-secrets-to-the-parent-chart.md): established shared authentication values needed across release boundaries.
- Builds on [ADR 0030 — Support OIDC as an alternative identity provider to Keycloak](0030-support-oidc-as-an-alternative-identity-provider-to.md): established external OIDC support and provider ownership boundaries.
- Builds on [ADR 0091 — Standardize `<component>.extraConfiguration` as the Application Configuration Mechanism](0091-adopt-component-extraconfiguration-as-the-standard-application-configuration-mechanism.md): classifies topology and cross-component coordination as Tier 2 Helm configuration.
- Related implementation: [camunda-platform-helm#6688](https://github.com/camunda/camunda-platform-helm/pull/6688).
- Related E2E support: [c8-cross-component-e2e-tests#2884](https://github.com/camunda/c8-cross-component-e2e-tests/pull/2884).
- Related documentation: [camunda-docs#9480](https://github.com/camunda/camunda-docs/pull/9480).
- Optimize role implementation: [camunda-platform-helm#6884](https://github.com/camunda/camunda-platform-helm/pull/6884).
- Physical Tenant configuration through `extraConfiguration`: [camunda-platform-helm#6889](https://github.com/camunda/camunda-platform-helm/pull/6889).
- Per-tenant Optimize client and audience: [camunda-platform-helm#6902](https://github.com/camunda/camunda-platform-helm/pull/6902).

## Changelog

- 2026-09-22 — [#7012](https://github.com/camunda/camunda-platform-helm/pull/7012) — Backport the `orchestration` role to charts 8.7, 8.8, and 8.9 (was ADR 0098).
- 2026-10-06 — [#7476](https://github.com/camunda/camunda-platform-helm/pull/7476) — Rename "Hub plane" to "management plane" to match the docs glossary.
- 2026-10-13 — [#7545](https://github.com/camunda/camunda-platform-helm/pull/7545) — Point the removal timing of existing values to the deprecation policy.
- 2026-12-11 — [#8158](https://github.com/camunda/camunda-platform-helm/pull/8158) — Allow a component's own client ID as its audience when the identity provider is not Keycloak.
