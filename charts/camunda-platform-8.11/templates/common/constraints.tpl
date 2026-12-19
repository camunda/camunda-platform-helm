{{/*
A template to handle constraints.
*/}}

{{- define "camundaPlatform.validateBrokerLabels" -}}
{{- if hasKey .labels "camunda.io/broker-generation" -}}
{{- fail "[camunda][error] camunda.io/broker-generation is managed by the chart and cannot be configured in user labels." -}}
{{- end -}}
{{- if and .zonedPodLabels (hasKey .labels "camunda.io/zone") -}}
{{- fail "[camunda][error] camunda.io/zone is managed by the chart with the zone-aware scheme and cannot be configured in orchestration.podLabels." -}}
{{- end -}}
{{- end -}}

{{- if not (semverCompare ">=4.0.0-0" .Capabilities.HelmVersion.Version) -}}
{{- fail (printf "[camunda][error] Camunda chart 16.x (8.11) requires Helm CLI v4 or later. Detected Helm CLI version: %s. Please upgrade to Helm v4: https://helm.sh/docs/overview" .Capabilities.HelmVersion.Version) -}}
{{- end -}}

{{- $values := .Values | toYaml | fromYaml }}

{{ include "camundaPlatform.keyRenamed" (dict
  "condition" (ne nil (dig "camundaHub" "webModeler" nil $values))
  "oldName" "camundaHub.webModeler.*"
  "newName" "camundaHub.*"
) }}

{{ include "camundaPlatform.keyRenamed" (dict
  "condition" (ne nil (dig "camundaHub" "console" nil $values))
  "oldName" "camundaHub.console.*"
  "newName" "console.*"
) }}

{{ include "camundaPlatform.keyRenamed" (dict
  "condition" (ne nil (dig "identity" "auth" "camundaHub" "webModeler" nil .Values.global))
  "oldName" "global.identity.auth.camundaHub.webModeler.*"
  "newName" "global.identity.auth.camundaHub.*"
) }}

{{/*
Must be a real boolean, not a truthy value: the Multi-Tenancy guard below
tests it via $identityAuthEnabled with `has false`, which never matches a
non-empty string such as global.identity.service.url.
*/}}
{{- $identityEnabled := false }}
{{- if or (eq (include "camundaPlatform.identityEnabled" .) "true") (not (empty .Values.global.identity.service.url)) }}
  {{- $identityEnabled = true }}
{{- end }}

{{- $topologyMode := include "camundaPlatform.topologyMode" . }}
{{- $topology := .Values.global.topology | default dict }}
{{- include "camunda.constraints.networkPolicyAllowedNamespaces" . }}

