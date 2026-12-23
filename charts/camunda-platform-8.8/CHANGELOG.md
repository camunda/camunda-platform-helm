# Changelog

## [13.14.12](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.11...camunda-platform-8.8-13.14.12) (2026-12-23)


### Bug Fixes

* **8.8:** use the per-probe scheme for Connectors probes ([#7624](https://github.com/camunda/camunda-platform-helm/issues/7624)) ([338fb45](https://github.com/camunda/camunda-platform-helm/commit/338fb455e82df2c86a5e8028b82b883bc2647b2e))
* apply orchestration.migration.data.tasks.retry values to the 8.8 data migration job ([#7774](https://github.com/camunda/camunda-platform-helm/issues/7774)) ([6ba410e](https://github.com/camunda/camunda-platform-helm/commit/6ba410ef04e0414de44ccbf91283671b4c0cd015))
* render the 8.8 orchestration log4j2.xml once when orchestration.extraConfiguration supplies it ([#7857](https://github.com/camunda/camunda-platform-helm/issues/7857)) ([7bb9379](https://github.com/camunda/camunda-platform-helm/commit/7bb9379c3d978c54df0e553203a4c194aa2c5fb4))


### Dependencies

* update camunda/identity docker tag to v8.8.26 ([#8362](https://github.com/camunda/camunda-platform-helm/issues/8362)) ([bdbba01](https://github.com/camunda/camunda-platform-helm/commit/bdbba011a08f9a0ee371001d05decc703cbafc24))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.8.3 ([#8287](https://github.com/camunda/camunda-platform-helm/issues/8287)) ([84cf7cf](https://github.com/camunda/camunda-platform-helm/commit/84cf7cffafe95691ee5a3939f388f297f006f2d4))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.8.4 ([#8356](https://github.com/camunda/camunda-platform-helm/issues/8356)) ([4673e4d](https://github.com/camunda/camunda-platform-helm/commit/4673e4d139de2de5d960b5ca37d4ce8698a8f391))

## [13.14.11](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.10...camunda-platform-8.8-13.14.11) (2026-12-15)


### Bug Fixes

* set resources on the Elasticsearch install-cve-jvm-options init container ([#8154](https://github.com/camunda/camunda-platform-helm/issues/8154)) ([6719ef2](https://github.com/camunda/camunda-platform-helm/commit/6719ef20596c110bce880e83126a633867728407))


### Dependencies

* update camunda-platform-8.8 images (patch) ([#8067](https://github.com/camunda/camunda-platform-helm/issues/8067)) ([3db5573](https://github.com/camunda/camunda-platform-helm/commit/3db55733fa41421c0983a1ab6149fd76eca9dc09))
* update camunda-platform-digests ([#7830](https://github.com/camunda/camunda-platform-helm/issues/7830)) ([94e965d](https://github.com/camunda/camunda-platform-helm/commit/94e965d4ff3230b89b2b29c28972127f7f07d3d8))
* update camunda-platform-images-8.8 to v8.8.50 ([#8216](https://github.com/camunda/camunda-platform-helm/issues/8216)) ([7537de8](https://github.com/camunda/camunda-platform-helm/commit/7537de872066b9dab48689ca12da4182aba71c12))
* update camunda/connectors-bundle docker tag to v8.8.33 ([#8197](https://github.com/camunda/camunda-platform-helm/issues/8197)) ([01407ef](https://github.com/camunda/camunda-platform-helm/commit/01407ef04a8f1d683dc12b0b417d580eb6242d9f))
* update golang to v1.27.5 ([#8145](https://github.com/camunda/camunda-platform-helm/issues/8145)) ([01ebf1e](https://github.com/camunda/camunda-platform-helm/commit/01ebf1eade0bb9b386a6bf11c5dce8e692ef86e5))

## [13.14.10](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.9...camunda-platform-8.8-13.14.10) (2026-12-01)


### Dependencies

* update patch-grouped (patch) ([#8052](https://github.com/camunda/camunda-platform-helm/issues/8052)) ([9933b07](https://github.com/camunda/camunda-platform-helm/commit/9933b0767d85c4c9c941de1666da020f9b9f9e2d))

## [13.14.9](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.8...camunda-platform-8.8-13.14.9) (2026-11-27)


### Dependencies

* update camunda-platform-images (patch) ([#8027](https://github.com/camunda/camunda-platform-helm/issues/8027)) ([1ab66a5](https://github.com/camunda/camunda-platform-helm/commit/1ab66a523fac757c5fd59dd0a094531adb6fd880))
* update camunda-platform-images (patch) ([#8036](https://github.com/camunda/camunda-platform-helm/issues/8036)) ([9f557f4](https://github.com/camunda/camunda-platform-helm/commit/9f557f418f47e72b550b554cfaaa5dd3e4bae16b))
* update camunda/web-modeler-restapi docker tag to v8.8.28 ([#8031](https://github.com/camunda/camunda-platform-helm/issues/8031)) ([3bc821a](https://github.com/camunda/camunda-platform-helm/commit/3bc821a62b4cc976a1badde68217cd16ec742742))
* update minor-grouped (minor) ([#7888](https://github.com/camunda/camunda-platform-helm/issues/7888)) ([d4d144a](https://github.com/camunda/camunda-platform-helm/commit/d4d144a012ca7bb6aac3d6fa0f729a7d4950e4e1))

## [13.14.8](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.7...camunda-platform-8.8-13.14.8) (2026-11-25)


### Dependencies

* update camunda-platform-images (patch) ([#8013](https://github.com/camunda/camunda-platform-helm/issues/8013)) ([733d956](https://github.com/camunda/camunda-platform-helm/commit/733d956eb3f99142637495a29dc6397f3d556933))
* update camunda-platform-images (patch) ([#8019](https://github.com/camunda/camunda-platform-helm/issues/8019)) ([eb0ad03](https://github.com/camunda/camunda-platform-helm/commit/eb0ad034ec7cb45bfe1a35de1f3ef311ca46cba5))
* update camunda/console docker tag to v8.8.151 ([#8024](https://github.com/camunda/camunda-platform-helm/issues/8024)) ([841a7ec](https://github.com/camunda/camunda-platform-helm/commit/841a7eca309e79f852d523b491b1a5e4db4bdc05))
* update golang to v1.27.4 ([#7923](https://github.com/camunda/camunda-platform-helm/issues/7923)) ([856feb8](https://github.com/camunda/camunda-platform-helm/commit/856feb8927a4ae1680c0014adbf10102c09cd204))

## [13.14.7](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.6...camunda-platform-8.8-13.14.7) (2026-11-24)


### Dependencies

* sync 8.7 image tags with the released 12.14.4 chart ([#7975](https://github.com/camunda/camunda-platform-helm/issues/7975)) ([dfe8375](https://github.com/camunda/camunda-platform-helm/commit/dfe8375113be1777b8a2c725bf0f4e458d804e0d))
* update camunda-platform-images (patch) ([#7957](https://github.com/camunda/camunda-platform-helm/issues/7957)) ([b9a82fd](https://github.com/camunda/camunda-platform-helm/commit/b9a82fd8725e98e561b8d712f684ba5acd95b33c))
* update camunda-platform-images (patch) ([#7998](https://github.com/camunda/camunda-platform-helm/issues/7998)) ([1e78d6c](https://github.com/camunda/camunda-platform-helm/commit/1e78d6c622d211863f9d72fa1754a0073eb5733a))
* update camunda-platform-images (patch) ([#8003](https://github.com/camunda/camunda-platform-helm/issues/8003)) ([ba73670](https://github.com/camunda/camunda-platform-helm/commit/ba73670536d764f35a009ad45d2d3ec145ccc9ef))
* update patch-grouped (patch) ([#7820](https://github.com/camunda/camunda-platform-helm/issues/7820)) ([61002c6](https://github.com/camunda/camunda-platform-helm/commit/61002c6000b144199bb0179def746c3c6aceb2b3))

## [13.14.6](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.5...camunda-platform-8.8-13.14.6) (2026-11-19)


### Bug Fixes

* **8.8,8.9:** declare bundled subchart image tags ([#7938](https://github.com/camunda/camunda-platform-helm/issues/7938)) ([051a1a2](https://github.com/camunda/camunda-platform-helm/commit/051a1a2dd3f19cadc588420c2dc9f34dc5fb3bdf))
* **8.8,8.9:** declare bundled subchart values [ready] ([#7890](https://github.com/camunda/camunda-platform-helm/issues/7890)) ([4e72ccf](https://github.com/camunda/camunda-platform-helm/commit/4e72ccf4ef8fec000704d342110149a701594087))
* apply global pullPolicy to optimize migration init container ([#7882](https://github.com/camunda/camunda-platform-helm/issues/7882)) ([42b9ab1](https://github.com/camunda/camunda-platform-helm/commit/42b9ab159aa6b4720a0be521180c6b863fab5c5c))
* disable BASE64 intrinsics in Keycloak and Elasticsearch for CVE-2026-114938 ([#7954](https://github.com/camunda/camunda-platform-helm/issues/7954)) ([d32c9ff](https://github.com/camunda/camunda-platform-helm/commit/d32c9ffb144a621dfd51bcd0ed3b566bd8f72f1e))
* keep the 8.8 connectors headless Service as ClusterIP when connectors.service.type changes ([#7858](https://github.com/camunda/camunda-platform-helm/issues/7858)) ([234bec4](https://github.com/camunda/camunda-platform-helm/commit/234bec4dc5496a1c6b2e02be090d35a16f4be9aa))
* warn that bitnamilegacy images still trust the compromised eMudhra roots ([#7906](https://github.com/camunda/camunda-platform-helm/issues/7906)) ([26d16ec](https://github.com/camunda/camunda-platform-helm/commit/26d16ec99ec56d8e4aecad99203cee1af1a52604))


### Documentation

* correct the legacy exporter removal procedure in the chart READMEs ([#7900](https://github.com/camunda/camunda-platform-helm/issues/7900)) ([fcfe3f1](https://github.com/camunda/camunda-platform-helm/commit/fcfe3f1a98ea84bb837a6524c97789c7bcd8ef68))


### Dependencies

* update camunda-platform-images (patch) ([#7878](https://github.com/camunda/camunda-platform-helm/issues/7878)) ([2e321fc](https://github.com/camunda/camunda-platform-helm/commit/2e321fc24f0bdfc97d5252ba13053dbcff8f49c3))
* update camunda-platform-images (patch) ([#7948](https://github.com/camunda/camunda-platform-helm/issues/7948)) ([24c3363](https://github.com/camunda/camunda-platform-helm/commit/24c33630ca87012318741b003168dcddf4520d8e))
* update camunda-platform-images (patch) ([#7955](https://github.com/camunda/camunda-platform-helm/issues/7955)) ([ed88ff2](https://github.com/camunda/camunda-platform-helm/commit/ed88ff2c9c084f0c192f07eda5781fc086c16016))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.25 ([#7896](https://github.com/camunda/camunda-platform-helm/issues/7896)) ([1805ce2](https://github.com/camunda/camunda-platform-helm/commit/1805ce2cf7ff326dd129bac3e1cc328c362b1148))

## [13.14.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.4...camunda-platform-8.8-13.14.5) (2026-11-06)


### Dependencies

* update camunda-platform-images (patch) ([#7842](https://github.com/camunda/camunda-platform-helm/issues/7842)) ([3757c4b](https://github.com/camunda/camunda-platform-helm/commit/3757c4b0eac53daa29e198b5b26bef7e5975b7b9))
* update camunda-platform-images (patch) ([#7856](https://github.com/camunda/camunda-platform-helm/issues/7856)) ([e769321](https://github.com/camunda/camunda-platform-helm/commit/e76932181ce7b858208843eddceb1d11674316a5))
* update camunda-platform-images (patch) ([#7865](https://github.com/camunda/camunda-platform-helm/issues/7865)) ([839db2b](https://github.com/camunda/camunda-platform-helm/commit/839db2b945f746c45328a2ad104c2d3d485a99e5))

## [13.14.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.3...camunda-platform-8.8-13.14.4) (2026-11-03)


### Bug Fixes

* pin Bitnami Premium exporter and config-cli tags in 8.8 values-enterprise.yaml [ready] ([#7768](https://github.com/camunda/camunda-platform-helm/issues/7768)) ([e708c41](https://github.com/camunda/camunda-platform-helm/commit/e708c41b50efdf528f0c5e8b1cdddd74b76f3008))
* pin Bitnami Premium os-shell tag in 8.8 values-enterprise.yaml ([#7763](https://github.com/camunda/camunda-platform-helm/issues/7763)) ([f323a88](https://github.com/camunda/camunda-platform-helm/commit/f323a88847fcda622e29ff747399be798e561c46))


### Dependencies

* update camunda-platform-digests ([#7747](https://github.com/camunda/camunda-platform-helm/issues/7747)) ([66b8f3c](https://github.com/camunda/camunda-platform-helm/commit/66b8f3ceac5975d8e9f93c11682e2c346724c643))
* update camunda-platform-images (patch) ([#7686](https://github.com/camunda/camunda-platform-helm/issues/7686)) ([ca1360c](https://github.com/camunda/camunda-platform-helm/commit/ca1360cbb71fc843528f076369e6df05e57f802b))
* update camunda-platform-images (patch) ([#7752](https://github.com/camunda/camunda-platform-helm/issues/7752)) ([98e35f3](https://github.com/camunda/camunda-platform-helm/commit/98e35f38db599324fa420221ecd4cf10f2ab7008))
* update camunda-platform-images (patch) ([#7817](https://github.com/camunda/camunda-platform-helm/issues/7817)) ([685c64b](https://github.com/camunda/camunda-platform-helm/commit/685c64b5405785d135dc8696da999530ed3d66ea))
* update camunda-platform-images (patch) ([#7825](https://github.com/camunda/camunda-platform-helm/issues/7825)) ([9948c84](https://github.com/camunda/camunda-platform-helm/commit/9948c84cfab87e9215abe00e7f1fc8de4d73bde8))
* update camunda-platform-images (patch) ([#7827](https://github.com/camunda/camunda-platform-helm/issues/7827)) ([ae76d29](https://github.com/camunda/camunda-platform-helm/commit/ae76d29dc339dfc09ca3a0a36b41117fdcf42442))
* update minor-grouped (minor) ([#7784](https://github.com/camunda/camunda-platform-helm/issues/7784)) ([1f513c0](https://github.com/camunda/camunda-platform-helm/commit/1f513c011474dc1fdea773d082c2451de1e7b5a4))
* update minor-updates (minor) ([#7721](https://github.com/camunda/camunda-platform-helm/issues/7721)) ([a179706](https://github.com/camunda/camunda-platform-helm/commit/a179706cc0ceaeb7a8347c207b2dfadd30520d7d))
* update patch-updates (patch) ([#7741](https://github.com/camunda/camunda-platform-helm/issues/7741)) ([88751e0](https://github.com/camunda/camunda-platform-helm/commit/88751e060db7fa33fd818aff602b5d2d8a379a68))
* upgrade golang version to 1.27.3 ([#7675](https://github.com/camunda/camunda-platform-helm/issues/7675)) ([89ecc30](https://github.com/camunda/camunda-platform-helm/commit/89ecc30da8aed16f5ea7813308dc3f698d6ef35d))

## [13.14.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.2...camunda-platform-8.8-13.14.3) (2026-10-23)


### Dependencies

* update camunda-platform-images (patch) ([#7670](https://github.com/camunda/camunda-platform-helm/issues/7670)) ([5180eae](https://github.com/camunda/camunda-platform-helm/commit/5180eae12ed196054950c0b3ff704fce37ad9ab4))
* update camunda/camunda docker tag to v8.8.44 ([#7673](https://github.com/camunda/camunda-platform-helm/issues/7673)) ([10cfc27](https://github.com/camunda/camunda-platform-helm/commit/10cfc2764dc554db1e1d81c7f507102833133a35))
* update camunda/console docker tag to v8.8.145 ([#7633](https://github.com/camunda/camunda-platform-helm/issues/7633)) ([0b34a34](https://github.com/camunda/camunda-platform-helm/commit/0b34a34d2a8ebf671de995c72d90781d03a3fff2))
* update camunda/web-modeler-restapi docker tag to v8.8.23 ([#7631](https://github.com/camunda/camunda-platform-helm/issues/7631)) ([9609a34](https://github.com/camunda/camunda-platform-helm/commit/9609a3434b6a25a6658bdc6ffc74d2b8823bc0e8))
* update patch-updates (patch) ([#7618](https://github.com/camunda/camunda-platform-helm/issues/7618)) ([c565042](https://github.com/camunda/camunda-platform-helm/commit/c56504296275003045f3a448bde080eedcde2d3d))
* update patch-updates (patch) ([#7671](https://github.com/camunda/camunda-platform-helm/issues/7671)) ([922bc3e](https://github.com/camunda/camunda-platform-helm/commit/922bc3e8618f76d0b29a32af0c8fe5cccc382ac0))

## [13.14.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.1...camunda-platform-8.8-13.14.2) (2026-10-21)


### Bug Fixes

* **8.8:** keep published Helm CLI support v3-only ([#7499](https://github.com/camunda/camunda-platform-helm/issues/7499)) ([10b228f](https://github.com/camunda/camunda-platform-helm/commit/10b228fc601f17ee8220a5297b998adb8850cacd))
* add the Console audience to the orchestration OIDC audiences when Console is enabled ([#7456](https://github.com/camunda/camunda-platform-helm/issues/7456)) ([d0857c9](https://github.com/camunda/camunda-platform-helm/commit/d0857c90c3e5c4e857028bba535f7fc95acbd5e6))
* honor env replication factor override in dual-region warning ([#7556](https://github.com/camunda/camunda-platform-helm/issues/7556)) ([2235e7a](https://github.com/camunda/camunda-platform-helm/commit/2235e7a46cec5ddd13d23a8d8d8e1f68773ca845))
* render the Identity and Optimize ServiceMonitors only when their component is deployed ([#7555](https://github.com/camunda/camunda-platform-helm/issues/7555)) ([dd60ab1](https://github.com/camunda/camunda-platform-helm/commit/dd60ab1650db0bd378883f4f3f92a7474ca7f490))
* warn when orchestration OIDC endpoints are not absolute URLs ([#7501](https://github.com/camunda/camunda-platform-helm/issues/7501)) ([1d28c06](https://github.com/camunda/camunda-platform-helm/commit/1d28c0676134aa414bef41d57c4323c311adced6))
* warn when shared authentication issuer is unresolved ([#7482](https://github.com/camunda/camunda-platform-helm/issues/7482)) ([9b681ad](https://github.com/camunda/camunda-platform-helm/commit/9b681ade84588b5c5abc6d162112eafd900de5ae))
* warn when the dual-region replication factor is not 4 ([#7506](https://github.com/camunda/camunda-platform-helm/issues/7506)) ([58ac756](https://github.com/camunda/camunda-platform-helm/commit/58ac756f862d66946e1ba104350e668eaf0ff2f5))


### Dependencies

* update camunda-platform-images (patch) ([#7421](https://github.com/camunda/camunda-platform-helm/issues/7421)) ([a5ee96e](https://github.com/camunda/camunda-platform-helm/commit/a5ee96e435b83c3964552d94788fe1765e152b5a))
* update camunda-platform-images (patch) ([#7558](https://github.com/camunda/camunda-platform-helm/issues/7558)) ([42dcd61](https://github.com/camunda/camunda-platform-helm/commit/42dcd61afbd3331d882359c924a314c1dd445055))
* update camunda-platform-images (patch) ([#7621](https://github.com/camunda/camunda-platform-helm/issues/7621)) ([9a7a67d](https://github.com/camunda/camunda-platform-helm/commit/9a7a67d730f24f5c6d717406481926c436bdea4f))
* update patch-updates (patch) ([#7518](https://github.com/camunda/camunda-platform-helm/issues/7518)) ([568a320](https://github.com/camunda/camunda-platform-helm/commit/568a320b1aeb087bbf9fb17b3d2125fc4b89c69c))
* update patch-updates (patch) ([#7561](https://github.com/camunda/camunda-platform-helm/issues/7561)) ([7708f81](https://github.com/camunda/camunda-platform-helm/commit/7708f81a1ec92e2e442b3c000a6219b48252baa3))
* update patch-updates (patch) ([#7579](https://github.com/camunda/camunda-platform-helm/issues/7579)) ([50663bf](https://github.com/camunda/camunda-platform-helm/commit/50663bf80ace96115e1a37a1cfeb3d03ff4bf7c3))
* update patch-updates (patch) ([#7605](https://github.com/camunda/camunda-platform-helm/issues/7605)) ([43a8d47](https://github.com/camunda/camunda-platform-helm/commit/43a8d4731704df2b8839a67cd8564fb67e3e95fe))
* update patch-updates (patch) ([#7614](https://github.com/camunda/camunda-platform-helm/issues/7614)) ([4005f79](https://github.com/camunda/camunda-platform-helm/commit/4005f793c7423ff4fad3336bc040cd14a5cc6ea0))


### Refactors

* remove the document store configuration from the 8.8 migration importer ([#7502](https://github.com/camunda/camunda-platform-helm/issues/7502)) ([361aedd](https://github.com/camunda/camunda-platform-helm/commit/361aedd05fc9588752971345b15290f69173f4db))

## [13.14.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.14.0...camunda-platform-8.8-13.14.1) (2026-10-07)


### Bug Fixes

* **8.8:** omit empty elasticsearch username from optimize environment-config ([#7426](https://github.com/camunda/camunda-platform-helm/issues/7426)) ([7c75921](https://github.com/camunda/camunda-platform-helm/commit/7c75921e20e3d727feebb79eff9fb04db5748c2a))
* **8.8:** remove legacy camundaexporter connect.type causing per-request deprecation log spam ([#7384](https://github.com/camunda/camunda-platform-helm/issues/7384)) ([20227c7](https://github.com/camunda/camunda-platform-helm/commit/20227c74dd1bc8f9d973fa2d331686230cc70484))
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

## [13.14.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.13.2...camunda-platform-8.8-13.14.0) (2026-09-30)


### Features

* **8.8,8.9,8.10:** document and validate ReadWriteOncePod for broker PVCs ([#7022](https://github.com/camunda/camunda-platform-helm/issues/7022)) ([d7b679a](https://github.com/camunda/camunda-platform-helm/commit/d7b679ada3a54d1bc1d02a40ff57b75be32584d8))
* **8.8:** support orchestration releases managed by Camunda Hub ([#7010](https://github.com/camunda/camunda-platform-helm/issues/7010)) ([b3dc527](https://github.com/camunda/camunda-platform-helm/commit/b3dc52785559149e974fefd76232a4e781f5b9c8))
* **8.9:** support orchestration releases managed by Camunda Hub ([#7009](https://github.com/camunda/camunda-platform-helm/issues/7009)) ([1a705bd](https://github.com/camunda/camunda-platform-helm/commit/1a705bdfd4ad3674b95535964feddcb2fc331678))


### Bug Fixes

* allow overriding external ingress protocol ([#7109](https://github.com/camunda/camunda-platform-helm/issues/7109)) ([f83aec3](https://github.com/camunda/camunda-platform-helm/commit/f83aec30d5d5a06d3d40b459b6c81a3483da6a47))
* documentStore cloud credentials misuse ([#7200](https://github.com/camunda/camunda-platform-helm/issues/7200)) ([ff896bf](https://github.com/camunda/camunda-platform-helm/commit/ff896bfe04d34f1f8e5896e1dbdd8dce4724f734))
* only add Web Modeler / Camunda Hub audience if enabled ([#7289](https://github.com/camunda/camunda-platform-helm/issues/7289)) ([27f4b53](https://github.com/camunda/camunda-platform-helm/commit/27f4b5367dbeeb00f15c716170e91e5be3419667))


### Documentation

* clarify bundled keycloak context path configuration ([#7301](https://github.com/camunda/camunda-platform-helm/issues/7301)) ([7cba0f1](https://github.com/camunda/camunda-platform-helm/commit/7cba0f18b4aa3d49db3618ac850ea996c77a4cbb))
* correct the minimum Helm version to 3.10 ([#7357](https://github.com/camunda/camunda-platform-helm/issues/7357)) ([14f9179](https://github.com/camunda/camunda-platform-helm/commit/14f9179c9d6d9a59d959aade2fd5d042aa1d001d))


### Dependencies

* update camunda-platform-digests ([#7387](https://github.com/camunda/camunda-platform-helm/issues/7387)) ([9972b81](https://github.com/camunda/camunda-platform-helm/commit/9972b811ac1ad01c4af62fd57423a01181fcbff3))
* update camunda-platform-images (patch) ([#7235](https://github.com/camunda/camunda-platform-helm/issues/7235)) ([218f3c2](https://github.com/camunda/camunda-platform-helm/commit/218f3c23925f035dcb95faab6f77ea61b1dab3b5))
* update camunda-platform-images (patch) ([#7298](https://github.com/camunda/camunda-platform-helm/issues/7298)) ([b68d324](https://github.com/camunda/camunda-platform-helm/commit/b68d324f1e0edccb6c7491b8bac61fdf9b437e18))
* update camunda-platform-images (patch) ([#7350](https://github.com/camunda/camunda-platform-helm/issues/7350)) ([85b7b99](https://github.com/camunda/camunda-platform-helm/commit/85b7b998ffa80a61d3369995fd8d7b79d2f8ea53))
* update camunda-platform-images (patch) ([#7363](https://github.com/camunda/camunda-platform-helm/issues/7363)) ([3fa30c9](https://github.com/camunda/camunda-platform-helm/commit/3fa30c92117fa9d64beb4187b376ae63a2e85cc1))
* update camunda-platform-images (patch) ([#7365](https://github.com/camunda/camunda-platform-helm/issues/7365)) ([0799143](https://github.com/camunda/camunda-platform-helm/commit/07991434d611e13207412da66c59c9decef124ba))
* update camunda/optimize docker tag to v8.8.40 ([#7369](https://github.com/camunda/camunda-platform-helm/issues/7369)) ([923dee8](https://github.com/camunda/camunda-platform-helm/commit/923dee8116e3b7da1effb1ddccfec30933dea4e1))

## [13.13.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.13.1...camunda-platform-8.8-13.13.2) (2026-09-18)


### Bug Fixes

* stop management identity from provisioning disabled components ([#7051](https://github.com/camunda/camunda-platform-helm/issues/7051)) ([bf72b13](https://github.com/camunda/camunda-platform-helm/commit/bf72b1357f43b12f36159d9a05c2623caf5235da))
* warn that the bundled Keycloak image line is frozen and affected by CVE-2026-18963 ([#6998](https://github.com/camunda/camunda-platform-helm/issues/6998)) ([a075fa1](https://github.com/camunda/camunda-platform-helm/commit/a075fa1c82b9aa20c2541ff95e967cedd1cda560))


### Dependencies

* update camunda-platform-digests ([#7220](https://github.com/camunda/camunda-platform-helm/issues/7220)) ([93b86dd](https://github.com/camunda/camunda-platform-helm/commit/93b86ddf0277c42ffa63ab0a0633de606d46db92))
* update camunda-platform-images (patch) ([#7127](https://github.com/camunda/camunda-platform-helm/issues/7127)) ([8dde99d](https://github.com/camunda/camunda-platform-helm/commit/8dde99d60b20fd57236d46dbfbbe8e0be5ccf1ba))
* update camunda-platform-images (patch) ([#7214](https://github.com/camunda/camunda-platform-helm/issues/7214)) ([93d9e57](https://github.com/camunda/camunda-platform-helm/commit/93d9e57f494b4a944ed895a52b94cc9a5f3c383c))
* update camunda-platform-images (patch) ([#7233](https://github.com/camunda/camunda-platform-helm/issues/7233)) ([d433476](https://github.com/camunda/camunda-platform-helm/commit/d4334766e51afdf37db8fc611484dcb7bbdac435))
* update camunda-platform-images to v8.8.39 ([#7222](https://github.com/camunda/camunda-platform-helm/issues/7222)) ([dfce289](https://github.com/camunda/camunda-platform-helm/commit/dfce2898bc08352cbfa1b7ff6e812d36912aba7b))
* update minor-updates (minor) ([#7163](https://github.com/camunda/camunda-platform-helm/issues/7163)) ([c1d0a33](https://github.com/camunda/camunda-platform-helm/commit/c1d0a3331ece06627571e04118aed12c2b7c0f82))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.7.4 ([#7208](https://github.com/camunda/camunda-platform-helm/issues/7208)) ([2fe0317](https://github.com/camunda/camunda-platform-helm/commit/2fe0317bf46f42513c63d42656ff532a3e62e9de))


### Refactors

* omit empty init container blocks ([#7082](https://github.com/camunda/camunda-platform-helm/issues/7082)) ([8aab0c7](https://github.com/camunda/camunda-platform-helm/commit/8aab0c74e89fc1586cdde2cd4ea4ecdfcb9301f8))

## [13.13.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.13.0...camunda-platform-8.8-13.13.1) (2026-09-07)


### Dependencies

* update camunda-platform-digests ([#7026](https://github.com/camunda/camunda-platform-helm/issues/7026)) ([3c7c9d1](https://github.com/camunda/camunda-platform-helm/commit/3c7c9d11d614b704d14de4e3b1960f507e793010))
* update camunda-platform-images (patch) ([#7024](https://github.com/camunda/camunda-platform-helm/issues/7024)) ([b6a2e0a](https://github.com/camunda/camunda-platform-helm/commit/b6a2e0adf420dfe9f68b1cfeedf2b3f599fd1434))
* update camunda/connectors-bundle docker tag to v8.8.19 ([#7058](https://github.com/camunda/camunda-platform-helm/issues/7058)) ([b0aa1c8](https://github.com/camunda/camunda-platform-helm/commit/b0aa1c84abe2491a9eebab907d82301230a14b9c))
* update camunda/console docker tag to v8.8.141 ([#7056](https://github.com/camunda/camunda-platform-helm/issues/7056)) ([d78d743](https://github.com/camunda/camunda-platform-helm/commit/d78d7432cd1b31e06ca292e6d13c7efd6645ca74))
* update patch-updates (patch) ([#7036](https://github.com/camunda/camunda-platform-helm/issues/7036)) ([6dac44a](https://github.com/camunda/camunda-platform-helm/commit/6dac44ac97b4996c73c615871758e20446cbbaf0))
* update patch-updates (patch) ([#7050](https://github.com/camunda/camunda-platform-helm/issues/7050)) ([b866d85](https://github.com/camunda/camunda-platform-helm/commit/b866d8533454bd9f6f57ddc75a45a2a82c095082))
* update patch-updates (patch) ([#7061](https://github.com/camunda/camunda-platform-helm/issues/7061)) ([23c0887](https://github.com/camunda/camunda-platform-helm/commit/23c08879f86c8e05affa94ed3020be36f5ea8bbb))

## [13.13.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.8...camunda-platform-8.8-13.13.0) (2026-09-03)


### Features

* add generic appProtocol support for Service ports in 8.8 ([#6663](https://github.com/camunda/camunda-platform-helm/issues/6663)) ([593cd89](https://github.com/camunda/camunda-platform-helm/commit/593cd899877108bb8e4378b11e5d9fba8d2aa586))


### Documentation

* document stable pod labels for Web Modeler anti-affinity rules ([#6931](https://github.com/camunda/camunda-platform-helm/issues/6931)) ([a374ffb](https://github.com/camunda/camunda-platform-helm/commit/a374ffb748e291947afe1874565870c4a744cc98))


### Dependencies

* update camunda-platform-digests ([#6948](https://github.com/camunda/camunda-platform-helm/issues/6948)) ([8cca5c3](https://github.com/camunda/camunda-platform-helm/commit/8cca5c3a283da452806ed142c6e9e358099a5796))
* update camunda-platform-images (patch) ([#6991](https://github.com/camunda/camunda-platform-helm/issues/6991)) ([f7fd20f](https://github.com/camunda/camunda-platform-helm/commit/f7fd20f6f18a9966e260e9ea1a7daa2f9849ec69))
* update camunda-platform-images (patch) ([#6993](https://github.com/camunda/camunda-platform-helm/issues/6993)) ([b02f60f](https://github.com/camunda/camunda-platform-helm/commit/b02f60fbcf9115be8e9b997fdb5ad42576afb82a))
* update camunda-platform-images (patch) ([#7005](https://github.com/camunda/camunda-platform-helm/issues/7005)) ([a18abd0](https://github.com/camunda/camunda-platform-helm/commit/a18abd09d3cd717539791e74b7728f43a9a855dd))
* update camunda/connectors-bundle docker tag to v8.8.18 ([#6980](https://github.com/camunda/camunda-platform-helm/issues/6980)) ([8752ff7](https://github.com/camunda/camunda-platform-helm/commit/8752ff737d70d18e047d021ac885a5139c192baa))
* update patch-updates (patch) ([#6983](https://github.com/camunda/camunda-platform-helm/issues/6983)) ([8cdb1ad](https://github.com/camunda/camunda-platform-helm/commit/8cdb1ad23ab7e13f108eea5d4874b7aa8edbe5cb))
* update patch-updates (patch) ([#6992](https://github.com/camunda/camunda-platform-helm/issues/6992)) ([5aa6614](https://github.com/camunda/camunda-platform-helm/commit/5aa6614093a79567e36116793845b1fc87bf8748))
* update patch-updates (patch) ([#6994](https://github.com/camunda/camunda-platform-helm/issues/6994)) ([23d294a](https://github.com/camunda/camunda-platform-helm/commit/23d294a661df5f2ddb9834a92cefa632008ea9fb))
* update patch-updates (patch) ([#7007](https://github.com/camunda/camunda-platform-helm/issues/7007)) ([3b6ae47](https://github.com/camunda/camunda-platform-helm/commit/3b6ae4724dd3d625a574b6c797e5ec408eb56707))

## [13.12.8](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.7...camunda-platform-8.8-13.12.8) (2026-08-24)


### Bug Fixes

* stop exposing credentials in deployment output ([#6796](https://github.com/camunda/camunda-platform-helm/issues/6796)) ([df46015](https://github.com/camunda/camunda-platform-helm/commit/df460152d7606161360becd97e6265be9d26e295))


### Dependencies

* update camunda-platform-images to v8.8.36 ([#6935](https://github.com/camunda/camunda-platform-helm/issues/6935)) ([b3b772a](https://github.com/camunda/camunda-platform-helm/commit/b3b772a5716e94c3ff0c3be80b64ed08df802b8a))
* update minor-updates (minor) ([#6936](https://github.com/camunda/camunda-platform-helm/issues/6936)) ([d9a1bfe](https://github.com/camunda/camunda-platform-helm/commit/d9a1bfe638bc454d75478bd49389ade83291a594))
* update patch-updates (patch) ([#6923](https://github.com/camunda/camunda-platform-helm/issues/6923)) ([c9e6e67](https://github.com/camunda/camunda-platform-helm/commit/c9e6e6774fe84a904e87c249cf31db7c3d690b90))
* update patch-updates (patch) ([#6937](https://github.com/camunda/camunda-platform-helm/issues/6937)) ([91cda07](https://github.com/camunda/camunda-platform-helm/commit/91cda07d924f88447639513a40f6e6622a28a984))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.7.2 ([#6930](https://github.com/camunda/camunda-platform-helm/issues/6930)) ([e9c539c](https://github.com/camunda/camunda-platform-helm/commit/e9c539c30c1d4d4affdccb4ccae953a990364b54))

## [13.12.7](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.6...camunda-platform-8.8-13.12.7) (2026-08-19)


### Dependencies

* update camunda-platform-digests ([#6882](https://github.com/camunda/camunda-platform-helm/issues/6882)) ([2040652](https://github.com/camunda/camunda-platform-helm/commit/204065268bb6d0618e980157724dd986d339c896))
* update camunda-platform-images (patch) ([#6875](https://github.com/camunda/camunda-platform-helm/issues/6875)) ([f3d2215](https://github.com/camunda/camunda-platform-helm/commit/f3d22153b8e95e3349f02a2eb287f3dfb6c39f5a))
* update camunda-platform-images (patch) ([#6888](https://github.com/camunda/camunda-platform-helm/issues/6888)) ([6a398cf](https://github.com/camunda/camunda-platform-helm/commit/6a398cfced854d4fb29f9860347cd90a0d6a30aa))

## [13.12.6](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.5...camunda-platform-8.8-13.12.6) (2026-08-14)


### Bug Fixes

* document defaultRoles.admin.clients in orchestration values schema [ready] ([#6560](https://github.com/camunda/camunda-platform-helm/issues/6560)) ([2e51819](https://github.com/camunda/camunda-platform-helm/commit/2e51819fe3ace0f9a2ea8ae3fb6ecfaa0eb997b0))


### Dependencies

* update camunda-platform-images (patch) ([#6865](https://github.com/camunda/camunda-platform-helm/issues/6865)) ([0a2c6d3](https://github.com/camunda/camunda-platform-helm/commit/0a2c6d3d3538c3008d3c57925e1b2f1100373adc))
* update camunda/console docker tag to v8.8.138 ([#6818](https://github.com/camunda/camunda-platform-helm/issues/6818)) ([06bfcf9](https://github.com/camunda/camunda-platform-helm/commit/06bfcf96ae65fc5558a718dd6152deff69b8e637))
* update camunda/console docker tag to v8.8.139 ([#6867](https://github.com/camunda/camunda-platform-helm/issues/6867)) ([41e27dc](https://github.com/camunda/camunda-platform-helm/commit/41e27dca3181908a4e4530049c837fdfbaacbbdb))
* update patch-updates (patch) ([#6814](https://github.com/camunda/camunda-platform-helm/issues/6814)) ([597c3d0](https://github.com/camunda/camunda-platform-helm/commit/597c3d0c5d545c61b763ec2f73437e514b92063c))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.20 ([#6852](https://github.com/camunda/camunda-platform-helm/issues/6852)) ([46e0807](https://github.com/camunda/camunda-platform-helm/commit/46e080702e140cecf581113906f8e58d69b36686))

## [13.12.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.4...camunda-platform-8.8-13.12.5) (2026-08-05)


### Bug Fixes

* only use document store configuration where required ([#6724](https://github.com/camunda/camunda-platform-helm/issues/6724)) ([7f3bc57](https://github.com/camunda/camunda-platform-helm/commit/7f3bc5765dd4daa0329be92283075bb33ca1267f))
* remove publishNotReadyAddresses from orchestration client-facing service ([#6731](https://github.com/camunda/camunda-platform-helm/issues/6731)) ([d3cf11d](https://github.com/camunda/camunda-platform-helm/commit/d3cf11d114f897ed471903f4191d0851237d070f))


### Dependencies

* update camunda-platform-digests ([#6794](https://github.com/camunda/camunda-platform-helm/issues/6794)) ([6638138](https://github.com/camunda/camunda-platform-helm/commit/6638138359e25c035d8fbe9213f709d40fce5edd))
* update camunda-platform-images (patch) ([#6744](https://github.com/camunda/camunda-platform-helm/issues/6744)) ([23a3e0a](https://github.com/camunda/camunda-platform-helm/commit/23a3e0a18db3f6a8ed22006fb260c69da5585479))
* update camunda-platform-images (patch) ([#6765](https://github.com/camunda/camunda-platform-helm/issues/6765)) ([1626564](https://github.com/camunda/camunda-platform-helm/commit/1626564b81dd7a89d37e16ae6818a5c9c4ed1ea8))
* update camunda-platform-images (patch) ([#6786](https://github.com/camunda/camunda-platform-helm/issues/6786)) ([d81c52b](https://github.com/camunda/camunda-platform-helm/commit/d81c52b2ac91f85f8d99816af220c12cff521baa))
* update camunda-platform-images (patch) ([#6799](https://github.com/camunda/camunda-platform-helm/issues/6799)) ([b0b006b](https://github.com/camunda/camunda-platform-helm/commit/b0b006be9f9eb9d6680244bee4ab8cdffed56a05))
* update patch-updates (patch) ([#6753](https://github.com/camunda/camunda-platform-helm/issues/6753)) ([077511c](https://github.com/camunda/camunda-platform-helm/commit/077511c5ab6d3c1b5ec34266cafbfca604332d94))

## [13.12.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.3...camunda-platform-8.8-13.12.4) (2026-07-30)


### Bug Fixes

* normalize orchestration internal REST URL when contextPath is root ([#6679](https://github.com/camunda/camunda-platform-helm/issues/6679)) ([a462489](https://github.com/camunda/camunda-platform-helm/commit/a462489877aedf4636c74c2a547f179aba560ff7))


### Dependencies

* update camunda-platform-digests ([#6713](https://github.com/camunda/camunda-platform-helm/issues/6713)) ([2219961](https://github.com/camunda/camunda-platform-helm/commit/221996188bf63178b7d9886cc885938fa9bc7291))
* update camunda-platform-images to v8.8.33 ([#6717](https://github.com/camunda/camunda-platform-helm/issues/6717)) ([75a5102](https://github.com/camunda/camunda-platform-helm/commit/75a5102a78996706bfd8ff653c9a215e2aa4a454))
* update patch-updates (patch) ([#6682](https://github.com/camunda/camunda-platform-helm/issues/6682)) ([759f232](https://github.com/camunda/camunda-platform-helm/commit/759f23228c3547d221c70d3da8981660165e7041))
* update patch-updates (patch) ([#6720](https://github.com/camunda/camunda-platform-helm/issues/6720)) ([7a6f547](https://github.com/camunda/camunda-platform-helm/commit/7a6f547c8e9dc9c3c8b041b4ba5395893ce8aeee))

## [13.12.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.2...camunda-platform-8.8-13.12.3) (2026-07-23)


### Bug Fixes

* allow Web Modeler and Console with external management Identity ([#6583](https://github.com/camunda/camunda-platform-helm/issues/6583)) ([0054251](https://github.com/camunda/camunda-platform-helm/commit/00542517d2af39af66997eae9836a3f00887e2f4))
* decouple requestBodySize from Zeebe maxMessageSize ([#6628](https://github.com/camunda/camunda-platform-helm/issues/6628)) ([7193ef6](https://github.com/camunda/camunda-platform-helm/commit/7193ef6c415587f1c97586d2274db385d042be31))
* exclude operate and tasklist profiles when noSecondaryStorage is enabled ([#6579](https://github.com/camunda/camunda-platform-helm/issues/6579)) ([e44be8b](https://github.com/camunda/camunda-platform-helm/commit/e44be8b322f7f837ce1faa55d864043a5b69b8e7))
* respect explicit empty global.identity.keycloak.contextPath ([#6577](https://github.com/camunda/camunda-platform-helm/issues/6577)) ([d75be11](https://github.com/camunda/camunda-platform-helm/commit/d75be1136c945b0598abfe8d588242e1fb8b5238))
* revert vendor-ee/postgresql tag back to -r14 ([#6632](https://github.com/camunda/camunda-platform-helm/issues/6632)) ([2ac9425](https://github.com/camunda/camunda-platform-helm/commit/2ac942546be562d0712761a70fd3ab3f14375440))
* revert vendor-ee/postgresql to -r2 to restore amd64 image pulls ([#6622](https://github.com/camunda/camunda-platform-helm/issues/6622)) ([53fecde](https://github.com/camunda/camunda-platform-helm/commit/53fecded663c0473771bfba6ee5cfb28a93ada0b))


### Documentation

* clarify configMap describes the mounted ConfigMap volume settings, not config content ([#6604](https://github.com/camunda/camunda-platform-helm/issues/6604)) ([5713ac4](https://github.com/camunda/camunda-platform-helm/commit/5713ac44724416a3703d3114e728b871c5ce6bf9))
* clarify irsa.enabled disables static credential injection for IRSA and Pod Identity [ready] ([#6519](https://github.com/camunda/camunda-platform-helm/issues/6519)) ([5dc663a](https://github.com/camunda/camunda-platform-helm/commit/5dc663abda080863fd743e290e14f7619acccca0))
* remove unsupported none auth method from orchestration and connectors values ([#6597](https://github.com/camunda/camunda-platform-helm/issues/6597)) ([f288012](https://github.com/camunda/camunda-platform-helm/commit/f2880128253437f3e8337e1474a0b9ac335ab731))
* signpost deploy-camunda config surface for external users ([#6564](https://github.com/camunda/camunda-platform-helm/issues/6564)) ([9d850bc](https://github.com/camunda/camunda-platform-helm/commit/9d850bc0ee25d5aebfcebf4685f5ec190a0e50f8))


### Dependencies

* update camunda-platform-digests ([#6494](https://github.com/camunda/camunda-platform-helm/issues/6494)) ([2e2fba5](https://github.com/camunda/camunda-platform-helm/commit/2e2fba55fc3bca97c9114fecf49df8d78e6a67a3))
* update camunda-platform-images (patch) ([#6547](https://github.com/camunda/camunda-platform-helm/issues/6547)) ([ff84e7c](https://github.com/camunda/camunda-platform-helm/commit/ff84e7c5c8f09cf7df9c07e970f4642805eaeb75))
* update camunda-platform-images (patch) ([#6666](https://github.com/camunda/camunda-platform-helm/issues/6666)) ([aa1ea36](https://github.com/camunda/camunda-platform-helm/commit/aa1ea36df957686ecb2b9cfffa5a85b93fbe1325))
* update camunda/optimize docker tag to v8.8.32 ([#6667](https://github.com/camunda/camunda-platform-helm/issues/6667)) ([646bfb1](https://github.com/camunda/camunda-platform-helm/commit/646bfb18e35e6052d9804b7fe746e8ceaacad1d6))
* update minor-updates (minor) ([#6574](https://github.com/camunda/camunda-platform-helm/issues/6574)) ([3c346fd](https://github.com/camunda/camunda-platform-helm/commit/3c346fd1e6ffa130edae21b3e814c4202beed63d))
* update module golang.org/x/crypto to v0.52.0 [security] ([#6538](https://github.com/camunda/camunda-platform-helm/issues/6538)) ([619ea17](https://github.com/camunda/camunda-platform-helm/commit/619ea17cf0b69ba9bc5eedcf15d9cc9c7b771266))
* update patch-updates (patch) ([#6575](https://github.com/camunda/camunda-platform-helm/issues/6575)) ([ba9b3e6](https://github.com/camunda/camunda-platform-helm/commit/ba9b3e6b07eb7a754bc47636d8033cbcfb8b0ab0))
* update patch-updates (patch) ([#6625](https://github.com/camunda/camunda-platform-helm/issues/6625)) ([e673379](https://github.com/camunda/camunda-platform-helm/commit/e673379119693e926e0f8e35ec9816690f5a2c40))

## [13.12.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.1...camunda-platform-8.8-13.12.2) (2026-07-08)


### Bug Fixes

* fail clearly when an image override has an empty tag and no digest ([#6462](https://github.com/camunda/camunda-platform-helm/issues/6462)) ([3fdbe6e](https://github.com/camunda/camunda-platform-helm/commit/3fdbe6eee6541121329b2cb03d848963ffeaa143))
* surface deprecation warnings on the gitops render path ([#6530](https://github.com/camunda/camunda-platform-helm/issues/6530)) ([7dd8905](https://github.com/camunda/camunda-platform-helm/commit/7dd89052c300a0c5146f0cc6f49b69a8be810271))


### Dependencies

* update camunda-platform-images (patch) ([#6515](https://github.com/camunda/camunda-platform-helm/issues/6515)) ([6de8336](https://github.com/camunda/camunda-platform-helm/commit/6de8336137e7098e7e0c82d7ee3d70f757691785))
* update camunda-platform-images (patch) ([#6527](https://github.com/camunda/camunda-platform-helm/issues/6527)) ([8eaa968](https://github.com/camunda/camunda-platform-helm/commit/8eaa968cb3a587644edaf9e600915a71d147f9c4))
* update minor-updates (minor) ([#6471](https://github.com/camunda/camunda-platform-helm/issues/6471)) ([7ca27f1](https://github.com/camunda/camunda-platform-helm/commit/7ca27f1eb2ae094af80d6e9189d4f163d5fc03d5))
* update module golang.org/x/net to v0.55.0 [security] ([#6504](https://github.com/camunda/camunda-platform-helm/issues/6504)) ([0014dfb](https://github.com/camunda/camunda-platform-helm/commit/0014dfbf7757e665ccaaf6049d8811e94a8b75be))
* update registry.camunda.cloud/keycloak-ee/keycloak docker tag to v26.6.4 ([#6502](https://github.com/camunda/camunda-platform-helm/issues/6502)) ([a58c147](https://github.com/camunda/camunda-platform-helm/commit/a58c147cc7caffea0c4237f0ce30b5489fcdbab6))

## [13.12.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.12.0...camunda-platform-8.8-13.12.1) (2026-07-02)


### Bug Fixes

* repair failing scheduled workflows for docs links, lychee, and values-latest ([#6492](https://github.com/camunda/camunda-platform-helm/issues/6492)) ([721fbc8](https://github.com/camunda/camunda-platform-helm/commit/721fbc88a0e792d511a29f0fe0ee16b885cce0a7))


### Dependencies

* update camunda-platform-images (patch) ([#6481](https://github.com/camunda/camunda-platform-helm/issues/6481)) ([cd112dc](https://github.com/camunda/camunda-platform-helm/commit/cd112dca1a8ac03beff048b1d6af12e7311f3458))
* update camunda-platform-images to v8.8.30 ([#6497](https://github.com/camunda/camunda-platform-helm/issues/6497)) ([7bc1ad9](https://github.com/camunda/camunda-platform-helm/commit/7bc1ad93d9aa9c291956cf6887f7e50bd4fb2d75))
* update registry.camunda.cloud/vendor-ee/elasticsearch docker tag to v8.19.18 ([#6491](https://github.com/camunda/camunda-platform-helm/issues/6491)) ([9f68888](https://github.com/camunda/camunda-platform-helm/commit/9f6888876b8203cf9eb4bc553055116874f4af22))

## [13.12.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.11.1...camunda-platform-8.8-13.12.0) (2026-06-26)


### Features

* **renovate:** source vendor-ee Bitnami images from the published datasource ([#6435](https://github.com/camunda/camunda-platform-helm/issues/6435)) ([9c57a9d](https://github.com/camunda/camunda-platform-helm/commit/9c57a9d6ccd87efd4b59faf3a5970c29b9ad6531))


### Bug Fixes

* **8.8:** back Web Modeler restapi /tmp with a per-pod ephemeral volume ([#6408](https://github.com/camunda/camunda-platform-helm/issues/6408)) ([355cd90](https://github.com/camunda/camunda-platform-helm/commit/355cd902bb4487ca5cf1b93b214cf58022b634b0))
* **8.8:** render es: connection in Optimize configmap for OpenSearch scenarios ([#5991](https://github.com/camunda/camunda-platform-helm/issues/5991)) ([580d530](https://github.com/camunda/camunda-platform-helm/commit/580d5309577eac5a2594a2da99d299744396440d))
* **schema:** cover keys shipped by default values.yaml across 8.8/8.9/8.10 ([#6402](https://github.com/camunda/camunda-platform-helm/issues/6402)) ([e7091f2](https://github.com/camunda/camunda-platform-helm/commit/e7091f272484711d426d0d1bb86713fe833dfc0a))


### Documentation

* **8.8:** fix [@param](https://github.com/param) deprecation notices to reference specific sub-keys ([#6417](https://github.com/camunda/camunda-platform-helm/issues/6417)) ([1035940](https://github.com/camunda/camunda-platform-helm/commit/1035940df48be901f533251b42d35f264d73afc1))


### Dependencies

* update camunda-platform-images (patch) ([#6389](https://github.com/camunda/camunda-platform-helm/issues/6389)) ([040152b](https://github.com/camunda/camunda-platform-helm/commit/040152b82eee17ff26140e56bee8a2217d97b975))
* update camunda-platform-images (patch) ([#6437](https://github.com/camunda/camunda-platform-helm/issues/6437)) ([49c6fa5](https://github.com/camunda/camunda-platform-helm/commit/49c6fa53a8d7bc57e951a01f0489f876a2c06dda))
* update camunda-platform-images (patch) ([#6452](https://github.com/camunda/camunda-platform-helm/issues/6452)) ([13e1e50](https://github.com/camunda/camunda-platform-helm/commit/13e1e502a3e3bf161746742aa1e2cde9971d52f9))
* update camunda-platform-images (patch) ([#6456](https://github.com/camunda/camunda-platform-helm/issues/6456)) ([82415fc](https://github.com/camunda/camunda-platform-helm/commit/82415fc4adbc993f013982a31cc58de623fc00af))
* update patch-updates (patch) ([#6404](https://github.com/camunda/camunda-platform-helm/issues/6404)) ([fc3b54b](https://github.com/camunda/camunda-platform-helm/commit/fc3b54bfcac9c3ce2fc935dccbb4454f571149cc))

## [13.11.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.11.0...camunda-platform-8.8-13.11.1) (2026-06-17)


### Documentation

* **version-matrix:** fix and version Bitnami Enterprise guide URL ([#6216](https://github.com/camunda/camunda-platform-helm/issues/6216)) ([c7b738f](https://github.com/camunda/camunda-platform-helm/commit/c7b738fcd3b91d875a2907970d5a382e489a2806))

## [13.11.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.10.2...camunda-platform-8.8-13.11.0) (2026-06-12)


### Features

* **8.8:** backport global.tls.caBundle CA-trust support ([#6366](https://github.com/camunda/camunda-platform-helm/issues/6366)) ([bbc7f2b](https://github.com/camunda/camunda-platform-helm/commit/bbc7f2b228c6da6c8f19ae2d9af4c0ca14330084))
* configurable resources for migration identity wait-for-orchestration init container ([#6363](https://github.com/camunda/camunda-platform-helm/issues/6363)) ([2954bf9](https://github.com/camunda/camunda-platform-helm/commit/2954bf98341c1558072a8289ec88851bb90bfa86))


### Dependencies

* update camunda-platform-images (patch) ([#6367](https://github.com/camunda/camunda-platform-helm/issues/6367)) ([0973851](https://github.com/camunda/camunda-platform-helm/commit/0973851ba691c0d87f2fc0c0d49caac47dacf667))
* update patch-updates (patch) ([#6369](https://github.com/camunda/camunda-platform-helm/issues/6369)) ([d174237](https://github.com/camunda/camunda-platform-helm/commit/d174237c317a8c9ebf2cd8f79e39ece8c8f1536d))

## [13.10.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.10.1...camunda-platform-8.8-13.10.2) (2026-06-11)


### Bug Fixes

* support Orchestration gRPC TLS endpoints ([#6280](https://github.com/camunda/camunda-platform-helm/issues/6280)) ([faa57dd](https://github.com/camunda/camunda-platform-helm/commit/faa57dd935ddc382655a52f52a4fba790db1dcc0))


### Dependencies

* update camunda-platform-images (patch) ([#6154](https://github.com/camunda/camunda-platform-helm/issues/6154)) ([2598594](https://github.com/camunda/camunda-platform-helm/commit/2598594cff5b3936e3f4478c679d4f8b4087235a))
* update minor-updates (minor) ([#6112](https://github.com/camunda/camunda-platform-helm/issues/6112)) ([02a27f3](https://github.com/camunda/camunda-platform-helm/commit/02a27f3da084312a971cdeac3699a661d28071c8))
* update patch-updates (patch) ([#6289](https://github.com/camunda/camunda-platform-helm/issues/6289)) ([2164f17](https://github.com/camunda/camunda-platform-helm/commit/2164f176bc967536bb9c9b1f279d9201f0711f50))

## [13.10.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.10.0...camunda-platform-8.8-13.10.1) (2026-06-03)


### Bug Fixes

* **8.8,8.9,8.10:** allow Recreate strategy for Web Modeler persistence ([#6014](https://github.com/camunda/camunda-platform-helm/issues/6014)) ([2ef2760](https://github.com/camunda/camunda-platform-helm/commit/2ef27600438e33e23552be8152399d3a7bd53307))
* align upload size with Zeebe message limits ([#6279](https://github.com/camunda/camunda-platform-helm/issues/6279)) ([f61f37c](https://github.com/camunda/camunda-platform-helm/commit/f61f37c7cecdb073d4330a6a15f0c57fec0f1f78))


### Dependencies

* update patch-updates (patch) ([#5837](https://github.com/camunda/camunda-platform-helm/issues/5837)) ([baee40a](https://github.com/camunda/camunda-platform-helm/commit/baee40afccd73d91a8943f2723017ee80116bc41))
* update patch-updates (patch) ([#6274](https://github.com/camunda/camunda-platform-helm/issues/6274)) ([2aeb314](https://github.com/camunda/camunda-platform-helm/commit/2aeb314a1e12828c25f47cf23141d1272b96852a))


### Refactors

* **8.10:** drop bundled Bitnami subcharts ([#6146](https://github.com/camunda/camunda-platform-helm/issues/6146)) ([4374cff](https://github.com/camunda/camunda-platform-helm/commit/4374cff37d2e3b7cfaa2e661b0893705e5fbc14e))

## [13.10.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.9.1...camunda-platform-8.8-13.10.0) (2026-05-27)


### Features

* **8.8:** add orchestration.hostNetwork value ([#6247](https://github.com/camunda/camunda-platform-helm/issues/6247)) ([076856d](https://github.com/camunda/camunda-platform-helm/commit/076856dfc32c286c12d789cd78ee64a25fe719bd))

## [13.9.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.9.0...camunda-platform-8.8-13.9.1) (2026-05-22)


### Bug Fixes

* **ci:** remove $FLOW suffix from opensearch-embedded index prefixes in 8.8/8.9/8.10 ([#6179](https://github.com/camunda/camunda-platform-helm/issues/6179)) ([ef9c97c](https://github.com/camunda/camunda-platform-helm/commit/ef9c97c05d51a458f24d00eccd402b8c2adfba7a))
* hard-coded resources and limits in migration jobs ([#6031](https://github.com/camunda/camunda-platform-helm/issues/6031)) ([f9bd57f](https://github.com/camunda/camunda-platform-helm/commit/f9bd57fae391576c066afa57b78ea8ea8bd06d9d))
* **test:** drop --force from helm upgrade and remove obsolete sts pre-deletes for issue 4767 ([#6021](https://github.com/camunda/camunda-platform-helm/issues/6021)) ([5853230](https://github.com/camunda/camunda-platform-helm/commit/58532308f8b1b51fba0fe7139c1dd88a24be56cc))


### Dependencies

* update hashicorp/vault-action action to v4 ([#6176](https://github.com/camunda/camunda-platform-helm/issues/6176)) ([5c4f611](https://github.com/camunda/camunda-platform-helm/commit/5c4f611acff4d3bcdea89ae8e6e5706078fb06fb))
* update module github.com/jackc/pgx/v5 to v5.9.2 [security] ([#5843](https://github.com/camunda/camunda-platform-helm/issues/5843)) ([b37bb34](https://github.com/camunda/camunda-platform-helm/commit/b37bb34c7b90ed6187598c92f6a0069801a810dc))

## [13.9.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.8.0...camunda-platform-8.8-13.9.0) (2026-05-20)


### Features

* explicit lifecycle fixtures in ci-test-config.yaml ([#6103](https://github.com/camunda/camunda-platform-helm/issues/6103)) ([027f327](https://github.com/camunda/camunda-platform-helm/commit/027f327aae50a2e968912efe939153f59fab6991))


### Bug Fixes

* **8.8:** add missing kcor backward-compat scenario to ci-test-config ([#6142](https://github.com/camunda/camunda-platform-helm/issues/6142)) ([9353b08](https://github.com/camunda/camunda-platform-helm/commit/9353b08a14378ae511c47dcb37567e7b89cd20a1))
* **8.8:** align OpenSearch index prefixes and use deterministic suffix for upgrade compatibility ([#6160](https://github.com/camunda/camunda-platform-helm/issues/6160)) ([1785868](https://github.com/camunda/camunda-platform-helm/commit/178586837301ace50e01169c19cf31640195ebd3))
* **8.8:** remove duplicate Optimize env vars in OpenSearch CI values ([#6011](https://github.com/camunda/camunda-platform-helm/issues/6011)) ([b4d4922](https://github.com/camunda/camunda-platform-helm/commit/b4d492210ecb22f2b19ccd486cfa88e063b9e0eb))
* **ci:** add OIDC mapping rule to grant demo OC Identity admin access in 8.8 keycloak scenarios ([#6092](https://github.com/camunda/camunda-platform-helm/issues/6092)) ([0adf779](https://github.com/camunda/camunda-platform-helm/commit/0adf779e40d009b26f4d3eed2bfb755c6cf203ad))
* **ci:** apply SNAPSHOT image tags to 8.8 OpenSearch QA scenarios ([#6097](https://github.com/camunda/camunda-platform-helm/issues/6097)) ([65ad7a4](https://github.com/camunda/camunda-platform-helm/commit/65ad7a4dc14d65b1be6d54ee0250c2967a78bc5b))
* **ci:** use hardcoded Keycloak client IDs in 8.8 elasticsearch mapping rules ([#6134](https://github.com/camunda/camunda-platform-helm/issues/6134)) ([89d1ad3](https://github.com/camunda/camunda-platform-helm/commit/89d1ad35a762fa8339772ff03e891aa468064011))
* **integration:** add security mapping rules to 8.8 elasticsearch.yaml for upgrade path ([#6129](https://github.com/camunda/camunda-platform-helm/issues/6129)) ([6548f3e](https://github.com/camunda/camunda-platform-helm/commit/6548f3ee4c576bd16deef7b5ecee1bf0894d59f6))
* normalize trailing whitespace in golden file writer ([#6159](https://github.com/camunda/camunda-platform-helm/issues/6159)) ([e3ab8f5](https://github.com/camunda/camunda-platform-helm/commit/e3ab8f555626bfc00b1f9ff6f98999148ffc2b3e))
* test Helm 3 or 4 and use helm v4 for dev ([#5918](https://github.com/camunda/camunda-platform-helm/issues/5918)) ([8ddffec](https://github.com/camunda/camunda-platform-helm/commit/8ddffec8afa14e000b63f7d4033d3fc72e095d6c))


### Dependencies

* update camunda-platform-images (patch) ([#6102](https://github.com/camunda/camunda-platform-helm/issues/6102)) ([75a61d9](https://github.com/camunda/camunda-platform-helm/commit/75a61d9f863aff8ac4ddb27189681aa6e13f1dc6))
* update module github.com/gruntwork-io/terratest to v1 ([#6157](https://github.com/camunda/camunda-platform-helm/issues/6157)) ([eaf63e7](https://github.com/camunda/camunda-platform-helm/commit/eaf63e750cd23490b8b0cc1dc01b4ffcf41d2be5))

## [13.8.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.7.2...camunda-platform-8.8-13.8.0) (2026-05-06)


### Features

* add companion chart deployment support to deploy-camunda ([#5979](https://github.com/camunda/camunda-platform-helm/issues/5979)) ([b52f467](https://github.com/camunda/camunda-platform-helm/commit/b52f467af948aa1ed685646a8b91d6d2f9349110))
* add elasticsearch-self-signed-upgrade scenario for 8.7-&gt;8.8 TLS upgrade testing ([#5974](https://github.com/camunda/camunda-platform-helm/issues/5974)) ([77145ba](https://github.com/camunda/camunda-platform-helm/commit/77145ba9550f65fc57044e4cef6e09e2cef5d1b9))


### Bug Fixes

* add missing properties and annotations to values.schema.json ([#5938](https://github.com/camunda/camunda-platform-helm/issues/5938)) ([6c39f8a](https://github.com/camunda/camunda-platform-helm/commit/6c39f8a12b3ea3ead768674b4d09bdbff388d411))
* **ci:** extend nightly matrix coverage for missing platform/flow combinations ([#6064](https://github.com/camunda/camunda-platform-helm/issues/6064)) ([05e1f6d](https://github.com/camunda/camunda-platform-helm/commit/05e1f6d2fe50c9409970cfbcb35faaefe83c7656))
* migration-data-job volume mount to /tmp ([#5978](https://github.com/camunda/camunda-platform-helm/issues/5978)) ([2df0549](https://github.com/camunda/camunda-platform-helm/commit/2df0549e53a6d4377341ee994c3b75437b3c4c94))
* resolve SM nightly upgrade scenario failures for groups 2-4 ([#5984](https://github.com/camunda/camunda-platform-helm/issues/5984)) ([1b1e8e4](https://github.com/camunda/camunda-platform-helm/commit/1b1e8e44f49c5c247239c5a3e2d2bbf98c2273e3))
* set service account on orchestration migration jobs ([#5973](https://github.com/camunda/camunda-platform-helm/issues/5973)) ([8bef9d0](https://github.com/camunda/camunda-platform-helm/commit/8bef9d050b2fef22f5fac4fb7c1359bf87bd61eb))
* support extraVolumeMounts and extraVolumes for migration jobs ([#6059](https://github.com/camunda/camunda-platform-helm/issues/6059)) ([999fa18](https://github.com/camunda/camunda-platform-helm/commit/999fa18c2cbed3f36f790f6a982f8d4f9110e38d))

## [13.7.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.7.1...camunda-platform-8.8-13.7.2) (2026-04-22)


### Documentation

* add commented example for orchestration.security.initialization.authorizations ([#5840](https://github.com/camunda/camunda-platform-helm/issues/5840)) ([56633ff](https://github.com/camunda/camunda-platform-helm/commit/56633ff6aa8c6896d780292701dde07391d99f84))


### Dependencies

* update camunda-platform-digests ([#5871](https://github.com/camunda/camunda-platform-helm/issues/5871)) ([91918a7](https://github.com/camunda/camunda-platform-helm/commit/91918a75eca5051b294be4746de1a57546881845))
* update camunda-platform-digests ([#5872](https://github.com/camunda/camunda-platform-helm/issues/5872)) ([0602159](https://github.com/camunda/camunda-platform-helm/commit/06021594f556e88098342fada95d9fd1b01a1e72))
* update camunda-platform-digests ([#5900](https://github.com/camunda/camunda-platform-helm/issues/5900)) ([a803537](https://github.com/camunda/camunda-platform-helm/commit/a803537caeccc37bc5c0f0ae02d871f47cdda688))
* update camunda-platform-digests ([#5902](https://github.com/camunda/camunda-platform-helm/issues/5902)) ([52108ed](https://github.com/camunda/camunda-platform-helm/commit/52108edc212e1f1654d3e92eabf968f991c3249d))
* update camunda-platform-images (patch) ([#5901](https://github.com/camunda/camunda-platform-helm/issues/5901)) ([5ae870b](https://github.com/camunda/camunda-platform-helm/commit/5ae870b4c47c9688e503e08701111326f279540c))
* update camunda/camunda docker tag to v8.8.23 ([#5909](https://github.com/camunda/camunda-platform-helm/issues/5909)) ([269437b](https://github.com/camunda/camunda-platform-helm/commit/269437bfc97419346f2fbace7e7a8f20806e9aa8))
* update camunda/identity docker tag to v8.8.11 ([#5851](https://github.com/camunda/camunda-platform-helm/issues/5851)) ([435fdcb](https://github.com/camunda/camunda-platform-helm/commit/435fdcb5e08a1394004ba04b9bb60d8a46c8dbe2))
* update module github.com/moby/spdystream to v0.5.1 [security] ([#5842](https://github.com/camunda/camunda-platform-helm/issues/5842)) ([7f9533c](https://github.com/camunda/camunda-platform-helm/commit/7f9533c434223464ac1da6c34240c71fe6cea8e5))


### Refactors

* remove integration tests ([#5540](https://github.com/camunda/camunda-platform-helm/issues/5540)) ([8389340](https://github.com/camunda/camunda-platform-helm/commit/8389340f13038f60f80b77bc8e53b4b6a43374f2))

## [13.7.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.7.0...camunda-platform-8.8-13.7.1) (2026-04-16)


### Bug Fixes

* retrieve github app credentials from vault ([#5672](https://github.com/camunda/camunda-platform-helm/issues/5672)) ([ae52ab4](https://github.com/camunda/camunda-platform-helm/commit/ae52ab42cf2eb961893a3b9eb9b369943b5d0c73))
* use internal cluster url for connectors in console release info ([#5767](https://github.com/camunda/camunda-platform-helm/issues/5767)) ([aaf5ba9](https://github.com/camunda/camunda-platform-helm/commit/aaf5ba9443fbf738a0ac254f2cab1ffa6a35a2ca))


### Dependencies

* update camunda-platform-digests ([#5705](https://github.com/camunda/camunda-platform-helm/issues/5705)) ([d31979a](https://github.com/camunda/camunda-platform-helm/commit/d31979a25037b73ac9f1de1cd371372d6409df78))
* update camunda-platform-digests ([#5782](https://github.com/camunda/camunda-platform-helm/issues/5782)) ([f20e3cd](https://github.com/camunda/camunda-platform-helm/commit/f20e3cd64d16d0ef5fc4231dfd91b4592f64e603))
* update camunda-platform-digests ([#5798](https://github.com/camunda/camunda-platform-helm/issues/5798)) ([d614831](https://github.com/camunda/camunda-platform-helm/commit/d614831feb8eb7b0571abd0385befc43b7ec937c))
* update camunda-platform-digests ([#5802](https://github.com/camunda/camunda-platform-helm/issues/5802)) ([f0394ca](https://github.com/camunda/camunda-platform-helm/commit/f0394ca536a2efd7dabb56abdebf9e2d3922b2c0))
* update camunda-platform-digests ([#5804](https://github.com/camunda/camunda-platform-helm/issues/5804)) ([a633eec](https://github.com/camunda/camunda-platform-helm/commit/a633eeca41a4a460961ff3f8ad97b7e96388c1e3))
* update camunda-platform-images (patch) ([#5739](https://github.com/camunda/camunda-platform-helm/issues/5739)) ([b9a99d7](https://github.com/camunda/camunda-platform-helm/commit/b9a99d7ca234f9e69c8354f715e3c0b08eb112c3))
* update minor-updates (minor) ([#5757](https://github.com/camunda/camunda-platform-helm/issues/5757)) ([50fec7b](https://github.com/camunda/camunda-platform-helm/commit/50fec7b381de0f0831f830bd635454da6f362fcd))
* update module github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs to v1.65.0 [security] ([#5720](https://github.com/camunda/camunda-platform-helm/issues/5720)) ([c53bc9b](https://github.com/camunda/camunda-platform-helm/commit/c53bc9bda53b668ae1bfaca577ec1d7914d9fa6f))
* update module github.com/aws/aws-sdk-go-v2/service/lambda to v1.88.5 [security] ([#5721](https://github.com/camunda/camunda-platform-helm/issues/5721)) ([b9dd70c](https://github.com/camunda/camunda-platform-helm/commit/b9dd70c346e78f5f23493435026757a4a6c57274))
* update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.3 [security] ([#5722](https://github.com/camunda/camunda-platform-helm/issues/5722)) ([87d69be](https://github.com/camunda/camunda-platform-helm/commit/87d69be31469874a55bf5c0b92760aa7aa167abc))
* update patch-updates (patch) ([#5645](https://github.com/camunda/camunda-platform-helm/issues/5645)) ([a7e5165](https://github.com/camunda/camunda-platform-helm/commit/a7e51650ab00b231c748faaa8408a6718a94ce6c))
* update patch-updates (patch) ([#5758](https://github.com/camunda/camunda-platform-helm/issues/5758)) ([64ec2a1](https://github.com/camunda/camunda-platform-helm/commit/64ec2a1f0c44c88a2f19d5432655cc30d27ff632))

## [13.7.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.6.0...camunda-platform-8.8-13.7.0) (2026-04-02)


### Features

* add tpl rendering for global.identity.keycloak.url.host in charts 8.8-8.10 ([#5605](https://github.com/camunda/camunda-platform-helm/issues/5605)) ([f2cb881](https://github.com/camunda/camunda-platform-helm/commit/f2cb881e40ef84333ca646794e4efce79ab67d1b))


### Documentation

* clarify when custom urls take effect ([#5559](https://github.com/camunda/camunda-platform-helm/issues/5559)) ([29d59d7](https://github.com/camunda/camunda-platform-helm/commit/29d59d7222b75d0f6a2a0830c937a60162e30e26))


### Dependencies

* update camunda-platform-digests ([#5614](https://github.com/camunda/camunda-platform-helm/issues/5614)) ([cf79b73](https://github.com/camunda/camunda-platform-helm/commit/cf79b739cd6256a9e6357296ced27bd32ef2725f))
* update camunda-platform-digests ([#5623](https://github.com/camunda/camunda-platform-helm/issues/5623)) ([4507ed6](https://github.com/camunda/camunda-platform-helm/commit/4507ed66fd459bfff0dc7e65d8452e04eb22cc5b))
* update camunda-platform-digests ([#5626](https://github.com/camunda/camunda-platform-helm/issues/5626)) ([326ed77](https://github.com/camunda/camunda-platform-helm/commit/326ed772047fed19a702f612be5c88bae8b14a3a))
* update camunda-platform-digests ([#5633](https://github.com/camunda/camunda-platform-helm/issues/5633)) ([6a54ffd](https://github.com/camunda/camunda-platform-helm/commit/6a54ffdb18983b692eb703406412ab80f18b9525))
* update camunda-platform-images (patch) ([#5634](https://github.com/camunda/camunda-platform-helm/issues/5634)) ([d53ed59](https://github.com/camunda/camunda-platform-helm/commit/d53ed59531b98d08cca5002023607e9947a3993f))

## [13.6.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.5...camunda-platform-8.8-13.6.0) (2026-03-30)


### Features

* add tpl rendering for global identity auth URL values ([#5508](https://github.com/camunda/camunda-platform-helm/issues/5508)) ([4eb3b5c](https://github.com/camunda/camunda-platform-helm/commit/4eb3b5cda6914d7578ffd965772d772a6b52f51d))


### Bug Fixes

* reference bitnami subcharts internally rather than relying on external repositories ([#5565](https://github.com/camunda/camunda-platform-helm/issues/5565)) ([f59f837](https://github.com/camunda/camunda-platform-helm/commit/f59f837d1b901909cde938b281873c12fe947a1c))


### Dependencies

* update camunda-platform-digests ([#5591](https://github.com/camunda/camunda-platform-helm/issues/5591)) ([ef254f0](https://github.com/camunda/camunda-platform-helm/commit/ef254f03085a85683c0cd400c00e84f14373f0a4))
* update camunda-platform-digests ([#5601](https://github.com/camunda/camunda-platform-helm/issues/5601)) ([0d9ce41](https://github.com/camunda/camunda-platform-helm/commit/0d9ce41f9227c6a7e2fdfc7b3cf015575836120d))
* update camunda-platform-images (patch) ([#5592](https://github.com/camunda/camunda-platform-helm/issues/5592)) ([a83b976](https://github.com/camunda/camunda-platform-helm/commit/a83b97661385f0381cd882948ca0ddb65da26de1))
* update camunda-platform-images (patch) ([#5603](https://github.com/camunda/camunda-platform-helm/issues/5603)) ([39fb7e2](https://github.com/camunda/camunda-platform-helm/commit/39fb7e2ae9d3a8cd9c66fa5bc5df674eedc74cfe))
* update patch-updates (patch) ([#5518](https://github.com/camunda/camunda-platform-helm/issues/5518)) ([520fe5b](https://github.com/camunda/camunda-platform-helm/commit/520fe5b5b3d2cfc1e9ae807a989f1f4edda956aa))

## [13.5.5](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.4...camunda-platform-8.8-13.5.5) (2026-03-24)


### Bug Fixes

* restore backward compatibility for 3rd party e2e callers and fix 8.9 documentstore corruption ([#5448](https://github.com/camunda/camunda-platform-helm/issues/5448)) ([22d2574](https://github.com/camunda/camunda-platform-helm/commit/22d2574c03c9b89f8a3ed1ccd0102857c8598b52))


### Documentation

* clarify use of index settings in values.yaml ([#5416](https://github.com/camunda/camunda-platform-helm/issues/5416)) ([21c79b9](https://github.com/camunda/camunda-platform-helm/commit/21c79b9064ac1c39eaf3ec19e040c4e51e93fbe7))


### Dependencies

* update camunda-platform-digests ([#5422](https://github.com/camunda/camunda-platform-helm/issues/5422)) ([b06f93a](https://github.com/camunda/camunda-platform-helm/commit/b06f93a7587d3051f8346067eee80e7ff72b72d4))
* update camunda-platform-digests ([#5430](https://github.com/camunda/camunda-platform-helm/issues/5430)) ([ea5df2f](https://github.com/camunda/camunda-platform-helm/commit/ea5df2f5ab2fb85110bb16a7126b7dcb6d56c09f))
* update camunda-platform-digests ([#5443](https://github.com/camunda/camunda-platform-helm/issues/5443)) ([a1d3952](https://github.com/camunda/camunda-platform-helm/commit/a1d3952d09d0361f79ed684a97b0b936be299397))
* update camunda-platform-digests ([#5461](https://github.com/camunda/camunda-platform-helm/issues/5461)) ([da02003](https://github.com/camunda/camunda-platform-helm/commit/da020037b017d9eb76698b6c2f25aee9f0f6b4b2))
* update camunda-platform-digests ([#5487](https://github.com/camunda/camunda-platform-helm/issues/5487)) ([790fc1c](https://github.com/camunda/camunda-platform-helm/commit/790fc1cd6c75394903df6bc4ce5944a639abcf88))
* update camunda-platform-digests ([#5503](https://github.com/camunda/camunda-platform-helm/issues/5503)) ([6ff7fb7](https://github.com/camunda/camunda-platform-helm/commit/6ff7fb78bb3ba2b3fb7157109cc486e8835b2de9))
* update camunda-platform-images (patch) ([#5449](https://github.com/camunda/camunda-platform-helm/issues/5449)) ([2d7ca81](https://github.com/camunda/camunda-platform-helm/commit/2d7ca81db5ba0f296c395d882015e9633a81b9f2))
* update camunda-platform-images (patch) ([#5466](https://github.com/camunda/camunda-platform-helm/issues/5466)) ([670bfab](https://github.com/camunda/camunda-platform-helm/commit/670bfab446b960ebf85200598e87f82a643c2d47))
* update camunda/camunda docker tag to v8.8.18 ([#5510](https://github.com/camunda/camunda-platform-helm/issues/5510)) ([f448295](https://github.com/camunda/camunda-platform-helm/commit/f448295208f9cbafab8e164ce3febe8b59f2edc6))
* update camunda/camunda docker tag to v8.8.19 ([#5528](https://github.com/camunda/camunda-platform-helm/issues/5528)) ([ef83f33](https://github.com/camunda/camunda-platform-helm/commit/ef83f332f07ea321188208f300c0c8233a71fd7b))
* update camunda/console docker tag to v8.8.123 ([#5424](https://github.com/camunda/camunda-platform-helm/issues/5424)) ([a838a30](https://github.com/camunda/camunda-platform-helm/commit/a838a30e3af19fbd0ae957b9214b4a3a1f3b97c0))
* update camunda/console docker tag to v8.8.124 ([#5432](https://github.com/camunda/camunda-platform-helm/issues/5432)) ([f5db127](https://github.com/camunda/camunda-platform-helm/commit/f5db127d6a81f2d106f53684ac0d38464c24e7bb))
* update camunda/console docker tag to v8.8.128 ([#5488](https://github.com/camunda/camunda-platform-helm/issues/5488)) ([4d50d74](https://github.com/camunda/camunda-platform-helm/commit/4d50d74d10b2766689d32dfbdf26eaf2a0f553cd))
* update camunda/console docker tag to v8.8.129 ([#5492](https://github.com/camunda/camunda-platform-helm/issues/5492)) ([0210062](https://github.com/camunda/camunda-platform-helm/commit/0210062967cd6f6424805591dbbd09f13beccb44))
* update camunda/console docker tag to v8.8.130 ([#5504](https://github.com/camunda/camunda-platform-helm/issues/5504)) ([1d45443](https://github.com/camunda/camunda-platform-helm/commit/1d45443683db77fd25f255fdabb2f5e440d88e32))
* update patch-updates (patch) ([#5470](https://github.com/camunda/camunda-platform-helm/issues/5470)) ([248fb2f](https://github.com/camunda/camunda-platform-helm/commit/248fb2f34fbda3768295d043fbd5c8defff618ad))

## [13.5.4](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.3...camunda-platform-8.8-13.5.4) (2026-03-09)


### Dependencies

* update camunda-platform-digests ([#5335](https://github.com/camunda/camunda-platform-helm/issues/5335)) ([9b16427](https://github.com/camunda/camunda-platform-helm/commit/9b16427f38dd102b068b1e271394d6b9f65f39e9))
* update camunda-platform-images (patch) ([#5336](https://github.com/camunda/camunda-platform-helm/issues/5336)) ([d4c7bd1](https://github.com/camunda/camunda-platform-helm/commit/d4c7bd1f718ae2a8353b1f9b80fb29b1e9bfc1ac))

## [13.5.3](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.2...camunda-platform-8.8-13.5.3) (2026-03-06)


### Bug Fixes

* **documentStore:** allow IRSA AWS usage ([#5026](https://github.com/camunda/camunda-platform-helm/issues/5026)) ([b625076](https://github.com/camunda/camunda-platform-helm/commit/b6250760e1a41f4b477bb1cca408064153482b54))
* gate optimize config in identity templates on optimize.enabled ([#5263](https://github.com/camunda/camunda-platform-helm/issues/5263)) ([e0ef936](https://github.com/camunda/camunda-platform-helm/commit/e0ef93612113074ada290c07324e3bd710691b95))
* make OIDC groups-claim optional in orchestration config ([#5207](https://github.com/camunda/camunda-platform-helm/issues/5207)) ([1efc487](https://github.com/camunda/camunda-platform-helm/commit/1efc487d044be9a2beed075ad7a70a21ccc7bd44))
* move pusher app key to secret and allow explicit configuration ([#5289](https://github.com/camunda/camunda-platform-helm/issues/5289)) ([64a0ed9](https://github.com/camunda/camunda-platform-helm/commit/64a0ed9c2fda2f3e71d83305b5787e138e86bc02))
* **openshift:** when es is disabled, fix templating error of label ([#5020](https://github.com/camunda/camunda-platform-helm/issues/5020)) ([50552d7](https://github.com/camunda/camunda-platform-helm/commit/50552d7ed4f97b9706989a9c89e2956aa5d8fac5))
* prevent invalid YAML when zeebe exporter enabled without camunda… ([#4962](https://github.com/camunda/camunda-platform-helm/issues/4962)) ([65db90a](https://github.com/camunda/camunda-platform-helm/commit/65db90a213f1534841314e9ff9a6e40fed9ee1d2))


### Dependencies

* update camunda-platform-digests ([#5224](https://github.com/camunda/camunda-platform-helm/issues/5224)) ([b48ce94](https://github.com/camunda/camunda-platform-helm/commit/b48ce945aff8ec16f68b243992bb3a0e6507fc60))
* update camunda-platform-digests ([#5233](https://github.com/camunda/camunda-platform-helm/issues/5233)) ([dfb1e0f](https://github.com/camunda/camunda-platform-helm/commit/dfb1e0fcd02dc5b815419ed9d4c3ceee03327cff))
* update camunda-platform-digests ([#5249](https://github.com/camunda/camunda-platform-helm/issues/5249)) ([1e97ff1](https://github.com/camunda/camunda-platform-helm/commit/1e97ff1f66cc6f476860f2adf65fa6d210272f05))
* update camunda-platform-digests ([#5264](https://github.com/camunda/camunda-platform-helm/issues/5264)) ([b8542e9](https://github.com/camunda/camunda-platform-helm/commit/b8542e9819712ab450e538f75bc445998c73a401))
* update camunda-platform-digests ([#5283](https://github.com/camunda/camunda-platform-helm/issues/5283)) ([bb289fe](https://github.com/camunda/camunda-platform-helm/commit/bb289feea80c20b15b9f3c181df3dee2d4836542))
* update camunda-platform-images (patch) ([#5225](https://github.com/camunda/camunda-platform-helm/issues/5225)) ([b72cf31](https://github.com/camunda/camunda-platform-helm/commit/b72cf31da48f181f4dfe8b7248dfb37e97ee1263))
* update camunda-platform-images (patch) ([#5250](https://github.com/camunda/camunda-platform-helm/issues/5250)) ([d4c3c12](https://github.com/camunda/camunda-platform-helm/commit/d4c3c12a55123638377b94aa2f9b30966dfde4a5))
* update camunda-platform-images (patch) ([#5255](https://github.com/camunda/camunda-platform-helm/issues/5255)) ([4e0e5b7](https://github.com/camunda/camunda-platform-helm/commit/4e0e5b7b9ee99c2d8254693284bb6bc2475eb4dd))
* update camunda-platform-images (patch) ([#5265](https://github.com/camunda/camunda-platform-helm/issues/5265)) ([8dafa9f](https://github.com/camunda/camunda-platform-helm/commit/8dafa9f315d8fcd6e75e4268f9d0c15b70fd5e0b))
* update camunda-platform-images (patch) ([#5284](https://github.com/camunda/camunda-platform-helm/issues/5284)) ([d46a9c8](https://github.com/camunda/camunda-platform-helm/commit/d46a9c8293afa477fe5fd491212684bb3cf79e62))
* update camunda/console docker tag to v8.8.110 ([#5235](https://github.com/camunda/camunda-platform-helm/issues/5235)) ([b4f82ce](https://github.com/camunda/camunda-platform-helm/commit/b4f82ce8f448b85951b60536599aa380f4a1aeb0))
* update camunda/console docker tag to v8.8.113 ([#5267](https://github.com/camunda/camunda-platform-helm/issues/5267)) ([e286a30](https://github.com/camunda/camunda-platform-helm/commit/e286a303868cf950d3420c80dddb43603f0bf873))
* update camunda/optimize docker tag to v8.8.7 ([#5291](https://github.com/camunda/camunda-platform-helm/issues/5291)) ([a8b32ac](https://github.com/camunda/camunda-platform-helm/commit/a8b32ac8a91b9ce8066e4c51d38e22881faa2b64))
* update minor-updates (minor) ([#5190](https://github.com/camunda/camunda-platform-helm/issues/5190)) ([23f46cc](https://github.com/camunda/camunda-platform-helm/commit/23f46cce8eb7a2c6d43b7b4dd1d90871183b8a59))
* update module filippo.io/edwards25519 to v1.1.1 [security] ([#5166](https://github.com/camunda/camunda-platform-helm/issues/5166)) ([09f8c4e](https://github.com/camunda/camunda-platform-helm/commit/09f8c4e42beae75abe4ecd00218eb210c0a7498b))
* update patch-updates (patch) ([#5183](https://github.com/camunda/camunda-platform-helm/issues/5183)) ([eef71ff](https://github.com/camunda/camunda-platform-helm/commit/eef71ffec59813cb48930eff516249043d603b79))

## [13.5.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.1...camunda-platform-8.8-13.5.2) (2026-02-26)


### Dependencies

* update camunda/console docker tag to v8.8.104 ([#5189](https://github.com/camunda/camunda-platform-helm/issues/5189)) ([fa1d1b1](https://github.com/camunda/camunda-platform-helm/commit/fa1d1b14503a17f5aa8839c2f78fbc0357a880d6))

## [13.5.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.5.0...camunda-platform-8.8-13.5.1) (2026-02-25)


### Dependencies

* update camunda-platform-images (patch) ([#5182](https://github.com/camunda/camunda-platform-helm/issues/5182)) ([3ba8e07](https://github.com/camunda/camunda-platform-helm/commit/3ba8e07b58a5e1ca9239081bf3ba0e2d6a5a85e3))

## [13.5.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.4.2...camunda-platform-8.8-13.5.0) (2026-02-19)


### Features

* add configuration for initializing authorization in 8.8 ([#5096](https://github.com/camunda/camunda-platform-helm/issues/5096)) ([1d65af1](https://github.com/camunda/camunda-platform-helm/commit/1d65af1c688817b871f729e264ce8b8d73bf34b6))
* add tpl support to podLabels, podAnnotations, and global.ingress.host ([#5064](https://github.com/camunda/camunda-platform-helm/issues/5064)) ([b1d64aa](https://github.com/camunda/camunda-platform-helm/commit/b1d64aaa2a9d633e2b266a2abae9b7b07b0db6b0))
* expose options in values.yaml for helm v4 support ([#4918](https://github.com/camunda/camunda-platform-helm/issues/4918)) ([ec0fb7f](https://github.com/camunda/camunda-platform-helm/commit/ec0fb7f62af76b07b5fb970099781ddb4901ef68))


### Bug Fixes

* add type to headless orchestration cluster service ([#5107](https://github.com/camunda/camunda-platform-helm/issues/5107)) ([5c57502](https://github.com/camunda/camunda-platform-helm/commit/5c5750232ccf29d39bb68b1509d9131603536429))
* normalize authIssuerBackendUrl to prevent double-slash when contextPath is root ([#5114](https://github.com/camunda/camunda-platform-helm/issues/5114)) ([8525c94](https://github.com/camunda/camunda-platform-helm/commit/8525c942bbaf881200bb58aaca20042f305dea07))


### Dependencies

* update camunda-platform-digests ([#5087](https://github.com/camunda/camunda-platform-helm/issues/5087)) ([16b1eb7](https://github.com/camunda/camunda-platform-helm/commit/16b1eb7877fd61a160b76d730e6b60e8f32847b9))
* update camunda-platform-digests ([#5094](https://github.com/camunda/camunda-platform-helm/issues/5094)) ([4f6dc63](https://github.com/camunda/camunda-platform-helm/commit/4f6dc634c9465737d6f286c9f3182174fc4868cf))
* update camunda-platform-digests ([#5106](https://github.com/camunda/camunda-platform-helm/issues/5106)) ([d1cadd3](https://github.com/camunda/camunda-platform-helm/commit/d1cadd3cbb695287c2ffec7c1f43811681cef29d))
* update camunda-platform-digests ([#5110](https://github.com/camunda/camunda-platform-helm/issues/5110)) ([edae209](https://github.com/camunda/camunda-platform-helm/commit/edae2098f5a9e4f3db231db1ca2cb3e15ee3f0e6))
* update camunda-platform-digests ([#5137](https://github.com/camunda/camunda-platform-helm/issues/5137)) ([4b4678f](https://github.com/camunda/camunda-platform-helm/commit/4b4678fc23eeeffc07f94953234da4709a3e9bd1))
* update camunda-platform-images (patch) ([#5125](https://github.com/camunda/camunda-platform-helm/issues/5125)) ([131d2b5](https://github.com/camunda/camunda-platform-helm/commit/131d2b5efc2189a593f466eddee7f15f9400994b))
* update camunda/camunda docker tag to v8.8.12 ([#5138](https://github.com/camunda/camunda-platform-helm/issues/5138)) ([9ed6738](https://github.com/camunda/camunda-platform-helm/commit/9ed6738c1026d350600c4cfe5a52480dc22a4896))
* update camunda/console docker tag to v8.8.90 ([#5089](https://github.com/camunda/camunda-platform-helm/issues/5089)) ([ef783f0](https://github.com/camunda/camunda-platform-helm/commit/ef783f0757ab374bde65957b059c9f3fee59e379))
* update minor-updates (minor) ([#5031](https://github.com/camunda/camunda-platform-helm/issues/5031)) ([8febe72](https://github.com/camunda/camunda-platform-helm/commit/8febe72311516c68444470bd08c9c59fff1db08f))
* update patch-updates (patch) ([#5033](https://github.com/camunda/camunda-platform-helm/issues/5033)) ([246572c](https://github.com/camunda/camunda-platform-helm/commit/246572c06b3508731446b0402aabb8d12b29f512))

## [13.4.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.4.1...camunda-platform-8.8-13.4.2) (2026-02-05)


### Bug Fixes

* support lower helm cli versions by conditionally using toYamlPretty ([#4978](https://github.com/camunda/camunda-platform-helm/issues/4978)) ([c0e1340](https://github.com/camunda/camunda-platform-helm/commit/c0e13407cd1ed6e1d4a3c2980cd3e43f6e1a473b))


### Dependencies

* update camunda-platform-digests ([#5055](https://github.com/camunda/camunda-platform-helm/issues/5055)) ([96301d9](https://github.com/camunda/camunda-platform-helm/commit/96301d9e0b19506e8543af902cebe78bb6f6ac2a))
* update camunda-platform-digests ([#5068](https://github.com/camunda/camunda-platform-helm/issues/5068)) ([32b6f45](https://github.com/camunda/camunda-platform-helm/commit/32b6f453a9fd01b4c5033ce53bb72a3e0e0cbf53))
* update camunda-platform-images (patch) ([#5053](https://github.com/camunda/camunda-platform-helm/issues/5053)) ([586ee9b](https://github.com/camunda/camunda-platform-helm/commit/586ee9b0ccb8414f9b57d474bb440c528719a2f0))
* update camunda-platform-images (patch) ([#5062](https://github.com/camunda/camunda-platform-helm/issues/5062)) ([3c81c8e](https://github.com/camunda/camunda-platform-helm/commit/3c81c8ee602ce924d0446e12ab03efe6440738f7))
* update camunda-platform-images (patch) ([#5081](https://github.com/camunda/camunda-platform-helm/issues/5081)) ([b95a4c6](https://github.com/camunda/camunda-platform-helm/commit/b95a4c660abce02da7f7cf14457a955bfef826fc))

## [13.4.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.4.0...camunda-platform-8.8-13.4.1) (2026-01-16)


### Dependencies

* update camunda-platform-digests ([#5012](https://github.com/camunda/camunda-platform-helm/issues/5012)) ([2bcf375](https://github.com/camunda/camunda-platform-helm/commit/2bcf375cb3005d6d881448e1a14c33299984947e))
* update camunda-platform-images (patch) ([#5027](https://github.com/camunda/camunda-platform-helm/issues/5027)) ([7ed7062](https://github.com/camunda/camunda-platform-helm/commit/7ed70626fc58c627c70ceb65d6e2db9baa6a0d3c))

## [13.4.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.3.2...camunda-platform-8.8-13.4.0) (2026-01-08)


### Features

* enable first user and add additional users with roles in qa scenario ([#4889](https://github.com/camunda/camunda-platform-helm/issues/4889)) ([159b39f](https://github.com/camunda/camunda-platform-helm/commit/159b39fe82262a24a9830e0b687e04f081ef7ffc))


### Bug Fixes

* remove constraint of identity.enabled=false and optimize.enabled=true ([#4910](https://github.com/camunda/camunda-platform-helm/issues/4910)) ([0753d6f](https://github.com/camunda/camunda-platform-helm/commit/0753d6fc58336e9538856c9dd88aca52777a40ac))


### Documentation

* update readme dependency section ([#4960](https://github.com/camunda/camunda-platform-helm/issues/4960)) ([3ddfb86](https://github.com/camunda/camunda-platform-helm/commit/3ddfb860ff8c4355a3ef2c0f2a5f71195f929e40))


### Dependencies

* update camunda-platform-digests ([#4891](https://github.com/camunda/camunda-platform-helm/issues/4891)) ([b51a8f0](https://github.com/camunda/camunda-platform-helm/commit/b51a8f0c8661193b738eb3e99bfeb679c3a92741))
* update camunda-platform-digests ([#4939](https://github.com/camunda/camunda-platform-helm/issues/4939)) ([2a45096](https://github.com/camunda/camunda-platform-helm/commit/2a450962ba4b0cc7ab374a13ac13f65ff64650a6))
* update camunda-platform-digests ([#4941](https://github.com/camunda/camunda-platform-helm/issues/4941)) ([e0be86d](https://github.com/camunda/camunda-platform-helm/commit/e0be86d30985e801c04072b66f45db1fe79af21b))
* update camunda-platform-digests ([#4963](https://github.com/camunda/camunda-platform-helm/issues/4963)) ([e514afd](https://github.com/camunda/camunda-platform-helm/commit/e514afd03d84da86a6dc2a1a2a00fb80d5d235ed))
* update camunda-platform-images (patch) ([#4923](https://github.com/camunda/camunda-platform-helm/issues/4923)) ([94829aa](https://github.com/camunda/camunda-platform-helm/commit/94829aaba5c970f84d0c6ccd01cec67a37d463e9))
* update camunda-platform-images (patch) ([#4946](https://github.com/camunda/camunda-platform-helm/issues/4946)) ([bceb9d1](https://github.com/camunda/camunda-platform-helm/commit/bceb9d13dee52708b4a625ee31e5f282d868fd99))
* update camunda-platform-images (patch) ([#4964](https://github.com/camunda/camunda-platform-helm/issues/4964)) ([9abc71b](https://github.com/camunda/camunda-platform-helm/commit/9abc71bf7b0d88bf340059fb66ebff3fe05d9120))
* update camunda/camunda docker tag to v8.8.9 ([#4952](https://github.com/camunda/camunda-platform-helm/issues/4952)) ([ce88e07](https://github.com/camunda/camunda-platform-helm/commit/ce88e076a2a87092dcddfb5fb4a7fbc44beabd99))
* update camunda/console docker tag to v8.8.70 ([#4928](https://github.com/camunda/camunda-platform-helm/issues/4928)) ([0ff4033](https://github.com/camunda/camunda-platform-helm/commit/0ff4033df8edd1e1926a265f4cb5c6a884c15e03))
* update camunda/identity docker tag to v8.8.6 ([#4945](https://github.com/camunda/camunda-platform-helm/issues/4945)) ([f3f0616](https://github.com/camunda/camunda-platform-helm/commit/f3f0616b26e9cf9ceba8f5c5a3af3e65d5d01489))
* update minor-updates (minor) ([#4929](https://github.com/camunda/camunda-platform-helm/issues/4929)) ([6a63cdc](https://github.com/camunda/camunda-platform-helm/commit/6a63cdc23cdc6d17b7cec3aa8ea55c40eae7d372))
* update patch-updates (patch) ([#4924](https://github.com/camunda/camunda-platform-helm/issues/4924)) ([8814e76](https://github.com/camunda/camunda-platform-helm/commit/8814e76c6fa71cc4db57051db959b4cec20ef9a1))
* update patch-updates (patch) ([#4965](https://github.com/camunda/camunda-platform-helm/issues/4965)) ([0f1fb59](https://github.com/camunda/camunda-platform-helm/commit/0f1fb590b96d7e124835b10c2a69ddbb31af4e34))

## [13.3.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.3.1...camunda-platform-8.8-13.3.2) (2025-12-11)


### Dependencies

* update camunda-platform-images (patch) ([#4885](https://github.com/camunda/camunda-platform-helm/issues/4885)) ([4ffcd1d](https://github.com/camunda/camunda-platform-helm/commit/4ffcd1dbde8b44b82def6dcb320330c5197e1cd1))

## [13.3.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.3.0...camunda-platform-8.8-13.3.1) (2025-12-10)


### Bug Fixes

* apply tpl to issuerBackendUrl ([#4858](https://github.com/camunda/camunda-platform-helm/issues/4858)) ([22b5cd7](https://github.com/camunda/camunda-platform-helm/commit/22b5cd74e7a3e952b17f752541c8233c5cd0f185))


### Dependencies

* update camunda-platform-digests ([#4846](https://github.com/camunda/camunda-platform-helm/issues/4846)) ([e89a081](https://github.com/camunda/camunda-platform-helm/commit/e89a081f6c53c7b8676917c88c1761d1c07ddc5c))
* update camunda-platform-digests ([#4856](https://github.com/camunda/camunda-platform-helm/issues/4856)) ([1994d36](https://github.com/camunda/camunda-platform-helm/commit/1994d369ec157bf0b474c8e83a59a71ddf8e7ba8))
* update camunda-platform-images (patch) ([#4848](https://github.com/camunda/camunda-platform-helm/issues/4848)) ([bcc02e8](https://github.com/camunda/camunda-platform-helm/commit/bcc02e832939bfcb6fa643befa11ef0701a883f7))
* update camunda-platform-images (patch) ([#4874](https://github.com/camunda/camunda-platform-helm/issues/4874)) ([3099888](https://github.com/camunda/camunda-platform-helm/commit/30998888f89795451f6e8e861b41e50c41707804))
* update camunda/optimize docker tag to v8.8.3 ([#4875](https://github.com/camunda/camunda-platform-helm/issues/4875)) ([a76574c](https://github.com/camunda/camunda-platform-helm/commit/a76574c5b23e3f3d5a20df03fb06bb799d2409f6))
* update patch-updates (patch) ([#4860](https://github.com/camunda/camunda-platform-helm/issues/4860)) ([b059be6](https://github.com/camunda/camunda-platform-helm/commit/b059be61080ee33c8d8ee9cfa5f0f4d2f4cdaf35))


### Refactors

* remove unused identity redirect-url ([#4853](https://github.com/camunda/camunda-platform-helm/issues/4853)) ([90c61e6](https://github.com/camunda/camunda-platform-helm/commit/90c61e66d4676b4ccadee71e6a593ab69df7f6d9))

## [13.3.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.2.2...camunda-platform-8.8-13.3.0) (2025-12-03)


### Features

* support password field for jks ([#4782](https://github.com/camunda/camunda-platform-helm/issues/4782)) ([1877932](https://github.com/camunda/camunda-platform-helm/commit/187793214ca68d989142120a9a018dbe38809deb))


### Bug Fixes

* correct extraVolumeMounts binding in importer deployment ([#4829](https://github.com/camunda/camunda-platform-helm/issues/4829)) ([beb6db3](https://github.com/camunda/camunda-platform-helm/commit/beb6db3115649cb6d8617ee60637ebe6f315b9a7))
* modeler webapp to websockets connection not using override option ([#4812](https://github.com/camunda/camunda-platform-helm/issues/4812)) ([339da02](https://github.com/camunda/camunda-platform-helm/commit/339da02a87add81852177530d2d3b0d5937dd73e))
* replace SNAPSHOT tags with stable versions in 8.8 values-digest.yaml ([#4826](https://github.com/camunda/camunda-platform-helm/issues/4826)) ([9b43fff](https://github.com/camunda/camunda-platform-helm/commit/9b43fff499e399072d9d08cb0365ac2886b0b654))


### Dependencies

* update camunda-platform-digests ([#4818](https://github.com/camunda/camunda-platform-helm/issues/4818)) ([965345c](https://github.com/camunda/camunda-platform-helm/commit/965345c6f3f5fbbff806e15c0781baf55710af9f))
* update camunda-platform-digests ([#4828](https://github.com/camunda/camunda-platform-helm/issues/4828)) ([5b459cb](https://github.com/camunda/camunda-platform-helm/commit/5b459cbb7442c04f1f39e6b6d7b76c45dbd854a0))
* update camunda-platform-images (patch) ([#4830](https://github.com/camunda/camunda-platform-helm/issues/4830)) ([02793c0](https://github.com/camunda/camunda-platform-helm/commit/02793c0cea5cd70ae1e327510a00230fdbaa3ef1))
* update patch-updates (patch) ([#4831](https://github.com/camunda/camunda-platform-helm/issues/4831)) ([c77bbe5](https://github.com/camunda/camunda-platform-helm/commit/c77bbe52c428f1a22597a76c19c0b26a40d6a8b7))

## [13.2.2](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.2.1...camunda-platform-8.8-13.2.2) (2025-11-28)


### Bug Fixes

* let helm chart support hybrid auth ([#4785](https://github.com/camunda/camunda-platform-helm/issues/4785)) ([cb06ece](https://github.com/camunda/camunda-platform-helm/commit/cb06ece477535c069b03ab5eff3729d9baf93d0a))


### Dependencies

* update camunda-platform-images (patch) ([#4792](https://github.com/camunda/camunda-platform-helm/issues/4792)) ([fd7294c](https://github.com/camunda/camunda-platform-helm/commit/fd7294c95d621b4d7d1c1d290b703d6209e61b44))
* update camunda/console docker tag to v8.8.52 ([#4803](https://github.com/camunda/camunda-platform-helm/issues/4803)) ([f499bc8](https://github.com/camunda/camunda-platform-helm/commit/f499bc812711b0f1cf425350637c175ed9c51609))
* update patch-updates ([#4761](https://github.com/camunda/camunda-platform-helm/issues/4761)) ([89f5551](https://github.com/camunda/camunda-platform-helm/commit/89f55518ddeaeec8fb0423afd173cd39e631ea95))

## [13.2.1](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.2.0...camunda-platform-8.8-13.2.1) (2025-11-25)


### Bug Fixes

* remove conditional rendering from management identity configmap ([#4771](https://github.com/camunda/camunda-platform-helm/issues/4771)) ([0dff2df](https://github.com/camunda/camunda-platform-helm/commit/0dff2df28c565b7d75722cd87c18a1dd82433a01))


### Dependencies

* update camunda-platform-images (patch) ([#4777](https://github.com/camunda/camunda-platform-helm/issues/4777)) ([18de26f](https://github.com/camunda/camunda-platform-helm/commit/18de26fe264049929c2edddb8e9aa04f3c213b94))

## [13.2.0](https://github.com/camunda/camunda-platform-helm/compare/camunda-platform-8.8-13.1.2...camunda-platform-8.8-13.2.0) (2025-11-21)


### Features

* backport custom client creation to 8.6 and 8.9 ([#4710](https://github.com/camunda/camunda-platform-helm/issues/4710)) ([68bec54](https://github.com/camunda/camunda-platform-helm/commit/68bec54d8f2e7147c2f75ff20c3314533ce0c3a7))
* define custom clients for management identity ([#4653](https://github.com/camunda/camunda-platform-helm/issues/4653)) ([b488a0b](https://github.com/camunda/camunda-platform-helm/commit/b488a0bfd44c3bf6558edcd96c15cdd2f3eb4b5f))
* define custom users through values.yaml ([#4670](https://github.com/camunda/camunda-platform-helm/issues/4670)) ([19ab9eb](https://github.com/camunda/camunda-platform-helm/commit/19ab9eb7e42fe84b76118a1930dd72bb6d302cdf))


### Bug Fixes

* 8.8 values-latest.yaml no longer references SNAPSHOT images ([#4727](https://github.com/camunda/camunda-platform-helm/issues/4727)) ([b9e560f](https://github.com/camunda/camunda-platform-helm/commit/b9e560f6baf44d84c53095f3faa1566dd2da71b4))
* allow for custom jks in migration-data job ([#4722](https://github.com/camunda/camunda-platform-helm/issues/4722)) ([978d127](https://github.com/camunda/camunda-platform-helm/commit/978d12770818badf84906fa46e3def1e68e704c9))
* connectors prefix should not be present if connectors is disabled ([#4570](https://github.com/camunda/camunda-platform-helm/issues/4570)) ([43648ff](https://github.com/camunda/camunda-platform-helm/commit/43648ffffe09aa60ea2f0eb9bd5cfdf58423a623))
* extraVolumeClaimTemplateTemplate indent for orchestration cluster ([#4697](https://github.com/camunda/camunda-platform-helm/issues/4697)) ([4c5387f](https://github.com/camunda/camunda-platform-helm/commit/4c5387f03688ab9c510e45dc92f97f7c0da9fac7))
* incorrect example for keycloak in readme.md ([#4586](https://github.com/camunda/camunda-platform-helm/issues/4586)) ([f6bf0a9](https://github.com/camunda/camunda-platform-helm/commit/f6bf0a9c125178b2cd3b15d465dc7ed0a59893b8))
* orchestration migration configurable init container image ([#4719](https://github.com/camunda/camunda-platform-helm/issues/4719)) ([f3174a0](https://github.com/camunda/camunda-platform-helm/commit/f3174a085c691df7f4c8048b08c87381c1afdacd))
* remove client env vars from qa scenario files ([#4726](https://github.com/camunda/camunda-platform-helm/issues/4726)) ([2c9ea12](https://github.com/camunda/camunda-platform-helm/commit/2c9ea121df9f402b19330e61dddbdd28ffbd4d35))
* remove leftover console secret constraints ([#4749](https://github.com/camunda/camunda-platform-helm/issues/4749)) ([80bd4de](https://github.com/camunda/camunda-platform-helm/commit/80bd4de8835b1216ed4ce52cc55b959f18d09d9a))
* setting zeebe image tag shouldnt disable broker profile ([#4587](https://github.com/camunda/camunda-platform-helm/issues/4587)) ([c2b0c7a](https://github.com/camunda/camunda-platform-helm/commit/c2b0c7a1bd6b9411c56dd17fde017058a1e2fabb))
* typo in webModeler pvc ([#4699](https://github.com/camunda/camunda-platform-helm/issues/4699)) ([d6a08c5](https://github.com/camunda/camunda-platform-helm/commit/d6a08c517fce6cd8e7eea7f59cb09790367e878c))
* typo lower case values ([#4737](https://github.com/camunda/camunda-platform-helm/issues/4737)) ([2ec2710](https://github.com/camunda/camunda-platform-helm/commit/2ec2710830d669e53a709bbb176c58ba064e12f2))


### Dependencies

* update camunda-platform-digests ([#4694](https://github.com/camunda/camunda-platform-helm/issues/4694)) ([b068811](https://github.com/camunda/camunda-platform-helm/commit/b0688112c9a505bd551f5795119a354bdb63afc9))
* update camunda-platform-digests ([#4702](https://github.com/camunda/camunda-platform-helm/issues/4702)) ([751b22b](https://github.com/camunda/camunda-platform-helm/commit/751b22bdfa0978a6a044d06310a303a1517f771f))
* update camunda-platform-digests ([#4704](https://github.com/camunda/camunda-platform-helm/issues/4704)) ([9c31cdc](https://github.com/camunda/camunda-platform-helm/commit/9c31cdc697a4cf9e60fda4c392b8213e9101537d))
* update camunda-platform-digests ([#4720](https://github.com/camunda/camunda-platform-helm/issues/4720)) ([8d69681](https://github.com/camunda/camunda-platform-helm/commit/8d696810a230633f09ff0b4a2921b7e4c954f832))
* update camunda-platform-digests ([#4724](https://github.com/camunda/camunda-platform-helm/issues/4724)) ([390de99](https://github.com/camunda/camunda-platform-helm/commit/390de99e51b6169aeb9ba6c44f9a84fb0f8e0d1a))
* update camunda-platform-digests ([#4743](https://github.com/camunda/camunda-platform-helm/issues/4743)) ([4a2c32a](https://github.com/camunda/camunda-platform-helm/commit/4a2c32a97b1b614a0b6f09a1d1adf78055fc1a4e))
* update camunda-platform-images (patch) ([#4713](https://github.com/camunda/camunda-platform-helm/issues/4713)) ([7c59886](https://github.com/camunda/camunda-platform-helm/commit/7c59886d69d49d702bd5b3e1acf5cf22a7af38bf))
* update camunda-platform-images (patch) ([#4732](https://github.com/camunda/camunda-platform-helm/issues/4732)) ([3445429](https://github.com/camunda/camunda-platform-helm/commit/3445429910e81e4077f8702535ee73659e35bff4))
* update minor-updates (minor) ([#4712](https://github.com/camunda/camunda-platform-helm/issues/4712)) ([4cf435c](https://github.com/camunda/camunda-platform-helm/commit/4cf435c5aa989eaab1b0dde9cbc75fb694774854))
* update module golang.org/x/crypto to v0.45.0 [security] ([#4745](https://github.com/camunda/camunda-platform-helm/issues/4745)) ([1b31ade](https://github.com/camunda/camunda-platform-helm/commit/1b31aded5d1e7297e9648ad2e225b86f716a3b3e))
