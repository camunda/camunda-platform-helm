---
id: network-policies
title: Network policies
---

# Network policies

The 8.11 chart (`charts/camunda-platform-8.11`) can render one Kubernetes
`NetworkPolicy` per Camunda component, with ingress rules, egress rules or both. The
feature is opt-in: with the default values the chart renders no `NetworkPolicy`, and
egress rules stay off until `global.networkPolicy.egress.enabled` is set.

Policies are enforced only when the cluster CNI supports them (for example Calico or
Cilium).

## Values

| Key | Default | Description |
|---|---|---|
| `global.networkPolicy.enabled` | `false` | Master switch. |
| `global.networkPolicy.releaseNamespace` | `component` | Rules for traffic inside the release namespace: `component` (per component and port) or `namespace` (every pod, every port). See [What is and isn't isolated](#what-is-and-isnt-isolated). |
| `global.networkPolicy.ingress.enabled` | `true` | Renders the ingress policies when the master switch is on. |
| `global.networkPolicy.ingress.extraRules` | `[]` | `NetworkPolicyIngressRule` entries appended to every rendered policy. Rendered with `tpl`. |
| `global.networkPolicy.ingress.allowedNamespaces` | `[]` | Namespaces allowed to reach the client ports of every component. See [Allowing other namespaces](#allowing-other-namespaces). |
| `<component>.networkPolicy.ingress.allowedNamespaces` | unset | Replaces the global list for that component. Unset inherits the global list; `[]` allows no other namespace. |
| `global.networkPolicy.egress.enabled` | `false` | Adds egress rules to the rendered policies. |
| `global.networkPolicy.egress.allowDNS` | `true` | Allows egress to `kube-dns` in `kube-system` on port 53, UDP and TCP. |
| `global.networkPolicy.egress.extraRules` | `[]` | `NetworkPolicyEgressRule` entries appended to every policy. Rendered with `tpl`. |
| `global.networkPolicy.egress.allowedNamespaces` | `[]` | Namespaces every component may send traffic to. See [Egress to other namespaces](#egress-to-other-namespaces). |
| `<component>.networkPolicy.egress.allowedNamespaces` | unset | Replaces the global egress list for that component. Unset inherits the global list; `[]` allows no other namespace. |
| `<component>.networkPolicy.egress.enabled` | `true` | Per-component egress toggle. |
| `<component>.networkPolicy.egress.extraRules` | `[]` | `NetworkPolicyEgressRule` entries appended to that component only, after the global ones. Rendered with `tpl`. |
| `orchestration.networkPolicy.enabled` | `true` | Per-component toggle. |
| `connectors.networkPolicy.enabled` | `true` | Per-component toggle. |
| `identity.networkPolicy.enabled` | `true` | Per-component toggle. |
| `optimize.networkPolicy.enabled` | `true` | Per-component toggle. |
| `camundaHub.restapi.networkPolicy.enabled` | `true` | Per-component toggle. |
| `camundaHub.websockets.networkPolicy.enabled` | `true` | Per-component toggle. |

`<component>` is `orchestration`, `connectors`, `identity`, `optimize`,
`camundaHub.restapi` or `camundaHub.websockets`.

A policy is rendered for a component only when the component itself is enabled. Each
component keeps one policy; its `policyTypes` lists `Ingress` when the ingress rules are
on and `Egress` when both `global.networkPolicy.egress.enabled` and the component
`networkPolicy.egress.enabled` are on. With ingress off and egress off for a component, no
policy is rendered for it.

## Rendered policies

Each policy selects the component pods by their match labels. The ports of each
component are:

| Component | Template | Client ports | Cluster ports | Management ports |
|---|---|---|---|---|
| Orchestration Cluster | `templates/orchestration/networkpolicy.yaml` | `orchestration.service.httpPort` (8080), `grpcPort` (26500) | `commandPort` (26501), `internalPort` (26502) | `managementPort` (9600) |
| Connectors | `templates/connectors/networkpolicy.yaml` | `connectors.service.serverPort` (8080) | | |
| Identity | `templates/identity/networkpolicy.yaml` | 8084 | | 8082 |
| Optimize | `templates/optimize/networkpolicy.yaml` | 8090 | | 8092 |
| Camunda Hub REST API | `templates/web-modeler/networkpolicy-restapi.yaml` | 8081 | | 8091 |
| Camunda Hub WebSockets | `templates/web-modeler/networkpolicy-websockets.yaml` | 8060 | | |

Which pods of the release namespace reach which ports depends on
`global.networkPolicy.releaseNamespace`:

- `component` (default): pods labelled `app.kubernetes.io/instance: <release>` and
  `app.kubernetes.io/part-of: camunda-platform`, that is the Camunda pods of the release,
  reach the client ports. Only Orchestration pods reach the Orchestration cluster ports.
  No pod reaches a management port until you allow it.
- `namespace`: any pod in the release namespace reaches every port in the table.

Under `component`, allow a management port explicitly, for example Prometheus in the
release namespace scraping Orchestration:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      extraRules:
        - from:
            - podSelector:
                matchLabels:
                  app.kubernetes.io/name: prometheus
          ports:
            - protocol: TCP
              port: 9600
```

A non-Camunda pod of the release namespace that calls a client port, such as a test
client, needs an `allowedNamespaces` entry naming the release namespace, with a
`podSelector`:

```yaml
global:
  networkPolicy:
    ingress:
      allowedNamespaces:
        - name: "{{ .Release.Namespace }}"
          podSelector:
            matchLabels:
              app: my-client
```

Traffic from outside the namespace, such as an ingress controller or Prometheus, is
blocked unless it is allowed through `allowedNamespaces` or `extraRules`:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      extraRules:
        - from:
            - namespaceSelector:
                matchLabels:
                  kubernetes.io/metadata.name: ingress-nginx
          ports:
            - protocol: TCP
              port: 8080
```

> **Warning:** an `extraRules` entry without `ports` allows traffic on every port.
> Each entry is appended to every rendered policy, so it opens all ports of all
> components, including the Orchestration command, internal and management ports.

## What is and isn't isolated

The policies select only the pods of the components listed above, so the isolation
boundary is those pods.

With `global.networkPolicy.releaseNamespace: component` (default):

| Isolated | Not isolated |
|---|---|
| Orchestration command (26501) and internal (26502) ports: only Orchestration pods reach them | Client ports from any Camunda pod of the release: every Camunda component reaches the client ports of every other one, not only of the components it calls |
| Management ports (9600, 8082, 8092, 8091): no pod reaches them unless an `extraRules` or `allowedNamespaces` entry allows it | Pods that carry the `app.kubernetes.io/instance: <release>` and `app.kubernetes.io/part-of: camunda-platform` labels without being Camunda components |
| Non-Camunda pods of the release namespace: they reach no component port unless allowed | Pods the chart does not render, such as companion charts, a database or Keycloak in the release namespace: no policy selects them |
| Ingress from outside the release namespace, beyond `allowedNamespaces` and `extraRules` | Components with `networkPolicy.enabled: false`, or egress for components with `networkPolicy.egress.enabled: false` |
| With egress on, each component reaches only the components and client ports it calls (see [Egress](#egress)), DNS, and the egress `allowedNamespaces` and `extraRules` | Host-network pods and node traffic: most CNIs always allow kubelet probes from the node |
| | Layer-7 traffic: a rule allows a port, not a path, method or hostname |

The management ports `component` mode leaves closed, also to pods of the release
namespace such as a Prometheus or a probe:

| Component | Closed management port |
|---|---|
| Orchestration Cluster | `orchestration.service.managementPort` (9600) |
| Identity | 8082 |
| Optimize | 8092 |
| Camunda Hub REST API | 8091 |

Connectors serve management on `connectors.service.serverPort` (8080), a client port, so
no Connectors port is closed. The Orchestration ports 26501 and 26502 stay closed to every
pod but Orchestration. To open a management port, add an `allowedNamespaces` entry with
`ports`, which also accepts the release namespace, or an `extraRules` entry:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      allowedNamespaces:
        - name: monitoring
          ports:
            - protocol: TCP
              port: 9600
            - protocol: TCP
              port: 8092
      extraRules:
        - from:
            - podSelector:
                matchLabels:
                  app.kubernetes.io/name: prometheus
          ports:
            - protocol: TCP
              port: 9600
```

To keep the earlier behaviour, where every pod of the release namespace reaches every
port, set `global.networkPolicy.releaseNamespace: namespace`.

With `global.networkPolicy.releaseNamespace: namespace`, traffic between pods in the
release namespace is not isolated: every pod in the namespace reaches every component
port, including the Orchestration ports 26501, 26502 and 9600, and with egress on every
component reaches every pod of the namespace on any port. Ingress from outside the
namespace and egress outside it are isolated as above.

The chart does not render a default-deny policy for the namespace. Add one yourself to
isolate pods the chart does not select.

## Allowing other namespaces

`allowedNamespaces` lets pods in other namespaces reach a component without writing
`NetworkPolicyIngressRule` entries by hand. Each entry renders one ingress rule, placed
after the release-namespace rule and before `global.networkPolicy.ingress.extraRules`.
Rules are additive, so the result is the union of the release namespace, the listed
namespaces and the `extraRules`.

An allowed namespace reaches only the component client ports, not the cluster-internal
or management ports:

| Component | Default client ports |
|---|---|
| Orchestration Cluster | `orchestration.service.httpPort` (8080), `orchestration.service.grpcPort` (26500) |
| Connectors | `connectors.service.serverPort` (8080) |
| Identity | 8084 |
| Optimize | 8090 |
| Camunda Hub REST API | 8081 |
| Camunda Hub WebSockets | 8060 |

The broker ports 26501 and 26502 and the management ports (9600, 8082, 8092, 8091) are
never opened by default. Open a management port through an entry `ports` list or an
`extraRules` entry.

### Entry forms

Each entry is a string or an object:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      allowedNamespaces:
        # Namespace name, matched on kubernetes.io/metadata.name. Rendered with tpl.
        - camunda-hub
        - "{{ .Release.Namespace }}-clients"
        # Object with name: the same as a string, plus optional podSelector and ports.
        - name: monitoring
          podSelector:
            matchLabels:
              app.kubernetes.io/name: prometheus
          ports:
            - protocol: TCP
              port: 9600
        # Object with namespaceSelector: any namespace carrying the labels.
        - namespaceSelector:
            matchLabels:
              camunda.io/tenant-of: "{{ .Release.Namespace }}"
```

- An object sets exactly one of `name` or `namespaceSelector`; the chart fails otherwise.
- An empty `namespaceSelector` (`{}`) would match every namespace and fails the render.
- `podSelector` is set in the same peer as the namespace selector, so both must match.
- `ports` replaces the default client ports for that entry and is passed through as
  `NetworkPolicyPort` entries, including `endPort`.
- Strings and object values are rendered with `tpl`.

### Inherit or replace

A component without `networkPolicy.ingress.allowedNamespaces` uses the global list. A
component that sets the key, including to `[]`, replaces the global list for its own
policy; the lists are not merged. `[]` narrows that component to the release namespace
and its `extraRules`:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      allowedNamespaces:
        - camunda-hub
connectors:
  networkPolicy:
    ingress:
      allowedNamespaces: []
```

## Split-namespace layouts

### Hub and Orchestration Cluster in different namespaces

With `global.topology.mode` splitting Camunda Hub and the Orchestration Cluster across
namespaces, the receiving release allows the calling namespace. On the Orchestration
Cluster release:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      allowedNamespaces:
        - camunda-hub
```

The Hub components then reach the Orchestration Cluster on 8080 and 26500 only.

With egress on, the Hub release also needs the egress half of the pair, and the
Orchestration Cluster release needs it for any call back into the Hub namespace. On the
Hub release:

```yaml
global:
  networkPolicy:
    enabled: true
    egress:
      enabled: true
      allowedNamespaces:
        - name: camunda-orchestration
          ports:
            - protocol: TCP
              port: 8080
            - protocol: TCP
              port: 26500
```

Without `ports`, the egress entry allows every port in that namespace; the ingress
policy of the Orchestration Cluster still limits the Hub to 8080 and 26500.

### Monitoring

Prometheus scrapes the management port, which is not a client port. Allow it explicitly
on the component that is scraped:

```yaml
orchestration:
  networkPolicy:
    ingress:
      allowedNamespaces:
        - name: monitoring
          podSelector:
            matchLabels:
              app.kubernetes.io/name: prometheus
          ports:
            - protocol: TCP
              port: 9600
```

Setting the component list replaces the global one, so repeat any global entries that
the Orchestration Cluster still needs.

### Ingress controller

```yaml
global:
  networkPolicy:
    ingress:
      allowedNamespaces: [ingress-nginx]
```

### Tenant namespaces

Label each namespace that belongs to a release and select it by label. Labelling or
unlabelling a namespace takes effect without a `helm upgrade`:

```yaml
global:
  networkPolicy:
    ingress:
      allowedNamespaces:
        - namespaceSelector:
            matchLabels:
              camunda.io/tenant-of: "{{ .Release.Namespace }}"
```

```bash
kubectl label namespace tenant-a camunda.io/tenant-of=camunda
```

### Connectors in another namespace

A Connectors release in `camunda-connectors` calling an Orchestration Cluster in
`camunda` needs both directions. On the Orchestration Cluster release, the ingress half,
plus the egress half when Connectors exposes inbound webhooks the cluster calls:

```yaml
orchestration:
  networkPolicy:
    ingress:
      allowedNamespaces: [camunda-connectors]
    egress:
      allowedNamespaces: [camunda-connectors]
```

On the Connectors release, typically with `orchestration.enabled: false`:

```yaml
global:
  networkPolicy:
    enabled: true
    ingress:
      allowedNamespaces: [camunda]
    egress:
      enabled: true
      allowedNamespaces:
        - name: camunda
          ports:
            - protocol: TCP
              port: 8080
            - protocol: TCP
              port: 26500
```

### Database or Elasticsearch in its own namespace

An in-cluster datastore, such as an ECK Elasticsearch cluster or a CloudNativePG
PostgreSQL cluster, is reached through egress `allowedNamespaces`. Narrow each entry to
the datastore pods and port:

```yaml
global:
  networkPolicy:
    egress:
      allowedNamespaces:
        - name: elastic-system
          podSelector:
            matchLabels:
              elasticsearch.k8s.elastic.co/cluster-name: camunda
          ports:
            - protocol: TCP
              port: 9200
        - name: cnpg-system
          podSelector:
            matchLabels:
              cnpg.io/cluster: camunda-db
          ports:
            - protocol: TCP
              port: 5432
```

The datastore namespace must also allow the Camunda namespace in its own ingress
policies, if it has any. A managed service outside the cluster, such as Amazon RDS or
Elastic Cloud, has no namespace: add it with an `ipBlock` in
`global.networkPolicy.egress.extraRules`.

### Multi-tenant Optimize

With one Optimize release per tenant, each Optimize release reaches the shared
Elasticsearch on 9200 and the Orchestration Cluster on 8080:

```yaml
optimize:
  networkPolicy:
    egress:
      allowedNamespaces:
        - name: elastic-system
          ports:
            - protocol: TCP
              port: 9200
        - name: camunda
          ports:
            - protocol: TCP
              port: 8080
```

The Orchestration Cluster release allows the tenant namespaces with the selector form,
so a new tenant only needs the namespace label:

```yaml
orchestration:
  networkPolicy:
    ingress:
      allowedNamespaces:
        - namespaceSelector:
            matchLabels:
              camunda.io/tenant-of: "{{ .Release.Namespace }}"
          ports:
            - protocol: TCP
              port: 8080
```

Never open the broker ports 26501 and 26502 to a tenant namespace.

### Upgrade order

When a release starts calling another, upgrade the receiving release first, so its
ingress policy allows the caller before the caller starts sending traffic, then turn
egress on last, on the calling release. With Argo CD, put the receiving release in an
earlier sync wave. Sync waves order resources inside one Application only, so when the
two releases are separate Applications there is no ordering between them: expect
brief denials until both have synced.

### Migrating extraRules to allowedNamespaces

An ingress rule that selects a namespace by name:

```yaml
global:
  networkPolicy:
    ingress:
      extraRules:
        - from:
            - namespaceSelector:
                matchLabels:
                  kubernetes.io/metadata.name: camunda-hub
```

becomes:

```yaml
global:
  networkPolicy:
    ingress:
      allowedNamespaces:
        - camunda-hub
```

The `extraRules` form without `ports` opens every port to that namespace; the
`allowedNamespaces` form opens only the client ports. Add a `ports` list to the entry
when the old rule relied on another port. Remove the `extraRules` entry in the same
upgrade; keeping both is harmless but leaves the wider rule in place.

## Egress

With egress on, each policy allows:

1. Inside the release namespace: with `releaseNamespace: component`, the components the
   component calls, on their client ports, and for Orchestration its own pods on the cluster
   ports (table below); with `releaseNamespace: namespace`, any pod (`podSelector: {}`) on
   any port.
2. With `allowDNS`, the `kube-dns` pods (`k8s-app: kube-dns`) in `kube-system` on port 53
   over UDP and TCP. Clusters whose DNS uses other labels or another namespace set
   `allowDNS: false` and add their own rule, see [OpenShift DNS](#openshift-dns).
3. The rules derived from the dependency endpoints set in the chart values, see
   [Derived dependency rules](#derived-dependency-rules).
4. The resolved egress `allowedNamespaces` list, one rule per entry.
5. `global.networkPolicy.egress.extraRules`, then the component `extraRules`.

| Component | Egress inside the release namespace with `releaseNamespace: component` |
|---|---|
| Orchestration Cluster | Orchestration pods on 26501, 26502; Identity on 8084; Camunda Hub REST API on 8081 (Hub ping) |
| Connectors | Orchestration on 8080, 26500; Identity on 8084 |
| Identity | None |
| Optimize | Identity on 8084 |
| Camunda Hub REST API | Orchestration on 8080, 26500; Identity on 8084; WebSockets on 8060 |
| Camunda Hub WebSockets | None |

A rule is rendered only when the called component is enabled in the release. A database,
search engine or OIDC provider in the release namespace is not a component: the chart allows
the ones it reads from its values on their port (see
[Derived dependency rules](#derived-dependency-rules)); allow any other one with an egress
`allowedNamespaces` entry naming the release namespace with a `podSelector` and `ports`, or
an `extraRules` entry.

Everything else is blocked.

### Derived dependency rules

The chart reads the host of each dependency it configures and adds an egress rule for it
to the policy of each component that uses it:

| Dependency | Values read | Components |
|---|---|---|
| Secondary storage | `orchestration.data.secondaryStorage.elasticsearch.url`, `.opensearch.url` or `.rdbms.url`, by `orchestration.data.secondaryStorage.type`; without a URL, `optimize.database.elasticsearch.url.host` or `optimize.database.opensearch.url.host` | Orchestration Cluster |
| Optimize database | `optimize.database.elasticsearch.url.{host,port}` or `optimize.database.opensearch.url.{host,port}`, when enabled | Optimize |
| Identity database | `identity.externalDatabase.{host,port}`, when `identity.externalDatabase.enabled` | Identity |
| Camunda Hub database | `camundaHub.restapi.externalDatabase.url`, or `.host` and `.port` | Camunda Hub REST API |
| OIDC provider or Keycloak | `global.identity.auth.issuerBackendUrl`, or `global.identity.keycloak.url.{host,port}` without it, plus `global.identity.auth.tokenUrl` and `jwksUrl`, when `global.identity.auth.enabled` | every component except Camunda Hub WebSockets |
| Management Identity | `global.identity.service.url` | every component except Identity and Camunda Hub WebSockets |

A URL without a port uses the default port of its scheme (http 80, https 443,
PostgreSQL 5432, MySQL and MariaDB 3306, SQL Server 1433, Oracle 1521). The host decides
the rule:

| Host | Rule |
|---|---|
| A short name (`elasticsearch`) or `<service>.<release namespace>.svc` | With `releaseNamespace: component`, `podSelector: {}` on the dependency port, that is every pod of the release namespace on that port; with `releaseNamespace: namespace`, none: the release namespace rule already allows it |
| `<service>.<namespace>.svc` or `<service>.<namespace>.svc.cluster.local` | `namespaceSelector` on `kubernetes.io/metadata.name: <namespace>`, on the dependency port |
| An IPv4 address | `ipBlock` with `<address>/32`, on the dependency port |
| Any other DNS name | None; the render fails unless an egress rule of the component covers the port |

In component mode, a derived dependency port inside the release namespace is open to every pod of the release namespace.
The chart renders that rule only when it knows the dependency port; without a port it renders none.
A derived namespace rule opens the dependency port to every pod of that namespace.
`NetworkPolicy` rules are additive, so an `allowedNamespaces` entry with a `podSelector`
for the same namespace does not narrow it.

A `NetworkPolicy` matches pods, namespaces and CIDRs, not hostnames, and the addresses
behind a hostname such as a managed database or an OIDC provider can change. The chart
therefore fails closed: when a dependency host is an external DNS name, the render fails
with a message that names the value, unless an egress `allowedNamespaces` entry or an
egress `extraRules` entry of that component (global or component level) allows the
dependency port, or has no `ports` and so allows every port. The chart cannot check that
the rule's peer contains the host; it only checks the port. Fix the render in one of
these ways:

- Supply the addresses of the host with an `ipBlock` in `extraRules`:

  ```yaml
  global:
    networkPolicy:
      egress:
        extraRules:
          - to:
              - ipBlock:
                  cidr: 203.0.113.0/24
            ports:
              - protocol: TCP
                port: 443
  ```

- If the dependency runs in the cluster, allow its namespace with an egress
  `allowedNamespaces` entry, see [Egress to other namespaces](#egress-to-other-namespaces).
- Set `<component>.networkPolicy.egress.enabled: false` and enforce hostname-based egress
  with CNI-specific policy, see
  [Chart NetworkPolicies vs CNI-specific policies](#chart-networkpolicies-vs-cni-specific-policies).
  The component keeps its ingress policy.

The chart does not derive rules for endpoints that come from `env`, `configuration`,
`extraConfiguration` or secrets, nor for the document store, backup store or exporters;
add those through `extraRules` or `allowedNamespaces`. When egress is on, a dependency
is enabled without a host the chart can read (for example `global.identity.auth.enabled`
without an issuer backend URL), and no component sets egress `extraRules` or egress
`allowedNamespaces`, `helm install` prints a warning.

### Hostname-based egress

Allowing a destination by DNS name needs policy that the Kubernetes `NetworkPolicy` API
does not have. Use the CNI's own resources, outside this chart: a Cilium
`CiliumNetworkPolicy` with `toFQDNs`, or a Calico `NetworkPolicy` or
`GlobalNetworkPolicy` with a `destination.domains` rule (Calico DNS policy, Calico
Enterprise or Calico Cloud). Keep both kinds of policy consistent: Kubernetes
`NetworkPolicy` rules are additive with each other, but how they combine with
CNI-specific tiers and ordering depends on the CNI. For a component whose external
dependencies are enforced only by CNI policy, set its `networkPolicy.egress.enabled:
false`, so the chart neither blocks that traffic nor fails the render.

| Component | Egress outside the release namespace |
|---|---|
| Orchestration Cluster | Secondary storage (Elasticsearch, OpenSearch or RDBMS), OIDC provider, document store (S3, GCS, Azure), backup store, exporters |
| Connectors | OIDC provider, and any endpoint an outbound connector calls (REST, SaaS APIs, SMTP, message brokers) |
| Identity | OIDC provider or Keycloak, its PostgreSQL database |
| Optimize | Elasticsearch or OpenSearch, OIDC provider |
| Camunda Hub REST API | Its PostgreSQL database, OIDC provider, SMTP server |
| Camunda Hub WebSockets | None besides the REST API |

Example for an external PostgreSQL in `10.20.0.0/16` and an OIDC provider reached
over HTTPS:

```yaml
global:
  networkPolicy:
    enabled: true
    egress:
      enabled: true
      extraRules:
        - to:
            - ipBlock:
                cidr: 10.20.0.0/16
          ports:
            - protocol: TCP
              port: 5432
        - to:
            - ipBlock:
                cidr: 203.0.113.0/24
          ports:
            - protocol: TCP
              port: 443
```

### Egress to other namespaces

`global.networkPolicy.egress.allowedNamespaces` and the component
`networkPolicy.egress.allowedNamespaces` take the same entry forms as the ingress lists
and follow the same inherit-or-replace rule. Unlike ingress, an egress entry has no
default ports: an entry without `ports` allows every port in the selected namespace.
Add a `ports` list to narrow it:

```yaml
global:
  networkPolicy:
    egress:
      enabled: true
      allowedNamespaces:
        - camunda-hub
        - name: elastic-system
          ports:
            - protocol: TCP
              port: 9200
```

Each entry renders one egress rule after the DNS rule and before the egress
`extraRules`.

### Connectors

Outbound connectors call endpoints that are defined in process models, not in the chart
values, so the chart cannot derive them and a fixed list of destinations rarely holds.
The Connectors policy gets only the derived OIDC and Identity rules; every other
outbound call is blocked once egress is on. Either keep egress off for Connectors:

```yaml
connectors:
  networkPolicy:
    egress:
      enabled: false
```

allow the destinations by name with CNI-specific policy (see
[Hostname-based egress](#hostname-based-egress)), or allow HTTPS to any address and
keep the rest blocked:

```yaml
connectors:
  networkPolicy:
    egress:
      extraRules:
        - to:
            - ipBlock:
                cidr: 0.0.0.0/0
          ports:
            - protocol: TCP
              port: 443
```

### Migrating from ingress-only policies

Egress is off by default, so an upgrade does not change existing ingress-only policies.
To turn egress on, render the chart with egress on first: in-cluster and IP dependencies
are derived, and the render fails for each external hostname. Add those as `extraRules`,
plus the dependencies the chart does not read from the table above, then set `global.networkPolicy.egress.enabled: true`.
The policies keep their names and are updated in place; `helm rollback` to a revision
without egress removes the egress rules again.

## Chart NetworkPolicies vs CNI-specific policies

The chart renders standard Kubernetes `NetworkPolicy` resources. CNIs such as Cilium and
Calico add their own resources (`CiliumNetworkPolicy`, `CiliumClusterwideNetworkPolicy`,
the Calico `NetworkPolicy` and `GlobalNetworkPolicy`).

### When the chart's policies suffice

Use the chart's policies for a portable baseline on any CNI that enforces
`NetworkPolicy`:

- Ingress isolation by component and port, inside and outside the release namespace.
- Egress limited to the release namespace, DNS, in-cluster namespaces, IP ranges and the
  [derived dependency rules](#derived-dependency-rules).
- Policies that ship and upgrade with the Helm release.

### When to use Cilium or Calico resources

Use the CNI's own resources for what the `NetworkPolicy` API cannot express:

- Egress by DNS name (FQDN), such as a managed database or an OIDC provider: Cilium
  `toFQDNs`, Calico DNS policy (`destination.domains`, Calico Enterprise or Calico Cloud).
- Layer-7 rules, such as HTTP paths and methods; a `NetworkPolicy` allows a port only.
- Explicit deny rules; a `NetworkPolicy` only allows.
- Cluster-wide baselines or tiers, such as a default deny for every namespace or rules an
  application team cannot override.

### How the two combine

- Kubernetes `NetworkPolicy` rules are additive: a pod gets the union of what every policy
  selecting it allows. An additional `NetworkPolicy` only widens the chart's policies.
- How CNI-specific policies are evaluated against the chart's allow rules (deny
  precedence, tier order) depends on the CNI. Unverified: this repository has no test that
  combines the chart's policies with Cilium or Calico resources; check the CNI
  documentation.
- For a component whose external dependencies are enforced with CNI policy, set
  `<component>.networkPolicy.egress.enabled: false`. The chart then neither blocks that
  traffic nor fails the render for external DNS names; the component keeps its ingress
  policy.

## OpenShift DNS

`allowDNS` allows only `kube-system` pods labelled `k8s-app: kube-dns` on port 53.
OpenShift runs DNS in `openshift-dns`, and the DNS pods listen on 5353 behind a port-53
Service. Policies match the pod port, so with `egress.enabled: true` and the default
`allowDNS`, lookups to OpenShift DNS are blocked. Turn the chart's DNS rule off and allow
`openshift-dns` on 5353, UDP and TCP:

```yaml
global:
  networkPolicy:
    enabled: true
    egress:
      enabled: true
      allowDNS: false
      allowedNamespaces:
        - name: openshift-dns
          podSelector:
            matchLabels:
              dns.operator.openshift.io/daemonset-dns: default
          ports:
            - protocol: UDP
              port: 5353
            - protocol: TCP
              port: 5353
```

No `extraRules` entry is needed. With `allowDNS: false`, `kube-dns` is blocked.

What was run: scenario S13/openshift of the enforcement runner
(`-install-calico -env openshift`), on kind with Calico v3.30.3, with
`values-openshift-egress-dns.yaml`. The `-env openshift` flag, the S13/openshift and
S7/openshift scenarios and that values file are on draft PR #7947, not on this branch. It used a `<namespace>-dns` namespace holding a CoreDNS
pod labelled `dns.operator.openshift.io/daemonset-dns=default` that listens on 5353 behind a
port-53 Service, standing in for `openshift-dns`; the entry named that namespace, not
`openshift-dns`. S7/openshift showed the default `allowDNS` blocks that shape. No live
OpenShift cluster was run, so the recipe is unverified on OpenShift; the `openshift-dns`
name entry relies on OpenShift 4.x setting `kubernetes.io/metadata.name`, which was not run.

## December proof runbook (GKE/distroci)

The KIND + Calico evidence proves the chart renders the policies and that an enforcing CNI
acts on them. The December proof carries that to GKE/distroci, whose datapath differs
(Dataplane V2, private nodes, node-local DNS) and where the chart runs with the real
Camunda images. It has three parts, run in this order: the canary gate **G0**, the runner
leg **S1–S16 (17 runs)**, then the real-image leg **D1–D4**.

### G0 — deny-all canary gate

No Camunda run is trusted until the cluster proves it enforces a deny-all policy on its
own. G0 is independent of the chart and runs once the Calico addon from
`camunda/team-distribution#960` has merged and been applied (decision log, 18 Nov).

1. In one namespace, start a client pod and a server pod listening on a known port, and
   confirm the client reaches the server.
2. Apply a deny-all ingress `NetworkPolicy` (`podSelector: {}`, `policyTypes: [Ingress]`)
   to the server. Confirm the client is blocked within 30 seconds.
3. Remove the policy and confirm the client reaches the server again.
4. Repeat 1–3 for egress: confirm the server reaches the client, apply a deny-all egress
   policy, confirm the connection is blocked within 30 seconds, remove it and confirm it
   is reachable again.

Copy-paste commands (`G0NS` is any free namespace name):

```bash
G0NS=netpol-g0
CTX=distro-ci
kubectl --context $CTX create namespace $G0NS
kubectl --context $CTX -n $G0NS run server --image=busybox:1.36 --labels=app=server --port=8080 -- sh -c 'while true; do echo ok | nc -l -p 8080; done'
kubectl --context $CTX -n $G0NS run client --image=busybox:1.36 --labels=app=client -- sleep 3600
kubectl --context $CTX -n $G0NS wait --for=condition=Ready pod/server pod/client --timeout=120s
SERVER_IP=$(kubectl --context $CTX -n $G0NS get pod server -o jsonpath='{.status.podIP}')
kubectl --context $CTX -n $G0NS exec client -- nc -w 5 $SERVER_IP 8080
```

Ingress deny-all on the server (expect the last `nc` above to time out within 30 seconds,
then to succeed again after the delete):

```bash
kubectl --context $CTX -n $G0NS apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: g0-deny-ingress
spec:
  podSelector:
    matchLabels:
      app: server
  policyTypes: [Ingress]
EOF
kubectl --context $CTX -n $G0NS exec client -- nc -w 5 $SERVER_IP 8080
kubectl --context $CTX -n $G0NS delete networkpolicy g0-deny-ingress
kubectl --context $CTX -n $G0NS exec client -- nc -w 5 $SERVER_IP 8080
```

Egress deny-all on the client (same expectation):

```bash
kubectl --context $CTX -n $G0NS apply -f - <<'EOF'
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: g0-deny-egress
spec:
  podSelector:
    matchLabels:
      app: client
  policyTypes: [Egress]
EOF
kubectl --context $CTX -n $G0NS exec client -- nc -w 5 $SERVER_IP 8080
kubectl --context $CTX -n $G0NS delete networkpolicy g0-deny-egress
kubectl --context $CTX -n $G0NS exec client -- nc -w 5 $SERVER_IP 8080
kubectl --context $CTX delete namespace $G0NS
```

Caveat: run G0 in a namespace that carries no other `NetworkPolicy`
(`kubectl --context $CTX -n $G0NS get networkpolicy` must list only the G0 policy).
Sandbox namespaces created for agent jobs on distroci can carry a guard egress policy
(seen once as `workspace-guard`); an egress check run there was inconclusive, and it was
not confirmed whether that policy caused it. A G0 result from such a namespace is not
proof either way.

If any part of G0 fails, stop. The cluster does not enforce `NetworkPolicy` on the path
the chart relies on, and neither of the legs below can be trusted.

### Runner leg — S1–S16 (17 runs)

`scripts/networkpolicy-enforcement/` drives the chart through a chain-linked sequence of
installs, upgrades, rollbacks and label changes; each run builds on the revision the
previous one left behind. The recorded evidence is **S1–S16 (17 runs)** — 17 chain-linked
runs. On KIND, create the cluster from `kind-calico.yaml` (which disables the default CNI)
and let the runner apply Calico v3.30.3 with `-install-calico`:

```bash
kind create cluster --config charts/camunda-platform-8.11/test/integration/scenarios/networkpolicy/kind-calico.yaml
make test.networkpolicy-enforcement networkPolicyArgs=-install-calico
```

The make target builds the runner, runs its Go tests, then executes the sequence against
`charts/camunda-platform-8.11`. The runner refuses to start if any of its namespaces
(`<ns>`, `<ns>-outsider`, `<ns>-allowed`) already exist, and it cleans them up when it
finishes. On GKE/distroci the cluster CNI already enforces policies, so omit
`-install-calico` and run the binary directly:

```bash
CHART_DIR=$PWD/charts/camunda-platform-8.11 \
EXTERNAL_TARGET=203.0.113.10:443 \
  scripts/networkpolicy-enforcement/networkpolicy-enforcement netpol
```

The runs are:

| Run | What it proves |
|---|---|
| S1 | install with policies off — nothing renders, the outsider reaches every port |
| S2 | upgrade enables policies — in-namespace traffic works, the outsider is blocked |
| S3 | `ingress.extraRules` open exactly the allowed namespace on 8080 |
| S4 | `connectors.networkPolicy.enabled=false` removes only the connectors policy |
| S5 | `helm rollback` deletes the policies and reopens the ports |
| S6 | fresh install with policies on — pods reach Ready, egress still open |
| S7 | egress on blocks everything but the release namespace and DNS |
| S8 | egress `extraRules` open the allowed namespace on 8080 |
| S9 | rollback removes the egress rules |
| S10 | ingress `allowedNamespaces` open the client ports (8080, 26500) only |
| S11 | a `namespaceSelector` entry follows the namespace label |
| S11 | removing the label blocks the namespace again without an upgrade |
| S12 | an empty component list replaces the global list for that component |
| S13 | egress `allowedNamespaces` opens the allowed namespace only |
| S14 | two releases split across namespaces reach each other only |
| S15 | rollback of both releases keeps ingress enforced and reopens egress |
| S16 | egress derived from the Elasticsearch URL lets the Orchestration Cluster reach that namespace on 9200 only; Connectors, other ports, other namespaces and the external target stay blocked |
| S18 | `releaseNamespace: component` — a non-Camunda pod of the release namespace reaches Orchestration 8080 and 26500 through an `allowedNamespaces` entry (positive control) but not 9600, 26501 or 26502; Connectors reach Orchestration on 8080 and 26500 only; Orchestration egress reaches DNS but not Connectors or the probe |

S1–S16 run with `releaseNamespace: namespace`, set in `values-slim.yaml`, so their
in-namespace probe reaches every port; S18 switches to `component`. S18 is newer than the
recorded S1–S15 evidence. S17 is left to the step of another pull request. The S11 step
runs twice — the label applied, then removed — which is why S1–S16 is 17 runs, not 16.

The external-egress probe in S7, S8 and the rollback runs dials a target outside the
cluster to prove egress is blocked. `EXTERNAL_TARGET` selects it: a host or `host:port`,
with IPv6 hosts bracketed (`[2001:db8::1]:443`). Unset, it keeps the default — the first
node's `InternalIP` on port 6443 — which is what KIND serves. GKE does not serve the API
there, so set `EXTERNAL_TARGET` to a public IP on 443 or the `kubernetes` service
endpoint. A value without a port uses 443.

### Real-image leg — D1–D4

The runner uses busybox stand-ins. The real-image leg installs the full 8.11 chart with
the real Camunda images on distroci and re-checks enforcement against the real pods,
with Identity and Keycloak on so that the proof includes a real browser login.
**This leg is executed by the human operator from a Mac**, not by the agent hosts, which
have no Docker credentials for the private registry. The variables and commands are:

```bash
NS=ws-e45976-real
REL=integration
CHART=./charts/camunda-platform-8.11
SC=$CHART/test/integration/scenarios/networkpolicy
CTX=distro-ci
DOMAIN=ci.distro.ultrawombat.com
unset CAMUNDA_HOSTNAME
```

`DOMAIN` is the distroci entry of `ValidIngressBaseDomains` in
`scripts/deploy-camunda/config/config.go` (`ci.distro.ultrawombat.com`; the other entry,
`distribution.aws.camunda.cloud`, is the EKS zone). The D commands pass
`--ingress-subdomain $NS --ingress-base-domain $DOMAIN`, and deploy-camunda sets
`CAMUNDA_HOSTNAME=$NS.$DOMAIN` itself. Do not export `CAMUNDA_HOSTNAME` in the shell for
deploy-camunda: an exported value is taken as `--ingress-hostname`, and deploy-camunda
rejects it together with `--ingress-base-domain`. Passing neither fails too, because
`base.yaml` requires `CAMUNDA_HOSTNAME`. The companion Keycloak below needs the same
host, set only for its `envsubst` line.

`--release` is required. The scenario names the release `integration`, so the policies
are `integration-zeebe`, `integration-connectors` and `integration-identity`; `REL` is
set to match.

The topology is one broker plus Connectors, Elasticsearch, and Identity with Keycloak
and its database; Optimize and Camunda Hub (Web Modeler) are off. Two values layers
produce it:

- `--identity keycloak` (`values/identity/keycloak.yaml`) turns on Identity, OIDC and the
  `/auth/` ingress route, and sets `publicIssuerUrl` to
  `https://$CAMUNDA_HOSTNAME/auth/realms/camunda-platform`.
- `--features networkpolicy` (`values/features/networkpolicy.yaml`) turns on ingress
  policies and turns off `optimize` and `camundaHub`, which `base.yaml` and the keycloak
  layer turn on. deploy-camunda merges feature layers after the identity layer.

Do not layer `$SC/values-real.yaml` on top: it sets `identity.enabled: false`, which
removes Identity and its policy, and leaves only `integration-zeebe` and `integration-connectors`.

Pre-checks:

```bash
deploy-camunda --help   # confirm the --extra-values syntax (comma-separated or repeatable)
deploy-camunda doctor
```

`--extra-values` takes comma-separated files or is repeated; `doctor` confirms the
config, the kube context, the Docker credentials and the scenario's `$PLACEHOLDER`s
before the first install. The keycloak layer reads `$RDBMS_POSTGRESQL_USERNAME` and
`$RDBMS_POSTGRESQL_PASSWORD`; set them in the `.env` file or the shell. Unverified: where the
operator's values for these two variables come from on distroci.

Credentials pre-check. The identity/keycloak layer and the Keycloak companion read the
secret `integration-test-credentials` in `$NS`. Create the namespace first, then check
that the secret exists and list its key names only; never print the values. On a fresh
namespace `NotFound` is expected until the secret exists. Unverified: who or what
creates `integration-test-credentials` for a single deploy (in CI it comes from the
secret sync, which a single deploy does not run).

```bash
kubectl --context $CTX create namespace $NS
kubectl --context $CTX -n $NS get secret integration-test-credentials \
  -o go-template='{{range $k, $v := .data}}{{$k}}{{"\n"}}{{end}}'
```

The rendered chart and the companions read these keys:

| Key | Read by |
|---|---|
| `identity-keycloak-admin-password` | the chart's Identity, and the Keycloak companion (`auth.passwordSecretKey`) |
| `identity-admin-client-token` | Identity (`global.identity.auth.admin`) |
| `identity-admin-client-password` | `base.yaml` admin client |
| `identity-user-password` | `base.yaml` demo user |
| `identity-connectors-client-token` | Connectors and Identity |
| `identity-orchestration-client-token` | Orchestration and Identity |

The console and Optimize client tokens are not read, because those components are off.
If the secret or a key is missing, stop and create the secret before D1.

Keycloak dependencies. The registry declares the Keycloak dependencies in
`charts/camunda-platform-8.11/test/ci/registry/dependencies/`; `alwaysgreen.yaml` is the
keycloak scenario that pins the issuer and uses all three:

| Dependency | Chart | Release | Values file |
|---|---|---|---|
| `keycloak-fixed-issuer` | `charts/internal-keycloak-26` | `keycloak` | `test/integration/companion-values/keycloak-fixed-issuer.yaml` (reads `CAMUNDA_HOSTNAME`; Keycloak's own PostgreSQL is a sub-component of this release) |
| `postgresql` | `charts/internal-postgresql` | `postgresql` | `test/integration/companion-values/postgresql.yaml` (reads `RDBMS_POSTGRESQL_USERNAME`, `RDBMS_POSTGRESQL_PASSWORD`; holds the Identity database) |
| `elasticsearch` | `elastic/elasticsearch` 8.5.1 from `https://helm.elastic.co` | `elasticsearch` | `test/integration/companion-values/elasticsearch-9.yaml` |

`keycloak-fixed-issuer` is required rather than `keycloak`: it pins `KC_HOSTNAME` to
`https://$CAMUNDA_HOSTNAME/auth`, so the issuer is the same for the browser and for the
pods. The single-deploy command has no flag for companion charts: deploy-camunda installs
them only for a registry scenario selected by name (`matrix run`, or `--scenario <name>`
for a scenario in the registry). `chart-full-setup` is not a registry scenario, and
`--scenario alwaysgreen` would also layer the `alwaysgreen` node pool. Install the three
companions into `$NS` once before D1, from the repository root:

The `envsubst` lines below have not been run; treat them as unverified.

```bash
helm repo add elastic https://helm.elastic.co
for v in keycloak-fixed-issuer postgresql; do
  CAMUNDA_HOSTNAME=$NS.$DOMAIN envsubst < test/integration/companion-values/$v.yaml > /tmp/$v.yaml
done
helm --kube-context $CTX -n $NS install keycloak charts/internal-keycloak-26 -f /tmp/keycloak-fixed-issuer.yaml
helm --kube-context $CTX -n $NS install postgresql charts/internal-postgresql -f /tmp/postgresql.yaml
helm --kube-context $CTX -n $NS install elasticsearch elastic/elasticsearch --version 8.5.1 \
  -f test/integration/companion-values/elasticsearch-9.yaml
```

D1 — baseline with policies off (no `--features networkpolicy`):

```bash
deploy-camunda --chart-path $CHART --namespace $NS --release $REL --kube-context $CTX --scenario chart-full-setup --identity keycloak --persistence elasticsearch --ingress-subdomain $NS --ingress-base-domain $DOMAIN
```

D1 renders Optimize and Camunda Hub, because only the networkpolicy feature layer turns
them off.

D2 — ingress policies:

```bash
deploy-camunda --chart-path $CHART --namespace $NS --release $REL --kube-context $CTX --scenario chart-full-setup --identity keycloak --persistence elasticsearch --ingress-subdomain $NS --ingress-base-domain $DOMAIN --features networkpolicy --extra-values $SC/values-extrarules.yaml
```

D3 — egress policies:

```bash
deploy-camunda --chart-path $CHART --namespace $NS --release $REL --kube-context $CTX --scenario chart-full-setup --identity keycloak --persistence elasticsearch --ingress-subdomain $NS --ingress-base-domain $DOMAIN --features networkpolicy --extra-values $SC/values-egress.yaml,$SC/values-egress-extrarules.yaml
```

D4 — allowed namespaces:

```bash
deploy-camunda --chart-path $CHART --namespace $NS --release $REL --kube-context $CTX --scenario chart-full-setup --identity keycloak --persistence elasticsearch --ingress-subdomain $NS --ingress-base-domain $DOMAIN --features networkpolicy --extra-values $SC/values-allowed-namespaces.yaml
```

Each D command rendered with exit 0 under `--render-templates` (no cluster). Unverified:
whether the `allowedNamespaces` values in the D2–D4 files match the namespaces on
distroci.

With `--features networkpolicy` the expected policy list is one per enabled component:
`integration-zeebe` (orchestration), `integration-connectors` and `integration-identity`. Keycloak,
PostgreSQL and Elasticsearch are separate releases and get no policy.

The policies block the ingress controller's namespace unless it is allowed (see
[Ingress controller](#ingress-controller)), so the browser login through
`https://$CAMUNDA_HOSTNAME` can fail on D2–D4 while `/auth/` (Keycloak, no policy) still
answers. Unverified: the ingress controller's namespace on distroci. If it fails, add that namespace to `ingress.allowedNamespaces` in a
local values file; in D4 that list must also keep `$NS-allowed`, because Helm replaces
lists.

After each D step:

- All pods in `$NS` are Ready, with no restarts caused by a policy.
- `kubectl --context $CTX get networkpolicy -n $NS` matches the expected list below.
- Probe pods in `$NS-outsider` and `$NS-allowed` reach or are blocked exactly as in the
  table. Create both namespaces once before D1 and apply `$SC/probe.yaml` into each:

  ```bash
  for n in $NS-outsider $NS-allowed; do
    kubectl --context $CTX create namespace $n
    kubectl --context $CTX apply -n $n -f $SC/probe.yaml
  done
  ```

- The browser login at `https://$CAMUNDA_HOSTNAME/orchestration` redirects to Keycloak
  and back, and the ID token's `iss` claim is
  `https://$CAMUNDA_HOSTNAME/auth/realms/camunda-platform`.
- The e2e smoke suite passes after D2–D4 (the D1 baseline needs no policy check).

| Step | Policies in `$NS` | Ingress from `$NS-outsider` | Ingress from `$NS-allowed` | Egress from the release pods |
|---|---|---|---|---|
| D1 | none | reaches every port | reaches every port | open |
| D2 | `integration-zeebe`, `integration-connectors`, `integration-identity`, `Ingress` | blocked on every port | 8080 on every component; zeebe and connectors listen there, identity (8084) does not | open |
| D3 | same three, `Ingress` + `Egress` | blocked | blocked — no ingress rule for `$NS-allowed` in this step | `$NS-allowed` 8080 only; `$NS-outsider` and external blocked; DNS intact |
| D4 | same three, `Ingress` | blocked | zeebe 8080 and 26500, connectors 8080, identity 8084; 9600/26501/26502 blocked | open |

Not verified until a deploy: the browser login, DNS for `$CAMUNDA_HOSTNAME`, the TLS
certificate, the Contour namespace to allow, and the `iss` claim. The policy list and the
issuer values are from `helm template` only.

### Catalog entry

The deploy-camunda registry entry for this proof
(`charts/camunda-platform-8.11/test/ci/registry/scenarios/networkpolicy.yaml`, tier 2,
gke/distroci) stays disabled and lands **after the #7924–#7928 chain merges to main**.
Until then the proof is driven by the runner and the D1–D4 commands above, not by the
matrix.

## Helpers and tests

The shared helpers `camundaPlatform.networkPolicyEnabled`,
`camundaPlatform.networkPolicyIngressEnabled`,
`camundaPlatform.networkPolicyEgressEnabled`,
`camundaPlatform.networkPolicyAllowedNamespacesList`,
`camundaPlatform.networkPolicyAllowedNamespaceRules` and `camundaPlatform.networkPolicy` live in
`templates/common/_helpers.tpl`. Unit and golden tests are in `test/unit/common/networkpolicy_test.go`.
