# Render opt-in NetworkPolicies from the chart

- Status: proposed
- Date: 2026-12-14
- Decision-makers: Distribution team

## Context and Problem Statement

The chart on `main` renders no NetworkPolicy in any version. Users who want network isolation
for Camunda components write their own policies, and so must know each component's ports and
which component calls which.

The proposed feature, tracked in
[camunda/product-hub#3519](https://github.com/camunda/product-hub/issues/3519), adds
NetworkPolicies rendered by the 8.11 chart (`charts/camunda-platform-8.11`). It is not merged.

The chart design principles in `docs/index.md` say the chart "should not embed opinionated
choices for monitoring, security, or identity management solutions". A chart-rendered
NetworkPolicy is such a choice, so the feature needs a recorded exception. An automated review
of the feature asked for this ADR.

## Decision Drivers

- **Design principle.** The chart must not impose a security posture on users who did not ask
  for one.
- **Knowledge of traffic.** Only the chart knows each component's ports and callers. Users who
  write their own policies must copy that knowledge and keep it in sync with every release.
- **Portability.** The chart must render on any conformant Kubernetes cluster.

## Considered Options

- **User-owned policies (current state on `main`).** The chart renders none and documents the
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

Applies to the 8.11 chart line. Other versions need their own decision under
`docs/policies/backporting.md`.

### Positive Consequences

- Users who opt in get least-privilege rules that follow the chart's ports.
- Users who do not opt in get no change in rendered output.

### Negative Consequences

- **Strict default.** Once enabled, only per-component client ports and the calls each
  component makes are allowed in the release namespace. Management ports (for example
  Orchestration 9600) are closed, so in-namespace scrapers and custom pods need explicit rules.
  Decided by Eamonn Moloney on 8 Dec 2026 (comment on product-hub#3519).
- **Upgrade hazard.** Enabling policies on an existing release, or upgrading with them
  enabled, removes in-namespace access to management ports. Monitoring that relies on them
  must be opened before the upgrade. Not yet tested with the Camunda chart on a cluster; follows from the proposed default.
- **Fail-open hazard.** If an upgrade passes values that omit the enable flag (for example a
  new values file without `--reuse-values`), the chart renders no NetworkPolicy and Helm
  deletes the existing ones, with no chart warning. Isolation is then removed silently.
  Not yet tested with the Camunda chart on a cluster; follows from Helm deleting resources a release no longer renders. A
  chart-side guard is a follow-up, not part of this decision.
