# Change Log

## [3.13.0](https://github.com/fluent/fluent-operator/compare/v3.12.0...v3.13.0) (2026-12-31)


### Features

* **fluentbit:** add the azure_kusto output ([#2173](https://github.com/fluent/fluent-operator/issues/2173)) ([f1f1836](https://github.com/fluent/fluent-operator/commit/f1f183696dcdfb85c6a07b4ef5b3a01df7a804cd))
* **fluentbit:** add the kmsg input plugin ([#2162](https://github.com/fluent/fluent-operator/issues/2162)) ([e35b4c8](https://github.com/fluent/fluent-operator/commit/e35b4c8e72d4519b098c242d9b600b6f71ec3571))
* **fluentbit:** add the shared HTTP server settings to the HTTP-based inputs ([#2175](https://github.com/fluent/fluent-operator/issues/2175)) ([adfac4d](https://github.com/fluent/fluent-operator/commit/adfac4d0a00dbb14055c257511735d01cdcfbcd5))


### Bug Fixes

* **ci:** avoid SIGPIPE in Fluent Bit tag check ([d9b331f](https://github.com/fluent/fluent-operator/commit/d9b331fd4dbaa0aa10ba2aff6dfad2ce995a9d4c))
* **ci:** remove Make and Fluentd build warnings ([#2187](https://github.com/fluent/fluent-operator/issues/2187)) ([c22a74a](https://github.com/fluent/fluent-operator/commit/c22a74a8b92340c173afacce2dd4e33af0af9d75))
* **fluent-watcher:** reload fluent-bit after the config volume is switched ([#2140](https://github.com/fluent/fluent-operator/issues/2140)) ([e565523](https://github.com/fluent/fluent-operator/commit/e5655231f906ec27640fb4f3e7abecc81827f16d))
* **fluentbit:** apply the namespace prefix to every branch of match_regex (GHSA-cm9x-mr9h-fpx9) ([4b136d3](https://github.com/fluent/fluent-operator/commit/4b136d36427f5740b6cda16ba6a4d41afdd443cd))
* **fluentbit:** apply the namespace prefix to match keys in any letter case (GHSA-8r3m-987q-m2cm) ([b60132c](https://github.com/fluent/fluent-operator/commit/b60132c4a180d52662f7fe66e9c752e3e497453b))
* **fluentbit:** reject line breaks in property names (GHSA-98cc-8r95-cfxp) ([200c59e](https://github.com/fluent/fluent-operator/commit/200c59ece4f5ba60aeca1838fd7ad442c30fd0b7))
* **fluentbit:** reject NUL and YAML line break characters in property names and values (GHSA-c6jw-wx3c-5r64) ([32761fc](https://github.com/fluent/fluent-operator/commit/32761fc286c23f376a116bf8cdf93956d0e3d3d0))
* **fluentbit:** remove unused Azure Kusto test metadata ([89a1af6](https://github.com/fluent/fluent-operator/commit/89a1af664c9bba745efd2893a04f1b238f461880))
* **fluentbit:** render each namespaced custom plugin as its own YAML list item and skip unnamed ones ([94d330f](https://github.com/fluent/fluent-operator/commit/94d330f68d428c56d4619e93544ce4f2bce893f4))
* **fluentd:** do not panic on a buffer path outside of /buffers ([#2188](https://github.com/fluent/fluent-operator/issues/2188)) ([e3556df](https://github.com/fluent/fluent-operator/commit/e3556df8a5ac41c37fd4a778193eb2cbced9cee8))
* **fluentd:** reject line breaks in parameter names ([ffe5dc0](https://github.com/fluent/fluent-operator/commit/ffe5dc0327c2c8156228ca9a4763c3607deba24b))


### Dependencies

* **deps:** bump fluent-bit to 5.2.2 ([e142587](https://github.com/fluent/fluent-operator/commit/e1425875b68fbc39c1afe71ffad539a86e1c8a8c))
* **deps:** Bump github.com/go-openapi/errors from 0.22.9 to 0.23.0 ([#2198](https://github.com/fluent/fluent-operator/issues/2198)) ([ad6e785](https://github.com/fluent/fluent-operator/commit/ad6e785434e34dc54469aaa6e100394c47fff46e))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.34.0 to 2.37.0 ([#2182](https://github.com/fluent/fluent-operator/issues/2182)) ([23fd147](https://github.com/fluent/fluent-operator/commit/23fd147bff32348e7337a51dc7619cf1aebf3100))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.37.0 to 2.39.1 ([740a167](https://github.com/fluent/fluent-operator/commit/740a16721153642258fda7e102278606a363dbd5))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.39.1 to 2.41.0 ([#2199](https://github.com/fluent/fluent-operator/issues/2199)) ([c7ee2c3](https://github.com/fluent/fluent-operator/commit/c7ee2c3f1333db4e51f4094cc41db5f2116fbd68))
* **deps:** Bump github.com/onsi/gomega from 1.44.0 to 1.45.0 ([1afd574](https://github.com/fluent/fluent-operator/commit/1afd5743aef506e1c9a78816d1ae737bb4f63e5f))
* **deps:** Bump github.com/onsi/gomega from 1.45.0 to 1.47.6 ([aecad42](https://github.com/fluent/fluent-operator/commit/aecad42a73bf2cbdd78bdd6aa132d701852271a2))
* **deps:** Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace ([99be4ec](https://github.com/fluent/fluent-operator/commit/99be4eca9847668d4c0743f0c951783d02e857f4))
* **deps:** Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc ([cedd2af](https://github.com/fluent/fluent-operator/commit/cedd2afcfb10ecea2d3cfb0a8ba79b57c8a36b77))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([b5467e1](https://github.com/fluent/fluent-operator/commit/b5467e1af4789e6d31212288dfe3209b4d2f1a25))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([ff3886b](https://github.com/fluent/fluent-operator/commit/ff3886b08083649e7ffcfe90be69eddbf0063193))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([#2189](https://github.com/fluent/fluent-operator/issues/2189)) ([efa1902](https://github.com/fluent/fluent-operator/commit/efa1902072292d3a176f8666cb76e657b4489554))
* **deps:** update Helm in CI to v3.22.2 ([#2186](https://github.com/fluent/fluent-operator/issues/2186)) ([b711fb2](https://github.com/fluent/fluent-operator/commit/b711fb21f6ad63fae736953834fd1b5810d264be))
* **deps:** update Kind and kubectl in e2e CI ([#2185](https://github.com/fluent/fluent-operator/issues/2185)) ([9aeb78b](https://github.com/fluent/fluent-operator/commit/9aeb78be39e314dca4f8c7fef0452f19b2955dea))

## [3.12.0](https://github.com/fluent/fluent-operator/compare/v3.11.0...v3.12.0) (2026-12-02)


### Upgrade Notes

* **rbac:** The operator now creates one ClusterRole per FluentBit, Collector and Fluentd instance (`fluent-operator-<component>-<name>`) instead of one shared ClusterRole per component ([#2094](https://github.com/fluent/fluent-operator/issues/2094)).
  * If you manage the operator's RBAC yourself (`operator.rbac.create: false`, kustomize, etc.), give the operator `delete` on `clusterrolebindings` before upgrading. Otherwise reconciles fail.
  * Rules added by hand to the old shared ClusterRoles (`fluent-operator-fluent-bit`, `fluent-operator-collector`, `fluent-operator-fluentd`) no longer apply. Move them to `spec.rbacRules`. The old roles can be deleted after upgrading.
  * To roll back to an older operator, delete the instance ClusterRoleBindings first, since a binding's `roleRef` can't be changed.

### Features

* **fluentbit:** add compress option to the forward output ([#2083](https://github.com/fluent/fluent-operator/issues/2083)) ([43c9b16](https://github.com/fluent/fluent-operator/commit/43c9b168aed53caaaa85aa2c093d8af96bccf6b6))
* **fluentbit:** add flush interval options to the log_to_metrics filter ([#2084](https://github.com/fluent/fluent-operator/issues/2084)) ([3b19291](https://github.com/fluent/fluent-operator/commit/3b192917fb38c4eaa2b7c4fd999716706ff69b2c))
* **fluentbit:** add keyNotExists to the modify filter conditions ([#2111](https://github.com/fluent/fluent-operator/issues/2111)) ([d759f81](https://github.com/fluent/fluent-operator/commit/d759f81b943e212ec01092968a303aff6540b0d6))
* **fluentbit:** add serviceAccountName to run Fluent Bit as an existing ServiceAccount ([#2120](https://github.com/fluent/fluent-operator/issues/2120)) ([e781bef](https://github.com/fluent/fluent-operator/commit/e781bef7627418f00f05e0c8cfff007a09b586e7))
* **fluentbit:** add the azure_logs_ingestion output ([#2107](https://github.com/fluent/fluent-operator/issues/2107)) ([f55bf58](https://github.com/fluent/fluent-operator/commit/f55bf581c014341615124e537ab3febc47a32bf1))
* **fluentbit:** add the geoip2 filter ([#2147](https://github.com/fluent/fluent-operator/issues/2147)) ([caec194](https://github.com/fluent/fluent-operator/commit/caec1949985a090104c9b52fae4be5b8fd128e0e))
* **fluentbit:** add the kafka input ([#2143](https://github.com/fluent/fluent-operator/issues/2143)) ([9ebd650](https://github.com/fluent/fluent-operator/commit/9ebd650fc455cc7df030718773ad27ee01af8573))
* **fluentbit:** add the mkdir option to the file output ([#2097](https://github.com/fluent/fluent-operator/issues/2097)) ([0ed0bb6](https://github.com/fluent/fluent-operator/commit/0ed0bb690e0694332fdd1bff36c180ba4e39c555))
* **fluentbit:** add the prometheus_remote_write input ([#2145](https://github.com/fluent/fluent-operator/issues/2145)) ([2925fa4](https://github.com/fluent/fluent-operator/commit/2925fa4754c585bb410f5c85a269d77629f950ab))
* **fluentbit:** add the sysinfo filter ([#2134](https://github.com/fluent/fluent-operator/issues/2134)) ([b3d7acb](https://github.com/fluent/fluent-operator/commit/b3d7acb1abafb3a61f8f89061089661d6a0a9327))
* **fluentbit:** add the type_converter filter ([#2132](https://github.com/fluent/fluent-operator/issues/2132)) ([6e2c5bf](https://github.com/fluent/fluent-operator/commit/6e2c5bfe11d0c26447938b37c0c5acd5b51918cc))
* **fluentbit:** add totalLimitSize to the forward output ([#2127](https://github.com/fluent/fluent-operator/issues/2127)) ([4b28dc6](https://github.com/fluent/fluent-operator/commit/4b28dc62d8a6221ac57ffbb57568660785430952))
* **fluentbit:** let a ClusterFilter name the namespace of its Lua script ConfigMap ([#2108](https://github.com/fluent/fluent-operator/issues/2108)) ([28da916](https://github.com/fluent/fluent-operator/commit/28da916bc4a7633191d6bba02f2e91c401756b00))
* **fluentbit:** let a ClusterFilter run after the namespaced Filters ([#2121](https://github.com/fluent/fluent-operator/issues/2121)) ([9a54b84](https://github.com/fluent/fluent-operator/commit/9a54b844b8af87919678af5f873b87f4d13105fb))
* **fluentbit:** make the namespace routing rewrite_tag key configurable ([#2088](https://github.com/fluent/fluent-operator/issues/2088)) ([41269cc](https://github.com/fluent/fluent-operator/commit/41269cc4cceb1d17b91e5ad58a17b6281c43aa3c))
* **fluentbit:** read Kafka output rdkafka properties from secrets ([#2096](https://github.com/fluent/fluent-operator/issues/2096)) ([6cdce28](https://github.com/fluent/fluent-operator/commit/6cdce28acbf96ae9bd0fc130d2cc3f47f1fbb576))
* **fluentd:** add ports to expose inputs the operator can't derive ports for ([#2090](https://github.com/fluent/fluent-operator/issues/2090)) ([4f6e07e](https://github.com/fluent/fluent-operator/commit/4f6e07e8ec57fb1d76f7e466a88116e761e1510e))
* **fluentd:** add the prometheus, prometheus_monitor and prometheus_output_monitor inputs ([#2128](https://github.com/fluent/fluent-operator/issues/2128)) ([d1aaaa0](https://github.com/fluent/fluent-operator/commit/d1aaaa040e99586849ccdfc451613a2c57d6a12e))
* **fluentd:** let a catch-all filter keep its place in the filter order ([#2125](https://github.com/fluent/fluent-operator/issues/2125)) ([b0b7ad1](https://github.com/fluent/fluent-operator/commit/b0b7ad1263bb6ebc333bcd0004662ffd1de2429c))
* **fluentd:** support a PodDisruptionBudget for the Fluentd StatefulSet ([#2085](https://github.com/fluent/fluent-operator/issues/2085)) ([6e48b86](https://github.com/fluent/fluent-operator/commit/6e48b8604d87080a603c3b1b217f17484a570772))


### Bug Fixes

* **deps:** update golang.org/x/net to resolve HTTP/2 vulnerabilities ([#2153](https://github.com/fluent/fluent-operator/issues/2153)) ([531649b](https://github.com/fluent/fluent-operator/commit/531649bcf90849333a5a6c067aa2df2065486b09))
* **fluentbit:** drop Lua comments from inline code so they stop swallowing the rest ([#2095](https://github.com/fluent/fluent-operator/issues/2095)) ([9dd55de](https://github.com/fluent/fluent-operator/commit/9dd55ded892d1334cccdf14ca657cb33d5d2c09f))
* **fluentbit:** render structuredMetadataKeys of the Loki output as structured_metadata_map_keys ([#2150](https://github.com/fluent/fluent-operator/issues/2150)) ([73dcddb](https://github.com/fluent/fluent-operator/commit/73dcddb35977a7404e0d089f0dc3e4c796ba88c6))
* **fluentbit:** render timeKeep of the LTSV parser as Time_Keep ([#2123](https://github.com/fluent/fluent-operator/issues/2123)) ([3669610](https://github.com/fluent/fluent-operator/commit/366961036827fd01a3abef431c7bac0252e015d8))
* **fluentbit:** set the pod annotations on the DaemonSet too ([#2112](https://github.com/fluent/fluent-operator/issues/2112)) ([b4c2ad4](https://github.com/fluent/fluent-operator/commit/b4c2ad45ad6df6859507408cebe806074a6320ed))
* **fluentbit:** skip namespaced Outputs whose config cannot be rendered ([#2098](https://github.com/fluent/fluent-operator/issues/2098)) ([76b8600](https://github.com/fluent/fluent-operator/commit/76b8600732ccd69b31219df5072dc70733a5e1ed))
* **fluentd:** give every forward and http global input its own port name ([#2106](https://github.com/fluent/fluent-operator/issues/2106)) ([55d750c](https://github.com/fluent/fluent-operator/commit/55d750cb99bc787eaaf62d9b665b449628a81239))
* **fluentd:** render name, standby and weight of a forward server ([#2122](https://github.com/fluent/fluent-operator/issues/2122)) ([65f5483](https://github.com/fluent/fluent-operator/commit/65f5483a7683dc70218fa082fb77d638d03498e9))
* **fluentd:** render respondsWithEmptyImg as respond_with_empty_img ([#2139](https://github.com/fluent/fluent-operator/issues/2139)) ([55a52ff](https://github.com/fluent/fluent-operator/commit/55a52fffbb9c64cb03d0616adb2a3fd5a88bbde5))
* **fluentd:** render tlsCertLogicalStoreName as tls_cert_logical_store_name ([#2138](https://github.com/fluent/fluent-operator/issues/2138)) ([473c3dd](https://github.com/fluent/fluent-operator/commit/473c3ddf3584487f1d7534a053084849f0c27641))
* **fluentd:** set spec.annotations on the StatefulSet and DaemonSet too ([#2119](https://github.com/fluent/fluent-operator/issues/2119)) ([b57c5ad](https://github.com/fluent/fluent-operator/commit/b57c5adbb4fb39c061a7a8060725665902cadd4b))
* **fluentd:** use Fluentd's default ports for inputs without a port ([#2089](https://github.com/fluent/fluent-operator/issues/2089)) ([26abfc3](https://github.com/fluent/fluent-operator/commit/26abfc38d79d4b9201d356a7f768b264348a7061))
* **helm:** do not default Loki credentials so secret references stop warning ([#2091](https://github.com/fluent/fluent-operator/issues/2091)) ([57a4824](https://github.com/fluent/fluent-operator/commit/57a48249a430c7f992c845f47f59a124a1014176))
* **helm:** honor buffer.enable in the Fluentd outputs ([#2118](https://github.com/fluent/fluent-operator/issues/2118)) ([7aeaf30](https://github.com/fluent/fluent-operator/commit/7aeaf301f90a0ef0b68924bc9997117ac510a2e2))
* **helm:** honor logstashFormat: false in the Elasticsearch ClusterOutput ([#2113](https://github.com/fluent/fluent-operator/issues/2113)) ([79625bd](https://github.com/fluent/fluent-operator/commit/79625bdcac9b1a16c2581d165b3fe4172fe0e578))
* **helm:** honor logstashFormat: false in the Fluentd ES and OpenSearch outputs ([#2114](https://github.com/fluent/fluent-operator/issues/2114)) ([2ac5d94](https://github.com/fluent/fluent-operator/commit/2ac5d94084c3bcaa224d44d6f5f675c9972533fb))
* **helm:** use the buffer scope in the Fluentd OpenSearch output ([#2115](https://github.com/fluent/fluent-operator/issues/2115)) ([b716f05](https://github.com/fluent/fluent-operator/commit/b716f056f58d39448e4628e54b18593335a53441))
* **rbac:** give each instance its own ClusterRole so rbacRules aren't overwritten ([#2094](https://github.com/fluent/fluent-operator/issues/2094)) ([8a7c634](https://github.com/fluent/fluent-operator/commit/8a7c634e876422db53d3458faf46a34ad48ad0d5))


### Dependencies

* **deps:** bump fluent-bit to 5.2.0 ([#2124](https://github.com/fluent/fluent-operator/issues/2124)) ([404b514](https://github.com/fluent/fluent-operator/commit/404b514a9710406ed7459745b861577c90b3951a))
* **deps:** bump fluent-bit to 5.2.1 ([35697d5](https://github.com/fluent/fluent-operator/commit/35697d550edd306cbf401fc011efed132535581c))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.33.1 to 2.34.0 ([effec72](https://github.com/fluent/fluent-operator/commit/effec72d0017cdf1a10411e79779e3dae23d3ed5))
* **deps:** bump Go to 1.27.3 ([#2086](https://github.com/fluent/fluent-operator/issues/2086)) ([707a54d](https://github.com/fluent/fluent-operator/commit/707a54d7fd9c564307891979830a9140224d63e7))
* **deps:** Bump go.opentelemetry.io/otel/sdk from 1.45.0 to 1.47.0 ([be96574](https://github.com/fluent/fluent-operator/commit/be96574fc6d5349381ae7b5524e0eb4fe3faff65))
* **deps:** Bump golang.org/x/sync from 0.24.0 to 0.25.0 ([4e17335](https://github.com/fluent/fluent-operator/commit/4e17335f20adf715a236872057522c2fbb24c2a3))
* **deps:** Bump sigs.k8s.io/controller-runtime from 0.25.2 to 0.25.3 ([583df4a](https://github.com/fluent/fluent-operator/commit/583df4a6c068f4965474f7580abca1a8a8ddde18))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([#2109](https://github.com/fluent/fluent-operator/issues/2109)) ([0cb990b](https://github.com/fluent/fluent-operator/commit/0cb990b7ac23293ba8856820d9a77a8d79e97e3d))

## [3.11.0](https://github.com/fluent/fluent-operator/compare/v3.10.1...v3.11.0) (2026-10-28)


### Features

* **fluentbit:** add autoExtractTimestamp to splunk output ([#2063](https://github.com/fluent/fluent-operator/issues/2063)) ([4cc7e86](https://github.com/fluent/fluent-operator/commit/4cc7e86f66f2454cd47547afa57d08798e6dc257))
* **fluentbit:** add timeStrict option to parsers ([#2081](https://github.com/fluent/fluent-operator/issues/2081)) ([2ca899b](https://github.com/fluent/fluent-operator/commit/2ca899b63cc74890c51e564b39cd090a69386a24))
* **fluentbit:** add workers option to http output ([#2076](https://github.com/fluent/fluent-operator/issues/2076)) ([5a5823e](https://github.com/fluent/fluent-operator/commit/5a5823ed915bb204218e119b2f0461e8e043d081))
* **fluentbit:** set Alias on auto-generated namespace-routing rewrite_tag filters ([#2052](https://github.com/fluent/fluent-operator/issues/2052)) ([6bf5e67](https://github.com/fluent/fluent-operator/commit/6bf5e67b4a72802d16cb4f851c0ff30b7626853f))
* **helm:** add excludePath to fluentbit tail input ([#2074](https://github.com/fluent/fluent-operator/issues/2074)) ([7a4e3b7](https://github.com/fluent/fluent-operator/commit/7a4e3b767eeb5498149f693818069b802e86629e))


### Dependencies

* **deps:** bump fluent-bit to 5.1.2 ([#2061](https://github.com/fluent/fluent-operator/issues/2061)) ([2d8ae1c](https://github.com/fluent/fluent-operator/commit/2d8ae1c7266541fa5fd005801b5214f7910c3a99))
* **deps:** bump fluent-bit to 5.1.5 ([#2079](https://github.com/fluent/fluent-operator/issues/2079)) ([fa3d487](https://github.com/fluent/fluent-operator/commit/fa3d48750f63b96dd1fbb4eabec1d9ddbf04a751))
* **deps:** bump fluentd to v1.19.4 ([#2080](https://github.com/fluent/fluent-operator/issues/2080)) ([cedf2e8](https://github.com/fluent/fluent-operator/commit/cedf2e838e6c363396ad093aed2fe691108df02e))
* **deps:** Bump github.com/go-openapi/errors from 0.22.8 to 0.22.9 ([#2064](https://github.com/fluent/fluent-operator/issues/2064)) ([8966e14](https://github.com/fluent/fluent-operator/commit/8966e14eeecc3c7dace3d7767d351550c99c988a))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.33.0 to 2.33.1 ([#2077](https://github.com/fluent/fluent-operator/issues/2077)) ([9dde1a8](https://github.com/fluent/fluent-operator/commit/9dde1a89d81e47f66a6becfc5b6c8b4c7a322e30))
* **deps:** Bump github.com/onsi/gomega from 1.43.1 to 1.44.0 ([b36a884](https://github.com/fluent/fluent-operator/commit/b36a884c3cd9dd7f9227123ae9b668658ca20d38))
* **deps:** Bump golang.org/x/sync from 0.23.0 to 0.24.0 ([#2078](https://github.com/fluent/fluent-operator/issues/2078)) ([f3ae58e](https://github.com/fluent/fluent-operator/commit/f3ae58eebb30c4b331c7ec7c1ceb1aee8a618381))
* **deps:** Bump sigs.k8s.io/controller-runtime from 0.25.1 to 0.25.2 ([#2075](https://github.com/fluent/fluent-operator/issues/2075)) ([a77818a](https://github.com/fluent/fluent-operator/commit/a77818a902240bd496fa11a114e4b50afb8d3214))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([afaa360](https://github.com/fluent/fluent-operator/commit/afaa36030ec46f16308c2a86d4eed61be3dbce61))

## [3.10.1](https://github.com/fluent/fluent-operator/compare/v3.10.0...v3.10.1) (2026-09-21)


### Bug Fixes

* **deps:** bump Go toolchain to 1.26.6 for stdlib CVE fixes ([#2047](https://github.com/fluent/fluent-operator/issues/2047)) ([eccf5a4](https://github.com/fluent/fluent-operator/commit/eccf5a47f0054e8bfa647aea64e4b1acffe415fe))


### Dependencies

* **deps:** bump fluent-bit to 5.1.1 ([#2030](https://github.com/fluent/fluent-operator/issues/2030)) ([00625bf](https://github.com/fluent/fluent-operator/commit/00625bfdaf4eefc64b787ad035245e8eaa8f3a80))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.32.0 to 2.32.1 ([#2032](https://github.com/fluent/fluent-operator/issues/2032)) ([e85d646](https://github.com/fluent/fluent-operator/commit/e85d6465b59d9fd7a3082ed6121d6be85ab4d7e8))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.32.1 to 2.32.2 ([fb3d38d](https://github.com/fluent/fluent-operator/commit/fb3d38d3e39eb71648c69acecf3149d09824e93c))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.32.2 to 2.33.0 ([cc766b9](https://github.com/fluent/fluent-operator/commit/cc766b95b98aea2b10cc7c603be3b83c964995e2))
* **deps:** Bump github.com/onsi/gomega from 1.42.1 to 1.43.0 ([9185128](https://github.com/fluent/fluent-operator/commit/9185128bf7fd217493fadef0d1454dc6d4ec6027))
* **deps:** Bump github.com/onsi/gomega from 1.43.0 to 1.43.1 ([fd1abc7](https://github.com/fluent/fluent-operator/commit/fd1abc7074ece06003a3ecfdb72ec02f04e19a4c))
* **deps:** Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace ([0819ce9](https://github.com/fluent/fluent-operator/commit/0819ce98a4202fb50062a7a41620bd11a7f8ba3c))
* **deps:** Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc ([9a6e15a](https://github.com/fluent/fluent-operator/commit/9a6e15a6ee6e7c0f69ad8d55070a2a1b9065c770))
* **deps:** Bump golang.org/x/sync from 0.22.0 to 0.23.0 ([be8d72d](https://github.com/fluent/fluent-operator/commit/be8d72d022f0903349c54288574ead234c2385de))
* **deps:** Bump google.golang.org/grpc from 1.82.1 to 1.83.1 ([921cb09](https://github.com/fluent/fluent-operator/commit/921cb09b31a306c8c5328b645c202792d94bb7ff))
* **deps:** Bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([63e0eab](https://github.com/fluent/fluent-operator/commit/63e0eab271bc40c26eb47fab82261160d170bdbd))
* **deps:** Bump sigs.k8s.io/controller-runtime from 0.24.1 to 0.25.1 ([055acff](https://github.com/fluent/fluent-operator/commit/055acff1a6f15f062edc8ccf1a962654bf4fbc42))
* **deps:** Bump the k8s-io group across 1 directory with 2 updates ([#2041](https://github.com/fluent/fluent-operator/issues/2041)) ([61ea567](https://github.com/fluent/fluent-operator/commit/61ea567fd79a6eaee01bf9c842cfc2905114a66a))

## [3.10.0](https://github.com/fluent/fluent-operator/compare/v3.9.0...v3.10.0) (2026-08-14)


### Features

* add raw format and rawLogKey support for Fluent Bit Kafka ([#2000](https://github.com/fluent/fluent-operator/issues/2000)) ([2d05c28](https://github.com/fluent/fluent-operator/commit/2d05c28428d1ddccb0ed4294465c21828a9a150c))
* add storage.total_limit_size support to splunk output ([#2009](https://github.com/fluent/fluent-operator/issues/2009)) ([84d88ab](https://github.com/fluent/fluent-operator/commit/84d88abca4e8b209be339bfefed4aede1533af28))
* adjust fluentbit `service` helm value to allow specifying all possible service fields ([25506ac](https://github.com/fluent/fluent-operator/commit/25506ac8e52a16844b191e237ebb955dd1d5584d))
* **fluentbit:** add batch_size support to opentelemetry output plugin ([#2015](https://github.com/fluent/fluent-operator/issues/2015)) ([136eb72](https://github.com/fluent/fluent-operator/commit/136eb7265d5f2c969c5fc48ddde7aef4b14d0d15))
* **fluentbit:** support networking settings for s3 output ([7c51546](https://github.com/fluent/fluent-operator/commit/7c515469e9a48a64aad249d6a9a3ab3a78b0c5b9))


### Bug Fixes

* **collector:** render ClusterFluentBitConfig referenced by Collectors ([#2028](https://github.com/fluent/fluent-operator/issues/2028)) ([807e216](https://github.com/fluent/fluent-operator/commit/807e2160659a786408c57dcfd77d3cfbbe560eb5))
* correct the fluent-operator deployment to match the setup.yaml with helm template ([#2025](https://github.com/fluent/fluent-operator/issues/2025)) ([2a40511](https://github.com/fluent/fluent-operator/commit/2a405114f9d1ff613c5b7f3d30abeefe2c4e3243))
* **fluentbit:** preserve immutable DaemonSet selector on FluentBit label changes ([#2017](https://github.com/fluent/fluent-operator/issues/2017)) ([381e932](https://github.com/fluent/fluent-operator/commit/381e932e9302d6f26f643c116f984578d8d304be))
* **fluentbit:** render namespaced rewrite_tag filter as YAML when configFileFormat=yaml ([#2019](https://github.com/fluent/fluent-operator/issues/2019)) ([9d8baa5](https://github.com/fluent/fluent-operator/commit/9d8baa55fbeb0a795572dc57bc2cfd07bb225e22))
* **fluentd:** reject customPlugin config that breaks out of its routing block (GHSA-9jg5-g9mc-7m7c) ([7ec179f](https://github.com/fluent/fluent-operator/commit/7ec179f10a39b2a4dd5a5e066913f539414f6a0e))
* format go files and regenerate manifests with networking description ([d424f6c](https://github.com/fluent/fluent-operator/commit/d424f6ca9fb276959acf79d287853cc9915fbbbf))
* neutralize newlines in tenant CR values to prevent Fluentd/Fluent Bit config injection (GHSA-2j8x-46rv-qmpq) ([e352335](https://github.com/fluent/fluent-operator/commit/e352335bddbde61dcedc5d939211387fdb274d35))


### Dependencies

* **deps:** bump fluent-bit to 5.0.7 ([#1991](https://github.com/fluent/fluent-operator/issues/1991)) ([afcefde](https://github.com/fluent/fluent-operator/commit/afcefde5f19e40fcf8813ebd836c169c4055425b))
* **deps:** bump fluent-bit to 5.0.8 ([#2003](https://github.com/fluent/fluent-operator/issues/2003)) ([a4fe5ae](https://github.com/fluent/fluent-operator/commit/a4fe5aebc3cbae4d79581996d4e581b9c784db3b))
* **deps:** bump fluent-bit to 5.0.9 ([#2011](https://github.com/fluent/fluent-operator/issues/2011)) ([14398c2](https://github.com/fluent/fluent-operator/commit/14398c2b5b89667265cd3d32db521d2b4b2a5c52))
* **deps:** bump fluent-bit to 5.1.0 ([#2027](https://github.com/fluent/fluent-operator/issues/2027)) ([541175e](https://github.com/fluent/fluent-operator/commit/541175e439e6aacbaba686db604528e40e402c4f))
* **deps:** Bump github.com/go-logr/logr from 1.4.3 to 1.4.4 ([#2014](https://github.com/fluent/fluent-operator/issues/2014)) ([45869a4](https://github.com/fluent/fluent-operator/commit/45869a46ed351e65d9e498c7e9543d1887c89c76))
* **deps:** Bump github.com/google/cel-go from 0.26.0 to 0.29.0 ([#2018](https://github.com/fluent/fluent-operator/issues/2018)) ([e0f6b3e](https://github.com/fluent/fluent-operator/commit/e0f6b3ebf8ffc426b07ac6a30d45056fea55e844))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.29.0 to 2.30.0 ([#1994](https://github.com/fluent/fluent-operator/issues/1994)) ([f382e73](https://github.com/fluent/fluent-operator/commit/f382e7373667e7043f407c8570210670e50ae096))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.30.0 to 2.31.0 ([0c2b650](https://github.com/fluent/fluent-operator/commit/0c2b650304eda28ebd3bfc4a60b3e1487087de07))
* **deps:** Bump github.com/onsi/ginkgo/v2 from 2.31.0 to 2.32.0 ([#2001](https://github.com/fluent/fluent-operator/issues/2001)) ([4659215](https://github.com/fluent/fluent-operator/commit/46592153b96b829b3c2c4fa1c986c70fb7346b4b))
* **deps:** Bump github.com/onsi/gomega from 1.41.0 to 1.42.0 ([d1db129](https://github.com/fluent/fluent-operator/commit/d1db12917d28306dd77e1f59940148307a060b56))
* **deps:** Bump github.com/onsi/gomega from 1.42.0 to 1.42.1 ([#2002](https://github.com/fluent/fluent-operator/issues/2002)) ([8706734](https://github.com/fluent/fluent-operator/commit/87067340d27763c2441d9b90fec3a93a06293c3c))
* **deps:** Bump golang.org/x/sync from 0.20.0 to 0.21.0 ([#1993](https://github.com/fluent/fluent-operator/issues/1993)) ([71933b9](https://github.com/fluent/fluent-operator/commit/71933b99cb79267c258164514ba7e989ce1d59ff))
* **deps:** Bump golang.org/x/sync from 0.21.0 to 0.22.0 ([#2012](https://github.com/fluent/fluent-operator/issues/2012)) ([2903381](https://github.com/fluent/fluent-operator/commit/2903381d7829852e84128fbbb16eec89a18bb2ed))
* **deps:** Bump google.golang.org/grpc from 1.79.3 to 1.82.1 ([#2016](https://github.com/fluent/fluent-operator/issues/2016)) ([77dcbbd](https://github.com/fluent/fluent-operator/commit/77dcbbd406bd4fe8e6868659f9fb5ae70bb98115))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([5238da7](https://github.com/fluent/fluent-operator/commit/5238da7c6f313fc527b658c587c4871c3cd0b26f))
* **deps:** Bump the k8s-io group across 1 directory with 3 updates ([#2013](https://github.com/fluent/fluent-operator/issues/2013)) ([a1ab717](https://github.com/fluent/fluent-operator/commit/a1ab71707ac5a74d14e59e3fe0fbceb6f7333080))

## [3.9.0](https://github.com/fluent/fluent-operator/compare/v3.8.0...v3.9.0) (2026-06-09)


### Features

* FluentBit annotations via operator chart values ([a473d4a](https://github.com/fluent/fluent-operator/commit/a473d4a0561e7a80e55a323542e23190dc14b4b7))
* FluentBit annotations via operator chart values ([#1986](https://github.com/fluent/fluent-operator/issues/1986)) ([28ca0fd](https://github.com/fluent/fluent-operator/commit/28ca0fd0d50272552080cb0e576657b8439f0e34))
* **fluentbit:** add retainMetadataInForwardMode to forward output pl… ([#1973](https://github.com/fluent/fluent-operator/issues/1973)) ([b212a5c](https://github.com/fluent/fluent-operator/commit/b212a5c458325fa666dcfbb2473d3cfaf0ccfe01))
* **fluentbit:** support more settings for firehose output ([f577907](https://github.com/fluent/fluent-operator/commit/f577907537cbc798185d37d8bd6d3733004548b4))


### Bug Fixes

* **collector:** pass storageClassName to generated StatefulSet PVC ([#1963](https://github.com/fluent/fluent-operator/issues/1963)) ([8d0c3ad](https://github.com/fluent/fluent-operator/commit/8d0c3ad84b1af8d0e8ac80d9b764e7203e276792))


### Reverts

* undo accidental release 3.9.0 on master ([#1976](https://github.com/fluent/fluent-operator/issues/1976)) ([23e1906](https://github.com/fluent/fluent-operator/commit/23e1906cb26104440a3e6a1c38506d97ecd9a355))


### Dependencies

* **deps:** Bump github.com/go-openapi/errors from 0.22.7 to 0.22.8 ([#1989](https://github.com/fluent/fluent-operator/issues/1989)) ([2d6abe8](https://github.com/fluent/fluent-operator/commit/2d6abe84c224522415ec9dc8fcc400e743984b8a))
* **deps:** bump go to v1.26.3 ([7608a7e](https://github.com/fluent/fluent-operator/commit/7608a7ed70b6ab881312d7abed09de2c95881ea4))
* **deps:** bump go to v1.26.3 ([8b9f6ec](https://github.com/fluent/fluent-operator/commit/8b9f6ec3d3ded5f274eb7380d401a7b9b1843d95))

## [3.8.0](https://github.com/fluent/fluent-operator/compare/v3.7.0...v3.8.0) (2026-05-21)


### Features

* add cloudAuthSecret & awsAuthSecret ([6298d40](https://github.com/fluent/fluent-operator/commit/6298d40657e9d52a1ceaad8785580b4000fce422))
* add E2E deployment test for Fluentd ([#1849](https://github.com/fluent/fluent-operator/issues/1849)) ([4c8aff6](https://github.com/fluent/fluent-operator/commit/4c8aff63b51a431a4bc5062137f54552a468bcab))
* add envFrom support for fluentd daemonset and statefulsets ([bda6ebd](https://github.com/fluent/fluent-operator/commit/bda6ebd22e401e9af201a1975b05ad38c12331a8))
* add generated CRD manifests and tests for grep logical_op ([2278374](https://github.com/fluent/fluent-operator/commit/2278374229fd2b4ade2bf0bfcbaa3fe275a5962b))
* add HostAliases support to Fluent Bit and Fluentd specifications ([#1413](https://github.com/fluent/fluent-operator/issues/1413)) ([c9150cd](https://github.com/fluent/fluent-operator/commit/c9150cd16d478ad2415636efedaefec8f385a6a6))
* Add livenessProbe to FluentBit template (fluentbit-fluentBit.yaml) ([6187276](https://github.com/fluent/fluent-operator/commit/61872761f043f2a7663ab9e08654536a74d0ff11))
* add logical_op support to grep filter ([83fa1bb](https://github.com/fluent/fluent-operator/commit/83fa1bbc23f0f095562eebb1c356d09d5c173d9e)), closes [#1316](https://github.com/fluent/fluent-operator/issues/1316)
* add pipeline to bump fluent bit version ([#1448](https://github.com/fluent/fluent-operator/issues/1448)) ([9798273](https://github.com/fluent/fluent-operator/commit/9798273621be71d9177095dd5a8ffacc034e4582))
* add rdkafka gem installation to Dockerfiles for fluent-watcher ([#1415](https://github.com/fluent/fluent-operator/issues/1415)) ([92df045](https://github.com/fluent/fluent-operator/commit/92df045557f5f9f308f09a714dc6587781f2343f))
* add servicemonitor for fluent-operator to helm chart ([#1677](https://github.com/fluent/fluent-operator/issues/1677)) ([cb12b1a](https://github.com/fluent/fluent-operator/commit/cb12b1a0cbebe7cc89b7b41776747d25d913ad44))
* Add skip empty lines in tail input ([3b8818e](https://github.com/fluent/fluent-operator/commit/3b8818ec8961b85c4ec56d6a9711450ed683fe6a))
* add storage.path support to tail and systemd input plugins ([#1901](https://github.com/fluent/fluent-operator/issues/1901)) ([ff0fee9](https://github.com/fluent/fluent-operator/commit/ff0fee951c7ce19bcfee01fcb4a2b3163be6f135))
* add storage.total_limit_size support to http output ([#1865](https://github.com/fluent/fluent-operator/issues/1865)) ([1b098bf](https://github.com/fluent/fluent-operator/commit/1b098bf9bcc82dba38103510ae4fa465bfee510e))
* Add structured metadata support for Loki output plugin ([b50c4ad](https://github.com/fluent/fluent-operator/commit/b50c4ad00f70d493c6b804f9170b2cb3917828f0))
* add support for envfrom on fluentd ([b0a5b82](https://github.com/fluent/fluent-operator/commit/b0a5b821d572e870d4f9340d7a99ceb20ed9cdd7))
* add support for logs_body_key parameter on Opentelemetry output plugin (https://github.com/fluent/fluent-operator/issues/1410) ([4b2aa28](https://github.com/fluent/fluent-operator/commit/4b2aa28783dd8171bafa4f199e90318c75a3e11b))
* add support for logs_body_key parameter on Opentelemetry output… ([e2f6c80](https://github.com/fluent/fluent-operator/commit/e2f6c80339fccd44b13a78a916f511c7d728e165))
* Add support for reload_after, sniffer_class_name es output parameters ([6c6016a](https://github.com/fluent/fluent-operator/commit/6c6016a2ccd2600f86dfd423cbf32b4933facde8))
* Add support for reload_after, sniffer_class_name es output parameters ([68171fe](https://github.com/fluent/fluent-operator/commit/68171fee3231ac874785566b73bf18ba9e6208aa))
* add VERSION file for fluentbit image ([abccb78](https://github.com/fluent/fluent-operator/commit/abccb7898253fca2895fa26b67313316e2686b22))
* **charts:** Add ability for custom `positionDB` for `FluentBit` ([a28a662](https://github.com/fluent/fluent-operator/commit/a28a6625619914d4c510442c74973067eae4ffe1))
* **charts:** Add ability for custom `positionDB` for `FluentBit` ([87b933c](https://github.com/fluent/fluent-operator/commit/87b933c6cdf58bef188c38f01d7b188c3520c181))
* Expose lua filter type_array_key parameter ([#1323](https://github.com/fluent/fluent-operator/issues/1323)) ([51ad7fd](https://github.com/fluent/fluent-operator/commit/51ad7fd9975e2b8a53fe3e0bfd41e6999b4446fc))
* filter ordinals ([#1386](https://github.com/fluent/fluent-operator/issues/1386)) ([cc23366](https://github.com/fluent/fluent-operator/commit/cc23366ea3edfe3d84d946a9d1625086c2205901))
* **fluentbit:** add enable_flb_null to fluentbit filter params ([47295c7](https://github.com/fluent/fluent-operator/commit/47295c7e5d4593b641c25ab8497a444f10556732))
* **fluentbit:** add scheduler.base and scheduler.cap Service configuration ([#1842](https://github.com/fluent/fluent-operator/issues/1842)) ([5424830](https://github.com/fluent/fluent-operator/commit/542483041b4a8472010421585176d7db36627934)), closes [#1838](https://github.com/fluent/fluent-operator/issues/1838)
* **fluentbit:** add support for multiline_buffer_limit configuration to FluentBitConfig and ClusterFluentBitConfig ([#1877](https://github.com/fluent/fluent-operator/issues/1877)) ([84a3076](https://github.com/fluent/fluent-operator/commit/84a3076ef2b7ea4f4143bb030985cb5e06a8c8de))
* **fluentbit:** add text_payload_key to stackdriver ([#1669](https://github.com/fluent/fluent-operator/issues/1669)) ([1f87640](https://github.com/fluent/fluent-operator/commit/1f8764035c5dd2134f8ebd4978950547c8a9b4ef))
* **fluentbit:** adds support for workers to syslog output ([#1874](https://github.com/fluent/fluent-operator/issues/1874)) ([4f0160c](https://github.com/fluent/fluent-operator/commit/4f0160cc50b37f4fefe4ce79f6cce57bd650e049))
* **fluentd:** add null output plugin ([5486405](https://github.com/fluent/fluent-operator/commit/5486405d298f98f4624d3d7ec021408a3b08b1be))
* **fluentd:** add pluginSortOrder field to control plugin [@id](https://github.com/id) sort behavior ([52c62b6](https://github.com/fluent/fluent-operator/commit/52c62b697266ad75d323a14dc1bdb81746996150))
* **helm/fluent-operator:** add option to disable rbac creation ([#1556](https://github.com/fluent/fluent-operator/issues/1556)) ([087a7da](https://github.com/fluent/fluent-operator/commit/087a7dab06295a84287f192afff1b7b5b1769624))
* **helm:** add namespaceOverride support to FluentBit chart ([af76698](https://github.com/fluent/fluent-operator/commit/af7669857f85f115e1baf9254cda4d7a2cb72a9f)), closes [#1918](https://github.com/fluent/fluent-operator/issues/1918)
* **helm:** expose args and command attributes for FluentBit CRD ([15042f5](https://github.com/fluent/fluent-operator/commit/15042f59f830d1ef88b38cab27ceec683e0e6c2b))
* **helm:** expose args and command attributes for FluentBit CRD ([bbc0fa3](https://github.com/fluent/fluent-operator/commit/bbc0fa3a67c6e2bed3bce682496f19ef198f43f8))
* improve pipelines and add documents ([dd91ab5](https://github.com/fluent/fluent-operator/commit/dd91ab526453dfdbb7706b2bbb1ec8fb48d6a003))
* release 3.3.0 ([6cbb560](https://github.com/fluent/fluent-operator/commit/6cbb560e437395b6e80b770b9db6c89d0f107498))
* **roles:** Allow to change name of serviceAccount, clusterRole and clusterRoleBinding ([#1748](https://github.com/fluent/fluent-operator/issues/1748)) ([787d2df](https://github.com/fluent/fluent-operator/commit/787d2df25f096d11571d263422841e289c366708))
* support fluentbit tail offsetKey parameters ([#1437](https://github.com/fluent/fluent-operator/issues/1437)) ([a12acde](https://github.com/fluent/fluent-operator/commit/a12acde64d4f83bc197a7d1594438d271aeb68d4))
* support lua filter in namespaced CRD ([88a1614](https://github.com/fluent/fluent-operator/commit/88a1614456f69a64019f502b072ba517f713d180))
* support rollout restart for daemonset and statefulset ([dbb6848](https://github.com/fluent/fluent-operator/commit/dbb6848692e87bc96125eb0b95cf0be8c6bd0fa7))
* update pr as requested ([9dd2abf](https://github.com/fluent/fluent-operator/commit/9dd2abf30d1a4a430a40afe95ec25edc557bdfbe))


### Bug Fixes

* add signoff to release pr ([66c107c](https://github.com/fluent/fluent-operator/commit/66c107c62d520e2173e0b1e114a9d69ac390e64f))
* correct parameter name from ca_certPath to ca_cert_path ([fe64c66](https://github.com/fluent/fluent-operator/commit/fe64c668a09009248b6f14f6db0a950d3e25e975))
* correct parameter name from client_certAuth to client_cert_auth ([4b15c26](https://github.com/fluent/fluent-operator/commit/4b15c26337ae1b1b8236fafe3bdaa1d8c29f4246)), closes [#1819](https://github.com/fluent/fluent-operator/issues/1819)
* **crd:** add `properties: {}` to logfmt parser to prevent null config from crashing fluent-bit ([deb8c0b](https://github.com/fluent/fluent-operator/commit/deb8c0b61355848193c5bbd63503ac5646a9f03a))
* **crd:** disallow null values for logfmt parser to prevent fluent-bit crash ([0ee3330](https://github.com/fluent/fluent-operator/commit/0ee3330043b6e97a5a03afeef556b421ae431de3))
* **crd:** disallow null values for logfmt parser to prevent fluent-bit crash ([e3f8a50](https://github.com/fluent/fluent-operator/commit/e3f8a50ea7ced27d8fc5d6c8d17d2fdb83e17900))
* **crd:** disallow null values for logfmt parser to prevent fluent-bit crash ([6c79dfd](https://github.com/fluent/fluent-operator/commit/6c79dfdce9831b2892616c2b42ae257dcb1ce896))
* **crd:** disallow null values for logfmt parser to prevent fluent-bit crash ([8f2198e](https://github.com/fluent/fluent-operator/commit/8f2198efa58bb16a9409f0aba83831e4868ba710))
* **doc:** open_search.md referencing elasticsearch name ([#1408](https://github.com/fluent/fluent-operator/issues/1408)) ([17d8068](https://github.com/fluent/fluent-operator/commit/17d8068794ac80c9097b42a60a4b5a0c2b178d6a))
* fix pipeline bugs and improve the validation ([a4180d4](https://github.com/fluent/fluent-operator/commit/a4180d4128ff73b40619f3b561526b027a3930cf))
* fix the e2e test script for fluentd ([#1791](https://github.com/fluent/fluent-operator/issues/1791)) ([a77cbef](https://github.com/fluent/fluent-operator/commit/a77cbef92e5bd518e5082a8d5ac91189c948423a))
* **fluent-operator:** broken link about nodeselector ([#1626](https://github.com/fluent/fluent-operator/issues/1626)) ([8a954f8](https://github.com/fluent/fluent-operator/commit/8a954f81dc2e195bdae763a737ffc60b396e03b5))
* **fluentbitconfig:** hash-based compare to prevent unnecessary updates ([c4ee008](https://github.com/fluent/fluent-operator/commit/c4ee008da234bc1ef528e8946d87ec87bad2e6d6))
* **fluentbitconfig:** hash-based compare to prevent unnecessary updates ([19cdbac](https://github.com/fluent/fluent-operator/commit/19cdbac7376497088a5a30c1a9342cb4884d40cc))
* Invalid reference ([5fe89ee](https://github.com/fluent/fluent-operator/commit/5fe89ee30323d1efa9d098c3c6e40e29c2470dc4))
* missing cloudAuth/cloudId pair inserts ([2f1c90b](https://github.com/fluent/fluent-operator/commit/2f1c90b35e43c2b257559039e3c24775e0a3587d))
* missing cloudAuth/cloudId pair inserts ([842c7e2](https://github.com/fluent/fluent-operator/commit/842c7e27dfe3d7af515c5bab59be35d2e42d21f7))
* remove quote filter from boolean disableLogVolumes in helm template ([5ff5e89](https://github.com/fluent/fluent-operator/commit/5ff5e892a7a0a02acb09fdaeb8b1bf2f64c1df50))
* remove quote filter from boolean disableLogVolumes in helm template ([eab0391](https://github.com/fluent/fluent-operator/commit/eab0391cebd3223400f9e0fbe7ea810220dcc84c)), closes [#1871](https://github.com/fluent/fluent-operator/issues/1871)
* Update outdated crds ([254c687](https://github.com/fluent/fluent-operator/commit/254c6877aa673baa9ee537fa4efff90a3a7603cd))
* use fully-qualified DNS name in Fluent Bit ClusterOutput ([2b4eabd](https://github.com/fluent/fluent-operator/commit/2b4eabd2122df0b4cc2d39b626f2cd41555cc849)), closes [#1794](https://github.com/fluent/fluent-operator/issues/1794)

## 3.7.0 / 2026-02-27

## Features

- Add more parameters to opensearch output plugin by @discostur in https://github.com/fluent/fluent-operator/pull/1785
- feat: add E2E deployment test for Fluentd by @ishaanxgupta in https://github.com/fluent/fluent-operator/pull/1849
- feat: add storage.total_limit_size support to http output by @JeelDasvani in https://github.com/fluent/fluent-operator/pull/1865
- Addition of rdkafka gem to support rdkafka_group for fluent-plugin-kafka by @suckowbiz in https://github.com/fluent/fluent-operator/pull/1868
- feat(fluentbit): add support for multiline_buffer_limit configuration by @eatmyrust in https://github.com/fluent/fluent-operator/pull/1877

## Dependencies

- build(deps): Bump sigs.k8s.io/controller-runtime from 0.22.4 to 0.23.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1851
- build(deps): Bump sigs.k8s.io/controller-runtime from 0.23.0 to 0.23.1 by @dependabot in https://github.com/fluent/fluent-operator/pull/1855
- build(deps): Bump marcofranssen/setup-kubectl from 2.0.0 to 2.1.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1856
- build(deps): Bump actions/setup-go from 6.0.0 to 6.2.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1857
- build(deps): Bump docker/login-action from 3.6.0 to 3.7.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1858
- build(deps): Bump renovatebot/github-action from 44.2.2 to 46.0.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1859
- build(deps): Bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot in https://github.com/fluent/fluent-operator/pull/1860
- build(deps): Bump github.com/onsi/gomega from 1.39.0 to 1.39.1 by @dependabot in https://github.com/fluent/fluent-operator/pull/1861
- build(deps): Bump github.com/onsi/ginkgo/v2 from 2.27.5 to 2.28.1 by @dependabot in https://github.com/fluent/fluent-operator/pull/1862
- build(deps): Bump the k8s-io group across 1 directory with 3 updates by @dependabot in https://github.com/fluent/fluent-operator/pull/1872

## Enhancements

- Bump fluent-bit to 4.2.3 by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1880
- Bump fluentd to v1.19.2 by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1879

## New Contributors

- @ishaanxgupta made their first contribution in https://github.com/fluent/fluent-operator/pull/1849
- @JeelDasvani made their first contribution in https://github.com/fluent/fluent-operator/pull/1865
- @suckowbiz made their first contribution in https://github.com/fluent/fluent-operator/pull/1868
- @eatmyrust made their first contribution in https://github.com/fluent/fluent-operator/pull/1877

**Full Changelog**: https://github.com/fluent/fluent-operator/compare/v3.6.0...v3.7.0

## 3.6.0 / 2026-01-16

### Features

- helm: Allow ports configuration for fluent-bit via operator by @promasu in https://github.com/fluent/fluent-operator/pull/1743
- Add Tag parameter to fluentbit syslog input by @LeonLow97 in https://github.com/fluent/fluent-operator/pull/1744
- feat(roles): Allow to change name of serviceAccount, clusterRole and clusterRoleBinding by @kiblik in https://github.com/fluent/fluent-operator/pull/1748
- Support setting CONTAINER_LOG_PATH via an environment variable by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1773
- helm-chart: Add ability to configure additional rbac for fluent-operator cluster-role by @ben-dov in https://github.com/fluent/fluent-operator/pull/1806
- feat(fluentbit): add enable_flb_null to fluentbit filter params by @CharlieR-o-o-t in https://github.com/fluent/fluent-operator/pull/1822
- Add storage.total_limit_size to OpenTelemetry output plugin by @sugaf1204 in https://github.com/fluent/fluent-operator/pull/1823
- feat(fluentbit): add scheduler.base and scheduler.cap Service config by @mbdeveci in https://github.com/fluent/fluent-operator/pull/1842

### Enhancements

- Update image to v3.5.0 in setup.yaml by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1742
- ci: remove scan-docker-image-action workflow by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1752
- ci: remove clone-docker-image-action CI workflow by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1751
- refactor: switch to reusable pointer conversion method in utils packa… by @LeonLow97 in https://github.com/fluent/fluent-operator/pull/1750
- ci: Do not push images on pull requests  by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1756
- ci: Add arm64 makefile targets. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1755
- helm-chart: Add Marco Franssen as maintainer by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1768
- fluentd: Bump fluentd to v1.19.1. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1769
- fluent-manager: Refactor CLI options parsing to separate object by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1776
- Build all files in cmd/fluent-manager by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1781
- ci/build: Copy and build all go files for fluent-manager by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1784
- Updates fluent-manager base image by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1789
- Bump go from 1.24.5 to 1.25.3 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1788
- helm-chart(v4): Use env var for setting CONTAINER_LOG_PATH, new default for containerRuntime by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1774
- helm(v4): Breaks fluentd-crds out into separate top-level chart by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1790
- Bump fluent-bit to 4.2.0 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1797
- chore(deps): update ghcr.io/fluent/fluent-operator/fluent-bit docker tag to v4.2.0 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1798
- helm(v4): Breaks fluent-bit-crds out into separate top-level chart by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1795
- Remove init containers from deployment/adds env ConfigMaps in setup.yaml by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1792
- chore(deps): Update ginkgo from 2.23.4 to 2.27.2 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1799
- chore(deps): Update operator-sdk from v1.41.1 to v1.42.0 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1800
- makefile: Remove unused variable FD_IMG_BASE by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1802
- chore(deps): Bump kind from 0.17.0 to 0.30.0 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1801
- helm: Align crds charts appVersion with operator version by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1803
- Bump fluent-bit to 4.2.2 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1840

### Dependencies

- build(deps): Bump docker/metadata-action from 5.7.0 to 5.8.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1760
- build(deps): Bump marcofranssen/setup-kubectl from 1.3.0 to 2.0.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1759
- build(deps): Bump docker/login-action from 3.4.0 to 3.6.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1757
- build(deps): Bump renovatebot/github-action from 43.0.14 to 43.0.19 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1758
- build(deps): Bump sigs.k8s.io/yaml from 1.4.0 to 1.6.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1746
- build(deps): Bump github.com/onsi/ginkgo/v2 from 2.26.0 to 2.27.2 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1763
- build(deps): Bump golang.org/x/sync from 0.17.0 to 0.18.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1766
- build(deps): Bump github.com/go-openapi/errors from 0.22.3 to 0.22.4 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1767
- build(deps): Bump sigs.k8s.io/controller-runtime from 0.21.0 to 0.22.4 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1762
- build(deps): Bump the k8s-io group across 1 directory with 3 updates by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1602
- build(deps): Bump helm/kind-action from 1.12.0 to 1.13.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1811
- build(deps): Bump renovatebot/github-action from 43.0.19 to 44.0.5 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1808
- build(deps): Bump docker/metadata-action from 5.8.0 to 5.10.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1807
- build(deps): Bump golangci/golangci-lint-action from 9.0.0 to 9.1.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1809
- build(deps): Bump helm/chart-testing-action from 2.7.0 to 2.8.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1810
- build(deps): Bump docker/setup-buildx-action from 3.11.1 to 3.12.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1830
- build(deps): Bump renovatebot/github-action from 44.0.5 to 44.2.2 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1829
- build(deps): Bump peter-evans/create-pull-request from 7 to 8 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1828
- build(deps): Bump actions/checkout from 5.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1826
- build(deps): Bump golangci/golangci-lint-action from 9.1.0 to 9.2.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1827
- build(deps): Bump golang.org/x/sync from 0.18.0 to 0.19.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1818
- build(deps): Bump github.com/onsi/ginkgo/v2 from 2.27.2 to 2.27.3 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1816
- build(deps): Bump github.com/go-openapi/errors from 0.22.4 to 0.22.5 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1815
- build(deps): Bump github.com/onsi/gomega from 1.38.2 to 1.38.3 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1817
- build(deps): Bump the k8s-io group across 1 directory with 3 updates by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1821
- build(deps): Bump github.com/onsi/gomega from 1.38.3 to 1.39.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1836
- build(deps): Bump github.com/go-openapi/errors from 0.22.5 to 0.22.6 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1835
- build(deps): Bump github.com/onsi/ginkgo/v2 from 2.27.3 to 2.27.4 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1837

### Bugfixes

- fix the es httpUser & httpPassword by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1775
- Fix ClusterParser/ClusterMultilineParser namespace filtering bug (#1778) by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1779
- fluentd: Fix docker tag by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1770
- fix fluentd filter / output config by @discostur in https://github.com/fluent/fluent-operator/pull/1783
- fix: use fully-qualified DNS name in Fluent Bit ClusterOutput by @snoop123 in https://github.com/fluent/fluent-operator/pull/1796
- fix: fix the e2e test script for fluentd by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1791
- fix: correct parameter name from client_certAuth to client_cert_auth by @hs0303kr in https://github.com/fluent/fluent-operator/pull/1820

## New Contributors

- @promasu made their first contribution in https://github.com/fluent/fluent-operator/pull/1743
- @LeonLow97 made their first contribution in https://github.com/fluent/fluent-operator/pull/1744
- @snoop123 made their first contribution in https://github.com/fluent/fluent-operator/pull/1796
- @ben-dov made their first contribution in https://github.com/fluent/fluent-operator/pull/1806
- @hs0303kr made their first contribution in https://github.com/fluent/fluent-operator/pull/1820
- @mbdeveci made their first contribution in https://github.com/fluent/fluent-operator/pull/1842

## 3.5.0 / 2025-10-24

### Features

* Support both IPv4 and IPv6 addresses in http_listen configuration by @damyan in https://github.com/fluent/fluent-operator/pull/1616
* allow s3 output plugin to get keys from secrets by @v-davegillies-upscale in https://github.com/fluent/fluent-operator/pull/1688
* feat: add servicemonitor for fluent-operator to helm chart by @dennis-ge in https://github.com/fluent/fluent-operator/pull/1677
* add ClusterFirstWithHostNet for kubeedge fluentbit by @Abirdcfly in https://github.com/fluent/fluent-operator/pull/1726
* Add fields to AzureBlob output plugin by @BHYub in https://github.com/fluent/fluent-operator/pull/1727
* Allow setting logfmt parser options by @cosmastech in https://github.com/fluent/fluent-operator/pull/1637
* Add `workers` param for s3 output by @hercynium in https://github.com/fluent/fluent-operator/pull/1647

### Enhancements

* Make fluentbit livenessProbe more flexible by @CharlieR-o-o-t in https://github.com/fluent/fluent-operator/pull/1628
* Use unique names for Fluentbit/Fluentd controllers. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1736
* chore(deps): update ghcr.io/fluent/fluent-operator/fluent-bit docker tag to v4.1.1 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1738
* Re-factor build workflow for fluent-operator. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1737
* Fix dupl warnings by @u5surf in https://github.com/fluent/fluent-operator/pull/1735
* Fix error handling by @sugaf1204 in https://github.com/fluent/fluent-operator/pull/1666
* feat(fluentbit): add text_payload_key to stackdriver by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1669
* Add golang-ci configuration matching with latest operator SDK by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1704
* Update generated files by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1705
* make tls config in elastic more clearer by @smallc2009 in https://github.com/fluent/fluent-operator/pull/1645
* Bump fluent-bit-crds and fluentd-crds sub-charts to 3.4.2. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1654
* ci: Fix "ct lint" action  by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1680
* Add golangci lint and resolve linter warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1703
* Fix Docker warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1706
* Fix goconst linter warnings #1707 by @u5surf in https://github.com/fluent/fluent-operator/pull/1711
* Fix cyclomatic complexity linter warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1708
* Resolve long line length linter warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1710
* bump chart by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1715
* Resolve some duplicate code linter warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1718
* Fix some `lll` warnings. by @u5surf in https://github.com/fluent/fluent-operator/pull/1720
* fluentd: Fix gocyclo warnings by @u5surf in https://github.com/fluent/fluent-operator/pull/1723
* Sanitize markdown by resolving linter warnings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1611
* Bumped chart-version by @ncauchois in https://github.com/fluent/fluent-operator/pull/1596
* helm-chart: patch 3.4 release by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1623
* docs: add link to label-router project by @csatib02 in https://github.com/fluent/fluent-operator/pull/1627
* Update fluentbit-fluentBit.yaml to address issue 1635 by @g1franc in https://github.com/fluent/fluent-operator/pull/1636
* ClusterInput/ClusterOutput helm chart changes  by @CharlieR-o-o-t in https://github.com/fluent/fluent-operator/pull/1642
* Validate region and its value in Kinesis Output plugin by @smallc2009 in https://github.com/fluent/fluent-operator/pull/1644

### Dependencies

* chore(deps): update ghcr.io/fluent/fluent-operator/fluent-operator docker tag to v3.4.0 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1617
* build(deps): Bump aquasecurity/trivy-action from 0.30.0 to 0.33.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1676
* build(deps): Bump renovatebot/github-action from 41.0.22 to 43.0.10 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1675
* build(deps): Bump docker/setup-buildx-action from 3.10.0 to 3.11.1 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1650
* build(deps): Bump docker/build-push-action from 6.16.0 to 6.18.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1630
* build(deps): Bump actions/setup-go from 5.4.0 to 5.5.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1629
* build(deps): Bump azure/setup-helm from 4.3.0 to 4.3.1 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1695
* build(deps): Bump renovatebot/github-action from 43.0.10 to 43.0.14 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1697
* build(deps): Bump aquasecurity/trivy-action from 0.33.0 to 0.33.1 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1694
* build(deps): Bump golang.org/x/sync from 0.14.0 to 0.17.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1686
* build(deps): Bump github.com/oklog/run from 1.1.0 to 1.2.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1649
* build(deps): Bump github.com/go-logr/logr from 1.4.2 to 1.4.3 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1632
* build(deps): Bump actions/checkout from 4.2.2 to 5.0.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1698
* build(deps): Bump actions/setup-go from 5.5.0 to 6.0.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1696
* build(deps): Bump github.com/go-openapi/errors from 0.22.1 to 0.22.3 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1712
* Bump fluent-bit to 4.0.11 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1691
* Bump fluent-bit to 4.0.9 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1683
* Bump docker builds to Go v1.24.5 by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1684
* build(deps): Bump github.com/onsi/ginkgo/v2 from 2.23.4 to 2.26.0 by @dependabot[bot] in https://github.com/fluent/fluent-operator/pull/1724
* Bump fluent-bit to 4.1.0 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1699
* Bump fluent-bit to 4.1.1 by @github-actions[bot] in https://github.com/fluent/fluent-operator/pull/1729
* Bump fluentd to v1.19.0. by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1730
* Update operator-sdk to v1.41.1 according to migrations by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1702
* build(deps): bump golang to 1.24.5 by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1665

### Bugfixes

* fix(fluent-operator): broken link about nodeselector by @leehosu in https://github.com/fluent/fluent-operator/pull/1626
* Fix helm chart linting errors by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1656
* fix: Invalid reference by @sousa-miguel in https://github.com/fluent/fluent-operator/pull/1643
* fix: fix ci check error due to shellcheck by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1668

## New Contributors
* @ncauchois made their first contribution in https://github.com/fluent/fluent-operator/pull/1596
* @damyan made their first contribution in https://github.com/fluent/fluent-operator/pull/1616
* @leehosu made their first contribution in https://github.com/fluent/fluent-operator/pull/1626
* @csatib02 made their first contribution in https://github.com/fluent/fluent-operator/pull/1627
* @g1franc made their first contribution in https://github.com/fluent/fluent-operator/pull/1636
* @cosmastech made their first contribution in https://github.com/fluent/fluent-operator/pull/1637
* @hercynium made their first contribution in https://github.com/fluent/fluent-operator/pull/1647
* @sousa-miguel made their first contribution in https://github.com/fluent/fluent-operator/pull/1643
* @sugaf1204 made their first contribution in https://github.com/fluent/fluent-operator/pull/1666
* @v-davegillies-upscale made their first contribution in https://github.com/fluent/fluent-operator/pull/1688
* @u5surf made their first contribution in https://github.com/fluent/fluent-operator/pull/1711
* @BHYub made their first contribution in https://github.com/fluent/fluent-operator/pull/1727
* @Abirdcfly made their first contribution in https://github.com/fluent/fluent-operator/pull/1726

## 3.4.0 / 2025-05-08

### Features

- feat(helm/fluent-operator): add option to disable rbac creation by @gbloquel in https://github.com/fluent/fluent-operator/pull/1556
- Added support for deploying multiple fluentbit collector replicas by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1561
- feat(fluentd): add null output plugin by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1578
- adding support for Syslog over TLS by @matelang in https://github.com/fluent/fluent-operator/pull/1603
- Add structured metadata support for Loki output plugin by @error9098x in https://github.com/fluent/fluent-operator/pull/1579
- expose Enable_Chunk_Trace in the crd, enabling TAP debuging by @danielpodwysocki in https://github.com/fluent/fluent-operator/pull/1588
- feat(charts): Add ability for custom `positionDB` for `FluentBit` by @kiblik in https://github.com/fluent/fluent-operator/pull/1548
- Added the ability to specify Fluentd service type by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1564
- Added the ability to set `Use_Tag_For_Meta` on fluentbit kubernetes filter by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1565
- Add support for compression to the Fluentd HTTP output plugin by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1560
- Added the ability to set `DB.locking` on fluentbit tail inputs by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1567
- Added the ability to set `Owner_References` on fluentbit kubernetes filter by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1566

### Enhancements

- Update fluent-operator-clusterRole.yaml by @duj4 in https://github.com/fluent/fluent-operator/pull/1502
- Pin GitHub actions on commit hash according to best practices by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1513
- Use go.mod version in workflows by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1514
- Move dash so that labelKeys and removeKeys on separate line by @heytrav in https://github.com/fluent/fluent-operator/pull/1509
- makefile: Remove chmod+x by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1521
- gitignore: remove gitignore file and move content to .gitignore by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1519
- editorconfig: Add .editorconfig to ensure files are formatted consistently by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1518
- go-vet: Fix the Go vet findings by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1517
- actions: Remove cache action for Go by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1528
- hack: Fix shellcheck findings in bash scripts by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1527
- chore: update watcher start log by @cw-Guo in https://github.com/fluent/fluent-operator/pull/1529
- Re-factors CI workflow for building & publishing fluent-bit image by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1531
- Update formatting based on prettier plugin by @truongnht in https://github.com/fluent/fluent-operator/pull/1536
- build-fb-image: Update release documentation by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1515
- Bump fluent-bit to 4.0.0 by @github-actions in https://github.com/fluent/fluent-operator/pull/1544
- Add renovate workflow to bump fluent-bit version by @truongnht in https://github.com/fluent/fluent-operator/pull/1535
- renovate wf: Runs renovate job on ubuntu-latest by @truongnht in https://github.com/fluent/fluent-operator/pull/1549
- helm-chart: Improve templates by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1555
- helm-chart: Streamline image values and usage by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1550
- Support setting fluent-bit bufferChunkSize for tail input by @truongnht in https://github.com/fluent/fluent-operator/pull/1569
- makefile: Update Makefile by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1571
- ci: Ensure all generated code is committed by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1570
- helm-chart: Prevent few more occasions of template injection by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1572
- charts/fluent-operator: Add `namespace` to the ServiceAccount by @TeddyAndrieux in https://github.com/fluent/fluent-operator/pull/1590
- ci: Ensure helm tests run on changes to the chart by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1597
- dependabot: Group the k8s.io/- dependency updates in single PR by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1594
- dependabot: Refactor docker ecosystem to new syntax by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1595
- Fix(doc): open_search.md referencing elasticsearch name by @Anghille in https://github.com/fluent/fluent-operator/pull/1408
- fix: Update outdated crds by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1605

### Dependencies

- actions: Pin setup-helm to v4.3.0 + Bump Helm to v3.17.2 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1520
- Bump fluent-bit to 3.2.9 by @github-actions in https://github.com/fluent/fluent-operator/pull/1511
- images: Align Go version to be 1.24.1 based on go.mod defined version by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1516
- build(deps): Bump actions/setup-go from 5.3.0 to 5.4.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1525
- build(deps): Bump actions/cache from 4.2.2 to 4.2.3 by @dependabot in https://github.com/fluent/fluent-operator/pull/1524
- build(deps): Bump aquasecurity/trivy-action from 0.29.0 to 0.30.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1523
- build(deps): Bump github.com/onsi/gomega from 1.34.2 to 1.36.3 by @dependabot in https://github.com/fluent/fluent-operator/pull/1533
- build(deps): Bump helm/chart-testing-action from 2.6.1 to 2.7.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1487
- fluent-bit: Bump fluent-bit from 3.2.9 to 3.2.10 by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1537
- dependencies: Update go dependencies by @marcofranssen in https://github.com/fluent/fluent-operator/pull/1552
- Bump fluent-bit to 4.0.1 by @github-actions in https://github.com/fluent/fluent-operator/pull/1584
- build(deps): Bump docker/build-push-action from 6.15.0 to 6.16.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1599
- build(deps): Bump renovatebot/github-action from 41.0.13 to 41.0.22 by @dependabot in https://github.com/fluent/fluent-operator/pull/1598
- chore(deps): update ghcr.io/fluent/fluent-operator/fluent-bit docker tag to v4.0.1 by @github-actions in https://github.com/fluent/fluent-operator/pull/1585
- build(deps): Bump golang.org/x/sync from 0.13.0 to 0.14.0 by @dependabot in https://github.com/fluent/fluent-operator/pull/1604

### Bugfixes

- Fix Kubernetes Events DBSync config by @ZephireNZ in https://github.com/fluent/fluent-operator/pull/1546
- Add missing multiline ClusterFilter values by @discostur in https://github.com/fluent/fluent-operator/pull/1581
- (ci/fluentbit) fix: Adds permission to publish packages  by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1538
- (ci/fluentbit) fix: provide packages:write permission by @joshuabaird in https://github.com/fluent/fluent-operator/pull/1539
- Fixed nil pointer dereference (panic) when port numbers are unset by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1563
- Fix ClusterFluentBitConfig rendering in helm chart when using yaml configFileFormat by @truongnht in https://github.com/fluent/fluent-operator/pull/1573
- fix(crd): disallow null values for logfmt parser to prevent fluent-bit crash by @sandy2008 in https://github.com/fluent/fluent-operator/pull/1543
- Fix fluentbit service selector not using pod labels when defined by @solidDoWant in https://github.com/fluent/fluent-operator/pull/1575

## New Contributors

- @duj4 made their first contribution in https://github.com/fluent/fluent-operator/pull/1502
- @marcofranssen made their first contribution in https://github.com/fluent/fluent-operator/pull/1513
- @heytrav made their first contribution in https://github.com/fluent/fluent-operator/pull/1509
- @sandy2008 made their first contribution in https://github.com/fluent/fluent-operator/pull/1543
- @ZephireNZ made their first contribution in https://github.com/fluent/fluent-operator/pull/1546
- @kiblik made their first contribution in https://github.com/fluent/fluent-operator/pull/1548
- @gbloquel made their first contribution in https://github.com/fluent/fluent-operator/pull/1556
- @solidDoWant made their first contribution in https://github.com/fluent/fluent-operator/pull/1563
- @discostur made their first contribution in https://github.com/fluent/fluent-operator/pull/1581
- @danielpodwysocki made their first contribution in https://github.com/fluent/fluent-operator/pull/1588
- @TeddyAndrieux made their first contribution in https://github.com/fluent/fluent-operator/pull/1590
- @matelang made their first contribution in https://github.com/fluent/fluent-operator/pull/1603
- @error9098x made their first contribution in https://github.com/fluent/fluent-operator/pull/1579
- @Anghille made their first contribution in https://github.com/fluent/fluent-operator/pull/1408

## 3.3.0 / 2025-02-27

### Features

- Add skip empty lines in tail input (#1352) @smallc2009
- Update the module path to github.com/fluent/fluent-operator/v3 (#1355) @jiuxia211
- Update fluentd image references (#1357) @reegnz
- Update fluent-bit to 3.1.8 (#1356) @reegnz
- Remove influxdb host validation in ClusterOutput (#1363) @smallc2009
- Add release-tool workflow to generate release PR (#1362) @cw-Guo
- Align CRDs with fluentbit out_azure (#1371) @felfa01
- Support rollout restart for daemonset and statefulset (#1375) @cw-Guo
- Add namespaceClusterFbCfg to ClusterFluentBitConfig custom resource (#1382) @btalakola
- Add affinity support for fluent-operator deployment (#1401) @smallc2009
- Add support for logs_body_key parameter on Opentelemetry output (#1411) @yilmazo
- Add HostAliases support to Fluent Bit and Fluentd specifications (#1413) @MioOgbeni
- Add rdkafka gem installation to Dockerfiles for fluent-watcher (#1415) @MioOgbeni
- Add filter ordinals (#1386) @reegnz
- Support fluentbit tail offsetKey parameters (#1437) @cw-Guo
- Add additional params for input & output APIs and retry_limit for default loki output (#1442) @chrono2002
- Add VERSION file for fluentbit image (#1447) @cw-Guo
- Add pipeline to bump fluent bit version (#1448) @cw-Guo
- Add envFrom support for fluentd daemonset and statefulsets (#1458) @thapabishwa
- Add livenessProbe to FluentBit template (#1460) @CharlieR-o-o-t
- Add support for reload_after, sniffer_class_name es output parameters (#1462) @penekk

### ENHANCEMENT

- Fix indentation bug (#1360) @harshvora10101
- Fix documentation links (#1361) @reegnz
- Update helm chart version and clarify helm-related docs (#1378) @joshuabaird
- Add README to Helm chart (#1381) @joshuabaird
- Change fluentbit flushSeconds type to float64 (#1406) @jjsiv
- Improve pipelines and add documents (#1450) @cw-Guo
- Support setting configFileFormat in helmchart (#1466) @truongnht
- Bump fluent-bit to 3.2.5 (#1464) @github-actions
- Re-factor fluentd CI workflows (#1472) @joshuabaird
- Update fluentd to v1.17.1 (#1478) @joshuabaird

### Dependencies

- Bump golang from 1.22.6-alpine3.19 to 1.23.2-alpine3.19 in /cmd/fluent-manager (#1369) @dependabot
- Bump golang from 1.22.6-alpine3.19 to 1.23.2-alpine3.19 in /cmd/fluent-watcher/fluentbit (#1368) @dependabot
- Bump golang from 1.22.6-alpine3.19 to 1.23.2-alpine3.19 in /cmd/fluent-watcher/fluentd (#1367) @dependabot
- Bump golang from 1.22.4 to 1.23.1 in /docs/best-practice/forwarding-logs-via-http (#1366) @dependabot
- Bump github.com/onsi/gomega from 1.34.1 to 1.34.2 (#1331) @dependabot
- Bump golang from 1.23.1 to 1.23.4 in /docs/best-practice/forwarding-logs-via-http (#1446) @dependabot
- Bump helm/kind-action from 1.10.0 to 1.12.0 (#1445) @dependabot
- Bump aquasecurity/trivy-action from 0.24.0 to 0.29.0 (#1426) @dependabot
- Bump golang from 1.23.2-alpine3.19 to 1.23.4-alpine3.19 in /cmd/fluent-watcher/fluentbit (#1429) @dependabot
- Bump golang from 1.23.2-alpine3.19 to 1.23.4-alpine3.19 in /cmd/fluent-manager (#1430) @dependabot
- Bump golang from 1.23.2-alpine3.19 to 1.23.4-alpine3.19 in /cmd/fluent-watcher/fluentd (#1431) @dependabot
- Bump alpine from 3.20 to 3.21 in /cmd/fluent-watcher/fluentd (#1434) @dependabot
- Bump arm64v8/ruby from 3.3-slim-bullseye to 3.4-slim-bullseye in /cmd/fluent-watcher/fluentd (#1443) @dependabot
- Bump actions/checkout from 3 to 4 (#1394) @dependabot
- Bump github.com/fsnotify/fsnotify from 1.7.0 to 1.8.0 (#1396) @dependabot
- Bump golang.org/x/net from 0.28.0 to 0.33.0 (#1467) @dependabot

### BUGFIX

- Fix missing cloudAuth/cloudId pair inserts (#1463) @penekk

## New Contributors

- @harshvora10101 made their first contribution in #1360
- @btalakola made their first contribution in #1382
- @yilmazo made their first contribution in #1411
- @thapabishwa made their first contribution in #1458
- @CharlieR-o-o-t made their first contribution in #1460
- @penekk made their first contribution in #1462
- @truongnht made their first contribution in #1466

## 3.2.0 / 2024-09-21

### Features

- Expose args and command attributes for FluentBit CRD (#1350) @reegnz
- Add option to disable operator resources in Helm chart (#1348) @jiuxia211
- Support lua filter in namespaced CRD (#1342) @cw-Guo
- Add cloudAuthSecret & awsAuthSecret (#1338) @cw-Guo
- Add exec wasi input plugin (#1326) @jiuxia211
- Add wasm filter piugin (#1325) @jiuxia211
- Expose lua filter type_array_key parameter (#1323) @reegnz
- Support storage.total_limit_size in syslog plugin (#1318) @jk-mob
- Expose fluentbit init-container values in helm chart (#1320) @RajatPorwal5
- Add logs_body_key_attributes option for OpenTelemetry output plugin (#1322) @LKummer
- Add log to metrics plugin (#1305) @Athishpranav200

### ENHANCEMENT

- Update fluentbit to 3.1.7 (#1329) @jiuxia211

### BUGFIX

- Fix assignment to entry in nil map when --watch-namespaces flag is provided (#1334) @alexandrevilain
- Fix annotations too long issue (#1309) @cw-Guo

## 3.1.0 / 2024-08-14

### Features

- Render ConfigMap only if key is not empty string (#1299) @dex4er
- Set explicit fluent-bit name label selector (#1293) @rmvangun
- Allow fluent-operator to watch Kubernetes events (#1277) @thomasgouveia
- add fluent bit config-reload via HTTP (#1286) @jiuxia211
- feat(fluentbit): add fluentbit input_udp plugin (#1267) @cw-Guo
- add tag and tag_from_uri for opentelemetry input plugin (#1255) @smallc2009
- add compression to opensearch output plugin (#1258) @smallc2009
- Support for patch release tags. (#1246) @joshuabaird
- Add missing fluent-bit config parameters (#1244) @reegnz

### ENHANCEMENT

- build(deps): Bump github.com/onsi/gomega from 1.33.1 to 1.34.1 (#1275) @dependabot
- build(deps): Bump github.com/go-logr/logr from 1.4.1 to 1.4.2 (#1271) @dependabot
- build(deps): Bump k8s.io/klog/v2 from 2.120.1 to 2.130.1 (#1272) @dependabot
- build(deps): Bump aquasecurity/trivy-action from 0.23.0 to 0.24.0 (#1279) @dependabot
- build(deps): Bump golang.org/x/sync from 0.7.0 to 0.8.0 (#1283) @dependabot
- build(deps): Bump golang from 1.22.5-alpine3.19 to 1.22.6-alpine3.19 in /cmd/fluent-manager (#1288) @dependabot
- build(deps): Bump sigs.k8s.io/controller-runtime from 0.18.4 to 0.18.5 (#1295) @dependabot
- build(deps): Bump golang from 1.22.5-alpine3.19 to 1.22.6-alpine3.19 in /cmd/fluent-watcher/fluentbit (#1289) @dependabot
- build(deps): Bump golang from 1.22.5-alpine3.19 to 1.22.6-alpine3.19 in /cmd/fluent-watcher/fluentd (#1290) @dependabot
- update fluentbit to v3.1.4 (#1282) @jiuxia211
- Mention multiline parser CRDs in README (#1280) @reegnz
- build(deps): Bump github.com/go-openapi/errors from 0.20.4 to 0.22.0 (#1274) @dependabot
- build(deps): Bump golang from 1.22.0-alpine3.19 to 1.22.5-alpine3.19 in /cmd/fluent-watcher/fluentd (#1260) @dependabot
- build(deps): Bump golang from 1.22.0-alpine3.19 to 1.22.5-alpine3.19 in /cmd/fluent-watcher/fluentbit (#1261) @dependabot
- build(deps): Bump golang from 1.22.0-alpine3.19 to 1.22.5-alpine3.19 in /cmd/fluent-manager (#1262) @dependabot
- build(deps): Bump fluent/fluent-bit from 3.1.3-debug to 3.1.4-debug in /cmd/fluent-watcher/fluentbit (#1266) @dependabot
- build(deps): Bump fluent/fluent-bit from 3.1.2-debug to 3.1.3-debug in /cmd/fluent-watcher/fluentbit (#1245) @dependabot
- build(deps): Bump golang from 1.22.3 to 1.22.4 in /docs/best-practice/forwarding-logs-via-http (#1227) @dependabot
- build(deps): Bump k8s.io/client-go from 0.26.3 to 0.30.3 (#1254) @dependabot
- build(deps): bump k8s.io/client-go, k8s.io/apimachinery, k8s.io/api, … (#1251) @jiuxia211
- Bump fluentbit to 3.1.2. (#1240) @joshuabaird
- build(deps): Bump fluent/fluent-bit from 3.1.0-debug to 3.1.2-debug in /cmd/fluent-watcher/fluentbit (#1238) @dependabot

### BUGFIX

- bug: Allows to render net properties for outputs (#1298) @dex4er
- BUG: re-add accidently removed flag.Parse (#1294) @developer-guy
- Fix service monitor label selector scope (#1284) @rmvangun
- fix(rbac): Add missing rbac rules for namespaced fluentbit (#1265) @alexandrevilain
- Fixes "build fluent operator" CI workflow (#1263) @joshuabaird
- Fixes fluentd/fluent-bit image build CI workflows (#1259) @joshuabaird
- Fix release name on fluentbit output loki (#1248) @yildizozan

## 3.0.0 / 2024-07-09

### Features

- Feat: add daemonset terminationGracePeriodSeconds (#1204) @smallc2009
- Feat: add kubernetes events input plugin (#1209) @smallc2009
- Feat: support yaml config file (#1208) @cw-Guo
- Feat(helm): respect helm release namespace setting (#1214) @reegnz
- Feat: Adding Fluentbit's unified networking interface (#1217) @localleon
- Feat: add elasticsearch options (#1220) @bakervos
- Feat: add rbacRules to values.yaml with events watching as fixed permissions (#1223) @SvenThies
- Feat: add 'sslVerify' to opensearch output (#1226) @zmw85
- Feat: add bearer token auth for loki (#1224) @raynay-r

### ENHANCEMENT

- Adding instructions on how to set run operator for developement (#1216) @localleon
- Templatize ServiceMonitor (#1218) @smallc2009
- Update fluentbit to v3.1.0 (#1233) @wenchajun
- build(deps): Bump docker/build-push-action from 5 to 6 (#1228) @dependabot
- build(deps): Bump aquasecurity/trivy-action from 0.21.0 to 0.23.0 (#1229) @dependabot

### BUGFIX

- Fix: rewrite tag nil pointer reference (#1232) @cw-Guo
- Fix: fix the parsing of disableComponentControllers in helm (#1222) @mritunjaysharma394
- Fix(fluentd): add securityContext and podSecurityContext in values.yaml (#1230) @SvenThies
- Fix: fix parsersfile default parsers.conf path (#1225) @cw-Guo

## 2.9.0 / 2024-06-13

### Features

- Feat: Support elastic_data_stream (#1190) @fschlager
- Feat: Add storage total limit size to es plugin (#1196) @smallc2009
- Feat: Add tag parameter to forward output plugin (#1167) @fschlager
- Feat: Support datadog plugin api key to allow for secret injection (#1070) @nitintecg
- Feat: Add cloudId and cloudAuth parameters to elastic (#1169) @fschlager

### ENHANCEMENT

- Updates setup manifests to be compatible with v2.8.0 (#1161) @joshuabaird
- Update index.md (#1180) @lansaloni
- Upgrade fluentd to 1.17.0. (#1198) @joshuabaird
- Update fluentbit to v3.0.7 (#1199) @joshuabaird
- Update references to fluentd:1.17.0 image (#1200) @joshuabaird
- build(deps): Bump golang.org/x/net from 0.17.0 to 0.23.0 (#1140) @dependabot
- build(deps): Bump helm/kind-action from 1.9.0 to 1.10.0 (#1156) @dependabot
- build(deps): Bump alpine from 3.19 to 3.20 in /cmd/fluent-watcher/fluentd (#1179) @dependabot
- build(deps): Bump golang from 1.22.0 to 1.22.3 in /docs/best-practice/forwarding-logs-via-http (#1191) @dependabot
- build(deps): Bump aquasecurity/trivy-action from 0.13.1 to 0.21.0 (#1192) @dependabot

### BUGFIX

- Fix: missing inputs and clusterInputs CRDs in setup.yaml (#1144) (#1145) @antrema
- Fix: bugfix namespaced filters (#1143) @MarkusFreitag
- Fix: fix release cycles for fluentd and fluentbit images manually. (#1183) @sarathchandra24
- Fix: fix quotes for disable-component-controller argument string in fluent-operator deployment template. (#1160) @nickytd
- Fix: fix fluentd path issues. (#1195) @sarathchandra24
- Fix: fix fluent-bit image name. (#1201) @joshuabaird

## 2.8.0 / 2024-04-22

### Features

- Feat: feat: add multiline parser support for fluentbit (#1100) @ksdpmx
- Feat: feat: enforce Fluentd tests (#1110) @antrema
- Feat: feat: implement SecretLoader as interface and enforce Fluentd tests u… (#1109) @antrema
- Feat: namespaced tag re_emitter parameters support (#1085) @chrono2002
- Feat: LUA filter inline code support (#1081) @chrono2002
- Feat: feat(disableLogVolumes): expose disableLogVolumes in helm chart (#1082) @L1ghtman2k
- Feat: feat(chart): Add operator.extraArgs to add extra args to the fluent-operator container (#1074) @alexandrevilain
- Feat: feat(tls): allow overwriting tls for s3  (#1078) @L1ghtman2k
- Feat: feat: Emitter storage_type and mem_buf_limit config (#1069) @chrono2002
- Feat: Rework fluent-bit-watcher and make use of the hot-reload mechanism (#1051) @markusthoemmes
- Feat: Add clusterinput tail resource to support setting bufferMaxSize (#1052) @opencmit2
- Feat: feat(1062): Configure logLevel in ClusterFluentBitConfig (#1063) @dennis-ge
- Feat: feat: support s3 server side encryption (#1039) @cw-Guo

### ENHANCEMENT

- Helm multiline passer template and usage (#1138) @onecer
- make lua scripts `code` and `script` optional (#1129) @onecer
- MultilineParser achieve an effect similar to embedding by using anonymous structs (#1133) @onecer
- helm template fluentbit output es support logstashPrefixKey (#1119) @onecer
- Add Profile field for Fluent bit S3 output (#1127) @jeff303
- auto gen plugins documentation directory (#1121) @onecer
- build(deps): Bump google.golang.org/protobuf from 1.28.1 to 1.33.0 (#1091) @dependabot
- build(deps): Bump actions/cache from 3 to 4 (#1055) @dependabot
- build(deps): Bump actions/setup-go from 4 to 5 (#1034) @dependabot
- build(deps): Bump sigs.k8s.io/yaml from 1.3.0 to 1.4.0 (#1028) @dependabot
- build(deps): Bump golang from 1.21.4 to 1.22.0 in /docs/best-practice/forwarding-logs-via-http (#1077) @dependabot
- build(deps): Bump helm/kind-action from 1.8.0 to 1.9.0 (#1076) @dependabot
- build(deps): Bump azure/setup-helm from 3 to 4 (#1075) @dependabot
- build(deps): Bump actions/setup-python from 4 to 5 (#1035) @dependabot
- build(deps): Bump arm64v8/ruby from 3.2-slim-bullseye to 3.3-slim-bullseye in /cmd/fluent-watcher/fluentd (#1032) @dependabot
- HostNetwork DNS Policy (#1101) @opp-svega
- adds servicemonitor (#1089) @chrono2002
- push image to multiple registry (#1079) @sarathchandra24
- fluentbit/output/elasticsearch: Add writeOperation option (#1080) @icy
- Bump fluent-bit to 2.2.2 (#1053) @markusthoemmes
- Bump Golang version to 1.21 and replace slice utils with stdlib (#1049) @markusthoemmes
- Add stackdriver output to the Helm Chart (#1040) @UgurcanAkkok

### BUGFIX

- Fix: Passing variables to es output config is fixed (#1099) @aido93
- fix fluent-operator clusterrole in manifests directory (#1098) @Cajga
- fix: delete remaining debug traces (#1107) @antrema
- fix: ordered fluentd-config #1104 (#1106) @antrema
- Fix 1090: Path issues (#1093) @sarathchandra24
- fix: no Path default value for memory buffer #1103 (#1105) @antrema
- fix build args fluentd image (#1095) @sarathchandra24
- Fix: attach latest tag to images - DockerHub synchronize with GHCR (#1086) @sarathchandra24
- fix: incorrect fields in syslog input plugin parameters (#1084) @lukasboettcher
- fix(fluentd): Use custom plugin content for hash generation (#1059) @MisterMX
- fix prometheus-remote-write-edge templates error (#1036) @JiaweiGithub
- Fixed the .spec.loki.tls map rendering in FluentBit loki ClusterOutput (#1031) @isemichastnov

## 2.7.0 / 2023-12-19

### Features

- Feat: Add copy output plugin for fluentd #1017 (#1018) @antrema

### ENHANCEMENT

- Update fluentd-filter-kafka.yaml (#1016) @blackshy
- build(deps): Bump alpine in /cmd/fluent-watcher/fluentd (#1014) @dependabot
- build(deps): Bump golang in /cmd/fluent-manager (#1009) @dependabot
- build(deps): Bump helm/chart-testing-action from 2.6.0 to 2.6.1 (#1006) @dependabot
- build(deps): Bump golang in /docs/best-practice/forwarding-logs-via-http (#1004) @dependabot
- build(deps): Bump github.com/onsi/gomega from 1.28.0 to 1.30.0 (#1002) @dependabot

### BUGFIX

- fix: Add SSL/TLS settings feature for fluentd output Elasticsearch #418 (#1011) @antrema
- fix: Add RBAC permissions for input and clusterinput (#1019) @MisterMX
- fix: missing CRD entries and documentation #1020 (#1022) @antrema

## 2.6.0 / 2023-11-22

### Features

- Feat: Add fluentbit nginx  plugin (#924)
- Feat: Add fluentbit statsd plugin (#925)
- Feat: Add fluentbit syslog plugin (#931)
- Feat: Add fluentbit tcp plugin (#936)
- Feat: Add in_sample plugin to fluentd to facilitate tests. (#937)
- Feat: Adds the fluent-plugin-prometheus plugin to fluentd. (#966)
- Feat: Adds fluentd monitor_agent input plugin (#967)
- Feat(fluentd): Input plugin CRs (#972)
- Feat: Add readiness & liveness probe for fluentd (#980)

### ENHANCEMENT

- Add fluentbit daemonset hostPath toggle (#926)
- Allow setting dnsPolicy for fluentbit (#951)
- Default cri parser should contain Time_Keep On, otherwise no time tag exists at output (#958)
- Chore: Replace deprecated command with environment file (#970)
- Upgrade chart-testing-action to v2.6.0 (#976)
- Allow passing env vars using the chart (#977)
- Sort custom resources by metadata.name (#988)
- Bump fluentbit to 2.2.0 (#994)
- build(deps): Bump docker/login-action from 2 to 3 (#939)
- build(deps): Bump actions/checkout from 3 to 4 (#940)
- build(deps): Bump docker/setup-buildx-action from 2 to 3 (#941)
- build(deps): Bump github.com/onsi/gomega from 1.27.10 to 1.28.0 (#944)
- build(deps): Bump golang from 1.21.1-alpine3.17 to 1.21.2-alpine3.17 in /cmd/fluent-manager (#950)
- build(deps): Bump golang from 1.21.2-alpine3.17 to 1.21.3-alpine3.17 in /cmd/fluent-manager (#953)
- build(deps): Bump golang.org/x/net from 0.14.0 to 0.17.0 (#954)
- build(deps): Bump github.com/fsnotify/fsnotify from 1.6.0 to 1.7.0 (#981)
- build(deps): Bump golang from 1.21.1 to 1.21.3 in /docs/best-practice/forwarding-logs-via-http (#974)
- build(deps): Bump golang from 1.21.3-alpine3.17 to 1.21.4-alpine3.17 in /cmd/fluent-manager (#983)
- build(deps): Bump github.com/go-logr/logr from 1.2.4 to 1.3.0 (#989)

### BUGFIX

- Fix(doc): Fluentbit splunk output docs (#935) @Macbet
- Fix: Add parserSelector to clusterFluentBitConfig chart templates (#956)
- Fix: fd record transformer parameters (#960)
- Fix: fluentd in_http plugin keepalive_timeout option (#968)
- Fix: fluentd parser keep_time_key (#987)

## 2.5.0 / 2023-09-13

### Features

- Feat: add support to run Fluentd as a DaemonSet (#839)
- Feat: Add Prometheus exporter output plugin for Fluent Bit (#840)
- Feat: Add Fluent Bit forward input plugin (#843)
- Feat: support fluentd grok parser plugin (#861)
- Feat: add gelf output plugin to fluentbit (#882)
- Feat: add fluentbit opentelemetry plugin (#890)
- Feat: Add serviceAccount Annotations to FluentBit resource (#898)
- Feat: Add Helm priorityClassName mapping to Fluentd (#902)
- Feat: add fluentbit http plugin (#904)
- Feat: add fluentbit mqtt plugin (#911)
- Feat: add fluentbit collectd plugin (#914)

### ENHANCEMENT

- Remove Duplicate Cluster parsers in Fluent-bit config. (#853)
- Add option to configure hostNetwork daemonset propertie (#863)
- Helm chart generation of ClusterOutput for loki (#865) (#906)
- Add SuppressTypeName option to helm, as newer ES needs it for bulk operation (#869)
- Adjusting the parameters of fluentbit (#880) @wenchajun
- Add an extras section to the chart allowing new and less used features of the CRD to be used from the chart (#889)
- Add ImagePullSecret for fluentd (#891)
- Add compress in fluentbit output es (#899)
- Expose ports on collector statefulset (#917)
- Bump fluentbit to 2.1.9 (#921)
- build(deps): Bump github.com/onsi/gomega from 1.27.8 to 1.27.10 (#844)
- build(deps): Bump k8s.io/apimachinery from 0.27.3 to 0.27.4 (#847)
- build(deps): Bump helm/kind-action from 1.7.0 to 1.8.0 (#859)
- build(deps): Bump golang from 1.20.6-alpine3.17 to 1.20.7-alpine3.17 in /cmd/fluent-manager (#860)
- build(deps): Bump github.com/go-kit/kit from 0.12.0 to 0.13.0 (#896)
- build(deps): Bump golang from 1.20.7-alpine3.17 to 1.21.1-alpine3.17 in /cmd/fluent-manager (#913)

### BUGFIX

- Fix: Fluentd's s3 output plugin is compatible with minio (#858)
- Fix: add hostNetwork option (#866)
- Fix azure blob name & boolean parameters. (#887)
- Fix: fluentd watchedNamespaces Helm mapping (#901)

## 2.4.0 / 2023-07-19

### Features

- Feat: add scheduler support for fluentbit collector (#776)
- Users can upgrade fluentbit-operator to fluent-operator using the script (#779)
- Feat: adds the fluentd output plugin for Datadog (#803)
- Feat: add DefaultFilterSelector and DefaultOutputSelector to fluentd (#804)
- Feat: add S3 output plugin for Fluent Bit (#819)
- Support file system as storage layer in service section of fluenbit (#825)

### ENHANCEMENT

- Introduce stripUnderscores in fluent-operator helm values for fluentbit Input Systemd (#782)
- Add options in FluentOperator helm chart to add more systemdFilter in Fluentbit Systemd Input and a condition on systemdFilter to enable/disable (#785)
- Add podSecurityContext for fluentbit in fluent operator helm chart (#788)
- Rename field podSecurityContext to securityContext in Fluent Operator Deployment (#790)
- Add fluent operator security context at container level (#792)
- Add security context for fluenbit container (#796)
- Specify init container resources for fluent-operator deployment (#817)
- Update fluentd base Dockerfile (#820)
- MountPropagation option for internal mounts (#834)
- Fluent-bit upgrade to v2.1.7 (#836)
- build(deps): Bump golang from 1.20.4 to 1.20.6 in /docs/best-practice/forwarding-logs-via-http (#831)
- build(deps): Bump golang from 1.20.5-alpine3.17 to 1.20.6-alpine3.17 in /cmd/fluent-manager (#830)
- build(deps): Bump k8s.io/apimachinery from 0.27.2 to 0.27.3 (#828)
- build(deps): Bump golang from 1.20.4-alpine3.17 to 1.20.5-alpine3.17 in /cmd/fluent-manager (#783)
- build(deps): Bump github.com/onsi/gomega from 1.27.7 to 1.27.8 (#794)
- build(deps): Bump github.com/go-openapi/errors from 0.20.3 to 0.20.4 (#795)

### BUGFIX

- Fix: resource deletion and adoption for 3 controllers (#777)
- Fix: Correct fluentd prase TimeFormat config key (#780)
- Fixes #798 storageClassName field not taken into account (#799)
- Fix: plugins document index (#822)
- Update the _helpers.tpl file (#823)
- Fix: incorrect field names in fluentd buffer plugin (#824)

## 2.3.0 / 2023-06-05

### Features

- Feat: Adding influxdb plugin (#690)
- Feat: Add EnvVars support to FluentD (#697)
- Feat: Add Pod Annotations support to FluentD (#698)
- Feat: Fluent operator & fluentbit: Added tolerations, nodeSelector + more (#704)
- Feat: Add fluentbit.affinity configuration (#726)
- Feat: Allow setting fluentd PodSecurityContext (#744)
- Feat: Fluentd in_tail plugin (#753)
- Feat: Add missing fluentd buffer options (#757)
- Feat: Add AWS Kinesis Data Streams output plugin for Fluent Bit (#768)
- Feat: Add global log_level support for fluentd (#770)
- Feat: Add scheduler support for fluentbit & fluentd (#771)

### ENHANCEMENT

- EnvVars support in fluentbit helm template (#706)
- Add uri field for each telemetry type in opentelemetry plugin, remove old uri field (#708)
- Adjust fluentd watcher dependabot (#716)
- remove the deprecated -i flag in go build (#720)
- Adjust fluentd arm64 image build timeout (#721)
- Adjust edge metrics collection config (#736)
- Add some fluentbit helm opts (#743)
- Align CRDs and Operator with the fluentbit loki output (#756)
- Fluent-bit upgrade to v2.1.4 (#767)
- build(deps): Bump k8s.io/apimachinery from 0.26.3 to 0.27.1 (#701)
- build(deps): Bump helm/chart-testing-action from 2.1.0 to 2.4.0 (#710)
- build(deps): Bump k8s.io/klog/v2 from 2.90.1 to 2.100.1 (#712)
- build(deps): Bump golang from 1.20.3-alpine3.17 to 1.20.4-alpine3.17 in /cmd/fluent-manager (#713)
- build(deps): Bump golang from 1.20.3-alpine3.16 to 1.20.4-alpine3.16 in /cmd/fluent-watcher/fluentbit (#714)
- build(deps): Bump golang from 1.20.2 to 1.20.4 in /docs/best-practice/forwarding-logs-via-http (#715)
- build(deps): Bump golang from 1.19.2-alpine3.16 to 1.20.4-alpine3.16 in /cmd/fluent-watcher/fluentd (#717)
- build(deps): Bump arm64v8/ruby from 3.1-slim-bullseye to 3.2-slim-bullseye in /cmd/fluent-watcher/fluentd (#718)
- build(deps): Bump alpine from 3.16 to 3.17 in /cmd/fluent-watcher/fluentd (#719)
- build(deps): Bump github.com/onsi/gomega from 1.27.6 to 1.27.7 (#748)
- build(deps): Bump k8s.io/apimachinery from 0.27.1 to 0.27.2 (#751)
- build(deps): Bump helm/kind-action from 1.5.0 to 1.7.0 (#765)

### BUGFIX

- Fix: Fix missing log level  (#691)
- Fix: Fix rewrite_tag match rule and trim start of string pattern (#692)
- Fix(docs): Update cluster outputs docs link (#724)
- Fix: dereference pointers in parser filter plugin for fluentd (#745)
- Fix: fluentbit namespace-logging: only generate rewrite tag config once (#746)
- Fix: minor typo fix for firehose (#764)
- Fix: fix typo for estimate_current_event in fluentd (#769)

## 2.2.0 / 2023-04-07

### Features

- Feat: Adding Fluentd cloudwatch plugin (#586)
- Feat: Adding an argument for disabling unused controllers (#621)
- Feat: Namespace level CRDs and logging with FluentBit Daemonset (#630)
- Feat: Add service configurations for the components (#657)
- Add support for collecting edge metrics in Helm chart (#668)

### ENHANCEMENT

- Update controller-gen to v0.11.3 & update Makefile CRD_OPTIONS (#624)
- Fluentd add volumes & volumeClaimTemplates (#633)
- Make v2 importable (#631)
- Create or patch rbac objects (#635)
- Remove the deprecated -i flag for go build (#638)
- Add charts test (#639)
- Disable stdout output by default in helm (#641)
- Explain how to disable component controllers in the README (#642)
- Change gelfShortMessgeKey to gelfShortMessageKey (#643)
- Enable annotations for service account in fluentbit/fluentd (#647)
- Update README to mention new namespace FluentBit CRDs (#649)
- Add fluent-operator.drawio (#650)
- Updated image of operator architecture (#651)
- Automatic pushing of fluentbit-debug version images (#656)
- Make RBAC comptaible with multiple instances (#658)
- Upgrade Fluent Bit to v2.0.11 (#684)
- Update github runner to ubuntu 22.04 (#677)
- Build(deps): Bump golang from 1.20.1-alpine3.17 to 1.20.2-alpine3.17 in /cmd/fluent-manager (#606)
- Build(deps): Bump golang from 1.19.5-alpine3.16 to 1.20.2-alpine3.16 in /cmd/fluent-watcher/fluentbit (#607)
- Build(deps): Bump k8s.io/klog/v2 from 2.90.0 to 2.90.1 (#615)
- Build(deps): Bump k8s.io/client-go from 0.26.2 to 0.26.3 (#626)
- Build(deps): Bump k8s.io/api from 0.26.2 to 0.26.3 (#628)
- Build(deps): Bump github.com/onsi/gomega from 1.27.2 to 1.27.5 (#637)
- Build(deps): Bump alpine from 3.17.2 to 3.17.3 in /cmd/fluent-watcher/fluentd/base (#648)
- Build(deps): Bump actions/checkout from 2 to 3 (#660)
- Build(deps): Bump golang from 1.20.1 to 1.20.2 in /docs/best-practice/forwarding-logs-via-http (#661)
- Build(deps): Bump actions/setup-go from 3 to 4 (#662)
- Build(deps): Bump actions/setup-python from 2 to 4 (#663)
- Build(deps): Bump azure/setup-helm from 1 to 3 (#664)
- Build(deps): Bump helm/kind-action from 1.2.0 to 1.5.0 (#665)
- Build(deps): Bump github.com/go-logr/logr from 1.2.3 to 1.2.4 (#671)
- Build(deps): Bump github.com/onsi/gomega from 1.27.5 to 1.27.6 (#672)
- Build(deps): Bump golang from 1.20.2-alpine3.16 to 1.20.3-alpine3.16 in /cmd/fluent-watcher/fluentbit (#679)
- Build(deps): Bump sigs.k8s.io/controller-runtime from 0.14.5 to 0.14.6 (#673)
- Build(deps): Bump golang from 1.20.2-alpine3.17 to 1.20.3-alpine3.17 in /cmd/fluent-manager (#678)

### BUGFIX

- Fix: Properly exclude fluentbit output when stdout output is enabled (#618)
- Fix: Fix helm chart lint errors (#634)
- Fix: Fix segfault with DisableBuferVollume, rename to disableBufferVolume (#644)
- Fix: Fix the permissions in the cluster roles and bindings in helm (#667)
- Fix: Namespace level secret loader for namespaced FluentBit configs (#674)
- Fix: Add missing record modifier options (#675)
- Fix: Rename plugin docs directories to fix doc generation, add missing docs, minor doc improvements (#681)
- Fix: Fixing unit testing bugs (#682 #683)
- Fix: Fix null pointer error when creating namespace level CR (#686)

## 2.1.0 / 2023-03-13

### Features

- Feat: Adding Azure Blob output plugin (#549)
- Feat: Generic custom plugin type for Fluentd CRDs (#555)
- Feat: Adding azureLogAnalytics output plugin for fluentbit (#563)
- Feat: Add ability to customize metrics port (#587)
- Feat: Enable fluentbit healthcheck (#598)
- Feat: Adding GCP Stackdriver Fluentbit Output Plugin (#605)
- Feat: Adding Cloudwatch for Fluentbit Output Plugin (#609)

### ENHANCEMENT

- Support multi-architecture compilation, add platform amd64 compilation (#566)
- Update kubebuilder and kubectl (#574)
- Config: run "make manifests" to generate metricsPort (#593)
- Make default ClusterInputs optional and configurable (#595)
- Bump kustomize from 4.5.7 to 5.0.0 (#572)
- Bump k8s.io/client-go from 0.25.4 to 0.26.1 (#573)
- build(deps): Bump k8s.io/klog/v2 from 2.80.1 to 2.90.0 (#551)
- build(deps): Bump github.com/joho/godotenv from 1.4.0 to 1.5.1 (#552)
- build(deps): Bump github.com/go-kit/log from 0.2.0 to 0.2.1 (#553)
- build(deps): Bump alpine from 3.17.1 to 3.17.2 in /cmd/fluent-watcher/fluentd/base (#569)
- build(deps): Bump golang from 1.19.5-alpine3.17 to 1.20.1-alpine3.17 in /cmd/fluent-manager (#571)
- build(deps): Bump golang from 1.19.5 to 1.20.1 in /docs/best-practice/forwarding-logs-via-http (#596)
- build(deps): Bump sigs.k8s.io/controller-runtime from 0.14.4 to 0.14.5 (#599)
- build(deps): Bump github.com/onsi/gomega from 1.26.0 to 1.27.2 (#600)
- build(deps): Bump k8s.io/client-go from 0.26.1 to 0.26.2 (#602)

### BUGFIX

- Fix: Fix Code format (including comment) (#565)
- Fix: Update CRDs description / Documentation, conform to code (#591)
- Fix: Set the `path` field in fluentd to optional (#592)
- Fix: Add /finalizers to fluent-operator-clusterRole.yaml to fix openshift (#608)

## 2.0.1 / 2023-02-08

### ENHANCEMENT

- Upgrade Fluentd to v1.15.3 (#556)
- Upgrade Fluentbit to v2.0.9 (#557)

### BUGFIX

- Fix: Fix the bug of adding `label` (#548)

## 2.0.0 / 2023-02-03

### Features

- Feat: Support adding annotations to the fluent-operator deployment (#467)
- Feat: Support adding labels to the fluent-operator and the fluent-bit pods (#468)
- Feat: Add external plugin flag in the Fluent-Bit watcher (#469)
- Feat: Support adding annotations to the fluent-bit DaemonSet (#474)
- Feat: Add the `Collector` CRD and controller to support deploying Fluent Bit as a StatefulSet (#484)
- Feat: Add process termination timeout to fluent-bit-watcher (#512)
- Feat: Add `dnsPolicy` and other Kubernetes filter options to the FluentBit CRD (#528)

### ENHANCEMENT

- Add the `DockerModeParser` parameter to the fluentbit tail plugin (#486)
- Increase operator memory limit to 60Mi (#496)
- Refines the fluent-operator chart (#526)
- Update definition of flushThreadCount (#527)
- Upgrade Fluent Bit to v2.0.8 (#531)
- Refines e2e test script (#535)
- Dependabot: Update schedule and fix typo (#493)
- Build(deps): Bump k8s.io/client-go from 0.25.2 to 0.25.4 (#475)
- Build(deps): Bump sigs.k8s.io/controller-runtime from 0.13.0 to 0.13.1 (#476)
- Build(deps): Bump github.com/fsnotify/fsnotify from 1.5.4 to 1.6.0 (#477)
- Build(deps): Bump golang from 1.19.2 to 1.19.3 in /docs/best-practice/forwarding-logs-via-http (#478)
- Build(deps): Bump alpine from 3.16.2 to 3.17.0 in /cmd/fluent-watcher/fluentd/base (#479)
- Build(deps): Bump golang from 1.19.2-alpine3.16 to 1.19.3-alpine3.16 in /cmd/fluent-manager (#480)
- Build(deps): Bump github.com/onsi/gomega from 1.21.1 to 1.24.1 (#481)
- Build(deps): Bump golang from 1.19.3 to 1.19.4 in /docs/best-practice/forwarding-logs-via-http (#497)
- Build(deps): Bump alpine from 3.17.0 to 3.17.1 in /cmd/fluent-watcher/fluentd/base (#507)
- Build(deps): Bump golang from 1.19.3-alpine3.16 to 1.19.5-alpine3.16 in /cmd/fluent-manager (#508)
- Build(deps): Bump golang from 1.19.2-alpine3.16 to 1.19.5-alpine3.16 in /cmd/fluent-watcher/fluentbit (#509)
- Build(deps): Bump k8s.io/api from 0.25.4 to 0.26.1 (#519)
- Build(deps): Bump k8s.io/apimachinery from 0.25.4 to 0.26.1 (#520)
- Build(deps): Bump github.com/onsi/gomega from 1.24.1 to 1.26.0 (#530)
- Build(deps): Bump roots/issue-closer-action from 1.1 to 1.2 (#538)
- Build(deps): Bump golang from 1.19.4 to 1.19.5 in /docs/best-practice/forwarding-logs-via-http (#539)

### BUGFIX

- Fix: Add Collector CRD to kustomization & Helm ClusterRole template (#515)
- Fix: Adjust fluentd-loki-output-plugin params (#523)
- Fix: Fix adding labels to the fluent-bit pods (#537)

## 1.7.0 / 2022-11-23

### Features

- Feat: adding retry_limit to http-outputs (#445)
- Add environment variable support to the FluentBit CRD (#449)
- Make more fluent-bit configurations configurable via the FluentBit resource (#452)
- Feat: control/configure default ClusterFilters (helm chart) (#453)
- Add fluent-bit service and option to extend the RBAC configurations (#462)

### ENHANCEMENT

- Splunk make eventfield plural (#447)

### BUGFIX

- Fix: intendation corrected in fluentbit-fluentBit.yaml (#454)
- Fix: fluentbit template render error - fixes #457 (#458)

## 1.6.1 / 2022-10-31

### BUGFIX

- Fix: add missing config attributes for splunk output (#437)
- Fix(go): Update go version from 1.19.1 to 1.19.2 to resolve vulnerabilities. (#438)
- Revert "build: Enhance binary" (#439)

## 1.6.0 / 2022-10-25

### Features

- Add Fluent Bit Splunk output plugin (#417)

### ENHANCEMENT

- Bump github.com/go-kit/kit from 0.9.0 to 0.12.0 (#412)
- Bump github.com/joho/godotenv from 1.3.0 to 1.4.0 (#413)
- Bump github.com/go-openapi/errors from 0.19.2 to 0.20.3 (#414)
- Bump actions/checkout from 2 to 3 (#415)
- Build: Enhance binary (#416)
- Chore(deps): bump github.com/onsi/gomega from 1.20.1 to 1.21.1 (#419)
- Added support for Time_Offset parameter in regex parser (#423)
- Changing type of SplunkToken from string to secret (#427)
- Upgrade docker image version (#432)

### BUGFIX

- Fixing a typo 'Spklunk' to 'Splunk' (#420)
- Helm: Fixing error in fluentbit-FluentBit (#422)
- Fix clusterParser to ClusterParser (#426)
- Fix: Handling optional bool parameters for Splunk ClusterOutput (#428)

## 1.5.1 / 2022-09-30

### ENHANCEMENT

- Add Dependabot (#386)
- Bump azure/setup-helm from 1 to 3 (#387)
- Bump alpine from 3.13 to 3.16.2 in /cmd/fluent-watcher/fluentd/base (#388)
- Bump golang from 1.17.10-alpine3.16 to 1.19.1-alpine3.16 in /cmd/fluent-manager (#389)
- Bump docker/setup-buildx-action from 1 to 2 (#390)
- Bump docker/login-action from 1 to 2 (#391)
- Bump golang from 1.14 to 1.19.1 in /docs/best-practice/forwarding-logs-via-http (#392)
- Bump actions/setup-go from 2 to 3 (#393)
- Bump actions/cache from 2 to 3 (#394)
- Bump sigs.k8s.io/yaml from 1.2.0 to 1.3.0 (#396)
- update go mod (#402)
- Upgrade fluentbit to v1.9.9 (#403)
- Upgrade go version (#405)
- Upgrade golang image version (#406)

## 1.5.0 / 2022-09-24

### Features

- Add SecurityContext to FluentBit CRD (#344)
- Add OpenTelemetry output plugin (#345)
- Add Node Exporter Metrics input plugin (#345)
- Add Fluentd Loki output plugin (#346)
- Add Prometheus scrape metrics input plugin (#362)
- Add Prometheus remote write output plugin (#362)
- Add Fluent Bit metrics input plugin (#366)
- Add alias for the filter plugin (#370)
- Support custom plugins (#377, #380)
- Support receiving Non-K8s format log by Fluentd (#382)
- Add HostNetwork support for the Fluent Bit DaemonSet (#369)

### ENHANCEMENT

- Add node label to the Prometheus remote write metrics(#372)
- Simplify the steps of the issue report (#334)
- Add Fluentd Loki output plugin docs (#349)
- Add guide for node exporter metrics plugin (#353)
- Docs: update the index of the Fluent Bit plugins (#354)
- Add release drafter (#379)
- Add docs for the Prometheus scrape metrics input plugin and the Prometheus remote write output plugin (#381)
- Upgrade fluentbit to v1.9.8 (#384)

### BUGFIX

- Fix the bug of feature request issue will be closed by mistake. (#341)
- Correct invalid links (#347)

## 1.1.0 / 2022-06-15

### Features

- Add OpenSearch plugin for Fluent Bit (#298)
- Support custom annotations (#313)
- Add OpenSearch plugin for Fluentd (#324)
- Add helm & docs for OpenSearch plugin (#329)

### ENHANCEMENT

- Move some docs to fluent operator walkthrough (#290)
- Docs refactoring (#291 #292 #293 #303 #314)
- Update go version (#316)
- Use a single systemd input plugin for various components (#323)

## 1.0.2 / 2022-05-17

### ENHANCEMENT

- Change reload signal from SIGUSR2 to SIGHUP  (#288)

## 1.0.1 / 2022-05-12

### ENHANCEMENT

- Add utils related unit tests  (#251)
- Change the original namespace to fluent (#267)
- Support logstashPrefix to ClusterOutput (#268)
- Add its shortname for each CRD  (#269)

### BUGFIX

- Fix the bug of feature request issue will closed by mistake (#257)
- Fix crio init container mount path (#260)
- Fix version error (#261)
- Fix Helm Chart for Fluentd resources settings (#271)
- Fix reload error (#277)

## 1.0.0 / 2022-03-25

### Breaking Changes

- All Fluent Bit CRDs has been changed from namespaced scope to cluster scope
- CRDs and controller for Fluentd have been added

### Features

- Add priority class to Fluent Bit type (#146)
- Add support for Fluent Bit RetryLimit in outputs (#148)
- Add Fluent Bit Datadog output (#149)
- Add support for Fluent Bit rewrite tag (#155)
- Add Fluent Bit multiline logs support (#172)
- Add Fluent Bit aws filter plugin (#173)
- Add Fluent Bit multiline filter plugin (#176)
- Add Fluent Bit Firehose plugin support (#178)
- Add Fluent Bit volume crd (#186)
- Renaming fluentbit-operator to fluent-operator (#189 #190)
- Add more fluentd examples (#194)
- Add Fluentd to helm charts (#204 #208 )
- Encrypt sensitive information for Fluentd output plugin (#219)
- Enable multi-workers in one Fluentd pod (#194)
- Integrate e2e/function tests for generating Fluentd configuration (#203 #206 )
- Refine docs (#199 #228)
- Refactor multi images/binaries build, add github CI (#152 #154 #213 #214)
- Add CI templates (#248)
- Add Time_Key_Nanos field (#250)

### ENHANCEMENT

- Set the crictl path to a variable (#181)
- Improved Fluent Bit kafka plugin (#182)

### BUGFIX

- Fix the incorrect key of the Fluent Bit es parser plugin (#164)
- Fix the incorrect keys of the Fluent Bit es output plugin (#160)
- Fix initcontainer script (#202)
- Refine Fluentd CRs status (#225)
- Fix ci and make the repository importable and downloadable (#229)
- Fix codegen && add support for verifying codegen (#234 #238)
- Fix helm && Optimize helm (#236 #245 #246)

## 0.13.0 / 2022-3-14

- [FEATURE] Add priority class to Fluent Bit type #146
- [FEATURE] Add support for Fluent Bit RetryLimit in outputs #148
- [FEATURE] Add Fluent Bit Datadog output. #149
- [FEATURE] Add main workflow actions. #152
- [FEATURE] Add support for rewrite tag. #155
- [FEATURE] Add aws filter plugin. #173
- [FEATURE] Add multiline filter plugin. #176
- [FEATURE] Add Firehose plugin support. #178
- [FEATURE] Add volume crd. #186
- [ENHANCEMENT] Upgrade layout from Kubebuilder v2 to Kubebuilder v3.1. #147
- [ENHANCEMENT] Set the crictl path to a variable #181
- [ENHANCEMENT] Improved Fluent Bit kafka plugin #182
- [BUGFIX] Fix the incorrect keys of the Fluent Bit es output plugin #160
- [BUGFIX] Fix the incorrect key of the Fluent Bit es parser plugin #164

## 0.12.0 / 2021-09-07

- [FEATURE] Add support for collecting contained and cri-o service log. #142
- [ENHANCEMENT] Optionally enable namespace scoped RBAC. #137
- [BUGFIX] Update CRD YAML. #136

## 0.11.0 / 2021-09-01

- [FEATURE] Add support for Read_From_Head to the tail input plugin #129
- [ENHANCEMENT] Canonical Config #131
- [BUGFIX] Adjust FluentBit permissions #133

## 0.10.0 / 2021-08-20

- [FEATURE] Add support for polling in fluent-bit-watcher. #126
- [FEATURE] Add support for Amazon ElasticSearch Service and Elastic's Elasticsearch Service. #125

## 0.9.0 / 2021-08-13

- [FEATURE] Add support for `Containerd` and `CRI-O`. #112
- [FEATURE] Add support for `inotify_watcher` configuration of tail input plugin. #114
- [FEATURE] Add support for throttle filter plugin. #115
- [FEATURE] Add `runtimeClassName` support to fluentBit CRD. #116
- [FEATURE] Optional `watch-namespaces` for controller manager. #117
- [BUGFIX] Fix some bugs.

## 0.8.0 / 2021-07-23

- [FEATURE] Support setting imagePullSecrets for both operator and fluentbit #93 #94
- [FEATURE] Add switch to input.tail.memBufLimit in helm chart #87
- [ENHANCEMENT] Use hostpath instead of emptydir to store position db #72
- [ENHANCEMENT] Improve fluent-bit-watcher synchronization mechanism #74
- [ENHANCEMENT] Terminate fluent-bit process in a more elegant way in fluent-bit-watcher #90
- [ENHANCEMENT] Update README and roadmap #97 #100
- [ENHANCEMENT] Add kustomize file to manifests #99
- [BUGFIX] Fix the forward output can only use the default port problem. #89
- [BUGFIX] Fix bug it will loss log when damemonset restart. #90
- [BUGFIX] Update groupname for client-gen to fluentbit.fluent.io #95

## 0.7.1 / 2021-07-08

- [ENHANCEMENT] fluent-bit-watcher: goroutine synchronization improvements. #74
- [CHANGE] add hostpath to sample configurations and manifests. #72
- [BUGFIX] Fix bug operator may crash when load plugin. #77

## 0.7.0 / 2021-06-29

- [ENHANCEMENT] Add support for plugin alias property in input and output specs. #64.
- [CHANGE] Add fluent-bit-watcher. #62.

## 0.6.2 / 2021-06-11

- [ENHANCEMENT] Update Kubernetes dependencies.
- [ENHANCEMENT] Update fluentbit resources in manifest.

## 0.6.1 / 2021-06-11

- Erroneous release with no changes from 0.6.0.

## 0.6.0 / 2021-06-01

- [ENHANCEMENT] Add Kubernetes Go client.
- [ENHANCEMENT] Support syslog output.
- [CHANGE] Update the default fluent-bit version to v1.7.3

## 0.5.0 / 2021-04-14

- [ENHANCEMENT] Support for audit logs

## 0.4.0 / 2021-04-01

- [ENHANCEMENT]  Support systemd input and Lua filter.
- [ENHANCEMENT]  Support Loki output.
- [ENHANCEMENT] Now it can set affinity and resource for fluent-bit daemonset.
- [CHANGE] Update the default fluent-bit version to v1.6.9.
- [BUGFIX] Fix some bugs.

## 0.3.0 / 2020-11-10

- [FEATURE] Support Parser plugin
- [ENHANCEMENT] Support File, TCP, HTTP outputs

## 0.2.0 / 2020-08-27

- [CHANGE] Rewrite relevant CRDs. They are backwards incompatible with v0.1.0
- [CHANGE] Use kubebuilder as the building framework

## 0.1.0 / 2020-02-17

This is the first release of fluentbit operator.
