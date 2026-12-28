# Changelog

## [15.5.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.5.1...camunda-platform-8.10-15.5.2) (2026-12-28)


### Dependencies

* update camunda-platform-images-8.10 (patch) ([#8384](https://github.com/camunda/camunda-platform-helm/issues/8384)) ([68536c4](https://github.com/camunda/camunda-platform-helm/commit/68536c406fc09973cadad823c1f9336cda7023ce))
* update camunda/optimize docker tag to v8.10.15 ([#8378](https://github.com/camunda/camunda-platform-helm/issues/8378)) ([a2f5c58](https://github.com/camunda/camunda-platform-helm/commit/a2f5c58e551cd12125b6e69d2b6ca5479bc0d535))

## [15.5.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.5.0...camunda-platform-8.10-15.5.1) (2026-12-23)


### Bug Fixes

* end Keycloak sessions on 8.10 orchestration logout; in split deployments upgrade Hub or allow /post-logout first ([#8163](https://github.com/camunda/camunda-platform-helm/issues/8163)) ([4e7c076](https://github.com/camunda/camunda-platform-helm/commit/4e7c076607ffc7ee06aaa0a6e33058e0e2198c03))
* keep the 8.10 connectors headless Service as ClusterIP when connectors.service.type changes ([#7751](https://github.com/camunda/camunda-platform-helm/issues/7751)) ([a95212d](https://github.com/camunda/camunda-platform-helm/commit/a95212d306f483baac5d7a312343fec8768e4476))


### Dependencies

* update camunda-platform-images-8.10 to v8.10.14 ([#8291](https://github.com/camunda/camunda-platform-helm/issues/8291)) ([22dc2a6](https://github.com/camunda/camunda-platform-helm/commit/22dc2a60c0fbc8e253ac3b709d919478b8b6872d))
* update camunda/identity docker tag to v8.10.9 ([#8285](https://github.com/camunda/camunda-platform-helm/issues/8285)) ([85ddf6d](https://github.com/camunda/camunda-platform-helm/commit/85ddf6db6053746bbdea1652836a70721ffd0708))

## [15.5.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.8...camunda-platform-8.10-15.5.0) (2026-12-18)


### Features

* **camunda-platform-8.10:** add opt-in PrometheusRule alerts, backport of [#8210](https://github.com/camunda/camunda-platform-helm/issues/8210) ([#8262](https://github.com/camunda/camunda-platform-helm/issues/8262)) ([2c4f02d](https://github.com/camunda/camunda-platform-helm/commit/2c4f02d4f6b199034b1ae238938c8d6f810179ed))


### Bug Fixes

* allow 8.10 and 8.11 topology audiences to equal their own client ID for non-Keycloak issuers ([#8158](https://github.com/camunda/camunda-platform-helm/issues/8158)) ([1d31851](https://github.com/camunda/camunda-platform-helm/commit/1d31851fc2db09f4717272ec25be7ee2efefe777))


### Dependencies

* update camunda/connectors-bundle docker tag to v8.10.12 ([#8247](https://github.com/camunda/camunda-platform-helm/issues/8247)) ([00a79f0](https://github.com/camunda/camunda-platform-helm/commit/00a79f04b894e31bfc1a23152b55709f283c1c93))
* update camunda/identity docker tag to v8.10.8 ([#8249](https://github.com/camunda/camunda-platform-helm/issues/8249)) ([a507c70](https://github.com/camunda/camunda-platform-helm/commit/a507c70e7816a14332b75ce2447c32cfd4f73623))

## [15.4.8](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.7...camunda-platform-8.10-15.4.8) (2026-12-16)


### Bug Fixes

* render Optimize client-id-claim on 8.10 so the public API accepts API clients ([#8085](https://github.com/camunda/camunda-platform-helm/issues/8085)) ([3bbb1cc](https://github.com/camunda/camunda-platform-helm/commit/3bbb1cc18fbf4f96b7c19a6fba3009c74e3d00fa))
* warn on unrecognized Hub cluster versions in 8.10 and 8.11 ([#8198](https://github.com/camunda/camunda-platform-helm/issues/8198)) ([b3a9c7a](https://github.com/camunda/camunda-platform-helm/commit/b3a9c7ac66dd091a8e0efd835e46aa0a4161c34f))


### Dependencies

* update camunda-platform-8.10 images (patch) ([#8069](https://github.com/camunda/camunda-platform-helm/issues/8069)) ([a1041b6](https://github.com/camunda/camunda-platform-helm/commit/a1041b60428e30f2101885f41c5a10fbd331e77f))
* update golang to v1.27.5 ([#8145](https://github.com/camunda/camunda-platform-helm/issues/8145)) ([01ebf1e](https://github.com/camunda/camunda-platform-helm/commit/01ebf1eade0bb9b386a6bf11c5dce8e692ef86e5))

## [15.4.7](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.6...camunda-platform-8.10-15.4.7) (2026-12-01)


### Dependencies

* update patch-grouped (patch) ([#8052](https://github.com/camunda/camunda-platform-helm/issues/8052)) ([9933b07](https://github.com/camunda/camunda-platform-helm/commit/9933b0767d85c4c9c941de1666da020f9b9f9e2d))

## [15.4.6](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.5...camunda-platform-8.10-15.4.6) (2026-11-27)


### Dependencies

* update camunda-platform-images (patch) ([#8036](https://github.com/camunda/camunda-platform-helm/issues/8036)) ([9f557f4](https://github.com/camunda/camunda-platform-helm/commit/9f557f418f47e72b550b554cfaaa5dd3e4bae16b))

## [15.4.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.4...camunda-platform-8.10-15.4.5) (2026-11-25)


### Dependencies

* update camunda-platform-images (patch) ([#8013](https://github.com/camunda/camunda-platform-helm/issues/8013)) ([733d956](https://github.com/camunda/camunda-platform-helm/commit/733d956eb3f99142637495a29dc6397f3d556933))
* update camunda-platform-images (patch) ([#8019](https://github.com/camunda/camunda-platform-helm/issues/8019)) ([eb0ad03](https://github.com/camunda/camunda-platform-helm/commit/eb0ad034ec7cb45bfe1a35de1f3ef311ca46cba5))
* update golang to v1.27.4 ([#7923](https://github.com/camunda/camunda-platform-helm/issues/7923)) ([856feb8](https://github.com/camunda/camunda-platform-helm/commit/856feb8927a4ae1680c0014adbf10102c09cd204))

## [15.4.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.3...camunda-platform-8.10-15.4.4) (2026-11-24)


### Dependencies

* sync 8.7 image tags with the released 12.14.4 chart ([#7975](https://github.com/camunda/camunda-platform-helm/issues/7975)) ([dfe8375](https://github.com/camunda/camunda-platform-helm/commit/dfe8375113be1777b8a2c725bf0f4e458d804e0d))
* update camunda-platform-images (patch) ([#7957](https://github.com/camunda/camunda-platform-helm/issues/7957)) ([b9a82fd](https://github.com/camunda/camunda-platform-helm/commit/b9a82fd8725e98e561b8d712f684ba5acd95b33c))
* update camunda-platform-images (patch) ([#7998](https://github.com/camunda/camunda-platform-helm/issues/7998)) ([1e78d6c](https://github.com/camunda/camunda-platform-helm/commit/1e78d6c622d211863f9d72fa1754a0073eb5733a))
* update camunda-platform-images (patch) ([#8003](https://github.com/camunda/camunda-platform-helm/issues/8003)) ([ba73670](https://github.com/camunda/camunda-platform-helm/commit/ba73670536d764f35a009ad45d2d3ec145ccc9ef))
* update patch-grouped (patch) ([#7820](https://github.com/camunda/camunda-platform-helm/issues/7820)) ([61002c6](https://github.com/camunda/camunda-platform-helm/commit/61002c6000b144199bb0179def746c3c6aceb2b3))

## [15.4.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.2...camunda-platform-8.10-15.4.3) (2026-11-19)


### Bug Fixes

* **8.10,8.11:** skip the gRPC upstream TLS ingress-nginx warning on openshift-default [ready] ([#7823](https://github.com/camunda/camunda-platform-helm/issues/7823)) ([c974fde](https://github.com/camunda/camunda-platform-helm/commit/c974fde29c74a67ffe36fc899af237fd9ea60392))
* apply global pullPolicy to optimize migration init container ([#7882](https://github.com/camunda/camunda-platform-helm/issues/7882)) ([42b9ab1](https://github.com/camunda/camunda-platform-helm/commit/42b9ab159aa6b4720a0be521180c6b863fab5c5c))


### Documentation

* correct the legacy exporter removal procedure in the chart READMEs ([#7900](https://github.com/camunda/camunda-platform-helm/issues/7900)) ([fcfe3f1](https://github.com/camunda/camunda-platform-helm/commit/fcfe3f1a98ea84bb837a6524c97789c7bcd8ef68))


### Dependencies

* update camunda-platform-images (patch) ([#7878](https://github.com/camunda/camunda-platform-helm/issues/7878)) ([2e321fc](https://github.com/camunda/camunda-platform-helm/commit/2e321fc24f0bdfc97d5252ba13053dbcff8f49c3))
* update camunda-platform-images (patch) ([#7948](https://github.com/camunda/camunda-platform-helm/issues/7948)) ([24c3363](https://github.com/camunda/camunda-platform-helm/commit/24c33630ca87012318741b003168dcddf4520d8e))
* update camunda-platform-images (patch) ([#7955](https://github.com/camunda/camunda-platform-helm/issues/7955)) ([ed88ff2](https://github.com/camunda/camunda-platform-helm/commit/ed88ff2c9c084f0c192f07eda5781fc086c16016))

## [15.4.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.1...camunda-platform-8.10-15.4.2) (2026-11-06)


### Dependencies

* update camunda-platform-images (patch) ([#7842](https://github.com/camunda/camunda-platform-helm/issues/7842)) ([3757c4b](https://github.com/camunda/camunda-platform-helm/commit/3757c4b0eac53daa29e198b5b26bef7e5975b7b9))
* update camunda-platform-images (patch) ([#7856](https://github.com/camunda/camunda-platform-helm/issues/7856)) ([e769321](https://github.com/camunda/camunda-platform-helm/commit/e76932181ce7b858208843eddceb1d11674316a5))
* update camunda-platform-images (patch) ([#7865](https://github.com/camunda/camunda-platform-helm/issues/7865)) ([839db2b](https://github.com/camunda/camunda-platform-helm/commit/839db2b945f746c45328a2ad104c2d3d485a99e5))

## [15.4.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.4.0...camunda-platform-8.10-15.4.1) (2026-11-03)


### Bug Fixes

* **8.9,8.10,8.11:** omit empty elasticsearch username from optimize environment-config [ready] ([#7824](https://github.com/camunda/camunda-platform-helm/issues/7824)) ([75bc0aa](https://github.com/camunda/camunda-platform-helm/commit/75bc0aa0b2fffd597f3594686aec97af1b82de0d))
* render 8.10 and 8.11 RDBMS connection from storage type and warn without a JDBC URL ([#7524](https://github.com/camunda/camunda-platform-helm/issues/7524)) ([a0558dc](https://github.com/camunda/camunda-platform-helm/commit/a0558dc98e462e68e79ea59f156c4a266cb44bf8))


### Documentation

* clarify Camunda Hub auth override descriptions in 8.10 and 8.11 ([#7746](https://github.com/camunda/camunda-platform-helm/issues/7746)) ([dfb2e26](https://github.com/camunda/camunda-platform-helm/commit/dfb2e26de593d4a0aab298e712a4c1d0888ebb2a))


### Dependencies

* update camunda-platform-images (patch) ([#7821](https://github.com/camunda/camunda-platform-helm/issues/7821)) ([d97bfda](https://github.com/camunda/camunda-platform-helm/commit/d97bfda0bc5535223b9380c91015aa6ff9bb21fc))
* update camunda-platform-images (patch) ([#7825](https://github.com/camunda/camunda-platform-helm/issues/7825)) ([9948c84](https://github.com/camunda/camunda-platform-helm/commit/9948c84cfab87e9215abe00e7f1fc8de4d73bde8))
* update camunda-platform-images (patch) ([#7827](https://github.com/camunda/camunda-platform-helm/issues/7827)) ([ae76d29](https://github.com/camunda/camunda-platform-helm/commit/ae76d29dc339dfc09ca3a0a36b41117fdcf42442))
* update camunda/identity docker tag to v8.10.3 ([#7818](https://github.com/camunda/camunda-platform-helm/issues/7818)) ([b251461](https://github.com/camunda/camunda-platform-helm/commit/b25146105a77f47003e345b709aed2bac2e5b9a7))
* update patch-updates (patch) ([#7741](https://github.com/camunda/camunda-platform-helm/issues/7741)) ([88751e0](https://github.com/camunda/camunda-platform-helm/commit/88751e060db7fa33fd818aff602b5d2d8a379a68))
* upgrade golang version to 1.27.3 ([#7675](https://github.com/camunda/camunda-platform-helm/issues/7675)) ([89ecc30](https://github.com/camunda/camunda-platform-helm/commit/89ecc30da8aed16f5ea7813308dc3f698d6ef35d))


### Refactors

* bound 8.10 warning helpers and reuse TLS scanning ([#7757](https://github.com/camunda/camunda-platform-helm/issues/7757)) ([def2139](https://github.com/camunda/camunda-platform-helm/commit/def2139ebb2d1073948d88e4a0bd9db83bb92ad1))

## [15.4.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.3.0...camunda-platform-8.10-15.4.0) (2026-10-27)


### ⚠ BREAKING CHANGES

* render no 8.10 or 8.11 Elasticsearch or OpenSearch URL when none is configured ([#7527](https://github.com/camunda/camunda-platform-helm/issues/7527))

### Bug Fixes

* align nginx compatibility shim removal target with the deprecation policy ([#7616](https://github.com/camunda/camunda-platform-helm/issues/7616)) ([8353eb1](https://github.com/camunda/camunda-platform-helm/commit/8353eb106afe8ab1402fa0d34b9bce6377ea78f6))
* reject empty Camunda Hub image tags in the 8.10 and 8.11 schemas ([#7534](https://github.com/camunda/camunda-platform-helm/issues/7534)) ([c0103f4](https://github.com/camunda/camunda-platform-helm/commit/c0103f44e9489ec4ab6396772f4a8ebc78c98c6e))
* render no 8.10 or 8.11 Elasticsearch or OpenSearch URL when none is configured ([#7527](https://github.com/camunda/camunda-platform-helm/issues/7527)) ([87d1bdf](https://github.com/camunda/camunda-platform-helm/commit/87d1bdf76af291f7585cd52c85f85c5992bb4151))


### Dependencies

* update camunda-platform-images (patch) ([#7680](https://github.com/camunda/camunda-platform-helm/issues/7680)) ([3262615](https://github.com/camunda/camunda-platform-helm/commit/3262615583c1db30345d8ade9d7a9c7f7727537b))
* update camunda-platform-images to v8.10.7 ([#7739](https://github.com/camunda/camunda-platform-helm/issues/7739)) ([3fea4c8](https://github.com/camunda/camunda-platform-helm/commit/3fea4c8365b8f0945628b2045bdd3f2b3f30d2b8))
* update patch-updates (patch) ([#7727](https://github.com/camunda/camunda-platform-helm/issues/7727)) ([0cd2b5f](https://github.com/camunda/camunda-platform-helm/commit/0cd2b5fe26f158b0c919b538ba6dc1d637656487))
* update patch-updates (patch) ([#7741](https://github.com/camunda/camunda-platform-helm/issues/7741)) ([88751e0](https://github.com/camunda/camunda-platform-helm/commit/88751e060db7fa33fd818aff602b5d2d8a379a68))

## [15.3.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.2.0...camunda-platform-8.10-15.3.0) (2026-10-23)


### Features

* add quick install values with embedded H2 [ready] ([#7641](https://github.com/camunda/camunda-platform-helm/issues/7641)) ([6329edc](https://github.com/camunda/camunda-platform-helm/commit/6329edceaf52c000f4f4a5c3ee4a339cc1a823df))


### Bug Fixes

* name chart v17 for Camunda 8.12 as the strict-values default in the unknown-key warnings [ready] ([#7617](https://github.com/camunda/camunda-platform-helm/issues/7617)) ([5b18b04](https://github.com/camunda/camunda-platform-helm/commit/5b18b04a4a4e54528947536f8d1aa1d5bc1c6cd8))


### Dependencies

* update camunda-platform-images (patch) ([#7670](https://github.com/camunda/camunda-platform-helm/issues/7670)) ([5180eae](https://github.com/camunda/camunda-platform-helm/commit/5180eae12ed196054950c0b3ff704fce37ad9ab4))
* update patch-updates (patch) ([#7618](https://github.com/camunda/camunda-platform-helm/issues/7618)) ([c565042](https://github.com/camunda/camunda-platform-helm/commit/c56504296275003045f3a448bde080eedcde2d3d))
* update patch-updates (patch) ([#7671](https://github.com/camunda/camunda-platform-helm/issues/7671)) ([922bc3e](https://github.com/camunda/camunda-platform-helm/commit/922bc3e8618f76d0b29a32af0c8fe5cccc382ac0))

## [15.2.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.1.1...camunda-platform-8.10-15.2.0) (2026-10-20)


### Features

* create the Camunda 8.11 Helm chart line as 16.0.0-alpha0 ([#7546](https://github.com/camunda/camunda-platform-helm/issues/7546)) ([3e6a6a5](https://github.com/camunda/camunda-platform-helm/commit/3e6a6a5fc9fd20c795e3ef439a8704a3072b2321))


### Bug Fixes

* **8.10:** keep Gateway API redirects on HTTPS for bare Web Modeler, Orchestration and Optimize paths ([#7563](https://github.com/camunda/camunda-platform-helm/issues/7563)) ([98f03d3](https://github.com/camunda/camunda-platform-helm/commit/98f03d30eaaaf9caee50988e2089565423b65457))
* align 8.10 and 8.11 deprecation removal targets and policy docs with the Camunda 8 non-public API policy ([#7545](https://github.com/camunda/camunda-platform-helm/issues/7545)) ([e45e611](https://github.com/camunda/camunda-platform-helm/commit/e45e61195082b15e189a04d9184a29ba5376abc5))
* deprecate global.image tag and repository in the 8.10 chart [ready] ([#7533](https://github.com/camunda/camunda-platform-helm/issues/7533)) ([cc7ab60](https://github.com/camunda/camunda-platform-helm/commit/cc7ab60e851c920540e22d38d6a74d0cefc01782))
* honor env replication factor override in dual-region warning ([#7556](https://github.com/camunda/camunda-platform-helm/issues/7556)) ([2235e7a](https://github.com/camunda/camunda-platform-helm/commit/2235e7a46cec5ddd13d23a8d8d8e1f68773ca845))
* render the Identity and Optimize ServiceMonitors only when their component is deployed ([#7555](https://github.com/camunda/camunda-platform-helm/issues/7555)) ([dd60ab1](https://github.com/camunda/camunda-platform-helm/commit/dd60ab1650db0bd378883f4f3f92a7474ca7f490))
* warn when 8.10 and 8.11 Management Identity uses Keycloak without a Keycloak URL ([#7525](https://github.com/camunda/camunda-platform-helm/issues/7525)) ([c8f01b5](https://github.com/camunda/camunda-platform-helm/commit/c8f01b5e4358246c6d350d7496666bdff62bc5bb))
* warn when global.noSecondaryStorage conflicts with orchestration secondary storage type ([#7512](https://github.com/camunda/camunda-platform-helm/issues/7512)) ([8de458a](https://github.com/camunda/camunda-platform-helm/commit/8de458a8fe69fe7560aac5a60fbb26c7864a77e1))


### Dependencies

* update patch-updates (patch) ([#7561](https://github.com/camunda/camunda-platform-helm/issues/7561)) ([7708f81](https://github.com/camunda/camunda-platform-helm/commit/7708f81a1ec92e2e442b3c000a6219b48252baa3))

## [15.1.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.1.0...camunda-platform-8.10-15.1.1) (2026-10-14)


### Dependencies

* update camunda-platform-images (patch) ([#7520](https://github.com/camunda/camunda-platform-helm/issues/7520)) ([cc9bf01](https://github.com/camunda/camunda-platform-helm/commit/cc9bf0141756c408ebed655276447845ecc13bab))
* update patch-updates (patch) ([#7521](https://github.com/camunda/camunda-platform-helm/issues/7521)) ([b311bbe](https://github.com/camunda/camunda-platform-helm/commit/b311bbe5c073e7d87146a22c162411ba37e07aaa))

## [15.1.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0...camunda-platform-8.10-15.1.0) (2026-10-12)


### Features

* warn on unknown values keys in the 8.10 chart ([#7493](https://github.com/camunda/camunda-platform-helm/issues/7493)) ([32c6c9e](https://github.com/camunda/camunda-platform-helm/commit/32c6c9ea1c1d491623be9ddc3b0c64b1dfee89fa))


### Bug Fixes

* validate Web Modeler image tags, the Identity realm id, and the Connectors audience override ([#7492](https://github.com/camunda/camunda-platform-helm/issues/7492)) ([ab90f14](https://github.com/camunda/camunda-platform-helm/commit/ab90f149f1c634aadd5d50b9edaae14538693938))
* render the Hub username claim under camunda.identity ([#7500](https://github.com/camunda/camunda-platform-helm/issues/7500)) ([a1d8bfa](https://github.com/camunda/camunda-platform-helm/commit/a1d8bfa7d11c386c5643e4c9cb12389d1797bd7a))
* warn when orchestration OIDC endpoints are not absolute URLs ([#7501](https://github.com/camunda/camunda-platform-helm/issues/7501)) ([1d28c06](https://github.com/camunda/camunda-platform-helm/commit/1d28c0676134aa414bef41d57c4323c311adced6))
* warn when the dual-region replication factor is not 4 ([#7506](https://github.com/camunda/camunda-platform-helm/issues/7506)) ([58ac756](https://github.com/camunda/camunda-platform-helm/commit/58ac756f862d66946e1ba104350e668eaf0ff2f5))


### Documentation

* mark defaultRoles.&lt;role&gt;.mappingRules as deprecated in 8.10 values reference ([#7446](https://github.com/camunda/camunda-platform-helm/issues/7446)) ([7d7cce2](https://github.com/camunda/camunda-platform-helm/commit/7d7cce2d00a73dce6c59a2314bbbe456010d94ad))


### Dependencies

* update camunda-platform-images (patch) ([#7421](https://github.com/camunda/camunda-platform-helm/issues/7421)) ([a5ee96e](https://github.com/camunda/camunda-platform-helm/commit/a5ee96e435b83c3964552d94788fe1765e152b5a))
* update patch-updates (patch) ([#7518](https://github.com/camunda/camunda-platform-helm/issues/7518)) ([568a320](https://github.com/camunda/camunda-platform-helm/commit/568a320b1aeb087bbf9fb17b3d2125fc4b89c69c))

## [15.0.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha5...camunda-platform-8.10-15.0.0) (2026-10-08)


### ⚠ BREAKING CHANGES

* **8.10:** disable Identity service account token automount by default ([#7293](https://github.com/camunda/camunda-platform-helm/issues/7293))
* **8.10:** rename orchestration.multiregion to orchestration.partitioning ([#7179](https://github.com/camunda/camunda-platform-helm/issues/7179))

### Features

* **8.10:** [HUBPT 1/4] render physical tenants in Hub inventory ([#7266](https://github.com/camunda/camunda-platform-helm/issues/7266)) ([83ae8d3](https://github.com/camunda/camunda-platform-helm/commit/83ae8d35bdc9fb4609bbc407ea2dbacb6a4de4db))
* **8.10:** add an optimize release role that owns its OIDC identity ([#6884](https://github.com/camunda/camunda-platform-helm/issues/6884)) ([7616b47](https://github.com/camunda/camunda-platform-helm/commit/7616b472071a8b64f339ec9f31a95def417bb17c))
* **8.10:** deprecate the ingress-nginx annotation defaults behind a compat flag [ready] ([#7145](https://github.com/camunda/camunda-platform-helm/issues/7145)) ([e17365c](https://github.com/camunda/camunda-platform-helm/commit/e17365c0d145baf67fcc1274a94ceaea125499da))
* **8.10:** fail fast when Physical Tenants are declared without OIDC or a pinned issuer ([#6889](https://github.com/camunda/camunda-platform-helm/issues/6889)) ([f76bad0](https://github.com/camunda/camunda-platform-helm/commit/f76bad0753ababd8d3d77ba78efd8b96afe46ca0))
* **8.10:** first-class TLS for Optimize ([#6426](https://github.com/camunda/camunda-platform-helm/issues/6426)) ([c9415e8](https://github.com/camunda/camunda-platform-helm/commit/c9415e8224078eb015929f4548c76524e2281972))
* **8.10:** give each Physical Tenant's Optimize its own client and audience ([#7095](https://github.com/camunda/camunda-platform-helm/issues/7095)) ([93c2118](https://github.com/camunda/camunda-platform-helm/commit/93c2118f74c437a673cb6325097fa9112946c9c6))
* **8.10:** name the legacy exporter index prefix after the exporter ([#7096](https://github.com/camunda/camunda-platform-helm/issues/7096)) ([72445a4](https://github.com/camunda/camunda-platform-helm/commit/72445a4cba3989c573629d8a47861e95dd675ca3))
* **8.10:** support migration to zone-aware orchestration [ready] ([#7049](https://github.com/camunda/camunda-platform-helm/issues/7049)) ([c5265cd](https://github.com/camunda/camunda-platform-helm/commit/c5265cdcc214b9d4bf8b2e418cab1d9019524dd3))
* **8.10:** support orchestration topology without Management Identity ([#7147](https://github.com/camunda/camunda-platform-helm/issues/7147)) ([e693b75](https://github.com/camunda/camunda-platform-helm/commit/e693b75ba26856993d8307cf567a849679fbc731))
* **8.7:** support orchestration releases managed by Camunda Hub ([#7011](https://github.com/camunda/camunda-platform-helm/issues/7011)) ([a332efd](https://github.com/camunda/camunda-platform-helm/commit/a332efdb93e1a36260783ce76c2fbdafa0d8546b))
* **8.8,8.9,8.10:** document and validate ReadWriteOncePod for broker PVCs ([#7022](https://github.com/camunda/camunda-platform-helm/issues/7022)) ([d7b679a](https://github.com/camunda/camunda-platform-helm/commit/d7b679ada3a54d1bc1d02a40ff57b75be32584d8))
* **8.8:** support orchestration releases managed by Camunda Hub ([#7010](https://github.com/camunda/camunda-platform-helm/issues/7010)) ([b3dc527](https://github.com/camunda/camunda-platform-helm/commit/b3dc52785559149e974fefd76232a4e781f5b9c8))
* **8.9:** support orchestration releases managed by Camunda Hub ([#7009](https://github.com/camunda/camunda-platform-helm/issues/7009)) ([1a705bd](https://github.com/camunda/camunda-platform-helm/commit/1a705bdfd4ad3674b95535964feddcb2fc331678))
* support Helm v3 CLI in 8.10 with a Helm v3 end-of-life warning ([#7351](https://github.com/camunda/camunda-platform-helm/issues/7351)) ([59462dc](https://github.com/camunda/camunda-platform-helm/commit/59462dc1806d78ba6859778feb8f01493f17945a))
* support physical tenants in restore app execution ([#7181](https://github.com/camunda/camunda-platform-helm/issues/7181)) ([3d979f3](https://github.com/camunda/camunda-platform-helm/commit/3d979f38b5a3dd2e20b09b1dca8d21db498d0608))
* zone-aware multi-region orchestration mode, with broker node IDs [ready] ([#6949](https://github.com/camunda/camunda-platform-helm/issues/6949)) ([e3d2a72](https://github.com/camunda/camunda-platform-helm/commit/e3d2a7271b113dbca6f179e3c4bb486bde828451))


### Bug Fixes

* **8.10:** align every image default on 8.10.0-alpha5 and unfreeze Renovate tracking ([#7143](https://github.com/camunda/camunda-platform-helm/issues/7143)) ([4d8cb80](https://github.com/camunda/camunda-platform-helm/commit/4d8cb8005b43ef693f887be6cdfe3e1a7ece1218))
* **8.10:** align Hub constraints with merged values ([#7249](https://github.com/camunda/camunda-platform-helm/issues/7249)) ([22e87ce](https://github.com/camunda/camunda-platform-helm/commit/22e87cee941c3c33438218ae3b3ab13688b11eca))
* **8.10:** always render the cluster-ping role in the webmodeler preset ([#7123](https://github.com/camunda/camunda-platform-helm/issues/7123)) ([c1e23af](https://github.com/camunda/camunda-platform-helm/commit/c1e23af3999856e83d28508d952d55eb4202df31))
* **8.10:** disable Identity service account token automount by default ([#7293](https://github.com/camunda/camunda-platform-helm/issues/7293)) ([6a58bd8](https://github.com/camunda/camunda-platform-helm/commit/6a58bd856f1476d58c27c6f7c2b86bc9e306ff78))
* **8.10:** fail when the round-robin cluster size is not a multiple of the zone count ([#7444](https://github.com/camunda/camunda-platform-helm/issues/7444)) ([bc61e58](https://github.com/camunda/camunda-platform-helm/commit/bc61e58d75c1e2bc37ec22dbf685b5e1e9e59474))
* **8.10:** list only identity in hub management cluster and rename it to Management Identity ([#7305](https://github.com/camunda/camunda-platform-helm/issues/7305)) ([a20f1fb](https://github.com/camunda/camunda-platform-helm/commit/a20f1fb0ee7c81338d958ffacd1924efc5b04b6a))
* **8.10:** point the Hub's Optimize inventory at the release that serves it ([#7204](https://github.com/camunda/camunda-platform-helm/issues/7204)) ([fa948ab](https://github.com/camunda/camunda-platform-helm/commit/fa948ab01109a80d84b475fb8c63bd7e9059806c))
* **8.10:** point the install notes at the 8.9 to 8.10 upgrade guide and drop alpha wording ([#7406](https://github.com/camunda/camunda-platform-helm/issues/7406)) ([818a122](https://github.com/camunda/camunda-platform-helm/commit/818a122b1f17a0c7c4407cf75d110b70fa50012e))
* **8.10:** qualify the Contour gRPC annotation by upstream TLS state [ready] ([#7276](https://github.com/camunda/camunda-platform-helm/issues/7276)) ([116e2af](https://github.com/camunda/camunda-platform-helm/commit/116e2af961303924a74b279ebb28178d2744f697))
* **8.10:** render the unified cluster keys and stop prescribing an in-cluster DNS form for contact points [ready] ([#7300](https://github.com/camunda/camunda-platform-helm/issues/7300)) ([1d02618](https://github.com/camunda/camunda-platform-helm/commit/1d0261897ce3a09f1851fc2556c3ad83044f254b))
* **8.10:** render the unified exporter class name so extraConfiguration exporter overrides merge ([#7113](https://github.com/camunda/camunda-platform-helm/issues/7113)) ([001b687](https://github.com/camunda/camunda-platform-helm/commit/001b6874439e1823bb942e0fedc4c677078a55cf))
* **8.10:** suppress configured contact-point warnings [ready] ([#7376](https://github.com/camunda/camunda-platform-helm/issues/7376)) ([081d199](https://github.com/camunda/camunda-platform-helm/commit/081d199e2a7c2f9f6c9c308bc4849d6db0532941))
* allow every physical tenant's login callback on the topology orchestration client ([#7429](https://github.com/camunda/camunda-platform-helm/issues/7429)) ([96a516b](https://github.com/camunda/camunda-platform-helm/commit/96a516b958832dd0dacafaa3a5d407048a93fa14))
* allow overriding external ingress protocol ([#7109](https://github.com/camunda/camunda-platform-helm/issues/7109)) ([f83aec3](https://github.com/camunda/camunda-platform-helm/commit/f83aec30d5d5a06d3d40b459b6c81a3483da6a47))
* bind Azure document store secrets on 8.9 ([#7175](https://github.com/camunda/camunda-platform-helm/issues/7175)) ([9991a42](https://github.com/camunda/camunda-platform-helm/commit/9991a42a9da6b0ba6ba7f57070eae9716571c742))
* deprecate defaultRoles admin and connectors mappingRules in 8.10 ([#7373](https://github.com/camunda/camunda-platform-helm/issues/7373)) ([6e1d5f7](https://github.com/camunda/camunda-platform-helm/commit/6e1d5f723ccad0107050c9777b91774ad112d476))
* documentStore cloud credentials misuse ([#7200](https://github.com/camunda/camunda-platform-helm/issues/7200)) ([ff896bf](https://github.com/camunda/camunda-platform-helm/commit/ff896bfe04d34f1f8e5896e1dbdd8dce4724f734))
* exempt orchestration.partitionCount/replicationFactor from v16 removal ([#7195](https://github.com/camunda/camunda-platform-helm/issues/7195)) ([82fc625](https://github.com/camunda/camunda-platform-helm/commit/82fc6251e703e5d9dcc7deba3969a53920c213b9))
* honor public ingress ports in generated URLs ([#7299](https://github.com/camunda/camunda-platform-helm/issues/7299)) ([e8017b5](https://github.com/camunda/camunda-platform-helm/commit/e8017b51a613a0830697c50df0d61f127c2fcf09))
* only add Web Modeler / Camunda Hub audience if enabled ([#7289](https://github.com/camunda/camunda-platform-helm/issues/7289)) ([27f4b53](https://github.com/camunda/camunda-platform-helm/commit/27f4b5367dbeeb00f15c716170e91e5be3419667))
* rename the Identity container from camunda-platform to identity in 8.10 ([#7454](https://github.com/camunda/camunda-platform-helm/issues/7454)) ([3ed0310](https://github.com/camunda/camunda-platform-helm/commit/3ed0310312dc81fdc1bd942ca67ac79a3ec16e23))
* stop management identity from provisioning disabled components ([#7051](https://github.com/camunda/camunda-platform-helm/issues/7051)) ([bf72b13](https://github.com/camunda/camunda-platform-helm/commit/bf72b1357f43b12f36159d9a05c2623caf5235da))
* use the image tag for app.kubernetes.io/version when an image digest is set ([#7447](https://github.com/camunda/camunda-platform-helm/issues/7447)) ([56f1be3](https://github.com/camunda/camunda-platform-helm/commit/56f1be3ee033bc4bda53dd69a1e6680b9c9b2fe1))
* use the public Gateway origin for Identity URLs ([#7423](https://github.com/camunda/camunda-platform-helm/issues/7423)) ([4f09a8a](https://github.com/camunda/camunda-platform-helm/commit/4f09a8aeaa578f320da18c24010218e0baf1b2d4))
* warn or fail on Web Modeler restapi Recreate without existingClaim ([#7459](https://github.com/camunda/camunda-platform-helm/issues/7459)) ([4f62cdb](https://github.com/camunda/camunda-platform-helm/commit/4f62cdb09ec84701ab083acde148a6518bd1740e))
* warn when shared authentication issuer is unresolved ([#7482](https://github.com/camunda/camunda-platform-helm/issues/7482)) ([9b681ad](https://github.com/camunda/camunda-platform-helm/commit/9b681ade84588b5c5abc6d162112eafd900de5ae))


### Documentation

* **8.10:** point camundaHub users at the webModeler parameter tables ([#7317](https://github.com/camunda/camunda-platform-helm/issues/7317)) ([57d3c89](https://github.com/camunda/camunda-platform-helm/commit/57d3c899fa6dce7cf12496415e4c6793adbf127d))
* correct 8.10 dependency documentation ([#7202](https://github.com/camunda/camunda-platform-helm/issues/7202)) ([c461395](https://github.com/camunda/camunda-platform-helm/commit/c4613951f1b7a2a7e1cce74dd4a35b1596b51c93))
* document that the orchestration usernameClaim also sets the Web Modeler claim ([#7455](https://github.com/camunda/camunda-platform-helm/issues/7455)) ([13f4037](https://github.com/camunda/camunda-platform-helm/commit/13f40374957df9b8d834fa34af8ab57a3ab7a796))
* restore the 8.10 deprecation notices and re-declare exporters.zeebe.replicas ([#7085](https://github.com/camunda/camunda-platform-helm/issues/7085)) ([2aae4eb](https://github.com/camunda/camunda-platform-helm/commit/2aae4ebbf7ac34441fada6484d54c06a26d62de4))
* use management plane instead of Hub plane and Management Cluster ([#7476](https://github.com/camunda/camunda-platform-helm/issues/7476)) ([2c51218](https://github.com/camunda/camunda-platform-helm/commit/2c512185a04f5321c435b6b2297d3461189aee1b))


### Dependencies

* update camunda-platform-digests ([#7054](https://github.com/camunda/camunda-platform-helm/issues/7054)) ([d7515f8](https://github.com/camunda/camunda-platform-helm/commit/d7515f8c8922d2f3971615d98332167eb8ae4428))
* update camunda-platform-digests ([#7057](https://github.com/camunda/camunda-platform-helm/issues/7057)) ([54158fd](https://github.com/camunda/camunda-platform-helm/commit/54158fde336ef9afdad6f1410f13f9ed161d336c))
* update camunda-platform-digests ([#7068](https://github.com/camunda/camunda-platform-helm/issues/7068)) ([b56ac7e](https://github.com/camunda/camunda-platform-helm/commit/b56ac7eb9f4a311e7537c1460f5b83f5c20cd47e))
* update camunda-platform-digests ([#7072](https://github.com/camunda/camunda-platform-helm/issues/7072)) ([fa2cafb](https://github.com/camunda/camunda-platform-helm/commit/fa2cafb0dcb792da01a3f4b9188d94047e5e163b))
* update camunda-platform-digests ([#7073](https://github.com/camunda/camunda-platform-helm/issues/7073)) ([ad11bf0](https://github.com/camunda/camunda-platform-helm/commit/ad11bf0e354b6a6fad3ca108de0a104b82863d23))
* update camunda-platform-digests ([#7083](https://github.com/camunda/camunda-platform-helm/issues/7083)) ([f061fe4](https://github.com/camunda/camunda-platform-helm/commit/f061fe4bfb96222c452dcffd7ce0c80ebce82239))
* update camunda-platform-digests ([#7088](https://github.com/camunda/camunda-platform-helm/issues/7088)) ([cede48e](https://github.com/camunda/camunda-platform-helm/commit/cede48ec5b61cdef24c68b32716425f91a61b7f2))
* update camunda-platform-digests ([#7110](https://github.com/camunda/camunda-platform-helm/issues/7110)) ([cac6b94](https://github.com/camunda/camunda-platform-helm/commit/cac6b94a73d920939e820b24edb5dee1f570d577))
* update camunda-platform-digests ([#7115](https://github.com/camunda/camunda-platform-helm/issues/7115)) ([531f971](https://github.com/camunda/camunda-platform-helm/commit/531f971e116f2982412f4b7e082473e24b3098c3))
* update camunda-platform-digests ([#7118](https://github.com/camunda/camunda-platform-helm/issues/7118)) ([b22301c](https://github.com/camunda/camunda-platform-helm/commit/b22301c5f09449b0ec80cd1f2bc8badc354aed74))
* update camunda-platform-digests ([#7120](https://github.com/camunda/camunda-platform-helm/issues/7120)) ([fb60a8d](https://github.com/camunda/camunda-platform-helm/commit/fb60a8d887ce1927d15c50864642f5399bd6d69d))
* update camunda-platform-digests ([#7122](https://github.com/camunda/camunda-platform-helm/issues/7122)) ([b52fca6](https://github.com/camunda/camunda-platform-helm/commit/b52fca6461c52d7abac85a340984c96c2d53ec2e))
* update camunda-platform-digests ([#7125](https://github.com/camunda/camunda-platform-helm/issues/7125)) ([29ce661](https://github.com/camunda/camunda-platform-helm/commit/29ce661a971329297d52877bc8ef47186215304c))
* update camunda-platform-digests ([#7136](https://github.com/camunda/camunda-platform-helm/issues/7136)) ([c5d1a67](https://github.com/camunda/camunda-platform-helm/commit/c5d1a6702d3b6f11a96dd15675999ed09cf1727d))
* update camunda-platform-digests ([#7139](https://github.com/camunda/camunda-platform-helm/issues/7139)) ([c92eea8](https://github.com/camunda/camunda-platform-helm/commit/c92eea88dfe9b638d18aa1cdf15f028454a0cbae))
* update camunda-platform-digests ([#7144](https://github.com/camunda/camunda-platform-helm/issues/7144)) ([76fabee](https://github.com/camunda/camunda-platform-helm/commit/76fabee872851ca0f8e43b32200949c90683d443))
* update camunda-platform-digests ([#7146](https://github.com/camunda/camunda-platform-helm/issues/7146)) ([f506245](https://github.com/camunda/camunda-platform-helm/commit/f506245a566d96d9f7e6b621fb0271841c1d2b89))
* update camunda-platform-digests ([#7151](https://github.com/camunda/camunda-platform-helm/issues/7151)) ([fd877e3](https://github.com/camunda/camunda-platform-helm/commit/fd877e39284f5aee4a3375f43f556b25d9f1872f))
* update camunda-platform-digests ([#7153](https://github.com/camunda/camunda-platform-helm/issues/7153)) ([177bee5](https://github.com/camunda/camunda-platform-helm/commit/177bee5d9f794950b7b6f47f731f6b9a64432d3f))
* update camunda-platform-digests ([#7174](https://github.com/camunda/camunda-platform-helm/issues/7174)) ([227292a](https://github.com/camunda/camunda-platform-helm/commit/227292a3cc219f333105bcbd97e0115d733a5f3c))
* update camunda-platform-digests ([#7185](https://github.com/camunda/camunda-platform-helm/issues/7185)) ([088f666](https://github.com/camunda/camunda-platform-helm/commit/088f66687e2827659381df696cb312aa76c385af))
* update camunda-platform-digests ([#7193](https://github.com/camunda/camunda-platform-helm/issues/7193)) ([5449a44](https://github.com/camunda/camunda-platform-helm/commit/5449a44b216700535b184efbb194421c4c7f9cd8))
* update camunda-platform-digests ([#7194](https://github.com/camunda/camunda-platform-helm/issues/7194)) ([b74c323](https://github.com/camunda/camunda-platform-helm/commit/b74c323fd77446ebe4846fe1112a491a30840f9f))
* update camunda-platform-digests ([#7197](https://github.com/camunda/camunda-platform-helm/issues/7197)) ([05f6ba4](https://github.com/camunda/camunda-platform-helm/commit/05f6ba4abca719a9bc0ea15b3c5bbfc6f8cc66be))
* update camunda-platform-digests ([#7203](https://github.com/camunda/camunda-platform-helm/issues/7203)) ([b0b983f](https://github.com/camunda/camunda-platform-helm/commit/b0b983fee6d07a1381f382b33f373a5384f3a225))
* update camunda-platform-digests ([#7205](https://github.com/camunda/camunda-platform-helm/issues/7205)) ([e15785f](https://github.com/camunda/camunda-platform-helm/commit/e15785f90e918716255e9031040b14bf2ac9bcb5))
* update camunda-platform-digests ([#7207](https://github.com/camunda/camunda-platform-helm/issues/7207)) ([807de8b](https://github.com/camunda/camunda-platform-helm/commit/807de8baf2ce86c2c0cc72877f3c0c13f333253f))
* update camunda-platform-digests ([#7211](https://github.com/camunda/camunda-platform-helm/issues/7211)) ([1344e97](https://github.com/camunda/camunda-platform-helm/commit/1344e97e669c9dbf4280d6ed070c62dc777341af))
* update camunda-platform-digests ([#7213](https://github.com/camunda/camunda-platform-helm/issues/7213)) ([835448e](https://github.com/camunda/camunda-platform-helm/commit/835448ef172db4a27455eaba07067bf9b234daf7))
* update camunda-platform-digests ([#7218](https://github.com/camunda/camunda-platform-helm/issues/7218)) ([804d1f1](https://github.com/camunda/camunda-platform-helm/commit/804d1f1729609ef38703fc2be5275703b5d8b0a9))
* update camunda-platform-digests ([#7219](https://github.com/camunda/camunda-platform-helm/issues/7219)) ([369534f](https://github.com/camunda/camunda-platform-helm/commit/369534f02dbe4e3338361f71fd9aba7133029eed))
* update camunda-platform-digests ([#7220](https://github.com/camunda/camunda-platform-helm/issues/7220)) ([93b86dd](https://github.com/camunda/camunda-platform-helm/commit/93b86ddf0277c42ffa63ab0a0633de606d46db92))
* update camunda-platform-digests ([#7221](https://github.com/camunda/camunda-platform-helm/issues/7221)) ([a70ecb5](https://github.com/camunda/camunda-platform-helm/commit/a70ecb598b1cbc62f1c2ae02e8e2bed327d8c344))
* update camunda-platform-digests ([#7223](https://github.com/camunda/camunda-platform-helm/issues/7223)) ([cd85aba](https://github.com/camunda/camunda-platform-helm/commit/cd85aba98ee7dd3cee07ced1c09f5067628ea568))
* update camunda-platform-digests ([#7226](https://github.com/camunda/camunda-platform-helm/issues/7226)) ([e19465f](https://github.com/camunda/camunda-platform-helm/commit/e19465fd80308063cd57a66cb3fbc35789cb1031))
* update camunda-platform-digests ([#7231](https://github.com/camunda/camunda-platform-helm/issues/7231)) ([901cc2f](https://github.com/camunda/camunda-platform-helm/commit/901cc2f3b75e6e451bbdb150be53b054e3c36584))
* update camunda-platform-digests ([#7236](https://github.com/camunda/camunda-platform-helm/issues/7236)) ([e57ffbb](https://github.com/camunda/camunda-platform-helm/commit/e57ffbb900c9745a668dfcc14a4c87d23f6e31bc))
* update camunda-platform-digests ([#7246](https://github.com/camunda/camunda-platform-helm/issues/7246)) ([6be5553](https://github.com/camunda/camunda-platform-helm/commit/6be555301f82b89a30430a7159116532bf6b757c))
* update camunda-platform-digests ([#7273](https://github.com/camunda/camunda-platform-helm/issues/7273)) ([6a26e1e](https://github.com/camunda/camunda-platform-helm/commit/6a26e1e15c2465ccbdae6b534988d54c32cd11e8))
* update camunda-platform-digests ([#7277](https://github.com/camunda/camunda-platform-helm/issues/7277)) ([ba3c0d5](https://github.com/camunda/camunda-platform-helm/commit/ba3c0d595cb75b162ebbe589507e2d352c17ef8b))
* update camunda-platform-digests ([#7283](https://github.com/camunda/camunda-platform-helm/issues/7283)) ([0ff1593](https://github.com/camunda/camunda-platform-helm/commit/0ff1593ce701340e8a6638a4b68a3f038d5d0394))
* update camunda-platform-digests ([#7285](https://github.com/camunda/camunda-platform-helm/issues/7285)) ([6491198](https://github.com/camunda/camunda-platform-helm/commit/6491198db45d0697946c747b5152f78772ab5e51))
* update camunda-platform-digests ([#7287](https://github.com/camunda/camunda-platform-helm/issues/7287)) ([eb0199a](https://github.com/camunda/camunda-platform-helm/commit/eb0199a5f0aea086121be5b3b2612e7fb0e2ee7d))
* update camunda-platform-digests ([#7292](https://github.com/camunda/camunda-platform-helm/issues/7292)) ([a22a2b2](https://github.com/camunda/camunda-platform-helm/commit/a22a2b2f13f0c2c0f4d440f169bbaaa557c5a13b))
* update camunda-platform-digests ([#7306](https://github.com/camunda/camunda-platform-helm/issues/7306)) ([f0dfd93](https://github.com/camunda/camunda-platform-helm/commit/f0dfd936935187613afb8d8e2f6534abb5f54d6a))
* update camunda-platform-digests ([#7319](https://github.com/camunda/camunda-platform-helm/issues/7319)) ([3c84f53](https://github.com/camunda/camunda-platform-helm/commit/3c84f5373ea379b9f2655b2a6cc11c4a1557a4d4))
* update camunda-platform-digests ([#7320](https://github.com/camunda/camunda-platform-helm/issues/7320)) ([3bfa610](https://github.com/camunda/camunda-platform-helm/commit/3bfa6100a9fcca3f981ea11fec80c394590e9a34))
* update camunda-platform-digests ([#7322](https://github.com/camunda/camunda-platform-helm/issues/7322)) ([744c07f](https://github.com/camunda/camunda-platform-helm/commit/744c07f51ba015faf4acf31120767585bd0a2510))
* update camunda-platform-digests ([#7325](https://github.com/camunda/camunda-platform-helm/issues/7325)) ([2c5ec33](https://github.com/camunda/camunda-platform-helm/commit/2c5ec337a5c93c4b84c951cf734b460c2575e39d))
* update camunda-platform-digests ([#7326](https://github.com/camunda/camunda-platform-helm/issues/7326)) ([29b102b](https://github.com/camunda/camunda-platform-helm/commit/29b102b873fc363ec7918c9f02accb3ebdfd722b))
* update camunda-platform-digests ([#7327](https://github.com/camunda/camunda-platform-helm/issues/7327)) ([67f6580](https://github.com/camunda/camunda-platform-helm/commit/67f6580578ffd517738feaedc82a383850764562))
* update camunda-platform-digests ([#7328](https://github.com/camunda/camunda-platform-helm/issues/7328)) ([c3fd0e2](https://github.com/camunda/camunda-platform-helm/commit/c3fd0e2f39d4401154706bf8ae0f226f25651d1b))
* update camunda-platform-digests ([#7329](https://github.com/camunda/camunda-platform-helm/issues/7329)) ([3544fb1](https://github.com/camunda/camunda-platform-helm/commit/3544fb15e7f9df6bdb7d60a0c6e560482270a447))
* update camunda-platform-digests ([#7330](https://github.com/camunda/camunda-platform-helm/issues/7330)) ([8eb386c](https://github.com/camunda/camunda-platform-helm/commit/8eb386cd61856b4e1bbdb9c46811e748b819d900))
* update camunda-platform-digests ([#7331](https://github.com/camunda/camunda-platform-helm/issues/7331)) ([c73223e](https://github.com/camunda/camunda-platform-helm/commit/c73223ed1afb328abcebb8a5ab72b9c048fe0925))
* update camunda-platform-digests ([#7332](https://github.com/camunda/camunda-platform-helm/issues/7332)) ([00a3157](https://github.com/camunda/camunda-platform-helm/commit/00a3157f9a0071b59a305e352f63b8ba2b91a191))
* update camunda-platform-digests ([#7333](https://github.com/camunda/camunda-platform-helm/issues/7333)) ([5064ebc](https://github.com/camunda/camunda-platform-helm/commit/5064ebcfea71ad97563fc0004a198cd36a91436d))
* update camunda-platform-digests ([#7339](https://github.com/camunda/camunda-platform-helm/issues/7339)) ([20901a1](https://github.com/camunda/camunda-platform-helm/commit/20901a13dba1c4f8e98797e4f43dd16994f1c6bd))
* update camunda-platform-digests ([#7348](https://github.com/camunda/camunda-platform-helm/issues/7348)) ([46718ed](https://github.com/camunda/camunda-platform-helm/commit/46718ed54a3aba8512575b0d4e43dce3e1551af4))
* update camunda-platform-digests ([#7370](https://github.com/camunda/camunda-platform-helm/issues/7370)) ([4b50d40](https://github.com/camunda/camunda-platform-helm/commit/4b50d402e14837df9f107aca60878285636c8c1c))
* update camunda-platform-digests ([#7377](https://github.com/camunda/camunda-platform-helm/issues/7377)) ([66f590e](https://github.com/camunda/camunda-platform-helm/commit/66f590eb883bbcddfde811610de6633b3f72f272))
* update camunda-platform-digests ([#7387](https://github.com/camunda/camunda-platform-helm/issues/7387)) ([9972b81](https://github.com/camunda/camunda-platform-helm/commit/9972b811ac1ad01c4af62fd57423a01181fcbff3))
* update camunda-platform-digests ([#7409](https://github.com/camunda/camunda-platform-helm/issues/7409)) ([d88c1e0](https://github.com/camunda/camunda-platform-helm/commit/d88c1e0b6256b87e6ace2dc3f4051b627d0a3f94))
* update camunda-platform-digests ([#7413](https://github.com/camunda/camunda-platform-helm/issues/7413)) ([c449f97](https://github.com/camunda/camunda-platform-helm/commit/c449f97d24dfe9f847fc535c8e06208b351b7845))
* update camunda-platform-digests ([#7419](https://github.com/camunda/camunda-platform-helm/issues/7419)) ([39936b9](https://github.com/camunda/camunda-platform-helm/commit/39936b9cc44f7e30d36b8b3ef1725142465025f8))
* update camunda-platform-digests ([#7424](https://github.com/camunda/camunda-platform-helm/issues/7424)) ([2001354](https://github.com/camunda/camunda-platform-helm/commit/20013548b50ae9c5c05bdcba40e856ef10e8ada6))
* update camunda-platform-digests ([#7428](https://github.com/camunda/camunda-platform-helm/issues/7428)) ([9f3acfd](https://github.com/camunda/camunda-platform-helm/commit/9f3acfd875b546aa2425a01e9bcd69031faadf52))
* update camunda-platform-digests ([#7431](https://github.com/camunda/camunda-platform-helm/issues/7431)) ([8a99ce6](https://github.com/camunda/camunda-platform-helm/commit/8a99ce663a6c74f0618acefcc4d1a7b8ea876e78))
* update camunda-platform-digests ([#7432](https://github.com/camunda/camunda-platform-helm/issues/7432)) ([7df1ecb](https://github.com/camunda/camunda-platform-helm/commit/7df1ecba91d575280fa141a23e662f485843199d))
* update camunda-platform-digests ([#7433](https://github.com/camunda/camunda-platform-helm/issues/7433)) ([6863413](https://github.com/camunda/camunda-platform-helm/commit/6863413e9904a07713963c6135a0062111146170))
* update camunda-platform-digests ([#7436](https://github.com/camunda/camunda-platform-helm/issues/7436)) ([2efd718](https://github.com/camunda/camunda-platform-helm/commit/2efd7188500ee8bf6c6fe53cb720071ed35c6bb9))
* update camunda-platform-images (patch) ([#7298](https://github.com/camunda/camunda-platform-helm/issues/7298)) ([b68d324](https://github.com/camunda/camunda-platform-helm/commit/b68d324f1e0edccb6c7491b8bac61fdf9b437e18))
* update camunda/camunda:8.10-snapshot docker digest to 00ec161 ([#7079](https://github.com/camunda/camunda-platform-helm/issues/7079)) ([5babda8](https://github.com/camunda/camunda-platform-helm/commit/5babda8786cbeebf3c23748c36f13e45a6a6a0c7))
* update camunda/camunda:8.10-snapshot docker digest to 0a0e864 ([#7418](https://github.com/camunda/camunda-platform-helm/issues/7418)) ([2ad9d87](https://github.com/camunda/camunda-platform-helm/commit/2ad9d876e2d6ea0b6dc6fc2a5465dc9bfc25d6b0))
* update camunda/camunda:8.10-snapshot docker digest to 0c5e78e ([#7234](https://github.com/camunda/camunda-platform-helm/issues/7234)) ([779119d](https://github.com/camunda/camunda-platform-helm/commit/779119d97b2b22a1745344c917a2609842a7356d))
* update camunda/camunda:8.10-snapshot docker digest to 2f9c7d0 ([#7126](https://github.com/camunda/camunda-platform-helm/issues/7126)) ([1000559](https://github.com/camunda/camunda-platform-helm/commit/10005591bb09827a9006d8b5d63584afb734de54))
* update camunda/camunda:8.10-snapshot docker digest to 5c9da28 ([#7134](https://github.com/camunda/camunda-platform-helm/issues/7134)) ([2964ab0](https://github.com/camunda/camunda-platform-helm/commit/2964ab04c2b046a24dd9e62d4b23d2a0a5a4b2f9))
* update camunda/camunda:8.10-snapshot docker digest to 7283757 ([#7055](https://github.com/camunda/camunda-platform-helm/issues/7055)) ([1e824e2](https://github.com/camunda/camunda-platform-helm/commit/1e824e220e09add97423db5f53c2b3828e206a20))
* update camunda/camunda:8.10-snapshot docker digest to 976970b ([#7075](https://github.com/camunda/camunda-platform-helm/issues/7075)) ([e26235f](https://github.com/camunda/camunda-platform-helm/commit/e26235f3081f4e90a3255a061bab12896320b165))
* update camunda/camunda:8.10-snapshot docker digest to 98e1f4b ([#7067](https://github.com/camunda/camunda-platform-helm/issues/7067)) ([d8a9d8a](https://github.com/camunda/camunda-platform-helm/commit/d8a9d8a0f388a662964208309a3b5f0f6048b6b1))
* update camunda/camunda:8.10-snapshot docker digest to a1954b4 ([#7062](https://github.com/camunda/camunda-platform-helm/issues/7062)) ([2401885](https://github.com/camunda/camunda-platform-helm/commit/24018853ca4e66669a8f9b0e306ff038af116608))
* update camunda/camunda:8.10-snapshot docker digest to a948bb2 ([#7059](https://github.com/camunda/camunda-platform-helm/issues/7059)) ([ed6fc89](https://github.com/camunda/camunda-platform-helm/commit/ed6fc89e7b7bf43774853587521e949975a122a6))
* update camunda/camunda:8.10-snapshot docker digest to e726c9e ([#7398](https://github.com/camunda/camunda-platform-helm/issues/7398)) ([731bb5e](https://github.com/camunda/camunda-platform-helm/commit/731bb5e15482e364a4564382f43ab4e6159dfac5))
* update camunda/camunda:8.10-snapshot docker digest to eb816c4 ([#7224](https://github.com/camunda/camunda-platform-helm/issues/7224)) ([44c92df](https://github.com/camunda/camunda-platform-helm/commit/44c92dfd1b107cd32771a575f8348eeea73b54e6))
* update camunda/camunda:8.10-snapshot docker digest to ed06df0 ([#7228](https://github.com/camunda/camunda-platform-helm/issues/7228)) ([cafd2ca](https://github.com/camunda/camunda-platform-helm/commit/cafd2ca2da32349752a7f87ee42921ac1eca94a3))
* update camunda/camunda:8.10-snapshot docker digest to f6fcec5 ([#7070](https://github.com/camunda/camunda-platform-helm/issues/7070)) ([bcb1226](https://github.com/camunda/camunda-platform-helm/commit/bcb1226aec4554bdb5de8f434640129a20d8e005))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 0a5729c ([#7077](https://github.com/camunda/camunda-platform-helm/issues/7077)) ([539d725](https://github.com/camunda/camunda-platform-helm/commit/539d725219d959ed2a4bfe3a9a7ea334fdf0683b))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 12dcf96 ([#7157](https://github.com/camunda/camunda-platform-helm/issues/7157)) ([947949b](https://github.com/camunda/camunda-platform-helm/commit/947949bed7f68dc3f70af414ef0c24e83f148282))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 1a30446 ([#7434](https://github.com/camunda/camunda-platform-helm/issues/7434)) ([25e3913](https://github.com/camunda/camunda-platform-helm/commit/25e3913b8ff5ab6592e72afe3a05191620bef1bd))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 1ed6a1c ([#7381](https://github.com/camunda/camunda-platform-helm/issues/7381)) ([e52a2d6](https://github.com/camunda/camunda-platform-helm/commit/e52a2d6e66118b56bde72ed4446c764659a48aa5))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 26582ba ([#7215](https://github.com/camunda/camunda-platform-helm/issues/7215)) ([87593a2](https://github.com/camunda/camunda-platform-helm/commit/87593a2c2927c22301298f43441f301317d7e54c))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 29075d3 ([#7201](https://github.com/camunda/camunda-platform-helm/issues/7201)) ([db2e5a3](https://github.com/camunda/camunda-platform-helm/commit/db2e5a3ca95f5b3c00e9c07aa206ce86065f0814))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 2d67fcd ([#7388](https://github.com/camunda/camunda-platform-helm/issues/7388)) ([adbf3bf](https://github.com/camunda/camunda-platform-helm/commit/adbf3bf424ab515dc9a93ae9ee4b544c361b23ae))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 3606a47 ([#7129](https://github.com/camunda/camunda-platform-helm/issues/7129)) ([86965eb](https://github.com/camunda/camunda-platform-helm/commit/86965eb3a3acdb942f04f56e286068d8ca354c02))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 4ffe8b2 ([#7111](https://github.com/camunda/camunda-platform-helm/issues/7111)) ([1996944](https://github.com/camunda/camunda-platform-helm/commit/1996944b714db994e93b1cb31afefba0f1bacbd9))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 54f1c92 ([#7112](https://github.com/camunda/camunda-platform-helm/issues/7112)) ([40efaa9](https://github.com/camunda/camunda-platform-helm/commit/40efaa969ea2434b0f16711b207eecae4c6556e3))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 7ba3d7c ([#7385](https://github.com/camunda/camunda-platform-helm/issues/7385)) ([3125741](https://github.com/camunda/camunda-platform-helm/commit/3125741247312e6b2058c8f1507cc231f46b2eb8))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 94ac282 ([#7149](https://github.com/camunda/camunda-platform-helm/issues/7149)) ([aeada05](https://github.com/camunda/camunda-platform-helm/commit/aeada051db3ca3fa23e3aa572bd07c9f08dd6cb6))
* update camunda/connectors-bundle:8.10-snapshot docker digest to c388e60 ([#7156](https://github.com/camunda/camunda-platform-helm/issues/7156)) ([aaecb36](https://github.com/camunda/camunda-platform-helm/commit/aaecb364fdbf29b0ee39d9d45625c64d78ee6ad6))
* update camunda/connectors-bundle:8.10-snapshot docker digest to c96cbb4 ([#7427](https://github.com/camunda/camunda-platform-helm/issues/7427)) ([12a90a9](https://github.com/camunda/camunda-platform-helm/commit/12a90a9574f7b4774c0b5dec7e4267b98c288d8e))
* update camunda/connectors-bundle:8.10-snapshot docker digest to d3e03ac ([#7150](https://github.com/camunda/camunda-platform-helm/issues/7150)) ([fc780ea](https://github.com/camunda/camunda-platform-helm/commit/fc780eaec1ea7233409ceeb9b9705ea9cb9ef199))
* update camunda/connectors-bundle:8.10-snapshot docker digest to e5cea31 ([#7199](https://github.com/camunda/camunda-platform-helm/issues/7199)) ([1d88af3](https://github.com/camunda/camunda-platform-helm/commit/1d88af32244a287560f7e3336bbe2c7ea9d9de56))
* update camunda/connectors-bundle:8.10-snapshot docker digest to e677374 ([#7105](https://github.com/camunda/camunda-platform-helm/issues/7105)) ([9615b42](https://github.com/camunda/camunda-platform-helm/commit/9615b423ac287ce1075e47c9a9cb6a843834a89c))
* update camunda/connectors-bundle:8.10-snapshot docker digest to e70fbe6 ([#7093](https://github.com/camunda/camunda-platform-helm/issues/7093)) ([9a87237](https://github.com/camunda/camunda-platform-helm/commit/9a87237b918a6acbacf40e00988635468cbf4a8e))
* update camunda/identity:snapshot docker digest to 052ebea ([#7130](https://github.com/camunda/camunda-platform-helm/issues/7130)) ([93e7986](https://github.com/camunda/camunda-platform-helm/commit/93e798659f7dca689a9bbe2aba059b6a44494292))
* update camunda/identity:snapshot docker digest to 05a0f9d ([#7100](https://github.com/camunda/camunda-platform-helm/issues/7100)) ([d57add6](https://github.com/camunda/camunda-platform-helm/commit/d57add660f9e9a7fd78f8e43bcec3f793c74659d))
* update camunda/identity:snapshot docker digest to 0830043 ([#7108](https://github.com/camunda/camunda-platform-helm/issues/7108)) ([6847a9d](https://github.com/camunda/camunda-platform-helm/commit/6847a9d92784e3d161a7ebe7c56b040c469c5a4b))
* update camunda/identity:snapshot docker digest to 091a28f ([#7132](https://github.com/camunda/camunda-platform-helm/issues/7132)) ([abfb507](https://github.com/camunda/camunda-platform-helm/commit/abfb507ce79ca8622ec9d6bb4d1efe4e9dc11643))
* update camunda/identity:snapshot docker digest to 21f072c ([#7323](https://github.com/camunda/camunda-platform-helm/issues/7323)) ([5611ff8](https://github.com/camunda/camunda-platform-helm/commit/5611ff8f04444cc6646a60c2b8900bb63dbef63f))
* update camunda/identity:snapshot docker digest to 2879b65 ([#7278](https://github.com/camunda/camunda-platform-helm/issues/7278)) ([25fcd17](https://github.com/camunda/camunda-platform-helm/commit/25fcd1705c9c554483af9d3e457bd8dc6a99a3fe))
* update camunda/identity:snapshot docker digest to 2f711ac ([#7092](https://github.com/camunda/camunda-platform-helm/issues/7092)) ([2e555e7](https://github.com/camunda/camunda-platform-helm/commit/2e555e785fd510431f344cc7545fd3700bc966f1))
* update camunda/identity:snapshot docker digest to 31bf410 ([#7065](https://github.com/camunda/camunda-platform-helm/issues/7065)) ([e68f494](https://github.com/camunda/camunda-platform-helm/commit/e68f494ee67918e8a91d8dcbebeedfb0dd85ee2f))
* update camunda/identity:snapshot docker digest to 4f74946 ([#7438](https://github.com/camunda/camunda-platform-helm/issues/7438)) ([9542331](https://github.com/camunda/camunda-platform-helm/commit/954233138958c83d1dfdd952f60e4fe1573398cc))
* update camunda/identity:snapshot docker digest to 64c80aa ([#7279](https://github.com/camunda/camunda-platform-helm/issues/7279)) ([4b184dc](https://github.com/camunda/camunda-platform-helm/commit/4b184dc996996276ffc7cebe194488e3b787a512))
* update camunda/identity:snapshot docker digest to 6f44242 ([#7161](https://github.com/camunda/camunda-platform-helm/issues/7161)) ([e67a6fa](https://github.com/camunda/camunda-platform-helm/commit/e67a6fabfc991a4e27fc144dd3c88ded5d5d8d2b))
* update camunda/identity:snapshot docker digest to ad9895e ([#7321](https://github.com/camunda/camunda-platform-helm/issues/7321)) ([f2ef71f](https://github.com/camunda/camunda-platform-helm/commit/f2ef71f2c72856b07da00f8874e32e4df5a2837b))
* update camunda/identity:snapshot docker digest to b45fdfb ([#7308](https://github.com/camunda/camunda-platform-helm/issues/7308)) ([8b40eb7](https://github.com/camunda/camunda-platform-helm/commit/8b40eb74fd07a9f3fe1168d26a0dc5e3b930f2f3))
* update camunda/identity:snapshot docker digest to c2f3a5e ([#7386](https://github.com/camunda/camunda-platform-helm/issues/7386)) ([a9d0392](https://github.com/camunda/camunda-platform-helm/commit/a9d0392bf4bc37885301b6a01444ea1686e24003))
* update camunda/identity:snapshot docker digest to c420545 ([#7131](https://github.com/camunda/camunda-platform-helm/issues/7131)) ([94ca085](https://github.com/camunda/camunda-platform-helm/commit/94ca0851374a561fcdf6f967b1ade1656dde3f00))
* update camunda/identity:snapshot docker digest to c770a01 ([#7162](https://github.com/camunda/camunda-platform-helm/issues/7162)) ([58076fc](https://github.com/camunda/camunda-platform-helm/commit/58076fc2952116a283bc820419954e8177a3e398))
* update camunda/identity:snapshot docker digest to ed7624e ([#7169](https://github.com/camunda/camunda-platform-helm/issues/7169)) ([e7bf4fc](https://github.com/camunda/camunda-platform-helm/commit/e7bf4fc2f6497d1a2a777d6475dcc55f5893ba23))
* update camunda/identity:snapshot docker digest to fe481e4 ([#7160](https://github.com/camunda/camunda-platform-helm/issues/7160)) ([d405e37](https://github.com/camunda/camunda-platform-helm/commit/d405e37adb001632af1f2e39819238db9d89135d))
* update camunda/identity:snapshot docker digest to fe795f1 ([#7288](https://github.com/camunda/camunda-platform-helm/issues/7288)) ([c75926d](https://github.com/camunda/camunda-platform-helm/commit/c75926d5f708d171960a142cac9211e3ea508d37))
* update camunda/optimize:8.10-snapshot docker digest to 03faf3b ([#7338](https://github.com/camunda/camunda-platform-helm/issues/7338)) ([dcc229f](https://github.com/camunda/camunda-platform-helm/commit/dcc229f3bb7ffa11355cd514efe80abe5b08f508))
* update camunda/optimize:8.10-snapshot docker digest to 07c1c78 ([#7142](https://github.com/camunda/camunda-platform-helm/issues/7142)) ([eef4ccf](https://github.com/camunda/camunda-platform-helm/commit/eef4ccf73620b74aaaef6f1e171c263c175bf123))
* update camunda/optimize:8.10-snapshot docker digest to 0e77394 ([#7121](https://github.com/camunda/camunda-platform-helm/issues/7121)) ([5145635](https://github.com/camunda/camunda-platform-helm/commit/5145635413ce314028fe595e8fb281cfedf9b351))
* update camunda/optimize:8.10-snapshot docker digest to 1dc68c2 ([#7128](https://github.com/camunda/camunda-platform-helm/issues/7128)) ([0d9b7bb](https://github.com/camunda/camunda-platform-helm/commit/0d9b7bbd63db0b1399f484c013f57fa759fc6127))
* update camunda/optimize:8.10-snapshot docker digest to 272aa10 ([#7417](https://github.com/camunda/camunda-platform-helm/issues/7417)) ([1f34889](https://github.com/camunda/camunda-platform-helm/commit/1f348890cd64ad622f6d12ab30c547702b1430ef))
* update camunda/optimize:8.10-snapshot docker digest to 3f2a48b ([#7390](https://github.com/camunda/camunda-platform-helm/issues/7390)) ([edddfc3](https://github.com/camunda/camunda-platform-helm/commit/edddfc367d298ae6429361a864eaf399949a4f4f))
* update camunda/optimize:8.10-snapshot docker digest to 3fea33c ([#7066](https://github.com/camunda/camunda-platform-helm/issues/7066)) ([321f97f](https://github.com/camunda/camunda-platform-helm/commit/321f97f4806282cbfff1ce9996af2b190dd0837d))
* update camunda/optimize:8.10-snapshot docker digest to 510cacf ([#7379](https://github.com/camunda/camunda-platform-helm/issues/7379)) ([0a68b2a](https://github.com/camunda/camunda-platform-helm/commit/0a68b2af0a93b3fb6d6d00cd3b83064abd7fffb0))
* update camunda/optimize:8.10-snapshot docker digest to 655d02f ([#7225](https://github.com/camunda/camunda-platform-helm/issues/7225)) ([56bd3f0](https://github.com/camunda/camunda-platform-helm/commit/56bd3f08ceaa6eeeffd055bb0fdeae59df73f8ad))
* update camunda/optimize:8.10-snapshot docker digest to 685daef ([#7071](https://github.com/camunda/camunda-platform-helm/issues/7071)) ([2e4e81f](https://github.com/camunda/camunda-platform-helm/commit/2e4e81fe8c10420e136588a975de8ac4ae28445c))
* update camunda/optimize:8.10-snapshot docker digest to 6c2ea02 ([#7117](https://github.com/camunda/camunda-platform-helm/issues/7117)) ([1747a35](https://github.com/camunda/camunda-platform-helm/commit/1747a3521635c47100b1c30b8a247e7895251207))
* update camunda/optimize:8.10-snapshot docker digest to 6ff682e ([#7064](https://github.com/camunda/camunda-platform-helm/issues/7064)) ([f982a6b](https://github.com/camunda/camunda-platform-helm/commit/f982a6b7a72d892d7c8af5fce2d17c78fe1eebcf))
* update camunda/optimize:8.10-snapshot docker digest to 704d3dd ([#7135](https://github.com/camunda/camunda-platform-helm/issues/7135)) ([e6f8117](https://github.com/camunda/camunda-platform-helm/commit/e6f811787d0d5af10c4e7e03f5667739b85c0714))
* update camunda/optimize:8.10-snapshot docker digest to 7b267c3 ([#7078](https://github.com/camunda/camunda-platform-helm/issues/7078)) ([6a4bae2](https://github.com/camunda/camunda-platform-helm/commit/6a4bae2f0db1a47d8183272b94610e35cceb3a27))
* update camunda/optimize:8.10-snapshot docker digest to 8f65f7f ([#7069](https://github.com/camunda/camunda-platform-helm/issues/7069)) ([1d2578d](https://github.com/camunda/camunda-platform-helm/commit/1d2578dc40a0b3a82ce76c9765f731a867dff550))
* update camunda/optimize:8.10-snapshot docker digest to 97b9937 ([#7138](https://github.com/camunda/camunda-platform-helm/issues/7138)) ([7195594](https://github.com/camunda/camunda-platform-helm/commit/71955947e7c2aa8295663070985a52c078899499))
* update camunda/optimize:8.10-snapshot docker digest to bd30251 ([#7119](https://github.com/camunda/camunda-platform-helm/issues/7119)) ([73c77f3](https://github.com/camunda/camunda-platform-helm/commit/73c77f37ec1f56f8cae791bbe2c37df7228b12a4))
* update camunda/optimize:8.10-snapshot docker digest to d675ab7 ([#7081](https://github.com/camunda/camunda-platform-helm/issues/7081)) ([e13dad5](https://github.com/camunda/camunda-platform-helm/commit/e13dad51db01a07bce00b7bde80596af58f802ef))
* update camunda/optimize:8.10-snapshot docker digest to fa8e9f9 ([#7076](https://github.com/camunda/camunda-platform-helm/issues/7076)) ([b1793d9](https://github.com/camunda/camunda-platform-helm/commit/b1793d9acc5edf66f84e912c060db85e0518a3dd))
* update patch-updates (patch) ([#7475](https://github.com/camunda/camunda-platform-helm/issues/7475)) ([5dd41b4](https://github.com/camunda/camunda-platform-helm/commit/5dd41b4bb4c46d3c75b3fb9717d448ab2eaca1e5))
* update patch-updates (patch) ([#7477](https://github.com/camunda/camunda-platform-helm/issues/7477)) ([1ca8ee2](https://github.com/camunda/camunda-platform-helm/commit/1ca8ee25dca444916e25ab43ca99fbb4d9e9ff20))
* update patch-updates (patch) ([#7496](https://github.com/camunda/camunda-platform-helm/issues/7496)) ([86c0cec](https://github.com/camunda/camunda-platform-helm/commit/86c0cec3a733e63bd701292bd8febd57dc350fab))


### Refactors

* **8.10:** derive the advertised-host predicate and stringify the region counts [ready] ([#7230](https://github.com/camunda/camunda-platform-helm/issues/7230)) ([7c76e5f](https://github.com/camunda/camunda-platform-helm/commit/7c76e5f4f0f676cf426bd4fd3d936b66bf5f2f25))
* **8.10:** publish the partitioning block vocabulary from the resolver ([#7248](https://github.com/camunda/camunda-platform-helm/issues/7248)) ([0c00485](https://github.com/camunda/camunda-platform-helm/commit/0c004855250697900cecbcaf83e7364d5fe3bee0))
* **8.10:** rename orchestration.multiregion to orchestration.partitioning ([#7179](https://github.com/camunda/camunda-platform-helm/issues/7179)) ([e3fb08f](https://github.com/camunda/camunda-platform-helm/commit/e3fb08f65ab7c3760e284d1f06c0d31fdcd604a4))
* **8.10:** rename the partitioning region pair to zone vocabulary [ready] ([#7241](https://github.com/camunda/camunda-platform-helm/issues/7241)) ([c9b8f1b](https://github.com/camunda/camunda-platform-helm/commit/c9b8f1bb870296ca5393f50ee090efdde9f7c21c))
* omit empty init container blocks ([#7082](https://github.com/camunda/camunda-platform-helm/issues/7082)) ([8aab0c7](https://github.com/camunda/camunda-platform-helm/commit/8aab0c74e89fc1586cdde2cd4ea4ecdfcb9301f8))
* remove stale 8.8 key guards ([#7206](https://github.com/camunda/camunda-platform-helm/issues/7206)) ([a7306e1](https://github.com/camunda/camunda-platform-helm/commit/a7306e106124c8d3499ad93c687ffe91f1a91bca))
* **web-modeler:** use camunda.hub / CAMUNDA_HUB config prefix ([#7412](https://github.com/camunda/camunda-platform-helm/issues/7412)) ([a9ac7f7](https://github.com/camunda/camunda-platform-helm/commit/a9ac7f769349e3377e36faece500d37798b00a30))

## [15.0.0-alpha5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha4...camunda-platform-8.10-15.0.0-alpha5) (2026-09-04)


### ⚠ BREAKING CHANGES

* remove deprecated global elasticsearch and opensearch values from 8.10 chart ([#6914](https://github.com/camunda/camunda-platform-helm/issues/6914))

### Features

* **8.10:** add Camunda Hub database migration phases ([#6788](https://github.com/camunda/camunda-platform-helm/issues/6788)) ([67fab8a](https://github.com/camunda/camunda-platform-helm/commit/67fab8ab8531396e1ed3056093f8b61860748081))
* **8.10:** first-class global.tls.orchestration.{rest,grpc} surface ([#6423](https://github.com/camunda/camunda-platform-helm/issues/6423)) ([949cb66](https://github.com/camunda/camunda-platform-helm/commit/949cb66f283437cd351e492075322bb23d237008))
* **8.10:** first-class TLS for Connectors ([#6425](https://github.com/camunda/camunda-platform-helm/issues/6425)) ([140574a](https://github.com/camunda/camunda-platform-helm/commit/140574affe0a927018bc40fa32dd2bf56e4e8f60))
* add generic appProtocol support for Service ports in 8.10 ([#6605](https://github.com/camunda/camunda-platform-helm/issues/6605)) ([08553b6](https://github.com/camunda/camunda-platform-helm/commit/08553b68beb73b07240e5052c24e564b31052a21))
* add orchestration.secretStore for centralized secret resolution ([#6721](https://github.com/camunda/camunda-platform-helm/issues/6721)) ([a14db00](https://github.com/camunda/camunda-platform-helm/commit/a14db0071cc1296eeb4875f4125028d83debff8d))
* configure Optimize via camunda.security.* for CSL ([#6883](https://github.com/camunda/camunda-platform-helm/issues/6883)) ([b111b40](https://github.com/camunda/camunda-platform-helm/commit/b111b407f321cf6b8af78ece9905e2fd45e12535))
* rename Web Modeler Keycloak preset roles to Hub in 8.10 ([#6896](https://github.com/camunda/camunda-platform-helm/issues/6896)) ([919096e](https://github.com/camunda/camunda-platform-helm/commit/919096ebfaa21f32a89145b3b73c20b9b069c730))


### Bug Fixes

* **8.10:** back Connectors and Identity /tmp with a per-pod ephemeral volume ([#6522](https://github.com/camunda/camunda-platform-helm/issues/6522)) ([1166702](https://github.com/camunda/camunda-platform-helm/commit/1166702e3994d04e44a5fc012978a369c37ad1ed))
* **8.10:** back Optimize /tmp with emptyDir to fix persistence double-mount ([#6521](https://github.com/camunda/camunda-platform-helm/issues/6521)) ([bbe83e0](https://github.com/camunda/camunda-platform-helm/commit/bbe83e0180255e80e5c8e17818f4b78c5bea1d45))
* **8.10:** preserve Hub securityContext and resource defaults on partial override ([#6849](https://github.com/camunda/camunda-platform-helm/issues/6849)) ([38ed60a](https://github.com/camunda/camunda-platform-helm/commit/38ed60a20abe343ee0ca3397bd6edde928abec2a))
* align legacy exporter with its component datastore source ([#6840](https://github.com/camunda/camunda-platform-helm/issues/6840)) ([5e9744e](https://github.com/camunda/camunda-platform-helm/commit/5e9744e954d208995ea9fc48894fe9be77713ed1))
* allow root path as optimize client redirect uri in identity configmap ([#6856](https://github.com/camunda/camunda-platform-helm/issues/6856)) ([4182750](https://github.com/camunda/camunda-platform-helm/commit/418275041bd09c2a784ec8ca9e3cc71ed1177fa4))
* bump camunda-platform-8.10 identity image tag to 8.10.0-alpha4.2 ([#6859](https://github.com/camunda/camunda-platform-helm/issues/6859)) ([b628aad](https://github.com/camunda/camunda-platform-helm/commit/b628aad561b6dd21b034f85097a085c7127bc79b))
* document camundaHub override maps in values schema [ready] ([#6801](https://github.com/camunda/camunda-platform-helm/issues/6801)) ([517ca0e](https://github.com/camunda/camunda-platform-helm/commit/517ca0e0398e050bed610dccbd4f049110f61272))
* document defaultRoles.admin.clients in orchestration values schema [ready] ([#6560](https://github.com/camunda/camunda-platform-helm/issues/6560)) ([2e51819](https://github.com/camunda/camunda-platform-helm/commit/2e51819fe3ace0f9a2ea8ae3fb6ecfaa0eb997b0))
* read external URLs from global.host when using the gateway api ([#6816](https://github.com/camunda/camunda-platform-helm/issues/6816)) ([92cb0a1](https://github.com/camunda/camunda-platform-helm/commit/92cb0a1e5f1cd151bae59a3656e41f907deb642e))
* stop emitting orchestration log4j2.xml twice when extraConfiguration supplies it ([#6999](https://github.com/camunda/camunda-platform-helm/issues/6999)) ([0b14fab](https://github.com/camunda/camunda-platform-helm/commit/0b14fab38f2012fa661c1c1a63d7c94132b54ddc))
* stop exposing credentials in deployment output ([#6796](https://github.com/camunda/camunda-platform-helm/issues/6796)) ([df46015](https://github.com/camunda/camunda-platform-helm/commit/df460152d7606161360becd97e6265be9d26e295))
* warn on inert console config keys and enforce deprecation-key coverage ([#6557](https://github.com/camunda/camunda-platform-helm/issues/6557)) ([60109f4](https://github.com/camunda/camunda-platform-helm/commit/60109f4b4e2cf27f894bcd5ddaaf330dcb85a431))


### Documentation

* document stable pod labels for Web Modeler anti-affinity rules ([#6931](https://github.com/camunda/camunda-platform-helm/issues/6931)) ([a374ffb](https://github.com/camunda/camunda-platform-helm/commit/a374ffb748e291947afe1874565870c4a744cc98))


### Dependencies

* update camunda-platform-digests ([#6879](https://github.com/camunda/camunda-platform-helm/issues/6879)) ([afbb50e](https://github.com/camunda/camunda-platform-helm/commit/afbb50ee6c7b5192e7e466076b8dcfacfaa418ee))
* update camunda-platform-digests ([#6882](https://github.com/camunda/camunda-platform-helm/issues/6882)) ([2040652](https://github.com/camunda/camunda-platform-helm/commit/204065268bb6d0618e980157724dd986d339c896))
* update camunda-platform-digests ([#6895](https://github.com/camunda/camunda-platform-helm/issues/6895)) ([9a38e5a](https://github.com/camunda/camunda-platform-helm/commit/9a38e5aae94c40f2170236de8f7c05b60d67aea2))
* update camunda-platform-digests ([#6939](https://github.com/camunda/camunda-platform-helm/issues/6939)) ([8bbcad9](https://github.com/camunda/camunda-platform-helm/commit/8bbcad939fd567801196ae71e03d56250cdf2a10))
* update camunda-platform-digests ([#6948](https://github.com/camunda/camunda-platform-helm/issues/6948)) ([8cca5c3](https://github.com/camunda/camunda-platform-helm/commit/8cca5c3a283da452806ed142c6e9e358099a5796))
* update camunda-platform-digests ([#6955](https://github.com/camunda/camunda-platform-helm/issues/6955)) ([fefa5c5](https://github.com/camunda/camunda-platform-helm/commit/fefa5c5ac87773230891b53f6bdf5e7b664f7fe6))
* update camunda-platform-digests ([#6966](https://github.com/camunda/camunda-platform-helm/issues/6966)) ([c35f2c5](https://github.com/camunda/camunda-platform-helm/commit/c35f2c517f567147c38902722d32e9cd09729169))
* update camunda-platform-digests ([#6978](https://github.com/camunda/camunda-platform-helm/issues/6978)) ([a06c368](https://github.com/camunda/camunda-platform-helm/commit/a06c368ca08087285d8b484d546bd9accbfc154b))
* update camunda-platform-digests ([#6984](https://github.com/camunda/camunda-platform-helm/issues/6984)) ([db715dc](https://github.com/camunda/camunda-platform-helm/commit/db715dc126ca1ba4e72a06beef51abc9f215cdec))
* update camunda-platform-digests ([#6990](https://github.com/camunda/camunda-platform-helm/issues/6990)) ([c1be048](https://github.com/camunda/camunda-platform-helm/commit/c1be048cdbe18e8d43e85be2a9da39ae9411a608))
* update camunda-platform-digests ([#7026](https://github.com/camunda/camunda-platform-helm/issues/7026)) ([3c7c9d1](https://github.com/camunda/camunda-platform-helm/commit/3c7c9d11d614b704d14de4e3b1960f507e793010))
* update camunda-platform-digests ([#7042](https://github.com/camunda/camunda-platform-helm/issues/7042)) ([d8dfa78](https://github.com/camunda/camunda-platform-helm/commit/d8dfa78d08efd336f79741d4b043e823333101ba))
* update camunda-platform-images to v8.10.0-alpha5 ([#6996](https://github.com/camunda/camunda-platform-helm/issues/6996)) ([5eaa418](https://github.com/camunda/camunda-platform-helm/commit/5eaa418401c0816c24a22e0148d6d2e9158960d7))
* update camunda/camunda:8.10-snapshot docker digest to 5b79899 ([#7041](https://github.com/camunda/camunda-platform-helm/issues/7041)) ([7fe52fc](https://github.com/camunda/camunda-platform-helm/commit/7fe52fc1b2205a2efc67d514a6fa3fcf16a5dd6f))
* update camunda/connectors-bundle docker tag to v8.10.0-alpha5 ([#7040](https://github.com/camunda/camunda-platform-helm/issues/7040)) ([57e95d6](https://github.com/camunda/camunda-platform-helm/commit/57e95d67d28559f56c8c5062b8d3d2b666e0523d))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 0e83ce3 ([#6959](https://github.com/camunda/camunda-platform-helm/issues/6959)) ([0ecfdb8](https://github.com/camunda/camunda-platform-helm/commit/0ecfdb85450e9d26f0e44b782b04d80c44b3a25f))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 2988f35 ([#6811](https://github.com/camunda/camunda-platform-helm/issues/6811)) ([7ad923d](https://github.com/camunda/camunda-platform-helm/commit/7ad923df45fe2bbbd3b8d0ab4853e695f997acb0))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 3988cc0 ([#6956](https://github.com/camunda/camunda-platform-helm/issues/6956)) ([db2a555](https://github.com/camunda/camunda-platform-helm/commit/db2a5556e918f75a1706dd191450764ea64c9533))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 3d43d15 ([#6947](https://github.com/camunda/camunda-platform-helm/issues/6947)) ([b0275f8](https://github.com/camunda/camunda-platform-helm/commit/b0275f8b1d4dff6c3868db01cc50a7fde7fd8218))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 757ca7e ([#6911](https://github.com/camunda/camunda-platform-helm/issues/6911)) ([d396136](https://github.com/camunda/camunda-platform-helm/commit/d39613670b0989ffce0a31b1a65ec76dff0de7c5))
* update camunda/connectors-bundle:8.10-snapshot docker digest to c0c6cc6 ([#6912](https://github.com/camunda/camunda-platform-helm/issues/6912)) ([b5c494d](https://github.com/camunda/camunda-platform-helm/commit/b5c494d23a79ba17105ed5fd55dbf2e05e3d21a7))
* update camunda/connectors-bundle:8.10-snapshot docker digest to c205d99 ([#6892](https://github.com/camunda/camunda-platform-helm/issues/6892)) ([f9f683d](https://github.com/camunda/camunda-platform-helm/commit/f9f683da4cea47a13ae1fe6f75ee81ff4ac87189))
* update camunda/connectors-bundle:8.10-snapshot docker digest to c7c4415 ([#7001](https://github.com/camunda/camunda-platform-helm/issues/7001)) ([051b2eb](https://github.com/camunda/camunda-platform-helm/commit/051b2eb965e5b4f109bbd428f9aa53e4408bc858))
* update camunda/connectors-bundle:8.10-snapshot docker digest to dc9c8d6 ([#6951](https://github.com/camunda/camunda-platform-helm/issues/6951)) ([cbccff3](https://github.com/camunda/camunda-platform-helm/commit/cbccff34e209e293edbe5068b0008e830b60396f))
* update camunda/optimize:8.10-snapshot docker digest to 7e45b26 ([#6815](https://github.com/camunda/camunda-platform-helm/issues/6815)) ([ec25293](https://github.com/camunda/camunda-platform-helm/commit/ec2529348152599bd4ddb7dff62f1688cbdacc41))
* update minor-updates (minor) ([#6936](https://github.com/camunda/camunda-platform-helm/issues/6936)) ([d9a1bfe](https://github.com/camunda/camunda-platform-helm/commit/d9a1bfe638bc454d75478bd49389ade83291a594))
* update patch-updates (patch) ([#6872](https://github.com/camunda/camunda-platform-helm/issues/6872)) ([dba7942](https://github.com/camunda/camunda-platform-helm/commit/dba794262404ddc4d329e6306e932990c9111fc9))
* update patch-updates (patch) ([#6923](https://github.com/camunda/camunda-platform-helm/issues/6923)) ([c9e6e67](https://github.com/camunda/camunda-platform-helm/commit/c9e6e6774fe84a904e87c249cf31db7c3d690b90))
* update patch-updates (patch) ([#7007](https://github.com/camunda/camunda-platform-helm/issues/7007)) ([3b6ae47](https://github.com/camunda/camunda-platform-helm/commit/3b6ae4724dd3d625a574b6c797e5ec408eb56707))


### Refactors

* **8.10:** read merged Hub values across the remaining templates ([#6850](https://github.com/camunda/camunda-platform-helm/issues/6850)) ([debd905](https://github.com/camunda/camunda-platform-helm/commit/debd9051c9b9f533c192ba44c75146f03312d60c))
* **8.9,8.10:** remove redundant camundaexporter from zeebe.broker.exporters ([#6454](https://github.com/camunda/camunda-platform-helm/issues/6454)) ([8a99505](https://github.com/camunda/camunda-platform-helm/commit/8a99505a2e483c55c726a4cad83e8b0c6f4f6880))
* remove deprecated global elasticsearch and opensearch values from 8.10 chart ([#6914](https://github.com/camunda/camunda-platform-helm/issues/6914)) ([10900c2](https://github.com/camunda/camunda-platform-helm/commit/10900c2f2f72c1cffbef83ae65a76673deb6eb05))
* rename web modeler play to test mode ([#6946](https://github.com/camunda/camunda-platform-helm/issues/6946)) ([fe1391d](https://github.com/camunda/camunda-platform-helm/commit/fe1391d81f4a951592ffe681293d9085251b1148))

## [15.0.0-alpha4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha3...camunda-platform-8.10-15.0.0-alpha4) (2026-08-05)


### Features

* **8.10:** [TOPOLOGY 3/6] add topology-aware deployment contract ([#6688](https://github.com/camunda/camunda-platform-helm/issues/6688)) ([2aaffff](https://github.com/camunda/camunda-platform-helm/commit/2aaffff7d3e7ccacb2ec842d569d7130a4abaf19))
* **8.10:** add multi-namespace topology CI scenario ([#6650](https://github.com/camunda/camunda-platform-helm/issues/6650)) ([1b5f7c3](https://github.com/camunda/camunda-platform-helm/commit/1b5f7c3bc1c3682ba229eb89f54788e6e2d44f7f))
* **8.10:** add opt-in orchestration.hub.ping values for authenticated Hub ping ([#6655](https://github.com/camunda/camunda-platform-helm/issues/6655)) ([983f50d](https://github.com/camunda/camunda-platform-helm/commit/983f50d027fae80c987ea618c2d2528d5f3e00be))
* **8.10:** support S3-compatible endpoints in AWS document store ([#6254](https://github.com/camunda/camunda-platform-helm/issues/6254)) ([7ce876d](https://github.com/camunda/camunda-platform-helm/commit/7ce876d60206437563fada0cb5378576ee443630))
* **8.9:** support shared and cross-namespace Gateway via global.gateway.name and namespace ([#6618](https://github.com/camunda/camunda-platform-helm/issues/6618)) ([180f4f0](https://github.com/camunda/camunda-platform-helm/commit/180f4f0de78848076242fa22c51857725587425f))
* add pod-level service account token automount control ([#6745](https://github.com/camunda/camunda-platform-helm/issues/6745)) ([54a2edd](https://github.com/camunda/camunda-platform-helm/commit/54a2eddb71f1774fd8d8084711661bf116d00ccd))
* make Gateway API listener port and route sectionName configurable ([#6535](https://github.com/camunda/camunda-platform-helm/issues/6535)) ([c3b1a7c](https://github.com/camunda/camunda-platform-helm/commit/c3b1a7c9ab1d157857ae3f35ceb0e42444f35b8c))
* support topologySpreadConstraints for zeebe brokers and gateway ([#6690](https://github.com/camunda/camunda-platform-helm/issues/6690)) ([b3a0e93](https://github.com/camunda/camunda-platform-helm/commit/b3a0e93632eb69d974499a5b1fe564f3fb91397e))


### Bug Fixes

* allow Web Modeler and Console with external management Identity ([#6583](https://github.com/camunda/camunda-platform-helm/issues/6583)) ([0054251](https://github.com/camunda/camunda-platform-helm/commit/00542517d2af39af66997eae9836a3f00887e2f4))
* bind azure document store connection string to the unified config path ([#6737](https://github.com/camunda/camunda-platform-helm/issues/6737)) ([dae1545](https://github.com/camunda/camunda-platform-helm/commit/dae1545732a3cfa8ab0c408f78ef76bbc7755fe6))
* correct console deprecation signals after hub consolidation ([#6555](https://github.com/camunda/camunda-platform-helm/issues/6555)) ([3f89b32](https://github.com/camunda/camunda-platform-helm/commit/3f89b32e9f8e0c23626689406e5303ee6eeaaa8d))
* decouple requestBodySize from Zeebe maxMessageSize ([#6628](https://github.com/camunda/camunda-platform-helm/issues/6628)) ([7193ef6](https://github.com/camunda/camunda-platform-helm/commit/7193ef6c415587f1c97586d2274db385d042be31))
* gate OpenSearch password env vars on effective backend ([#6767](https://github.com/camunda/camunda-platform-helm/issues/6767)) ([79fce19](https://github.com/camunda/camunda-platform-helm/commit/79fce19c7907143fec14cb98914dc7aecb00e72d))
* normalize orchestration internal REST URL when contextPath is root ([#6679](https://github.com/camunda/camunda-platform-helm/issues/6679)) ([a462489](https://github.com/camunda/camunda-platform-helm/commit/a462489877aedf4636c74c2a547f179aba560ff7))
* omit empty zeebe.broker.exporters map for no-exporter scenarios ([#6582](https://github.com/camunda/camunda-platform-helm/issues/6582)) ([1ce1363](https://github.com/camunda/camunda-platform-helm/commit/1ce13630306d9cfe3d76aea5720818117d070056))
* only use document store configuration where required ([#6724](https://github.com/camunda/camunda-platform-helm/issues/6724)) ([7f3bc57](https://github.com/camunda/camunda-platform-helm/commit/7f3bc5765dd4daa0329be92283075bb33ca1267f))
* remove publishNotReadyAddresses from orchestration client-facing service ([#6731](https://github.com/camunda/camunda-platform-helm/issues/6731)) ([d3cf11d](https://github.com/camunda/camunda-platform-helm/commit/d3cf11d114f897ed471903f4191d0851237d070f))


### Documentation

* add configuration-responsibilities section to 8.10 chart README ([#6675](https://github.com/camunda/camunda-platform-helm/issues/6675)) ([4a99d9a](https://github.com/camunda/camunda-platform-helm/commit/4a99d9a27719919f6c058ef7e32372ee3c1dadab))
* clarify configMap describes the mounted ConfigMap volume settings, not config content ([#6604](https://github.com/camunda/camunda-platform-helm/issues/6604)) ([5713ac4](https://github.com/camunda/camunda-platform-helm/commit/5713ac44724416a3703d3114e728b871c5ce6bf9))
* remove stale Console/Web Modeler references after Camunda Hub consolidation ([#6537](https://github.com/camunda/camunda-platform-helm/issues/6537)) ([b943ceb](https://github.com/camunda/camunda-platform-helm/commit/b943ceb156a37419ed5ebd7b1ba12ee872c4dbf7))
* remove unsupported none auth method from orchestration and connectors values ([#6597](https://github.com/camunda/camunda-platform-helm/issues/6597)) ([f288012](https://github.com/camunda/camunda-platform-helm/commit/f2880128253437f3e8337e1474a0b9ac335ab731))
* signpost deploy-camunda config surface for external users ([#6564](https://github.com/camunda/camunda-platform-helm/issues/6564)) ([9d850bc](https://github.com/camunda/camunda-platform-helm/commit/9d850bc0ee25d5aebfcebf4685f5ec190a0e50f8))


### Dependencies

* update camunda-platform-digests ([#6494](https://github.com/camunda/camunda-platform-helm/issues/6494)) ([2e2fba5](https://github.com/camunda/camunda-platform-helm/commit/2e2fba55fc3bca97c9114fecf49df8d78e6a67a3))
* update camunda-platform-digests ([#6713](https://github.com/camunda/camunda-platform-helm/issues/6713)) ([2219961](https://github.com/camunda/camunda-platform-helm/commit/221996188bf63178b7d9886cc885938fa9bc7291))
* update camunda-platform-digests ([#6716](https://github.com/camunda/camunda-platform-helm/issues/6716)) ([2f188cc](https://github.com/camunda/camunda-platform-helm/commit/2f188ccd1883eaac6948190b3043dceaaa917e93))
* update camunda-platform-digests ([#6719](https://github.com/camunda/camunda-platform-helm/issues/6719)) ([34ccaa2](https://github.com/camunda/camunda-platform-helm/commit/34ccaa254da47125b0fcc8025d41f864f27ac88d))
* update camunda-platform-digests ([#6725](https://github.com/camunda/camunda-platform-helm/issues/6725)) ([a52fd29](https://github.com/camunda/camunda-platform-helm/commit/a52fd296cdf27a32a63f637b34a10e23e042ed16))
* update camunda-platform-digests ([#6726](https://github.com/camunda/camunda-platform-helm/issues/6726)) ([4c476d8](https://github.com/camunda/camunda-platform-helm/commit/4c476d833379190d49e9bb865d0c05ab077ad3de))
* update camunda-platform-digests ([#6729](https://github.com/camunda/camunda-platform-helm/issues/6729)) ([f7854aa](https://github.com/camunda/camunda-platform-helm/commit/f7854aa9c27d431d961b234aab58321c995b7f7d))
* update camunda-platform-digests ([#6730](https://github.com/camunda/camunda-platform-helm/issues/6730)) ([51ed313](https://github.com/camunda/camunda-platform-helm/commit/51ed31304871fcc728b5d195f3fdaa9a91f42be0))
* update camunda-platform-digests ([#6738](https://github.com/camunda/camunda-platform-helm/issues/6738)) ([be987fd](https://github.com/camunda/camunda-platform-helm/commit/be987fd95d170609fa1df7e29afbbae12ad47961))
* update camunda-platform-digests ([#6754](https://github.com/camunda/camunda-platform-helm/issues/6754)) ([239fc32](https://github.com/camunda/camunda-platform-helm/commit/239fc3260ad2d5eaf4cb855c7c9c53e30e23ec5c))
* update camunda-platform-images (patch) ([#6744](https://github.com/camunda/camunda-platform-helm/issues/6744)) ([23a3e0a](https://github.com/camunda/camunda-platform-helm/commit/23a3e0a18db3f6a8ed22006fb260c69da5585479))
* update camunda-platform-images (patch) ([#6777](https://github.com/camunda/camunda-platform-helm/issues/6777)) ([1f75621](https://github.com/camunda/camunda-platform-helm/commit/1f75621da4db53899d34b112f8841300a246e1e4))
* update camunda-platform-images (patch) ([#6799](https://github.com/camunda/camunda-platform-helm/issues/6799)) ([b0b006b](https://github.com/camunda/camunda-platform-helm/commit/b0b006be9f9eb9d6680244bee4ab8cdffed56a05))
* update camunda/camunda docker tag to v8.10.0-alpha4 ([#6782](https://github.com/camunda/camunda-platform-helm/issues/6782)) ([1f6eb0c](https://github.com/camunda/camunda-platform-helm/commit/1f6eb0cfaa8486a30bb0b9ccf960f5be3b6f9237))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 628b704 ([#6775](https://github.com/camunda/camunda-platform-helm/issues/6775)) ([b3e297b](https://github.com/camunda/camunda-platform-helm/commit/b3e297bb107e460d6da383e78e5723c707520589))
* update camunda/connectors-bundle:8.10-snapshot docker digest to 9e0acc4 ([#6755](https://github.com/camunda/camunda-platform-helm/issues/6755)) ([e47494b](https://github.com/camunda/camunda-platform-helm/commit/e47494b9ed9c164cbd16497e54ff361d06299e40))
* update camunda/connectors-bundle:8.10-snapshot docker digest to a6aea74 ([#6793](https://github.com/camunda/camunda-platform-helm/issues/6793)) ([e79fb2a](https://github.com/camunda/camunda-platform-helm/commit/e79fb2a7014552900fa68a55218bafca252fe338))
* update camunda/connectors-bundle:8.10-snapshot docker digest to bca823a ([#6739](https://github.com/camunda/camunda-platform-helm/issues/6739)) ([eb73c30](https://github.com/camunda/camunda-platform-helm/commit/eb73c305db423dc18596214fceb87552d66ea817))
* update camunda/connectors-bundle:8.10-snapshot docker digest to da85cb9 ([#6750](https://github.com/camunda/camunda-platform-helm/issues/6750)) ([8fb9293](https://github.com/camunda/camunda-platform-helm/commit/8fb9293f8f2871654c050f8a412aefa43edbf8e4))
* update camunda/console:8.10-snapshot docker digest to a202e9e ([#6771](https://github.com/camunda/camunda-platform-helm/issues/6771)) ([8d69b87](https://github.com/camunda/camunda-platform-helm/commit/8d69b8735047b16b5ea35781b113faefdd03f862))
* update camunda/optimize:8.10-snapshot docker digest to 2279fb9 ([#6715](https://github.com/camunda/camunda-platform-helm/issues/6715)) ([1182e50](https://github.com/camunda/camunda-platform-helm/commit/1182e5025424a1d5273ae04bc2f140b914d5dc07))
* update module golang.org/x/crypto to v0.52.0 [security] ([#6538](https://github.com/camunda/camunda-platform-helm/issues/6538)) ([619ea17](https://github.com/camunda/camunda-platform-helm/commit/619ea17cf0b69ba9bc5eedcf15d9cc9c7b771266))
* update patch-updates (patch) ([#6575](https://github.com/camunda/camunda-platform-helm/issues/6575)) ([ba9b3e6](https://github.com/camunda/camunda-platform-helm/commit/ba9b3e6b07eb7a754bc47636d8033cbcfb8b0ab0))
* update patch-updates (patch) ([#6625](https://github.com/camunda/camunda-platform-helm/issues/6625)) ([e673379](https://github.com/camunda/camunda-platform-helm/commit/e673379119693e926e0f8e35ec9816690f5a2c40))


### Refactors

* hoist camundaHub.webModeler.* and console overrides to the camundaHub.* parent ([#6539](https://github.com/camunda/camunda-platform-helm/issues/6539)) ([777a07b](https://github.com/camunda/camunda-platform-helm/commit/777a07bb56ed12e51e7d5789ac94c0d18a9f49f8))

## [15.0.0-alpha3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha2...camunda-platform-8.10-15.0.0-alpha3) (2026-07-08)


### Features

* **8.10:** deprecate app-config proxy keys in favor of extraConfiguration ([#6317](https://github.com/camunda/camunda-platform-helm/issues/6317)) ([7428e1d](https://github.com/camunda/camunda-platform-helm/commit/7428e1d9ecb975faf091ba5deed39d92d4752231))
* adjust modeler cluster defaults for console migration ([#6390](https://github.com/camunda/camunda-platform-helm/issues/6390)) ([1182d76](https://github.com/camunda/camunda-platform-helm/commit/1182d76492c57a08422015660e4a1425acd0b80c))
* rename cluster config types webModelerWebApp→hub, orchestrationIdentity→admin ([#6490](https://github.com/camunda/camunda-platform-helm/issues/6490)) ([6f4ffc7](https://github.com/camunda/camunda-platform-helm/commit/6f4ffc75a11ac47eba3f6f3357574b07c8a12e77))


### Bug Fixes

* **8.10:** back Web Modeler restapi /tmp with a per-pod ephemeral volume ([#6406](https://github.com/camunda/camunda-platform-helm/issues/6406)) ([c7f2916](https://github.com/camunda/camunda-platform-helm/commit/c7f2916f3a1c8e01692945c4fe79df814dc1c08e))
* **8.10:** complete Camunda Hub consolidation deprecations for console/webModeler ([#6511](https://github.com/camunda/camunda-platform-helm/issues/6511)) ([d558901](https://github.com/camunda/camunda-platform-helm/commit/d558901fbc9ce490d46d5ba5c6ba0ab8099ff001))
* **8.10:** harden caBundle truststore init container for air-gapped & OpenShift ([#6292](https://github.com/camunda/camunda-platform-helm/issues/6292)) ([38f6791](https://github.com/camunda/camunda-platform-helm/commit/38f6791fb2645e834fc79cfb91bf5d6adf00d1ec))
* **8.10:** trust caBundle CA in console via NODE_EXTRA_CA_CERTS + CRLF-safe init ([#6371](https://github.com/camunda/camunda-platform-helm/issues/6371)) ([3e8d2b4](https://github.com/camunda/camunda-platform-helm/commit/3e8d2b45a97391bd30b58b1a09d6716f81b1b756))
* align deployment PVC claimName casing to webmodeler-data in 8.9 and 8.10 ([#5887](https://github.com/camunda/camunda-platform-helm/issues/5887)) ([13e5438](https://github.com/camunda/camunda-platform-helm/commit/13e54382292c63dfbf366141843eb040a4d2d91a))
* configure index replicas for the legacy Zeebe ES/OS exporter ([#6431](https://github.com/camunda/camunda-platform-helm/issues/6431)) ([367cb08](https://github.com/camunda/camunda-platform-helm/commit/367cb08b9574b5c719e065a3c4ec6df115d04abf))
* fail clearly when an image override has an empty tag and no digest ([#6462](https://github.com/camunda/camunda-platform-helm/issues/6462)) ([3fdbe6e](https://github.com/camunda/camunda-platform-helm/commit/3fdbe6eee6541121329b2cb03d848963ffeaa143))
* remove obsolete backup.webapps workaround when RDBMS is enabled ([#6396](https://github.com/camunda/camunda-platform-helm/issues/6396)) ([0806cad](https://github.com/camunda/camunda-platform-helm/commit/0806cad46af841f9c4332e44eaeef50e425af15d))
* **schema:** cover keys shipped by default values.yaml across 8.8/8.9/8.10 ([#6402](https://github.com/camunda/camunda-platform-helm/issues/6402)) ([e7091f2](https://github.com/camunda/camunda-platform-helm/commit/e7091f272484711d426d0d1bb86713fe833dfc0a))
* support Orchestration gRPC TLS endpoints ([#6280](https://github.com/camunda/camunda-platform-helm/issues/6280)) ([faa57dd](https://github.com/camunda/camunda-platform-helm/commit/faa57dd935ddc382655a52f52a4fba790db1dcc0))
* surface deprecation warnings on the gitops render path ([#6530](https://github.com/camunda/camunda-platform-helm/issues/6530)) ([7dd8905](https://github.com/camunda/camunda-platform-helm/commit/7dd89052c300a0c5146f0cc6f49b69a8be810271))


### Documentation

* clarify disabling Optimize/legacy exporter requires an actuator disable ([#6455](https://github.com/camunda/camunda-platform-helm/issues/6455)) ([c3537ef](https://github.com/camunda/camunda-platform-helm/commit/c3537ef4443c02d21d7c0cf222675163ee887e04))
* clarify irsa.enabled disables static credential injection for IRSA and Pod Identity [ready] ([#6519](https://github.com/camunda/camunda-platform-helm/issues/6519)) ([5dc663a](https://github.com/camunda/camunda-platform-helm/commit/5dc663abda080863fd743e290e14f7619acccca0))


### Dependencies

* update camunda-platform-images (patch) ([#6154](https://github.com/camunda/camunda-platform-helm/issues/6154)) ([2598594](https://github.com/camunda/camunda-platform-helm/commit/2598594cff5b3936e3f4478c679d4f8b4087235a))
* update camunda-platform-images (patch) ([#6515](https://github.com/camunda/camunda-platform-helm/issues/6515)) ([6de8336](https://github.com/camunda/camunda-platform-helm/commit/6de8336137e7098e7e0c82d7ee3d70f757691785))
* update camunda-platform-images (patch) ([#6534](https://github.com/camunda/camunda-platform-helm/issues/6534)) ([c5f4544](https://github.com/camunda/camunda-platform-helm/commit/c5f45448579968dd0a543743db63eb23d1c9ec0b))
* update camunda-platform-images to v8.10.0-alpha3 ([#6517](https://github.com/camunda/camunda-platform-helm/issues/6517)) ([d5848ce](https://github.com/camunda/camunda-platform-helm/commit/d5848ce7c925f048758aefb68b64dd7ccb8450dc))
* update module golang.org/x/net to v0.55.0 [security] ([#6504](https://github.com/camunda/camunda-platform-helm/issues/6504)) ([0014dfb](https://github.com/camunda/camunda-platform-helm/commit/0014dfbf7757e665ccaaf6049d8811e94a8b75be))
* update patch-updates (patch) ([#6289](https://github.com/camunda/camunda-platform-helm/issues/6289)) ([2164f17](https://github.com/camunda/camunda-platform-helm/commit/2164f176bc967536bb9c9b1f279d9201f0711f50))

## [15.0.0-alpha2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha1...camunda-platform-8.10-15.0.0-alpha2) (2026-06-04)


### Features

* **8.10:** [TLS A2] add rdbms-self-signed CI scenario for in-cluster TLS validation ([#6036](https://github.com/camunda/camunda-platform-helm/issues/6036)) ([f2d9531](https://github.com/camunda/camunda-platform-helm/commit/f2d9531b42c0aa4a3d45eb976e67d9e8bebdfe74))
* **8.10:** [TLS B1] add global.tls.caBundle helper for OS-level CA injection part 1 of helm[#3498](https://github.com/camunda/camunda-platform-helm/issues/3498) ([#6039](https://github.com/camunda/camunda-platform-helm/issues/6039)) ([c677de2](https://github.com/camunda/camunda-platform-helm/commit/c677de29eb9ce50c0fa223716d994469ab0864b9))
* **8.10:** [TLS B2] add init-container truststore import — closes helm[#3498](https://github.com/camunda/camunda-platform-helm/issues/3498) for JVM clients ([#6040](https://github.com/camunda/camunda-platform-helm/issues/6040)) ([4ec15f8](https://github.com/camunda/camunda-platform-helm/commit/4ec15f8bc49babce8e8d6bc224ff77a79be533cc))
* **8.10:** [TLS D] add values-tls.yaml customer overlay + quickstart doc ([#6042](https://github.com/camunda/camunda-platform-helm/issues/6042)) ([63e4f4a](https://github.com/camunda/camunda-platform-helm/commit/63e4f4a735135f14df5e1167859306a0da5e9747))
* **8.10:** [TLS F] deprecate legacy per-component JKS truststore fields ([#6050](https://github.com/camunda/camunda-platform-helm/issues/6050)) ([0cf7375](https://github.com/camunda/camunda-platform-helm/commit/0cf73754ab2cc51509121425f575f4ee9b93d7bf))
* **8.10:** add global.gateway.namespace to support cross-namespace Gateway parentRefs ([#6174](https://github.com/camunda/camunda-platform-helm/issues/6174)) ([a47a4f1](https://github.com/camunda/camunda-platform-helm/commit/a47a4f15337a5245bba1df55d984cabc408a268c))
* **8.10:** add orchestration.hostNetwork value ([#6210](https://github.com/camunda/camunda-platform-helm/issues/6210)) ([7e3cce1](https://github.com/camunda/camunda-platform-helm/commit/7e3cce1ebe15678c92d4afc3eeb12e0257fa926f))
* **8.10:** fail early when Helm CLI &lt; v4 is used with chart 15.x ([#6156](https://github.com/camunda/camunda-platform-helm/issues/6156)) ([9eab821](https://github.com/camunda/camunda-platform-helm/commit/9eab82105be30605537e8164fc30b538400d081c))
* added service account labels ([#5877](https://github.com/camunda/camunda-platform-helm/issues/5877)) ([a616db5](https://github.com/camunda/camunda-platform-helm/commit/a616db54ef09b5f45ca1db868bc7918b05b18c7c))
* explicit lifecycle fixtures in ci-test-config.yaml ([#6103](https://github.com/camunda/camunda-platform-helm/issues/6103)) ([027f327](https://github.com/camunda/camunda-platform-helm/commit/027f327aae50a2e968912efe939153f59fab6991))


### Bug Fixes

* **8.10:** align camunda hub service account gating ([#6294](https://github.com/camunda/camunda-platform-helm/issues/6294)) ([2952d90](https://github.com/camunda/camunda-platform-helm/commit/2952d9062d96d8e6daaa3eec3164ce9e9cd5a9ca))
* **8.8,8.9,8.10:** allow Recreate strategy for Web Modeler persistence ([#6014](https://github.com/camunda/camunda-platform-helm/issues/6014)) ([2ef2760](https://github.com/camunda/camunda-platform-helm/commit/2ef27600438e33e23552be8152399d3a7bd53307))
* **8.8:** add missing qa-document-store-upg backward-compat scenario ([#6061](https://github.com/camunda/camunda-platform-helm/issues/6061)) ([a3b424d](https://github.com/camunda/camunda-platform-helm/commit/a3b424d5b0d5931d933b40ce178ed03807e986c2))
* **8.9,8.10:** expose cpu keys in connectors/console resources schema ([#6229](https://github.com/camunda/camunda-platform-helm/issues/6229)) ([2d67c82](https://github.com/camunda/camunda-platform-helm/commit/2d67c82d4d50487c70ba477cb800f9f51fd2ac7a))
* align upload size with Zeebe message limits ([#6279](https://github.com/camunda/camunda-platform-helm/issues/6279)) ([f61f37c](https://github.com/camunda/camunda-platform-helm/commit/f61f37c7cecdb073d4330a6a15f0c57fec0f1f78))
* **ci:** remove $FLOW suffix from opensearch-embedded index prefixes in 8.8/8.9/8.10 ([#6179](https://github.com/camunda/camunda-platform-helm/issues/6179)) ([ef9c97c](https://github.com/camunda/camunda-platform-helm/commit/ef9c97c05d51a458f24d00eccd402b8c2adfba7a))
* guard legacy ES exporter on global.elasticsearch.enabled ([#6244](https://github.com/camunda/camunda-platform-helm/issues/6244)) ([8a96247](https://github.com/camunda/camunda-platform-helm/commit/8a96247db85844273b2509e7cd7d85629b1dffe8))
* normalize trailing whitespace in golden file writer ([#6159](https://github.com/camunda/camunda-platform-helm/issues/6159)) ([e3ab8f5](https://github.com/camunda/camunda-platform-helm/commit/e3ab8f555626bfc00b1f9ff6f98999148ffc2b3e))
* **schema:** allow multiregion, env valueFrom subkeys, and sub-chart imagePullSecrets ([#6234](https://github.com/camunda/camunda-platform-helm/issues/6234)) ([368b4ac](https://github.com/camunda/camunda-platform-helm/commit/368b4ac9c6b3031b21d1674df14c32c030308c7f))
* test Helm 3 or 4 and use helm v4 for dev ([#5918](https://github.com/camunda/camunda-platform-helm/issues/5918)) ([8ddffec](https://github.com/camunda/camunda-platform-helm/commit/8ddffec8afa14e000b63f7d4033d3fc72e095d6c))
* update image tags to 8.10.0-alpha1 ([#6148](https://github.com/camunda/camunda-platform-helm/issues/6148)) ([9b0717a](https://github.com/camunda/camunda-platform-helm/commit/9b0717a742d3e952aa2a3b368cb63ae33cb583ba))


### Documentation

* **8.10:** document bitnami removal and add removal ADR ([#6278](https://github.com/camunda/camunda-platform-helm/issues/6278)) ([dcc8e77](https://github.com/camunda/camunda-platform-helm/commit/dcc8e77c1c8a020bc08cb3528aef10ea69dc1856))
* **8.10:** mark chart 15.x as Helm v4 only ([#6170](https://github.com/camunda/camunda-platform-helm/issues/6170)) ([62a3628](https://github.com/camunda/camunda-platform-helm/commit/62a3628222ef7298de0ccbc30caa8301ae58b7d0))


### Dependencies

* update hashicorp/vault-action action to v4 ([#6176](https://github.com/camunda/camunda-platform-helm/issues/6176)) ([5c4f611](https://github.com/camunda/camunda-platform-helm/commit/5c4f611acff4d3bcdea89ae8e6e5706078fb06fb))
* update module github.com/gruntwork-io/terratest to v1 ([#6157](https://github.com/camunda/camunda-platform-helm/issues/6157)) ([eaf63e7](https://github.com/camunda/camunda-platform-helm/commit/eaf63e750cd23490b8b0cc1dc01b4ffcf41d2be5))
* update module github.com/jackc/pgx/v5 to v5.9.2 [security] ([#5843](https://github.com/camunda/camunda-platform-helm/issues/5843)) ([b37bb34](https://github.com/camunda/camunda-platform-helm/commit/b37bb34c7b90ed6187598c92f6a0069801a810dc))
* update patch-updates (patch) ([#5837](https://github.com/camunda/camunda-platform-helm/issues/5837)) ([baee40a](https://github.com/camunda/camunda-platform-helm/commit/baee40afccd73d91a8943f2723017ee80116bc41))


### Refactors

* **8.10:** drop bundled Bitnami subcharts ([#6146](https://github.com/camunda/camunda-platform-helm/issues/6146)) ([4374cff](https://github.com/camunda/camunda-platform-helm/commit/4374cff37d2e3b7cfaa2e661b0893705e5fbc14e))
* **8.10:** drop camundaPlatform.toYamlPretty helm v3 compat wrapper ([#6169](https://github.com/camunda/camunda-platform-helm/issues/6169)) ([aaaf6ae](https://github.com/camunda/camunda-platform-helm/commit/aaaf6aec6a3a075c674b36be2bbb32886cf9a90d))
* **8.10:** drop orphan helpers and guard keycloak release info ([#6277](https://github.com/camunda/camunda-platform-helm/issues/6277)) ([c5a0c3b](https://github.com/camunda/camunda-platform-helm/commit/c5a0c3b1ff231d2b1aff9e0b6382cadb3c2f4f8d))
* **8.10:** migrate console and webModeler values under camundaHub namespace [1/6] ([#6223](https://github.com/camunda/camunda-platform-helm/issues/6223)) ([d9ecf02](https://github.com/camunda/camunda-platform-helm/commit/d9ecf02477303ecc3d5db39a7facf7376a7f4b00))

## [15.0.0-alpha1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.10-15.0.0-alpha0...camunda-platform-8.10-15.0.0-alpha1) (2026-05-12)


### Features

* **8.10:** support password field for jks ([#5994](https://github.com/camunda/camunda-platform-helm/issues/5994)) ([dd89358](https://github.com/camunda/camunda-platform-helm/commit/dd89358a497ca1e03bdd2c16f2f1254683fc9812))
* add companion chart deployment support to deploy-camunda ([#5979](https://github.com/camunda/camunda-platform-helm/issues/5979)) ([b52f467](https://github.com/camunda/camunda-platform-helm/commit/b52f467af948aa1ed685646a8b91d6d2f9349110))
* add MCP feature scenario for 8.10 integration tests ([#5813](https://github.com/camunda/camunda-platform-helm/issues/5813)) ([a6075a4](https://github.com/camunda/camunda-platform-helm/commit/a6075a4940640801bceee5be1707c336de0bc09f))
* add springImport flag to extraConfiguration entries ([#5629](https://github.com/camunda/camunda-platform-helm/issues/5629)) ([d1c901c](https://github.com/camunda/camunda-platform-helm/commit/d1c901c00ff4388ceccadc38881cc83e9fc451f6))
* add tpl rendering for global identity auth URL values ([#5508](https://github.com/camunda/camunda-platform-helm/issues/5508)) ([4eb3b5c](https://github.com/camunda/camunda-platform-helm/commit/4eb3b5cda6914d7578ffd965772d772a6b52f51d))
* add tpl rendering for global.identity.keycloak.url.host in charts 8.8-8.10 ([#5605](https://github.com/camunda/camunda-platform-helm/issues/5605)) ([f2cb881](https://github.com/camunda/camunda-platform-helm/commit/f2cb881e40ef84333ca646794e4efce79ab67d1b))
* consolidate webModeler and console into camundaHub for 8.10 ([#5421](https://github.com/camunda/camunda-platform-helm/issues/5421)) ([66a0221](https://github.com/camunda/camunda-platform-helm/commit/66a0221ac65a4e9a02afd0e6a7c2d6e08cb10fd8))
* **doc-handling:** add azure doc handling helm chart integration ([#5370](https://github.com/camunda/camunda-platform-helm/issues/5370)) ([874895c](https://github.com/camunda/camunda-platform-helm/commit/874895c58ae0406feb644b21cdb34a5027182abf))
* update Admin webapp URL ([#5724](https://github.com/camunda/camunda-platform-helm/issues/5724)) ([922bc3c](https://github.com/camunda/camunda-platform-helm/commit/922bc3cd26a330af1c2e5150d484ac55900cc58d))


### Bug Fixes

* **8.10:** remove duplicate Optimize env vars in OpenSearch CI values ([#6013](https://github.com/camunda/camunda-platform-helm/issues/6013)) ([9bec749](https://github.com/camunda/camunda-platform-helm/commit/9bec74905aa3aaa39f208f6326072fd075256102))
* **8.10:** remove legacy ingress.kubernetes.io/rewrite-target annotation ([#5436](https://github.com/camunda/camunda-platform-helm/issues/5436)) ([b873e6a](https://github.com/camunda/camunda-platform-helm/commit/b873e6a0d32c5d0f489041d130f667729faa076c))
* **8.10:** route QA image-tag overrides through legacy webModeler/console keys ([#6019](https://github.com/camunda/camunda-platform-helm/issues/6019)) ([493b4ff](https://github.com/camunda/camunda-platform-helm/commit/493b4ff37c517a6d9e8ba4743d07f753b084b4e3))
* add aws-enabled property to secondary-storage config ([#5498](https://github.com/camunda/camunda-platform-helm/issues/5498)) ([daafbf4](https://github.com/camunda/camunda-platform-helm/commit/daafbf4e390d79edb81ef672921191cb210969b9))
* add env vars to web-modeler restapi deployment for Spring Boot 4.0.4 compatibility ([#5525](https://github.com/camunda/camunda-platform-helm/issues/5525)) ([3c94684](https://github.com/camunda/camunda-platform-helm/commit/3c94684e6b4795d41d6cec3479f2e5388550ac2c))
* add missing properties and annotations to values.schema.json ([#5938](https://github.com/camunda/camunda-platform-helm/issues/5938)) ([6c39f8a](https://github.com/camunda/camunda-platform-helm/commit/6c39f8a12b3ea3ead768674b4d09bdbff388d411))
* **ci:** add modular-upgrade-minor entries for MT and DocumentStore upgrades ([#6069](https://github.com/camunda/camunda-platform-helm/issues/6069)) ([e32f205](https://github.com/camunda/camunda-platform-helm/commit/e32f205c1f349916ff38420e1f18bdbf07aae2af))
* **ci:** add qaosupg modular-upgrade-minor entries for 8.9 and 8.10 ([#6066](https://github.com/camunda/camunda-platform-helm/issues/6066)) ([55407b1](https://github.com/camunda/camunda-platform-helm/commit/55407b11f37e9f1f0b55154a6ffa849da1e50108))
* **ci:** apply SNAPSHOT image tags to 8.8 OpenSearch QA scenarios ([#6097](https://github.com/camunda/camunda-platform-helm/issues/6097)) ([65ad7a4](https://github.com/camunda/camunda-platform-helm/commit/65ad7a4dc14d65b1be6d54ee0250c2967a78bc5b))
* **ci:** bump Keycloak PostgreSQL CPU for reliable startup on EKS ([#6070](https://github.com/camunda/camunda-platform-helm/issues/6070)) ([58d71d6](https://github.com/camunda/camunda-platform-helm/commit/58d71d63deaa33cb6c10894d76aacfa91bde6d2b))
* **ci:** extend nightly matrix coverage for missing platform/flow combinations ([#6064](https://github.com/camunda/camunda-platform-helm/issues/6064)) ([05e1f6d](https://github.com/camunda/camunda-platform-helm/commit/05e1f6d2fe50c9409970cfbcb35faaefe83c7656))
* **ci:** lower Optimize tenant cache minFetchIntervalSeconds in multitenancy integration tests ([#5379](https://github.com/camunda/camunda-platform-helm/issues/5379)) ([6d2d51a](https://github.com/camunda/camunda-platform-helm/commit/6d2d51ab0da82186b843c726b0d3c6410e5bf377))
* consolidated-auth should be disabled ([#5653](https://github.com/camunda/camunda-platform-helm/issues/5653)) ([3db0ea3](https://github.com/camunda/camunda-platform-helm/commit/3db0ea35726e8553ef7ddfa1881316725b7385cc))
* fix links in helpers 8.9+ to upgrade docs ([#5640](https://github.com/camunda/camunda-platform-helm/issues/5640)) ([ffee38b](https://github.com/camunda/camunda-platform-helm/commit/ffee38bc921e7ea8852288d7baf3561c8413abbc))
* keep persistence enabled in web modeler postgresql ([#5926](https://github.com/camunda/camunda-platform-helm/issues/5926)) ([367aa80](https://github.com/camunda/camunda-platform-helm/commit/367aa80aebcd50191f2b655a71396728dc0e6371))
* optimize prefix defaults to empty so global.elasticsearch.prefix is respected ([#5530](https://github.com/camunda/camunda-platform-helm/issues/5530)) ([71ca6fc](https://github.com/camunda/camunda-platform-helm/commit/71ca6fcadcf00458c9958027dc23377eaae77b30))
* **orchestration:** restore mapping-rules rendering in 8.9 and 8.10 ([#5563](https://github.com/camunda/camunda-platform-helm/issues/5563)) ([ebd6733](https://github.com/camunda/camunda-platform-helm/commit/ebd67335ff9f2463fcbf5e22e751c3f3f7b84cc2))
* reference bitnami subcharts internally rather than relying on external repositories ([#5565](https://github.com/camunda/camunda-platform-helm/issues/5565)) ([f59f837](https://github.com/camunda/camunda-platform-helm/commit/f59f837d1b901909cde938b281873c12fe947a1c))
* Remove importer from 8.9 and 8.10 ([#5709](https://github.com/camunda/camunda-platform-helm/issues/5709)) ([e65dee1](https://github.com/camunda/camunda-platform-helm/commit/e65dee192017f7d7cd62effd96a44f6ba41a3324))
* resolve SM nightly upgrade scenario failures for groups 2-4 ([#5984](https://github.com/camunda/camunda-platform-helm/issues/5984)) ([1b1e8e4](https://github.com/camunda/camunda-platform-helm/commit/1b1e8e44f49c5c247239c5a3e2d2bbf98c2273e3))
* restore backward compatibility for 3rd party e2e callers and fix 8.9 documentstore corruption ([#5448](https://github.com/camunda/camunda-platform-helm/issues/5448)) ([22d2574](https://github.com/camunda/camunda-platform-helm/commit/22d2574c03c9b89f8a3ed1ccd0102857c8598b52))
* set basic.allow-unauthenticated-api-access on unprotectedApi ([#5618](https://github.com/camunda/camunda-platform-helm/issues/5618)) ([4e6cc4e](https://github.com/camunda/camunda-platform-helm/commit/4e6cc4e29ea06673a1322a74c06b50ea604ff94c))
* skip initial-contact-points generation for multi-region deployments in 8.9 and 8.10 ([#5647](https://github.com/camunda/camunda-platform-helm/issues/5647)) ([4478b1a](https://github.com/camunda/camunda-platform-helm/commit/4478b1ad8b25a25602491e4bcaef4bbfe83bd676))
* update 8.10 chart image tags from stale alpha to stable 8.9 releases ([#5889](https://github.com/camunda/camunda-platform-helm/issues/5889)) ([3fc2181](https://github.com/camunda/camunda-platform-helm/commit/3fc2181a2bff700d53af72f04b5b6ea82978d9ca))
* use dedicated liveness endpoint for orchestration app ([#5458](https://github.com/camunda/camunda-platform-helm/issues/5458)) ([5d5e3d9](https://github.com/camunda/camunda-platform-helm/commit/5d5e3d949e393a3928e4905c35b3e8e1d190e379))
* use internal cluster url for connectors in console release info ([#5767](https://github.com/camunda/camunda-platform-helm/issues/5767)) ([aaf5ba9](https://github.com/camunda/camunda-platform-helm/commit/aaf5ba9443fbf738a0ac254f2cab1ffa6a35a2ca))


### Documentation

* add commented example for orchestration.security.initialization.authorizations ([#5840](https://github.com/camunda/camunda-platform-helm/issues/5840)) ([56633ff](https://github.com/camunda/camunda-platform-helm/commit/56633ff6aa8c6896d780292701dde07391d99f84))
* clarify use of index settings in values.yaml ([#5416](https://github.com/camunda/camunda-platform-helm/issues/5416)) ([21c79b9](https://github.com/camunda/camunda-platform-helm/commit/21c79b9064ac1c39eaf3ec19e040c4e51e93fbe7))
* clarify when custom urls take effect ([#5559](https://github.com/camunda/camunda-platform-helm/issues/5559)) ([29d59d7](https://github.com/camunda/camunda-platform-helm/commit/29d59d7222b75d0f6a2a0830c937a60162e30e26))


### Dependencies

* update camunda-platform-digests ([#5368](https://github.com/camunda/camunda-platform-helm/issues/5368)) ([b174e5a](https://github.com/camunda/camunda-platform-helm/commit/b174e5ab825a3d2741e6815f2d4c6048d243bef0))
* update camunda-platform-digests ([#5371](https://github.com/camunda/camunda-platform-helm/issues/5371)) ([4a7ab95](https://github.com/camunda/camunda-platform-helm/commit/4a7ab950a0b5b771a582bfa8bf218352b44e3330))
* update camunda-platform-digests ([#5385](https://github.com/camunda/camunda-platform-helm/issues/5385)) ([ab85492](https://github.com/camunda/camunda-platform-helm/commit/ab854926d65dcdef361f534813a3b74c9b02938f))
* update camunda-platform-digests ([#5388](https://github.com/camunda/camunda-platform-helm/issues/5388)) ([18d99e3](https://github.com/camunda/camunda-platform-helm/commit/18d99e35be3db0262c36da6bd7149cf11bef5f72))
* update camunda-platform-digests ([#5392](https://github.com/camunda/camunda-platform-helm/issues/5392)) ([3513bca](https://github.com/camunda/camunda-platform-helm/commit/3513bcac48053d1c8175511e480949fea5247b2f))
* update camunda-platform-digests ([#5393](https://github.com/camunda/camunda-platform-helm/issues/5393)) ([bb72324](https://github.com/camunda/camunda-platform-helm/commit/bb72324ef6c8d1a6abbeb530a9aeca0ec7695f9e))
* update camunda-platform-digests ([#5397](https://github.com/camunda/camunda-platform-helm/issues/5397)) ([f9bb613](https://github.com/camunda/camunda-platform-helm/commit/f9bb613f83bac78b1d064c3a5fe2a9eebb4098c9))
* update camunda-platform-digests ([#5402](https://github.com/camunda/camunda-platform-helm/issues/5402)) ([23e1038](https://github.com/camunda/camunda-platform-helm/commit/23e1038f19f8dd5f582aaf9677a49e6805f5de3b))
* update camunda-platform-digests ([#5408](https://github.com/camunda/camunda-platform-helm/issues/5408)) ([e897cd9](https://github.com/camunda/camunda-platform-helm/commit/e897cd980453af6fb53c16b2fdbe4e538115a4e3))
* update camunda-platform-digests ([#5409](https://github.com/camunda/camunda-platform-helm/issues/5409)) ([a1787cf](https://github.com/camunda/camunda-platform-helm/commit/a1787cf072b8958c5bdb84781b587b5297b1d65f))
* update camunda-platform-digests ([#5411](https://github.com/camunda/camunda-platform-helm/issues/5411)) ([ef0a118](https://github.com/camunda/camunda-platform-helm/commit/ef0a118b0164ea8e47712660edb4789199ab5f3d))
* update camunda-platform-digests ([#5414](https://github.com/camunda/camunda-platform-helm/issues/5414)) ([ffa4086](https://github.com/camunda/camunda-platform-helm/commit/ffa40863f943b1b799e9ffa2e01fa157827b5b11))
* update camunda-platform-digests ([#5415](https://github.com/camunda/camunda-platform-helm/issues/5415)) ([407bee2](https://github.com/camunda/camunda-platform-helm/commit/407bee2079a8496358de3c2de0477ae67b50b16c))
* update camunda-platform-digests ([#5418](https://github.com/camunda/camunda-platform-helm/issues/5418)) ([2d68356](https://github.com/camunda/camunda-platform-helm/commit/2d68356c81e7825a54eb1736d0a6c8ac96a81e19))
* update camunda-platform-digests ([#5419](https://github.com/camunda/camunda-platform-helm/issues/5419)) ([8fff570](https://github.com/camunda/camunda-platform-helm/commit/8fff570e9c3c6b42b20afba24375f1d6e3a608f1))
* update camunda-platform-digests ([#5422](https://github.com/camunda/camunda-platform-helm/issues/5422)) ([b06f93a](https://github.com/camunda/camunda-platform-helm/commit/b06f93a7587d3051f8346067eee80e7ff72b72d4))
* update camunda-platform-digests ([#5428](https://github.com/camunda/camunda-platform-helm/issues/5428)) ([a708d1b](https://github.com/camunda/camunda-platform-helm/commit/a708d1b0ceeb8154f9520658c5858701f48d576e))
* update camunda-platform-digests ([#5429](https://github.com/camunda/camunda-platform-helm/issues/5429)) ([e16c7ed](https://github.com/camunda/camunda-platform-helm/commit/e16c7ed9a4a5166b4c5fa1485476ab20c24b2bed))
* update camunda-platform-digests ([#5430](https://github.com/camunda/camunda-platform-helm/issues/5430)) ([ea5df2f](https://github.com/camunda/camunda-platform-helm/commit/ea5df2f5ab2fb85110bb16a7126b7dcb6d56c09f))
* update camunda-platform-digests ([#5434](https://github.com/camunda/camunda-platform-helm/issues/5434)) ([18421f0](https://github.com/camunda/camunda-platform-helm/commit/18421f07a8cb164b8ba9838feaeb5bc7baff167a))
* update camunda-platform-digests ([#5442](https://github.com/camunda/camunda-platform-helm/issues/5442)) ([999a02e](https://github.com/camunda/camunda-platform-helm/commit/999a02e3a66bcc799f1c08f881d2c9a7c2523681))
* update camunda-platform-digests ([#5443](https://github.com/camunda/camunda-platform-helm/issues/5443)) ([a1d3952](https://github.com/camunda/camunda-platform-helm/commit/a1d3952d09d0361f79ed684a97b0b936be299397))
* update camunda-platform-digests ([#5460](https://github.com/camunda/camunda-platform-helm/issues/5460)) ([3e800ad](https://github.com/camunda/camunda-platform-helm/commit/3e800ad8387dc35be97c670c0ec298dc00542fa7))
* update camunda-platform-digests ([#5461](https://github.com/camunda/camunda-platform-helm/issues/5461)) ([da02003](https://github.com/camunda/camunda-platform-helm/commit/da020037b017d9eb76698b6c2f25aee9f0f6b4b2))
* update camunda-platform-digests ([#5468](https://github.com/camunda/camunda-platform-helm/issues/5468)) ([af5a6ee](https://github.com/camunda/camunda-platform-helm/commit/af5a6ee9418feb8a376a9cb454e254e64213c5e2))
* update camunda-platform-digests ([#5469](https://github.com/camunda/camunda-platform-helm/issues/5469)) ([66fcbcf](https://github.com/camunda/camunda-platform-helm/commit/66fcbcf7c2bd0cf248ef289965f10374b018818a))
* update camunda-platform-digests ([#5473](https://github.com/camunda/camunda-platform-helm/issues/5473)) ([ed77280](https://github.com/camunda/camunda-platform-helm/commit/ed772800e30f47cdd8252d324808833683905b39))
* update camunda-platform-digests ([#5478](https://github.com/camunda/camunda-platform-helm/issues/5478)) ([7355ce5](https://github.com/camunda/camunda-platform-helm/commit/7355ce5096628efd3decf0419b8633dd8a39dfd0))
* update camunda-platform-digests ([#5480](https://github.com/camunda/camunda-platform-helm/issues/5480)) ([bc56bd6](https://github.com/camunda/camunda-platform-helm/commit/bc56bd687df2246ff1602bbd93b8cc8993689b44))
* update camunda-platform-digests ([#5481](https://github.com/camunda/camunda-platform-helm/issues/5481)) ([4e86c04](https://github.com/camunda/camunda-platform-helm/commit/4e86c04d60b3edf430908dedaeedcf63ac15bb4e))
* update camunda-platform-digests ([#5482](https://github.com/camunda/camunda-platform-helm/issues/5482)) ([33119d6](https://github.com/camunda/camunda-platform-helm/commit/33119d6e3b8a9cace1e787f64483f51d82f15cf4))
* update camunda-platform-digests ([#5484](https://github.com/camunda/camunda-platform-helm/issues/5484)) ([ac34e55](https://github.com/camunda/camunda-platform-helm/commit/ac34e553688f7b5e9efe96bad523a757d8c72183))
* update camunda-platform-digests ([#5487](https://github.com/camunda/camunda-platform-helm/issues/5487)) ([790fc1c](https://github.com/camunda/camunda-platform-helm/commit/790fc1cd6c75394903df6bc4ce5944a639abcf88))
* update camunda-platform-digests ([#5499](https://github.com/camunda/camunda-platform-helm/issues/5499)) ([731af28](https://github.com/camunda/camunda-platform-helm/commit/731af288e1337cf85209c02a12e9ce17f7d96455))
* update camunda-platform-digests ([#5503](https://github.com/camunda/camunda-platform-helm/issues/5503)) ([6ff7fb7](https://github.com/camunda/camunda-platform-helm/commit/6ff7fb78bb3ba2b3fb7157109cc486e8835b2de9))
* update camunda-platform-digests ([#5511](https://github.com/camunda/camunda-platform-helm/issues/5511)) ([ce4ec58](https://github.com/camunda/camunda-platform-helm/commit/ce4ec58b7748a2ad144b25cd3c3d31809ad8f647))
* update camunda-platform-digests ([#5513](https://github.com/camunda/camunda-platform-helm/issues/5513)) ([9f97d89](https://github.com/camunda/camunda-platform-helm/commit/9f97d8926b7f43ce678448aae194c7d167e09c1e))
* update camunda-platform-digests ([#5514](https://github.com/camunda/camunda-platform-helm/issues/5514)) ([ea737c5](https://github.com/camunda/camunda-platform-helm/commit/ea737c5ec46408d0f9cc71634375c5de237e5ec9))
* update camunda-platform-digests ([#5516](https://github.com/camunda/camunda-platform-helm/issues/5516)) ([c4a512c](https://github.com/camunda/camunda-platform-helm/commit/c4a512c2c1e457e1005c979e4854f700a96e9d46))
* update camunda-platform-digests ([#5544](https://github.com/camunda/camunda-platform-helm/issues/5544)) ([0ba73f7](https://github.com/camunda/camunda-platform-helm/commit/0ba73f7a2cb9fcd14caa7c5a6a80458d6ec6b183))
* update camunda-platform-digests ([#5550](https://github.com/camunda/camunda-platform-helm/issues/5550)) ([651b09d](https://github.com/camunda/camunda-platform-helm/commit/651b09d326ecbdd7fcff81d02c7b499769850c58))
* update camunda-platform-digests ([#5555](https://github.com/camunda/camunda-platform-helm/issues/5555)) ([c0a5032](https://github.com/camunda/camunda-platform-helm/commit/c0a5032ae94b0a3d9a82b5e84ccdc405d9f9910a))
* update camunda-platform-digests ([#5561](https://github.com/camunda/camunda-platform-helm/issues/5561)) ([13a4b9f](https://github.com/camunda/camunda-platform-helm/commit/13a4b9fe9cd4b0a99a97ad8390cdd7670a323fe6))
* update camunda-platform-digests ([#5566](https://github.com/camunda/camunda-platform-helm/issues/5566)) ([ecfd2dc](https://github.com/camunda/camunda-platform-helm/commit/ecfd2dc81caea8158c4b1ae95438f69c6220bc40))
* update camunda-platform-digests ([#5567](https://github.com/camunda/camunda-platform-helm/issues/5567)) ([b4e2cff](https://github.com/camunda/camunda-platform-helm/commit/b4e2cff06900d5c5cdf4a3fb2d34f654b6c0963b))
* update camunda-platform-digests ([#5571](https://github.com/camunda/camunda-platform-helm/issues/5571)) ([e909d42](https://github.com/camunda/camunda-platform-helm/commit/e909d428b13f7db9eb3521d859ed7828940b9071))
* update camunda-platform-digests ([#5573](https://github.com/camunda/camunda-platform-helm/issues/5573)) ([83353b6](https://github.com/camunda/camunda-platform-helm/commit/83353b6129db21dfdfeda804cc10f3ef82a248e7))
* update camunda-platform-digests ([#5576](https://github.com/camunda/camunda-platform-helm/issues/5576)) ([08f592c](https://github.com/camunda/camunda-platform-helm/commit/08f592c6e96a000cde214c1fb61be2d83e1d7a55))
* update camunda-platform-digests ([#5579](https://github.com/camunda/camunda-platform-helm/issues/5579)) ([bb19a7b](https://github.com/camunda/camunda-platform-helm/commit/bb19a7b22a52061a2986f5d4d2e0a1086475c93b))
* update camunda-platform-digests ([#5580](https://github.com/camunda/camunda-platform-helm/issues/5580)) ([515d087](https://github.com/camunda/camunda-platform-helm/commit/515d08735c900b7e78e2a33e0d355d426d7434bc))
* update camunda-platform-digests ([#5584](https://github.com/camunda/camunda-platform-helm/issues/5584)) ([ab33abc](https://github.com/camunda/camunda-platform-helm/commit/ab33abc9c69045d6a072fb133c04e9e50362b6fd))
* update camunda-platform-digests ([#5587](https://github.com/camunda/camunda-platform-helm/issues/5587)) ([2500ccb](https://github.com/camunda/camunda-platform-helm/commit/2500ccb9c7fccd4e820b907fd7b39d1f4ae2cd2d))
* update camunda-platform-digests ([#5591](https://github.com/camunda/camunda-platform-helm/issues/5591)) ([ef254f0](https://github.com/camunda/camunda-platform-helm/commit/ef254f03085a85683c0cd400c00e84f14373f0a4))
* update camunda-platform-digests ([#5593](https://github.com/camunda/camunda-platform-helm/issues/5593)) ([15b4102](https://github.com/camunda/camunda-platform-helm/commit/15b410258b5155a6d67a96b691be59a13b5b431e))
* update camunda-platform-digests ([#5595](https://github.com/camunda/camunda-platform-helm/issues/5595)) ([eb91700](https://github.com/camunda/camunda-platform-helm/commit/eb91700f02120225f847792b72bc5a6bb3362c8a))
* update camunda-platform-digests ([#5601](https://github.com/camunda/camunda-platform-helm/issues/5601)) ([0d9ce41](https://github.com/camunda/camunda-platform-helm/commit/0d9ce41f9227c6a7e2fdfc7b3cf015575836120d))
* update camunda-platform-digests ([#5606](https://github.com/camunda/camunda-platform-helm/issues/5606)) ([dcb3197](https://github.com/camunda/camunda-platform-helm/commit/dcb3197cf2e73627311fe0ed858738c32fb37f13))
* update camunda-platform-digests ([#5607](https://github.com/camunda/camunda-platform-helm/issues/5607)) ([cb2b3bb](https://github.com/camunda/camunda-platform-helm/commit/cb2b3bb58f49444d48c64e1cc37153ded3fb6d26))
* update camunda-platform-digests ([#5610](https://github.com/camunda/camunda-platform-helm/issues/5610)) ([123a22c](https://github.com/camunda/camunda-platform-helm/commit/123a22c494137da2cc1b8877fb10658992723f7c))
* update camunda-platform-digests ([#5612](https://github.com/camunda/camunda-platform-helm/issues/5612)) ([a5e7771](https://github.com/camunda/camunda-platform-helm/commit/a5e777130bbf0085a7f60b9c2984756afe2b7a1d))
* update camunda-platform-digests ([#5614](https://github.com/camunda/camunda-platform-helm/issues/5614)) ([cf79b73](https://github.com/camunda/camunda-platform-helm/commit/cf79b739cd6256a9e6357296ced27bd32ef2725f))
* update camunda-platform-digests ([#5617](https://github.com/camunda/camunda-platform-helm/issues/5617)) ([5164488](https://github.com/camunda/camunda-platform-helm/commit/516448885b70e661878ac15b6f1b667ac1ff147c))
* update camunda-platform-digests ([#5619](https://github.com/camunda/camunda-platform-helm/issues/5619)) ([bb7297a](https://github.com/camunda/camunda-platform-helm/commit/bb7297a29d24c0d5b9e582c25dd5f2b12dc20410))
* update camunda-platform-digests ([#5623](https://github.com/camunda/camunda-platform-helm/issues/5623)) ([4507ed6](https://github.com/camunda/camunda-platform-helm/commit/4507ed66fd459bfff0dc7e65d8452e04eb22cc5b))
* update camunda-platform-digests ([#5626](https://github.com/camunda/camunda-platform-helm/issues/5626)) ([326ed77](https://github.com/camunda/camunda-platform-helm/commit/326ed772047fed19a702f612be5c88bae8b14a3a))
* update camunda-platform-digests ([#5631](https://github.com/camunda/camunda-platform-helm/issues/5631)) ([24f5bb6](https://github.com/camunda/camunda-platform-helm/commit/24f5bb63d99f5fa69b11919167f061f18c92994f))
* update camunda-platform-digests ([#5633](https://github.com/camunda/camunda-platform-helm/issues/5633)) ([6a54ffd](https://github.com/camunda/camunda-platform-helm/commit/6a54ffdb18983b692eb703406412ab80f18b9525))
* update camunda-platform-digests ([#5636](https://github.com/camunda/camunda-platform-helm/issues/5636)) ([9e16b76](https://github.com/camunda/camunda-platform-helm/commit/9e16b760c0537275d51e429ff428d9e15362979b))
* update camunda-platform-digests ([#5638](https://github.com/camunda/camunda-platform-helm/issues/5638)) ([0764b87](https://github.com/camunda/camunda-platform-helm/commit/0764b87e7bc76a587303c061202a6cb2c7e37bd0))
* update camunda-platform-digests ([#5644](https://github.com/camunda/camunda-platform-helm/issues/5644)) ([8c500a0](https://github.com/camunda/camunda-platform-helm/commit/8c500a02c2645a50d2433913200975908dcb0b88))
* update camunda-platform-digests ([#5652](https://github.com/camunda/camunda-platform-helm/issues/5652)) ([cc70668](https://github.com/camunda/camunda-platform-helm/commit/cc70668753728c5fda649f56eb386f54817d7251))
* update camunda-platform-digests ([#5658](https://github.com/camunda/camunda-platform-helm/issues/5658)) ([e6615c2](https://github.com/camunda/camunda-platform-helm/commit/e6615c2391f8437b891f916af697730ea08b05da))
* update camunda-platform-digests ([#5667](https://github.com/camunda/camunda-platform-helm/issues/5667)) ([7ccfde4](https://github.com/camunda/camunda-platform-helm/commit/7ccfde4a8d25100dc7b774d8c8f94c27f658655c))
* update camunda-platform-digests ([#5675](https://github.com/camunda/camunda-platform-helm/issues/5675)) ([fb17116](https://github.com/camunda/camunda-platform-helm/commit/fb1711646a3e52860eb5d011f77eff4d1c0ed73b))
* update camunda-platform-digests ([#5705](https://github.com/camunda/camunda-platform-helm/issues/5705)) ([d31979a](https://github.com/camunda/camunda-platform-helm/commit/d31979a25037b73ac9f1de1cd371372d6409df78))
* update camunda-platform-digests ([#5773](https://github.com/camunda/camunda-platform-helm/issues/5773)) ([82688b9](https://github.com/camunda/camunda-platform-helm/commit/82688b997e990d667ae2f3120cbe7331235788f5))
* update camunda-platform-digests ([#5779](https://github.com/camunda/camunda-platform-helm/issues/5779)) ([ac4d720](https://github.com/camunda/camunda-platform-helm/commit/ac4d720d94915c6117ee747406464ff585cd7d0a))
* update camunda-platform-digests ([#5782](https://github.com/camunda/camunda-platform-helm/issues/5782)) ([f20e3cd](https://github.com/camunda/camunda-platform-helm/commit/f20e3cd64d16d0ef5fc4231dfd91b4592f64e603))
* update camunda-platform-digests ([#5796](https://github.com/camunda/camunda-platform-helm/issues/5796)) ([bfc02bc](https://github.com/camunda/camunda-platform-helm/commit/bfc02bcb58365a653c3ba99c5596ddc20b54f138))
* update camunda-platform-digests ([#5798](https://github.com/camunda/camunda-platform-helm/issues/5798)) ([d614831](https://github.com/camunda/camunda-platform-helm/commit/d614831feb8eb7b0571abd0385befc43b7ec937c))
* update camunda-platform-digests ([#5802](https://github.com/camunda/camunda-platform-helm/issues/5802)) ([f0394ca](https://github.com/camunda/camunda-platform-helm/commit/f0394ca536a2efd7dabb56abdebf9e2d3922b2c0))
* update camunda-platform-digests ([#5804](https://github.com/camunda/camunda-platform-helm/issues/5804)) ([a633eec](https://github.com/camunda/camunda-platform-helm/commit/a633eeca41a4a460961ff3f8ad97b7e96388c1e3))
* update camunda-platform-digests ([#5811](https://github.com/camunda/camunda-platform-helm/issues/5811)) ([c10d5c1](https://github.com/camunda/camunda-platform-helm/commit/c10d5c180660f0a72f127b580fa699d1dc3303c9))
* update camunda-platform-digests ([#5812](https://github.com/camunda/camunda-platform-helm/issues/5812)) ([33e1b06](https://github.com/camunda/camunda-platform-helm/commit/33e1b067b80f4ea1b1c4ea4790edf25980c57678))
* update camunda-platform-digests ([#5819](https://github.com/camunda/camunda-platform-helm/issues/5819)) ([a7b5ca2](https://github.com/camunda/camunda-platform-helm/commit/a7b5ca2c2a171d4ec2eca33c7f6770dcb2ba9038))
* update camunda-platform-digests ([#5830](https://github.com/camunda/camunda-platform-helm/issues/5830)) ([857573f](https://github.com/camunda/camunda-platform-helm/commit/857573fa4b78dacdc831814ba1ed18f57c034c29))
* update camunda-platform-digests ([#5831](https://github.com/camunda/camunda-platform-helm/issues/5831)) ([124e7f8](https://github.com/camunda/camunda-platform-helm/commit/124e7f816aa54f84dd1eb83691216ad182a84e02))
* update camunda-platform-digests ([#5838](https://github.com/camunda/camunda-platform-helm/issues/5838)) ([72c4336](https://github.com/camunda/camunda-platform-helm/commit/72c433642154fb42c3bf4aa36213d7b63e0d65e5))
* update camunda-platform-digests ([#5845](https://github.com/camunda/camunda-platform-helm/issues/5845)) ([0874dc1](https://github.com/camunda/camunda-platform-helm/commit/0874dc10ec0676f83ac3f976bfd167b72155c383))
* update camunda-platform-digests ([#5849](https://github.com/camunda/camunda-platform-helm/issues/5849)) ([c7171b7](https://github.com/camunda/camunda-platform-helm/commit/c7171b72cccf1aa3f5f69bc33cc2f06b52bff544))
* update camunda-platform-digests ([#5850](https://github.com/camunda/camunda-platform-helm/issues/5850)) ([304cb17](https://github.com/camunda/camunda-platform-helm/commit/304cb17b6f1c68ed961d1ad7407030b3abff4813))
* update camunda-platform-digests ([#5853](https://github.com/camunda/camunda-platform-helm/issues/5853)) ([027281e](https://github.com/camunda/camunda-platform-helm/commit/027281e3e52783333d7a2730dd7b37ef18985f56))
* update camunda-platform-digests ([#5860](https://github.com/camunda/camunda-platform-helm/issues/5860)) ([eeae910](https://github.com/camunda/camunda-platform-helm/commit/eeae91011f5258d764a2d6d44e046d0edecfe4ac))
* update camunda-platform-digests ([#5870](https://github.com/camunda/camunda-platform-helm/issues/5870)) ([d3136d4](https://github.com/camunda/camunda-platform-helm/commit/d3136d4a09050eea805f89e94aa4af2952853122))
* update camunda-platform-digests ([#5871](https://github.com/camunda/camunda-platform-helm/issues/5871)) ([91918a7](https://github.com/camunda/camunda-platform-helm/commit/91918a75eca5051b294be4746de1a57546881845))
* update camunda-platform-digests ([#5872](https://github.com/camunda/camunda-platform-helm/issues/5872)) ([0602159](https://github.com/camunda/camunda-platform-helm/commit/06021594f556e88098342fada95d9fd1b01a1e72))
* update camunda-platform-digests ([#5879](https://github.com/camunda/camunda-platform-helm/issues/5879)) ([cdfdbd9](https://github.com/camunda/camunda-platform-helm/commit/cdfdbd9d9a36c92fb56f42b5048135f747434d2e))
* update camunda-platform-digests ([#5881](https://github.com/camunda/camunda-platform-helm/issues/5881)) ([8e5c4aa](https://github.com/camunda/camunda-platform-helm/commit/8e5c4aa32c02d72e99665a3e53e6781a1691f6dd))
* update camunda-platform-digests ([#5890](https://github.com/camunda/camunda-platform-helm/issues/5890)) ([762f6b0](https://github.com/camunda/camunda-platform-helm/commit/762f6b0ae112944fde54bbabc1455aae4ec12665))
* update camunda-platform-digests ([#5892](https://github.com/camunda/camunda-platform-helm/issues/5892)) ([e51322e](https://github.com/camunda/camunda-platform-helm/commit/e51322ee3b3f036b6f8bebcd2ddbce7f67137265))
* update camunda-platform-digests ([#5900](https://github.com/camunda/camunda-platform-helm/issues/5900)) ([a803537](https://github.com/camunda/camunda-platform-helm/commit/a803537caeccc37bc5c0f0ae02d871f47cdda688))
* update camunda-platform-digests ([#5902](https://github.com/camunda/camunda-platform-helm/issues/5902)) ([52108ed](https://github.com/camunda/camunda-platform-helm/commit/52108edc212e1f1654d3e92eabf968f991c3249d))
* update camunda-platform-digests ([#5906](https://github.com/camunda/camunda-platform-helm/issues/5906)) ([163f2b7](https://github.com/camunda/camunda-platform-helm/commit/163f2b747720628e2450c122986215ca303fe645))
* update camunda-platform-digests ([#5908](https://github.com/camunda/camunda-platform-helm/issues/5908)) ([0fd495a](https://github.com/camunda/camunda-platform-helm/commit/0fd495a723b04f95796dabd4c85eed3c1e1b9c4b))
* update camunda-platform-digests ([#5911](https://github.com/camunda/camunda-platform-helm/issues/5911)) ([1d350f3](https://github.com/camunda/camunda-platform-helm/commit/1d350f344f1078343aebff60363098e1a53fc7db))
* update camunda-platform-digests ([#5912](https://github.com/camunda/camunda-platform-helm/issues/5912)) ([49e22c6](https://github.com/camunda/camunda-platform-helm/commit/49e22c6538f9f8ba87e11a84f038e8295cd5b10d))
* update camunda-platform-digests ([#5919](https://github.com/camunda/camunda-platform-helm/issues/5919)) ([1a8972f](https://github.com/camunda/camunda-platform-helm/commit/1a8972f664ce9a15f38607ee25fdfafd92a49ccb))
* update camunda-platform-digests ([#5920](https://github.com/camunda/camunda-platform-helm/issues/5920)) ([88e6e24](https://github.com/camunda/camunda-platform-helm/commit/88e6e24fba28de44eede53646e7ffdd803f013e8))
* update camunda-platform-digests ([#5927](https://github.com/camunda/camunda-platform-helm/issues/5927)) ([3ac6208](https://github.com/camunda/camunda-platform-helm/commit/3ac62085204cdfbd6367a56cfb3657a6c7c5fc0f))
* update camunda-platform-digests ([#5937](https://github.com/camunda/camunda-platform-helm/issues/5937)) ([e776db0](https://github.com/camunda/camunda-platform-helm/commit/e776db0eb17a94e61c166c7139d2f8a56190deec))
* update camunda-platform-digests ([#5947](https://github.com/camunda/camunda-platform-helm/issues/5947)) ([2560847](https://github.com/camunda/camunda-platform-helm/commit/2560847a8d161ac9209705912f0b5c5fe549e4f6))
* update camunda-platform-digests ([#5950](https://github.com/camunda/camunda-platform-helm/issues/5950)) ([9c9af77](https://github.com/camunda/camunda-platform-helm/commit/9c9af778f14476cf420ec9d984b883ec33c1c8c1))
* update camunda-platform-digests ([#5951](https://github.com/camunda/camunda-platform-helm/issues/5951)) ([44ac858](https://github.com/camunda/camunda-platform-helm/commit/44ac858353bdad6fb214dc2b04f48f89c8998e04))
* update camunda-platform-digests ([#5952](https://github.com/camunda/camunda-platform-helm/issues/5952)) ([3eb893a](https://github.com/camunda/camunda-platform-helm/commit/3eb893ab9712781407c9ab191545f68626e22b15))
* update camunda-platform-digests ([#5953](https://github.com/camunda/camunda-platform-helm/issues/5953)) ([18eed02](https://github.com/camunda/camunda-platform-helm/commit/18eed025d3170aa1d3f224555fa1837503170361))
* update camunda-platform-digests ([#5959](https://github.com/camunda/camunda-platform-helm/issues/5959)) ([e3ab78b](https://github.com/camunda/camunda-platform-helm/commit/e3ab78b876b151b5c98e5a3c818c4ece6f79b60a))
* update camunda-platform-digests ([#5963](https://github.com/camunda/camunda-platform-helm/issues/5963)) ([75c4247](https://github.com/camunda/camunda-platform-helm/commit/75c42477defe497306fe0a8dace5d3fae5a51d47))
* update camunda/camunda:snapshot docker digest to 1f52b1d ([#5663](https://github.com/camunda/camunda-platform-helm/issues/5663)) ([10684ec](https://github.com/camunda/camunda-platform-helm/commit/10684ec305f65f439ccaa5d1a9abc2149010d78f))
* update camunda/camunda:snapshot docker digest to 2ab9352 ([#5459](https://github.com/camunda/camunda-platform-helm/issues/5459)) ([4af7a45](https://github.com/camunda/camunda-platform-helm/commit/4af7a4519ac7ef87b21b14c5023c0464cf51bf47))
* update camunda/camunda:snapshot docker digest to 2c5cc1f ([#5903](https://github.com/camunda/camunda-platform-helm/issues/5903)) ([5b140a2](https://github.com/camunda/camunda-platform-helm/commit/5b140a28fb017aba87588ed2eee226d6a5cc8b63))
* update camunda/camunda:snapshot docker digest to 388d013 ([#5895](https://github.com/camunda/camunda-platform-helm/issues/5895)) ([14b0464](https://github.com/camunda/camunda-platform-helm/commit/14b04646412d1b329ce84434adac5e01c3347c94))
* update camunda/camunda:snapshot docker digest to 45f9320 ([#5657](https://github.com/camunda/camunda-platform-helm/issues/5657)) ([99240be](https://github.com/camunda/camunda-platform-helm/commit/99240be562cae0d152979494dbe048e8677689a9))
* update camunda/camunda:snapshot docker digest to 474ea37 ([#5680](https://github.com/camunda/camunda-platform-helm/issues/5680)) ([35d7585](https://github.com/camunda/camunda-platform-helm/commit/35d75854019b2af99de2c35bcb8adfe108a1e8e9))
* update camunda/camunda:snapshot docker digest to 4b329a7 ([#5896](https://github.com/camunda/camunda-platform-helm/issues/5896)) ([f4a71af](https://github.com/camunda/camunda-platform-helm/commit/f4a71af5b94d2b64d7a746030b6090b7179e037a))
* update camunda/camunda:snapshot docker digest to 4fabf8c ([#5793](https://github.com/camunda/camunda-platform-helm/issues/5793)) ([ed5150f](https://github.com/camunda/camunda-platform-helm/commit/ed5150f4a3d66b38ca3ea672241cbcfd3a22ca29))
* update camunda/camunda:snapshot docker digest to 5d84dfe ([#5621](https://github.com/camunda/camunda-platform-helm/issues/5621)) ([4f6cf7b](https://github.com/camunda/camunda-platform-helm/commit/4f6cf7b2c3beb3c791a6af9bd17f632efa347c4b))
* update camunda/camunda:snapshot docker digest to 65b9535 ([#5916](https://github.com/camunda/camunda-platform-helm/issues/5916)) ([e5a6246](https://github.com/camunda/camunda-platform-helm/commit/e5a62466cf40487ddda936a0191381beaa3d7cec))
* update camunda/camunda:snapshot docker digest to 65fd02e ([#5581](https://github.com/camunda/camunda-platform-helm/issues/5581)) ([c0d4650](https://github.com/camunda/camunda-platform-helm/commit/c0d4650a06cc0e1687c300527b2544ec426195d5))
* update camunda/camunda:snapshot docker digest to 6649ed8 ([#5939](https://github.com/camunda/camunda-platform-helm/issues/5939)) ([251e3e5](https://github.com/camunda/camunda-platform-helm/commit/251e3e530de9f1659c9dbd9b94f2d5b775d18a32))
* update camunda/camunda:snapshot docker digest to 6958a84 ([#5841](https://github.com/camunda/camunda-platform-helm/issues/5841)) ([ac75046](https://github.com/camunda/camunda-platform-helm/commit/ac7504627c24ceb93838508ef4af89297dce5599))
* update camunda/camunda:snapshot docker digest to 7a7e2b1 ([#5476](https://github.com/camunda/camunda-platform-helm/issues/5476)) ([8494cc8](https://github.com/camunda/camunda-platform-helm/commit/8494cc8d677b59fbe0c976ab8215d151befb9490))
* update camunda/camunda:snapshot docker digest to 7d83127 ([#5589](https://github.com/camunda/camunda-platform-helm/issues/5589)) ([3f30bc1](https://github.com/camunda/camunda-platform-helm/commit/3f30bc17434b13bd25f859450235d7701f0448c0))
* update camunda/camunda:snapshot docker digest to 829ce79 ([#5944](https://github.com/camunda/camunda-platform-helm/issues/5944)) ([fc07626](https://github.com/camunda/camunda-platform-helm/commit/fc07626af4a304eeb03e534196afbfdc5d554757))
* update camunda/camunda:snapshot docker digest to 84a70f3 ([#5966](https://github.com/camunda/camunda-platform-helm/issues/5966)) ([3acfe67](https://github.com/camunda/camunda-platform-helm/commit/3acfe67127959c184296af03fc4188b65578b60e))
* update camunda/camunda:snapshot docker digest to 867f7ba ([#5867](https://github.com/camunda/camunda-platform-helm/issues/5867)) ([f27dc98](https://github.com/camunda/camunda-platform-helm/commit/f27dc98912d4ba2611a2468353fa5f760834559c))
* update camunda/camunda:snapshot docker digest to 8906743 ([#5686](https://github.com/camunda/camunda-platform-helm/issues/5686)) ([bdbd6db](https://github.com/camunda/camunda-platform-helm/commit/bdbd6db2731f926a21e7d985d435e71e79f3b64b))
* update camunda/camunda:snapshot docker digest to 8c3a59c ([#5894](https://github.com/camunda/camunda-platform-helm/issues/5894)) ([4bf330a](https://github.com/camunda/camunda-platform-helm/commit/4bf330a5ef5836aeb7720000ad11897e5d1666a6))
* update camunda/camunda:snapshot docker digest to 8e69962 ([#5799](https://github.com/camunda/camunda-platform-helm/issues/5799)) ([31e237b](https://github.com/camunda/camunda-platform-helm/commit/31e237b2ed972927ddcff77cfb7eac555400d6be))
* update camunda/camunda:snapshot docker digest to 8e72bec ([#5401](https://github.com/camunda/camunda-platform-helm/issues/5401)) ([386fac7](https://github.com/camunda/camunda-platform-helm/commit/386fac7d470979babfd7ee5ae321ddd3697a46d8))
* update camunda/camunda:snapshot docker digest to a6a0111 ([#5958](https://github.com/camunda/camunda-platform-helm/issues/5958)) ([b435d5a](https://github.com/camunda/camunda-platform-helm/commit/b435d5ad0caeb74fc00853d3332c8641f3dd1d23))
* update camunda/camunda:snapshot docker digest to aa0c641 ([#5431](https://github.com/camunda/camunda-platform-helm/issues/5431)) ([e16dcc5](https://github.com/camunda/camunda-platform-helm/commit/e16dcc588821edc451f9e26bed7f0e4f9291d280))
* update camunda/camunda:snapshot docker digest to add9edb ([#5929](https://github.com/camunda/camunda-platform-helm/issues/5929)) ([7432c28](https://github.com/camunda/camunda-platform-helm/commit/7432c28b8832e2c36c52458bbca08281ee890617))
* update camunda/camunda:snapshot docker digest to b03f814 ([#5964](https://github.com/camunda/camunda-platform-helm/issues/5964)) ([5f73629](https://github.com/camunda/camunda-platform-helm/commit/5f73629586d1d9aa92edb336ad054842543a6769))
* update camunda/camunda:snapshot docker digest to b2d0c37 ([#5808](https://github.com/camunda/camunda-platform-helm/issues/5808)) ([95ba5dc](https://github.com/camunda/camunda-platform-helm/commit/95ba5dc2b73bc59dd8aef6f5f0385e0edefb9df6))
* update camunda/camunda:snapshot docker digest to c3a8e69 ([#5635](https://github.com/camunda/camunda-platform-helm/issues/5635)) ([d922b1b](https://github.com/camunda/camunda-platform-helm/commit/d922b1bc87d4cffea1db99e3619f126e3f933729))
* update camunda/camunda:snapshot docker digest to d744c40 ([#5886](https://github.com/camunda/camunda-platform-helm/issues/5886)) ([503ca02](https://github.com/camunda/camunda-platform-helm/commit/503ca027ae310bb14d9f7cd10c5019a93358c75d))
* update camunda/camunda:snapshot docker digest to e4be34e ([#5400](https://github.com/camunda/camunda-platform-helm/issues/5400)) ([017441e](https://github.com/camunda/camunda-platform-helm/commit/017441e14139663167bbd74c9f5c787c994f813b))
* update camunda/camunda:snapshot docker digest to e9dfb46 ([#5940](https://github.com/camunda/camunda-platform-helm/issues/5940)) ([07fea6d](https://github.com/camunda/camunda-platform-helm/commit/07fea6d4d84f8228ca7bd6b56ba07d9ceee5354c))
* update camunda/camunda:snapshot docker digest to e9f69a0 ([#5588](https://github.com/camunda/camunda-platform-helm/issues/5588)) ([40b8837](https://github.com/camunda/camunda-platform-helm/commit/40b883751b511fc621914cb19b772a8e71039442))
* update camunda/camunda:snapshot docker digest to fa366d8 ([#5582](https://github.com/camunda/camunda-platform-helm/issues/5582)) ([22d4c6d](https://github.com/camunda/camunda-platform-helm/commit/22d4c6d999f699c910272b691023fe77e2b05058))
* update camunda/connectors-bundle:snapshot docker digest to 12c8bd9 ([#5833](https://github.com/camunda/camunda-platform-helm/issues/5833)) ([546c572](https://github.com/camunda/camunda-platform-helm/commit/546c5728bb79251b1ccd6f0a06385cbe846abcd3))
* update camunda/connectors-bundle:snapshot docker digest to fc26a61 ([#5904](https://github.com/camunda/camunda-platform-helm/issues/5904)) ([94d4bb9](https://github.com/camunda/camunda-platform-helm/commit/94d4bb984f8b847fa3bc0ec5d73d59acacc27728))
* update camunda/console:8.9-snapshot docker digest to b065d64 ([#5590](https://github.com/camunda/camunda-platform-helm/issues/5590)) ([b13e069](https://github.com/camunda/camunda-platform-helm/commit/b13e069d0c92bb421200031bb1ae8906cfe08b15))
* update camunda/console:8.9-snapshot docker digest to b8b3ffc ([#5967](https://github.com/camunda/camunda-platform-helm/issues/5967)) ([25ac2b4](https://github.com/camunda/camunda-platform-helm/commit/25ac2b4d072c113bdb18338f910e25c18e30bb49))
* update camunda/optimize:8-snapshot docker digest to 1e280c4 ([#5957](https://github.com/camunda/camunda-platform-helm/issues/5957)) ([46074da](https://github.com/camunda/camunda-platform-helm/commit/46074dab8cacd7d7337b183901a9914303218f4c))
* update camunda/optimize:8-snapshot docker digest to 8ce4643 ([#5844](https://github.com/camunda/camunda-platform-helm/issues/5844)) ([22051fe](https://github.com/camunda/camunda-platform-helm/commit/22051fea1fbd831171cce58292ea53ee2593d8b4))
* update camunda/optimize:8-snapshot docker digest to 9bcf6de ([#5622](https://github.com/camunda/camunda-platform-helm/issues/5622)) ([2f6084e](https://github.com/camunda/camunda-platform-helm/commit/2f6084e0f209090cb2b2f9f9bdab362fc24f7316))
* update camunda/optimize:8-snapshot docker digest to f25035f ([#5960](https://github.com/camunda/camunda-platform-helm/issues/5960)) ([11179bf](https://github.com/camunda/camunda-platform-helm/commit/11179bfc5f2f4fb2a475c497eef7dbdc96059270))
* update camunda/web-modeler-restapi:snapshot docker digest to 0effde3 ([#5673](https://github.com/camunda/camunda-platform-helm/issues/5673)) ([3edfd06](https://github.com/camunda/camunda-platform-helm/commit/3edfd06b19d11cb704e22c9134e40cde323520c6))
* update camunda/web-modeler-restapi:snapshot docker digest to 0fb5580 ([#5700](https://github.com/camunda/camunda-platform-helm/issues/5700)) ([f1add86](https://github.com/camunda/camunda-platform-helm/commit/f1add86cebf902fcf9960d9980a7479169b504a6))
* update camunda/web-modeler-restapi:snapshot docker digest to 17d13f0 ([#5882](https://github.com/camunda/camunda-platform-helm/issues/5882)) ([df0f04e](https://github.com/camunda/camunda-platform-helm/commit/df0f04ead769bfb6c5a9f5345a06e6440efd55ee))
* update camunda/web-modeler-restapi:snapshot docker digest to 29c7769 ([#5965](https://github.com/camunda/camunda-platform-helm/issues/5965)) ([6a225c9](https://github.com/camunda/camunda-platform-helm/commit/6a225c90954e6c673863103323068e17a0c24c90))
* update camunda/web-modeler-restapi:snapshot docker digest to 2ec4437 ([#5961](https://github.com/camunda/camunda-platform-helm/issues/5961)) ([d6d51b4](https://github.com/camunda/camunda-platform-helm/commit/d6d51b4fd3b9fdc64d309b14b5c6cd028ad9c970))
* update camunda/web-modeler-restapi:snapshot docker digest to 2f271f7 ([#5954](https://github.com/camunda/camunda-platform-helm/issues/5954)) ([1903765](https://github.com/camunda/camunda-platform-helm/commit/1903765051fb1f1109be687e8a9841d974299dda))
* update camunda/web-modeler-restapi:snapshot docker digest to 316a86c ([#5702](https://github.com/camunda/camunda-platform-helm/issues/5702)) ([c3a3396](https://github.com/camunda/camunda-platform-helm/commit/c3a3396215d597676a271deebea63c4e212e6e18))
* update camunda/web-modeler-restapi:snapshot docker digest to 3bb314f ([#5818](https://github.com/camunda/camunda-platform-helm/issues/5818)) ([224da7d](https://github.com/camunda/camunda-platform-helm/commit/224da7db25179fed5f40de7e70c3068745e56552))
* update camunda/web-modeler-restapi:snapshot docker digest to 475a5a6 ([#5515](https://github.com/camunda/camunda-platform-helm/issues/5515)) ([8b143b5](https://github.com/camunda/camunda-platform-helm/commit/8b143b58894e1e80227fc6b91ebbe202cc03799a))
* update camunda/web-modeler-restapi:snapshot docker digest to 51e2d97 ([#5433](https://github.com/camunda/camunda-platform-helm/issues/5433)) ([ea97e20](https://github.com/camunda/camunda-platform-helm/commit/ea97e20fc4a7957c1c840ee748e56817d0962cbd))
* update camunda/web-modeler-restapi:snapshot docker digest to 5baec52 ([#5928](https://github.com/camunda/camunda-platform-helm/issues/5928)) ([8b4e870](https://github.com/camunda/camunda-platform-helm/commit/8b4e870844191bc8b6ecc2eaac1f3daef5b77318))
* update camunda/web-modeler-restapi:snapshot docker digest to 668198c ([#5674](https://github.com/camunda/camunda-platform-helm/issues/5674)) ([351e863](https://github.com/camunda/camunda-platform-helm/commit/351e86344eaabbc367a55fcb6614f6758e4fb45a))
* update camunda/web-modeler-restapi:snapshot docker digest to 68ff887 ([#5364](https://github.com/camunda/camunda-platform-helm/issues/5364)) ([58d50b2](https://github.com/camunda/camunda-platform-helm/commit/58d50b21a0c58ccfe48b71db147fe5b58882fb0f))
* update camunda/web-modeler-restapi:snapshot docker digest to 69a1cb8 ([#5768](https://github.com/camunda/camunda-platform-helm/issues/5768)) ([79b8820](https://github.com/camunda/camunda-platform-helm/commit/79b88206e21e99fa94e023de23342aa788a48bed))
* update camunda/web-modeler-restapi:snapshot docker digest to 6e2f72f ([#5679](https://github.com/camunda/camunda-platform-helm/issues/5679)) ([5ac14db](https://github.com/camunda/camunda-platform-helm/commit/5ac14db2aac0f07b235b31dbdead0118b31dd70f))
* update camunda/web-modeler-restapi:snapshot docker digest to 79e899a ([#5863](https://github.com/camunda/camunda-platform-helm/issues/5863)) ([2c5e384](https://github.com/camunda/camunda-platform-helm/commit/2c5e384565fef5a542974fea15571f498e576c00))
* update camunda/web-modeler-restapi:snapshot docker digest to 8a24c40 ([#5864](https://github.com/camunda/camunda-platform-helm/issues/5864)) ([9da687d](https://github.com/camunda/camunda-platform-helm/commit/9da687d2719030a65fbc5e6776a465b96d3537cd))
* update camunda/web-modeler-restapi:snapshot docker digest to 90e3d8a ([#5970](https://github.com/camunda/camunda-platform-helm/issues/5970)) ([d331d15](https://github.com/camunda/camunda-platform-helm/commit/d331d15f5f98ee8dcbc6d499eb6f182c0c549ead))
* update camunda/web-modeler-restapi:snapshot docker digest to 9e601b7 ([#5884](https://github.com/camunda/camunda-platform-helm/issues/5884)) ([c159a1f](https://github.com/camunda/camunda-platform-helm/commit/c159a1f7805f9212716f6e142d080e38fd2f8186))
* update camunda/web-modeler-restapi:snapshot docker digest to a34819d ([#5935](https://github.com/camunda/camunda-platform-helm/issues/5935)) ([a9838b9](https://github.com/camunda/camunda-platform-helm/commit/a9838b9000ef4f4631a397085ff5f473a27f85e3))
* update camunda/web-modeler-restapi:snapshot docker digest to a3b1842 ([#5697](https://github.com/camunda/camunda-platform-helm/issues/5697)) ([4b39a09](https://github.com/camunda/camunda-platform-helm/commit/4b39a09661d4305978e3510377d66713d62857bf))
* update camunda/web-modeler-restapi:snapshot docker digest to ad6e5d1 ([#5828](https://github.com/camunda/camunda-platform-helm/issues/5828)) ([2fbb612](https://github.com/camunda/camunda-platform-helm/commit/2fbb612fb7260272990e66421789c455a083df31))
* update camunda/web-modeler-restapi:snapshot docker digest to af5e54f ([#5868](https://github.com/camunda/camunda-platform-helm/issues/5868)) ([8a1e616](https://github.com/camunda/camunda-platform-helm/commit/8a1e616cb0d9cc51ec91465cbed8f72b24c88f81))
* update camunda/web-modeler-restapi:snapshot docker digest to b1c304c ([#5931](https://github.com/camunda/camunda-platform-helm/issues/5931)) ([b2e3183](https://github.com/camunda/camunda-platform-helm/commit/b2e318382adbb442b10426977e3d457c6e336979))
* update camunda/web-modeler-restapi:snapshot docker digest to bd21576 ([#5678](https://github.com/camunda/camunda-platform-helm/issues/5678)) ([fd75d97](https://github.com/camunda/camunda-platform-helm/commit/fd75d97010e30d510dc73e48ac8c59d630c17715))
* update camunda/web-modeler-restapi:snapshot docker digest to c10563b ([#5862](https://github.com/camunda/camunda-platform-helm/issues/5862)) ([dcfc38c](https://github.com/camunda/camunda-platform-helm/commit/dcfc38c2478bed01613ca5df84a169f90cde37a0))
* update camunda/web-modeler-restapi:snapshot docker digest to c6a59be ([#5943](https://github.com/camunda/camunda-platform-helm/issues/5943)) ([467ba0b](https://github.com/camunda/camunda-platform-helm/commit/467ba0b5a37cc3fb59daec3e0ba36897a595435e))
* update camunda/web-modeler-restapi:snapshot docker digest to c80fcf4 ([#5677](https://github.com/camunda/camunda-platform-helm/issues/5677)) ([52fd880](https://github.com/camunda/camunda-platform-helm/commit/52fd8809746b4b417c827b06f8138bee49471856))
* update camunda/web-modeler-restapi:snapshot docker digest to c968160 ([#5681](https://github.com/camunda/camunda-platform-helm/issues/5681)) ([3c13409](https://github.com/camunda/camunda-platform-helm/commit/3c134097051e4eb4a8665a0ba5374a95491a3c6e))
* update camunda/web-modeler-restapi:snapshot docker digest to d1134f2 ([#5941](https://github.com/camunda/camunda-platform-helm/issues/5941)) ([d7d0c02](https://github.com/camunda/camunda-platform-helm/commit/d7d0c02753fb8393561141d3f2e1dc12c77a6efa))
* update camunda/web-modeler-restapi:snapshot docker digest to d292e65 ([#5821](https://github.com/camunda/camunda-platform-helm/issues/5821)) ([fb0998c](https://github.com/camunda/camunda-platform-helm/commit/fb0998ca33a9ec74f5b2fbccf1799fba1861340b))
* update camunda/web-modeler-restapi:snapshot docker digest to d3ecc43 ([#5701](https://github.com/camunda/camunda-platform-helm/issues/5701)) ([83037ce](https://github.com/camunda/camunda-platform-helm/commit/83037ceca591947a485c33d8fcc7d522592f3be9))
* update camunda/web-modeler-restapi:snapshot docker digest to d6f5aa9 ([#5866](https://github.com/camunda/camunda-platform-helm/issues/5866)) ([e9dc78e](https://github.com/camunda/camunda-platform-helm/commit/e9dc78e40c011a51e928e10b9bd9f709fd958f71))
* update camunda/web-modeler-restapi:snapshot docker digest to da6d728 ([#5795](https://github.com/camunda/camunda-platform-helm/issues/5795)) ([1257049](https://github.com/camunda/camunda-platform-helm/commit/1257049f5899165268c149c0ef469e4fc6217072))
* update camunda/web-modeler-restapi:snapshot docker digest to df95a1e ([#5962](https://github.com/camunda/camunda-platform-helm/issues/5962)) ([3ba2a12](https://github.com/camunda/camunda-platform-helm/commit/3ba2a121b7323fd010188bb0c9157d3d5f11f3c3))
* update camunda/web-modeler-restapi:snapshot docker digest to eb71b8a ([#5955](https://github.com/camunda/camunda-platform-helm/issues/5955)) ([ee3e2c0](https://github.com/camunda/camunda-platform-helm/commit/ee3e2c0831e90fec4e7020d9efcfb0bc11c6a8cb))
* update camunda/web-modeler-restapi:snapshot docker digest to f09d5a6 ([#5956](https://github.com/camunda/camunda-platform-helm/issues/5956)) ([e62749d](https://github.com/camunda/camunda-platform-helm/commit/e62749da56f9348c92dcc7a5456cfb3a3f6104e1))
* update camunda/web-modeler-restapi:snapshot docker digest to f29f4a4 ([#5883](https://github.com/camunda/camunda-platform-helm/issues/5883)) ([811a552](https://github.com/camunda/camunda-platform-helm/commit/811a552ec7a632ad9c8ef1a6b518545e2e75faf4))
* update camunda/web-modeler-restapi:snapshot docker digest to f3e0bc0 ([#5676](https://github.com/camunda/camunda-platform-helm/issues/5676)) ([773e312](https://github.com/camunda/camunda-platform-helm/commit/773e312b6377bb59cf58561f80026421e7032b21))
* update camunda/web-modeler-restapi:snapshot docker digest to fe94a61 ([#5946](https://github.com/camunda/camunda-platform-helm/issues/5946)) ([1906b47](https://github.com/camunda/camunda-platform-helm/commit/1906b47f9f955f58d0f0efb208584f8d555d2609))
* update camunda/web-modeler-websockets:snapshot docker digest to 086f492 ([#5586](https://github.com/camunda/camunda-platform-helm/issues/5586)) ([1ecb83e](https://github.com/camunda/camunda-platform-helm/commit/1ecb83e99aca747c9ae2a36283101f62fc7a78ca))
* update camunda/web-modeler-websockets:snapshot docker digest to 250c781 ([#5869](https://github.com/camunda/camunda-platform-helm/issues/5869)) ([dc0432e](https://github.com/camunda/camunda-platform-helm/commit/dc0432e7c8822f73f435dd897cd15964e0eac331))
* update module github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs to v1.65.0 [security] ([#5720](https://github.com/camunda/camunda-platform-helm/issues/5720)) ([c53bc9b](https://github.com/camunda/camunda-platform-helm/commit/c53bc9bda53b668ae1bfaca577ec1d7914d9fa6f))
* update module github.com/aws/aws-sdk-go-v2/service/lambda to v1.88.5 [security] ([#5721](https://github.com/camunda/camunda-platform-helm/issues/5721)) ([b9dd70c](https://github.com/camunda/camunda-platform-helm/commit/b9dd70c346e78f5f23493435026757a4a6c57274))
* update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.3 [security] ([#5722](https://github.com/camunda/camunda-platform-helm/issues/5722)) ([87d69be](https://github.com/camunda/camunda-platform-helm/commit/87d69be31469874a55bf5c0b92760aa7aa167abc))
* update module github.com/moby/spdystream to v0.5.1 [security] ([#5842](https://github.com/camunda/camunda-platform-helm/issues/5842)) ([7f9533c](https://github.com/camunda/camunda-platform-helm/commit/7f9533c434223464ac1da6c34240c71fe6cea8e5))
* update patch-updates (patch) ([#5470](https://github.com/camunda/camunda-platform-helm/issues/5470)) ([248fb2f](https://github.com/camunda/camunda-platform-helm/commit/248fb2f34fbda3768295d043fbd5c8defff618ad))
* update patch-updates (patch) ([#5518](https://github.com/camunda/camunda-platform-helm/issues/5518)) ([520fe5b](https://github.com/camunda/camunda-platform-helm/commit/520fe5b5b3d2cfc1e9ae807a989f1f4edda956aa))
* update patch-updates (patch) ([#5758](https://github.com/camunda/camunda-platform-helm/issues/5758)) ([64ec2a1](https://github.com/camunda/camunda-platform-helm/commit/64ec2a1f0c44c88a2f19d5432655cc30d27ff632))


### Refactors

* drop global.image.tag option ([#5351](https://github.com/camunda/camunda-platform-helm/issues/5351)) ([80830ea](https://github.com/camunda/camunda-platform-helm/commit/80830ea7f3d9558208ad9698ea3450d19879c211))
* migrate web-modeler pusher secret to existingSecretsMustBeSet ([#5382](https://github.com/camunda/camunda-platform-helm/issues/5382)) ([2153d17](https://github.com/camunda/camunda-platform-helm/commit/2153d17ce4073c91062c675219abb429e1a8a3ef))
* remove integration tests ([#5540](https://github.com/camunda/camunda-platform-helm/issues/5540)) ([8389340](https://github.com/camunda/camunda-platform-helm/commit/8389340f13038f60f80b77bc8e53b4b6a43374f2))

## Changelog
