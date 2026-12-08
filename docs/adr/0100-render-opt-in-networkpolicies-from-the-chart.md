# Render opt-in NetworkPolicies from the chart

- Status: proposed
- Date: 2026-12-08
- Decision-makers: Distribution team

## Context and Problem Statement

The 8.11 chart work for [camunda/product-hub#3519](https://github.com/camunda/product-hub/issues/3519)
adds NetworkPolicy objects rendered by the chart. The automated review on
[#7924](https://github.com/camunda/camunda-platform-helm/pull/7924) raised a P1 against it
([review thread](https://github.com/camunda/camunda-platform-helm/pull/7924#discussion_r4606522942)):

> **🔴 P1 · Chart renders hard-coded NetworkPolicies, which the chart-design principle against
> embedded security policies forbids**
>
> This PR embeds hard-coded security policies in the chart. The repo's own design principles
> forbid exactly that. […]
>
> No ADR in docs/adr/ covers chart-rendered NetworkPolicies, and the PR records no
> design-principle exception.
>
> **Fix:** have an HC owner record an explicit chart-design-principle exception before merge, or
> move the security-posture decision out of the chart.

The chart design principles say the chart should not embed opinionated security choices. This
ADR records whether NetworkPolicies are an exception and under which constraints.

### Applicability by version

The 8.11 chart (`charts/camunda-platform-8.11`). Other versions need their own decision under
`docs/policies/backporting.md`.

## Decision Drivers

- **Design principle.** The chart must not impose a security posture on users who did not ask
  for one.
- **Knowledge of traffic.** Only the chart knows each component's ports and which component
  calls which, so users who write their own policies must copy that knowledge and keep it in
  sync with each chart release.
- **Portability.** The chart must render on any conformant Kubernetes cluster.

## Considered Options

- **User-owned policies.** The chart renders none and documents the ports. Rejected because
  every user must reproduce and maintain the per-component port and call map.
- **CNI-specific resources** (for example Cilium or Calico policy CRDs). Rejected because they
  need CRDs and a specific CNI. Hostname-based egress stays a documented user extension.
- **Chart-rendered, opt-in NetworkPolicies (chosen).** Standard `networking.k8s.io/v1`
  NetworkPolicy objects, rendered only when the user enables them.

## Decision Outcome

The chart renders standard Kubernetes NetworkPolicies as an explicit, opt-in exception to the
"no embedded security policy" principle.

1. The chart MUST NOT render any NetworkPolicy unless `global.networkPolicy.enabled` is `true`.
   Its default MUST stay `false`.
2. The chart MUST render only `networking.k8s.io/v1` NetworkPolicy, never CNI-specific resources.
3. Users MUST be able to widen the rendered rules (`extraRules`, `allowedNamespaces`) and to
   disable the policy of each component.

### Positive Consequences

- Users who opt in get least-privilege rules that follow the chart's ports.
- Users who do not opt in get no change in rendered output.

### Negative Consequences

- **Strict default inside the release namespace.** Once enabled, the default
  `global.networkPolicy.releaseNamespace: component` allows only the per-component client ports
  and the calls each component makes. Management ports are closed, so in-namespace scrapers and
  custom pods need explicit rules. Decided by Eamonn Moloney on 8 Dec 2026 and recorded on
  [product-hub#3519](https://github.com/camunda/product-hub/issues/3519#issuecomment-7515600790).
- **Upgrade hazard.** A release that enables policies, or upgrades to a chart version that has
  them enabled, loses in-namespace access to management ports such as Orchestration 9600.
  Monitoring that relies on them must be opened with `extraRules` or `allowedNamespaces` before
  the upgrade.
- **Fail-open hazard.** If an upgrade passes values that omit `global.networkPolicy.enabled`
  (for example a new values file without `--reuse-values`), the chart renders no
  NetworkPolicy and Helm deletes the existing ones. The chart gives no warning, so isolation
  is removed silently. A chart-side guard is a follow-up, not part of this decision.