{{- if not (has $topologyMode (list "combined" "hub" "orchestration" "optimize")) }}
  {{- fail (printf "[camunda][error] global.topology.mode must be one of combined, hub, orchestration, or optimize; got %q." $topologyMode) }}
{{- end }}
{{- if and (eq $topologyMode "hub") (ne (include "camundaPlatform.identityEnabled" .) "true") }}
  {{- fail "[camunda][error] global.topology.mode=hub requires identity.enabled=true." }}
{{- end }}
{{- if and (eq $topologyMode "orchestration") (not .Values.global.identity.auth.enabled) }}
  {{- fail "[camunda][error] global.topology.mode=orchestration requires global.identity.auth.enabled=true." }}
{{- end }}
{{- if and (eq $topologyMode "orchestration") .Values.identity.enabled }}
  {{- fail "[camunda][error] global.topology.mode=orchestration requires identity.enabled=false." }}
{{- end }}
{{- if and (eq $topologyMode "orchestration") (ne (include "camundaPlatform.orchestrationEnabled" .) "true") }}
  {{- fail "[camunda][error] global.topology.mode=orchestration requires orchestration.enabled=true." }}
{{- end }}
{{- $optimizeMultitenancyEnabled := or .Values.global.multitenancy.enabled .Values.identity.multitenancy.enabled .Values.optimize.multitenancy.enabled }}
{{- if and
      (eq $topologyMode "orchestration")
      (eq (include "camundaPlatform.optimizeEnabled" .) "true")
      $optimizeMultitenancyEnabled
      (empty (dig "identity" "service" "url" "" .Values.optimize))
      (empty .Values.global.identity.service.url)
      (ne (include "optimize.identityUrlMayComeFromEnv" .) "true") }}
  {{- fail "[camunda][error] multi-tenant Optimize in global.topology.mode=orchestration requires optimize.identity.service.url or global.identity.service.url to resolve authorized tenants." }}
{{- end }}
{{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true") (eq (include "orchestration.physicalTenantsDeclared" .) "true") }}
  {{- if ne (include "orchestration.authMethod" .) "oidc" }}
    {{- fail "[camunda][error] camunda.physical-tenants in orchestration.extraConfiguration requires OIDC authentication; each tenant is assigned an OIDC provider." }}
  {{- end }}
  {{- if not (include "orchestration.authIssuerUrl" .) }}
    {{- fail "[camunda][error] camunda.physical-tenants in orchestration.extraConfiguration requires global.identity.auth.issuer (or orchestration.security.authentication.oidc.issuer) to be set to the exact \"iss\" claim your identity provider mints. The Orchestration Cluster rejects a provider without issuerUri once tenants are configured, and it then validates \"iss\" on every token. This value cannot be derived: global.identity.auth.publicIssuerUrl and issuerBackendUrl are network routes, and a Keycloak started without a pinned hostname mints a different \"iss\" per route, so in-cluster callers and browsers would present different issuers. Pin your identity provider to one issuer (for Keycloak, KC_HOSTNAME) and set that value here." }}
  {{- end }}
{{- end }}
{{- if eq $topologyMode "optimize" }}
  {{- if not .Values.optimize.enabled }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires optimize.enabled=true." }}
  {{- end }}
  {{- if .Values.global.noSecondaryStorage }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires global.noSecondaryStorage=false; Optimize reads exported records from secondary storage." }}
  {{- end }}
  {{- $esEnabled := .Values.optimize.database.elasticsearch.enabled }}
  {{- $osEnabled := .Values.optimize.database.opensearch.enabled }}
  {{- if not (or $esEnabled $osEnabled) }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires optimize.database.elasticsearch.enabled or optimize.database.opensearch.enabled, with url.host addressing the secondary storage the Orchestration Cluster exports to. This chart bundles no Elasticsearch, and with neither backend enabled Optimize renders an empty connection node list and reaches no storage at all." }}
  {{- end }}
  {{- if ne (include "optimize.authEnabled" .) "true" }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires authentication; set optimize.security.authentication.method=oidc or global.identity.auth.enabled=true." }}
  {{- end }}
  {{- if and (empty (dig "identity" "service" "url" "" .Values.optimize)) (empty .Values.global.identity.service.url) }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires optimize.identity.service.url or global.identity.service.url to reach Management Identity; this release runs no Identity of its own, so the in-release default cannot apply." }}
  {{- end }}
  {{- $rendersIngress := and .Values.global.ingress.enabled (not .Values.global.ingress.external) }}
  {{- $rendersGateway := and .Values.global.gateway.enabled (not .Values.global.gateway.external) }}
  {{- if and (empty .Values.optimize.contextPath) (or $rendersIngress $rendersGateway) }}
    {{- fail "[camunda][error] global.topology.mode=optimize requires optimize.contextPath when this chart renders the release's own routing: the shared Ingress emits an Optimize rule only when the context path is set, so an empty one leaves Optimize unreachable, and the HTTPRoute would match an empty path prefix. Set it to the sub-path this release is served on, or route to the Optimize Service yourself with global.ingress.enabled=false." }}
  {{- end }}
{{- end }}
{{/*
Applies beyond global.topology.mode=optimize, but only to a release that configures Optimize's own
identity or authentication: such a config reaches the same empty issuer, and the same empty
api.jwtSetUri, with no mode to signal it. A release that merely sets global.identity.auth.enabled is
left alone - these checks are new, and turning an existing combined-mode render into a failed
upgrade is a chart-wide change, tracked separately in issue #6929.

An empty "iss" is only survivable while an issuer backend URL resolves, which is the External
Keycloak shape: global.identity.keycloak.url.host derives every endpoint and the provider names the
claim. This chart bundles no Keycloak, so global.identity.auth.enabled on its own resolves nothing
and is not an exemption - it renders an empty issuer, an empty issuerBackendUrl and a relative
jwtSetUri, which is the state this check exists to prevent.

A release that supplies the issuer as container env is exempt: the Deployment lists optimize.env and
optimize.envFrom after the ConfigMap this check guards, so the empty issuer never reaches the
container. optimize.env is matched by name and value. An optimize.envFrom source only counts once
the release names the variable in optimize.security.authentication.oidc.envFromProvides - its keys
are unreadable at render time, so presence of a source proves nothing, and an unrelated ConfigMap
must not buy an exemption from a check this load-bearing.

optimize.extraConfiguration is not an issuer exemption: the identity env ConfigMap sets
CAMUNDA_IDENTITY_ISSUER as container env, empty value included, and container env outranks every
config file the release imports. api.jwtSetUri has no such env var, so file order decides it and
both readable config sources are exemptions there: optimize.configuration, which replaces
environment-config.yaml wholesale, and optimize.extraConfiguration, which Optimize imports after it.
Either must bind the key to a non-empty value - the key alone leaves the same missing endpoint.
*/}}
{{- if and (eq (include "camundaPlatform.optimizeEnabled" .) "true") (eq (include "optimize.authEnabled" .) "true") }}
  {{- if not (has (include "optimize.effectiveAuthType" .) (list "KEYCLOAK" "MICROSOFT" "GENERIC")) }}
    {{- fail (printf "[camunda][error] Optimize OIDC issuer type must be one of KEYCLOAK, MICROSOFT, or GENERIC; got %q from optimize.security.authentication.oidc.type (or global.identity.auth.type)." (include "optimize.effectiveAuthType" .)) }}
  {{- end }}
  {{/*
  A component-scoped method=oidc switches Optimize's authentication on without
  switching Identity's provisioning on with it: templates/identity/deployment.yaml
  and templates/identity/configmap.yaml keep every client, secret and permission
  they register behind global.identity.auth.enabled. A release that runs Identity
  itself therefore starts an Identity that provisions nothing while Optimize
  presents a client to it, and only the first login fails.

  Scoped to a release that runs its own Identity: an Optimize release pointed at a
  Management Identity elsewhere is the supported shape, and that Identity's own
  release is where global.identity.auth.enabled has to be true.
  */}}
  {{- if and (eq (include "camundaPlatform.identityEnabled" .) "true") (not .Values.global.identity.auth.enabled) }}
    {{- fail "[camunda][error] Optimize authenticates with OIDC (optimize.security.authentication.method=oidc) while global.identity.auth.enabled=false, and this release runs Management Identity itself (identity.enabled=true). Identity registers clients only when global.identity.auth.enabled=true, so the Optimize client this release presents is never provisioned and Optimize starts ready but cannot complete a login. Set global.identity.auth.enabled=true so this Identity provisions it, or deploy Optimize as its own release (global.topology.mode=optimize) against a Management Identity that already provisions its client." }}
  {{- end }}
  {{- $declarableEnvNames := splitList " " (include "optimize.declarableEnvNames" .) }}
  {{- range $declared := ((dig "security" "authentication" "oidc" "envFromProvides" list .Values.optimize) | default list) }}
    {{- if not (has $declared $declarableEnvNames) }}
      {{- fail (printf "[camunda][error] optimize.security.authentication.oidc.envFromProvides names %q, which exempts nothing: only %s are variables this chart would otherwise have to resolve. Remove it, or correct it to the variable your optimize.envFrom source actually carries." $declared (join ", " $declarableEnvNames)) }}
    {{- end }}
  {{- end }}
  {{/*
  The declaration describes optimize.envFrom, so it means nothing without one: with no source the
  named variable has nowhere to arrive from, and taking the declaration at face value would exempt
  the guards while the container still reads the empty value this chart rendered. Rejected here
  rather than silently ignored, so its author is not left believing a guard was answered.
  */}}
  {{- if and (not (empty (dig "security" "authentication" "oidc" "envFromProvides" list .Values.optimize))) (empty .Values.optimize.envFrom) }}
    {{- fail (printf "[camunda][error] optimize.security.authentication.oidc.envFromProvides names %s, but optimize.envFrom is empty, so no source can carry it and Optimize would read the empty value this chart renders. Add the ConfigMap or Secret reference to optimize.envFrom, or drop the declaration and set the value through this chart's own keys." (join ", " (dig "security" "authentication" "oidc" "envFromProvides" list .Values.optimize))) }}
  {{- end }}
  {{/* Scoped to releases that configure Optimize's own identity, per the block comment above. */}}
  {{- if or (eq $topologyMode "optimize") (eq (include "optimize.hasComponentScopedAuth" .) "true") }}
    {{- if and (empty (include "optimize.effectiveAuthIssuer" .)) (empty (include "optimize.effectiveAuthIssuerBackendUrl" .)) (ne (include "optimize.identityIssuerMayComeFromEnv" .) "true") }}
      {{- fail "[camunda][error] Optimize with OIDC authentication requires optimize.security.authentication.oidc.issuer (or global.identity.auth.issuer, or global.identity.auth.publicIssuerUrl), set to the exact \"iss\" claim your identity provider mints; Optimize validates it on every token and renders an empty issuer otherwise. An External Keycloak may leave the issuer empty, but then global.identity.keycloak.url.host (or an explicit issuerBackendUrl) must resolve the provider instead." }}
    {{- end }}
    {{- if and (empty (include "optimize.effectiveAuthJwksUrl" .)) (ne (include "optimize.jwksSuppliedByRelease" .) "true") }}
      {{- fail (printf "[camunda][error] Optimize with OIDC authentication and optimize.security.authentication.oidc.type=%s requires optimize.security.authentication.oidc.jwksUrl (or global.identity.auth.jwksUrl), naming the endpoint Optimize fetches token signing keys from. Only KEYCLOAK has an endpoint layout to derive it from, and only while an issuerBackendUrl resolves to append it to, so this release renders an empty api.jwtSetUri and can validate no token. A release that supplies it itself is exempt: set a non-empty api.jwtSetUri in optimize.configuration, which replaces the file this chart renders, or in an optimize.extraConfiguration file, which Optimize imports after it, or name %s in optimize.env or in optimize.security.authentication.oidc.envFromProvides." (include "optimize.effectiveAuthType" .) (include "optimize.jwksEnvNames" .)) }}
    {{- end }}
    {{- if and
          $optimizeMultitenancyEnabled
          (ne (include "camundaPlatform.identityEnabled" .) "true")
          (empty (dig "identity" "service" "url" "" .Values.optimize))
          (empty .Values.global.identity.service.url)
          (ne (include "optimize.identityUrlMayComeFromEnv" .) "true") }}
      {{- fail (printf "[camunda][error] multi-tenant Optimize requires a Management Identity URL to resolve authorized tenants, but neither optimize.identity.service.url nor global.identity.service.url names one. Set one of those values, or name %s in optimize.env or optimize.security.authentication.oidc.envFromProvides." (include "optimize.identityUrlEnvNames" .)) }}
    {{- end }}
  {{- end }}
  {{/*
  A Secret reference without a key matches neither branch of
  camundaPlatform.normalizeSecretConfiguration, and the Optimize Deployment passes no
  defaultSecretName, so the whole env var would be dropped rather than mis-set.

  Dropped, not mis-set, is also why the release may answer this itself: with nothing of the chart's
  emitted for that variable, an optimize.env entry - a valueFrom secretKeyRef naming the key
  directly, say - or a declared envFrom variable is the only VALUES_OPTIMIZE_CLIENT_SECRET the
  container sees, and such a release is authenticating today. Failing it unconditionally would turn
  a working deployment into a failed upgrade over a key it does not need.
  */}}
  {{- $optimizeAuthSecret := include "optimize.effectiveAuthSecret" . | fromYaml }}
  {{- if and $optimizeAuthSecret.existingSecret (empty $optimizeAuthSecret.existingSecretKey) (ne (include "optimize.clientSecretMayComeFromEnv" .) "true") }}
    {{- fail (printf "[camunda][error] Optimize with OIDC authentication requires an existingSecretKey alongside its existingSecret; set optimize.security.authentication.oidc.secret.existingSecretKey (or global.identity.auth.optimize.secret.existingSecretKey), naming the key inside the Secret that holds the client secret. Without it %s is dropped from the Deployment entirely and Optimize starts with no client secret. A release that supplies it itself is exempt: name %s in optimize.env, or in optimize.security.authentication.oidc.envFromProvides." (include "optimize.clientSecretEnvNames" .) (include "optimize.clientSecretEnvNames" .)) }}
  {{- end }}
{{- end }}
{{- if eq $topologyMode "hub" }}
  {{- if ne (include "webModeler.authMethod" .) "oidc" }}
    {{- fail "[camunda][error] global.topology.mode=hub requires OIDC authentication for Camunda Hub topology connections." }}
  {{- end }}
  {{- $seenSlugs := dict "management-cluster" "management-cluster" }}
  {{- $seenIds := dict
      (include "identity.authClientId" .) true
      (include "identity.authAudience" .) true
      (include "webModeler.authClientId" .) true
      (include "webModeler.authClientApiAudience" .) true
      (include "webModeler.authPublicApiAudience" .) true
  }}
  {{- if .Values.global.identity.auth.admin.enabled }}
    {{- if hasKey $seenIds .Values.global.identity.auth.admin.clientId }}
      {{- fail (printf "[camunda][error] duplicate topology, built-in, or custom client or audience id %q." .Values.global.identity.auth.admin.clientId) }}
    {{- end }}
    {{- $_ := set $seenIds .Values.global.identity.auth.admin.clientId true }}
  {{- end }}
  {{- range $client := .Values.identity.clients }}
    {{- if hasKey $seenIds $client.id }}
      {{- fail (printf "[camunda][error] duplicate topology, built-in, or custom client or audience id %q." $client.id) }}
    {{- end }}
    {{- $_ := set $seenIds $client.id true }}
  {{- end }}
  {{- $seenRoles := dict "ManagementIdentity" true "Orchestration" true "Optimize" true "Web Modeler" true "Web Modeler Admin" true "Hub" true "Hub Admin" true "Analyst" true "Console" true "DevOps" true }}
  {{- $seenTopologySecretEnvNames := dict }}
  {{- $isKeycloak := eq (include "camundaPlatform.authIssuerType" .) "KEYCLOAK" }}
  {{- $legacyIds := list }}
  {{- if .Values.global.identity.auth.connectors.alwaysRegister }}
    {{- $legacyIds = append $legacyIds (include "connectors.authClientId" .) }}
  {{- end }}
  {{- if .Values.global.identity.auth.optimize.alwaysRegister }}
    {{- $pair := list (include "optimize.authClientId" .) (include "camundaPlatform.authAudienceOptimize" .) }}
    {{- if and $isKeycloak (eq (first $pair) (last $pair)) }}
      {{- fail (printf "[camunda][error] global.identity.auth.optimize.alwaysRegister registers %q as both the Optimize clientId and audience. With Keycloak, Management Identity registers the audience as a separate Keycloak client, so clientId and audience must differ." (first $pair)) }}
    {{- end }}
    {{- $legacyIds = concat $legacyIds (uniq $pair) }}
  {{- end }}
  {{- if .Values.global.identity.auth.orchestration.alwaysRegister }}
    {{- $pair := list (include "orchestration.authClientId" .) (include "orchestration.authAudience" .) }}
    {{- if and $isKeycloak (eq (first $pair) (last $pair)) }}
      {{- fail (printf "[camunda][error] global.identity.auth.orchestration.alwaysRegister registers %q as both the Orchestration clientId and audience. With Keycloak, Management Identity registers the audience as a separate Keycloak client, so clientId and audience must differ." (first $pair)) }}
    {{- end }}
    {{- $legacyIds = concat $legacyIds (uniq $pair) }}
  {{- end }}
  {{- range $legacyId := $legacyIds }}
    {{- if hasKey $seenIds $legacyId }}
      {{- fail (printf "[camunda][error] duplicate legacy client or audience id %q." $legacyId) }}
    {{- end }}
    {{- $_ := set $seenIds $legacyId true }}
  {{- end }}
  {{- range $cluster := $topology.clusters }}
    {{- $slug := include "camundaPlatform.topologySlug" $cluster.id }}
    {{- if or (empty $cluster.id) (empty $slug) (empty $cluster.namespace) (empty $cluster.releaseName) (empty $cluster.host) (empty $cluster.version) }}
      {{- fail "[camunda][error] every global.topology.clusters entry requires id, namespace, releaseName, host, and version." }}
    {{- end }}
    {{- if hasKey $seenSlugs $slug }}
      {{- fail (printf "[camunda][error] global.topology.clusters ids %q and %q normalize to the same key %q." (get $seenSlugs $slug) $cluster.id $slug) }}
    {{- end }}
    {{- $_ := set $seenSlugs $slug $cluster.id }}
    {{- range $componentName := list "orchestration" "optimize" "connectors" }}
      {{- $component := get ($cluster.components | default dict) $componentName | default dict }}
      {{- if $component.enabled }}
        {{- $secretEnvName := printf "VALUES_TOPOLOGY_%s_%s_SECRET" (include "camundaPlatform.topologyEnvToken" $cluster.id) (upper $componentName) }}
        {{- $componentLabel := printf "global.topology.clusters[%s].components.%s" $cluster.id $componentName }}
        {{- if hasKey $seenTopologySecretEnvNames $secretEnvName }}
          {{- fail (printf "[camunda][error] %s and %s generate the same topology secret environment variable %s." (get $seenTopologySecretEnvNames $secretEnvName) $componentLabel $secretEnvName) }}
        {{- end }}
        {{- $_ := set $seenTopologySecretEnvNames $secretEnvName $componentLabel }}
        {{- if empty $component.clientId }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].components.%s requires clientId when enabled." $cluster.id $componentName) }}
        {{- end }}
        {{- if and (ne $componentName "connectors") (or (empty $component.audience) (empty $component.redirectUrl)) }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].components.%s requires audience and redirectUrl when enabled." $cluster.id $componentName) }}
        {{- end }}
        {{- if and $isKeycloak (eq $component.clientId ($component.audience | default "")) }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].components.%s uses %q as both clientId and audience. With Keycloak, Management Identity registers the audience as a separate Keycloak client, so clientId and audience must differ." $cluster.id $componentName $component.clientId) }}
        {{- end }}
        {{- range $id := uniq (compact (list $component.clientId $component.audience)) }}
          {{- if hasKey $seenIds $id }}
            {{- fail (printf "[camunda][error] duplicate topology client or audience id %q." $id) }}
          {{- end }}
          {{- $_ := set $seenIds $id true }}
        {{- end }}
        {{- if and (eq (include "camundaPlatform.authIssuerType" $) "KEYCLOAK") (ne (include "camundaPlatform.hasSecretConfig" (dict "config" $component)) "true") }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].components.%s requires a complete secret configuration when Management Identity administers Keycloak." $cluster.id $componentName) }}
        {{- end }}
        {{- if $component.roleName }}
          {{- if hasKey $seenRoles $component.roleName }}
            {{- fail (printf "[camunda][error] duplicate or reserved topology role name %q." $component.roleName) }}
          {{- end }}
          {{- $_ := set $seenRoles $component.roleName true }}
        {{- end }}
      {{- end }}
    {{- end }}
    {{- $seenTenantIds := dict }}
    {{- range $tenant := dig "physicalTenants" list $cluster }}
      {{- if empty $tenant.id }}
        {{- fail (printf "[camunda][error] every global.topology.clusters[%s].physicalTenants entry requires id." $cluster.id) }}
      {{- end }}
      {{- if not (regexMatch "^[a-z0-9]{1,64}$" ($tenant.id | toString)) }}
        {{- fail (printf "[camunda][error] global.topology.clusters[%s].physicalTenants id %q must be lowercase alphanumeric with a maximum length of 64, matching the runtime tenant id." $cluster.id $tenant.id) }}
      {{- end }}
      {{- if hasKey $seenTenantIds ($tenant.id | toString) }}
        {{- fail (printf "[camunda][error] duplicate global.topology.clusters[%s].physicalTenants id %q." $cluster.id $tenant.id) }}
      {{- end }}
      {{- $_ := set $seenTenantIds ($tenant.id | toString) true }}
      {{- $tenantOptimize := dig "components" "optimize" dict $tenant }}
      {{- if $tenantOptimize.enabled }}
        {{- $secretEnvName := printf "VALUES_TOPOLOGY_%s_TENANT_%s_OPTIMIZE_SECRET" (include "camundaPlatform.topologyEnvToken" $cluster.id) (include "camundaPlatform.topologyEnvToken" $tenant.id) }}
        {{- $tenantLabel := printf "global.topology.clusters[%s].physicalTenants[%s]" $cluster.id $tenant.id }}
        {{- if hasKey $seenTopologySecretEnvNames $secretEnvName }}
          {{- fail (printf "[camunda][error] %s and %s generate the same topology secret environment variable %s." (get $seenTopologySecretEnvNames $secretEnvName) $tenantLabel $secretEnvName) }}
        {{- end }}
        {{- $_ := set $seenTopologySecretEnvNames $secretEnvName $tenantLabel }}
        {{- if or (empty $tenantOptimize.clientId) (empty $tenantOptimize.audience) (empty $tenantOptimize.redirectUrl) }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].physicalTenants[%s].components.optimize requires clientId, audience, and redirectUrl when enabled." $cluster.id $tenant.id) }}
        {{- end }}
        {{- if and $isKeycloak (eq $tenantOptimize.clientId $tenantOptimize.audience) }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].physicalTenants[%s].components.optimize uses %q as both clientId and audience. With Keycloak, Management Identity registers the audience as a separate Keycloak client, so clientId and audience must differ." $cluster.id $tenant.id $tenantOptimize.clientId) }}
        {{- end }}
        {{- range $id := uniq (list $tenantOptimize.clientId $tenantOptimize.audience) }}
          {{- if hasKey $seenIds $id }}
            {{- fail (printf "[camunda][error] duplicate topology client or audience id %q." $id) }}
          {{- end }}
          {{- $_ := set $seenIds $id true }}
        {{- end }}
        {{- if and (eq (include "camundaPlatform.authIssuerType" $) "KEYCLOAK") (ne (include "camundaPlatform.hasSecretConfig" (dict "config" $tenantOptimize)) "true") }}
          {{- fail (printf "[camunda][error] global.topology.clusters[%s].physicalTenants[%s].components.optimize requires a complete secret configuration when Management Identity administers Keycloak." $cluster.id $tenant.id) }}
        {{- end }}
        {{- if $tenantOptimize.roleName }}
          {{- if hasKey $seenRoles $tenantOptimize.roleName }}
            {{- fail (printf "[camunda][error] duplicate or reserved topology role name %q." $tenantOptimize.roleName) }}
          {{- end }}
          {{- $_ := set $seenRoles $tenantOptimize.roleName true }}
        {{- end }}
      {{- end }}
    {{- end }}
    {{- if and (dig "components" "connectors" "enabled" false $cluster) (not (dig "components" "orchestration" "enabled" false $cluster)) }}
      {{- fail (printf "[camunda][error] global.topology.clusters[%s] enables Connectors without Orchestration." $cluster.id) }}
    {{- end }}
  {{- end }}
{{- end }}
{{/*
Identity counting as "auth enabled" requires BOTH Identity to be reachable
AND global.identity.auth.enabled to be set, which is what the guard's own
error message tells the user. Computed with `or`, it treated Identity as
auth-enabled whenever Identity or an external Identity URL was configured.
*/}}
{{- $identityAuthEnabled := false }}
{{- if and $identityEnabled .Values.global.identity.auth.enabled }}
  {{- $identityAuthEnabled = true }}
{{- end }}

{{/*
Fail with a message if Multi-Tenancy is enabled and its requirements are not met which are:
- Identity chart/service.
- Identity PostgreSQL chart/service.
- Identity Auth enabled for other apps.
Multi-Tenancy requirements: https://docs.camunda.io/docs/self-managed/concepts/multi-tenancy/
*/}}
{{- if and (ne $topologyMode "orchestration") (or .Values.identity.multitenancy.enabled .Values.global.multitenancy.enabled) }}
  {{- $identityDatabaseEnabled := .Values.identity.externalDatabase.enabled }}
  {{- if has false (list $identityAuthEnabled $identityDatabaseEnabled) }}
    {{- $errorMessage := printf "[camunda][error] %s %s %s"
        "The Multi-Tenancy feature \"identity.multitenancy\" requires Identity enabled and configured with database."
        "Ensure that \"identity.enabled: true\" and \"global.identity.auth.enabled: true\""
        "and configure an external database via \"identity.externalDatabase\"."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
{{- end }}

{{/*
Fail if there is no secondary storage type specified and if noSecondaryStorage is not enabled.
*/}}
{{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true") (eq (include "orchestration.secondaryStorage" .) "unset") }}
  {{- fail "Please configure an expected secondary storage type under `orchestration.data.secondaryStorage.type`, available values are [elasticsearch, opensearch, rdbms]. For more details, see our documentation here: https://docs.camunda.io/docs/next/self-managed/concepts/secondary-storage/configuring-secondary-storage/" -}}
{{- end }}

{{- $pingClaimName := .Values.global.identity.auth.orchestration.hubPingClaimName -}}
{{- $pingClaimValue := .Values.global.identity.auth.orchestration.hubPingClaimValue -}}
{{- range $name, $_ := .Values.orchestration.hub.ping.credentials.tokenRequestParameters -}}
  {{- if has $name (list "grant_type" "client_id" "client_secret") -}}
    {{- fail (printf "[camunda][error] orchestration.hub.ping.credentials.tokenRequestParameters.%s is reserved and cannot be overridden" $name) -}}
  {{- end -}}
{{- end -}}
{{- if ne (not (not $pingClaimName)) (not (not $pingClaimValue)) }}
  {{- fail "[camunda][error] global.identity.auth.orchestration.hubPingClaimName and global.identity.auth.orchestration.hubPingClaimValue must be set together" -}}
{{- end }}
{{- if and .Values.global.identity.auth.orchestration.hubPingAuthorizationEnabled (ne (include "orchestration.authIssuerType" .) "KEYCLOAK") (not (and $pingClaimName $pingClaimValue)) }}
  {{- fail "[camunda][error] global.identity.auth.orchestration.hubPingAuthorizationEnabled with a non-Keycloak OIDC provider requires global.identity.auth.orchestration.hubPingClaimName and global.identity.auth.orchestration.hubPingClaimValue" -}}
{{- end }}

{{- if and .Values.orchestration.enabled .Values.orchestration.hub.ping.endpoint }}
  {{- $isOidc := eq (include "orchestration.authMethod" .) "oidc" -}}
  {{- $pcId := .Values.orchestration.hub.ping.credentials.clientId -}}
  {{- $pcTok := .Values.orchestration.hub.ping.credentials.tokenEndpoint -}}
  {{- $pcCs := .Values.orchestration.hub.ping.credentials.clientSecret.secret -}}
  {{- $pcHasSecret := or $pcCs.inlineSecret (and $pcCs.existingSecret $pcCs.existingSecretKey) -}}
  {{- if and $pcId (not $pcHasSecret) }}
    {{- fail "[camunda][error] orchestration.hub.ping.credentials.clientId requires an explicit orchestration.hub.ping.credentials.clientSecret.secret (inlineSecret or existingSecret+existingSecretKey) so the client ID and secret cannot resolve from different clients" -}}
  {{- end }}
  {{- if not $isOidc }}
    {{- if not (and $pcId $pcTok $pcHasSecret) }}
      {{- fail "[camunda][error] orchestration.hub.ping.endpoint requires orchestration.security.authentication.method=oidc (to reuse the orchestration client), or explicit orchestration.hub.ping.credentials.clientId, orchestration.hub.ping.credentials.tokenEndpoint, and either orchestration.hub.ping.credentials.clientSecret.secret.inlineSecret or orchestration.hub.ping.credentials.clientSecret.secret.existingSecret/orchestration.hub.ping.credentials.clientSecret.secret.existingSecretKey when orchestration is not using oidc" -}}
    {{- end }}
  {{- else }}
    {{- $ocCs := .Values.orchestration.security.authentication.oidc.secret -}}
    {{- $ocHasSecret := or $ocCs.inlineSecret (and $ocCs.existingSecret $ocCs.existingSecretKey) -}}
    {{- $resolvedTokenEndpoint := include "orchestration.hubPingTokenEndpoint" . -}}
    {{- if and (not $pcHasSecret) (not $ocHasSecret) }}
      {{- fail "[camunda][error] orchestration.hub.ping.endpoint with orchestration in oidc mode requires a usable client secret: configure orchestration.security.authentication.oidc.secret (inlineSecret or existingSecret+existingSecretKey), or set orchestration.hub.ping.credentials.clientSecret.secret explicitly" -}}
    {{- end }}
    {{- if not $resolvedTokenEndpoint }}
      {{- fail "[camunda][error] orchestration.hub.ping.endpoint could not resolve a token endpoint (orchestration's OIDC issuer is not Keycloak and global.identity.auth.tokenUrl is unset): set orchestration.hub.ping.credentials.tokenEndpoint explicitly" -}}
    {{- end }}
  {{- end }}
  {{- $pcs := .Values.orchestration.hub.ping.credentials.clientSecret.secret }}
  {{- if or (and $pcs.existingSecret (not $pcs.existingSecretKey)) (and $pcs.existingSecretKey (not $pcs.existingSecret)) }}
    {{- fail "[camunda][error] orchestration.hub.ping.credentials.clientSecret.secret.existingSecret and orchestration.hub.ping.credentials.clientSecret.secret.existingSecretKey must be set together" -}}
  {{- end }}
{{- end }}

{{/*
NOTE: only the Orchestration Cluster reads the multi-region topology, so none of these
constraints applies to a release that does not deploy it. Left ungated they would fail an
install that merely carries the values, which is the same reason the orchestration
constraints further down are gated.
*/}}
{{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" }}
{{/*
Fail if the multi-region topology is described in both places at once. Picking one
silently would deploy a topology the other block does not describe, and the two are
merged nowhere.
*/}}
{{- if and (eq (include "camundaPlatform.partitioningConfigured" (.Values.orchestration.partitioning | default dict)) "true") (eq (include "camundaPlatform.deprecatedMultiregionConfigured" (.Values.global.multiregion | default dict)) "true") }}
  {{- fail "[camunda][error] orchestration.partitioning and global.multiregion are both configured. global.multiregion is deprecated; keep orchestration.partitioning and remove the global block." -}}
{{- end }}

{{- $partitioning := include "camundaPlatform.partitioning" $ | fromJson -}}
{{- /* NOTE: camundaPlatform.labels and the pod template both pipe these maps through tpl,
which templates the keys as well as the values, so the reserved names are looked up on the
resolved maps. global.labels is rendered with a plain toYaml and stays raw. */ -}}
{{- $resolvedCommonLabels := fromYaml (tpl (toYaml (.Values.global.commonLabels | default dict)) $) -}}
{{- $resolvedPodLabels := fromYaml (tpl (toYaml (.Values.orchestration.podLabels | default dict)) $) -}}
{{- $reservedZoneLabel := "camunda.io/zone" -}}
{{- if and (eq $partitioning.scheme "zone-aware") (or
  (hasKey $resolvedCommonLabels $reservedZoneLabel)
  (hasKey $resolvedPodLabels $reservedZoneLabel)
) }}
  {{- fail (printf "[camunda][error] %s is managed by the chart with the zone-aware scheme and cannot be configured in global.commonLabels or orchestration.podLabels." $reservedZoneLabel) }}
{{- end }}
{{- $reservedGenerationLabel := "camunda.io/broker-generation" -}}
{{- if or
  (hasKey (.Values.global.labels | default dict) $reservedGenerationLabel)
  (hasKey $resolvedCommonLabels $reservedGenerationLabel)
  (hasKey $resolvedPodLabels $reservedGenerationLabel)
}}
  {{- fail (printf "[camunda][error] %s is managed by the chart and cannot be configured in global.labels, global.commonLabels, or orchestration.podLabels." $reservedGenerationLabel) }}
{{- end }}
{{- $partitioningKey := $partitioning.sourceKey -}}
{{- if and $partitioning.keepUnzonedBrokers (eq $partitioning.scheme "zone-aware") }}
  {{- $orchRaw := .Values.orchestration.partitioning | default dict -}}
  {{- $zoneCountRaw := get $orchRaw "numberOfZones" | toString -}}
  {{- $zoneIndexRaw := get $orchRaw "zoneIndex" | toString -}}
  {{- $clusterSizeRaw := .Values.orchestration.clusterSize | toString -}}
  {{- if or (not (regexMatch "^[0-9]+$" $zoneCountRaw)) (le (int $zoneCountRaw) 0) }}
    {{- fail "[camunda][error] orchestration.partitioning.numberOfZones must be a positive integer when orchestration.partitioning.keepUnzonedBrokers=true." -}}
  {{- end }}
  {{- if not (regexMatch "^[0-9]+$" $zoneIndexRaw) }}
    {{- fail "[camunda][error] orchestration.partitioning.zoneIndex must be an integer greater than or equal to zero when orchestration.partitioning.keepUnzonedBrokers=true." -}}
  {{- end }}
  {{- if ge (int $zoneIndexRaw) (int $zoneCountRaw) }}
    {{- fail "[camunda][error] orchestration.partitioning.zoneIndex must be less than orchestration.partitioning.numberOfZones when orchestration.partitioning.keepUnzonedBrokers=true." -}}
  {{- end }}
  {{- if or (not (regexMatch "^[0-9]+$" $clusterSizeRaw)) (le (int $clusterSizeRaw) 0) }}
    {{- fail "[camunda][error] orchestration.clusterSize must be a positive integer when orchestration.partitioning.keepUnzonedBrokers=true." -}}
  {{- end }}
  {{- if ne (mod (int $clusterSizeRaw) (int $zoneCountRaw)) 0 }}
    {{- fail "[camunda][error] orchestration.clusterSize must be divisible by orchestration.partitioning.numberOfZones when orchestration.partitioning.keepUnzonedBrokers=true." -}}
  {{- end }}
{{- end }}

{{/*
Fail if the zone topology is described without selecting the zone-aware scheme. Nothing else
rejects it: the zoned branches are all entered on the mode, so the zone list would be
read by the contact-points gate alone, which suppresses the generated bootstrap list
while the rest of the render stays single-region. The cluster then starts with no peers
and no zone awareness, and helm reports success.
*/}}
{{- if and (ne $partitioning.scheme "zone-aware") (or (ne $partitioning.zone "") (gt (len $partitioning.zones) 0)) }}
  {{- fail (printf "[camunda][error] %s.zone and %s.zones require %s.scheme=zone-aware." $partitioningKey $partitioningKey $partitioningKey) -}}
{{- end }}

{{/*
Fail if the zone-aware scheme is combined with a cluster size or replication factor it derives.
Both are summed from the zone list, so a value left over from a single-region release
would be discarded in silence, and the StatefulSet would scale to the local zone's
broker count without the diff naming the setting it ignored.
*/}}
{{- if eq $partitioning.scheme "zone-aware" }}
  {{/*
  NOTE: rejects a value that contradicts the zone list, not any value at all. Helm cannot
  distinguish a supplied default from the chart default, so a key still sitting on its
  default is left alone; restating the derived total is allowed and self-documenting.
  Both checks are skipped while keepUnzonedBrokers is set: until the numbered generation
  is removed, these two values still describe it. clusterSize divided by regions is the
  retained StatefulSet's replica count and replicationFactor is rendered into its
  ConfigMap, so forcing them to the zone totals would resize and restart it.
  Comparing every value against the derived one would reject every install, since the
  default differs from the zone sum on any real topology. The 3s below are those chart
  defaults. Helm exposes no chart-default view (.Chart carries Chart.yaml, and .Files
  excludes values.yaml and values.schema.json), so they cannot be read at render time;
  TestZonedModeGuardMatchesChartDefaults fails if values.yaml and these literals desync.
  */}}
  {{- $size := int .Values.orchestration.clusterSize -}}
  {{- $derivedSize := int (include "orchestration.clusterSize" .) -}}
  {{- if and (not $partitioning.keepUnzonedBrokers) (ne $size 3) (ne $size $derivedSize) }}
    {{- fail (printf "[camunda][error] orchestration.clusterSize is %d but %s.zones sums to %d brokers. With the zone-aware scheme the zone list is authoritative; remove the key or make it agree." $size $partitioningKey $derivedSize) -}}
  {{- end }}
  {{- $factor := int .Values.orchestration.replicationFactor -}}
  {{- $derivedFactor := int (include "orchestration.replicationFactor" .) -}}
  {{- if and (not $partitioning.keepUnzonedBrokers) (ne $factor 3) (ne $factor $derivedFactor) }}
    {{- fail (printf "[camunda][error] orchestration.replicationFactor is %d but %s.zones sums to %d replicas. With the zone-aware scheme the zone list is authoritative; remove the key or make it agree." $factor $partitioningKey $derivedFactor) -}}
  {{- end }}
{{- end }}

{{/*
Fail if the zone-aware scheme is combined with the round-robin numbering it replaces.
The guard stands down while keepUnzonedBrokers is set, where the pair still describes the
retained round-robin generation.
*/}}
{{- if and (eq $partitioning.scheme "zone-aware") (not $partitioning.keepUnzonedBrokers) (or (ne (int $partitioning.numberOfZones) 1) (ne (int $partitioning.zoneIndex) 0)) }}
  {{- fail (printf "[camunda][error] %s.numberOfZones and %s.zoneIndex cannot be used with the zone-aware scheme; the zone list describes the topology instead." $partitioningKey $partitioningKey) -}}
{{- end }}

{{/*
Fail if either block carries the other block's spelling of the numbering pair. Reached with
--skip-schema-validation, where additionalProperties does not run.
*/}}
{{- $renamed := dict "regions" "numberOfZones" "regionId" "zoneIndex" -}}
{{- $orchRaw := .Values.orchestration.partitioning | default dict -}}
{{- $globalRaw := .Values.global.multiregion | default dict -}}
{{- range $deprecated, $current := $renamed }}
  {{- if hasKey $orchRaw $deprecated }}
    {{- fail (printf "[camunda][error] orchestration.partitioning.%s was renamed to orchestration.partitioning.%s." $deprecated $current) -}}
  {{- end }}
  {{- if hasKey $globalRaw $current }}
    {{- fail (printf "[camunda][error] global.multiregion.%s does not exist; the deprecated block spells it global.multiregion.%s, and %s lives under orchestration.partitioning." $current $deprecated $current) -}}
  {{- end }}
{{- end }}

{{/*
Fail if the zone count is below 1, under any scheme. Round-robin divides the cluster
size by it and numbers node IDs with it; zone-aware requires it to be exactly 1, and the
guard above cannot see a sub-1 value because the resolver has already normalised it.

NOTE: the count is read from the raw values, not from the resolved dict. Both blocks
default it through "| default 1", and 0 is falsy in Go templates, so a typed 0 reaches
the resolver as 1; a sub-1 count on its own also reads as an unconfigured block and falls
through to global.multiregion. Neither is visible after resolution.

NOTE: orchestration.partitioning is scanned unconditionally because a sub-1 count there
is what makes the block read as unconfigured in the first place. The deprecated block is
scanned only when it is the one in effect, so an inert leftover cannot fail a render that
is driven entirely by orchestration.partitioning.
*/}}
{{- $rawBlocks := list (dict "key" "orchestration.partitioning" "field" "numberOfZones" "raw" $orchRaw) -}}
{{- if eq $partitioningKey "global.multiregion" -}}
  {{- $rawBlocks = append $rawBlocks (dict "key" "global.multiregion" "field" "regions" "raw" $globalRaw) -}}
{{- end -}}
{{- range $block := $rawBlocks }}
  {{- if hasKey $block.raw $block.field }}
    {{- $count := get $block.raw $block.field -}}
    {{- if lt (int $count) 1 }}
      {{- fail (printf "[camunda][error] %s.%s is %d; a cluster spans at least one zone." $block.key $block.field (int $count)) -}}
    {{- end }}
  {{- end }}
{{- end }}

{{/*
Fail if the round-robin numbering cannot describe a consistent cluster. Node IDs are
derived as "<ordinal> * numberOfZones + zoneIndex", so a zone indexed outside its own
range takes the node IDs of another zone.
*/}}
{{- if ne $partitioning.scheme "zone-aware" }}
  {{- $zoneCount := int $partitioning.numberOfZones -}}
  {{- $zoneIndex := int $partitioning.zoneIndex -}}
  {{- if or (lt $zoneIndex 0) (ge $zoneIndex $zoneCount) }}
    {{- fail (printf "[camunda][error] %s.%s is %d but %s.%s is %d; %s addresses this zone and must be between 0 and %d, or its brokers take the node IDs of another zone." $partitioningKey $partitioning.indexKey $zoneIndex $partitioningKey $partitioning.countKey $zoneCount $partitioning.indexKey (sub $zoneCount 1)) -}}
  {{- end }}
  {{- $clusterSize := int .Values.orchestration.clusterSize -}}
  {{- if ne (mod $clusterSize $zoneCount) 0 }}
    {{- fail (printf "[camunda][error] orchestration.clusterSize is %d but %s.%s is %d, so the zones deploy %d brokers while every broker expects %d; the missing brokers stay cluster members and a zone failover can leave partitions without a leader. Set orchestration.clusterSize to a multiple of %s.%s." $clusterSize $partitioningKey $partitioning.countKey $zoneCount (mul (div $clusterSize $zoneCount) $zoneCount) $clusterSize $partitioningKey $partitioning.countKey) -}}
  {{- end }}
{{- end }}

{{/*
Fail if a zone name is invalid or repeats, or if a zone claims more replicas than it has brokers.

A duplicate name collapses two zones into one member-ID namespace, which is the broker
collision this mode exists to prevent. A zone cannot hold more replicas of a partition
than it has brokers to hold them on, and the sum would then promise a replication factor
no quorum can reach.
*/}}
{{- if eq $partitioning.scheme "zone-aware" }}
  {{- $seen := list -}}
  {{- range $partitioning.zones -}}
    {{- if not (regexMatch "^[a-z0-9]([-a-z0-9]*[a-z0-9])?$" .name) }}
      {{- fail (printf "[camunda][error] %s.zones entry %q must be an RFC 1123 label." $partitioningKey .name) -}}
    {{- end }}
    {{- if gt (len .name) 32 }}
      {{- fail (printf "[camunda][error] %s.zones entry %q must be no longer than 32 characters." $partitioningKey .name) -}}
    {{- end }}
    {{- if gt (int .numberOfBrokers) 999 }}
      {{- fail (printf "[camunda][error] %s.zones entry %q cannot configure more than 999 brokers." $partitioningKey .name) -}}
    {{- end }}
    {{- if has .name $seen }}
      {{- fail (printf "[camunda][error] %s.zones declares %q twice; zone names are broker member ID prefixes and must be unique." $partitioningKey .name) -}}
    {{- end }}
    {{- $seen = append $seen .name -}}
    {{- if gt (int .numberOfReplicas) (int .numberOfBrokers) }}
      {{- fail (printf "[camunda][error] %s.zones entry %q asks for %d replicas on %d brokers; a zone cannot hold more replicas than it has brokers." $partitioningKey .name (int .numberOfReplicas) (int .numberOfBrokers)) -}}
    {{- end }}
  {{- end }}
{{- end }}

{{/*
Fail if the zone-aware scheme does not describe the zone this release belongs to. The zone list
is what assigns broker node IDs and partition replicas, so a release whose own zone is
missing from it would take the IDs of the first zone and collide with it.
*/}}
{{- if eq $partitioning.scheme "zone-aware" }}
  {{- $zone := $partitioning.zone -}}
  {{- if not $zone }}
    {{- fail (printf "[camunda][error] %s.zone must name the zone this release is deployed to when using the zone-aware scheme." $partitioningKey) -}}
  {{- end }}
  {{- $names := list -}}
  {{- range $partitioning.zones -}}
    {{- $names = append $names .name -}}
  {{- end -}}
  {{- if not (has $zone $names) }}
    {{- fail (printf "[camunda][error] %s.zone %q is not declared in %s.zones (%s)." $partitioningKey $zone $partitioningKey (join ", " $names)) -}}
  {{- end }}
{{- end }}

{{- if and $partitioning.keepUnzonedBrokers (ne $partitioning.scheme "zone-aware") }}
  {{- fail (printf "[camunda][error] %s.keepUnzonedBrokers requires %s.scheme=zone-aware." $partitioningKey $partitioningKey) -}}
{{- end }}

{{- end }}

{{/*
global.tls.orchestration footgun: enabling REST or gRPC TLS without providing
the server cert material (either via the chart-managed `secret.existingSecret`
or via an explicit cert path in `orchestration.env`) causes Spring Boot / the
gRPC server to crash on startup. Fail loudly at render time instead.
*/}}
{{- if .Values.orchestration.enabled }}
  {{- $envNames := list -}}
  {{- range $e := (.Values.orchestration.env | default list) -}}
    {{- $envNames = append $envNames ($e.name | default "") -}}
  {{- end }}
  {{- $restCertRef := include "camundaPlatform.orchestrationTLSCertRef" (dict "context" . "proto" "rest") | fromYaml -}}
  {{- $grpcCertRef := include "camundaPlatform.orchestrationTLSCertRef" (dict "context" . "proto" "grpc") | fromYaml -}}
  {{- $hasEnvFrom := not (empty .Values.orchestration.envFrom) -}}
  {{/* An operator who enables TLS through orchestration.{configuration,extraConfiguration}
       owns application.yaml and can declare the cert there, where no env var appears.
       Treat that as cert material so a config-based opt-in is not failed for wiring
       the chart cannot see. */}}
  {{- $restCertInYaml := eq (include "camundaPlatform.appConfigHasCertMaterial" (dict
      "configuration" .Values.orchestration.configuration
      "extraConfiguration" .Values.orchestration.extraConfiguration
      "prefix" (list "server" "ssl"))) "true" -}}
  {{- $grpcCertInYaml := eq (include "camundaPlatform.appConfigHasCertMaterial" (dict
      "configuration" .Values.orchestration.configuration
      "extraConfiguration" .Values.orchestration.extraConfiguration
      "prefix" (list "camunda" "api" "grpc" "ssl"))) "true" -}}
  {{- if eq (include "camundaPlatform.orchestrationRESTTLSEnabled" .) "true" }}
    {{- if not $restCertRef.name }}
      {{- if not (or (has "SERVER_SSL_KEY_STORE" $envNames) (has "SERVER_SSL_CERTIFICATE" $envNames) $hasEnvFrom $restCertInYaml) }}
        {{- $errorMessage := printf "%s %s %s"
            "[camunda][error] Orchestration REST TLS is enabled but no server cert is configured."
            "Set global.tls.orchestration.rest.cert.secret.existingSecret (recommended) or cert.secret.inlineSecret (PEM only) so the chart mounts the cert,"
            "or hand-wire SERVER_SSL_KEY_STORE / SERVER_SSL_CERTIFICATE plus the matching orchestration.extraVolumes / extraVolumeMounts entries (or via orchestration.envFrom)."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- else }}
      {{- $restManualCertEnv := list -}}
      {{- range $n := (list "SERVER_SSL_CERTIFICATE" "SERVER_SSL_CERTIFICATE_PRIVATE_KEY" "SERVER_SSL_KEY_STORE") -}}
        {{- if has $n $envNames -}}
          {{- $restManualCertEnv = append $restManualCertEnv $n -}}
        {{- end -}}
      {{- end }}
      {{- if $restManualCertEnv }}
        {{- $errorMessage := printf "%s %s %s"
            (printf "[camunda][error] Orchestration REST TLS has a chart-managed cert (global.tls.orchestration.rest.cert.secret) AND a manual cert path in orchestration.env: %s." (join ", " $restManualCertEnv))
            "The chart emits the managed path first and appends orchestration.env last, so the manual entry wins (Kubernetes keeps the last duplicate) and points the server at a path the chart does not mount."
            "Use one approach only: drop the orchestration.env entries to keep the chart-managed cert, or clear global.tls.orchestration.rest.cert.secret and hand-wire the cert with orchestration.extraVolumes / extraVolumeMounts."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- end }}
    {{- $rest := .Values.global.tls.orchestration.rest -}}
    {{- $restCertInline := and (eq ($rest.type | default "pkcs12") "pem") $rest.cert.secret.inlineSecret (not $rest.cert.secret.existingSecret) -}}
    {{- if $restCertInline }}
      {{- if not (or $rest.privateKey.secret.inlineSecret $rest.privateKey.secret.existingSecret) }}
        {{- $errorMessage := printf "%s %s"
            "[camunda][error] Orchestration REST TLS uses an inline PEM cert (global.tls.orchestration.rest.cert.secret.inlineSecret) but no private key is configured."
            "Set global.tls.orchestration.rest.privateKey.secret.inlineSecret or privateKey.secret.existingSecret; the generated Secret needs a tls.key or the server crashes on startup."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- end }}
  {{- end }}
  {{- if eq (include "camundaPlatform.orchestrationGRPCTLSEnabled" .) "true" }}
    {{- if not $grpcCertRef.name }}
      {{- if not (or (has "CAMUNDA_API_GRPC_SSL_CERTIFICATE" $envNames) $hasEnvFrom $grpcCertInYaml) }}
        {{- $errorMessage := printf "%s %s %s"
            "[camunda][error] Orchestration gRPC TLS is enabled but no server cert is configured."
            "Set global.tls.orchestration.grpc.cert.secret.existingSecret (recommended) or cert.secret.inlineSecret so the chart mounts the cert,"
            "or hand-wire CAMUNDA_API_GRPC_SSL_CERTIFICATE plus the matching orchestration.extraVolumes / extraVolumeMounts entries (or via orchestration.envFrom)."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- else }}
      {{- $grpcManualCertEnv := list -}}
      {{- range $n := (list "CAMUNDA_API_GRPC_SSL_CERTIFICATE" "CAMUNDA_API_GRPC_SSL_CERTIFICATEPRIVATEKEY") -}}
        {{- if has $n $envNames -}}
          {{- $grpcManualCertEnv = append $grpcManualCertEnv $n -}}
        {{- end -}}
      {{- end }}
      {{- if $grpcManualCertEnv }}
        {{- $errorMessage := printf "%s %s %s"
            (printf "[camunda][error] Orchestration gRPC TLS has a chart-managed cert (global.tls.orchestration.grpc.cert.secret) AND a manual cert path in orchestration.env: %s." (join ", " $grpcManualCertEnv))
            "The chart emits the managed path first and appends orchestration.env last, so the manual entry wins (Kubernetes keeps the last duplicate) and points the server at a path the chart does not mount."
            "Use one approach only: drop the orchestration.env entries to keep the chart-managed cert, or clear global.tls.orchestration.grpc.cert.secret and hand-wire the cert with orchestration.extraVolumes / extraVolumeMounts."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- end }}
    {{- $grpc := .Values.global.tls.orchestration.grpc -}}
    {{- $grpcCertInline := and $grpc.cert.secret.inlineSecret (not $grpc.cert.secret.existingSecret) -}}
    {{- if $grpcCertInline }}
      {{- if not (or $grpc.privateKey.secret.inlineSecret $grpc.privateKey.secret.existingSecret) }}
        {{- $errorMessage := printf "%s %s"
            "[camunda][error] Orchestration gRPC TLS uses an inline PEM cert (global.tls.orchestration.grpc.cert.secret.inlineSecret) but no private key is configured."
            "Set global.tls.orchestration.grpc.privateKey.secret.inlineSecret or privateKey.secret.existingSecret; the generated Secret needs a tls.key or the server crashes on startup."
        -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end }}
    {{- end }}
  {{- end }}
  {{- $restCaRef := include "camundaPlatform.orchestrationProxyVerifyCaRef" . | fromYaml -}}
  {{- if .Values.global.tls.orchestration.rest.proxyVerify.enabled }}
    {{- if ne (include "camundaPlatform.orchestrationRESTTLSEnabled" .) "true" }}
      {{- $errorMessage := printf "%s %s"
          "[camunda][error] global.tls.orchestration.rest.proxyVerify.enabled is true but Orchestration REST TLS is not enabled."
          "NGINX upstream verification only makes sense against a TLS backend; set global.tls.orchestration.rest.enabled: true (or wire SERVER_SSL_ENABLED=true via orchestration.env, or disable proxyVerify) to avoid emitting proxy-ssl-* annotations on a plaintext upstream."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
    {{- if not $restCaRef.name }}
      {{- $errorMessage := printf "%s %s"
          "[camunda][error] global.tls.orchestration.rest.proxyVerify.enabled is true but caSecret.secret.existingSecret / inlineSecret is empty."
          "Provide a Secret (or inlineSecret) holding the CA bundle that NGINX should use to validate the Orchestration REST server cert."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
  {{- end }}
  {{- if dig "grpc" "proxyVerify" nil (dig "tls" "orchestration" dict $values.global) }}
    {{- $errorMessage := printf "%s %s %s"
        "[camunda][error] global.tls.orchestration.grpc.proxyVerify is not a supported key."
        "NGINX upstream verification is emitted as nginx.ingress.kubernetes.io/proxy-ssl-* annotations, which ingress-nginx renders as NGINX proxy_ssl_* directives; those apply to proxy_pass upstreams only."
        "A GRPCS backend is served by grpc_pass, which needs grpc_ssl_* directives that ingress-nginx exposes no annotation for, so the gRPC upstream cert cannot be verified by the controller. Remove the key; global.tls.orchestration.rest.proxyVerify remains supported."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
  {{- end }}
  {{- /* Validate rest.type is one of pkcs12 / pem when a cert secret is referenced. */ -}}
  {{- if and (eq (include "camundaPlatform.orchestrationRESTTLSEnabled" .) "true") $restCertRef.name }}
    {{- $t := .Values.global.tls.orchestration.rest.type | default "pkcs12" -}}
    {{- if not (has $t (list "pkcs12" "pem")) }}
      {{- $errorMessage := printf "[camunda][error] global.tls.orchestration.rest.type=%q is not supported. Use one of: pkcs12, pem." $t -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
  {{- end }}
{{- end }}

{{/* Connectors TLS requires chart-managed or explicitly hand-wired cert material. */}}
{{- if .Values.connectors.enabled }}
  {{- $envNames := list -}}
  {{- range $e := (.Values.connectors.env | default list) -}}
    {{- $envNames = append $envNames ($e.name | default "") -}}
  {{- end }}
  {{- if eq (include "camundaPlatform.connectorsTLSEnabled" .) "true" }}
    {{- $chartMountsCert := and .Values.global.tls.connectors.enabled .Values.global.tls.connectors.cert.secret.existingSecret -}}
    {{- $handWiredCert := or (has "SERVER_SSL_KEY_STORE" $envNames) (has "SERVER_SSL_CERTIFICATE" $envNames) -}}
    {{/* An operator who enables TLS through connectors.{configuration,extraConfiguration}
         owns application.yaml and declares the cert there, where no env var appears. */}}
    {{- $certInYaml := eq (include "camundaPlatform.appConfigHasCertMaterial" (dict
        "configuration" .Values.connectors.configuration
        "extraConfiguration" .Values.connectors.extraConfiguration
        "prefix" (list "server" "ssl"))) "true" -}}
    {{- $handWiredCert = or $handWiredCert $certInYaml -}}
    {{- if not (or $chartMountsCert $handWiredCert) }}
      {{- $errorMessage := printf "%s %s %s"
          "[camunda][error] Connectors TLS is enabled but no server cert is configured."
          "Set global.tls.connectors.enabled: true together with global.tls.connectors.cert.secret.existingSecret (recommended) so the chart mounts the cert -- note that existingSecret alone is NOT mounted unless global.tls.connectors.enabled is also true (e.g. when TLS is enabled only via connectors.env's SERVER_SSL_ENABLED=true),"
          "or hand-wire SERVER_SSL_KEY_STORE / SERVER_SSL_CERTIFICATE plus the matching connectors.extraVolumes / extraVolumeMounts entries."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
  {{- end }}
  {{- if and (eq (include "camundaPlatform.connectorsTLSEnabled" .) "true") .Values.global.tls.connectors.cert.secret.existingSecret }}
    {{- $t := .Values.global.tls.connectors.type | default "pkcs12" -}}
    {{- if not (has $t (list "pkcs12" "pem")) }}
      {{- $errorMessage := printf "[camunda][error] global.tls.connectors.type=%q is not supported. Use one of: pkcs12, pem." $t -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
  {{- end }}
{{- end }}

{{/* Optimize server TLS is chart-managed only.
     Governs the SERVER-side identity only; the client-side ES/OS truststore
     (`optimize.database.*.tls.secret.existingSecret`) is a separate surface. */}}
{{- if .Values.optimize.enabled }}
  {{/* Optimize ignores server.ssl.* -- OptimizeTomcatConfig always installs its
       own HTTPS connector from container.keystore.* -- and Spring Boot reacting
       to server.ssl.enabled adds a SECOND SSLHostConfig for host _default_,
       which Tomcat rejects with "Host names must be unique" at startup. These
       keys cannot enable TLS, so accepting them only produces a crash-looping
       pod; fail the render with the working alternative instead. */}}
  {{- $sslEnvNames := list -}}
  {{- range $e := (.Values.optimize.env | default list) -}}
    {{/* Upper-cased before matching: Spring's relaxed binding maps
         server_ssl_enabled just as it maps SERVER_SSL_ENABLED, so a
         case-sensitive check would let the same footgun through. */}}
    {{- if hasPrefix "SERVER_SSL" (upper ($e.name | default "")) -}}
      {{- $sslEnvNames = append $sslEnvNames $e.name -}}
    {{- end -}}
  {{- end }}
  {{- if $sslEnvNames }}
    {{- $errorMessage := printf "%s %s %s"
        (printf "[camunda][error] optimize.env sets [%s], which the Optimize server does not support." (join ", " $sslEnvNames))
        "Optimize builds its TLS connector from container.keystore.* and never reads server.ssl.*; setting these makes Tomcat abort at startup with \"Multiple SSLHostConfig elements were provided for the host name [_default_]\"."
        "Set global.tls.optimize.enabled with global.tls.optimize.cert.secret.existingSecret instead; that is the only path the chart's probe schemes and Ingress backend follow. Hand-wiring CAMUNDA_OPTIMIZE_CONTAINER_KEYSTORE_LOCATION / CAMUNDA_OPTIMIZE_CONTAINER_KEYSTORE_PASSWORD via optimize.env also works, but then you must set optimize.{startup,readiness,liveness}Probe.scheme to HTTPS yourself."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
  {{- end }}
  {{- if eq (include "camundaPlatform.optimizeDeclaresServerSsl" .) "true" }}
    {{- $errorMessage := printf "%s %s"
        "[camunda][error] optimize.configuration or optimize.extraConfiguration declares server.ssl, which the Optimize server does not support."
        "Optimize builds its TLS connector from container.keystore.* and never reads server.ssl.*; setting it makes Tomcat abort at startup on a duplicate SSLHostConfig. Use global.tls.optimize.* instead, or declare container.keystore.location / container.keystore.password."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
  {{- end }}
  {{- if .Values.global.tls.optimize.enabled }}
    {{- if not .Values.global.tls.optimize.cert.secret.existingSecret }}
      {{- $errorMessage := printf "%s %s"
          "[camunda][error] Optimize server TLS is enabled but no server cert is configured."
          "Set global.tls.optimize.cert.secret.existingSecret to a Secret holding a PKCS12 keystore so the chart mounts it. To manage the keystore yourself instead, leave global.tls.optimize.enabled: false, mount it through optimize.extraVolumes / extraVolumeMounts with optimize.env entries for CAMUNDA_OPTIMIZE_CONTAINER_KEYSTORE_LOCATION / CAMUNDA_OPTIMIZE_CONTAINER_KEYSTORE_PASSWORD, and set optimize.{startup,readiness,liveness}Probe.scheme to HTTPS -- the chart cannot detect that transport on its own."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
    {{/* `type` and `keyAlias` were removed from values.yaml: Optimize loads a
         PKCS12 keystore only (OptimizeTomcatConfig#getSslHostConfig sets a
         keystore file plus password, with the certificate created as
         Type.UNDEFINED), so there is no PEM path and nowhere to send an alias.
         A --set of either would otherwise be silently ignored. */}}
    {{- $t := .Values.global.tls.optimize.type | default "pkcs12" -}}
    {{- if ne $t "pkcs12" }}
      {{- $errorMessage := printf "%s %s"
          (printf "[camunda][error] global.tls.optimize.type=%q is not supported for the Optimize server." $t)
          "Optimize loads its server cert from a PKCS12 keystore only, so this key was removed. Package the cert/key with `openssl pkcs12 -export` and drop global.tls.optimize.type."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
    {{- if .Values.global.tls.optimize.keyAlias }}
      {{- $errorMessage := printf "%s %s"
          "[camunda][error] global.tls.optimize.keyAlias is not supported for the Optimize server."
          "Optimize exposes no key-alias setting, so Tomcat selects the key from the keystore and this key was removed. Provide a keystore holding exactly the intended key and drop global.tls.optimize.keyAlias."
      -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end }}
  {{- end }}
{{- end }}

{{/*
Fail with a message if the auth type is not in the enums (KEYCLOAK, MICROSOFT, or GENERIC).
*/}}
{{- if not (has (include "camundaPlatform.authIssuerType" .) (list "KEYCLOAK" "MICROSOFT" "GENERIC")) }}
  {{- $errorMessage := printf "[camunda][error] %s"
      "The Identity auth type should be one of the following values: KEYCLOAK, MICROSOFT, or GENERIC."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
{{- end }}

{{/*
Fail with a message if the auth type is set to non-Keycloak and its requirements are not met.
*/}}
{{- if has (include "camundaPlatform.authIssuerType" .) (list "MICROSOFT" "GENERIC") }}
  {{/*
  TODO: Once refactor the auth issuers, we need to add more constraints here to validate the new auth types.
        More details: https://github.com/camunda/camunda-platform-helm/issues/4419
  */}}
{{- end }}

{{/*
Fail with a message if global.identity.auth.identity secret configuration is set and global.identity.auth.type is set to KEYCLOAK
*/}}

{{- if eq (include "camundaPlatform.hasSecretConfig" (dict "config" .Values.global.identity.auth.identity)) "true" }}
  {{- if eq (include "camundaPlatform.authIssuerType" .) "KEYCLOAK" }}
    {{- $errorMessage := "[camunda][error] global.identity.auth.identity secret configuration does not need to be set when using Keycloak."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
{{- end }}

{{/*
Fail with a message if adaptSecurityContext has any value other than "force" or "disabled".
*/}}
{{- if not (has .Values.global.compatibility.openshift.adaptSecurityContext (list "force" "disabled")) }}
  {{- $errorMessage := "[camunda][error] Invalid value for adaptSecurityContext. The value must be either 'force' or 'disabled'." -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
{{- end }}

{{/*
Fail with a message if Web Modeler is enabled but management Identity is not enabled.
*/}}
{{- if and (eq (include "camundaHub.webModelerEnabled" .) "true") (not $identityEnabled) }}
  {{- $errorMessage := printf "[camunda][error] %s %s"
      "Web Modeler is enabled but management Identity is not configured."
      "Enable local management Identity with \"identity.enabled: true\", or point to an external management Identity via \"global.identity.service.url\"."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
{{- end }}

{{- $hub := .Values.webModeler }}
{{- if eq (include "camundaHub.webModelerEnabled" .) "true" }}
  {{- $hub = include "camundaHub.values" . | fromYaml }}
{{- end }}
{{- if or
  (hasKey (.Values.global.labels | default dict) "camunda.io/upgrade-phase")
  (hasKey (.Values.global.commonLabels | default dict) "camunda.io/upgrade-phase")
  (hasKey ($hub.restapi.podLabels | default dict) "camunda.io/upgrade-phase")
  (hasKey ($hub.websockets.podLabels | default dict) "camunda.io/upgrade-phase")
}}
  {{- fail "[camunda][error] The pod label camunda.io/upgrade-phase is reserved for Camunda Hub upgrade lifecycle traffic isolation and cannot be overridden." }}
{{- end }}

{{- if and (eq (include "camundaHub.webModelerEnabled" .) "true")
           (eq ($hub.persistence.deploymentStrategy | default "RollingUpdate") "Recreate")
           (not (and $hub.persistence.enabled $hub.persistence.existingClaim)) }}
  {{- fail "[camunda][error] webModeler.persistence.deploymentStrategy (or camundaHub.persistence.deploymentStrategy)=Recreate requires webModeler.persistence.enabled=true and webModeler.persistence.existingClaim (or camundaHub.persistence.enabled=true and camundaHub.persistence.existingClaim); otherwise use RollingUpdate." }}
{{- end }}

{{- if and (eq (include "camundaPlatform.connectorsEnabled" .) "true") (eq (include "connectors.hasAppIntegrations" .) "true") }}
  {{- $appIntegrations := .Values.connectors.appIntegrations }}
  {{- $oauthParts := list }}
  {{- if $appIntegrations.oauth.tokenEndpoint }}
    {{- $oauthParts = append $oauthParts "tokenEndpoint" }}
  {{- end }}
  {{- if $appIntegrations.oauth.clientId }}
    {{- $oauthParts = append $oauthParts "clientId" }}
  {{- end }}
  {{- if eq (include "camundaPlatform.hasSecretConfig" (dict "config" $appIntegrations.oauth)) "true" }}
    {{- $oauthParts = append $oauthParts "secret" }}
  {{- end }}
  {{- if and (gt (len $oauthParts) 0) (lt (len $oauthParts) 3) }}
    {{- $errorMessage := printf "[camunda][error] %s %s"
        "The App Integrations connector OAuth configuration is incomplete."
        "Set \"connectors.appIntegrations.oauth.tokenEndpoint\", \"connectors.appIntegrations.oauth.clientId\", and \"connectors.appIntegrations.oauth.secret\" together, or remove all of them to authenticate with \"connectors.appIntegrations.apiKey\" instead."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
  {{- if and
      (ne (include "connectors.hasAppIntegrationsOauth" .) "true")
      (ne (include "camundaPlatform.hasSecretConfig" (dict "config" $appIntegrations.apiKey)) "true") }}
    {{- $errorMessage := printf "[camunda][error] %s %s %s"
        "The App Integrations connector has a base URL but no credentials."
        "Set \"connectors.appIntegrations.apiKey.secret\", or set \"connectors.appIntegrations.oauth.tokenEndpoint\", \"connectors.appIntegrations.oauth.clientId\", and \"connectors.appIntegrations.oauth.secret\" together."
        "A secret block referencing an existing Kubernetes Secret needs both \"existingSecret\" and \"existingSecretKey\"."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
  {{- if and (eq (include "connectors.hasAppIntegrationsOauth" .) "true") (not $appIntegrations.clusterId) }}
    {{- $errorMessage := printf "[camunda][error] %s %s"
        "The App Integrations connector is configured to authenticate with OAuth but no cluster id is set."
        "Set \"connectors.appIntegrations.clusterId\" to the UUID of this orchestration cluster as registered in the App Integrations backend."
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
{{- end }}

{{/*
Fail with a message if orchestration.pvcAccessModes includes ReadWriteOncePod together with any
other access mode. Kubernetes requires ReadWriteOncePod to be the sole access mode on a PVC.
Only checked when a PVC is actually rendered, which mirrors the volumeClaimTemplates gate in
templates/orchestration/statefulset.yaml.
*/}}
{{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true")
           (eq .Values.orchestration.persistenceType "disk")
           (has "ReadWriteOncePod" .Values.orchestration.pvcAccessModes)
           (gt (len .Values.orchestration.pvcAccessModes) 1) }}
  {{- $errorMessage := printf "[camunda][error] %s %s"
      "orchestration.pvcAccessModes includes \"ReadWriteOncePod\" together with another access mode."
      "Kubernetes requires ReadWriteOncePod to be the only access mode in the list; set orchestration.pvcAccessModes to [\"ReadWriteOncePod\"] on its own."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
{{- end }}

{{/*
camunda.constraints.warnings
Non-fatal deprecation/config warnings. Consumed by NOTES.txt (helm install/upgrade) and by
configmap-warnings.yaml, which renders the "<release>-warnings" ConfigMap on the GitOps path
(helm template / Argo CD / Flux). Feed new deprecations here so they reach both channels.
*/}}
{{/*
[camunda-platform] Warning text for a TLS toggle the chart cannot resolve because
the winning YAML config value depends on runtime state. Shared by every
component that derives probe schemes or ingress backend protocols from
camundaPlatform.appConfigBoolState, so the diagnosis and the two exits are worded
once. Returns the message only; the caller emits it inside
camunda.constraints.warnings.
Usage:
  {{ include "camunda.constraints.unresolvedTLSConfigWarning" (dict
    "component" "Orchestration REST"
    "valuesPrefix" "orchestration"
    "dottedPath" "server.ssl.enabled"
    "flag" "global.tls.orchestration.rest.enabled"
    "envName" "SERVER_SSL_ENABLED") }}
*/}}
{{- define "camunda.constraints.unresolvedTLSConfigWarning" -}}
  {{- printf "%s %s %s"
      "[camunda][warning]"
      (printf "%s.configuration or %s.extraConfiguration sets '%s' to a runtime-dependent value, such as a Spring property placeholder or a value inside a spring.config.activate-conditioned YAML document, which cannot be evaluated while templating." .valuesPrefix .valuesPrefix .dottedPath)
      (printf "The chart therefore derives plaintext for %s, so probe schemes and ingress backend protocols are rendered for HTTP while the listener may start on TLS, which installs cleanly and then fails at connection time. Set %s: true, or add a literal %s.env entry for %s, to make the transport explicit." .component .flag .valuesPrefix .envName)
  -}}
{{- end -}}

{{- define "camunda.constraints.warnings" }}
  {{- include "camundaPlatform.unknownValuesWarnings" . }}
  {{- include "camunda.constraints.authenticationWarnings" . }}
  {{- include "camunda.constraints.dataStoreWarnings" . }}
  {{- include "camunda.constraints.secretWarnings" . }}
  {{- include "camunda.constraints.trustStoreWarnings" . }}
  {{- include "camunda.constraints.transportWarnings" . }}
  {{- include "camunda.constraints.hubClusterVersionWarnings" . }}
  {{- include "camunda.constraints.networkPolicyWarnings" . }}

  {{/* Warn when webModeler pusher secret is auto-generated */}}
  {{- if eq (include "camundaHub.webModelerEnabled" .) "true" }}
    {{- $pusher := mustMergeOverwrite (deepCopy .Values.webModeler.restapi.pusher) (.Values.camundaHub.restapi.pusher | default dict) }}
    {{- $pusherSecret := $pusher.secret }}
    {{- if not (or $pusherSecret.existingSecret $pusherSecret.inlineSecret) }}
      {{- $warningMessage := printf "%s %s %s %s"
          "[camunda][warning]"
          "Web Modeler is using an auto-generated Pusher secret. This will produce a new random secret on every 'helm upgrade', causing WebSocket authentication failures."
          "Please set 'webModeler.restapi.pusher.secret.existingSecret' (recommended) or 'webModeler.restapi.pusher.secret.inlineSecret'."
          "Auto-generation will be removed in a future release."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
    {{- $pusherClientSecret := $pusher.client.secret }}
    {{- if not (or $pusherClientSecret.existingSecret $pusherClientSecret.inlineSecret) }}
      {{- $warningMessage := printf "%s %s %s %s"
          "[camunda][warning]"
          "Web Modeler is using an auto-generated Pusher app key. This will produce a new random key on every 'helm upgrade', causing WebSocket authentication failures."
          "Please set 'webModeler.restapi.pusher.client.secret.existingSecret' (recommended) or 'webModeler.restapi.pusher.client.secret.inlineSecret'."
          "Auto-generation will be removed in a future release."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}

  {{- include "camunda.constraints.partitioningWarnings" . }}
  {{ include "camundaPlatform.globalImageDeprecations" . }}
  {{- include "camunda.constraints.configurationDeprecationWarnings" . }}

  {{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true")
             (eq .Values.orchestration.persistenceType "disk")
             (has "ReadWriteOncePod" .Values.orchestration.pvcAccessModes) }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        "orchestration.pvcAccessModes is set to ReadWriteOncePod, which requires a CSI driver that supports it; without that support the PersistentVolumeClaim may fail to provision or stay Pending."
        "PersistentVolumeClaim accessModes are immutable, so this only applies to new installs / new PVCs, not to an existing StatefulSet via \"helm upgrade\"."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.authenticationWarnings" }}
  {{- if and .Values.global.identity.auth.enabled (empty (include "camundaPlatform.authIssuerUrlWithFallback" . | trim)) }}
    {{- $issuerBackendUrl := include "camundaPlatform.authIssuerBackendUrl" . | trim }}
    {{- $keycloakURL := .Values.global.identity.keycloak.url | default dict }}
    {{- if and (eq (include "camundaPlatform.authIssuerType" .) "KEYCLOAK") (empty .Values.global.identity.auth.issuerBackendUrl) (or (empty (tpl ($keycloakURL.host | default "") . | trim)) (empty $keycloakURL.protocol) (empty $keycloakURL.port)) }}
      {{- $issuerBackendUrl = "" }}
    {{- end }}
    {{- if empty $issuerBackendUrl }}
      {{- printf "\n%s" "[camunda][warning] global.identity.auth.enabled=true, but no shared authentication issuer or issuer backend URL resolves. Set global.identity.auth.issuer (or global.identity.auth.publicIssuerUrl), global.identity.auth.issuerBackendUrl, or global.identity.keycloak.url for External Keycloak. Components using separate OIDC configuration must supply their own provider settings." }}
    {{- end }}
  {{- end }}
  {{- if and (eq (include "camundaPlatform.identityEnabled" .) "true") .Values.global.identity.auth.enabled (eq (include "camundaPlatform.authIssuerType" .) "KEYCLOAK") (ne (include "identity.keycloakUrlConfigured" .) "true") }}
    {{- printf "\n%s" "[camunda][warning] Management Identity uses Keycloak authentication, but global.identity.keycloak.url is not set. Without a Keycloak URL, Management Identity fails at startup. Set global.identity.keycloak.url.protocol, global.identity.keycloak.url.host, and global.identity.keycloak.url.port, set KEYCLOAK_URL in identity.env, or set keycloak.url in identity.extraConfiguration. If the URL comes from another source, such as JVM options, ignore this warning." }}
  {{- end }}
  {{- if and .Values.global.identity.keycloak.internal (empty (include "identity.keycloak.host" . | trim)) (or (and .Values.global.ingress.enabled (not .Values.global.ingress.external) (eq (include "camundaPlatform.identityEnabled" .) "true")) (and .Values.global.gateway.enabled (not .Values.global.gateway.external))) }}
    {{- printf "\n%s" "[camunda][warning] global.identity.keycloak.internal=true routes the Keycloak path of the shared Ingress or HTTPRoute to Keycloak, but global.identity.keycloak.url.host is not set. The route then has no backend Service, and the Kubernetes API server rejects it. Set global.identity.keycloak.url.protocol, global.identity.keycloak.url.host, and global.identity.keycloak.url.port, or set global.identity.keycloak.internal=false." }}
  {{- end }}
  {{- if and (eq (include "camundaPlatform.identityEnabled" .) "true")
             .Values.global.identity.auth.enabled
             (eq (include "camundaPlatform.authIssuerType" .) "KEYCLOAK")
             (or .Values.global.identity.auth.connectors.alwaysRegister
                 (and (ne (include "camundaPlatform.topologyMode" .) "hub") (eq (include "connectors.authMethod" .) "oidc"))) }}
    {{- $orchestrationAudience := include "orchestration.authAudience" . }}
    {{- $connectorsAudience := include "connectors.authAudience" . }}
    {{- if ne $connectorsAudience $orchestrationAudience }}
      {{- $warningMessage := printf "%s %s"
          "[camunda][warning]"
          (printf "connectors.security.authentication.oidc.audience is set to %q, which differs from the Orchestration audience %q. Management Identity provisions the Connectors client with access to the Orchestration audience only, so it creates no client or API for the overridden audience. Set connectors.security.authentication.oidc.audience only with an external OIDC provider whose Connectors client you manage yourself, or remove it." $connectorsAudience $orchestrationAudience)
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}
  {{- if and (eq (include "orchestration.authMethod" .) "oidc") (empty (include "orchestration.authIssuerUrl" . | trim)) }}
    {{- $unresolvedEndpoints := list }}
    {{- range $key, $helper := dict "authorization-uri" "orchestration.authIssuerUrlEndpointAuth" "jwk-set-uri" "orchestration.authIssuerBackendUrlEndpointCerts" "token-uri" "orchestration.authIssuerBackendUrlEndpointToken" }}
      {{- if not (regexMatch "^[a-zA-Z][a-zA-Z0-9+.-]*://[^/:?#]+" (include $helper $ | trim)) }}
        {{- $unresolvedEndpoints = append $unresolvedEndpoints $key }}
      {{- end }}
    {{- end }}
    {{- if $unresolvedEndpoints }}
      {{- printf "\n[camunda][warning] The Orchestration Cluster uses OIDC without an issuer URI, and these endpoints do not render as absolute URLs: %s. Set orchestration.security.authentication.oidc.issuer or global.identity.auth.issuer, or set the endpoints in orchestration.security.authentication.oidc.authUrl, jwksUrl, and tokenUrl (or global.identity.auth.authUrl, jwksUrl, and tokenUrl). For KEYCLOAK, global.identity.auth.publicIssuerUrl derives authorization-uri, and global.identity.auth.issuerBackendUrl or global.identity.keycloak.url derives jwk-set-uri and token-uri." (join ", " $unresolvedEndpoints) }}
    {{- end }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.dataStoreWarnings" }}
  {{- $secondaryStorageType := .Values.orchestration.data.secondaryStorage.type }}
  {{- if and .Values.global.noSecondaryStorage $secondaryStorageType (ne $secondaryStorageType "none") (eq (include "camundaPlatform.orchestrationEnabled" .) "true") }}
    {{- printf "\n[camunda][warning] global.noSecondaryStorage=true conflicts with orchestration.data.secondaryStorage.type=%s: the Orchestration Cluster uses %s secondary storage while the other components run without it. Set orchestration.data.secondaryStorage.type=none to run without secondary storage, or set global.noSecondaryStorage=false." $secondaryStorageType $secondaryStorageType }}
  {{- end }}
  {{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true") (eq (include "orchestration.secondaryStorage" .) "rdbms") (ne (include "orchestration.rdbmsUrlConfigured" .) "true") }}
    {{- printf "\n%s" "[camunda][warning] The Orchestration Cluster uses RDBMS secondary storage, but no JDBC URL is set. Without a URL, the Orchestration Cluster fails at startup. Set orchestration.data.secondaryStorage.rdbms.url, set CAMUNDA_DATA_SECONDARYSTORAGE_RDBMS_URL in orchestration.env, or set camunda.data.secondary-storage.rdbms.url in orchestration.extraConfiguration. If the URL comes from another source, such as JVM options, ignore this warning." }}
  {{- end }}
  {{- $hubUpgradePhase := include "camundaHub.upgradePhase" . }}
  {{- if eq $hubUpgradePhase "quiesce" }}
    {{- printf "\n%s" "[camunda][warning] Camunda Hub is quiesced for the 8.9 to 8.10 database migration. Confirm all external writers are stopped and create a verified database backup before setting camundaHub.upgrade.phase to migrate." }}
  {{- else if eq $hubUpgradePhase "migrate" }}
    {{- printf "\n%s" "[camunda][warning] Camunda Hub is running the 8.9 to 8.10 database migration without serving traffic. Validate the migrated data before setting camundaHub.upgrade.phase back to normal." }}
  {{- end }}
  {{- $secondaryStorage := include "orchestration.secondaryStorage" . }}
  {{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true") (has $secondaryStorage (list "elasticsearch" "opensearch")) (ne (include "orchestration.searchUrlConfigured" (dict "context" . "type" $secondaryStorage)) "true") }}
    {{- printf "\n[camunda][warning] The Orchestration Cluster uses %s secondary storage, but no URL is set. Without a URL, the Orchestration Cluster connects to http://localhost:9200. Set orchestration.data.secondaryStorage.%s.url, set CAMUNDA_DATA_SECONDARYSTORAGE_%s_URL in orchestration.env, or set camunda.data.secondary-storage.%s.url in orchestration.extraConfiguration. If the URL comes from another source, such as JVM options, ignore this warning." (ternary "Elasticsearch" "OpenSearch" (eq $secondaryStorage "elasticsearch")) $secondaryStorage (upper $secondaryStorage) $secondaryStorage }}
  {{- end }}
  {{- if and (eq (include "camundaPlatform.optimizeEnabled" .) "true") (or .Values.optimize.database.elasticsearch.enabled .Values.optimize.database.opensearch.enabled) (empty (include "optimize.effectiveDatabaseHost" .)) }}
    {{- $optimizeBackend := "opensearch" }}
    {{- if .Values.optimize.database.elasticsearch.enabled }}
      {{- $optimizeBackend = "elasticsearch" }}
    {{- end }}
    {{- printf "\n[camunda][warning] Optimize uses %s, but optimize.database.%s.url.host is empty, so the chart renders no connection node for it. Elasticsearch takes precedence when both backends are enabled. Set optimize.database.%s.url.host. If the host comes from another source, such as optimize.extraConfiguration, ignore this warning." (ternary "Elasticsearch" "OpenSearch" (eq $optimizeBackend "elasticsearch")) $optimizeBackend $optimizeBackend }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.secretWarnings" }}
  {{- if .Values.global.testDeprecationFlags.existingSecretsMustBeSet }}
    {{/* TODO: Check if there are more existingSecrets to check */}}

    {{- $existingSecretsNotConfigured := list }}

    {{ if .Values.global.identity.auth.enabled }}
      {{ if and (ne (include "camundaPlatform.topologyMode" .) "orchestration")
                (eq (include "camundaPlatform.connectorsEnabled" .) "true")
                (eq (include "connectors.authMethod" .) "oidc")
                (not .Values.connectors.security.authentication.oidc.secret.existingSecret) }}
        {{- $existingSecretsNotConfigured = append
            $existingSecretsNotConfigured "connectors.security.authentication.oidc.secret.existingSecret" }}
      {{- end }}

      {{ if and (ne (include "camundaPlatform.authIssuerType" .) "KEYCLOAK")
                (eq (include "camundaPlatform.identityEnabled" .) "true")
                (not .Values.global.identity.auth.identity.secret.existingSecret) }}
        {{- $existingSecretsNotConfigured = append
            $existingSecretsNotConfigured "global.identity.auth.identity.secret.existingSecret" }}
      {{- end }}

      {{ if and (ne (include "camundaPlatform.topologyMode" .) "orchestration")
                (eq (include "camundaPlatform.orchestrationEnabled" .) "true")
                (eq (include "orchestration.authMethod" .) "oidc")
                (not .Values.orchestration.security.authentication.oidc.secret.existingSecret) }}
        {{- $existingSecretsNotConfigured = append
            $existingSecretsNotConfigured "orchestration.security.authentication.oidc.secret.existingSecret" }}
      {{- end }}
    {{- end }}

  {{/* External Keycloak auth secret must be explicitly configured when using external Keycloak */}}
  {{ if and (.Values.identity.enabled)
            (.Values.global.identity.keycloak.auth.adminUser)
            (not .Values.global.identity.keycloak.auth.secret.existingSecret) }}
    {{- $existingSecretsNotConfigured = append
        $existingSecretsNotConfigured "global.identity.keycloak.auth.secret.existingSecret"
    }}
  {{- end }}

  {{- $wmPusher := mustMergeOverwrite (deepCopy .Values.webModeler.restapi.pusher) (.Values.camundaHub.restapi.pusher | default dict) }}
  {{ if and (eq (include "camundaHub.webModelerEnabled" .) "true")
            (not $wmPusher.secret.existingSecret) }}
    {{- $existingSecretsNotConfigured = append
        $existingSecretsNotConfigured "webModeler.restapi.pusher.secret.existingSecret"
    }}
  {{- end }}

  {{ if and (eq (include "camundaHub.webModelerEnabled" .) "true")
            (not $wmPusher.client.secret.existingSecret) }}
    {{- $existingSecretsNotConfigured = append
        $existingSecretsNotConfigured "webModeler.restapi.pusher.client.secret.existingSecret"
    }}
  {{- end }}

    {{- if $existingSecretsNotConfigured }}
      {{- if eq .Values.global.testDeprecationFlags.existingSecretsMustBeSet "warning" }}
        {{- $errorMessage := (printf "%s"
      `
[camunda][warning]
DEPRECATION NOTICE: Starting from appVersion 8.7, the Camunda Helm chart will no longer automatically generate passwords for the Identity component.
Users must provide passwords as Kubernetes secrets.
In appVersion 8.6, this warning will appear if all necessary existingSecrets are not set.

The following values inside your values.yaml need to be set but were not:
      `
          )
        -}}
        {{- range $existingSecretsNotConfigured }}
          {{- $errorMessage = (cat "  " $errorMessage "\n" .) }}
        {{- end }}
        {{- $errorMessage = (cat $errorMessage "\n\n" "Please set each parameter above to your Kubernetes Secret name, along with the corresponding .secret.existingSecretKey parameter.\n") }}
        {{- printf "\n%s" $errorMessage | trimSuffix "\n" }}
      {{- else if eq .Values.global.testDeprecationFlags.existingSecretsMustBeSet "error" }}
        {{- $errorMessage := (printf "%s"
      `
[camunda][error]
DEPRECATION NOTICE: Starting from appVersion 8.7, the Camunda Helm chart will no longer automatically generate passwords for the Identity component.
Users must provide passwords as Kubernetes secrets.

The following values inside your values.yaml need to be set but were not:
      `
          )
        -}}
        {{- range $existingSecretsNotConfigured }}
          {{- $errorMessage = (cat "  " $errorMessage "\n" .) }}
        {{- end }}
        {{- $errorMessage = (cat $errorMessage "\n\n" "Please set each parameter above to your Kubernetes Secret name, along with the corresponding .secret.existingSecretKey parameter.\n") }}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
      {{- end }}
    {{- end }}
  {{- end }}

  {{/* Warn about insecure inlineSecret usage */}}
  {{- $inlineSecretSections := list -}}
  {{- range $k, $v := .Values -}}
    {{- if and (kindIs "map" $v) (eq $k "global") -}}
      {{/* Drill into global.* children for finer-grained reporting */}}
      {{- range $gk, $gv := $v -}}
        {{- if and (kindIs "map" $gv) (mustToJson $gv | regexMatch "\"inlineSecret\":\"[^\"]+\"") -}}
          {{- $inlineSecretSections = append $inlineSecretSections (printf "global.%s" $gk) -}}
        {{- end -}}
      {{- end -}}
    {{- else if and (kindIs "map" $v) (mustToJson $v | regexMatch "\"inlineSecret\":\"[^\"]+\"") -}}
      {{- $inlineSecretSections = append $inlineSecretSections $k -}}
    {{- end -}}
  {{- end -}}
  {{- if $inlineSecretSections -}}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        (printf "SECURITY: inlineSecret is set in: [%s]." (join ", " $inlineSecretSections))
        "This stores secrets as plain-text in the Helm values and is NOT suitable for production use."
        "For production environments, please use Kubernetes Secrets with 'secret.existingSecret' instead."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.trustStoreWarnings" }}
  {{- if and .Values.optimize.enabled (eq (include "camundaPlatform.optimizeServerTLSEnabled" .) "true") (ne (include "camundaPlatform.hasCaBundle" .) "true") -}}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "Optimize server TLS is enabled but global.tls.caBundle is not set."
        "If the Optimize cert is self-signed or from a private/internal CA, in-cluster Java callers will fall back to the JVM default truststore and fail TLS handshakes."
        "Set global.tls.caBundle.secret.existingSecret to the CA bundle."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{/* Legacy per-component JKS truststore deprecation
       (in favour of `global.tls.caBundle.secret.*` PEM bundle, which the
       chart converts to a PKCS12 truststore at pod start via the caBundle
       init container — see helm#3498). */}}
  {{- /* hasSecretConfig (via normalizeSecretConfiguration) checks
         $config.secret.existingSecret / .inlineSecret — so each "config"
         binding is the PARENT of the .secret block, not the .secret leaf
         itself. */ -}}
  {{- $deprecatedDatabaseTlsOptions := list
  (dict "path" "orchestration.data.secondaryStorage.elasticsearch.tls.secret" "config" .Values.orchestration.data.secondaryStorage.elasticsearch.tls)
  (dict "path" "orchestration.data.secondaryStorage.opensearch.tls.secret" "config" .Values.orchestration.data.secondaryStorage.opensearch.tls)
  (dict "path" "optimize.database.elasticsearch.tls.secret" "config" .Values.optimize.database.elasticsearch.tls)
  (dict "path" "optimize.database.opensearch.tls.secret" "config" .Values.optimize.database.opensearch.tls)
  }}
  {{- /* Direct existingSecret / inlineSecret check rather than going via
         camundaPlatform.hasSecretConfig — that helper requires BOTH
         existingSecret AND existingSecretKey to be truthy (because it
         normalizes for actual secret-ref injection). For a deprecation
         warning we want to fire when the user has opted into the legacy
         path AT ALL, including the natural minimal config of setting only
         existingSecret (existingSecretKey defaults to "" on the
         secondaryStorage / database paths). */ -}}
  {{- range $deprecatedDatabaseTlsOptions }}
    {{- $secret := (.config).secret -}}
    {{- if and $secret (or $secret.existingSecret $secret.inlineSecret) }}
        {{- $warningMessage := printf "%s %s %s %s %s"
            "[camunda][warning]"
            (printf "DEPRECATION: values.yaml is using legacy JKS truststore option '%s'." .path)
            "This option is deprecated as of chart 15.x and will be removed in a future major release."
            "Please migrate to 'global.tls.caBundle.secret.{existingSecret,existingSecretKey}', supplying a PEM-encoded CA bundle."
            "The chart will build the JVM truststore at pod start (no offline keytool needed). Migration: supply a PEM CA bundle to global.tls.caBundle.secret.existingSecret and remove the legacy tls.secret.existingSecret entries plus any -Djavax.net.ssl.trustStore* flags from javaOpts."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}

  {{/* Optimize-owned legacy exporter truststore conflict: the Orchestration JVM mounts a single
       truststore, so when the exporter carries its own component TLS secret, a differing
       global/secondary-storage truststore cannot be mounted alongside it. */}}
  {{- $legacyExporterTls := include "orchestration.legacyExporterTlsConfig" . | fromYaml }}
  {{- $sharedTls := include "orchestration.sharedTlsConfig" . | fromYaml }}
  {{- if and
        (eq (include "camundaPlatform.hasSecretConfig" (dict "config" $legacyExporterTls)) "true")
        (eq (include "camundaPlatform.hasSecretConfig" (dict "config" $sharedTls)) "true")
        (ne
          (include "camundaPlatform.normalizeSecretConfiguration" (dict "config" $legacyExporterTls))
          (include "camundaPlatform.normalizeSecretConfiguration" (dict "config" $sharedTls))
        )
  }}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "TRUSTSTORE CONFLICT: the legacy exporter mounts the Optimize datastore truststore (optimize.database.*.tls.secret), which differs from the truststore configured for the global/secondary-storage connection."
        "The Orchestration JVM supports a single truststore, so the Optimize one applies to the whole pod and the other connection cannot use its own CA."
        "To trust multiple CAs on one pod, provide a combined PEM bundle via 'global.tls.caBundle.secret.*' and remove the per-component JKS truststore secrets."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{/* global.tls.caBundle guardrails: surface the three silent failure modes
       a caBundle user can hit (JKS precedence, trust!=encryption, env override). */}}
  {{- if eq (include "camundaPlatform.hasCaBundle" .) "true" }}

    {{/* (1) A per-component JKS truststore silently wins over caBundle for that
           component — the init container still builds a truststore the JVM never uses. */}}
    {{- $jksOverrides := list
        (dict "comp" "orchestration secondaryStorage.elasticsearch" "config" .Values.orchestration.data.secondaryStorage.elasticsearch.tls)
        (dict "comp" "orchestration secondaryStorage.opensearch" "config" .Values.orchestration.data.secondaryStorage.opensearch.tls)
        (dict "comp" "optimize database.elasticsearch" "config" .Values.optimize.database.elasticsearch.tls)
        (dict "comp" "optimize database.opensearch" "config" .Values.optimize.database.opensearch.tls)
    }}
    {{- range $jksOverrides }}
      {{- if eq (include "camundaPlatform.hasSecretConfig" (dict "config" .config)) "true" }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            (printf "global.tls.caBundle is set, but %s also configures a per-component JKS truststore (tls.secret)." .comp)
            "The JKS takes precedence for that component, so the caBundle is NOT used there (its init container still builds an unused truststore). Remove the per-component tls.secret to switch to the caBundle, or ignore this if the JKS is intentional."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}

    {{/* (2) caBundle provides CA trust, not encryption. A plaintext datastore URL
           means traffic is still unencrypted despite the bundle being set.
           Orchestration secondaryStorage URLs are full scheme strings;
           Optimize database URLs are split into a separate .protocol field. */}}
    {{- range $url := (list .Values.orchestration.data.secondaryStorage.opensearch.url .Values.orchestration.data.secondaryStorage.elasticsearch.url) }}
      {{- if and $url (hasPrefix "http://" (lower $url)) }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            (printf "global.tls.caBundle is set, but the secondary-storage URL '%s' is plaintext http://." $url)
            "caBundle provides CA TRUST, not encryption — it does not enable TLS by itself. Set the URL to https:// to actually encrypt the connection."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}
    {{- range $db := (list "opensearch" "elasticsearch") }}
      {{- $u := index $.Values.optimize.database $db "url" }}
      {{- if and (index $.Values.optimize.database $db "enabled") $u $u.protocol (eq (lower $u.protocol) "http") }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            (printf "global.tls.caBundle is set, but optimize.database.%s.url.protocol is plaintext 'http'." $db)
            "caBundle provides CA TRUST, not encryption — it does not enable TLS by itself. Set the protocol to https to actually encrypt the connection."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}

    {{/* (3) A component-level JAVA_TOOL_OPTIONS env entry overrides (last-wins) the
           chart's truststore flags, silently breaking JVM trust. */}}
    {{- $hubWarnings := .Values.webModeler }}
    {{- if eq (include "camundaHub.webModelerEnabled" .) "true" }}
      {{- $hubWarnings = include "camundaHub.values" . | fromYaml }}
    {{- end }}
    {{- $envComponents := list
        (dict "comp" "orchestration" "env" .Values.orchestration.env)
        (dict "comp" "optimize" "env" .Values.optimize.env)
        (dict "comp" "connectors" "env" .Values.connectors.env)
        (dict "comp" "identity" "env" .Values.identity.env)
        (dict "comp" "webModeler.restapi" "env" $hubWarnings.restapi.env)
    }}
    {{- range $c := $envComponents }}
      {{- range $e := $c.env }}
        {{- if eq $e.name "JAVA_TOOL_OPTIONS" }}
          {{- $warningMessage := printf "%s %s %s"
              "[camunda][warning]"
              (printf "global.tls.caBundle is set, but %s.env sets JAVA_TOOL_OPTIONS directly." $c.comp)
              "Kubernetes keeps the last duplicate env var, so this overrides the chart's truststore flags and JVM TLS trust will break (PKIX errors). Include the chart's flags in your value: '-Djavax.net.ssl.trustStore=/var/camunda/tls-truststore/cacerts -Djavax.net.ssl.trustStorePassword=changeit'. Orchestration and Optimize can set their 'javaOpts' values instead; the chart composes those values into JAVA_TOOL_OPTIONS. webModeler.restapi.javaOpts feeds JAVA_OPTIONS, not JAVA_TOOL_OPTIONS, so it is not an alternative for truststore flags."
          -}}
          {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
        {{- end }}
      {{- end }}
    {{- end }}

  {{- end }}
{{- end }}

{{- define "camunda.constraints.networkPolicyAllowedNamespaces" }}
  {{- $lists := dict }}
  {{- range $direction := list "ingress" "egress" }}
    {{- $_ := set $lists (printf "global.networkPolicy.%s.allowedNamespaces" $direction) (get ($.Values.global.networkPolicy | default dict) $direction | default dict).allowedNamespaces }}
    {{- range $key := list "orchestration" "connectors" "identity" "optimize" }}
      {{- $_ := set $lists (printf "%s.networkPolicy.%s.allowedNamespaces" $key $direction) (get ((get $.Values $key | default dict).networkPolicy | default dict) $direction | default dict).allowedNamespaces }}
    {{- end }}
    {{- if eq (include "camundaHub.webModelerEnabled" $) "true" }}
      {{- $hub := include "camundaHub.values" $ | fromYaml }}
      {{- range $key := list "restapi" "websockets" }}
        {{- $_ := set $lists (printf "camundaHub.%s.networkPolicy.%s.allowedNamespaces" $key $direction) (get ((get $hub $key | default dict).networkPolicy | default dict) $direction | default dict).allowedNamespaces }}
      {{- end }}
    {{- end }}
  {{- end }}
  {{- range $key, $list := $lists }}
    {{- range $entry := $list | default list }}
      {{- if kindIs "map" $entry }}
        {{- if eq (hasKey $entry "name") (hasKey $entry "namespaceSelector") }}
          {{- fail (printf "[camunda][error] each object entry of %s must set exactly one of name or namespaceSelector." $key) }}
        {{- end }}
        {{- if hasKey $entry "namespaceSelector" }}
          {{- $selector := $entry.namespaceSelector }}
          {{- if or (not (kindIs "map" $selector)) (and (empty $selector.matchLabels) (empty $selector.matchExpressions)) }}
            {{- fail (printf "[camunda][error] %s has an entry with an empty namespaceSelector, which would allow every namespace; set matchLabels or matchExpressions." $key) }}
          {{- end }}
        {{- end }}
        {{- if and (hasKey $entry "ports") (empty $entry.ports) }}
          {{- fail (printf "[camunda][error] %s has an entry with an empty ports list, which would allow every port; omit ports or list at least one port." $key) }}
        {{- end }}
        {{- range $port := $entry.ports | default list }}
          {{- if or (not (kindIs "map" $port)) (not $port.port) }}
            {{- fail (printf "[camunda][error] %s has a ports entry without port, which would allow every port of its protocol; set port on each ports entry." $key) }}
          {{- end }}
        {{- end }}
      {{- end }}
    {{- end }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.networkPolicyWarnings" }}
  {{- $networkPolicy := .Values.global.networkPolicy | default dict }}
  {{- $egress := $networkPolicy.egress | default dict }}
  {{- $components := list .Values.orchestration .Values.connectors .Values.identity .Values.optimize }}
  {{- if and $networkPolicy.enabled $egress.enabled (eq (include "camundaHub.webModelerEnabled" .) "true") }}
    {{- $hub := include "camundaHub.values" . | fromYaml }}
    {{- $components = concat $components (list $hub.restapi $hub.websockets) }}
  {{- end }}
  {{- $extraRules := $egress.extraRules | default list }}
  {{- $allowedNamespaces := $egress.allowedNamespaces | default list }}
  {{- range $component := $components }}
    {{- $componentEgress := (($component.networkPolicy | default dict).egress | default dict) }}
    {{- $extraRules = concat $extraRules ($componentEgress.extraRules | default list) }}
    {{- $allowedNamespaces = concat $allowedNamespaces ($componentEgress.allowedNamespaces | default list) }}
  {{- end }}
  {{- if and $networkPolicy.enabled $egress.enabled (empty $extraRules) (empty $allowedNamespaces) }}
    {{- $dependencies := list }}
    {{- $secondaryStorage := .Values.orchestration.data.secondaryStorage.type | default "" }}
    {{- if and (eq (include "camundaPlatform.orchestrationEnabled" .) "true") (not .Values.global.noSecondaryStorage) $secondaryStorage }}
      {{- $dependencies = append $dependencies (printf "secondary storage (%s)" $secondaryStorage) }}
    {{- end }}
    {{- if and (eq (include "camundaPlatform.optimizeEnabled" .) "true") (or .Values.optimize.database.elasticsearch.enabled .Values.optimize.database.opensearch.enabled) }}
      {{- $dependencies = append $dependencies "the Optimize database" }}
    {{- end }}
    {{- if .Values.global.identity.auth.enabled }}
      {{- $dependencies = append $dependencies "the OIDC provider" }}
    {{- end }}
    {{- if $dependencies }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          (printf "global.networkPolicy.egress.enabled=true blocks all egress except the release namespace and DNS, but no global.networkPolicy.egress.extraRules or egress allowedNamespaces are set. The release connects to %s, which is unreachable unless it runs in the release namespace." (join ", " $dependencies))
          "Allow it with global.networkPolicy.egress.allowedNamespaces for in-cluster namespaces, or global.networkPolicy.egress.extraRules or the component networkPolicy.egress.extraRules; NetworkPolicies match IP blocks and labels, not hostnames."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.transportWarnings" }}
  {{/* Orchestration TLS detection guardrails: the chart derives ingress backend
       protocols and in-cluster client endpoint schemes from
       camundaPlatform.orchestrationRESTTLSEnabled / ...GRPCTLSEnabled. Those read
       orchestration.env, global.tls.orchestration.*, and nested YAML keys in
       orchestration.{configuration,extraConfiguration}. Three forms stay
       unreadable at render time; warn rather than derive plaintext silently. */}}
  {{- if .Values.orchestration.enabled }}
    {{- $tlsProps := list
        (dict "proto" "REST" "envName" "SERVER_SSL_ENABLED" "flag" "global.tls.orchestration.rest.enabled" "path" (list "server" "ssl" "enabled") "state" (include "camundaPlatform.orchestrationRESTTLSEnabled" .))
        (dict "proto" "gRPC" "envName" "CAMUNDA_API_GRPC_SSL_ENABLED" "flag" "global.tls.orchestration.grpc.enabled" "path" (list "camunda" "api" "grpc" "ssl" "enabled") "state" (include "camundaPlatform.orchestrationGRPCTLSEnabled" .))
    }}
    {{- range $prop := $tlsProps }}

      {{/* (W1) A dotted/relaxed key form Spring accepts but the chart's nested-key
             walk cannot see. Only flagged while the derivation resolved to
             plaintext, so a key the chart already detected never warns. Splits
             yielding a single segment are skipped: a bare "enabled: true" line
             matches unrelated config. */}}
      {{- if ne $prop.state "true" }}
        {{- $dottedHit := include "camundaPlatform.appConfigDottedTrueKey" (dict
            "configuration" $.Values.orchestration.configuration
            "extraConfiguration" $.Values.orchestration.extraConfiguration
            "path" $prop.path) -}}
        {{- if $dottedHit }}
          {{- $warningMessage := printf "%s %s %s"
              "[camunda][warning]"
              (printf "orchestration.configuration or orchestration.extraConfiguration appears to enable Orchestration %s TLS through the dotted key '%s', which the chart cannot read." $prop.proto $dottedHit)
              (printf "The chart matches nested YAML keys only, so it still derives plaintext: the /orchestration ingress keeps an HTTP backend and in-cluster clients get an http:// or grpc:// endpoint against a TLS listener, which installs cleanly and then fails at connection time. Set %s: true, or add an orchestration.env entry for %s, or rewrite the key in nested YAML form." $prop.flag $prop.envName)
          -}}
          {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
        {{- end }}
      {{- end }}

      {{/* (W2) A valueFrom-sourced SSL toggle is unresolvable at render time, so the
             chart falls through to the remaining sources. Precise: it fires only on
             an env entry that actually names the SSL property. */}}
      {{- range $e := ($.Values.orchestration.env | default list) }}
        {{- if and (eq ($e.name | default "") $prop.envName) (not $e.value) $e.valueFrom }}
          {{- $warningMessage := printf "%s %s %s"
              "[camunda][warning]"
              (printf "orchestration.env sets %s from a valueFrom reference, whose value the chart cannot read at render time." $prop.envName)
              (printf "Orchestration %s TLS state therefore falls back to %s and the YAML config sources. If the referenced key resolves to a value that disagrees with that fallback, ingress backend protocols and in-cluster endpoint schemes will be derived for the wrong transport. Set the toggle literally and keep valueFrom for cert material only." $prop.proto $prop.flag)
          -}}
          {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
        {{- end }}
      {{- end }}

      {{/* (W3) Runtime state controls the config value, so the chart cannot resolve
             it and keeps deriving plaintext.
             Only flagged while the derivation resolved to plaintext, so an explicit
             flag or env entry that already settles the transport never warns. */}}
      {{- if ne $prop.state "true" }}
        {{- $configState := include "camundaPlatform.appConfigBoolState" (dict
            "configuration" $.Values.orchestration.configuration
            "extraConfiguration" $.Values.orchestration.extraConfiguration
            "path" $prop.path) }}
        {{- if eq $configState "unresolved" }}
          {{- $warningMessage := include "camunda.constraints.unresolvedTLSConfigWarning" (dict
              "component" (printf "Orchestration %s" $prop.proto)
              "valuesPrefix" "orchestration"
              "dottedPath" (join "." $prop.path)
              "flag" $prop.flag
              "envName" $prop.envName) }}
          {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
        {{- end }}
      {{- end }}
    {{- end }}

    {{/* (W4) The split /orchestration Ingress forces backend-protocol: HTTPS over
           any inherited annotation. Correct (an HTTP backend against a TLS
           listener is SUPPORT-33090) but silent, and operators who set this
           annotation by hand set it deliberately. */}}
    {{- if eq (include "camundaPlatform.orchestrationRESTTLSEnabled" .) "true" }}
      {{- $inherited := index (.Values.global.ingress.annotations | default dict) "nginx.ingress.kubernetes.io/backend-protocol" }}
      {{- if and $inherited (ne (upper (toString $inherited)) "HTTPS") }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            (printf "global.ingress.annotations sets nginx.ingress.kubernetes.io/backend-protocol: %s, but Orchestration REST TLS is enabled." $inherited)
            "The dedicated /orchestration Ingress overrides that value with HTTPS, because an HTTP backend against a TLS listener returns 'Bad Request: This combination of host and port requires TLS.'. Every other annotation and label in global.ingress is still inherited. Only the /orchestration route is overridden; other routes keep your value."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}
  {{- end }}

  {{/* Connectors TLS detection guardrails: probe schemes and the in-cluster
       Connectors URL are derived from camundaPlatform.connectorsTLSEnabled, which
       reads connectors.env, global.tls.connectors.enabled, and nested YAML keys in
       connectors.{configuration,extraConfiguration}. Warn about the three forms
       it cannot read rather than deriving plaintext silently. */}}
  {{- if .Values.connectors.enabled }}
    {{- $connectorsTLS := include "camundaPlatform.connectorsTLSEnabled" . }}

    {{/* (W1) A dotted/relaxed key form the nested-key walk cannot see. Splits
           yielding a single segment are skipped: a bare "enabled: true" line
           matches unrelated config. */}}
    {{- if ne $connectorsTLS "true" }}
      {{- $dottedHit := include "camundaPlatform.appConfigDottedTrueKey" (dict
          "configuration" .Values.connectors.configuration
          "extraConfiguration" .Values.connectors.extraConfiguration
          "path" (list "server" "ssl" "enabled")) -}}
      {{- if $dottedHit }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            (printf "connectors.configuration or connectors.extraConfiguration appears to enable Connectors TLS through the dotted key '%s', which the chart cannot read." $dottedHit)
            "The chart matches nested YAML keys only, so it still derives plaintext: the Connectors probes stay on HTTP scheme and in-cluster clients get an http:// Connectors URL against a TLS listener, which installs cleanly and then fails at connection time. Set global.tls.connectors.enabled: true, or add a connectors.env entry for SERVER_SSL_ENABLED, or rewrite the key in nested YAML form."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}

    {{/* (W2) A valueFrom-sourced SSL toggle is unresolvable at render time. */}}
    {{- range $e := (.Values.connectors.env | default list) }}
      {{- if and (eq ($e.name | default "") "SERVER_SSL_ENABLED") (not $e.value) $e.valueFrom }}
        {{- $warningMessage := printf "%s %s %s"
            "[camunda][warning]"
            "connectors.env sets SERVER_SSL_ENABLED from a valueFrom reference, whose value the chart cannot read at render time."
            "Connectors TLS state therefore falls back to global.tls.connectors.enabled and the YAML config sources. If the referenced key resolves to a value that disagrees with that fallback, probe schemes and the in-cluster Connectors URL will be derived for the wrong transport. Set the toggle literally and keep valueFrom for cert material only."
        -}}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}

    {{/* (W3) Runtime state controls the config value, so the chart cannot resolve
           it and keeps deriving plaintext. */}}
    {{- if ne $connectorsTLS "true" }}
      {{- $configState := include "camundaPlatform.appConfigBoolState" (dict
          "configuration" .Values.connectors.configuration
          "extraConfiguration" .Values.connectors.extraConfiguration
          "path" (list "server" "ssl" "enabled")) }}
      {{- if eq $configState "unresolved" }}
        {{- $warningMessage := include "camunda.constraints.unresolvedTLSConfigWarning" (dict
            "component" "Connectors"
            "valuesPrefix" "connectors"
            "dottedPath" "server.ssl.enabled"
            "flag" "global.tls.connectors.enabled"
            "envName" "SERVER_SSL_ENABLED") }}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}
  {{- end }}

  {{/* Warn when Orchestration server TLS is enabled but no caBundle is set.
       In-cluster Java clients (Web Modeler, Connectors) hit PKIX errors against
       self-signed or private-CA certs when the JVM default truststore is used. */}}
  {{- $orchestrationTLSOn := or
      (eq (include "camundaPlatform.orchestrationRESTTLSEnabled" .) "true")
      (eq (include "camundaPlatform.orchestrationGRPCTLSEnabled" .) "true") -}}
  {{- if and $orchestrationTLSOn (ne (include "camundaPlatform.hasCaBundle" .) "true") }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        "global.tls.caBundle is not set. If the Orchestration cert is self-signed or from a private/internal CA, in-cluster Java clients (Web Modeler, Connectors) will fall back to the JVM default truststore and fail TLS handshakes."
        "Set global.tls.caBundle.secret.existingSecret to the CA bundle. Ignore this if the cert is from a public CA already trusted by the JVM (Let's Encrypt, DigiCert, etc.)."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{/* Warn when Connectors server TLS is enabled but no caBundle is set. */}}
  {{- if and (eq (include "camundaPlatform.connectorsTLSEnabled" .) "true") (ne (include "camundaPlatform.hasCaBundle" .) "true") }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        "global.tls.caBundle is not set. If the Connectors cert is self-signed or from a private/internal CA, in-cluster Java callers will fall back to the JVM default truststore and fail TLS handshakes."
        "Set global.tls.caBundle.secret.existingSecret to the CA bundle. Ignore this if the cert is from a public CA already trusted by the JVM (Let's Encrypt, DigiCert, etc.)."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{- if and .Values.global.gateway.enabled (not .Values.global.gateway.external) }}
    {{- if and .Values.connectors.enabled (eq (include "camundaPlatform.connectorsTLSEnabled" .) "true") }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "Connectors TLS is enabled (the Connectors pod now serves HTTPS only), but the chart's Gateway API HTTPRoute forwards plain HTTP to the Connectors Service's serverPort."
          "Inbound routing to Connectors (e.g. external webhooks) will break until you configure a BackendTLSPolicy (Gateway API v1.0+) targeting the Connectors Service, so the gateway re-encrypts traffic to the TLS-only pod."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}

  {{- if and .Values.global.gateway.enabled (not .Values.global.gateway.external) }}
    {{- if and .Values.optimize.enabled (eq (include "camundaPlatform.optimizeServerTLSEnabled" .) "true") }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "Optimize TLS is enabled (the Optimize pod now serves HTTPS only), but the chart's Gateway API HTTPRoute forwards plain HTTP to the Optimize Service's port."
          "Inbound routing to the Optimize UI and REST API will break until you configure a BackendTLSPolicy (Gateway API v1.0+) targeting the Optimize Service, so the gateway re-encrypts traffic to the TLS-only pod."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}

  {{- if or (eq (include "camundaPlatform.nginxCompatHTTPInjecting" .) "true") (eq (include "camundaPlatform.nginxCompatGRPCInjecting" .) "true") }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        "DEPRECATION: global.compatibility.nginx.renderAnnotations is enabled, so the chart still injects the ingress-nginx annotations it used to ship as values defaults. They render whatever ingress controller you run, and only ingress-nginx reads them."
        "The shim is removed in chart v17 (Camunda 8.12). Set whatever your controller needs through global.ingress.annotations and orchestration.ingress.grpc.annotations, then set global.compatibility.nginx.renderAnnotations to false."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{- $httpTLSComponents := list }}
  {{- if eq (include "camundaPlatform.orchestrationHTTPIngressRendered" .) "true" }}
    {{- $httpTLSComponents = append $httpTLSComponents "the Orchestration REST server" }}
  {{- end }}
  {{- if eq (include "camundaPlatform.connectorsHTTPIngressRendered" .) "true" }}
    {{- $httpTLSComponents = append $httpTLSComponents "Connectors" }}
  {{- end }}
  {{- if eq (include "camundaPlatform.optimizeHTTPIngressRendered" .) "true" }}
    {{- $httpTLSComponents = append $httpTLSComponents "Optimize" }}
  {{- end }}
  {{- if and $httpTLSComponents (ne .Values.global.ingress.className "nginx") }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        (printf "Upstream TLS is enabled for %s, so the chart annotates the Ingress with nginx.ingress.kubernetes.io/backend-protocol: HTTPS, but global.ingress.className is %q rather than nginx." (join ", " $httpTLSComponents) .Values.global.ingress.className)
        "Only ingress-nginx reads that annotation, so on another controller the upstream stays plaintext and routing to the TLS-only pod breaks. Set your controller's equivalent, for example projectcontour.io/upstream-protocol.tls on the target Service with Contour."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{- if and (eq (include "camundaPlatform.grpcIngressRendered" .) "true") (eq (include "camundaPlatform.orchestrationGRPCTLSEnabled" .) "true") (ne .Values.orchestration.ingress.grpc.className "nginx") (ne .Values.orchestration.ingress.grpc.className "openshift-default") }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        (printf "Upstream TLS is enabled for the Orchestration gRPC server, so the chart annotates the gRPC Ingress with nginx.ingress.kubernetes.io/backend-protocol: GRPCS, but orchestration.ingress.grpc.className is %q rather than nginx." .Values.orchestration.ingress.grpc.className)
        "Only ingress-nginx reads that annotation, so on another controller the upstream stays plaintext and Zeebe gRPC breaks. Set your controller's equivalent, for example projectcontour.io/upstream-protocol.h2 on the Orchestration Service with Contour."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

{{- end }}

{{- define "camunda.constraints.hubClusterVersionWarnings" }}
  {{- if and (eq (include "camundaPlatform.topologyMode" .) "hub") (eq (include "camundaHub.webModelerEnabled" .) "true") }}
    {{- $hub := include "camundaHub.values" . | fromYaml }}
    {{- if not (or $hub.restapi.configuration $hub.restapi.clusters) }}
      {{- range $cluster := .Values.global.topology.clusters }}
        {{- $version := toString $cluster.version }}
        {{- $branchSnapshot := regexMatch `^[[:space:]]*[0-9]+\.[0-9]+-SNAPSHOT$` $version }}
        {{- $snapshotWithTrailingSpace := regexMatch `-SNAPSHOT[[:space:]]+$` $version }}
        {{- $fullVersion := regexMatch `^[0-9]+\.[0-9]+(\.[0-9]+)+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$` (trim (trimSuffix "-SNAPSHOT" $version)) }}
        {{- if or $snapshotWithTrailingSpace (not (or (eq $version "latest" "SNAPSHOT") $branchSnapshot $fullVersion)) }}
          {{- printf "\n[camunda][warning] global.topology.clusters[%s].version has an unrecognized format. Use the deployed Camunda version (for example, 8.10.8), not a wildcard. Hub may reject this cluster at startup." $cluster.id }}
        {{- end }}
      {{- end }}
    {{- end }}
  {{- end }}
{{- end }}

{{- define "camunda.constraints.partitioningWarnings" }}
  {{- if eq (include "camundaPlatform.deprecatedMultiregionConfigured" (.Values.global.multiregion | default dict)) "true" }}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "DEPRECATION: \"global.multiregion.*\" is deprecated and will be removed in chart v17 (Camunda 8.12)."
        "Only the Orchestration Cluster reads these keys, so they moved to \"orchestration.partitioning.*\", where regions is now numberOfZones and regionId is now zoneIndex."
        "Move the block and remove the global one; setting both fails the render."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" }}
    {{- $partitioning := include "camundaPlatform.partitioning" . | fromJson -}}
    {{- $replicationFactor := int .Values.orchestration.replicationFactor -}}
    {{- $ctx := . -}}
    {{- $replicationFactorKnown := not .Values.orchestration.configuration -}}
    {{- $replicationFactorSource := "orchestration.replicationFactor" -}}
    {{- $provided := list -}}
    {{- if .Values.orchestration.envFrom }}
      {{- $provided = .Values.orchestration.envFromProvides | default list -}}
    {{- end }}
    {{- $newKeyOwned := or (has "CAMUNDA_CLUSTER_REPLICATIONFACTOR" $provided) (eq (include "camundaPlatform.appConfigMentionsPath" (dict "extraConfiguration" .Values.orchestration.extraConfiguration "path" (list "camunda" "cluster" "replication-factor"))) "true") -}}
    {{- if or $newKeyOwned (has "ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR" $provided) (eq (include "camundaPlatform.appConfigMentionsPath" (dict "extraConfiguration" .Values.orchestration.extraConfiguration "path" (list "zeebe" "broker" "cluster" "replicationFactor"))) "true") }}
      {{- $replicationFactorKnown = false -}}
    {{- end }}
    {{- $legacyState := "" -}}
    {{- $legacyValue := 0 -}}
    {{- range $env := ($ctx.Values.orchestration.env | default list) }}
      {{- $envName := tpl ($env.name | default "") $ctx -}}
      {{- if has $envName (list "CAMUNDA_CLUSTER_REPLICATIONFACTOR" "CAMUNDA_CLUSTER_REPLICATION_FACTOR") }}
        {{- if $env.value }}
          {{- $replicationFactor = int (tpl (toString $env.value) $ctx) -}}
          {{- $replicationFactorSource = printf "the %s entry in orchestration.env" $envName -}}
          {{- $replicationFactorKnown = true -}}
        {{- else }}
          {{- $replicationFactorKnown = false -}}
        {{- end }}
        {{- $newKeyOwned = true -}}
      {{- else if eq $envName "ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR" }}
        {{- $legacyState = ternary "known" "unknown" (not (empty $env.value)) -}}
        {{- if $env.value }}
          {{- $legacyValue = int (tpl (toString $env.value) $ctx) -}}
        {{- end }}
      {{- end }}
    {{- end }}
    {{- if and $legacyState (not $newKeyOwned) (not .Values.orchestration.configuration) }}
      {{- $replicationFactorKnown = eq $legacyState "known" -}}
      {{- $replicationFactor = $legacyValue -}}
      {{- $replicationFactorSource = "the ZEEBE_BROKER_CLUSTER_REPLICATIONFACTOR entry in orchestration.env" -}}
    {{- end }}
    {{- if regexMatch "-D(camunda\\.cluster\\.replication-factor|zeebe\\.broker\\.cluster\\.replicationFactor)=" (.Values.orchestration.javaOpts | default "") }}
      {{- $replicationFactorKnown = false -}}
    {{- end }}
    {{- if and (ne $partitioning.scheme "zone-aware") (eq (int $partitioning.numberOfZones) 2) $replicationFactorKnown (ne $replicationFactor 4) }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          (printf "%s is %d but %s.%s is 2; a dual-region cluster needs a replication factor of 4 to distribute every partition evenly across both regions." $replicationFactorSource $replicationFactor $partitioning.sourceKey $partitioning.countKey)
          (printf "Set %s to 4." $replicationFactorSource)
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
  {{- end }}

  {{- if .Values.orchestration.profiles.broker }}
    {{- if eq (include "orchestration.zoneAware" .) "true" }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "\"orchestration.partitioning.scheme\" is fixed for the life of the cluster: zone-aware brokers are identified by the composite \"<zone>_<index>\", round-robin ones by a plain node ID."
          "Switching an existing release between the two re-identifies every broker against Raft state written under its old ID. To convert one in place, retain the round-robin brokers with \"orchestration.partitioning.keepUnzonedBrokers=true\" and follow the zone-aware migration procedure."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
    {{- if and (eq (include "orchestration.zoneAware" .) "true") .Values.orchestration.configuration }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "\"orchestration.configuration\" replaces the whole generated application.yaml, so the zone-aware partitioning block, the derived cluster size and replication factor and the generated bootstrap contact points are NOT applied; the Kubernetes resources stay zoned while the broker reads the supplied configuration."
          "Supply every zoned cluster key yourself, or use \"orchestration.extraConfiguration\" to override additively and keep the generated block."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
    {{- if and (eq (include "orchestration.zoneAware" .) "true") (include "camundaPlatform.partitioning" . | fromJson).keepUnzonedBrokers .Values.orchestration.podDisruptionBudget.enabled }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "While \"orchestration.partitioning.keepUnzonedBrokers\" is set, the retained and zoned broker generations are covered by one PodDisruptionBudget each, so voluntary disruption can evict one broker from each generation at the same time while both share a single Raft quorum."
          "Suspend node drains, cluster autoscaling and other eviction-producing maintenance for the duration of the coexistence window."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
    {{- end }}
    {{- if and (eq (include "camundaPlatform.spansFailureDomains" .) "true") (ne (include "orchestration.contactPointsConfigured" .) "true") }}
      {{- if and (eq (include "orchestration.zoneAware" .) "true") (include "camundaPlatform.partitioning" . | fromJson).keepUnzonedBrokers }}
      {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "This deployment spans more than one failure domain. The generated configuration includes contact points for this release's local zoned brokers and, during migration, retained numbered brokers."
          "To discover brokers in other zones, set one resolvable address per zone through camunda.cluster.initial-contact-points in \"orchestration.extraConfiguration\", or CAMUNDA_CLUSTER_INITIALCONTACTPOINTS in \"orchestration.env\"."
      -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- else }}
        {{- $warningMessage := printf "%s %s %s"
          "[camunda][warning]"
          "This deployment spans more than one failure domain, so the chart cannot generate the broker bootstrap list: set camunda.cluster.initial-contact-points through \"orchestration.extraConfiguration\", or CAMUNDA_CLUSTER_INITIALCONTACTPOINTS through \"orchestration.env\"."
          "One address per zone is enough, in whatever DNS form resolves between your zones: a contact point resolves to a single address, and a broker that reaches one live member discovers the rest through membership gossip."
        -}}
      {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}
  {{- end }}

{{- end }}

{{- define "camunda.constraints.configurationDeprecationWarnings" }}
  {{/* Camunda Hub consolidation deprecation warnings */}}
  {{- if .Values.webModeler.enabled }}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "DEPRECATION: \"webModeler.enabled\" is deprecated and will be removed in a future version."
        "Web Modeler has been consolidated into Camunda Hub. Please use \"camundaHub.enabled: true\" instead."
        "Any web-modeler-specific overrides can be placed under \"camundaHub.*\"."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
  {{- $console := default (dict) .Values.console }}
  {{- if $console.enabled }}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "DEPRECATION: \"console.enabled\" is deprecated and will be removed in chart v17 (Camunda 8.12)."
        "Console has been consolidated into Camunda Hub as an in-Modeler feature. Please use \"camundaHub.enabled: true\" instead."
        "It is the only console.* key still honored; the other console.* keys have no effect in 8.10."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
  {{- if gt (len (keys (omit $console "enabled"))) 0 }}
    {{- $warningMessage := printf "%s %s %s %s"
        "[camunda][warning]"
        "DEPRECATION: console.* configuration keys have no effect in 8.10 — Console has been consolidated into Camunda Hub."
        "Only \"console.enabled\" is still honored, as a compatibility shim; it is deprecated too and will be removed in chart v17 (Camunda 8.12)."
        "The remaining console.* keys have no replacement and can be removed from values.yaml."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
  {{- if hasKey .Values.global.identity.auth "console" }}
    {{- $warningMessage := printf "%s %s %s"
        "[camunda][warning]"
        "DEPRECATION: \"global.identity.auth.console.*\" is no longer used in Camunda 8.10."
        "Console has been consolidated into Camunda Hub and this key has no replacement; it can be safely removed from values.yaml."
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}

  {{/*
  *****************************************************************************
  8.10 deprecated app-config-proxy keys (epic #6051): warn (never fail) when set
  to a non-default value; removed in chart v17 (8.12) -> extraConfiguration.
  *****************************************************************************
  */}}
  {{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" }}
    {{- $orchestrationExtra := "orchestration.extraConfiguration" }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.logLevel | toString) "info")
      "oldName" "orchestration.logLevel" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.security.authentication.unprotectedApi)
      "oldName" "orchestration.security.authentication.unprotectedApi" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.security.authentication.oidc.usernameClaim | toString) "preferred_username")
      "oldName" "orchestration.security.authentication.oidc.usernameClaim" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.security.authentication.oidc.clientIdClaim | toString) "client_id")
      "oldName" "orchestration.security.authentication.oidc.clientIdClaim" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.security.authentication.oidc.groupsClaim))
      "oldName" "orchestration.security.authentication.oidc.groupsClaim" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.index.prefix))
      "oldName" "orchestration.index.prefix" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.index.replicas | toString) "1")
      "oldName" "orchestration.index.replicas" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.data.snapshotPeriod | toString) "5m")
      "oldName" "orchestration.data.snapshotPeriod" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.history.retention.enabled)
      "oldName" "orchestration.history.retention.enabled" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.retention.minimumAge | toString) "30d")
      "oldName" "orchestration.history.retention.minimumAge" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.retention.policyName | toString) "camunda-history-retention-policy")
      "oldName" "orchestration.history.retention.policyName" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.retention.enabled)
      "oldName" "orchestration.retention.enabled" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.retention.minimumAge | toString) "30d")
      "oldName" "orchestration.retention.minimumAge" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.retention.policyName | toString) "zeebe-record-retention-policy")
      "oldName" "orchestration.retention.policyName" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.security.authentication.oidc.preferUsernameClaim)
      "oldName" "orchestration.security.authentication.oidc.preferUsernameClaim" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.security.authentication.authenticationRefreshInterval | toString) "PT30S")
      "oldName" "orchestration.security.authentication.authenticationRefreshInterval" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not .Values.orchestration.security.authorizations.enabled)
      "oldName" "orchestration.security.authorizations.enabled" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.cpuThreadCount | toString) "3")
      "oldName" "orchestration.cpuThreadCount" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.ioThreadCount | toString) "3")
      "oldName" "orchestration.ioThreadCount" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.delayBetweenRuns | toString) "2000")
      "oldName" "orchestration.history.delayBetweenRuns" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.maxDelayBetweenRuns | toString) "60000")
      "oldName" "orchestration.history.maxDelayBetweenRuns" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.rolloverBatchSize | toString) "100")
      "oldName" "orchestration.history.rolloverBatchSize" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.rolloverInterval | toString) "1d")
      "oldName" "orchestration.history.rolloverInterval" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.waitPeriodBeforeArchiving | toString) "1h")
      "oldName" "orchestration.history.waitPeriodBeforeArchiving" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.elsRolloverDateFormat | toString) "date")
      "oldName" "orchestration.history.elsRolloverDateFormat" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.retention.usageMetricsMinimumAge | toString) "730d")
      "oldName" "orchestration.history.retention.usageMetricsMinimumAge" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.history.retention.usageMetricsPolicyName | toString) "camunda-usage-metrics-retention-policy")
      "oldName" "orchestration.history.retention.usageMetricsPolicyName" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.debug)
      "oldName" "orchestration.debug" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.profilesOverride))
      "oldName" "orchestration.profilesOverride" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.log4j2))
      "oldName" "orchestration.log4j2" "migration" "orchestration.extraConfiguration (file-content kind)") }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.data.disk.freeSpace.processing | toString) "2GB")
      "oldName" "orchestration.data.disk.freeSpace.processing" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.data.disk.freeSpace.replication | toString) "1GB")
      "oldName" "orchestration.data.disk.freeSpace.replication" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.security.authentication.oidc.scope))
      "oldName" "orchestration.security.authentication.oidc.scope" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.security.authentication.oidc.backwardsCompatibleAudiences))
      "oldName" "orchestration.security.authentication.oidc.backwardsCompatibleAudiences" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.security.initialization.mappingRules))
      "oldName" "orchestration.security.initialization.mappingRules" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.security.initialization.authorizations))
      "oldName" "orchestration.security.initialization.authorizations" "migration" $orchestrationExtra) }}
    {{- $defaultRoles := .Values.orchestration.security.initialization.defaultRoles | default dict }}
    {{- range $role, $cfg := $defaultRoles }}
      {{- if kindIs "map" $cfg }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty (get $cfg "mappingRules")))
      "oldName" (printf "orchestration.security.initialization.defaultRoles.%s.mappingRules" $role) "migration" $orchestrationExtra) }}
      {{- end }}
    {{- end }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not .Values.orchestration.exporters.camunda.enabled)
      "oldName" "orchestration.exporters.camunda.enabled" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty .Values.orchestration.exporters.zeebe.replicas))
      "oldName" "orchestration.exporters.zeebe.replicas" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.orchestration.security.authentication.oidc.redirectUrl | toString) "http://localhost:8080")
      "oldName" "orchestration.security.authentication.oidc.redirectUrl" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.upgrade.allowPreReleaseImages)
      "oldName" "orchestration.upgrade.allowPreReleaseImages" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.orchestration.multitenancy.checks.enabled)
      "oldName" "orchestration.multitenancy.checks.enabled" "migration" $orchestrationExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not .Values.orchestration.multitenancy.api.enabled)
      "oldName" "orchestration.multitenancy.api.enabled" "migration" $orchestrationExtra) }}
  {{- end }}

  {{- if eq (include "camundaPlatform.connectorsEnabled" .) "true" }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (index .Values.connectors.logging.level "io.camunda.connector" | toString) "INFO")
      "oldName" "connectors.logging.level.io.camunda.connector" "migration" "connectors.extraConfiguration") }}
  {{- end }}

  {{- if eq (include "camundaPlatform.optimizeEnabled" .) "true" }}
    {{- $optimizeExtra := "optimize.extraConfiguration" }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.logLevel | toString) "info")
      "oldName" "optimize.logLevel" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.upgradeLogLevel | toString) "info")
      "oldName" "optimize.upgradeLogLevel" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.esLogLevel | toString) "warn")
      "oldName" "optimize.esLogLevel" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.profiles | toString) "ccsm")
      "oldName" "optimize.profiles" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.caches.cloudTenantAuthorizations.maxSize | toString) "10000")
      "oldName" "optimize.caches.cloudTenantAuthorizations.maxSize" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.caches.cloudTenantAuthorizations.minFetchIntervalSeconds | toString) "600000")
      "oldName" "optimize.caches.cloudTenantAuthorizations.minFetchIntervalSeconds" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.partitionCount | toString) "3")
      "oldName" "optimize.partitionCount" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.database.elasticsearch.prefix | toString) "zeebe-record")
      "oldName" "optimize.database.elasticsearch.prefix" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (.Values.optimize.database.opensearch.prefix | toString) "zeebe-record")
      "oldName" "optimize.database.opensearch.prefix" "migration" $optimizeExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (.Values.optimize.multitenancy.enabled)
      "oldName" "optimize.multitenancy.enabled" "migration" "global.multitenancy.enabled") }}
  {{- end }}

  {{- if eq (include "camundaHub.webModelerEnabled" .) "true" }}
    {{- $wm := include "camundaHub.values" . | fromYaml }}
    {{- $wmExtra := "webModeler.restapi.extraConfiguration" }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty $wm.restapi.mail.fromAddress))
      "oldName" "webModeler.restapi.mail.fromAddress" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne ($wm.restapi.mail.fromName | toString) "Camunda 8")
      "oldName" "webModeler.restapi.mail.fromName" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty $wm.restapi.mail.smtpHost))
      "oldName" "webModeler.restapi.mail.smtpHost" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty $wm.restapi.mail.smtpUser))
      "oldName" "webModeler.restapi.mail.smtpUser" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not $wm.restapi.mail.smtpTlsEnabled)
      "oldName" "webModeler.restapi.mail.smtpTlsEnabled" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne ($wm.restapi.mail.smtpPort | toString) "587")
      "oldName" "webModeler.restapi.mail.smtpPort" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (not (empty (index $wm.restapi.logging.level "io.camunda.modeler")))
      "oldName" "webModeler.restapi.logging.level.io.camunda.modeler" "migration" $wmExtra) }}
    {{ include "camundaPlatform.keyDeprecated" (dict
      "condition" (ne (index $wm.restapi.logging.level "io.grpc" | toString) "INFO")
      "oldName" "webModeler.restapi.logging.level.io.grpc" "migration" $wmExtra) }}
    {{- $wmEnvRenames := dict
      "RESTAPI_PUSHER_APP_ID" "CAMUNDA_HUB_PUSHER_APPID"
      "RESTAPI_PUSHER_KEY" "CAMUNDA_HUB_PUSHER_KEY"
      "RESTAPI_PUSHER_SECRET" "CAMUNDA_HUB_PUSHER_SECRET"
      "RESTAPI_MAIL_PASSWORD" "SPRING_MAIL_PASSWORD" }}
    {{- $wmMailSecretSet := eq (include "camundaPlatform.hasSecretConfig" (dict "config" $wm.restapi.mail)) "true" }}
    {{- range $wmEnv := $wm.restapi.env }}
      {{- $wmEnvNew := get $wmEnvRenames (toString $wmEnv.name) }}
      {{- if $wmEnvNew }}
        {{- $warningMessage := "" }}
        {{- if and (eq $wmEnvNew "SPRING_MAIL_PASSWORD") (not $wmMailSecretSet) }}
          {{- $warningMessage = printf "%s %s"
              "[camunda][warning]"
              (printf "restapi.env sets the deprecated %q. Rename it to %q; the legacy name will be removed in a future version." $wmEnv.name $wmEnvNew)
          -}}
        {{- else }}
          {{- $warningMessage = printf "%s %s %s"
              "[camunda][warning]"
              (printf "restapi.env sets %q, which is ignored because the chart now sets %q." $wmEnv.name $wmEnvNew)
              (printf "Rename the override to %q, otherwise the chart-managed value is used instead of yours." $wmEnvNew)
          -}}
        {{- end }}
        {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
      {{- end }}
    {{- end }}
  {{- end }}

  {{- $componentExtra := "the consuming component's extraConfiguration" }}
  {{ include "camundaPlatform.keyDeprecated" (dict
    "condition" (ne (.Values.global.config.requestBodySize | toString) "10MB")
    "oldName" "global.config.requestBodySize" "migration" $componentExtra) }}
  {{ include "camundaPlatform.keyDeprecated" (dict
    "condition" (ne (.Values.global.zeebeClusterName | toString) (printf "%s .Release.Name %s-zeebe" "{{" "}}"))
    "oldName" "global.zeebeClusterName" "migration" $componentExtra) }}
  {{ include "camundaPlatform.keyDeprecated" (dict
    "condition" (ne (.Values.global.documentStore.type.aws.storeId | toString) "AWS")
    "oldName" "global.documentStore.type.aws.storeId" "migration" $componentExtra) }}
  {{ include "camundaPlatform.keyDeprecated" (dict
    "condition" (ne (.Values.global.documentStore.type.gcp.storeId | toString) "GCP")
    "oldName" "global.documentStore.type.gcp.storeId" "migration" $componentExtra) }}
  {{ include "camundaPlatform.keyDeprecated" (dict
    "condition" (ne (.Values.global.documentStore.type.inmemory.storeId | toString) "INMEMORY")
    "oldName" "global.documentStore.type.inmemory.storeId" "migration" $componentExtra) }}

{{- end }}

{{/*
**************************************************************
Deprecation helpers.
**************************************************************
*/}}

{{/*
camundaPlatform.keyRenamed
Fail with message when the old values file key is used and show the new key.
Usage:
{{ include "camundaPlatform.keyRenamed" (dict
  "condition" (.Values.identity.keycloak)
  "oldName" "identity.keycloak"
  "newName" "identityKeycloak"
) }}
*/}}
{{- define "camundaPlatform.keyRenamed" }}
  {{- if .condition }}
    {{- $errorMessage := printf
        "[camunda][error] The Helm values file key changed from \"%s\" to \"%s\". %s %s"
        .oldName .newName
        "For more details, please check Camunda Helm chart documentation."
        "https://docs.camunda.io/docs/self-managed/deployment/helm/upgrade/"
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
{{- end -}}


{{/*
camundaPlatform.keyRemoved
Fail with message when the old values file key is used.
The optional "migration" names the replacement key(s) in the error message.
Usage:
{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (.Values.identity.keycloak)
  "oldName" "identity.keycloak"
  "migration" "identityKeycloak"
) }}
*/}}
{{- define "camundaPlatform.keyRemoved" }}
  {{- if .condition }}
    {{- $migration := "" -}}
    {{- if .migration -}}
      {{- $migration = printf " Configure this via \"%s\" instead." .migration -}}
    {{- end -}}
    {{- $errorMessage := printf
        "[camunda][error] The Helm values file key \"%s\" has been removed.%s %s %s"
        .oldName
        $migration
        "For more details, please check Camunda Helm chart documentation."
        "https://docs.camunda.io/docs/self-managed/deployment/helm/upgrade/"
    -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
  {{- end }}
{{- end -}}


{{/*
camundaPlatform.keyDeprecated
Emit a non-fatal DEPRECATION warning when a deprecated values file key is set.
Unlike camundaPlatform.keyRemoved/keyRenamed this does NOT fail; it returns a
warning string, so it must be called from within "camunda.constraints.warnings",
which surfaces on install/upgrade (NOTES.txt) and on the GitOps render path via the
"<release>-warnings" ConfigMap (templates/common/configmap-warnings.yaml). Per the Breaking Changes
& Deprecation Policy (docs/policies/breaking-changes.md): warn when the key is
set, name the replacement and the removal version.
Usage:
{{ include "camundaPlatform.keyDeprecated" (dict
  "condition" (ne (toString .Values.orchestration.logLevel) "info")
  "oldName" "orchestration.logLevel"
  "migration" "orchestration.extraConfiguration"
) }}
*/}}
{{- define "camundaPlatform.keyDeprecated" }}
  {{- if .condition }}
    {{- $warningMessage := printf
        "[camunda][warning] DEPRECATION: The Helm values file key \"%s\" is deprecated and will be removed in chart v17 (Camunda 8.12). %s %s"
        .oldName
        (printf "Configure this via \"%s\" instead." (.migration | default "the component's extraConfiguration"))
        (.url | default "https://docs.camunda.io/docs/self-managed/deployment/helm/upgrade/")
    -}}
    {{ printf "\n%s" $warningMessage | trimSuffix "\n" }}
  {{- end }}
{{- end -}}


{{/*
*******************************************************************************
Gateway namespace and createGatewayResource are mutually exclusive.
*******************************************************************************
*/}}
{{- if and .Values.global.gateway.enabled .Values.global.gateway.namespace .Values.global.gateway.createGatewayResource }}
  {{- $errorMessage := printf "[camunda][error] %s %s"
      "global.gateway.namespace and global.gateway.createGatewayResource=true cannot be set together."
      "When using a shared Gateway in another namespace, set \"global.gateway.createGatewayResource: false\"."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
{{- end }}

{{/*
*******************************************************************************
Combined web Ingress and Gateway API are mutually exclusive.
*******************************************************************************
*/}}
{{- if and .Values.global.gateway.enabled .Values.global.ingress.enabled }}
  {{- $errorMessage := printf "[camunda][error] %s %s"
      "Gateway API and combined web Ingress cannot both be enabled."
      "Set either \"global.gateway.enabled: true\" or \"global.ingress.enabled: true\", not both. Gateway web routing can still use a separate orchestration gRPC Ingress."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n"| fail }}
{{- end }}

{{/*
*******************************************************************************
Orchestration - Secret Store
*******************************************************************************
*/}}

{{- /* NOTE: an empty store when orchestration is disabled makes every check below
     unreachable, since they all derive from these two and $secretStoreAnnotations. */ -}}
{{- $secretStore := dict -}}
{{- $secretStoreIdentityAnnotations := "" -}}
{{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" -}}
  {{- $secretStore = .Values.orchestration.secretStore | default dict -}}
  {{- $secretStoreIdentityAnnotations = include "camundaPlatform.secretStore.serviceAccountAnnotations" . -}}
{{- end -}}
{{- if and $secretStoreIdentityAnnotations (hasKey (.Values.orchestration.podAnnotations | default dict) "checksum/secret-store-identity") -}}
  {{- fail "[camunda][error] orchestration.podAnnotations must not set the reserved 'checksum/secret-store-identity' annotation." -}}
{{- end -}}
{{- $secretStoreTenants := list (dict "label" "orchestration.secretStore" "providers" $secretStore) -}}
{{- range $tid, $providers := ($secretStore.physicalTenants | default dict) -}}
  {{- $secretStoreTenants = append $secretStoreTenants (dict "label" (printf "orchestration.secretStore.physicalTenants.%s" $tid) "providers" $providers) -}}
{{- end -}}
{{- $secretStoreRoleArns := list -}}
{{- $secretStoreGcpAccounts := list -}}
{{- $secretStoreFileMountPaths := dict -}}
{{- $secretStoreConfigured := false -}}
{{- $secretStoreProtectedPaths := list "/usr/local/bin/startup.sh" "/usr/local/camunda/config/application.yaml" "/usr/local/camunda/config/log4j2.xml" "/usr/local/camunda/certificates" "/usr/local/camunda/data" "/etc/camunda/tls" "/var/camunda/tls-truststore" "/var/secrets/gcp" "/var/run/secrets/eks.amazonaws.com/serviceaccount" "/var/run/secrets/tokens/gcp-ksa" "/exporters" "/tmp" -}}
{{- $secretStoreExternalPaths := list -}}
{{- $secretStoreDynamicPathError := "" -}}
{{- $secretStoreReservedVolumeNames := dict -}}
{{- range $volume := (.Values.orchestration.extraVolumes | default list) -}}
  {{- if $volume.name -}}
    {{- $_ := set $secretStoreReservedVolumeNames (toString $volume.name) true -}}
  {{- end -}}
{{- end -}}
{{- range $claim := (.Values.orchestration.extraVolumeClaimTemplates | default list) -}}
  {{- if (($claim.metadata) | default dict).name -}}
    {{- $_ := set $secretStoreReservedVolumeNames (toString $claim.metadata.name) true -}}
  {{- end -}}
{{- end -}}
{{- if .Values.global.documentStore.type.gcp.enabled -}}
  {{- $dynamicPath := toString .Values.global.documentStore.type.gcp.mountPath -}}
  {{- if or (and (ne $dynamicPath "/") (hasSuffix "/" $dynamicPath)) (contains "//" $dynamicPath) (contains "/./" (printf "%s/" $dynamicPath)) (contains "/../" (printf "%s/" $dynamicPath)) (hasSuffix "/." $dynamicPath) (hasSuffix "/.." $dynamicPath) -}}
    {{- $secretStoreDynamicPathError = "global.documentStore.type.gcp.mountPath" -}}
  {{- end -}}
  {{- $secretStoreProtectedPaths = append $secretStoreProtectedPaths $dynamicPath -}}
{{- end -}}
{{- range $mount := (.Values.orchestration.extraVolumeMounts | default list) -}}
  {{- if $mount.mountPath -}}
    {{- $dynamicPath := toString $mount.mountPath -}}
    {{- if or (and (ne $dynamicPath "/") (hasSuffix "/" $dynamicPath)) (contains "//" $dynamicPath) (contains "/./" (printf "%s/" $dynamicPath)) (contains "/../" (printf "%s/" $dynamicPath)) (hasSuffix "/." $dynamicPath) (hasSuffix "/.." $dynamicPath) -}}
      {{- $secretStoreDynamicPathError = "orchestration.extraVolumeMounts[].mountPath" -}}
    {{- end -}}
    {{- $secretStoreExternalPaths = append $secretStoreExternalPaths $dynamicPath -}}
  {{- end -}}
{{- end -}}
{{- range $extraConfig := (.Values.orchestration.extraConfiguration | default list) -}}
  {{- if $extraConfig.file -}}
    {{- $secretStoreProtectedPaths = append $secretStoreProtectedPaths (printf "/usr/local/camunda/config/%s" $extraConfig.file) -}}
  {{- end -}}
{{- end -}}
{{- $secretStoreFileEntries := list -}}
{{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" -}}
  {{- $secretStoreFileEntries = (fromYaml (include "camundaPlatform.secretStore._fileEntries" .)).entries -}}
{{- end -}}
{{- $secretStoreManagedPaths := dict -}}
{{- range $entry := $secretStoreFileEntries -}}
  {{- if $entry.secret -}}
    {{- $_ := set $secretStoreManagedPaths $entry.path $entry.secret -}}
  {{- end -}}
{{- end -}}
{{- range $entry := $secretStoreFileEntries -}}
  {{- $label := $entry.label -}}
  {{- $id := $entry.id -}}
  {{- $effectivePath := $entry.path -}}
  {{- if or (and (ne $effectivePath "/") (hasSuffix "/" $effectivePath)) (contains "//" $effectivePath) (contains "/./" (printf "%s/" $effectivePath)) (contains "/../" (printf "%s/" $effectivePath)) (hasSuffix "/." $effectivePath) (hasSuffix "/.." $effectivePath) -}}
    {{- fail (printf "[camunda][error] %s.file.%s.path must be canonical and must not contain a trailing slash, repeated separators, '.' or '..' path segments." $label $id) -}}
  {{- end -}}
  {{- $pathWithSlash := printf "%s/" (trimSuffix "/" $effectivePath) -}}
  {{- range $protectedPath := $secretStoreProtectedPaths -}}
    {{- $protectedWithSlash := printf "%s/" (trimSuffix "/" $protectedPath) -}}
    {{- if or (eq $effectivePath $protectedPath) (hasPrefix $pathWithSlash $protectedWithSlash) (hasPrefix $protectedWithSlash $pathWithSlash) -}}
      {{- fail (printf "[camunda][error] %s.file.%s.path '%s' conflicts with a required Orchestration volume mount." $label $id $effectivePath) -}}
    {{- end -}}
  {{- end -}}
  {{- if and (not $entry.secret) (hasKey $secretStoreManagedPaths $effectivePath) -}}
    {{- fail (printf "[camunda][error] %s.file.%s.path '%s' overlaps a chart-managed Secret mount." $label $id $effectivePath) -}}
  {{- end -}}
  {{- range $externalPath := $secretStoreExternalPaths -}}
    {{- $externalWithSlash := printf "%s/" (trimSuffix "/" $externalPath) -}}
    {{- $pathsOverlap := or (eq $effectivePath $externalPath) (hasPrefix $pathWithSlash $externalWithSlash) (hasPrefix $externalWithSlash $pathWithSlash) -}}
    {{- if or (and $entry.secret $pathsOverlap) (and (not $entry.secret) (ne $effectivePath $externalPath) (hasPrefix $pathWithSlash $externalWithSlash)) -}}
      {{- fail (printf "[camunda][error] %s.file.%s.path '%s' conflicts with orchestration.extraVolumeMounts." $label $id $effectivePath) -}}
    {{- end -}}
  {{- end -}}
  {{- if $entry.secret -}}
    {{- if hasKey $secretStoreReservedVolumeNames $entry.name -}}
      {{- fail (printf "[camunda][error] orchestration.secretStore generated volume name '%s' conflicts with orchestration.extraVolumes or orchestration.extraVolumeClaimTemplates." $entry.name) -}}
    {{- end -}}
    {{- if hasKey $secretStoreFileMountPaths $effectivePath -}}
      {{- if ne (index $secretStoreFileMountPaths $effectivePath) $entry.secret -}}
        {{- $errorMessage := printf "[camunda][error] orchestration.secretStore configures different Kubernetes Secrets at the same effective path '%s'. Each path must resolve to one Secret." $effectivePath -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end -}}
    {{- else -}}
      {{- $_ := set $secretStoreFileMountPaths $effectivePath $entry.secret -}}
    {{- end -}}
  {{- end -}}
{{- end -}}
{{- range $tenant := $secretStoreTenants -}}
  {{- $label := $tenant.label -}}
  {{- $providers := $tenant.providers -}}
  {{- $secretStoreCount := add (len ($providers.file | default dict)) (len ($providers.aws | default dict)) (len ($providers.gcp | default dict)) -}}
  {{- if gt $secretStoreCount 0 -}}
    {{- $secretStoreConfigured = true -}}
  {{- end -}}
  {{- if gt $secretStoreCount 1 -}}
    {{- $errorMessage := printf "[camunda][error] %s supports only one secret store at a time (across file, aws, and gcp), but multiple were configured. The Orchestration Cluster registers at most one secret store per physical tenant." $label -}}
    {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
  {{- end -}}
  {{- range $id, $cfg := ($providers.aws | default dict) -}}
    {{- if and (hasKey $cfg "roleArn") (eq (trim (toString $cfg.roleArn)) "") -}}
      {{- fail (printf "[camunda][error] %s.aws.%s.roleArn must not be blank when set." $label $id) -}}
    {{- end -}}
    {{- if $cfg.roleArn -}}
      {{- $secretStoreRoleArns = append $secretStoreRoleArns (toString $cfg.roleArn) -}}
    {{- end -}}
  {{- end -}}
  {{- range $id, $cfg := ($providers.gcp | default dict) -}}
    {{- range $field := (list "projectId" "endpoint" "gcpServiceAccount") -}}
      {{- if and (hasKey $cfg $field) (eq (trim (toString (index $cfg $field))) "") -}}
        {{- $errorMessage := printf "[camunda][error] %s.gcp.%s.%s must not be blank when set." $label $id $field -}}
        {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
      {{- end -}}
    {{- end -}}
    {{- $prefix := toString ($cfg.pathPrefix | default "") -}}
    {{- if and $prefix (not (regexMatch "^[a-zA-Z0-9_-]*$" $prefix)) -}}
      {{- $errorMessage := printf "[camunda][error] %s.gcp.%s.pathPrefix must contain only [a-zA-Z0-9_-] to form valid GCP secret ids, but was '%s'." $label $id $prefix -}}
      {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
    {{- end -}}
    {{- if $cfg.gcpServiceAccount -}}
      {{- $secretStoreGcpAccounts = append $secretStoreGcpAccounts (toString $cfg.gcpServiceAccount) -}}
    {{- end -}}
  {{- end -}}
{{- end -}}
{{- $secretStoreChartManagedMounts := gt (len $secretStoreFileMountPaths) 0 -}}
{{- if and $secretStoreChartManagedMounts $secretStoreDynamicPathError -}}
  {{- fail (printf "[camunda][error] %s must be canonical when orchestration.secretStore file mounts are configured." $secretStoreDynamicPathError) -}}
{{- end -}}
{{- if gt (len ($secretStoreRoleArns | uniq)) 1 -}}
  {{- $errorMessage := printf "[camunda][error] %s"
      "orchestration.secretStore configures multiple distinct aws.*.roleArn values, but the Orchestration ServiceAccount can carry only one eks.amazonaws.com/role-arn annotation. Use a single IAM role with access to all AWS secret stores."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
{{- end -}}
{{- if gt (len ($secretStoreGcpAccounts | uniq)) 1 -}}
  {{- $errorMessage := printf "[camunda][error] %s"
      "orchestration.secretStore configures multiple distinct gcp.*.gcpServiceAccount values, but the Orchestration ServiceAccount can carry only one iam.gke.io/gcp-service-account annotation. Use a single Google service account with access to all GCP secret stores."
  -}}
  {{ printf "\n%s" $errorMessage | trimSuffix "\n" | fail }}
{{- end -}}
{{- $secretStoreAnnotations := dict -}}
{{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" -}}
  {{- $secretStoreAnnotations = fromYaml (include "camundaPlatform.secretStore.serviceAccountAnnotations" .) -}}
{{- end -}}
{{- $secretStoreUserAnnotations := .Values.orchestration.serviceAccount.annotations | default dict -}}
{{- if and $secretStoreAnnotations (not .Values.orchestration.serviceAccount.enabled) -}}
  {{- fail "[camunda][error] orchestration.secretStore workload identity requires orchestration.serviceAccount.enabled=true so the chart can apply the required annotations." -}}
{{- end -}}
{{- range $key, $generatedValue := ($secretStoreAnnotations | default dict) -}}
  {{- $userValue := index $secretStoreUserAnnotations $key -}}
  {{- if and $userValue (ne (toString $userValue) (toString $generatedValue)) -}}
    {{- fail (printf "[camunda][error] orchestration.serviceAccount.annotations.%s conflicts with the identity configured by orchestration.secretStore." $key) -}}
  {{- end -}}
{{- end -}}
{{- if and $secretStoreConfigured .Values.orchestration.configuration -}}
  {{- fail "[camunda][error] orchestration.secretStore cannot be combined with orchestration.configuration because the custom application.yaml replaces the generated secret-store configuration. Configure camunda.secrets.* directly in orchestration.configuration instead." -}}
{{- end -}}
{{- $secretStoreExtraConfigArgs := dict "extraConfiguration" .Values.orchestration.extraConfiguration "path" (list "camunda" "secrets") -}}
{{- if and $secretStoreConfigured (or (eq (include "camundaPlatform.extraConfigHasPath" $secretStoreExtraConfigArgs) "true") (eq (include "camundaPlatform.extraConfigHasDottedPath" $secretStoreExtraConfigArgs) "true") (eq (include "camundaPlatform.extraConfigHasRawKeyPrefix" $secretStoreExtraConfigArgs) "true")) -}}
  {{- fail "[camunda][error] orchestration.secretStore cannot be combined with orchestration.extraConfiguration content that defines camunda.secrets. Remove the overlapping imported configuration or configure the complete secret store through orchestration.extraConfiguration instead." -}}
{{- end -}}
{{- if and $secretStoreAnnotations .Values.global.documentStore.type.aws.enabled (not .Values.global.documentStore.type.aws.irsa.enabled) (hasKey $secretStoreAnnotations "eks.amazonaws.com/role-arn") -}}
  {{- fail "[camunda][error] orchestration.secretStore AWS workload identity cannot be combined with static AWS document-store credentials because the AWS SDK credential chain selects environment credentials before IRSA." -}}
{{- end -}}
{{- if and $secretStoreAnnotations (eq (lower .Values.global.documentStore.activeStoreId) "gcp") (hasKey $secretStoreAnnotations "iam.gke.io/gcp-service-account") -}}
  {{- fail "[camunda][error] orchestration.secretStore GCP workload identity cannot be combined with GCP document-store credentials because GOOGLE_APPLICATION_CREDENTIALS takes precedence over Workload Identity." -}}
{{- end -}}
{{- $rootStoreType := "" -}}
{{- $rootStoreID := "" -}}
{{- range $type := (list "file" "aws" "gcp") -}}
  {{- range $id, $_ := (index $secretStore $type | default dict) -}}
    {{- $rootStoreType = $type -}}
    {{- $rootStoreID = $id -}}
  {{- end -}}
{{- end -}}
{{- if $rootStoreType -}}
  {{- range $tid, $providers := ($secretStore.physicalTenants | default dict) -}}
    {{- range $type := (list "file" "aws" "gcp") -}}
      {{- range $id, $_ := (index $providers $type | default dict) -}}
        {{- if or (ne $type $rootStoreType) (ne $id $rootStoreID) -}}
          {{- fail (printf "[camunda][error] orchestration.secretStore.physicalTenants.%s must override the inherited %s.%s store using the same provider and store id; physical-tenant overlays cannot remove root stores." $tid $rootStoreType $rootStoreID) -}}
        {{- end -}}
      {{- end -}}
    {{- end -}}
  {{- end -}}
{{- end -}}

{{/*
*******************************************************************************
Camunda 8.9 cycle deprecated keys.
*******************************************************************************
Fail with a message when old values syntax is used.
Chart Version: 14.0.0
*******************************************************************************
*/}}

{{/*
*******************************************************************************
Global
*******************************************************************************
*/}}

{{/*
- removed: global.secrets.autoGenerated
- removed: global.secrets.name
- removed: global.secrets.annotations
*/}}
{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (and .Values.global.secrets .Values.global.secrets.autoGenerated)
  "oldName" "global.secrets.autoGenerated"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (and .Values.global.secrets (hasKey .Values.global.secrets "name"))
  "oldName" "global.secrets.name"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (and .Values.global.secrets (hasKey .Values.global.secrets "annotations"))
  "oldName" "global.secrets.annotations"
) }}

{{/*
*******************************************************************************
Camunda 8.10 cycle deprecated keys.
*******************************************************************************
Keys deprecated during the 8.9 cycle, removed in the 8.10 chart.
Chart Version: 15.0.0
*******************************************************************************
*/}}

{{/*
*******************************************************************************
Global - Ingress
*******************************************************************************
*/}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.global.ingress "host")
  "oldName" "global.ingress.host"
) }}

{{/*
*******************************************************************************
Global - Identity Keycloak Auth
*******************************************************************************
*/}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.global.identity.keycloak.auth "existingSecret")
  "oldName" "global.identity.keycloak.auth.existingSecret"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.global.identity.keycloak.auth "existingSecretKey")
  "oldName" "global.identity.keycloak.auth.existingSecretKey"
) }}

{{/*
*******************************************************************************
Global - Elasticsearch / OpenSearch
*******************************************************************************
The whole global.elasticsearch / global.opensearch trees were removed in the
8.10 chart (deprecated during the 8.9 cycle, see docs/adr/0084). A single
root-level guard per tree subsumes the prior per-leaf guards.
*/}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.global "elasticsearch")
  "oldName" "global.elasticsearch"
  "migration" "optimize.database.elasticsearch.* (enabled, url, auth, tls.secret, prefix) for Optimize and orchestration.data.secondaryStorage.elasticsearch.* (or .type) for the Orchestration Cluster; clusterName has no replacement (app default is unchanged, set camunda.data.secondary-storage.elasticsearch.cluster-name via orchestration.extraConfiguration if needed); the JKS truststore password injection is removed, use global.tls.caBundle.secret (PEM) or the component's javaOpts"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.global "opensearch")
  "oldName" "global.opensearch"
  "migration" "optimize.database.opensearch.* (enabled, url, auth, tls.secret, prefix, aws.enabled) for Optimize and orchestration.data.secondaryStorage.opensearch.* (or .type) for the Orchestration Cluster; clusterName has no replacement (app default is unchanged, set camunda.data.secondary-storage.opensearch.cluster-name via orchestration.extraConfiguration if needed); the JKS truststore password injection is removed, use global.tls.caBundle.secret (PEM) or the component's javaOpts"
) }}

{{/*
*******************************************************************************
Orchestration
*******************************************************************************
*/}}

{{- if eq (include "camundaPlatform.orchestrationEnabled" .) "true" -}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.orchestration.profiles "identity")
  "oldName" "orchestration.profiles.identity"
) }}

{{- end }}

{{/*
*******************************************************************************
Web Modeler
*******************************************************************************
*/}}

{{- if eq (include "camundaHub.webModelerEnabled" .) "true" -}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values.webModeler.restapi.externalDatabase "user")
  "oldName" "webModeler.restapi.externalDatabase.user"
) }}

{{- end }}

{{/*
*******************************************************************************
Bundled Bitnami subcharts (removed in 8.10)
*******************************************************************************
*/}}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values "identityKeycloak")
  "oldName" "identityKeycloak"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values "identityPostgresql")
  "oldName" "identityPostgresql"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values "webModelerPostgresql")
  "oldName" "webModelerPostgresql"
) }}

{{ include "camundaPlatform.keyRemoved" (dict
  "condition" (hasKey .Values "elasticsearch")
  "oldName" "elasticsearch"
) }}
