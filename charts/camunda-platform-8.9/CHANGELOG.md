# Changelog

## [14.13.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.13.0...camunda-platform-8.9-14.13.1) (2026-12-28)


### Dependencies

* update camunda-platform-images-8.9 to v8.9.32 ([#8380](https://github.com/camunda/camunda-platform-helm/issues/8380)) ([199ceb1](https://github.com/camunda/camunda-platform-helm/commit/199ceb1bf1607a8dca32e4776eb3e5abb4c498f4))
* update camunda-platform-images-8.9 to v8.9.33 ([#8440](https://github.com/camunda/camunda-platform-helm/issues/8440)) ([2209241](https://github.com/camunda/camunda-platform-helm/commit/22092413f343b0cefd40fe396fe4e7552b2ce86d))
* update camunda/web-modeler-restapi docker tag to v8.9.19 ([#8392](https://github.com/camunda/camunda-platform-helm/issues/8392)) ([5ce36e7](https://github.com/camunda/camunda-platform-helm/commit/5ce36e783730316445e91a11a345c8a1a5ccebac))

## [14.13.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.7...camunda-platform-8.9-14.13.0) (2026-12-23)


### Features

* **camunda-platform-8.9:** add opt-in PrometheusRule alerts, backport of [#8210](https://github.com/camunda/camunda-platform-helm/issues/8210) ([#8263](https://github.com/camunda/camunda-platform-helm/issues/8263)) ([c2d9eec](https://github.com/camunda/camunda-platform-helm/commit/c2d9eec45051080e2dc71a4689aa079fd2b32c94))


### Bug Fixes

* **8.9:** use the per-probe scheme for Connectors probes ([#7623](https://github.com/camunda/camunda-platform-helm/issues/7623)) ([3e23194](https://github.com/camunda/camunda-platform-helm/commit/3e23194244a7435533b8fb34bdb2211d92f1f335))
* configure the 8.9 Camunda exporter for Elasticsearch and OpenSearch when exporters.rdbms.enabled is set ([#8160](https://github.com/camunda/camunda-platform-helm/issues/8160)) ([cec29ee](https://github.com/camunda/camunda-platform-helm/commit/cec29ee149364a50afebdd45bcc11c077ace607d))
* end Keycloak sessions on logout in 8.9 split deployments; upgrade Hub first to register /post-logout ([#8279](https://github.com/camunda/camunda-platform-helm/issues/8279)) ([53c46e4](https://github.com/camunda/camunda-platform-helm/commit/53c46e4c834753e053ab454de40c855c9fab5aac))
* end the Keycloak session on Orchestration Cluster logout in the 8.9 chart ([#8162](https://github.com/camunda/camunda-platform-helm/issues/8162)) ([9467a2b](https://github.com/camunda/camunda-platform-helm/commit/9467a2b3b13ece3ced48a71b652ef66fb9e97bda))
* render the 8.9 orchestration log4j2.xml once when orchestration.extraConfiguration supplies it ([#7855](https://github.com/camunda/camunda-platform-helm/issues/7855)) ([6a9a066](https://github.com/camunda/camunda-platform-helm/commit/6a9a066260fa1f2586f47c01b893f96ebcb41e77))
* set resources on the Elasticsearch install-cve-jvm-options init container ([#8154](https://github.com/camunda/camunda-platform-helm/issues/8154)) ([6719ef2](https://github.com/camunda/camunda-platform-helm/commit/6719ef20596c110bce880e83126a633867728407))


### Dependencies

* update camunda-platform-8.9 images (patch) ([#8068](https://github.com/camunda/camunda-platform-helm/issues/8068)) ([ffb0c4e](https://github.com/camunda/camunda-platform-helm/commit/ffb0c4ea7f3a06f16d60987a403dd86a290da948))
* update camunda-platform-digests ([#8267](https://github.com/camunda/camunda-platform-helm/issues/8267)) ([43a4a80](https://github.com/camunda/camunda-platform-helm/commit/43a4a804f1ddc95505ecac7e6be99471ec512c64))
* update camunda/identity docker tag to v8.10.9 ([#8285](https://github.com/camunda/camunda-platform-helm/issues/8285)) ([85ddf6d](https://github.com/camunda/camunda-platform-helm/commit/85ddf6db6053746bbdea1652836a70721ffd0708))
* update camunda/identity docker tag to v8.9.18 ([#8363](https://github.com/camunda/camunda-platform-helm/issues/8363)) ([1591e61](https://github.com/camunda/camunda-platform-helm/commit/1591e612b751c8a9bb5486d3091bdc227d17e240))
* update golang to v1.27.5 ([#8145](https://github.com/camunda/camunda-platform-helm/issues/8145)) ([01ebf1e](https://github.com/camunda/camunda-platform-helm/commit/01ebf1eade0bb9b386a6bf11c5dce8e692ef86e5))
* update patch-grouped (patch) ([#8052](https://github.com/camunda/camunda-platform-helm/issues/8052)) ([9933b07](https://github.com/camunda/camunda-platform-helm/commit/9933b0767d85c4c9c941de1666da020f9b9f9e2d))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.8.3 ([#8288](https://github.com/camunda/camunda-platform-helm/issues/8288)) ([0975026](https://github.com/camunda/camunda-platform-helm/commit/0975026e81e32bb16533557108ed8cd3974fb01f))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.8.4 ([#8357](https://github.com/camunda/camunda-platform-helm/issues/8357)) ([bc91677](https://github.com/camunda/camunda-platform-helm/commit/bc91677875e4ae7128b7f4d7ef2fdedaceb48f75))

## [14.12.7](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.6...camunda-platform-8.9-14.12.7) (2026-12-01)


### Dependencies

* update camunda-platform-images (patch) ([#8036](https://github.com/camunda/camunda-platform-helm/issues/8036)) ([9f557f4](https://github.com/camunda/camunda-platform-helm/commit/9f557f418f47e72b550b554cfaaa5dd3e4bae16b))

## [14.12.6](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.5...camunda-platform-8.9-14.12.6) (2026-11-26)


### Dependencies

* update camunda-platform-images (patch) ([#8027](https://github.com/camunda/camunda-platform-helm/issues/8027)) ([1ab66a5](https://github.com/camunda/camunda-platform-helm/commit/1ab66a523fac757c5fd59dd0a094531adb6fd880))
* update minor-grouped (minor) ([#7888](https://github.com/camunda/camunda-platform-helm/issues/7888)) ([d4d144a](https://github.com/camunda/camunda-platform-helm/commit/d4d144a012ca7bb6aac3d6fa0f729a7d4950e4e1))

## [14.12.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.4...camunda-platform-8.9-14.12.5) (2026-11-25)


### Dependencies

* update camunda-platform-images (patch) ([#8013](https://github.com/camunda/camunda-platform-helm/issues/8013)) ([733d956](https://github.com/camunda/camunda-platform-helm/commit/733d956eb3f99142637495a29dc6397f3d556933))
* update camunda-platform-images (patch) ([#8019](https://github.com/camunda/camunda-platform-helm/issues/8019)) ([eb0ad03](https://github.com/camunda/camunda-platform-helm/commit/eb0ad034ec7cb45bfe1a35de1f3ef311ca46cba5))
* update golang to v1.27.4 ([#7923](https://github.com/camunda/camunda-platform-helm/issues/7923)) ([856feb8](https://github.com/camunda/camunda-platform-helm/commit/856feb8927a4ae1680c0014adbf10102c09cd204))

## [14.12.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.3...camunda-platform-8.9-14.12.4) (2026-11-24)


### Dependencies

* sync 8.7 image tags with the released 12.14.4 chart ([#7975](https://github.com/camunda/camunda-platform-helm/issues/7975)) ([dfe8375](https://github.com/camunda/camunda-platform-helm/commit/dfe8375113be1777b8a2c725bf0f4e458d804e0d))
* update camunda-platform-images (patch) ([#7957](https://github.com/camunda/camunda-platform-helm/issues/7957)) ([b9a82fd](https://github.com/camunda/camunda-platform-helm/commit/b9a82fd8725e98e561b8d712f684ba5acd95b33c))
* update camunda-platform-images (patch) ([#7998](https://github.com/camunda/camunda-platform-helm/issues/7998)) ([1e78d6c](https://github.com/camunda/camunda-platform-helm/commit/1e78d6c622d211863f9d72fa1754a0073eb5733a))
* update camunda-platform-images (patch) ([#8003](https://github.com/camunda/camunda-platform-helm/issues/8003)) ([ba73670](https://github.com/camunda/camunda-platform-helm/commit/ba73670536d764f35a009ad45d2d3ec145ccc9ef))
* update patch-grouped (patch) ([#7820](https://github.com/camunda/camunda-platform-helm/issues/7820)) ([61002c6](https://github.com/camunda/camunda-platform-helm/commit/61002c6000b144199bb0179def746c3c6aceb2b3))

## [14.12.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.2...camunda-platform-8.9-14.12.3) (2026-11-19)


### Bug Fixes

* **8.8,8.9:** declare bundled subchart image tags ([#7938](https://github.com/camunda/camunda-platform-helm/issues/7938)) ([051a1a2](https://github.com/camunda/camunda-platform-helm/commit/051a1a2dd3f19cadc588420c2dc9f34dc5fb3bdf))
* **8.8,8.9:** declare bundled subchart values [ready] ([#7890](https://github.com/camunda/camunda-platform-helm/issues/7890)) ([4e72ccf](https://github.com/camunda/camunda-platform-helm/commit/4e72ccf4ef8fec000704d342110149a701594087))
* apply global pullPolicy to optimize migration init container ([#7882](https://github.com/camunda/camunda-platform-helm/issues/7882)) ([42b9ab1](https://github.com/camunda/camunda-platform-helm/commit/42b9ab159aa6b4720a0be521180c6b863fab5c5c))
* disable BASE64 intrinsics in Keycloak and Elasticsearch for CVE-2026-114938 ([#7954](https://github.com/camunda/camunda-platform-helm/issues/7954)) ([d32c9ff](https://github.com/camunda/camunda-platform-helm/commit/d32c9ffb144a621dfd51bcd0ed3b566bd8f72f1e))
* keep the 8.9 connectors headless Service as ClusterIP when connectors.service.type changes ([#7859](https://github.com/camunda/camunda-platform-helm/issues/7859)) ([4e02da1](https://github.com/camunda/camunda-platform-helm/commit/4e02da16be96e938d291940aa43e5e6410b0d93b))
* warn that bitnamilegacy images still trust the compromised eMudhra roots ([#7906](https://github.com/camunda/camunda-platform-helm/issues/7906)) ([26d16ec](https://github.com/camunda/camunda-platform-helm/commit/26d16ec99ec56d8e4aecad99203cee1af1a52604))


### Documentation

* correct the legacy exporter removal procedure in the chart READMEs ([#7900](https://github.com/camunda/camunda-platform-helm/issues/7900)) ([fcfe3f1](https://github.com/camunda/camunda-platform-helm/commit/fcfe3f1a98ea84bb837a6524c97789c7bcd8ef68))


### Dependencies

* update camunda-platform-images (patch) ([#7878](https://github.com/camunda/camunda-platform-helm/issues/7878)) ([2e321fc](https://github.com/camunda/camunda-platform-helm/commit/2e321fc24f0bdfc97d5252ba13053dbcff8f49c3))
* update camunda-platform-images (patch) ([#7948](https://github.com/camunda/camunda-platform-helm/issues/7948)) ([24c3363](https://github.com/camunda/camunda-platform-helm/commit/24c33630ca87012318741b003168dcddf4520d8e))
* update camunda-platform-images (patch) ([#7955](https://github.com/camunda/camunda-platform-helm/issues/7955)) ([ed88ff2](https://github.com/camunda/camunda-platform-helm/commit/ed88ff2c9c084f0c192f07eda5781fc086c16016))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.25 ([#7896](https://github.com/camunda/camunda-platform-helm/issues/7896)) ([1805ce2](https://github.com/camunda/camunda-platform-helm/commit/1805ce2cf7ff326dd129bac3e1cc328c362b1148))

## [14.12.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.1...camunda-platform-8.9-14.12.2) (2026-11-06)


### Bug Fixes

* include global.host in the Camunda REST API URL ([#7791](https://github.com/camunda/camunda-platform-helm/issues/7791)) ([c069939](https://github.com/camunda/camunda-platform-helm/commit/c069939597fec3b4a81aa4022cdddec93d05acc1))


### Dependencies

* update camunda-platform-images (patch) ([#7842](https://github.com/camunda/camunda-platform-helm/issues/7842)) ([3757c4b](https://github.com/camunda/camunda-platform-helm/commit/3757c4b0eac53daa29e198b5b26bef7e5975b7b9))
* update camunda-platform-images (patch) ([#7856](https://github.com/camunda/camunda-platform-helm/issues/7856)) ([e769321](https://github.com/camunda/camunda-platform-helm/commit/e76932181ce7b858208843eddceb1d11674316a5))
* update camunda-platform-images (patch) ([#7865](https://github.com/camunda/camunda-platform-helm/issues/7865)) ([839db2b](https://github.com/camunda/camunda-platform-helm/commit/839db2b945f746c45328a2ad104c2d3d485a99e5))

## [14.12.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.12.0...camunda-platform-8.9-14.12.1) (2026-11-03)


### Bug Fixes

* **8.9,8.10,8.11:** omit empty elasticsearch username from optimize environment-config [ready] ([#7824](https://github.com/camunda/camunda-platform-helm/issues/7824)) ([75bc0aa](https://github.com/camunda/camunda-platform-helm/commit/75bc0aa0b2fffd597f3594686aec97af1b82de0d))
* pin Bitnami Premium exporter and config-cli tags in 8.9 values-enterprise.yaml [ready] ([#7767](https://github.com/camunda/camunda-platform-helm/issues/7767)) ([ad48dc5](https://github.com/camunda/camunda-platform-helm/commit/ad48dc5450eefcbaff1b3815b26e3abc956ea252))
* pin Bitnami Premium os-shell tag in 8.9 values-enterprise.yaml ([#7762](https://github.com/camunda/camunda-platform-helm/issues/7762)) ([b42a483](https://github.com/camunda/camunda-platform-helm/commit/b42a4837a1cfae2b4d71274ade3907ae8b251698))
* render 8.9 RDBMS connection from storage type and warn without a JDBC URL ([#7526](https://github.com/camunda/camunda-platform-helm/issues/7526)) ([040d9a8](https://github.com/camunda/camunda-platform-helm/commit/040d9a80fc1b3961547a8bdcd25fcef5ece6bcf8))


### Dependencies

* update camunda-platform-images (patch) ([#7680](https://github.com/camunda/camunda-platform-helm/issues/7680)) ([3262615](https://github.com/camunda/camunda-platform-helm/commit/3262615583c1db30345d8ade9d7a9c7f7727537b))
* update camunda-platform-images (patch) ([#7752](https://github.com/camunda/camunda-platform-helm/issues/7752)) ([98e35f3](https://github.com/camunda/camunda-platform-helm/commit/98e35f38db599324fa420221ecd4cf10f2ab7008))
* update camunda-platform-images (patch) ([#7817](https://github.com/camunda/camunda-platform-helm/issues/7817)) ([685c64b](https://github.com/camunda/camunda-platform-helm/commit/685c64b5405785d135dc8696da999530ed3d66ea))
* update camunda-platform-images (patch) ([#7821](https://github.com/camunda/camunda-platform-helm/issues/7821)) ([d97bfda](https://github.com/camunda/camunda-platform-helm/commit/d97bfda0bc5535223b9380c91015aa6ff9bb21fc))
* update camunda-platform-images (patch) ([#7825](https://github.com/camunda/camunda-platform-helm/issues/7825)) ([9948c84](https://github.com/camunda/camunda-platform-helm/commit/9948c84cfab87e9215abe00e7f1fc8de4d73bde8))
* update camunda-platform-images (patch) ([#7827](https://github.com/camunda/camunda-platform-helm/issues/7827)) ([ae76d29](https://github.com/camunda/camunda-platform-helm/commit/ae76d29dc339dfc09ca3a0a36b41117fdcf42442))
* update minor-grouped (minor) ([#7784](https://github.com/camunda/camunda-platform-helm/issues/7784)) ([1f513c0](https://github.com/camunda/camunda-platform-helm/commit/1f513c011474dc1fdea773d082c2451de1e7b5a4))
* update minor-updates (minor) ([#7721](https://github.com/camunda/camunda-platform-helm/issues/7721)) ([a179706](https://github.com/camunda/camunda-platform-helm/commit/a179706cc0ceaeb7a8347c207b2dfadd30520d7d))
* update patch-updates (patch) ([#7727](https://github.com/camunda/camunda-platform-helm/issues/7727)) ([0cd2b5f](https://github.com/camunda/camunda-platform-helm/commit/0cd2b5fe26f158b0c919b538ba6dc1d637656487))
* update patch-updates (patch) ([#7741](https://github.com/camunda/camunda-platform-helm/issues/7741)) ([88751e0](https://github.com/camunda/camunda-platform-helm/commit/88751e060db7fa33fd818aff602b5d2d8a379a68))
* upgrade golang version to 1.27.3 ([#7675](https://github.com/camunda/camunda-platform-helm/issues/7675)) ([89ecc30](https://github.com/camunda/camunda-platform-helm/commit/89ecc30da8aed16f5ea7813308dc3f698d6ef35d))

## [14.12.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.11.2...camunda-platform-8.9-14.12.0) (2026-10-23)


### Features

* add quick install values with embedded H2 [ready] ([#7641](https://github.com/camunda/camunda-platform-helm/issues/7641)) ([6329edc](https://github.com/camunda/camunda-platform-helm/commit/6329edceaf52c000f4f4a5c3ee4a339cc1a823df))


### Dependencies

* update camunda-platform-images (patch) ([#7639](https://github.com/camunda/camunda-platform-helm/issues/7639)) ([6527ba0](https://github.com/camunda/camunda-platform-helm/commit/6527ba051a9d28c6c5fcc7479a052e2f1c03acad))
* update camunda-platform-images (patch) ([#7670](https://github.com/camunda/camunda-platform-helm/issues/7670)) ([5180eae](https://github.com/camunda/camunda-platform-helm/commit/5180eae12ed196054950c0b3ff704fce37ad9ab4))
* update patch-updates (patch) ([#7618](https://github.com/camunda/camunda-platform-helm/issues/7618)) ([c565042](https://github.com/camunda/camunda-platform-helm/commit/c56504296275003045f3a448bde080eedcde2d3d))
* update patch-updates (patch) ([#7671](https://github.com/camunda/camunda-platform-helm/issues/7671)) ([922bc3e](https://github.com/camunda/camunda-platform-helm/commit/922bc3e8618f76d0b29a32af0c8fe5cccc382ac0))

## [14.11.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.11.1...camunda-platform-8.9-14.11.2) (2026-10-21)


### Bug Fixes

* **8.9:** keep Gateway API redirects on HTTPS for bare Web Modeler, Orchestration and Optimize paths ([#7564](https://github.com/camunda/camunda-platform-helm/issues/7564)) ([ec69bd2](https://github.com/camunda/camunda-platform-helm/commit/ec69bd2331428d97b82ef9e4c5c235c75697a6a1))
* cover 8.9 upgrade values without breaking installs [ready] ([#7535](https://github.com/camunda/camunda-platform-helm/issues/7535)) ([4764fac](https://github.com/camunda/camunda-platform-helm/commit/4764fac3213004b0097496949b7c158e89b1836d))
* honor env replication factor override in dual-region warning ([#7556](https://github.com/camunda/camunda-platform-helm/issues/7556)) ([2235e7a](https://github.com/camunda/camunda-platform-helm/commit/2235e7a46cec5ddd13d23a8d8d8e1f68773ca845))
* render the Identity and Optimize ServiceMonitors only when their component is deployed ([#7555](https://github.com/camunda/camunda-platform-helm/issues/7555)) ([dd60ab1](https://github.com/camunda/camunda-platform-helm/commit/dd60ab1650db0bd378883f4f3f92a7474ca7f490))
* warn when global.noSecondaryStorage conflicts with orchestration secondary storage type ([#7512](https://github.com/camunda/camunda-platform-helm/issues/7512)) ([8de458a](https://github.com/camunda/camunda-platform-helm/commit/8de458a8fe69fe7560aac5a60fbb26c7864a77e1))
* warn when orchestration OIDC endpoints are not absolute URLs ([#7501](https://github.com/camunda/camunda-platform-helm/issues/7501)) ([1d28c06](https://github.com/camunda/camunda-platform-helm/commit/1d28c0676134aa414bef41d57c4323c311adced6))
* warn when the dual-region replication factor is not 4 ([#7506](https://github.com/camunda/camunda-platform-helm/issues/7506)) ([58ac756](https://github.com/camunda/camunda-platform-helm/commit/58ac756f862d66946e1ba104350e668eaf0ff2f5))


### Dependencies

* update camunda-platform-images (patch) ([#7421](https://github.com/camunda/camunda-platform-helm/issues/7421)) ([a5ee96e](https://github.com/camunda/camunda-platform-helm/commit/a5ee96e435b83c3964552d94788fe1765e152b5a))
* update camunda-platform-images (patch) ([#7520](https://github.com/camunda/camunda-platform-helm/issues/7520)) ([cc9bf01](https://github.com/camunda/camunda-platform-helm/commit/cc9bf0141756c408ebed655276447845ecc13bab))
* update camunda-platform-images (patch) ([#7558](https://github.com/camunda/camunda-platform-helm/issues/7558)) ([42dcd61](https://github.com/camunda/camunda-platform-helm/commit/42dcd61afbd3331d882359c924a314c1dd445055))
* update camunda-platform-images (patch) ([#7621](https://github.com/camunda/camunda-platform-helm/issues/7621)) ([9a7a67d](https://github.com/camunda/camunda-platform-helm/commit/9a7a67d730f24f5c6d717406481926c436bdea4f))
* update camunda/console docker tag to v8.9.126 ([#7519](https://github.com/camunda/camunda-platform-helm/issues/7519)) ([883d8ba](https://github.com/camunda/camunda-platform-helm/commit/883d8ba81e2fcbe7eeb569dcddd2947109a7b184))
* update patch-updates (patch) ([#7518](https://github.com/camunda/camunda-platform-helm/issues/7518)) ([568a320](https://github.com/camunda/camunda-platform-helm/commit/568a320b1aeb087bbf9fb17b3d2125fc4b89c69c))
* update patch-updates (patch) ([#7521](https://github.com/camunda/camunda-platform-helm/issues/7521)) ([b311bbe](https://github.com/camunda/camunda-platform-helm/commit/b311bbe5c073e7d87146a22c162411ba37e07aaa))
* update patch-updates (patch) ([#7561](https://github.com/camunda/camunda-platform-helm/issues/7561)) ([7708f81](https://github.com/camunda/camunda-platform-helm/commit/7708f81a1ec92e2e442b3c000a6219b48252baa3))
* update patch-updates (patch) ([#7579](https://github.com/camunda/camunda-platform-helm/issues/7579)) ([50663bf](https://github.com/camunda/camunda-platform-helm/commit/50663bf80ace96115e1a37a1cfeb3d03ff4bf7c3))
* update patch-updates (patch) ([#7605](https://github.com/camunda/camunda-platform-helm/issues/7605)) ([43a8d47](https://github.com/camunda/camunda-platform-helm/commit/43a8d4731704df2b8839a67cd8564fb67e3e95fe))
* update patch-updates (patch) ([#7614](https://github.com/camunda/camunda-platform-helm/issues/7614)) ([4005f79](https://github.com/camunda/camunda-platform-helm/commit/4005f793c7423ff4fad3336bc040cd14a5cc6ea0))

## [14.11.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.11.0...camunda-platform-8.9-14.11.1) (2026-10-07)


### Bug Fixes

* deprecate defaultRoles admin and connectors mappingRules in 8.10 ([#7373](https://github.com/camunda/camunda-platform-helm/issues/7373)) ([6e1d5f7](https://github.com/camunda/camunda-platform-helm/commit/6e1d5f723ccad0107050c9777b91774ad112d476))
* use the image tag for app.kubernetes.io/version when an image digest is set ([#7447](https://github.com/camunda/camunda-platform-helm/issues/7447)) ([56f1be3](https://github.com/camunda/camunda-platform-helm/commit/56f1be3ee033bc4bda53dd69a1e6680b9c9b2fe1))
* warn or fail on Web Modeler restapi Recreate without existingClaim ([#7459](https://github.com/camunda/camunda-platform-helm/issues/7459)) ([4f62cdb](https://github.com/camunda/camunda-platform-helm/commit/4f62cdb09ec84701ab083acde148a6518bd1740e))
* warn when the multi-region cluster size is not a multiple of the region count ([#7445](https://github.com/camunda/camunda-platform-helm/issues/7445)) ([712ca25](https://github.com/camunda/camunda-platform-helm/commit/712ca25c15dc1332526c29cd430910dfd349ccd2))


### Documentation

* document that the orchestration usernameClaim also sets the Web Modeler claim ([#7455](https://github.com/camunda/camunda-platform-helm/issues/7455)) ([13f4037](https://github.com/camunda/camunda-platform-helm/commit/13f40374957df9b8d834fa34af8ab57a3ab7a796))


### Dependencies

* update camunda-platform-images (patch) ([#7380](https://github.com/camunda/camunda-platform-helm/issues/7380)) ([414bb27](https://github.com/camunda/camunda-platform-helm/commit/414bb2789fb5f597d65421f97db6adb445db30ec))
* update patch-updates (patch) ([#7448](https://github.com/camunda/camunda-platform-helm/issues/7448)) ([604bd8e](https://github.com/camunda/camunda-platform-helm/commit/604bd8ef0d10864a0f9e6ff304c1086b51222b1e))
* update patch-updates (patch) ([#7475](https://github.com/camunda/camunda-platform-helm/issues/7475)) ([5dd41b4](https://github.com/camunda/camunda-platform-helm/commit/5dd41b4bb4c46d3c75b3fb9717d448ab2eaca1e5))
* update patch-updates (patch) ([#7477](https://github.com/camunda/camunda-platform-helm/issues/7477)) ([1ca8ee2](https://github.com/camunda/camunda-platform-helm/commit/1ca8ee25dca444916e25ab43ca99fbb4d9e9ff20))
* update patch-updates (patch) ([#7483](https://github.com/camunda/camunda-platform-helm/issues/7483)) ([5713eb8](https://github.com/camunda/camunda-platform-helm/commit/5713eb88aaaa65df4ee2e3bfa75ef505bc36a024))

## [14.11.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.10.1...camunda-platform-8.9-14.11.0) (2026-09-30)


### Features

* **8.8,8.9,8.10:** document and validate ReadWriteOncePod for broker PVCs ([#7022](https://github.com/camunda/camunda-platform-helm/issues/7022)) ([d7b679a](https://github.com/camunda/camunda-platform-helm/commit/d7b679ada3a54d1bc1d02a40ff57b75be32584d8))
* **8.9:** support orchestration releases managed by Camunda Hub ([#7009](https://github.com/camunda/camunda-platform-helm/issues/7009)) ([1a705bd](https://github.com/camunda/camunda-platform-helm/commit/1a705bdfd4ad3674b95535964feddcb2fc331678))
* warn Helm v3 users in 8.9 that Helm v3 security fixes end on February 10, 2027 ([#7352](https://github.com/camunda/camunda-platform-helm/issues/7352)) ([7e2aeed](https://github.com/camunda/camunda-platform-helm/commit/7e2aeed42d6932805163c454e47b5508bf9c2d91))


### Bug Fixes

* **8.9:** drop legacy connect.type from the camundaexporter registration ([#7282](https://github.com/camunda/camunda-platform-helm/issues/7282)) ([72df89e](https://github.com/camunda/camunda-platform-helm/commit/72df89e7c08020d19c1fba04d518a5d7c0699286))
* allow overriding external ingress protocol ([#7109](https://github.com/camunda/camunda-platform-helm/issues/7109)) ([f83aec3](https://github.com/camunda/camunda-platform-helm/commit/f83aec30d5d5a06d3d40b459b6c81a3483da6a47))
* bind Azure document store secrets on 8.9 ([#7175](https://github.com/camunda/camunda-platform-helm/issues/7175)) ([9991a42](https://github.com/camunda/camunda-platform-helm/commit/9991a42a9da6b0ba6ba7f57070eae9716571c742))
* documentStore cloud credentials misuse ([#7200](https://github.com/camunda/camunda-platform-helm/issues/7200)) ([ff896bf](https://github.com/camunda/camunda-platform-helm/commit/ff896bfe04d34f1f8e5896e1dbdd8dce4724f734))
* only add Web Modeler / Camunda Hub audience if enabled ([#7289](https://github.com/camunda/camunda-platform-helm/issues/7289)) ([27f4b53](https://github.com/camunda/camunda-platform-helm/commit/27f4b5367dbeeb00f15c716170e91e5be3419667))


### Documentation

* clarify bundled keycloak context path configuration ([#7301](https://github.com/camunda/camunda-platform-helm/issues/7301)) ([7cba0f1](https://github.com/camunda/camunda-platform-helm/commit/7cba0f18b4aa3d49db3618ac850ea996c77a4cbb))
* correct the minimum Helm version to 3.10 ([#7357](https://github.com/camunda/camunda-platform-helm/issues/7357)) ([14f9179](https://github.com/camunda/camunda-platform-helm/commit/14f9179c9d6d9a59d959aade2fd5d042aa1d001d))


### Dependencies

* update camunda-platform-images (patch) ([#7235](https://github.com/camunda/camunda-platform-helm/issues/7235)) ([218f3c2](https://github.com/camunda/camunda-platform-helm/commit/218f3c23925f035dcb95faab6f77ea61b1dab3b5))
* update camunda-platform-images (patch) ([#7298](https://github.com/camunda/camunda-platform-helm/issues/7298)) ([b68d324](https://github.com/camunda/camunda-platform-helm/commit/b68d324f1e0edccb6c7491b8bac61fdf9b437e18))
* update camunda-platform-images (patch) ([#7350](https://github.com/camunda/camunda-platform-helm/issues/7350)) ([85b7b99](https://github.com/camunda/camunda-platform-helm/commit/85b7b998ffa80a61d3369995fd8d7b79d2f8ea53))
* update camunda-platform-images (patch) ([#7363](https://github.com/camunda/camunda-platform-helm/issues/7363)) ([3fa30c9](https://github.com/camunda/camunda-platform-helm/commit/3fa30c92117fa9d64beb4187b376ae63a2e85cc1))
* update camunda-platform-images (patch) ([#7365](https://github.com/camunda/camunda-platform-helm/issues/7365)) ([0799143](https://github.com/camunda/camunda-platform-helm/commit/07991434d611e13207412da66c59c9decef124ba))
* update camunda/connectors-bundle docker tag to v8.9.14 ([#7361](https://github.com/camunda/camunda-platform-helm/issues/7361)) ([f535c64](https://github.com/camunda/camunda-platform-helm/commit/f535c6496da24f07caaaafa95bd9e5a43b2c45c7))
* update camunda/console docker tag to v8.9.109 ([#7250](https://github.com/camunda/camunda-platform-helm/issues/7250)) ([c8f3cdc](https://github.com/camunda/camunda-platform-helm/commit/c8f3cdc520c0148e0fed5933f93b99bece3697f0))
* update camunda/console docker tag to v8.9.110 ([#7270](https://github.com/camunda/camunda-platform-helm/issues/7270)) ([a11fab2](https://github.com/camunda/camunda-platform-helm/commit/a11fab266a5937bd89363f603442f35e5cd5db83))
* update camunda/console docker tag to v8.9.111 ([#7280](https://github.com/camunda/camunda-platform-helm/issues/7280)) ([4c5ca1c](https://github.com/camunda/camunda-platform-helm/commit/4c5ca1c756b80152f281bb63c6fa7998cc021ebe))
* update camunda/console docker tag to v8.9.116 ([#7364](https://github.com/camunda/camunda-platform-helm/issues/7364)) ([6dadca4](https://github.com/camunda/camunda-platform-helm/commit/6dadca4f2e5fb0e4178e5235416623c827050571))
* update camunda/web-modeler-restapi docker tag to v8.9.10 ([#7378](https://github.com/camunda/camunda-platform-helm/issues/7378)) ([7f7bd9a](https://github.com/camunda/camunda-platform-helm/commit/7f7bd9a4d4b49cac7a3141b6b69f7bcc59ba8b28))

## [14.10.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.10.0...camunda-platform-8.9-14.10.1) (2026-09-18)


### Bug Fixes

* **8.9:** keep camundaexporter registration for legacy exporter args ([#7044](https://github.com/camunda/camunda-platform-helm/issues/7044)) ([f7650de](https://github.com/camunda/camunda-platform-helm/commit/f7650de66d02979c3eff3167e24db03a89527df1))
* stop management identity from provisioning disabled components ([#7051](https://github.com/camunda/camunda-platform-helm/issues/7051)) ([bf72b13](https://github.com/camunda/camunda-platform-helm/commit/bf72b1357f43b12f36159d9a05c2623caf5235da))
* warn that the bundled Keycloak image line is frozen and affected by CVE-2026-18963 ([#6998](https://github.com/camunda/camunda-platform-helm/issues/6998)) ([a075fa1](https://github.com/camunda/camunda-platform-helm/commit/a075fa1c82b9aa20c2541ff95e967cedd1cda560))


### Dependencies

* update camunda-platform-images (patch) ([#7214](https://github.com/camunda/camunda-platform-helm/issues/7214)) ([93d9e57](https://github.com/camunda/camunda-platform-helm/commit/93d9e57f494b4a944ed895a52b94cc9a5f3c383c))
* update camunda-platform-images (patch) ([#7217](https://github.com/camunda/camunda-platform-helm/issues/7217)) ([6de0235](https://github.com/camunda/camunda-platform-helm/commit/6de02357784d177418fee0a9d425e6df2e03b129))
* update camunda-platform-images (patch) ([#7233](https://github.com/camunda/camunda-platform-helm/issues/7233)) ([d433476](https://github.com/camunda/camunda-platform-helm/commit/d4334766e51afdf37db8fc611484dcb7bbdac435))
* update camunda/console docker tag to v8.9.100 ([#7168](https://github.com/camunda/camunda-platform-helm/issues/7168)) ([39c3967](https://github.com/camunda/camunda-platform-helm/commit/39c3967add3a11bbe7e81387d15b171e02fd8fc0))
* update camunda/console docker tag to v8.9.101 ([#7170](https://github.com/camunda/camunda-platform-helm/issues/7170)) ([413e004](https://github.com/camunda/camunda-platform-helm/commit/413e004000441db27364b743e073fab992567be7))
* update camunda/console docker tag to v8.9.102 ([#7171](https://github.com/camunda/camunda-platform-helm/issues/7171)) ([55d9c70](https://github.com/camunda/camunda-platform-helm/commit/55d9c7053aa32c21b0d69933b7b105ae121aed01))
* update camunda/console docker tag to v8.9.103 ([#7172](https://github.com/camunda/camunda-platform-helm/issues/7172)) ([ccdeeaf](https://github.com/camunda/camunda-platform-helm/commit/ccdeeaf3b294f24f05dd775c4553e94ba320a7ba))
* update camunda/console docker tag to v8.9.105 ([#7184](https://github.com/camunda/camunda-platform-helm/issues/7184)) ([0bf7a13](https://github.com/camunda/camunda-platform-helm/commit/0bf7a1318412c4b11bd5dcac37dbd267a3480f68))
* update camunda/console docker tag to v8.9.107 ([#7227](https://github.com/camunda/camunda-platform-helm/issues/7227)) ([36a87f4](https://github.com/camunda/camunda-platform-helm/commit/36a87f48ef283b97de14c9c9d7d5f887ce9e7996))
* update camunda/console docker tag to v8.9.94 ([#7101](https://github.com/camunda/camunda-platform-helm/issues/7101)) ([c398f6a](https://github.com/camunda/camunda-platform-helm/commit/c398f6a11d98db591fe6b5924818454f002574b9))
* update camunda/console docker tag to v8.9.95 ([#7106](https://github.com/camunda/camunda-platform-helm/issues/7106)) ([a80133a](https://github.com/camunda/camunda-platform-helm/commit/a80133ad3364bcab8c435336edf04f49988ad11c))
* update camunda/console docker tag to v8.9.95 ([#7107](https://github.com/camunda/camunda-platform-helm/issues/7107)) ([36e9673](https://github.com/camunda/camunda-platform-helm/commit/36e9673e3600e9d236d2b8f1f425f65a1e4650dc))
* update camunda/console docker tag to v8.9.97 ([#7165](https://github.com/camunda/camunda-platform-helm/issues/7165)) ([d77f428](https://github.com/camunda/camunda-platform-helm/commit/d77f428d6f676c97dbe569aa72947a472f032757))
* update camunda/console docker tag to v8.9.98 ([#7167](https://github.com/camunda/camunda-platform-helm/issues/7167)) ([211f790](https://github.com/camunda/camunda-platform-helm/commit/211f790181c788ccdab965fef0b2cd2175fd5b00))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.7.4 ([#7208](https://github.com/camunda/camunda-platform-helm/issues/7208)) ([2fe0317](https://github.com/camunda/camunda-platform-helm/commit/2fe0317bf46f42513c63d42656ff532a3e62e9de))


### Refactors

* omit empty init container blocks ([#7082](https://github.com/camunda/camunda-platform-helm/issues/7082)) ([8aab0c7](https://github.com/camunda/camunda-platform-helm/commit/8aab0c74e89fc1586cdde2cd4ea4ecdfcb9301f8))

## [14.10.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.9.0...camunda-platform-8.9-14.10.0) (2026-09-07)


### Features

* **8.10:** add Camunda Hub database migration phases ([#6788](https://github.com/camunda/camunda-platform-helm/issues/6788)) ([67fab8a](https://github.com/camunda/camunda-platform-helm/commit/67fab8ab8531396e1ed3056093f8b61860748081))


### Dependencies

* update camunda-platform-images (patch) ([#7005](https://github.com/camunda/camunda-platform-helm/issues/7005)) ([a18abd0](https://github.com/camunda/camunda-platform-helm/commit/a18abd09d3cd717539791e74b7728f43a9a855dd))
* update camunda-platform-images (patch) ([#7060](https://github.com/camunda/camunda-platform-helm/issues/7060)) ([0f2e375](https://github.com/camunda/camunda-platform-helm/commit/0f2e375e53f3290e8787d5cc6479e7bf8e0528b2))
* update camunda-platform-images to v8.9.19 ([#7063](https://github.com/camunda/camunda-platform-helm/issues/7063)) ([6fe9c74](https://github.com/camunda/camunda-platform-helm/commit/6fe9c746b816e24661bcc51887f5dd24a0de89c6))
* update camunda/console docker tag to v8.9.92 ([#7035](https://github.com/camunda/camunda-platform-helm/issues/7035)) ([55feb6b](https://github.com/camunda/camunda-platform-helm/commit/55feb6bd9c6aaad5453852b477e95586b641c45d))
* update camunda/console docker tag to v8.9.93 ([#7048](https://github.com/camunda/camunda-platform-helm/issues/7048)) ([2062e3a](https://github.com/camunda/camunda-platform-helm/commit/2062e3a547927ec079f51c7d4207f4aa7406542d))
* update patch-updates (patch) ([#7036](https://github.com/camunda/camunda-platform-helm/issues/7036)) ([6dac44a](https://github.com/camunda/camunda-platform-helm/commit/6dac44ac97b4996c73c615871758e20446cbbaf0))
* update patch-updates (patch) ([#7050](https://github.com/camunda/camunda-platform-helm/issues/7050)) ([b866d85](https://github.com/camunda/camunda-platform-helm/commit/b866d8533454bd9f6f57ddc75a45a2a82c095082))
* update patch-updates (patch) ([#7061](https://github.com/camunda/camunda-platform-helm/issues/7061)) ([23c0887](https://github.com/camunda/camunda-platform-helm/commit/23c08879f86c8e05affa94ed3020be36f5ea8bbb))

## [14.9.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.5...camunda-platform-8.9-14.9.0) (2026-09-01)


### Features

* add generic appProtocol support for Service ports in 8.9 ([#6664](https://github.com/camunda/camunda-platform-helm/issues/6664)) ([e9c6f56](https://github.com/camunda/camunda-platform-helm/commit/e9c6f567d8595a852d6dfb1237f1c4597a7667f3))


### Documentation

* document stable pod labels for Web Modeler anti-affinity rules ([#6931](https://github.com/camunda/camunda-platform-helm/issues/6931)) ([a374ffb](https://github.com/camunda/camunda-platform-helm/commit/a374ffb748e291947afe1874565870c4a744cc98))


### Dependencies

* update camunda-platform-images (patch) ([#6991](https://github.com/camunda/camunda-platform-helm/issues/6991)) ([f7fd20f](https://github.com/camunda/camunda-platform-helm/commit/f7fd20f6f18a9966e260e9ea1a7daa2f9849ec69))
* update camunda-platform-images (patch) ([#6993](https://github.com/camunda/camunda-platform-helm/issues/6993)) ([b02f60f](https://github.com/camunda/camunda-platform-helm/commit/b02f60fbcf9115be8e9b997fdb5ad42576afb82a))
* update camunda/connectors-bundle docker tag to v8.9.9 ([#6976](https://github.com/camunda/camunda-platform-helm/issues/6976)) ([e9a2521](https://github.com/camunda/camunda-platform-helm/commit/e9a2521afa4590f156d707efc3d149e1aa17ebcb))
* update camunda/console docker tag to v8.9.89 ([#6960](https://github.com/camunda/camunda-platform-helm/issues/6960)) ([8388268](https://github.com/camunda/camunda-platform-helm/commit/838826804dda0d145680c9ae60db6f6fed80c74c))
* update camunda/console docker tag to v8.9.90 ([#6968](https://github.com/camunda/camunda-platform-helm/issues/6968)) ([124f11c](https://github.com/camunda/camunda-platform-helm/commit/124f11c3cf6fcbfe30ddd32ee7626c63b93384e4))
* update camunda/console docker tag to v8.9.91 ([#6986](https://github.com/camunda/camunda-platform-helm/issues/6986)) ([7a4c9bd](https://github.com/camunda/camunda-platform-helm/commit/7a4c9bd291cd2494ca94388d041c17197b3ee51f))
* update patch-updates (patch) ([#6967](https://github.com/camunda/camunda-platform-helm/issues/6967)) ([0aa0fe4](https://github.com/camunda/camunda-platform-helm/commit/0aa0fe4e2bff35a75214ec6da4a025e3fb806fb2))
* update patch-updates (patch) ([#6992](https://github.com/camunda/camunda-platform-helm/issues/6992)) ([5aa6614](https://github.com/camunda/camunda-platform-helm/commit/5aa6614093a79567e36116793845b1fc87bf8748))
* update patch-updates (patch) ([#6994](https://github.com/camunda/camunda-platform-helm/issues/6994)) ([23d294a](https://github.com/camunda/camunda-platform-helm/commit/23d294a661df5f2ddb9834a92cefa632008ea9fb))


### Refactors

* **8.9,8.10:** remove redundant camundaexporter from zeebe.broker.exporters ([#6454](https://github.com/camunda/camunda-platform-helm/issues/6454)) ([8a99505](https://github.com/camunda/camunda-platform-helm/commit/8a99505a2e483c55c726a4cad83e8b0c6f4f6880))

## [14.8.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.4...camunda-platform-8.9-14.8.5) (2026-08-24)


### Bug Fixes

* **8.10:** back Connectors and Identity /tmp with a per-pod ephemeral volume ([#6522](https://github.com/camunda/camunda-platform-helm/issues/6522)) ([1166702](https://github.com/camunda/camunda-platform-helm/commit/1166702e3994d04e44a5fc012978a369c37ad1ed))
* align legacy exporter with its component datastore source ([#6840](https://github.com/camunda/camunda-platform-helm/issues/6840)) ([5e9744e](https://github.com/camunda/camunda-platform-helm/commit/5e9744e954d208995ea9fc48894fe9be77713ed1))
* stop exposing credentials in deployment output ([#6796](https://github.com/camunda/camunda-platform-helm/issues/6796)) ([df46015](https://github.com/camunda/camunda-platform-helm/commit/df460152d7606161360becd97e6265be9d26e295))


### Dependencies

* update camunda-platform-images to v8.9.17 ([#6934](https://github.com/camunda/camunda-platform-helm/issues/6934)) ([afee136](https://github.com/camunda/camunda-platform-helm/commit/afee1365d0fb228108a4831ce3b1b68d88298cd5))
* update camunda/console docker tag to v8.9.88 ([#6922](https://github.com/camunda/camunda-platform-helm/issues/6922)) ([b8b8c3c](https://github.com/camunda/camunda-platform-helm/commit/b8b8c3ce3fd67340bb7c6af6d42fefcde77bb3aa))
* update minor-updates (minor) ([#6936](https://github.com/camunda/camunda-platform-helm/issues/6936)) ([d9a1bfe](https://github.com/camunda/camunda-platform-helm/commit/d9a1bfe638bc454d75478bd49389ade83291a594))
* update patch-updates (patch) ([#6923](https://github.com/camunda/camunda-platform-helm/issues/6923)) ([c9e6e67](https://github.com/camunda/camunda-platform-helm/commit/c9e6e6774fe84a904e87c249cf31db7c3d690b90))
* update patch-updates (patch) ([#6937](https://github.com/camunda/camunda-platform-helm/issues/6937)) ([91cda07](https://github.com/camunda/camunda-platform-helm/commit/91cda07d924f88447639513a40f6e6622a28a984))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.7.2 ([#6930](https://github.com/camunda/camunda-platform-helm/issues/6930)) ([e9c539c](https://github.com/camunda/camunda-platform-helm/commit/e9c539c30c1d4d4affdccb4ccae953a990364b54))

## [14.8.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.3...camunda-platform-8.9-14.8.4) (2026-08-19)


### Dependencies

* update camunda-platform-images (patch) ([#6875](https://github.com/camunda/camunda-platform-helm/issues/6875)) ([f3d2215](https://github.com/camunda/camunda-platform-helm/commit/f3d22153b8e95e3349f02a2eb287f3dfb6c39f5a))
* update camunda-platform-images (patch) ([#6888](https://github.com/camunda/camunda-platform-helm/issues/6888)) ([6a398cf](https://github.com/camunda/camunda-platform-helm/commit/6a398cfced854d4fb29f9860347cd90a0d6a30aa))
* update camunda/console docker tag to v8.9.86 ([#6885](https://github.com/camunda/camunda-platform-helm/issues/6885)) ([cc02ea6](https://github.com/camunda/camunda-platform-helm/commit/cc02ea683644d7d2c948f3691173cefbe70a270e))
* update camunda/console docker tag to v8.9.86 ([#6886](https://github.com/camunda/camunda-platform-helm/issues/6886)) ([8edfc2a](https://github.com/camunda/camunda-platform-helm/commit/8edfc2a57e0e94cf669628184aeb586dc4741c54))
* update patch-updates (patch) ([#6872](https://github.com/camunda/camunda-platform-helm/issues/6872)) ([dba7942](https://github.com/camunda/camunda-platform-helm/commit/dba794262404ddc4d329e6306e932990c9111fc9))
* update patch-updates (patch) ([#6880](https://github.com/camunda/camunda-platform-helm/issues/6880)) ([71d47e8](https://github.com/camunda/camunda-platform-helm/commit/71d47e8ae9c4cd1352ff272d21799bed56753385))

## [14.8.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.2...camunda-platform-8.9-14.8.3) (2026-08-14)


### Bug Fixes

* **8.9:** back Web Modeler restapi /tmp with a per-pod ephemeral volume ([#6027](https://github.com/camunda/camunda-platform-helm/issues/6027)) ([015b4e8](https://github.com/camunda/camunda-platform-helm/commit/015b4e841b7b266c6a3928b829593955fab076bb))


### Dependencies

* update camunda-platform-images (patch) ([#6865](https://github.com/camunda/camunda-platform-helm/issues/6865)) ([0a2c6d3](https://github.com/camunda/camunda-platform-helm/commit/0a2c6d3d3538c3008d3c57925e1b2f1100373adc))
* update camunda/console docker tag to v8.9.83 ([#6857](https://github.com/camunda/camunda-platform-helm/issues/6857)) ([da16707](https://github.com/camunda/camunda-platform-helm/commit/da167074bb9ec911cda0cef980ef989207891c01))
* update patch-updates (patch) ([#6858](https://github.com/camunda/camunda-platform-helm/issues/6858)) ([de50850](https://github.com/camunda/camunda-platform-helm/commit/de508506f18d9b51e71326957e82209c879d2031))

## [14.8.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.1...camunda-platform-8.9-14.8.2) (2026-08-12)


### Bug Fixes

* document defaultRoles.admin.clients in orchestration values schema [ready] ([#6560](https://github.com/camunda/camunda-platform-helm/issues/6560)) ([2e51819](https://github.com/camunda/camunda-platform-helm/commit/2e51819fe3ace0f9a2ea8ae3fb6ecfaa0eb997b0))
* gate 8.9 OpenSearch password env vars on active consumers ([#6774](https://github.com/camunda/camunda-platform-helm/issues/6774)) ([2adfea7](https://github.com/camunda/camunda-platform-helm/commit/2adfea77510f5ddc1e040c6efd8f21dcec08260e))
* read external URLs from global.host when using the gateway api ([#6816](https://github.com/camunda/camunda-platform-helm/issues/6816)) ([92cb0a1](https://github.com/camunda/camunda-platform-helm/commit/92cb0a1e5f1cd151bae59a3656e41f907deb642e))


### Dependencies

* update camunda/camunda docker tag to v8.9.15 ([#6847](https://github.com/camunda/camunda-platform-helm/issues/6847)) ([40a09c5](https://github.com/camunda/camunda-platform-helm/commit/40a09c5d0b905108c398bc4211a1ed789dd34f06))
* update camunda/console docker tag to v8.9.82 ([#6842](https://github.com/camunda/camunda-platform-helm/issues/6842)) ([b366d70](https://github.com/camunda/camunda-platform-helm/commit/b366d705e2709c5bb1717c671d3e120fb260e1b8))
* update camunda/optimize docker tag to v8.9.15 ([#6846](https://github.com/camunda/camunda-platform-helm/issues/6846)) ([156f967](https://github.com/camunda/camunda-platform-helm/commit/156f9679ea8606c797dc3a63ad08f5ccefe9fea1))
* update patch-updates (patch) ([#6814](https://github.com/camunda/camunda-platform-helm/issues/6814)) ([597c3d0](https://github.com/camunda/camunda-platform-helm/commit/597c3d0c5d545c61b763ec2f73437e514b92063c))
* update patch-updates (patch) ([#6845](https://github.com/camunda/camunda-platform-helm/issues/6845)) ([88a33fc](https://github.com/camunda/camunda-platform-helm/commit/88a33fcb2f22e7dd1a9d96f9b5bfa143db4463c2))
* update patch-updates (patch) ([#6851](https://github.com/camunda/camunda-platform-helm/issues/6851)) ([2c03357](https://github.com/camunda/camunda-platform-helm/commit/2c03357c0ebb27ed474b18409e137aba31cbb75a))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.20 ([#6852](https://github.com/camunda/camunda-platform-helm/issues/6852)) ([46e0807](https://github.com/camunda/camunda-platform-helm/commit/46e080702e140cecf581113906f8e58d69b36686))

## [14.8.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.8.0...camunda-platform-8.9-14.8.1) (2026-08-05)


### Bug Fixes

* only use document store configuration where required ([#6724](https://github.com/camunda/camunda-platform-helm/issues/6724)) ([7f3bc57](https://github.com/camunda/camunda-platform-helm/commit/7f3bc5765dd4daa0329be92283075bb33ca1267f))


### Dependencies

* update camunda-platform-images (patch) ([#6744](https://github.com/camunda/camunda-platform-helm/issues/6744)) ([23a3e0a](https://github.com/camunda/camunda-platform-helm/commit/23a3e0a18db3f6a8ed22006fb260c69da5585479))
* update camunda-platform-images (patch) ([#6786](https://github.com/camunda/camunda-platform-helm/issues/6786)) ([d81c52b](https://github.com/camunda/camunda-platform-helm/commit/d81c52b2ac91f85f8d99816af220c12cff521baa))
* update camunda-platform-images (patch) ([#6799](https://github.com/camunda/camunda-platform-helm/issues/6799)) ([b0b006b](https://github.com/camunda/camunda-platform-helm/commit/b0b006be9f9eb9d6680244bee4ab8cdffed56a05))
* update camunda-platform-images to v8.9.14 ([#6763](https://github.com/camunda/camunda-platform-helm/issues/6763)) ([798faca](https://github.com/camunda/camunda-platform-helm/commit/798faca262c941ac79937afd1fbdede1d6565008))
* update camunda/console docker tag to v8.9.81 ([#6776](https://github.com/camunda/camunda-platform-helm/issues/6776)) ([feca00d](https://github.com/camunda/camunda-platform-helm/commit/feca00dbfa5a5dc0df463ee6c8e9d685db588543))
* update patch-updates (patch) ([#6753](https://github.com/camunda/camunda-platform-helm/issues/6753)) ([077511c](https://github.com/camunda/camunda-platform-helm/commit/077511c5ab6d3c1b5ec34266cafbfca604332d94))

## [14.8.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.7.0...camunda-platform-8.9-14.8.0) (2026-07-31)


### Features

* **8.9:** support shared and cross-namespace Gateway via global.gateway.name and namespace ([#6618](https://github.com/camunda/camunda-platform-helm/issues/6618)) ([180f4f0](https://github.com/camunda/camunda-platform-helm/commit/180f4f0de78848076242fa22c51857725587425f))
* support topologySpreadConstraints for zeebe brokers and gateway ([#6690](https://github.com/camunda/camunda-platform-helm/issues/6690)) ([b3a0e93](https://github.com/camunda/camunda-platform-helm/commit/b3a0e93632eb69d974499a5b1fe564f3fb91397e))


### Bug Fixes

* allow Web Modeler and Console with external management Identity ([#6583](https://github.com/camunda/camunda-platform-helm/issues/6583)) ([0054251](https://github.com/camunda/camunda-platform-helm/commit/00542517d2af39af66997eae9836a3f00887e2f4))
* decouple requestBodySize from Zeebe maxMessageSize ([#6628](https://github.com/camunda/camunda-platform-helm/issues/6628)) ([7193ef6](https://github.com/camunda/camunda-platform-helm/commit/7193ef6c415587f1c97586d2274db385d042be31))
* normalize orchestration internal REST URL when contextPath is root ([#6679](https://github.com/camunda/camunda-platform-helm/issues/6679)) ([a462489](https://github.com/camunda/camunda-platform-helm/commit/a462489877aedf4636c74c2a547f179aba560ff7))
* remove publishNotReadyAddresses from orchestration client-facing service ([#6731](https://github.com/camunda/camunda-platform-helm/issues/6731)) ([d3cf11d](https://github.com/camunda/camunda-platform-helm/commit/d3cf11d114f897ed471903f4191d0851237d070f))
* respect explicit empty global.identity.keycloak.contextPath ([#6577](https://github.com/camunda/camunda-platform-helm/issues/6577)) ([d75be11](https://github.com/camunda/camunda-platform-helm/commit/d75be1136c945b0598abfe8d588242e1fb8b5238))


### Dependencies

* update camunda-platform-images (patch) ([#6613](https://github.com/camunda/camunda-platform-helm/issues/6613)) ([96ae143](https://github.com/camunda/camunda-platform-helm/commit/96ae14323384bd7bceeb89e48dff5a89962d0f65))
* update camunda-platform-images (patch) ([#6666](https://github.com/camunda/camunda-platform-helm/issues/6666)) ([aa1ea36](https://github.com/camunda/camunda-platform-helm/commit/aa1ea36df957686ecb2b9cfffa5a85b93fbe1325))
* update camunda/console docker tag to v8.9.71 ([#6652](https://github.com/camunda/camunda-platform-helm/issues/6652)) ([9a78300](https://github.com/camunda/camunda-platform-helm/commit/9a783004bf36275d30caa6a01331d22878894af4))
* update camunda/console docker tag to v8.9.72 ([#6654](https://github.com/camunda/camunda-platform-helm/issues/6654)) ([08ce6f4](https://github.com/camunda/camunda-platform-helm/commit/08ce6f4437d023a5a3d8da18faf24b29f7e9f957))
* update camunda/console docker tag to v8.9.74 ([#6662](https://github.com/camunda/camunda-platform-helm/issues/6662)) ([f538237](https://github.com/camunda/camunda-platform-helm/commit/f538237368bfdc7083c2adc4ad8a91599ec3d64f))
* update camunda/console docker tag to v8.9.75 ([#6674](https://github.com/camunda/camunda-platform-helm/issues/6674)) ([30731dc](https://github.com/camunda/camunda-platform-helm/commit/30731dc9b9b560268518b1cd4aa167b5be7af27c))
* update camunda/console docker tag to v8.9.76 ([#6676](https://github.com/camunda/camunda-platform-helm/issues/6676)) ([40d355d](https://github.com/camunda/camunda-platform-helm/commit/40d355d4723e07d4ec6cc1b112850f6db749e6d6))
* update camunda/console docker tag to v8.9.77 ([#6678](https://github.com/camunda/camunda-platform-helm/issues/6678)) ([bbf60a6](https://github.com/camunda/camunda-platform-helm/commit/bbf60a6518c6a5e9c25402d24d45458baa7246e3))
* update camunda/console docker tag to v8.9.80 ([#6692](https://github.com/camunda/camunda-platform-helm/issues/6692)) ([b12c9ca](https://github.com/camunda/camunda-platform-helm/commit/b12c9ca026011b3f961d544c276e8d0ae6021964))
* update camunda/identity docker tag to v8.9.7 ([#6693](https://github.com/camunda/camunda-platform-helm/issues/6693)) ([de89f72](https://github.com/camunda/camunda-platform-helm/commit/de89f72d7d388f43204da7577502f84bd726d52c))
* update patch-updates (patch) ([#6625](https://github.com/camunda/camunda-platform-helm/issues/6625)) ([e673379](https://github.com/camunda/camunda-platform-helm/commit/e673379119693e926e0f8e35ec9816690f5a2c40))
* update patch-updates (patch) ([#6682](https://github.com/camunda/camunda-platform-helm/issues/6682)) ([759f232](https://github.com/camunda/camunda-platform-helm/commit/759f23228c3547d221c70d3da8981660165e7041))
* update patch-updates (patch) ([#6694](https://github.com/camunda/camunda-platform-helm/issues/6694)) ([5edd3c2](https://github.com/camunda/camunda-platform-helm/commit/5edd3c2c156189e2fca32f969ba226a1c4b31409))

## [14.7.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.6.1...camunda-platform-8.9-14.7.0) (2026-07-16)


### Features

* make Gateway API listener port and route sectionName configurable ([#6535](https://github.com/camunda/camunda-platform-helm/issues/6535)) ([c3b1a7c](https://github.com/camunda/camunda-platform-helm/commit/c3b1a7c9ab1d157857ae3f35ceb0e42444f35b8c))


### Bug Fixes

* omit empty zeebe.broker.exporters map for no-exporter scenarios ([#6582](https://github.com/camunda/camunda-platform-helm/issues/6582)) ([1ce1363](https://github.com/camunda/camunda-platform-helm/commit/1ce13630306d9cfe3d76aea5720818117d070056))


### Documentation

* clarify configMap describes the mounted ConfigMap volume settings, not config content ([#6604](https://github.com/camunda/camunda-platform-helm/issues/6604)) ([5713ac4](https://github.com/camunda/camunda-platform-helm/commit/5713ac44724416a3703d3114e728b871c5ce6bf9))
* clarify irsa.enabled disables static credential injection for IRSA and Pod Identity [ready] ([#6519](https://github.com/camunda/camunda-platform-helm/issues/6519)) ([5dc663a](https://github.com/camunda/camunda-platform-helm/commit/5dc663abda080863fd743e290e14f7619acccca0))
* signpost deploy-camunda config surface for external users ([#6564](https://github.com/camunda/camunda-platform-helm/issues/6564)) ([9d850bc](https://github.com/camunda/camunda-platform-helm/commit/9d850bc0ee25d5aebfcebf4685f5ec190a0e50f8))


### Dependencies

* update camunda-platform-images (patch) ([#6547](https://github.com/camunda/camunda-platform-helm/issues/6547)) ([ff84e7c](https://github.com/camunda/camunda-platform-helm/commit/ff84e7c5c8f09cf7df9c07e970f4642805eaeb75))
* update camunda/console docker tag to v8.9.64 ([#6556](https://github.com/camunda/camunda-platform-helm/issues/6556)) ([a9904ab](https://github.com/camunda/camunda-platform-helm/commit/a9904abe1b2e719e98c2fddd559b2a3e4769512a))
* update camunda/console docker tag to v8.9.65 ([#6580](https://github.com/camunda/camunda-platform-helm/issues/6580)) ([7cd32a2](https://github.com/camunda/camunda-platform-helm/commit/7cd32a20637ff8e5eea675b1fbd5086aaf76e416))
* update minor-updates (minor) ([#6574](https://github.com/camunda/camunda-platform-helm/issues/6574)) ([3c346fd](https://github.com/camunda/camunda-platform-helm/commit/3c346fd1e6ffa130edae21b3e814c4202beed63d))
* update module golang.org/x/crypto to v0.52.0 [security] ([#6538](https://github.com/camunda/camunda-platform-helm/issues/6538)) ([619ea17](https://github.com/camunda/camunda-platform-helm/commit/619ea17cf0b69ba9bc5eedcf15d9cc9c7b771266))
* update patch-updates (patch) ([#6575](https://github.com/camunda/camunda-platform-helm/issues/6575)) ([ba9b3e6](https://github.com/camunda/camunda-platform-helm/commit/ba9b3e6b07eb7a754bc47636d8033cbcfb8b0ab0))

## [14.6.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.6.0...camunda-platform-8.9-14.6.1) (2026-07-08)


### Bug Fixes

* fail clearly when an image override has an empty tag and no digest ([#6462](https://github.com/camunda/camunda-platform-helm/issues/6462)) ([3fdbe6e](https://github.com/camunda/camunda-platform-helm/commit/3fdbe6eee6541121329b2cb03d848963ffeaa143))
* repair failing scheduled workflows for docs links, lychee, and values-latest ([#6492](https://github.com/camunda/camunda-platform-helm/issues/6492)) ([721fbc8](https://github.com/camunda/camunda-platform-helm/commit/721fbc88a0e792d511a29f0fe0ee16b885cce0a7))
* surface deprecation warnings on the gitops render path ([#6530](https://github.com/camunda/camunda-platform-helm/issues/6530)) ([7dd8905](https://github.com/camunda/camunda-platform-helm/commit/7dd89052c300a0c5146f0cc6f49b69a8be810271))


### Dependencies

* update camunda-platform-images (patch) ([#6481](https://github.com/camunda/camunda-platform-helm/issues/6481)) ([cd112dc](https://github.com/camunda/camunda-platform-helm/commit/cd112dca1a8ac03beff048b1d6af12e7311f3458))
* update camunda-platform-images (patch) ([#6515](https://github.com/camunda/camunda-platform-helm/issues/6515)) ([6de8336](https://github.com/camunda/camunda-platform-helm/commit/6de8336137e7098e7e0c82d7ee3d70f757691785))
* update camunda-platform-images (patch) ([#6527](https://github.com/camunda/camunda-platform-helm/issues/6527)) ([8eaa968](https://github.com/camunda/camunda-platform-helm/commit/8eaa968cb3a587644edaf9e600915a71d147f9c4))
* update camunda/console docker tag to v8.9.60 ([#6513](https://github.com/camunda/camunda-platform-helm/issues/6513)) ([c992fe9](https://github.com/camunda/camunda-platform-helm/commit/c992fe9668b0d7346bba8d6a2616931eeeb22f9a))
* update camunda/console docker tag to v8.9.61 ([#6523](https://github.com/camunda/camunda-platform-helm/issues/6523)) ([abe8893](https://github.com/camunda/camunda-platform-helm/commit/abe8893177fde4208c719a893d7ccffe1bf39f0b))
* update module golang.org/x/net to v0.55.0 [security] ([#6504](https://github.com/camunda/camunda-platform-helm/issues/6504)) ([0014dfb](https://github.com/camunda/camunda-platform-helm/commit/0014dfbf7757e665ccaaf6049d8811e94a8b75be))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.6.4 ([#6502](https://github.com/camunda/camunda-platform-helm/issues/6502)) ([a58c147](https://github.com/camunda/camunda-platform-helm/commit/a58c147cc7caffea0c4237f0ce30b5489fcdbab6))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.18 ([#6491](https://github.com/camunda/camunda-platform-helm/issues/6491)) ([9f68888](https://github.com/camunda/camunda-platform-helm/commit/9f6888876b8203cf9eb4bc553055116874f4af22))

## [14.6.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.5.0...camunda-platform-8.9-14.6.0) (2026-06-26)


### Features

* **renovate:** source vendor-ee Bitnami images from the published datasource ([#6435](https://github.com/camunda/camunda-platform-helm/issues/6435)) ([9c57a9d](https://github.com/camunda/camunda-platform-helm/commit/9c57a9d6ccd87efd4b59faf3a5970c29b9ad6531))


### Bug Fixes

* align deployment PVC claimName casing to webmodeler-data in 8.9 and 8.10 ([#5887](https://github.com/camunda/camunda-platform-helm/issues/5887)) ([13e5438](https://github.com/camunda/camunda-platform-helm/commit/13e54382292c63dfbf366141843eb040a4d2d91a))
* configure index replicas for the legacy Zeebe ES/OS exporter ([#6431](https://github.com/camunda/camunda-platform-helm/issues/6431)) ([367cb08](https://github.com/camunda/camunda-platform-helm/commit/367cb08b9574b5c719e065a3c4ec6df115d04abf))
* remove obsolete backup.webapps workaround when RDBMS is enabled ([#6396](https://github.com/camunda/camunda-platform-helm/issues/6396)) ([0806cad](https://github.com/camunda/camunda-platform-helm/commit/0806cad46af841f9c4332e44eaeef50e425af15d))
* **schema:** cover keys shipped by default values.yaml across 8.8/8.9/8.10 ([#6402](https://github.com/camunda/camunda-platform-helm/issues/6402)) ([e7091f2](https://github.com/camunda/camunda-platform-helm/commit/e7091f272484711d426d0d1bb86713fe833dfc0a))


### Dependencies

* update camunda-platform-images (patch) ([#6414](https://github.com/camunda/camunda-platform-helm/issues/6414)) ([0904df8](https://github.com/camunda/camunda-platform-helm/commit/0904df8a1869202f86b1f11c21bc2ff6ef92a8a2))
* update camunda-platform-images (patch) ([#6432](https://github.com/camunda/camunda-platform-helm/issues/6432)) ([1e59454](https://github.com/camunda/camunda-platform-helm/commit/1e59454020e943bfea80e1b7fad00c49fa2f593c))
* update camunda-platform-images (patch) ([#6437](https://github.com/camunda/camunda-platform-helm/issues/6437)) ([49c6fa5](https://github.com/camunda/camunda-platform-helm/commit/49c6fa53a8d7bc57e951a01f0489f876a2c06dda))
* update camunda-platform-images (patch) ([#6440](https://github.com/camunda/camunda-platform-helm/issues/6440)) ([b359323](https://github.com/camunda/camunda-platform-helm/commit/b359323686b6b631336d2002f1a740e230e3e4ea))
* update camunda-platform-images (patch) ([#6452](https://github.com/camunda/camunda-platform-helm/issues/6452)) ([13e1e50](https://github.com/camunda/camunda-platform-helm/commit/13e1e502a3e3bf161746742aa1e2cde9971d52f9))
* update camunda-platform-images (patch) ([#6456](https://github.com/camunda/camunda-platform-helm/issues/6456)) ([82415fc](https://github.com/camunda/camunda-platform-helm/commit/82415fc4adbc993f013982a31cc58de623fc00af))
* update camunda-platform-images to v8.9.52 ([#6422](https://github.com/camunda/camunda-platform-helm/issues/6422)) ([edb7ec3](https://github.com/camunda/camunda-platform-helm/commit/edb7ec3eae419b04fe79e0183cd7d76866304a7a))
* update patch-updates (patch) ([#6404](https://github.com/camunda/camunda-platform-helm/issues/6404)) ([fc3b54b](https://github.com/camunda/camunda-platform-helm/commit/fc3b54bfcac9c3ce2fc935dccbb4454f571149cc))

## [14.5.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.4.1...camunda-platform-8.9-14.5.0) (2026-06-17)


### Features

* **8.9:** backport global.tls.caBundle CA-trust support ([#6365](https://github.com/camunda/camunda-platform-helm/issues/6365)) ([a6f38df](https://github.com/camunda/camunda-platform-helm/commit/a6f38dffb12476369236cc364c45642b77524e33))


### Documentation

* **version-matrix:** fix and version Bitnami Enterprise guide URL ([#6216](https://github.com/camunda/camunda-platform-helm/issues/6216)) ([c7b738f](https://github.com/camunda/camunda-platform-helm/commit/c7b738fcd3b91d875a2907970d5a382e489a2806))


### Dependencies

* update camunda-platform-images (minor) ([#6256](https://github.com/camunda/camunda-platform-helm/issues/6256)) ([f24e25a](https://github.com/camunda/camunda-platform-helm/commit/f24e25a2b368e2631771016434822d541b4c8f77))
* update camunda-platform-images (patch) ([#6367](https://github.com/camunda/camunda-platform-helm/issues/6367)) ([0973851](https://github.com/camunda/camunda-platform-helm/commit/0973851ba691c0d87f2fc0c0d49caac47dacf667))
* update patch-updates (patch) ([#6369](https://github.com/camunda/camunda-platform-helm/issues/6369)) ([d174237](https://github.com/camunda/camunda-platform-helm/commit/d174237c317a8c9ebf2cd8f79e39ece8c8f1536d))
* update patch-updates (patch) ([#6381](https://github.com/camunda/camunda-platform-helm/issues/6381)) ([aeb9da1](https://github.com/camunda/camunda-platform-helm/commit/aeb9da1bdc96923a0bdd1bffc33538c243b97d46))

## [14.4.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.4.0...camunda-platform-8.9-14.4.1) (2026-06-11)


### Bug Fixes

* support Orchestration gRPC TLS endpoints ([#6280](https://github.com/camunda/camunda-platform-helm/issues/6280)) ([faa57dd](https://github.com/camunda/camunda-platform-helm/commit/faa57dd935ddc382655a52f52a4fba790db1dcc0))


### Dependencies

* update camunda-platform-images (patch) ([#6154](https://github.com/camunda/camunda-platform-helm/issues/6154)) ([2598594](https://github.com/camunda/camunda-platform-helm/commit/2598594cff5b3936e3f4478c679d4f8b4087235a))
* update patch-updates (patch) ([#6289](https://github.com/camunda/camunda-platform-helm/issues/6289)) ([2164f17](https://github.com/camunda/camunda-platform-helm/commit/2164f176bc967536bb9c9b1f279d9201f0711f50))

## [14.4.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.3.0...camunda-platform-8.9-14.4.0) (2026-06-04)


### Features

* **8.9:** add orchestration.hostNetwork value ([#6248](https://github.com/camunda/camunda-platform-helm/issues/6248)) ([d9a2e41](https://github.com/camunda/camunda-platform-helm/commit/d9a2e416d58b9c04770b3ead3fed2ceee7b0aec5))
* added service account labels ([#5877](https://github.com/camunda/camunda-platform-helm/issues/5877)) ([a616db5](https://github.com/camunda/camunda-platform-helm/commit/a616db54ef09b5f45ca1db868bc7918b05b18c7c))


### Bug Fixes

* **8.8,8.9,8.10:** allow Recreate strategy for Web Modeler persistence ([#6014](https://github.com/camunda/camunda-platform-helm/issues/6014)) ([2ef2760](https://github.com/camunda/camunda-platform-helm/commit/2ef27600438e33e23552be8152399d3a7bd53307))
* **8.9,8.10:** expose cpu keys in connectors/console resources schema ([#6229](https://github.com/camunda/camunda-platform-helm/issues/6229)) ([2d67c82](https://github.com/camunda/camunda-platform-helm/commit/2d67c82d4d50487c70ba477cb800f9f51fd2ac7a))
* align upload size with Zeebe message limits ([#6279](https://github.com/camunda/camunda-platform-helm/issues/6279)) ([f61f37c](https://github.com/camunda/camunda-platform-helm/commit/f61f37c7cecdb073d4330a6a15f0c57fec0f1f78))
* **ci:** remove $FLOW suffix from opensearch-embedded index prefixes in 8.8/8.9/8.10 ([#6179](https://github.com/camunda/camunda-platform-helm/issues/6179)) ([ef9c97c](https://github.com/camunda/camunda-platform-helm/commit/ef9c97c05d51a458f24d00eccd402b8c2adfba7a))
* guard legacy ES exporter on global.elasticsearch.enabled ([#6244](https://github.com/camunda/camunda-platform-helm/issues/6244)) ([8a96247](https://github.com/camunda/camunda-platform-helm/commit/8a96247db85844273b2509e7cd7d85629b1dffe8))
* **schema:** allow multiregion, env valueFrom subkeys, and sub-chart imagePullSecrets ([#6234](https://github.com/camunda/camunda-platform-helm/issues/6234)) ([368b4ac](https://github.com/camunda/camunda-platform-helm/commit/368b4ac9c6b3031b21d1674df14c32c030308c7f))


### Documentation

* **version-matrix:** add helm CLI versions per chart minor ([#6155](https://github.com/camunda/camunda-platform-helm/issues/6155)) ([20faed1](https://github.com/camunda/camunda-platform-helm/commit/20faed1e517e7581a903057c51fa131c790b44db))


### Dependencies

* update hashicorp/vault-action action to v4 ([#6176](https://github.com/camunda/camunda-platform-helm/issues/6176)) ([5c4f611](https://github.com/camunda/camunda-platform-helm/commit/5c4f611acff4d3bcdea89ae8e6e5706078fb06fb))
* update module github.com/jackc/pgx/v5 to v5.9.2 [security] ([#5843](https://github.com/camunda/camunda-platform-helm/issues/5843)) ([b37bb34](https://github.com/camunda/camunda-platform-helm/commit/b37bb34c7b90ed6187598c92f6a0069801a810dc))
* update patch-updates (patch) ([#5837](https://github.com/camunda/camunda-platform-helm/issues/5837)) ([baee40a](https://github.com/camunda/camunda-platform-helm/commit/baee40afccd73d91a8943f2723017ee80116bc41))
* update patch-updates (patch) ([#6274](https://github.com/camunda/camunda-platform-helm/issues/6274)) ([2aeb314](https://github.com/camunda/camunda-platform-helm/commit/2aeb314a1e12828c25f47cf23141d1272b96852a))


### Refactors

* **8.10:** drop bundled Bitnami subcharts ([#6146](https://github.com/camunda/camunda-platform-helm/issues/6146)) ([4374cff](https://github.com/camunda/camunda-platform-helm/commit/4374cff37d2e3b7cfaa2e661b0893705e5fbc14e))

## [14.3.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.2.0...camunda-platform-8.9-14.3.0) (2026-05-20)


### Features

* explicit lifecycle fixtures in ci-test-config.yaml ([#6103](https://github.com/camunda/camunda-platform-helm/issues/6103)) ([027f327](https://github.com/camunda/camunda-platform-helm/commit/027f327aae50a2e968912efe939153f59fab6991))


### Bug Fixes

* normalize trailing whitespace in golden file writer ([#6159](https://github.com/camunda/camunda-platform-helm/issues/6159)) ([e3ab8f5](https://github.com/camunda/camunda-platform-helm/commit/e3ab8f555626bfc00b1f9ff6f98999148ffc2b3e))
* test Helm 3 or 4 and use helm v4 for dev ([#5918](https://github.com/camunda/camunda-platform-helm/issues/5918)) ([8ddffec](https://github.com/camunda/camunda-platform-helm/commit/8ddffec8afa14e000b63f7d4033d3fc72e095d6c))


### Dependencies

* update camunda-platform-images (patch) ([#6102](https://github.com/camunda/camunda-platform-helm/issues/6102)) ([75a61d9](https://github.com/camunda/camunda-platform-helm/commit/75a61d9f863aff8ac4ddb27189681aa6e13f1dc6))
* update module github.com/gruntwork-io/terratest to v1 ([#6157](https://github.com/camunda/camunda-platform-helm/issues/6157)) ([eaf63e7](https://github.com/camunda/camunda-platform-helm/commit/eaf63e750cd23490b8b0cc1dc01b4ffcf41d2be5))

## [14.2.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.1.0...camunda-platform-8.9-14.2.0) (2026-05-11)


### Features

* **8.9:** support password field for jks ([#5993](https://github.com/camunda/camunda-platform-helm/issues/5993)) ([cb29bcf](https://github.com/camunda/camunda-platform-helm/commit/cb29bcfd2750fa8659519c693a1e49d33a415060))


### Bug Fixes

* **ci:** add modular-upgrade-minor entries for MT and DocumentStore upgrades ([#6069](https://github.com/camunda/camunda-platform-helm/issues/6069)) ([e32f205](https://github.com/camunda/camunda-platform-helm/commit/e32f205c1f349916ff38420e1f18bdbf07aae2af))
* **ci:** add qaosupg modular-upgrade-minor entries for 8.9 and 8.10 ([#6066](https://github.com/camunda/camunda-platform-helm/issues/6066)) ([55407b1](https://github.com/camunda/camunda-platform-helm/commit/55407b11f37e9f1f0b55154a6ffa849da1e50108))
* **ci:** apply SNAPSHOT image tags to 8.8 OpenSearch QA scenarios ([#6097](https://github.com/camunda/camunda-platform-helm/issues/6097)) ([65ad7a4](https://github.com/camunda/camunda-platform-helm/commit/65ad7a4dc14d65b1be6d54ee0250c2967a78bc5b))
* **ci:** bump Keycloak PostgreSQL CPU for reliable startup on EKS ([#6070](https://github.com/camunda/camunda-platform-helm/issues/6070)) ([58d71d6](https://github.com/camunda/camunda-platform-helm/commit/58d71d63deaa33cb6c10894d76aacfa91bde6d2b))
* **ci:** extend nightly matrix coverage for missing platform/flow combinations ([#6064](https://github.com/camunda/camunda-platform-helm/issues/6064)) ([05e1f6d](https://github.com/camunda/camunda-platform-helm/commit/05e1f6d2fe50c9409970cfbcb35faaefe83c7656))

## [14.1.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.1...camunda-platform-8.9-14.1.0) (2026-05-04)


### Features

* add companion chart deployment support to deploy-camunda ([#5979](https://github.com/camunda/camunda-platform-helm/issues/5979)) ([b52f467](https://github.com/camunda/camunda-platform-helm/commit/b52f467af948aa1ed685646a8b91d6d2f9349110))


### Bug Fixes

* add missing properties and annotations to values.schema.json ([#5938](https://github.com/camunda/camunda-platform-helm/issues/5938)) ([6c39f8a](https://github.com/camunda/camunda-platform-helm/commit/6c39f8a12b3ea3ead768674b4d09bdbff388d411))
* resolve SM nightly upgrade scenario failures for groups 2-4 ([#5984](https://github.com/camunda/camunda-platform-helm/issues/5984)) ([1b1e8e4](https://github.com/camunda/camunda-platform-helm/commit/1b1e8e44f49c5c247239c5a3e2d2bbf98c2273e3))


### Dependencies

* update camunda-platform-digests ([#5947](https://github.com/camunda/camunda-platform-helm/issues/5947)) ([2560847](https://github.com/camunda/camunda-platform-helm/commit/2560847a8d161ac9209705912f0b5c5fe549e4f6))
* update camunda-platform-digests ([#5950](https://github.com/camunda/camunda-platform-helm/issues/5950)) ([9c9af77](https://github.com/camunda/camunda-platform-helm/commit/9c9af778f14476cf420ec9d984b883ec33c1c8c1))
* update camunda-platform-digests ([#5951](https://github.com/camunda/camunda-platform-helm/issues/5951)) ([44ac858](https://github.com/camunda/camunda-platform-helm/commit/44ac858353bdad6fb214dc2b04f48f89c8998e04))
* update camunda-platform-digests ([#5952](https://github.com/camunda/camunda-platform-helm/issues/5952)) ([3eb893a](https://github.com/camunda/camunda-platform-helm/commit/3eb893ab9712781407c9ab191545f68626e22b15))
* update camunda-platform-digests ([#5953](https://github.com/camunda/camunda-platform-helm/issues/5953)) ([18eed02](https://github.com/camunda/camunda-platform-helm/commit/18eed025d3170aa1d3f224555fa1837503170361))
* update camunda/web-modeler-restapi:snapshot docker digest to fe94a61 ([#5946](https://github.com/camunda/camunda-platform-helm/issues/5946)) ([1906b47](https://github.com/camunda/camunda-platform-helm/commit/1906b47f9f955f58d0f0efb208584f8d555d2609))

## [14.0.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0...camunda-platform-8.9-14.0.1) (2026-04-22)


### Bug Fixes

* [#5874](https://github.com/camunda/camunda-platform-helm/issues/5874) remove prerelease annotation ([#5875](https://github.com/camunda/camunda-platform-helm/issues/5875)) ([e3f80d0](https://github.com/camunda/camunda-platform-helm/commit/e3f80d059069511953cbae1455e34c777aa604b5))
* add aws-enabled property to secondary-storage config ([#5498](https://github.com/camunda/camunda-platform-helm/issues/5498)) ([daafbf4](https://github.com/camunda/camunda-platform-helm/commit/daafbf4e390d79edb81ef672921191cb210969b9))
* use internal cluster url for connectors in console release info ([#5767](https://github.com/camunda/camunda-platform-helm/issues/5767)) ([aaf5ba9](https://github.com/camunda/camunda-platform-helm/commit/aaf5ba9443fbf738a0ac254f2cab1ffa6a35a2ca))


### Documentation

* add commented example for orchestration.security.initialization.authorizations ([#5840](https://github.com/camunda/camunda-platform-helm/issues/5840)) ([56633ff](https://github.com/camunda/camunda-platform-helm/commit/56633ff6aa8c6896d780292701dde07391d99f84))


### Dependencies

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
* update camunda-platform-digests ([#5917](https://github.com/camunda/camunda-platform-helm/issues/5917)) ([3aee967](https://github.com/camunda/camunda-platform-helm/commit/3aee9670c6ab01726ddfc1e23e5eca85b19fb72b))
* update camunda-platform-digests ([#5919](https://github.com/camunda/camunda-platform-helm/issues/5919)) ([1a8972f](https://github.com/camunda/camunda-platform-helm/commit/1a8972f664ce9a15f38607ee25fdfafd92a49ccb))
* update camunda-platform-digests ([#5920](https://github.com/camunda/camunda-platform-helm/issues/5920)) ([88e6e24](https://github.com/camunda/camunda-platform-helm/commit/88e6e24fba28de44eede53646e7ffdd803f013e8))
* update camunda/camunda:8.9-snapshot docker digest to 065dd00 ([#5858](https://github.com/camunda/camunda-platform-helm/issues/5858)) ([086008a](https://github.com/camunda/camunda-platform-helm/commit/086008a182de9225e3392a02e1175eef6e9dda72))
* update camunda/camunda:8.9-snapshot docker digest to 106788d ([#5794](https://github.com/camunda/camunda-platform-helm/issues/5794)) ([b59f1f0](https://github.com/camunda/camunda-platform-helm/commit/b59f1f0769ec73c2db3ed33898ed5cc9c7a78972))
* update camunda/camunda:8.9-snapshot docker digest to 3e63c1c ([#5885](https://github.com/camunda/camunda-platform-helm/issues/5885)) ([0ed0179](https://github.com/camunda/camunda-platform-helm/commit/0ed0179967b3d8812c8e3685fb27d6bb1acd651e))
* update camunda/camunda:8.9-snapshot docker digest to 60287c3 ([#5854](https://github.com/camunda/camunda-platform-helm/issues/5854)) ([51ed42a](https://github.com/camunda/camunda-platform-helm/commit/51ed42ac04a9d81d58f4f01903278363e8507467))
* update camunda/camunda:8.9-snapshot docker digest to 96765a8 ([#5774](https://github.com/camunda/camunda-platform-helm/issues/5774)) ([032098d](https://github.com/camunda/camunda-platform-helm/commit/032098db23a2887363142c341c711e3a470e3ea5))
* update camunda/camunda:8.9-snapshot docker digest to 9be43c8 ([#5897](https://github.com/camunda/camunda-platform-helm/issues/5897)) ([d10037d](https://github.com/camunda/camunda-platform-helm/commit/d10037d73a7b54073afeaf815ee6202337790c48))
* update camunda/camunda:8.9-snapshot docker digest to d2e4ea4 ([#5913](https://github.com/camunda/camunda-platform-helm/issues/5913)) ([7e41f2f](https://github.com/camunda/camunda-platform-helm/commit/7e41f2fbb5022fefbe4965bac32769a02872854a))
* update camunda/camunda:8.9-snapshot docker digest to dc75e70 ([#5893](https://github.com/camunda/camunda-platform-helm/issues/5893)) ([c4d3117](https://github.com/camunda/camunda-platform-helm/commit/c4d31170724bf53f1783c28938cc8c86d86e7277))
* update camunda/camunda:8.9-snapshot docker digest to defd5ad ([#5829](https://github.com/camunda/camunda-platform-helm/issues/5829)) ([2b7e567](https://github.com/camunda/camunda-platform-helm/commit/2b7e56798aacfd223ed8c092bca39008fd0d3dec))
* update camunda/connectors-bundle:8.9-snapshot docker digest to 921a3c7 ([#5910](https://github.com/camunda/camunda-platform-helm/issues/5910)) ([d6c9540](https://github.com/camunda/camunda-platform-helm/commit/d6c95400a2d7fc17eee3e296c89099c2bb2077c9))
* update camunda/web-modeler-restapi:snapshot docker digest to 17d13f0 ([#5882](https://github.com/camunda/camunda-platform-helm/issues/5882)) ([df0f04e](https://github.com/camunda/camunda-platform-helm/commit/df0f04ead769bfb6c5a9f5345a06e6440efd55ee))
* update camunda/web-modeler-restapi:snapshot docker digest to 3bb314f ([#5818](https://github.com/camunda/camunda-platform-helm/issues/5818)) ([224da7d](https://github.com/camunda/camunda-platform-helm/commit/224da7db25179fed5f40de7e70c3068745e56552))
* update camunda/web-modeler-restapi:snapshot docker digest to 69a1cb8 ([#5768](https://github.com/camunda/camunda-platform-helm/issues/5768)) ([79b8820](https://github.com/camunda/camunda-platform-helm/commit/79b88206e21e99fa94e023de23342aa788a48bed))
* update camunda/web-modeler-restapi:snapshot docker digest to 79e899a ([#5863](https://github.com/camunda/camunda-platform-helm/issues/5863)) ([2c5e384](https://github.com/camunda/camunda-platform-helm/commit/2c5e384565fef5a542974fea15571f498e576c00))
* update camunda/web-modeler-restapi:snapshot docker digest to 8a24c40 ([#5864](https://github.com/camunda/camunda-platform-helm/issues/5864)) ([9da687d](https://github.com/camunda/camunda-platform-helm/commit/9da687d2719030a65fbc5e6776a465b96d3537cd))
* update camunda/web-modeler-restapi:snapshot docker digest to 9e601b7 ([#5884](https://github.com/camunda/camunda-platform-helm/issues/5884)) ([c159a1f](https://github.com/camunda/camunda-platform-helm/commit/c159a1f7805f9212716f6e142d080e38fd2f8186))
* update camunda/web-modeler-restapi:snapshot docker digest to ad6e5d1 ([#5828](https://github.com/camunda/camunda-platform-helm/issues/5828)) ([2fbb612](https://github.com/camunda/camunda-platform-helm/commit/2fbb612fb7260272990e66421789c455a083df31))
* update camunda/web-modeler-restapi:snapshot docker digest to af5e54f ([#5868](https://github.com/camunda/camunda-platform-helm/issues/5868)) ([8a1e616](https://github.com/camunda/camunda-platform-helm/commit/8a1e616cb0d9cc51ec91465cbed8f72b24c88f81))
* update camunda/web-modeler-restapi:snapshot docker digest to c10563b ([#5862](https://github.com/camunda/camunda-platform-helm/issues/5862)) ([dcfc38c](https://github.com/camunda/camunda-platform-helm/commit/dcfc38c2478bed01613ca5df84a169f90cde37a0))
* update camunda/web-modeler-restapi:snapshot docker digest to d292e65 ([#5821](https://github.com/camunda/camunda-platform-helm/issues/5821)) ([fb0998c](https://github.com/camunda/camunda-platform-helm/commit/fb0998ca33a9ec74f5b2fbccf1799fba1861340b))
* update camunda/web-modeler-restapi:snapshot docker digest to d6f5aa9 ([#5866](https://github.com/camunda/camunda-platform-helm/issues/5866)) ([e9dc78e](https://github.com/camunda/camunda-platform-helm/commit/e9dc78e40c011a51e928e10b9bd9f709fd958f71))
* update camunda/web-modeler-restapi:snapshot docker digest to da6d728 ([#5795](https://github.com/camunda/camunda-platform-helm/issues/5795)) ([1257049](https://github.com/camunda/camunda-platform-helm/commit/1257049f5899165268c149c0ef469e4fc6217072))
* update camunda/web-modeler-restapi:snapshot docker digest to f29f4a4 ([#5883](https://github.com/camunda/camunda-platform-helm/issues/5883)) ([811a552](https://github.com/camunda/camunda-platform-helm/commit/811a552ec7a632ad9c8ef1a6b518545e2e75faf4))
* update camunda/web-modeler-websockets:snapshot docker digest to 250c781 ([#5869](https://github.com/camunda/camunda-platform-helm/issues/5869)) ([dc0432e](https://github.com/camunda/camunda-platform-helm/commit/dc0432e7c8822f73f435dd897cd15964e0eac331))
* update module github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs to v1.65.0 [security] ([#5720](https://github.com/camunda/camunda-platform-helm/issues/5720)) ([c53bc9b](https://github.com/camunda/camunda-platform-helm/commit/c53bc9bda53b668ae1bfaca577ec1d7914d9fa6f))
* update module github.com/aws/aws-sdk-go-v2/service/lambda to v1.88.5 [security] ([#5721](https://github.com/camunda/camunda-platform-helm/issues/5721)) ([b9dd70c](https://github.com/camunda/camunda-platform-helm/commit/b9dd70c346e78f5f23493435026757a4a6c57274))
* update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.3 [security] ([#5722](https://github.com/camunda/camunda-platform-helm/issues/5722)) ([87d69be](https://github.com/camunda/camunda-platform-helm/commit/87d69be31469874a55bf5c0b92760aa7aa167abc))
* update module github.com/moby/spdystream to v0.5.1 [security] ([#5842](https://github.com/camunda/camunda-platform-helm/issues/5842)) ([7f9533c](https://github.com/camunda/camunda-platform-helm/commit/7f9533c434223464ac1da6c34240c71fe6cea8e5))
* update patch-updates (patch) ([#5758](https://github.com/camunda/camunda-platform-helm/issues/5758)) ([64ec2a1](https://github.com/camunda/camunda-platform-helm/commit/64ec2a1f0c44c88a2f19d5432655cc30d27ff632))


### Refactors

* remove integration tests ([#5540](https://github.com/camunda/camunda-platform-helm/issues/5540)) ([8389340](https://github.com/camunda/camunda-platform-helm/commit/8389340f13038f60f80b77bc8e53b4b6a43374f2))

## [14.0.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0-alpha5...camunda-platform-8.9-14.0.0) (2026-04-09)


### Features

* add MCP feature scenario for 8.9 integration tests ([#5475](https://github.com/camunda/camunda-platform-helm/issues/5475)) ([4240e87](https://github.com/camunda/camunda-platform-helm/commit/4240e87c8db7b64324ed0c7dc337c69c2c4d6a8f))
* add springImport flag to extraConfiguration entries ([#5629](https://github.com/camunda/camunda-platform-helm/issues/5629)) ([d1c901c](https://github.com/camunda/camunda-platform-helm/commit/d1c901c00ff4388ceccadc38881cc83e9fc451f6))
* add tpl rendering for global identity auth URL values ([#5508](https://github.com/camunda/camunda-platform-helm/issues/5508)) ([4eb3b5c](https://github.com/camunda/camunda-platform-helm/commit/4eb3b5cda6914d7578ffd965772d772a6b52f51d))
* add tpl rendering for global.identity.keycloak.url.host in charts 8.8-8.10 ([#5605](https://github.com/camunda/camunda-platform-helm/issues/5605)) ([f2cb881](https://github.com/camunda/camunda-platform-helm/commit/f2cb881e40ef84333ca646794e4efce79ab67d1b))
* **doc-handling:** add azure doc handling helm chart integration ([#5370](https://github.com/camunda/camunda-platform-helm/issues/5370)) ([874895c](https://github.com/camunda/camunda-platform-helm/commit/874895c58ae0406feb644b21cdb34a5027182abf))


### Bug Fixes

* add env vars to web-modeler restapi deployment for Spring Boot 4.0.4 compatibility ([#5525](https://github.com/camunda/camunda-platform-helm/issues/5525)) ([3c94684](https://github.com/camunda/camunda-platform-helm/commit/3c94684e6b4795d41d6cec3479f2e5388550ac2c))
* **ci:** lower Optimize tenant cache minFetchIntervalSeconds in multitenancy integration tests ([#5379](https://github.com/camunda/camunda-platform-helm/issues/5379)) ([6d2d51a](https://github.com/camunda/camunda-platform-helm/commit/6d2d51ab0da82186b843c726b0d3c6410e5bf377))
* consolidated-auth should be disabled ([#5653](https://github.com/camunda/camunda-platform-helm/issues/5653)) ([3db0ea3](https://github.com/camunda/camunda-platform-helm/commit/3db0ea35726e8553ef7ddfa1881316725b7385cc))
* fix links in helpers 8.9+ to upgrade docs ([#5640](https://github.com/camunda/camunda-platform-helm/issues/5640)) ([ffee38b](https://github.com/camunda/camunda-platform-helm/commit/ffee38bc921e7ea8852288d7baf3561c8413abbc))
* optimize prefix defaults to empty so global.elasticsearch.prefix is respected ([#5530](https://github.com/camunda/camunda-platform-helm/issues/5530)) ([71ca6fc](https://github.com/camunda/camunda-platform-helm/commit/71ca6fcadcf00458c9958027dc23377eaae77b30))
* **orchestration:** restore mapping-rules rendering in 8.9 and 8.10 ([#5563](https://github.com/camunda/camunda-platform-helm/issues/5563)) ([ebd6733](https://github.com/camunda/camunda-platform-helm/commit/ebd67335ff9f2463fcbf5e22e751c3f3f7b84cc2))
* reference bitnami subcharts internally rather than relying on external repositories ([#5565](https://github.com/camunda/camunda-platform-helm/issues/5565)) ([f59f837](https://github.com/camunda/camunda-platform-helm/commit/f59f837d1b901909cde938b281873c12fe947a1c))
* Remove importer from 8.9 and 8.10 ([#5709](https://github.com/camunda/camunda-platform-helm/issues/5709)) ([e65dee1](https://github.com/camunda/camunda-platform-helm/commit/e65dee192017f7d7cd62effd96a44f6ba41a3324))
* restore backward compatibility for 3rd party e2e callers and fix 8.9 documentstore corruption ([#5448](https://github.com/camunda/camunda-platform-helm/issues/5448)) ([22d2574](https://github.com/camunda/camunda-platform-helm/commit/22d2574c03c9b89f8a3ed1ccd0102857c8598b52))
* set basic.allow-unauthenticated-api-access on unprotectedApi ([#5618](https://github.com/camunda/camunda-platform-helm/issues/5618)) ([4e6cc4e](https://github.com/camunda/camunda-platform-helm/commit/4e6cc4e29ea06673a1322a74c06b50ea604ff94c))
* skip initial-contact-points generation for multi-region deployments in 8.9 and 8.10 ([#5647](https://github.com/camunda/camunda-platform-helm/issues/5647)) ([4478b1a](https://github.com/camunda/camunda-platform-helm/commit/4478b1ad8b25a25602491e4bcaef4bbfe83bd676))
* use dedicated liveness endpoint for orchestration app ([#5458](https://github.com/camunda/camunda-platform-helm/issues/5458)) ([5d5e3d9](https://github.com/camunda/camunda-platform-helm/commit/5d5e3d949e393a3928e4905c35b3e8e1d190e379))


### Documentation

* clarify use of index settings in values.yaml ([#5416](https://github.com/camunda/camunda-platform-helm/issues/5416)) ([21c79b9](https://github.com/camunda/camunda-platform-helm/commit/21c79b9064ac1c39eaf3ec19e040c4e51e93fbe7))
* clarify when custom urls take effect ([#5559](https://github.com/camunda/camunda-platform-helm/issues/5559)) ([29d59d7](https://github.com/camunda/camunda-platform-helm/commit/29d59d7222b75d0f6a2a0830c937a60162e30e26))


### Dependencies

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
* update camunda/camunda:8.9-snapshot docker digest to 8dba094 ([#5578](https://github.com/camunda/camunda-platform-helm/issues/5578)) ([3332dd9](https://github.com/camunda/camunda-platform-helm/commit/3332dd928651d9a622a98ee85b831225e249b3c0))
* update camunda/connectors-bundle:8.9-snapshot docker digest to 1c35bd5 ([#5585](https://github.com/camunda/camunda-platform-helm/issues/5585)) ([66ff0b2](https://github.com/camunda/camunda-platform-helm/commit/66ff0b2ac21bfea227818b66c02446fac9d78532))
* update camunda/connectors-bundle:8.9-snapshot docker digest to 2ed3501 ([#5583](https://github.com/camunda/camunda-platform-helm/issues/5583)) ([8693861](https://github.com/camunda/camunda-platform-helm/commit/8693861a326af6f6b1873d1edc3aaccfa77c6b6c))
* update camunda/console:8.9-snapshot docker digest to b065d64 ([#5590](https://github.com/camunda/camunda-platform-helm/issues/5590)) ([b13e069](https://github.com/camunda/camunda-platform-helm/commit/b13e069d0c92bb421200031bb1ae8906cfe08b15))
* update camunda/web-modeler-restapi:snapshot docker digest to 0effde3 ([#5673](https://github.com/camunda/camunda-platform-helm/issues/5673)) ([3edfd06](https://github.com/camunda/camunda-platform-helm/commit/3edfd06b19d11cb704e22c9134e40cde323520c6))
* update camunda/web-modeler-restapi:snapshot docker digest to 0fb5580 ([#5700](https://github.com/camunda/camunda-platform-helm/issues/5700)) ([f1add86](https://github.com/camunda/camunda-platform-helm/commit/f1add86cebf902fcf9960d9980a7479169b504a6))
* update camunda/web-modeler-restapi:snapshot docker digest to 316a86c ([#5702](https://github.com/camunda/camunda-platform-helm/issues/5702)) ([c3a3396](https://github.com/camunda/camunda-platform-helm/commit/c3a3396215d597676a271deebea63c4e212e6e18))
* update camunda/web-modeler-restapi:snapshot docker digest to 475a5a6 ([#5515](https://github.com/camunda/camunda-platform-helm/issues/5515)) ([8b143b5](https://github.com/camunda/camunda-platform-helm/commit/8b143b58894e1e80227fc6b91ebbe202cc03799a))
* update camunda/web-modeler-restapi:snapshot docker digest to 51e2d97 ([#5433](https://github.com/camunda/camunda-platform-helm/issues/5433)) ([ea97e20](https://github.com/camunda/camunda-platform-helm/commit/ea97e20fc4a7957c1c840ee748e56817d0962cbd))
* update camunda/web-modeler-restapi:snapshot docker digest to 668198c ([#5674](https://github.com/camunda/camunda-platform-helm/issues/5674)) ([351e863](https://github.com/camunda/camunda-platform-helm/commit/351e86344eaabbc367a55fcb6614f6758e4fb45a))
* update camunda/web-modeler-restapi:snapshot docker digest to 6e2f72f ([#5679](https://github.com/camunda/camunda-platform-helm/issues/5679)) ([5ac14db](https://github.com/camunda/camunda-platform-helm/commit/5ac14db2aac0f07b235b31dbdead0118b31dd70f))
* update camunda/web-modeler-restapi:snapshot docker digest to a3b1842 ([#5697](https://github.com/camunda/camunda-platform-helm/issues/5697)) ([4b39a09](https://github.com/camunda/camunda-platform-helm/commit/4b39a09661d4305978e3510377d66713d62857bf))
* update camunda/web-modeler-restapi:snapshot docker digest to bd21576 ([#5678](https://github.com/camunda/camunda-platform-helm/issues/5678)) ([fd75d97](https://github.com/camunda/camunda-platform-helm/commit/fd75d97010e30d510dc73e48ac8c59d630c17715))
* update camunda/web-modeler-restapi:snapshot docker digest to c80fcf4 ([#5677](https://github.com/camunda/camunda-platform-helm/issues/5677)) ([52fd880](https://github.com/camunda/camunda-platform-helm/commit/52fd8809746b4b417c827b06f8138bee49471856))
* update camunda/web-modeler-restapi:snapshot docker digest to c968160 ([#5681](https://github.com/camunda/camunda-platform-helm/issues/5681)) ([3c13409](https://github.com/camunda/camunda-platform-helm/commit/3c134097051e4eb4a8665a0ba5374a95491a3c6e))
* update camunda/web-modeler-restapi:snapshot docker digest to d3ecc43 ([#5701](https://github.com/camunda/camunda-platform-helm/issues/5701)) ([83037ce](https://github.com/camunda/camunda-platform-helm/commit/83037ceca591947a485c33d8fcc7d522592f3be9))
* update camunda/web-modeler-restapi:snapshot docker digest to f3e0bc0 ([#5676](https://github.com/camunda/camunda-platform-helm/issues/5676)) ([773e312](https://github.com/camunda/camunda-platform-helm/commit/773e312b6377bb59cf58561f80026421e7032b21))
* update camunda/web-modeler-websockets:snapshot docker digest to 086f492 ([#5586](https://github.com/camunda/camunda-platform-helm/issues/5586)) ([1ecb83e](https://github.com/camunda/camunda-platform-helm/commit/1ecb83e99aca747c9ae2a36283101f62fc7a78ca))
* update module github.com/charmbracelet/lipgloss to v2 ([#5655](https://github.com/camunda/camunda-platform-helm/issues/5655)) ([ad99798](https://github.com/camunda/camunda-platform-helm/commit/ad99798e1f359bc906c38133f96ff4102821c3c4))
* update patch-updates (patch) ([#5470](https://github.com/camunda/camunda-platform-helm/issues/5470)) ([248fb2f](https://github.com/camunda/camunda-platform-helm/commit/248fb2f34fbda3768295d043fbd5c8defff618ad))
* update patch-updates (patch) ([#5518](https://github.com/camunda/camunda-platform-helm/issues/5518)) ([520fe5b](https://github.com/camunda/camunda-platform-helm/commit/520fe5b5b3d2cfc1e9ae807a989f1f4edda956aa))


### Refactors

* drop global.image.tag option ([#5351](https://github.com/camunda/camunda-platform-helm/issues/5351)) ([80830ea](https://github.com/camunda/camunda-platform-helm/commit/80830ea7f3d9558208ad9698ea3450d19879c211))

## [14.0.0-alpha5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0-alpha4...camunda-platform-8.9-14.0.0-alpha5) (2026-03-09)


### ⚠ BREAKING CHANGES

* remove deprecated secret keys and secret autogeneration for camunda 8.9 ([#5100](https://github.com/camunda/camunda-platform-helm/issues/5100))

### Features

* Add App Integrations exporter config ([#5130](https://github.com/camunda/camunda-platform-helm/issues/5130)) ([b7b02f5](https://github.com/camunda/camunda-platform-helm/commit/b7b02f54b21e2c4efa862eb097aa85062376cc53))
* add tpl support to podLabels, podAnnotations, and global.ingress.host ([#5064](https://github.com/camunda/camunda-platform-helm/issues/5064)) ([b1d64aa](https://github.com/camunda/camunda-platform-helm/commit/b1d64aaa2a9d633e2b266a2abae9b7b07b0db6b0))
* add values.yaml keys for gateway api resources ([#4841](https://github.com/camunda/camunda-platform-helm/issues/4841)) ([d5c614f](https://github.com/camunda/camunda-platform-helm/commit/d5c614fda15bbc8509c206e9bcaf942f13ea955d))
* continuous backups scheduler config ([#5093](https://github.com/camunda/camunda-platform-helm/issues/5093)) ([bb81e68](https://github.com/camunda/camunda-platform-helm/commit/bb81e68802e4bef7a2f0a46c1433beecbe167492))
* copy global.es/os options to optimize and deprecate global.es/os ([#5171](https://github.com/camunda/camunda-platform-helm/issues/5171)) ([6bc146c](https://github.com/camunda/camunda-platform-helm/commit/6bc146c4e50b409b7555184bd4ea1e56c4dcadef))
* do not disable persistent web sessions on RDBMS ([#5098](https://github.com/camunda/camunda-platform-helm/issues/5098)) ([1a239a8](https://github.com/camunda/camunda-platform-helm/commit/1a239a8b451bc927975b69a7790a7d0619c89f93))
* expose options in values.yaml for helm v4 support ([#4918](https://github.com/camunda/camunda-platform-helm/issues/4918)) ([ec0fb7f](https://github.com/camunda/camunda-platform-helm/commit/ec0fb7f62af76b07b5fb970099781ddb4901ef68))
* remove Web Modeler webapp component ([#5193](https://github.com/camunda/camunda-platform-helm/issues/5193)) ([53c6a90](https://github.com/camunda/camunda-platform-helm/commit/53c6a9071bd530701febc344234cfc93763daaa5))
* support admin profile ([#5187](https://github.com/camunda/camunda-platform-helm/issues/5187)) ([04b59be](https://github.com/camunda/camunda-platform-helm/commit/04b59be436fe4f475c8e845b3a2969bc175353e0))
* warn when web modeler pusher secret is auto-generated ([#5168](https://github.com/camunda/camunda-platform-helm/issues/5168)) ([5328915](https://github.com/camunda/camunda-platform-helm/commit/5328915d5388802e1decc006e0a20e2b30d6b40b))


### Bug Fixes

* add initContainer to connectors ([#5271](https://github.com/camunda/camunda-platform-helm/issues/5271)) ([739cb4e](https://github.com/camunda/camunda-platform-helm/commit/739cb4ebeaaf9aedc4d2d2ea5e9e4243a9577426))
* add operate setting back ([#5240](https://github.com/camunda/camunda-platform-helm/issues/5240)) ([cb18cbb](https://github.com/camunda/camunda-platform-helm/commit/cb18cbb50454c9e3476ff35d0160d5917bd991f4))
* add type to headless orchestration cluster service ([#5107](https://github.com/camunda/camunda-platform-helm/issues/5107)) ([5c57502](https://github.com/camunda/camunda-platform-helm/commit/5c5750232ccf29d39bb68b1509d9131603536429))
* application override fix for console ([#5144](https://github.com/camunda/camunda-platform-helm/issues/5144)) ([273535f](https://github.com/camunda/camunda-platform-helm/commit/273535f89c8cd301ad5ac6c709249f26597108d6))
* disable operate and taskist profiles when noSecondaryStorage is enabled ([#5234](https://github.com/camunda/camunda-platform-helm/issues/5234)) ([aa649ca](https://github.com/camunda/camunda-platform-helm/commit/aa649ca7f34aa17584934aa938361c36f7d9497a))
* **documentStore:** allow IRSA AWS usage ([#5026](https://github.com/camunda/camunda-platform-helm/issues/5026)) ([b625076](https://github.com/camunda/camunda-platform-helm/commit/b6250760e1a41f4b477bb1cca408064153482b54))
* don't hardcode binary paths for restore ([#5269](https://github.com/camunda/camunda-platform-helm/issues/5269)) ([6d1743c](https://github.com/camunda/camunda-platform-helm/commit/6d1743c29f6f4a3c043c3bbd6933468e8a0365df))
* drop secondary storage constraint if orchestration.enabled is false ([#5192](https://github.com/camunda/camunda-platform-helm/issues/5192)) ([564a7b9](https://github.com/camunda/camunda-platform-helm/commit/564a7b9ff7cc16220870fe6dc79c293d2f82e474))
* expose public API in headless service ([#5061](https://github.com/camunda/camunda-platform-helm/issues/5061)) ([6bca7e6](https://github.com/camunda/camunda-platform-helm/commit/6bca7e63d9aabd8884fcccf480fbc01d6196400b))
* gate optimize config in identity templates on optimize.enabled ([#5263](https://github.com/camunda/camunda-platform-helm/issues/5263)) ([e0ef936](https://github.com/camunda/camunda-platform-helm/commit/e0ef93612113074ada290c07324e3bd710691b95))
* make OIDC groups-claim optional in orchestration config ([#5207](https://github.com/camunda/camunda-platform-helm/issues/5207)) ([1efc487](https://github.com/camunda/camunda-platform-helm/commit/1efc487d044be9a2beed075ad7a70a21ccc7bd44))
* migrate keycloak auth configuration to standard secret pattern for 8.9 ([#5170](https://github.com/camunda/camunda-platform-helm/issues/5170)) ([e71277d](https://github.com/camunda/camunda-platform-helm/commit/e71277ded83a060253e7087550f1e9a7e556f31d))
* modify extraConfiguration property for all relevant components ([#5134](https://github.com/camunda/camunda-platform-helm/issues/5134)) ([d238ff9](https://github.com/camunda/camunda-platform-helm/commit/d238ff9c3e555a7730343ee99996baad031f1e4b))
* move pusher app key to secret and allow explicit configuration ([#5289](https://github.com/camunda/camunda-platform-helm/issues/5289)) ([64a0ed9](https://github.com/camunda/camunda-platform-helm/commit/64a0ed9c2fda2f3e71d83305b5787e138e86bc02))
* normalize authIssuerBackendUrl to prevent double-slash when contextPath is root ([#5114](https://github.com/camunda/camunda-platform-helm/issues/5114)) ([8525c94](https://github.com/camunda/camunda-platform-helm/commit/8525c942bbaf881200bb58aaca20042f305dea07))
* **openshift:** when es is disabled, fix templating error of label ([#5020](https://github.com/camunda/camunda-platform-helm/issues/5020)) ([50552d7](https://github.com/camunda/camunda-platform-helm/commit/50552d7ed4f97b9706989a9c89e2956aa5d8fac5))
* prevent invalid YAML when zeebe exporter enabled without camunda… ([#4962](https://github.com/camunda/camunda-platform-helm/issues/4962)) ([65db90a](https://github.com/camunda/camunda-platform-helm/commit/65db90a213f1534841314e9ff9a6e40fed9ee1d2))
* remove deprecated secret keys and secret autogeneration for camunda 8.9 ([#5100](https://github.com/camunda/camunda-platform-helm/issues/5100)) ([6f16b3c](https://github.com/camunda/camunda-platform-helm/commit/6f16b3c10d8405e0846a50bc9c94d856d11ac490))
* remove double braces ([#5259](https://github.com/camunda/camunda-platform-helm/issues/5259)) ([2198ce5](https://github.com/camunda/camunda-platform-helm/commit/2198ce55508d8b265e0975ab01ab21238c613742))
* remove helm workaround for optimize extraConfig ([#5245](https://github.com/camunda/camunda-platform-helm/issues/5245)) ([ba5cfbd](https://github.com/camunda/camunda-platform-helm/commit/ba5cfbd08fe3bf42fe92ae8fd9951356cb9507bf))
* support all restore modes ([#5248](https://github.com/camunda/camunda-platform-helm/issues/5248)) ([e91abf3](https://github.com/camunda/camunda-platform-helm/commit/e91abf38760470ae53440b1780e925eeca135140))
* zeebe.broker.exporters nil rendered ([#5243](https://github.com/camunda/camunda-platform-helm/issues/5243)) ([ac9e4a7](https://github.com/camunda/camunda-platform-helm/commit/ac9e4a7388664be45d4046e5b91183fc0c92ecdd))


### Documentation

* document authentication modes in values.yaml ([#5113](https://github.com/camunda/camunda-platform-helm/issues/5113)) ([096bfda](https://github.com/camunda/camunda-platform-helm/commit/096bfdab27e05aee952ac93f691e101ce7959bac))


### Dependencies

* update camunda-platform-digests ([#5094](https://github.com/camunda/camunda-platform-helm/issues/5094)) ([4f6dc63](https://github.com/camunda/camunda-platform-helm/commit/4f6dc634c9465737d6f286c9f3182174fc4868cf))
* update camunda-platform-digests ([#5106](https://github.com/camunda/camunda-platform-helm/issues/5106)) ([d1cadd3](https://github.com/camunda/camunda-platform-helm/commit/d1cadd3cbb695287c2ffec7c1f43811681cef29d))
* update camunda-platform-digests ([#5110](https://github.com/camunda/camunda-platform-helm/issues/5110)) ([edae209](https://github.com/camunda/camunda-platform-helm/commit/edae2098f5a9e4f3db231db1ca2cb3e15ee3f0e6))
* update camunda-platform-digests ([#5137](https://github.com/camunda/camunda-platform-helm/issues/5137)) ([4b4678f](https://github.com/camunda/camunda-platform-helm/commit/4b4678fc23eeeffc07f94953234da4709a3e9bd1))
* update camunda-platform-digests ([#5145](https://github.com/camunda/camunda-platform-helm/issues/5145)) ([3ea171a](https://github.com/camunda/camunda-platform-helm/commit/3ea171ac2d586a4527ce03649e70cf303172caed))
* update camunda-platform-digests ([#5151](https://github.com/camunda/camunda-platform-helm/issues/5151)) ([e7d2e7e](https://github.com/camunda/camunda-platform-helm/commit/e7d2e7e50347d26eeda69d67d288a275fbf0837f))
* update camunda-platform-digests ([#5181](https://github.com/camunda/camunda-platform-helm/issues/5181)) ([1c9625f](https://github.com/camunda/camunda-platform-helm/commit/1c9625f68e57071aa16b9c7d6beab184bb9686be))
* update camunda-platform-digests ([#5209](https://github.com/camunda/camunda-platform-helm/issues/5209)) ([8ea4102](https://github.com/camunda/camunda-platform-helm/commit/8ea4102959794dbbd8b6f369555d9908b9d3e4c9))
* update camunda-platform-digests ([#5211](https://github.com/camunda/camunda-platform-helm/issues/5211)) ([80f14eb](https://github.com/camunda/camunda-platform-helm/commit/80f14eb1c14e17303fac63d44f5b3b03380ddb60))
* update camunda-platform-digests ([#5212](https://github.com/camunda/camunda-platform-helm/issues/5212)) ([5504144](https://github.com/camunda/camunda-platform-helm/commit/5504144ca3c4904c8e9bfae47915957a8a72fae5))
* update camunda-platform-digests ([#5215](https://github.com/camunda/camunda-platform-helm/issues/5215)) ([aef1596](https://github.com/camunda/camunda-platform-helm/commit/aef1596508cdd4adc9f3ac0c294b4b34b55e28f1))
* update camunda-platform-digests ([#5216](https://github.com/camunda/camunda-platform-helm/issues/5216)) ([226200d](https://github.com/camunda/camunda-platform-helm/commit/226200d948c57018c2aaf633a1e2384bad7af3ae))
* update camunda-platform-digests ([#5218](https://github.com/camunda/camunda-platform-helm/issues/5218)) ([4909c0f](https://github.com/camunda/camunda-platform-helm/commit/4909c0f9d283a7a84635d034cfd56ca367a286e7))
* update camunda-platform-digests ([#5219](https://github.com/camunda/camunda-platform-helm/issues/5219)) ([77636e5](https://github.com/camunda/camunda-platform-helm/commit/77636e59941bf2a6912178646ec25e6769102289))
* update camunda-platform-digests ([#5220](https://github.com/camunda/camunda-platform-helm/issues/5220)) ([529823f](https://github.com/camunda/camunda-platform-helm/commit/529823f2a6bff55d4bde82effd494d5d3f5cb68d))
* update camunda-platform-digests ([#5221](https://github.com/camunda/camunda-platform-helm/issues/5221)) ([b0800db](https://github.com/camunda/camunda-platform-helm/commit/b0800dbf9038bf83a9d9ecad4f507bd878370f33))
* update camunda-platform-digests ([#5222](https://github.com/camunda/camunda-platform-helm/issues/5222)) ([c74cb20](https://github.com/camunda/camunda-platform-helm/commit/c74cb20b8966c559b288a255d19da8156e731be2))
* update camunda-platform-digests ([#5223](https://github.com/camunda/camunda-platform-helm/issues/5223)) ([51e71e8](https://github.com/camunda/camunda-platform-helm/commit/51e71e8880937ba414d0b2dac019a6ad3e377581))
* update camunda-platform-digests ([#5224](https://github.com/camunda/camunda-platform-helm/issues/5224)) ([b48ce94](https://github.com/camunda/camunda-platform-helm/commit/b48ce945aff8ec16f68b243992bb3a0e6507fc60))
* update camunda-platform-digests ([#5226](https://github.com/camunda/camunda-platform-helm/issues/5226)) ([1a788f6](https://github.com/camunda/camunda-platform-helm/commit/1a788f644ad8422c85c0637615078a19e149042d))
* update camunda-platform-digests ([#5228](https://github.com/camunda/camunda-platform-helm/issues/5228)) ([6965364](https://github.com/camunda/camunda-platform-helm/commit/6965364fc90f3433d154d2461972b025e31476da))
* update camunda-platform-digests ([#5233](https://github.com/camunda/camunda-platform-helm/issues/5233)) ([dfb1e0f](https://github.com/camunda/camunda-platform-helm/commit/dfb1e0fcd02dc5b815419ed9d4c3ceee03327cff))
* update camunda-platform-digests ([#5238](https://github.com/camunda/camunda-platform-helm/issues/5238)) ([7a345e1](https://github.com/camunda/camunda-platform-helm/commit/7a345e19355deebbad2de63885f4088a9715f76b))
* update camunda-platform-digests ([#5246](https://github.com/camunda/camunda-platform-helm/issues/5246)) ([e4ed146](https://github.com/camunda/camunda-platform-helm/commit/e4ed146f26e8bf6d6a8356e203d29af5eb70fbf2))
* update camunda-platform-digests ([#5249](https://github.com/camunda/camunda-platform-helm/issues/5249)) ([1e97ff1](https://github.com/camunda/camunda-platform-helm/commit/1e97ff1f66cc6f476860f2adf65fa6d210272f05))
* update camunda-platform-digests ([#5261](https://github.com/camunda/camunda-platform-helm/issues/5261)) ([7970d3d](https://github.com/camunda/camunda-platform-helm/commit/7970d3d847cf9703716658da692ed855358b2da4))
* update camunda-platform-digests ([#5264](https://github.com/camunda/camunda-platform-helm/issues/5264)) ([b8542e9](https://github.com/camunda/camunda-platform-helm/commit/b8542e9819712ab450e538f75bc445998c73a401))
* update camunda-platform-digests ([#5266](https://github.com/camunda/camunda-platform-helm/issues/5266)) ([8610059](https://github.com/camunda/camunda-platform-helm/commit/8610059efb50b699779f14aaf48536e2603360f1))
* update camunda-platform-digests ([#5276](https://github.com/camunda/camunda-platform-helm/issues/5276)) ([a674370](https://github.com/camunda/camunda-platform-helm/commit/a67437016939fc9d89ab26db8fe5d3a0a8300f77))
* update camunda-platform-digests ([#5282](https://github.com/camunda/camunda-platform-helm/issues/5282)) ([a4a47ae](https://github.com/camunda/camunda-platform-helm/commit/a4a47ae8123d6118bab7a2507f4998b3e0cb0e36))
* update camunda-platform-digests ([#5283](https://github.com/camunda/camunda-platform-helm/issues/5283)) ([bb289fe](https://github.com/camunda/camunda-platform-helm/commit/bb289feea80c20b15b9f3c181df3dee2d4836542))
* update camunda-platform-digests ([#5288](https://github.com/camunda/camunda-platform-helm/issues/5288)) ([2a44d52](https://github.com/camunda/camunda-platform-helm/commit/2a44d52ad165e0c023b18b518cacfe747ea570ef))
* update camunda-platform-digests ([#5296](https://github.com/camunda/camunda-platform-helm/issues/5296)) ([1299383](https://github.com/camunda/camunda-platform-helm/commit/1299383565ed9c1011ee1d53dc8ef20212a59f85))
* update camunda-platform-digests ([#5313](https://github.com/camunda/camunda-platform-helm/issues/5313)) ([febc7e4](https://github.com/camunda/camunda-platform-helm/commit/febc7e4387f12e28793524ee275004e93114dab2))
* update camunda-platform-digests ([#5318](https://github.com/camunda/camunda-platform-helm/issues/5318)) ([6ef2c5a](https://github.com/camunda/camunda-platform-helm/commit/6ef2c5a8908c197039221cf74aee4f7823b0ca5e))
* update camunda-platform-digests ([#5320](https://github.com/camunda/camunda-platform-helm/issues/5320)) ([9ae7535](https://github.com/camunda/camunda-platform-helm/commit/9ae753596fe49bd5be2fd6381d15cbe2d48d12fa))
* update camunda-platform-digests ([#5325](https://github.com/camunda/camunda-platform-helm/issues/5325)) ([89b9d73](https://github.com/camunda/camunda-platform-helm/commit/89b9d7327529dbf460dce9d60b7efb6d58a79993))
* update camunda-platform-digests ([#5326](https://github.com/camunda/camunda-platform-helm/issues/5326)) ([bb78074](https://github.com/camunda/camunda-platform-helm/commit/bb780748f93576b3a08d2ed80c1ae098ffae981e))
* update camunda-platform-digests ([#5327](https://github.com/camunda/camunda-platform-helm/issues/5327)) ([7e9cfca](https://github.com/camunda/camunda-platform-helm/commit/7e9cfca01ca41846606b5a9fe6fa00415b8301c4))
* update camunda-platform-digests ([#5329](https://github.com/camunda/camunda-platform-helm/issues/5329)) ([b3540e8](https://github.com/camunda/camunda-platform-helm/commit/b3540e8367a1c86252edf31b2fb73643a25fee95))
* update camunda-platform-digests ([#5331](https://github.com/camunda/camunda-platform-helm/issues/5331)) ([ae760dd](https://github.com/camunda/camunda-platform-helm/commit/ae760ddab4b661fe88b5f9e99bc84dd963945b65))
* update camunda-platform-digests ([#5333](https://github.com/camunda/camunda-platform-helm/issues/5333)) ([3f821e4](https://github.com/camunda/camunda-platform-helm/commit/3f821e4d7a243140abcdd736f26fb1218a4baf0d))
* update camunda-platform-images (patch) ([#5250](https://github.com/camunda/camunda-platform-helm/issues/5250)) ([d4c3c12](https://github.com/camunda/camunda-platform-helm/commit/d4c3c12a55123638377b94aa2f9b30966dfde4a5))
* update camunda-platform-images (patch) ([#5255](https://github.com/camunda/camunda-platform-helm/issues/5255)) ([4e0e5b7](https://github.com/camunda/camunda-platform-helm/commit/4e0e5b7b9ee99c2d8254693284bb6bc2475eb4dd))
* update camunda-platform-images (patch) ([#5314](https://github.com/camunda/camunda-platform-helm/issues/5314)) ([cd83a8b](https://github.com/camunda/camunda-platform-helm/commit/cd83a8b3f20af64a9dce7b58b6bc94daa5c6ae47))
* update camunda/camunda:snapshot docker digest to 1f4ee72 ([#5236](https://github.com/camunda/camunda-platform-helm/issues/5236)) ([4c0e037](https://github.com/camunda/camunda-platform-helm/commit/4c0e0374ef2674de1529ae48d284c43ec5d76bd1))
* update camunda/camunda:snapshot docker digest to 29878c3 ([#5210](https://github.com/camunda/camunda-platform-helm/issues/5210)) ([5e2ce3d](https://github.com/camunda/camunda-platform-helm/commit/5e2ce3de65076abe3b9087dbebab642604038fc9))
* update camunda/camunda:snapshot docker digest to 3038fd5 ([#5244](https://github.com/camunda/camunda-platform-helm/issues/5244)) ([301335e](https://github.com/camunda/camunda-platform-helm/commit/301335e265bd117d5e057c153f153e0e708d9471))
* update camunda/camunda:snapshot docker digest to 5af942a ([#5281](https://github.com/camunda/camunda-platform-helm/issues/5281)) ([1c7137b](https://github.com/camunda/camunda-platform-helm/commit/1c7137b2e58d1379d7b6336b0555e1ab6e8c1ec6))
* update camunda/camunda:snapshot docker digest to 69ba040 ([#5285](https://github.com/camunda/camunda-platform-helm/issues/5285)) ([b67ea8c](https://github.com/camunda/camunda-platform-helm/commit/b67ea8c609d835a37aca98f5e468177815212281))
* update camunda/camunda:snapshot docker digest to 6add826 ([#5319](https://github.com/camunda/camunda-platform-helm/issues/5319)) ([ce55ff4](https://github.com/camunda/camunda-platform-helm/commit/ce55ff4a3427c567149315574236122a8128df32))
* update camunda/camunda:snapshot docker digest to 9ab6789 ([#5206](https://github.com/camunda/camunda-platform-helm/issues/5206)) ([ebd4396](https://github.com/camunda/camunda-platform-helm/commit/ebd4396c9c43967c67f4f2408b22e8583420d47e))
* update camunda/camunda:snapshot docker digest to acdce52 ([#5262](https://github.com/camunda/camunda-platform-helm/issues/5262)) ([66a91d7](https://github.com/camunda/camunda-platform-helm/commit/66a91d7b89185bf04d82bb9925c78bd523ad91c5))
* update camunda/camunda:snapshot docker digest to c0e207b ([#5268](https://github.com/camunda/camunda-platform-helm/issues/5268)) ([e1486aa](https://github.com/camunda/camunda-platform-helm/commit/e1486aa4eb9e57c756519897332456027bfd9a59))
* update camunda/connectors-bundle:snapshot docker digest to cfbacd1 ([#5299](https://github.com/camunda/camunda-platform-helm/issues/5299)) ([4891658](https://github.com/camunda/camunda-platform-helm/commit/489165890c8387f88c9f9271b5dfed4a4b66ec42))
* update camunda/optimize:8-latest docker digest to 208f345 ([#5290](https://github.com/camunda/camunda-platform-helm/issues/5290)) ([df043d0](https://github.com/camunda/camunda-platform-helm/commit/df043d00caed87681efc7442e705a0042baccf67))
* update camunda/web-modeler-restapi:snapshot docker digest to 31a0acc ([#5332](https://github.com/camunda/camunda-platform-helm/issues/5332)) ([694a2c0](https://github.com/camunda/camunda-platform-helm/commit/694a2c08e19f4bdb583753d4c068d1f3c6a3740f))
* update camunda/web-modeler-restapi:snapshot docker digest to 517ee1b ([#5292](https://github.com/camunda/camunda-platform-helm/issues/5292)) ([626093a](https://github.com/camunda/camunda-platform-helm/commit/626093ae5869f9cf05b34435874a58b9099a4dec))
* update camunda/web-modeler-restapi:snapshot docker digest to 7074542 ([#5330](https://github.com/camunda/camunda-platform-helm/issues/5330)) ([ba40baf](https://github.com/camunda/camunda-platform-helm/commit/ba40bafb225d3c7cd152a39c8e182e90c566ff0c))
* update minor-updates (minor) ([#5031](https://github.com/camunda/camunda-platform-helm/issues/5031)) ([8febe72](https://github.com/camunda/camunda-platform-helm/commit/8febe72311516c68444470bd08c9c59fff1db08f))
* update minor-updates (minor) ([#5190](https://github.com/camunda/camunda-platform-helm/issues/5190)) ([23f46cc](https://github.com/camunda/camunda-platform-helm/commit/23f46cce8eb7a2c6d43b7b4dd1d90871183b8a59))
* update module filippo.io/edwards25519 to v1.1.1 [security] ([#5166](https://github.com/camunda/camunda-platform-helm/issues/5166)) ([09f8c4e](https://github.com/camunda/camunda-platform-helm/commit/09f8c4e42beae75abe4ecd00218eb210c0a7498b))
* update patch-updates (patch) ([#5033](https://github.com/camunda/camunda-platform-helm/issues/5033)) ([246572c](https://github.com/camunda/camunda-platform-helm/commit/246572c06b3508731446b0402aabb8d12b29f512))
* update patch-updates (patch) ([#5183](https://github.com/camunda/camunda-platform-helm/issues/5183)) ([eef71ff](https://github.com/camunda/camunda-platform-helm/commit/eef71ffec59813cb48930eff516249043d603b79))


### Refactors

* clean up redundant helpers in chart 8.9 ([#5124](https://github.com/camunda/camunda-platform-helm/issues/5124)) ([0637b5a](https://github.com/camunda/camunda-platform-helm/commit/0637b5a23286b3b2b3ab83841667ccbd7ce040d5))
* deprecate webModeler.restapi.externalDatabase.user for .username ([#5132](https://github.com/camunda/camunda-platform-helm/issues/5132)) ([e3e0dcf](https://github.com/camunda/camunda-platform-helm/commit/e3e0dcfe39329b10b4919acc64e44234b4b1a879))
* remove secondary storage ([#5141](https://github.com/camunda/camunda-platform-helm/issues/5141)) ([7ad60f3](https://github.com/camunda/camunda-platform-helm/commit/7ad60f3c6318b29a8642cef3e3b870418414ed94))

## [14.0.0-alpha4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0-alpha3...camunda-platform-8.9-14.0.0-alpha4) (2026-02-06)


### Features

* add property for authorization initialization ([#4884](https://github.com/camunda/camunda-platform-helm/issues/4884)) ([e764d2f](https://github.com/camunda/camunda-platform-helm/commit/e764d2f46d136e434498249c8940b719474d6097))
* support new restore arguments ([#5076](https://github.com/camunda/camunda-platform-helm/issues/5076)) ([72f3648](https://github.com/camunda/camunda-platform-helm/commit/72f36488776c6c1977b6960cd5afe23bcd5d8932))


### Bug Fixes

* support lower helm cli versions by conditionally using toYamlPretty ([#4978](https://github.com/camunda/camunda-platform-helm/issues/4978)) ([c0e1340](https://github.com/camunda/camunda-platform-helm/commit/c0e13407cd1ed6e1d4a3c2980cd3e43f6e1a473b))
* unify default REST port to 8080 in helm chart 8.9 ([#5065](https://github.com/camunda/camunda-platform-helm/issues/5065)) ([f941f1d](https://github.com/camunda/camunda-platform-helm/commit/f941f1dc9906f04451357a5e00f5ea155337cbe9))


### Documentation

* fix broken optimize documentation link in chart 8.9 ([#5067](https://github.com/camunda/camunda-platform-helm/issues/5067)) ([8230c74](https://github.com/camunda/camunda-platform-helm/commit/8230c74c3cdfda125539daa1920ccab5dfac0694))


### Dependencies

* enterprise elasticsearch version changed to 8.19.9 ([#5052](https://github.com/camunda/camunda-platform-helm/issues/5052)) ([2011d67](https://github.com/camunda/camunda-platform-helm/commit/2011d678d3cfd90a80635265b2fc3ad2ef181f93))
* update camunda-platform-digests ([#5012](https://github.com/camunda/camunda-platform-helm/issues/5012)) ([2bcf375](https://github.com/camunda/camunda-platform-helm/commit/2bcf375cb3005d6d881448e1a14c33299984947e))
* update camunda-platform-digests ([#5028](https://github.com/camunda/camunda-platform-helm/issues/5028)) ([feaccdf](https://github.com/camunda/camunda-platform-helm/commit/feaccdf29e8f61dd4701dbc4e15e0e81edb160dd))
* update camunda-platform-digests ([#5034](https://github.com/camunda/camunda-platform-helm/issues/5034)) ([5be2f99](https://github.com/camunda/camunda-platform-helm/commit/5be2f9990328436752a2ae7ccd81385a935f0f22))
* update camunda-platform-digests ([#5055](https://github.com/camunda/camunda-platform-helm/issues/5055)) ([96301d9](https://github.com/camunda/camunda-platform-helm/commit/96301d9e0b19506e8543af902cebe78bb6f6ac2a))
* update camunda-platform-digests ([#5068](https://github.com/camunda/camunda-platform-helm/issues/5068)) ([32b6f45](https://github.com/camunda/camunda-platform-helm/commit/32b6f453a9fd01b4c5033ce53bb72a3e0e0cbf53))
* update camunda-platform-digests ([#5071](https://github.com/camunda/camunda-platform-helm/issues/5071)) ([5a64ccb](https://github.com/camunda/camunda-platform-helm/commit/5a64ccb2059f8d77ea8b14d37a3c40ab0c7dd6fe))
* update camunda-platform-images (patch) ([#5062](https://github.com/camunda/camunda-platform-helm/issues/5062)) ([3c81c8e](https://github.com/camunda/camunda-platform-helm/commit/3c81c8ee602ce924d0446e12ab03efe6440738f7))
* update camunda-platform-images (patch) ([#5081](https://github.com/camunda/camunda-platform-helm/issues/5081)) ([b95a4c6](https://github.com/camunda/camunda-platform-helm/commit/b95a4c660abce02da7f7cf14457a955bfef826fc))

## [14.0.0-alpha3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0-alpha2...camunda-platform-8.9-14.0.0-alpha3) (2026-01-09)


### ⚠ BREAKING CHANGES

* no default secondaryStorage ([#4820](https://github.com/camunda/camunda-platform-helm/issues/4820))

### Features

* **connectors:** use issuer uri preferably if available ([#4904](https://github.com/camunda/camunda-platform-helm/issues/4904)) ([b26ea13](https://github.com/camunda/camunda-platform-helm/commit/b26ea13407f2db1317cc5a49badbd4a15a70fd3d))


### Bug Fixes

* add rdbms type option to values.yaml ([#4883](https://github.com/camunda/camunda-platform-helm/issues/4883)) ([cdf141e](https://github.com/camunda/camunda-platform-helm/commit/cdf141e86e90d23d4b1c6999c1ff82249901e92f))
* apply tpl to issuerBackendUrl ([#4858](https://github.com/camunda/camunda-platform-helm/issues/4858)) ([22b5cd7](https://github.com/camunda/camunda-platform-helm/commit/22b5cd74e7a3e952b17f752541c8233c5cd0f185))
* asdf installation cache passes in an env var that doesn't get rendered ([#4947](https://github.com/camunda/camunda-platform-helm/issues/4947)) ([efc1164](https://github.com/camunda/camunda-platform-helm/commit/efc1164c16631cf1b61d670e51ff92fdb59074df))
* do not redundantly set zeebe exporter options when set in secondary-storage ([#4950](https://github.com/camunda/camunda-platform-helm/issues/4950)) ([6d68fbd](https://github.com/camunda/camunda-platform-helm/commit/6d68fbd9f5fe60dafe7683f3a7972baded350f31))
* no default secondaryStorage ([#4820](https://github.com/camunda/camunda-platform-helm/issues/4820)) ([759c072](https://github.com/camunda/camunda-platform-helm/commit/759c0726068b8b4ae625e2cb35aa2de532c420c9))
* remove constraint of identity.enabled=false and optimize.enabled=true ([#4910](https://github.com/camunda/camunda-platform-helm/issues/4910)) ([0753d6f](https://github.com/camunda/camunda-platform-helm/commit/0753d6fc58336e9538856c9dd88aca52777a40ac))


### Documentation

* update readme dependency section ([#4960](https://github.com/camunda/camunda-platform-helm/issues/4960)) ([3ddfb86](https://github.com/camunda/camunda-platform-helm/commit/3ddfb860ff8c4355a3ef2c0f2a5f71195f929e40))


### Dependencies

* update camunda-platform-digests ([#4846](https://github.com/camunda/camunda-platform-helm/issues/4846)) ([e89a081](https://github.com/camunda/camunda-platform-helm/commit/e89a081f6c53c7b8676917c88c1761d1c07ddc5c))
* update camunda-platform-digests ([#4856](https://github.com/camunda/camunda-platform-helm/issues/4856)) ([1994d36](https://github.com/camunda/camunda-platform-helm/commit/1994d369ec157bf0b474c8e83a59a71ddf8e7ba8))
* update camunda-platform-digests ([#4879](https://github.com/camunda/camunda-platform-helm/issues/4879)) ([f46b3c6](https://github.com/camunda/camunda-platform-helm/commit/f46b3c6ebef8daaae05c91efea3cdc4b4ece4e77))
* update camunda-platform-digests ([#4886](https://github.com/camunda/camunda-platform-helm/issues/4886)) ([101d740](https://github.com/camunda/camunda-platform-helm/commit/101d74019f0766079201fdcd662907a9e0553e44))
* update camunda-platform-digests ([#4891](https://github.com/camunda/camunda-platform-helm/issues/4891)) ([b51a8f0](https://github.com/camunda/camunda-platform-helm/commit/b51a8f0c8661193b738eb3e99bfeb679c3a92741))
* update camunda-platform-digests ([#4939](https://github.com/camunda/camunda-platform-helm/issues/4939)) ([2a45096](https://github.com/camunda/camunda-platform-helm/commit/2a450962ba4b0cc7ab374a13ac13f65ff64650a6))
* update camunda-platform-digests ([#4941](https://github.com/camunda/camunda-platform-helm/issues/4941)) ([e0be86d](https://github.com/camunda/camunda-platform-helm/commit/e0be86d30985e801c04072b66f45db1fe79af21b))
* update camunda-platform-digests ([#4951](https://github.com/camunda/camunda-platform-helm/issues/4951)) ([b5e2e95](https://github.com/camunda/camunda-platform-helm/commit/b5e2e95f0bbcf1c90d4e0936fb3352eb3aea95af))
* update camunda-platform-digests ([#4963](https://github.com/camunda/camunda-platform-helm/issues/4963)) ([e514afd](https://github.com/camunda/camunda-platform-helm/commit/e514afd03d84da86a6dc2a1a2a00fb80d5d235ed))
* update camunda-platform-digests ([#4970](https://github.com/camunda/camunda-platform-helm/issues/4970)) ([6aecda9](https://github.com/camunda/camunda-platform-helm/commit/6aecda9f542d013e01fc962cdfb85e62c8b4b425))
* update camunda-platform-digests ([#4973](https://github.com/camunda/camunda-platform-helm/issues/4973)) ([2561250](https://github.com/camunda/camunda-platform-helm/commit/2561250a80fd13cc74689b4e32b2c6e83f3c2272))
* update camunda-platform-digests ([#4977](https://github.com/camunda/camunda-platform-helm/issues/4977)) ([886cec2](https://github.com/camunda/camunda-platform-helm/commit/886cec2f2f606151c394cf2294fb523b11d79836))
* update camunda-platform-digests ([#4981](https://github.com/camunda/camunda-platform-helm/issues/4981)) ([95e0899](https://github.com/camunda/camunda-platform-helm/commit/95e0899b3e10a84088fd49929e7aa62888f896f2))
* update camunda-platform-images (patch) ([#4848](https://github.com/camunda/camunda-platform-helm/issues/4848)) ([bcc02e8](https://github.com/camunda/camunda-platform-helm/commit/bcc02e832939bfcb6fa643befa11ef0701a883f7))
* update camunda-platform-images (patch) ([#4923](https://github.com/camunda/camunda-platform-helm/issues/4923)) ([94829aa](https://github.com/camunda/camunda-platform-helm/commit/94829aaba5c970f84d0c6ccd01cec67a37d463e9))
* update camunda-platform-images to v8.9.0-alpha3 (patch) ([#4987](https://github.com/camunda/camunda-platform-helm/issues/4987)) ([232128d](https://github.com/camunda/camunda-platform-helm/commit/232128d87089a2676cb802f69ebe16e3c5f8c750))
* update minor-updates (minor) ([#4929](https://github.com/camunda/camunda-platform-helm/issues/4929)) ([6a63cdc](https://github.com/camunda/camunda-platform-helm/commit/6a63cdc23cdc6d17b7cec3aa8ea55c40eae7d372))
* update patch-updates (patch) ([#4860](https://github.com/camunda/camunda-platform-helm/issues/4860)) ([b059be6](https://github.com/camunda/camunda-platform-helm/commit/b059be61080ee33c8d8ee9cfa5f0f4d2f4cdaf35))
* update patch-updates (patch) ([#4924](https://github.com/camunda/camunda-platform-helm/issues/4924)) ([8814e76](https://github.com/camunda/camunda-platform-helm/commit/8814e76c6fa71cc4db57051db959b4cec20ef9a1))


### Refactors

* remove unused identity redirect-url ([#4853](https://github.com/camunda/camunda-platform-helm/issues/4853)) ([90c61e6](https://github.com/camunda/camunda-platform-helm/commit/90c61e66d4676b4ccadee71e6a593ab69df7f6d9))

## [14.0.0-alpha2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.9-14.0.0-alpha1...camunda-platform-8.9-14.0.0-alpha2) (2025-12-05)


### Features

* add RDBMS support to 8.9 helm charts ([#4572](https://github.com/camunda/camunda-platform-helm/issues/4572)) ([342569e](https://github.com/camunda/camunda-platform-helm/commit/342569e0e2c0c94c555c3886c1b4a2b225542662))
* backport custom client creation to 8.6 and 8.9 ([#4710](https://github.com/camunda/camunda-platform-helm/issues/4710)) ([68bec54](https://github.com/camunda/camunda-platform-helm/commit/68bec54d8f2e7147c2f75ff20c3314533ce0c3a7))
* define custom users through values.yaml ([#4670](https://github.com/camunda/camunda-platform-helm/issues/4670)) ([19ab9eb](https://github.com/camunda/camunda-platform-helm/commit/19ab9eb7e42fe84b76118a1930dd72bb6d302cdf))
* enhance Keycloak integration with realm support and additional client configurations ([911ad7a](https://github.com/camunda/camunda-platform-helm/commit/911ad7a93f41a5b5be6ffffc6e182d55ab867f8c))


### Bug Fixes

* 8.9 version bumps for alpha2 ([#4843](https://github.com/camunda/camunda-platform-helm/issues/4843)) ([4330e7f](https://github.com/camunda/camunda-platform-helm/commit/4330e7fadd3d4ec95054fbf1cf13a32412789e6f))
* add requestBodySize to orchestration multipart config ([#4838](https://github.com/camunda/camunda-platform-helm/issues/4838)) ([8acc157](https://github.com/camunda/camunda-platform-helm/commit/8acc157bacd52c64ff1c480f56d88fd01042b1a1))
* align 8.9 retention config with Wave 1 property names ([#4813](https://github.com/camunda/camunda-platform-helm/issues/4813)) ([65cf7ab](https://github.com/camunda/camunda-platform-helm/commit/65cf7ab3a68f6ede6e163845a4ce3b3051136f7e))
* enable auto-ddl by default ([#4821](https://github.com/camunda/camunda-platform-helm/issues/4821)) ([3d1767c](https://github.com/camunda/camunda-platform-helm/commit/3d1767cffd683db2f9d0ca937daabe3badea7982))
* extraVolumeClaimTemplateTemplate indent for orchestration cluster ([#4697](https://github.com/camunda/camunda-platform-helm/issues/4697)) ([4c5387f](https://github.com/camunda/camunda-platform-helm/commit/4c5387f03688ab9c510e45dc92f97f7c0da9fac7))
* incorrect example for keycloak in readme.md ([#4586](https://github.com/camunda/camunda-platform-helm/issues/4586)) ([f6bf0a9](https://github.com/camunda/camunda-platform-helm/commit/f6bf0a9c125178b2cd3b15d465dc7ed0a59893b8))
* let helm chart support hybrid auth ([#4785](https://github.com/camunda/camunda-platform-helm/issues/4785)) ([cb06ece](https://github.com/camunda/camunda-platform-helm/commit/cb06ece477535c069b03ab5eff3729d9baf93d0a))
* modeler webapp to websockets connection not using override option ([#4812](https://github.com/camunda/camunda-platform-helm/issues/4812)) ([339da02](https://github.com/camunda/camunda-platform-helm/commit/339da02a87add81852177530d2d3b0d5937dd73e))
* refactor tls secrets to use new pattern ([#4599](https://github.com/camunda/camunda-platform-helm/issues/4599)) ([ec98d12](https://github.com/camunda/camunda-platform-helm/commit/ec98d12167c05b959d29d5805630b931efe64a13))
* remap replicas key from legacy to new keys ([#4554](https://github.com/camunda/camunda-platform-helm/issues/4554)) ([7019e4d](https://github.com/camunda/camunda-platform-helm/commit/7019e4d09784b04357465b8ef39f67050c92b6da))
* remove client env vars from qa scenario files ([#4726](https://github.com/camunda/camunda-platform-helm/issues/4726)) ([2c9ea12](https://github.com/camunda/camunda-platform-helm/commit/2c9ea121df9f402b19330e61dddbdd28ffbd4d35))
* remove conditional rendering from management identity configmap ([#4771](https://github.com/camunda/camunda-platform-helm/issues/4771)) ([0dff2df](https://github.com/camunda/camunda-platform-helm/commit/0dff2df28c565b7d75722cd87c18a1dd82433a01))
* remove leftover console secret constraints ([#4749](https://github.com/camunda/camunda-platform-helm/issues/4749)) ([80bd4de](https://github.com/camunda/camunda-platform-helm/commit/80bd4de8835b1216ed4ce52cc55b959f18d09d9a))
* return none for authMethod when component is disabled ([#4810](https://github.com/camunda/camunda-platform-helm/issues/4810)) ([e69c0b7](https://github.com/camunda/camunda-platform-helm/commit/e69c0b7618dcee5d7bd1f6dd844614baca709a7e))
* typo lower case values ([#4737](https://github.com/camunda/camunda-platform-helm/issues/4737)) ([2ec2710](https://github.com/camunda/camunda-platform-helm/commit/2ec2710830d669e53a709bbb176c58ba064e12f2))
* **web-modeler:** align pusher secret usage across components ([#4769](https://github.com/camunda/camunda-platform-helm/issues/4769)) ([bf225b1](https://github.com/camunda/camunda-platform-helm/commit/bf225b13a2c54aa64841e7f421131260a1ef2098))


### Dependencies

* update camunda-platform-digests ([#4704](https://github.com/camunda/camunda-platform-helm/issues/4704)) ([9c31cdc](https://github.com/camunda/camunda-platform-helm/commit/9c31cdc697a4cf9e60fda4c392b8213e9101537d))
* update camunda-platform-digests ([#4720](https://github.com/camunda/camunda-platform-helm/issues/4720)) ([8d69681](https://github.com/camunda/camunda-platform-helm/commit/8d696810a230633f09ff0b4a2921b7e4c954f832))
* update camunda-platform-digests ([#4724](https://github.com/camunda/camunda-platform-helm/issues/4724)) ([390de99](https://github.com/camunda/camunda-platform-helm/commit/390de99e51b6169aeb9ba6c44f9a84fb0f8e0d1a))
* update camunda-platform-digests ([#4743](https://github.com/camunda/camunda-platform-helm/issues/4743)) ([4a2c32a](https://github.com/camunda/camunda-platform-helm/commit/4a2c32a97b1b614a0b6f09a1d1adf78055fc1a4e))
* update camunda-platform-digests ([#4772](https://github.com/camunda/camunda-platform-helm/issues/4772)) ([e44a39b](https://github.com/camunda/camunda-platform-helm/commit/e44a39bc0621393869a94bd026a87042130da061))
* update camunda-platform-digests ([#4787](https://github.com/camunda/camunda-platform-helm/issues/4787)) ([862082d](https://github.com/camunda/camunda-platform-helm/commit/862082d8bb3ce85d499f500140f2029706eab472))
* update camunda-platform-digests ([#4816](https://github.com/camunda/camunda-platform-helm/issues/4816)) ([ac05efc](https://github.com/camunda/camunda-platform-helm/commit/ac05efc33cf8ce730dda8a8878c660e6bdbbb65a))
* update camunda-platform-digests ([#4818](https://github.com/camunda/camunda-platform-helm/issues/4818)) ([965345c](https://github.com/camunda/camunda-platform-helm/commit/965345c6f3f5fbbff806e15c0781baf55710af9f))
* update camunda-platform-digests ([#4828](https://github.com/camunda/camunda-platform-helm/issues/4828)) ([5b459cb](https://github.com/camunda/camunda-platform-helm/commit/5b459cbb7442c04f1f39e6b6d7b76c45dbd854a0))
* update camunda-platform-digests ([#4840](https://github.com/camunda/camunda-platform-helm/issues/4840)) ([6d6c2b4](https://github.com/camunda/camunda-platform-helm/commit/6d6c2b4ae96671b2c1e5405e79a5a9f67acb9677))
* update camunda-platform-images (patch) ([#4713](https://github.com/camunda/camunda-platform-helm/issues/4713)) ([7c59886](https://github.com/camunda/camunda-platform-helm/commit/7c59886d69d49d702bd5b3e1acf5cf22a7af38bf))
* update camunda-platform-images (patch) ([#4792](https://github.com/camunda/camunda-platform-helm/issues/4792)) ([fd7294c](https://github.com/camunda/camunda-platform-helm/commit/fd7294c95d621b4d7d1c1d290b703d6209e61b44))
* update minor-updates (minor) ([#4712](https://github.com/camunda/camunda-platform-helm/issues/4712)) ([4cf435c](https://github.com/camunda/camunda-platform-helm/commit/4cf435c5aa989eaab1b0dde9cbc75fb694774854))
* update minor-updates (minor) ([#4765](https://github.com/camunda/camunda-platform-helm/issues/4765)) ([54dc74d](https://github.com/camunda/camunda-platform-helm/commit/54dc74d5fed86702a26a63f247d7ccc25424946a))
* update module golang.org/x/crypto to v0.45.0 [security] ([#4745](https://github.com/camunda/camunda-platform-helm/issues/4745)) ([1b31ade](https://github.com/camunda/camunda-platform-helm/commit/1b31aded5d1e7297e9648ad2e225b86f716a3b3e))
* update module golang.org/x/oauth2 to v0.27.0 [security] ([#4731](https://github.com/camunda/camunda-platform-helm/issues/4731)) ([ee2f502](https://github.com/camunda/camunda-platform-helm/commit/ee2f5024283bc4ab1992ead7755387435e3bfcc3))
* update patch-updates ([#4761](https://github.com/camunda/camunda-platform-helm/issues/4761)) ([89f5551](https://github.com/camunda/camunda-platform-helm/commit/89f55518ddeaeec8fb0423afd173cd39e631ea95))
* update patch-updates (patch) ([#4762](https://github.com/camunda/camunda-platform-helm/issues/4762)) ([f8e7bbd](https://github.com/camunda/camunda-platform-helm/commit/f8e7bbd242097bb2c7c7bfde54aa53b3a5077af2))
* update patch-updates (patch) ([#4831](https://github.com/camunda/camunda-platform-helm/issues/4831)) ([c77bbe5](https://github.com/camunda/camunda-platform-helm/commit/c77bbe52c428f1a22597a76c19c0b26a40d6a8b7))
