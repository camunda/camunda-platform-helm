# Render opt-in NetworkPolicies from the chart

- Status: proposed
- Date: 2026-12-14
- Decision-makers: Distribution team

## Context and Problem Statement

The Camunda templates on `main` render no NetworkPolicy in any chart version. Some bundled
dependency charts have their own NetworkPolicy templates: for example `keycloak-24`, used by
the 8.7 to 8.9 charts when `identityKeycloak.enabled` is set (default `false` in 8.9), sets
`networkPolicy.enabled: true` by default. Those policies cover only the dependency's pods.
Users who want network isolation for Camunda components write their own policies, and so must know each component's ports and
which component calls which.

The proposed feature, tracked in
[camunda/product-hub#3519](https://github.com/camunda/product-hub/issues/3519), adds
NetworkPolicies rendered by the 8.11 chart (`charts/camunda-platform-8.11`). It is not merged.

The chart design principles in `docs/index.md` say the chart "should not embed opinionated
choices for monitoring, security, or identity management solutions". A chart-rendered
NetworkPolicy is such a choice, so the feature needs a recorded exception. An automated review
of the feature asked for this ADR.

### Applicability by version

- **8.11** (`charts/camunda-platform-8.11`): the chart line the feature targets. It is not merged.
- **8.6 to 8.10**: not covered. Their Camunda templates render no NetworkPolicy. A port to any
  of them needs its own decision under `docs/policies/backporting.md`.

## Decision Drivers

- **Design principle.** The chart must not impose a security posture on users who did not ask
  for one.
- **Knowledge of traffic.** Only the chart knows each component's ports and callers. Users who
  write their own policies must copy that knowledge and keep it in sync with every release.
- **Portability.** The chart must render on any conformant Kubernetes cluster.

## Considered Options

- **User-owned policies (current state on `main`).** The Camunda templates render none for
  Camunda components (bundled dependency charts may render their own) and the docs list the
  ports. Rejected because every user must reproduce and maintain the port and call map.
- **CNI-specific resources** (for example Cilium or Calico policy CRDs). Rejected because they
  need CRDs and a specific CNI. Hostname-based egress stays a documented user extension.
- **Chart-rendered, opt-in NetworkPolicies (chosen).** Standard `networking.k8s.io/v1`
  NetworkPolicy objects, rendered only when the user enables them.

## Decision Outcome

The chart renders standard Kubernetes NetworkPolicies as an explicit, opt-in exception to the
"no embedded security choices" principle. The value names below are proposed and not on `main`.

1. The chart MUST NOT render any NetworkPolicy unless the user enables the feature
   (proposed: `global.networkPolicy.enabled`). The default MUST be off.
2. The chart MUST render only `networking.k8s.io/v1` NetworkPolicy, never CNI-specific
   resources.
3. Users MUST be able to widen the rendered rules (proposed: `extraRules`,
   `allowedNamespaces`) and to switch off the policy of each component.
4. Once enabled, the default inside the release namespace MUST be strict per-component rules
   (proposed: `global.networkPolicy.releaseNamespace: component`).

### Positive Consequences

- Users who opt in get least-privilege rules that follow the chart's ports.
- Users who do not opt in get no change in rendered output.

### Negative Consequences

- **Strict default.** Once enabled, only per-component client ports and the calls each
  component makes are allowed in the release namespace. The rendered rules do not open
  management ports (for example Orchestration 9600), so in-namespace scrapers and custom pods
  need explicit rules. Whether traffic is blocked depends on the cluster: NetworkPolicy is
  enforced only by a network plugin that supports it, and Kubernetes allows the union of all
  policies that select a pod, so another policy that allows the traffic still permits it.
  Decided by Eamonn Moloney on 8 Dec 2026 (comment on product-hub#3519).
- **Upgrade hazard.** Enabling policies on an existing release, or upgrading with them
  enabled, removes in-namespace access to management ports. Monitoring that relies on them
  must be opened before the upgrade. Not yet tested with the Camunda chart on a cluster; follows from the proposed default.
- **Fail-open hazard.** If an upgrade passes values that omit the enable flag (for example a
  new values file without `--reuse-values`), the chart renders no NetworkPolicy and Helm
  deletes the existing ones, with no chart warning. Isolation is then removed silently.
  Not yet tested with the Camunda chart on a cluster; follows from Helm deleting resources a release no longer renders. A
  chart-side guard is a follow-up, not part of this decision.
