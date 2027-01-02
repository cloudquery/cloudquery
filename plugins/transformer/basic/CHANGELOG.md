# Changelog

## [3.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v3.0.0...plugins-transformer-basic-v3.0.1) (2027-01-02)


### Bug Fixes

* **deps:** Update go module directive to v1.27.4 ([#23892](https://github.com/cloudquery/cloudquery/issues/23892)) ([cdd644f](https://github.com/cloudquery/cloudquery/commit/cdd644f132b06112819ac568913607bc1c779011))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.3 ([#23913](https://github.com/cloudquery/cloudquery/issues/23913)) ([28af077](https://github.com/cloudquery/cloudquery/commit/28af077c03e47a776562c90876390deac2f5b56e))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.4 ([#23983](https://github.com/cloudquery/cloudquery/issues/23983)) ([4e38607](https://github.com/cloudquery/cloudquery/commit/4e38607af3ab59dd14676258f308b614bafe3b5a))
* **deps:** Update module github.com/tidwall/gjson to v1.22.1 ([#24014](https://github.com/cloudquery/cloudquery/issues/24014)) ([7c7f164](https://github.com/cloudquery/cloudquery/commit/7c7f164f2032fa7a7eb1305a436cf36ef5d8ead8))
* **deps:** Update module github.com/tidwall/pretty to v1.4.0 ([#24015](https://github.com/cloudquery/cloudquery/issues/24015)) ([d179887](https://github.com/cloudquery/cloudquery/commit/d179887849c6c0f2f1da911b3ace685389588355))
* **deps:** Update module github.com/tidwall/sjson to v1.2.13 ([#24000](https://github.com/cloudquery/cloudquery/issues/24000)) ([8e92dd1](https://github.com/cloudquery/cloudquery/commit/8e92dd170c4602ec97f662cc3cb3c4a954ff880e))

## [3.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.7.1...plugins-transformer-basic-v3.0.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* `uppercase`/`lowercase` on a whole JSON column no longer change object keys. Set `include_keys: true` to keep the old output.

### Features

* Add a keyed hash option to obfuscate_columns in basic transformer (ATH-2013) ([#23869](https://github.com/cloudquery/cloudquery/issues/23869)) ([d83fba4](https://github.com/cloudquery/cloudquery/commit/d83fba4755f125ae859c294f4555cba1826dbb72))


### Bug Fixes

* Apply hardening notes from the monorepo security audit ([#23748](https://github.com/cloudquery/cloudquery/issues/23748)) ([2d26af2](https://github.com/cloudquery/cloudquery/commit/2d26af257e85b46447b1da7fd0e58bca3128aef5))
* **deps:** Update github.com/cloudquery/jsonschema digest to 3835a01 ([#23803](https://github.com/cloudquery/cloudquery/issues/23803)) ([f338333](https://github.com/cloudquery/cloudquery/commit/f338333cd47ca7384020827c3f91fbbdf7ff1ba8))
* **deps:** Update github.com/cloudquery/sjson digest to 965b029 ([#23804](https://github.com/cloudquery/cloudquery/issues/23804)) ([f2c211a](https://github.com/cloudquery/cloudquery/commit/f2c211ad9aec923d405f04c04485b0e2f5825bd9))
* **deps:** Update github.com/cloudquery/sjson digest to c6b9c45 ([#23759](https://github.com/cloudquery/cloudquery/issues/23759)) ([a38c433](https://github.com/cloudquery/cloudquery/commit/a38c433e5a94eeed61435aa92fbb009594bf0cb9))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.9.0 ([#23789](https://github.com/cloudquery/cloudquery/issues/23789)) ([49c5dd6](https://github.com/cloudquery/cloudquery/commit/49c5dd6bb80af2cbb871025038e564387e2c5411))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.0 ([#23719](https://github.com/cloudquery/cloudquery/issues/23719)) ([d952904](https://github.com/cloudquery/cloudquery/commit/d95290441b4195038468a74128c5ea01d0c8ae98))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.1 ([#23725](https://github.com/cloudquery/cloudquery/issues/23725)) ([c90bb25](https://github.com/cloudquery/cloudquery/commit/c90bb25d6f4147365685e80c27a3699488174a6b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.2 ([#23798](https://github.com/cloudquery/cloudquery/issues/23798)) ([190260b](https://github.com/cloudquery/cloudquery/commit/190260bb1916dc79a70ec1f31d349ce7027f223c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.1 ([#23622](https://github.com/cloudquery/cloudquery/issues/23622)) ([2427faa](https://github.com/cloudquery/cloudquery/commit/2427faa717b7c5bc291e205de401d5f04dfc68d1))
* **deps:** Update module github.com/tidwall/gjson to v1.20.0 ([#23695](https://github.com/cloudquery/cloudquery/issues/23695)) ([9d5478c](https://github.com/cloudquery/cloudquery/commit/9d5478cc148dac03c5cb3b31bc0d9f70ae74c056))
* **deps:** Update module github.com/tidwall/gjson to v1.20.6 ([#23834](https://github.com/cloudquery/cloudquery/issues/23834)) ([ab00418](https://github.com/cloudquery/cloudquery/commit/ab00418972ac9f2ee0935793887979409dd3ca73))
* **deps:** Update module github.com/tidwall/pretty to v1.2.2 ([#23677](https://github.com/cloudquery/cloudquery/issues/23677)) ([7e0b757](https://github.com/cloudquery/cloudquery/commit/7e0b75718419d420b30b1bf587b44f08e1d343bc))
* **deps:** Update module github.com/tidwall/pretty to v1.3.1 ([#23857](https://github.com/cloudquery/cloudquery/issues/23857)) ([51249ab](https://github.com/cloudquery/cloudquery/commit/51249ab3451526fc9c29ed135841cfeb29792fbd))
* **deps:** Update module github.com/tidwall/sjson to v1.2.11 ([#23835](https://github.com/cloudquery/cloudquery/issues/23835)) ([4701dcd](https://github.com/cloudquery/cloudquery/commit/4701dcdaf7fa5d94a7458aea599c072009ac392a))
* Write valid JSON when removing or changing case of JSON columns in basic transformer ([#23788](https://github.com/cloudquery/cloudquery/issues/23788)) ([1a8386e](https://github.com/cloudquery/cloudquery/commit/1a8386e3579ee888a7870b547c26079daf8a29c6))

## [2.7.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.7.0...plugins-transformer-basic-v2.7.1) (2026-10-21)


### Bug Fixes

* **deps:** Update go module directive to v1.26.6 ([#23344](https://github.com/cloudquery/cloudquery/issues/23344)) ([bfc2d40](https://github.com/cloudquery/cloudquery/commit/bfc2d406c5a6806479ca5b2313977324bdcd7c70))
* **deps:** Update go module directive to v1.27.1 ([#23402](https://github.com/cloudquery/cloudquery/issues/23402)) ([9e24c06](https://github.com/cloudquery/cloudquery/commit/9e24c066c451a1e3ae0576a45c9447e938909e19))
* **deps:** Update go module directive to v1.27.3 ([#23580](https://github.com/cloudquery/cloudquery/issues/23580)) ([9d1c1b3](https://github.com/cloudquery/cloudquery/commit/9d1c1b37650263b7081296a5a5a0a77fbf8abf93))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.8.0 ([#23409](https://github.com/cloudquery/cloudquery/issues/23409)) ([825ffd6](https://github.com/cloudquery/cloudquery/commit/825ffd66b700680e65d8119853b2b70072187ee7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.2 ([#23277](https://github.com/cloudquery/cloudquery/issues/23277)) ([d15a83d](https://github.com/cloudquery/cloudquery/commit/d15a83ddc3c2e8af081afa2745f1a54a9cec62ab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.3 ([#23330](https://github.com/cloudquery/cloudquery/issues/23330)) ([2502476](https://github.com/cloudquery/cloudquery/commit/2502476eb0933484ce7acb933b3b3c31b2ad4dea))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.4 ([#23389](https://github.com/cloudquery/cloudquery/issues/23389)) ([c7dc863](https://github.com/cloudquery/cloudquery/commit/c7dc86388bdc63e5eb663fdd36d70e8f99226d0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.6 ([#23414](https://github.com/cloudquery/cloudquery/issues/23414)) ([21c5ffe](https://github.com/cloudquery/cloudquery/commit/21c5ffe0dc57ed3bb7edd97026622b3068a151b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.97.0 ([#23485](https://github.com/cloudquery/cloudquery/issues/23485)) ([8684fe0](https://github.com/cloudquery/cloudquery/commit/8684fe076608257d1870ab12a0881f4998e6a7c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.98.0 ([#23486](https://github.com/cloudquery/cloudquery/issues/23486)) ([0787ffa](https://github.com/cloudquery/cloudquery/commit/0787ffa4957b19d8291212dc97ac4f1e8de8251b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.0 ([#23567](https://github.com/cloudquery/cloudquery/issues/23567)) ([e42450d](https://github.com/cloudquery/cloudquery/commit/e42450d1d35ee7d5c15af590ee7189088a2bb0e7))
* **deps:** Update module github.com/stretchr/testify to v1.12.1 ([#23322](https://github.com/cloudquery/cloudquery/issues/23322)) ([58653f2](https://github.com/cloudquery/cloudquery/commit/58653f29c681bb584bcd2cfda92691fcba3d9005))
* **deps:** Update module google.golang.org/grpc to v1.83.2 [SECURITY] ([#23385](https://github.com/cloudquery/cloudquery/issues/23385)) ([a85b83e](https://github.com/cloudquery/cloudquery/commit/a85b83e09946fda11e3a3516933c00a2c7085f3e))

## [2.7.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.23...plugins-transformer-basic-v2.7.0) (2026-08-04)


### Features

* Add obfuscate_columns_except transformer ([#23119](https://github.com/cloudquery/cloudquery/issues/23119)) ([4a680ad](https://github.com/cloudquery/cloudquery/commit/4a680ad8d1ce3d4647d9e4f2dead9cfd1cacd277))


### Bug Fixes

* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23069](https://github.com/cloudquery/cloudquery/issues/23069)) ([4f3b70b](https://github.com/cloudquery/cloudquery/commit/4f3b70b3324698820baf74f4f7060762699e8fa3))
* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23114](https://github.com/cloudquery/cloudquery/issues/23114)) ([75a37bb](https://github.com/cloudquery/cloudquery/commit/75a37bb413b200f39e8f58a638b84996ecc57092))
* **deps:** Update go module directive to v1.26.5 ([#23182](https://github.com/cloudquery/cloudquery/issues/23182)) ([e8bc921](https://github.com/cloudquery/cloudquery/commit/e8bc9211beeec85bf5e76ab673968377a74f0cab))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.7.0 ([#23163](https://github.com/cloudquery/cloudquery/issues/23163)) ([7df4831](https://github.com/cloudquery/cloudquery/commit/7df4831f6f83607541b187dd2bb40ad366465897))
* **deps:** Update module google.golang.org/grpc to v1.82.1 [SECURITY] ([#23160](https://github.com/cloudquery/cloudquery/issues/23160)) ([71647ec](https://github.com/cloudquery/cloudquery/commit/71647ec8b26c2347f2e57cf5f7c1b1228b6142d5))

## [2.6.23](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.22...plugins-transformer-basic-v2.6.23) (2026-07-10)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 45e7e20 ([#23047](https://github.com/cloudquery/cloudquery/issues/23047)) ([0eebce9](https://github.com/cloudquery/cloudquery/commit/0eebce9592d70f52dbb8daaf73ba4c4d71a02906))
* **deps:** Update go module directive to v1.26.4 ([#22996](https://github.com/cloudquery/cloudquery/issues/22996)) ([4c6a6b1](https://github.com/cloudquery/cloudquery/commit/4c6a6b19b9c85ea3f69276a77b9213d76bf744c5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.3 ([#22946](https://github.com/cloudquery/cloudquery/issues/22946)) ([b9aac1f](https://github.com/cloudquery/cloudquery/commit/b9aac1f3ab9eb846bb165aa2978be314ee6b8eaf))
* **deps:** Update module golang.org/x/net to v0.55.0 [SECURITY] ([#23049](https://github.com/cloudquery/cloudquery/issues/23049)) ([74bb68e](https://github.com/cloudquery/cloudquery/commit/74bb68ef06456b56a22dfb96744a72319a6ce8b7))
* **deps:** Update module golang.org/x/net to v0.56.0 ([#23033](https://github.com/cloudquery/cloudquery/issues/23033)) ([43c367a](https://github.com/cloudquery/cloudquery/commit/43c367a645b5e26781b06039a0780cffb40bb2cd))

## [2.6.22](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.21...plugins-transformer-basic-v2.6.22) (2026-06-02)


### Bug Fixes

* **deps:** Update go module directive to v1.26.3 ([#22869](https://github.com/cloudquery/cloudquery/issues/22869)) ([ce8d270](https://github.com/cloudquery/cloudquery/commit/ce8d270429e6503b849910035b761effcdbe62ab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.2 ([#22836](https://github.com/cloudquery/cloudquery/issues/22836)) ([86c88b9](https://github.com/cloudquery/cloudquery/commit/86c88b9ce6a26cc85e4503c7507c24c5b22581e3))
* **deps:** Update module github.com/tidwall/gjson to v1.19.0 ([#22903](https://github.com/cloudquery/cloudquery/issues/22903)) ([99bc075](https://github.com/cloudquery/cloudquery/commit/99bc075eb4cf474d2344dd57f3c139afd713cc1f))

## [2.6.21](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.20...plugins-transformer-basic-v2.6.21) (2026-05-12)


### Bug Fixes

* **deps:** Update dependency go to v1.26.2 ([#22805](https://github.com/cloudquery/cloudquery/issues/22805)) ([59aeaf3](https://github.com/cloudquery/cloudquery/commit/59aeaf3355ed1b82e8675944d6ea3d48d5f80a39))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.6.0 ([#22806](https://github.com/cloudquery/cloudquery/issues/22806)) ([2a7e7d2](https://github.com/cloudquery/cloudquery/commit/2a7e7d21a005267915db763397c1e415e37405da))
* **deps:** Update module github.com/rs/zerolog to v1.35.1 ([#22784](https://github.com/cloudquery/cloudquery/issues/22784)) ([7aa1d85](https://github.com/cloudquery/cloudquery/commit/7aa1d854e61a499efb5b6f181524719b60309905))
* **deps:** Update module golang.org/x/term to v0.42.0 ([#22786](https://github.com/cloudquery/cloudquery/issues/22786)) ([b4a7483](https://github.com/cloudquery/cloudquery/commit/b4a7483737409bc227704cbe49f9cfe515e89a5d))
* **deps:** Update module google.golang.org/api to v0.275.0 ([#22590](https://github.com/cloudquery/cloudquery/issues/22590)) ([0e4cedc](https://github.com/cloudquery/cloudquery/commit/0e4cedc995e977a7dded30b2abeaf916c95abb90))

## [2.6.20](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.19...plugins-transformer-basic-v2.6.20) (2026-04-15)


### Bug Fixes

* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp to v0.19.0 [SECURITY] ([#22495](https://github.com/cloudquery/cloudquery/issues/22495)) ([c0a38fd](https://github.com/cloudquery/cloudquery/commit/c0a38fdaddfedba15ff33805985321273f5c7a48))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp to v1.43.0 [SECURITY] ([#22496](https://github.com/cloudquery/cloudquery/issues/22496)) ([1cf6439](https://github.com/cloudquery/cloudquery/commit/1cf6439317babce658328a996e995a7fc4e6644b))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [SECURITY] ([#22497](https://github.com/cloudquery/cloudquery/issues/22497)) ([122ba44](https://github.com/cloudquery/cloudquery/commit/122ba442592fbb0437217eeee9203284ce0a8017))

## [2.6.19](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.18...plugins-transformer-basic-v2.6.19) (2026-04-03)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 8dfb902 ([#22368](https://github.com/cloudquery/cloudquery/issues/22368)) ([10faff2](https://github.com/cloudquery/cloudquery/commit/10faff23b1972ef5d1bdf32063db2aeecdca23f8))
* **deps:** Update github.com/cloudquery/sjson digest to 1994cc3 ([#22369](https://github.com/cloudquery/cloudquery/issues/22369)) ([8a0fd1a](https://github.com/cloudquery/cloudquery/commit/8a0fd1a96d92dae91932dc6c54e7d4a0759c89c5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.1 ([#22461](https://github.com/cloudquery/cloudquery/issues/22461)) ([86d7bb6](https://github.com/cloudquery/cloudquery/commit/86d7bb6510172cd6d7c6ce78a1a468339465c307))

## [2.6.18](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.17...plugins-transformer-basic-v2.6.18) (2026-03-27)


### Bug Fixes

* **deps:** Update module github.com/buger/jsonparser to v1.1.2 [SECURITY] ([#22325](https://github.com/cloudquery/cloudquery/issues/22325)) ([816b4a0](https://github.com/cloudquery/cloudquery/commit/816b4a0b3b5ddc39e7f21f34f66059863906d9d9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.6 ([#22318](https://github.com/cloudquery/cloudquery/issues/22318)) ([ddde2f0](https://github.com/cloudquery/cloudquery/commit/ddde2f052123ca5561f0e67ea77c14d5bff53cef))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.7 ([#22338](https://github.com/cloudquery/cloudquery/issues/22338)) ([5d71062](https://github.com/cloudquery/cloudquery/commit/5d71062b1d6c2b7cbce4539beedbbbc6c5361819))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.0 ([#22354](https://github.com/cloudquery/cloudquery/issues/22354)) ([35ed376](https://github.com/cloudquery/cloudquery/commit/35ed3768dfc3691f22b21ab863ecd7f1f96665b5))
* **deps:** Update module google.golang.org/grpc to v1.79.3 [SECURITY] ([#22273](https://github.com/cloudquery/cloudquery/issues/22273)) ([965e07b](https://github.com/cloudquery/cloudquery/commit/965e07b6a6794154758cb3e84694382633f9b964))

## [2.6.17](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.16...plugins-transformer-basic-v2.6.17) (2026-03-16)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.2 ([#22195](https://github.com/cloudquery/cloudquery/issues/22195)) ([6a70686](https://github.com/cloudquery/cloudquery/commit/6a70686dff5903bc0f37b8695ddc6c9f7e3339d0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.4 ([#22219](https://github.com/cloudquery/cloudquery/issues/22219)) ([f3899b3](https://github.com/cloudquery/cloudquery/commit/f3899b3c4e525fc6302db9a995e25979b219cc29))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.5 ([#22222](https://github.com/cloudquery/cloudquery/issues/22222)) ([96f95cd](https://github.com/cloudquery/cloudquery/commit/96f95cdede05015fb1ed266034f02be1409395f3))

## [2.6.16](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.15...plugins-transformer-basic-v2.6.16) (2026-03-06)


### Bug Fixes

* **deps:** Update module go.opentelemetry.io/otel/sdk to v1.40.0 [SECURITY] ([#22099](https://github.com/cloudquery/cloudquery/issues/22099)) ([605e22f](https://github.com/cloudquery/cloudquery/commit/605e22ffbdda5a416899e307a3fb348864d2538f))

## [2.6.15](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.14...plugins-transformer-basic-v2.6.15) (2026-02-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.3 ([#22073](https://github.com/cloudquery/cloudquery/issues/22073)) ([5e82838](https://github.com/cloudquery/cloudquery/commit/5e82838e24b7eb17d437d14c56b2c7b34a1d8d2f))

## [2.6.14](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.13...plugins-transformer-basic-v2.6.14) (2026-02-12)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.1 ([#21993](https://github.com/cloudquery/cloudquery/issues/21993)) ([33229b7](https://github.com/cloudquery/cloudquery/commit/33229b7ba1989ba9781aed5b350d3f7f7763628a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.1 ([#22011](https://github.com/cloudquery/cloudquery/issues/22011)) ([eae949e](https://github.com/cloudquery/cloudquery/commit/eae949e5351053bbcb4f09e8f1dccd58d4a9016b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.2 ([#22016](https://github.com/cloudquery/cloudquery/issues/22016)) ([1b5c4b1](https://github.com/cloudquery/cloudquery/commit/1b5c4b1385b3bc693c88f9700ecf49c66fa18ca8))

## [2.6.13](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.12...plugins-transformer-basic-v2.6.13) (2026-01-15)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.0 ([#21811](https://github.com/cloudquery/cloudquery/issues/21811)) ([c22bc0a](https://github.com/cloudquery/cloudquery/commit/c22bc0a15bd69428eaed263a4de467a0d601b749))

## [2.6.12](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.11...plugins-transformer-basic-v2.6.12) (2026-01-08)


### Bug Fixes

* **deps:** Update module github.com/tidwall/pretty to v1.2.1 ([#21768](https://github.com/cloudquery/cloudquery/issues/21768)) ([796fcc3](https://github.com/cloudquery/cloudquery/commit/796fcc343c7e9b30522640b92ad9f8fbb6360a6f))

## [2.6.11](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.10...plugins-transformer-basic-v2.6.11) (2025-12-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.1 ([#21682](https://github.com/cloudquery/cloudquery/issues/21682)) ([8a7596b](https://github.com/cloudquery/cloudquery/commit/8a7596bd5a15e4b79bdb26f385be9eaeafdae108))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.0 ([#21710](https://github.com/cloudquery/cloudquery/issues/21710)) ([f0f2c5b](https://github.com/cloudquery/cloudquery/commit/f0f2c5b5de8f3d3a5cb6a049f0035f17e9d7bbb6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.1 ([#21725](https://github.com/cloudquery/cloudquery/issues/21725)) ([aa46079](https://github.com/cloudquery/cloudquery/commit/aa460797637559c010152c639d2d4363caf3491d))

## [2.6.10](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.9...plugins-transformer-basic-v2.6.10) (2025-11-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.0 ([#21579](https://github.com/cloudquery/cloudquery/issues/21579)) ([496d29a](https://github.com/cloudquery/cloudquery/commit/496d29af60229bcf5b62f4641467bc6b9eda8e9c))

## [2.6.9](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.8...plugins-transformer-basic-v2.6.9) (2025-11-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.91.0 ([#21537](https://github.com/cloudquery/cloudquery/issues/21537)) ([db6f9a0](https://github.com/cloudquery/cloudquery/commit/db6f9a083ab8dddb21f15142b058dadb2a54d49e))

## [2.6.8](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.7...plugins-transformer-basic-v2.6.8) (2025-10-09)


### Bug Fixes

* Set unique=false on all columns when adding PKs. ([#21478](https://github.com/cloudquery/cloudquery/issues/21478)) ([642741a](https://github.com/cloudquery/cloudquery/commit/642741ac135ddfb76dafcef30681c8f79eab3ac8))

## [2.6.7](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.6...plugins-transformer-basic-v2.6.7) (2025-09-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.1 ([#21315](https://github.com/cloudquery/cloudquery/issues/21315)) ([cc51f55](https://github.com/cloudquery/cloudquery/commit/cc51f55e575336297662fd0d0495e919f020e71a))

## [2.6.6](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.5...plugins-transformer-basic-v2.6.6) (2025-08-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.0 ([#21238](https://github.com/cloudquery/cloudquery/issues/21238)) ([deb4cee](https://github.com/cloudquery/cloudquery/commit/deb4cee9012b1506d48db44de78d104b498813cf))

## [2.6.5](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.4...plugins-transformer-basic-v2.6.5) (2025-07-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.0 ([#21132](https://github.com/cloudquery/cloudquery/issues/21132)) ([1db1daa](https://github.com/cloudquery/cloudquery/commit/1db1daa7df2b3298ed84b4cc86d85bf8c128f037))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.1 ([#21164](https://github.com/cloudquery/cloudquery/issues/21164)) ([7450686](https://github.com/cloudquery/cloudquery/commit/745068650a195dcba4125b484b5f44ea6adcda75))

## [2.6.4](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.3...plugins-transformer-basic-v2.6.4) (2025-07-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.3 ([#21064](https://github.com/cloudquery/cloudquery/issues/21064)) ([4a5a851](https://github.com/cloudquery/cloudquery/commit/4a5a85102d85c7df4015b8f070462d638b8849e1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.4 ([#21104](https://github.com/cloudquery/cloudquery/issues/21104)) ([44f77c8](https://github.com/cloudquery/cloudquery/commit/44f77c883bee4dd9cfc1f71f0cf4675452ed49ae))

## [2.6.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.2...plugins-transformer-basic-v2.6.3) (2025-07-15)


### Bug Fixes

* Bump sjson library to fix accessing root arrays and complex path ([#21022](https://github.com/cloudquery/cloudquery/issues/21022)) ([4f16d35](https://github.com/cloudquery/cloudquery/commit/4f16d35831097ea11612196f2d499ede79a09dc8))
* **deps:** Update github.com/cloudquery/sjson digest to 737185f ([#21023](https://github.com/cloudquery/cloudquery/issues/21023)) ([60f00a1](https://github.com/cloudquery/cloudquery/commit/60f00a17ee6e5dbbec3f2160af5a2ffd4facc8e4))

## [2.6.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.1...plugins-transformer-basic-v2.6.2) (2025-07-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.2 ([#21008](https://github.com/cloudquery/cloudquery/issues/21008)) ([67fc3e2](https://github.com/cloudquery/cloudquery/commit/67fc3e254eac125d19fb962551e543714a2d39dd))

## [2.6.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.6.0...plugins-transformer-basic-v2.6.1) (2025-07-09)


### Bug Fixes

* Fix nested column obfuscation ([#20981](https://github.com/cloudquery/cloudquery/issues/20981)) ([96d55cd](https://github.com/cloudquery/cloudquery/commit/96d55cd27356bbb7902af2ca9d4c703ffe9d4ff5))

## [2.6.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.5.0...plugins-transformer-basic-v2.6.0) (2025-07-02)


### Features

* Enable Dropping of Rows based on field values  ([#20917](https://github.com/cloudquery/cloudquery/issues/20917)) ([86181a4](https://github.com/cloudquery/cloudquery/commit/86181a48ccdd5e4986e57185a62df6feee1703cf))


### Bug Fixes

* **deps:** Update module `github.com/cloudquery/plugin-sdk/v4` to `v4.86.0` ([#20931](https://github.com/cloudquery/cloudquery/issues/20931)) ([60dbefe](https://github.com/cloudquery/cloudquery/commit/60dbefeecb9edba8314231eefc5a00ec2a960023))

## [2.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.4.0...plugins-transformer-basic-v2.5.0) (2025-06-26)


### Features

* Add lower and upper case transformations to basic transformer ([#20894](https://github.com/cloudquery/cloudquery/issues/20894)) ([007bc00](https://github.com/cloudquery/cloudquery/commit/007bc00f0405f852db475e0ab28f8d8a11f4af1f))

## [2.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.3.1...plugins-transformer-basic-v2.4.0) (2025-05-26)


### Features

* Add support for binary column obfuscation in basic transformer ([#20818](https://github.com/cloudquery/cloudquery/issues/20818)) ([6783052](https://github.com/cloudquery/cloudquery/commit/67830523ecdd5a45a098d1b6fae7f80c1e92a2cb))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.82.0 ([#20814](https://github.com/cloudquery/cloudquery/issues/20814)) ([6503ea9](https://github.com/cloudquery/cloudquery/commit/6503ea9d7945dd0bcfe5c8e4cbf407e40ea1e4de))

## [2.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.3.0...plugins-transformer-basic-v2.3.1) (2025-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.2 ([#20778](https://github.com/cloudquery/cloudquery/issues/20778)) ([525352c](https://github.com/cloudquery/cloudquery/commit/525352c3d5ce3dd258358b7396b2cebd6ae3ce87))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.3 ([#20802](https://github.com/cloudquery/cloudquery/issues/20802)) ([2ba2f8e](https://github.com/cloudquery/cloudquery/commit/2ba2f8e59687b329d90bd07461e5ae967e0489f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.81.0 ([#20806](https://github.com/cloudquery/cloudquery/issues/20806)) ([567e252](https://github.com/cloudquery/cloudquery/commit/567e2524195d7f15e7d04f1fec2d8839c7735756))

## [2.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.5...plugins-transformer-basic-v2.3.0) (2025-05-15)


### Features

* Add 'auto_obfuscate' transformation to basic transformer ([#20728](https://github.com/cloudquery/cloudquery/issues/20728)) ([66cbf0a](https://github.com/cloudquery/cloudquery/commit/66cbf0a36ed751481f6d61417777150a24f312a6))

## [2.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.4...plugins-transformer-basic-v2.2.5) (2025-05-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.0 ([#20729](https://github.com/cloudquery/cloudquery/issues/20729)) ([35e88d7](https://github.com/cloudquery/cloudquery/commit/35e88d7eab95f4f75c8f45092bfcec0e186f71e5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.1 ([#20765](https://github.com/cloudquery/cloudquery/issues/20765)) ([a780ebf](https://github.com/cloudquery/cloudquery/commit/a780ebf3ab39afac488fdded773e0530c3e6f016))

## [2.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.3...plugins-transformer-basic-v2.2.4) (2025-05-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.1 ([#20692](https://github.com/cloudquery/cloudquery/issues/20692)) ([50f909e](https://github.com/cloudquery/cloudquery/commit/50f909e8f847d436b973721cf7450e505af72c67))

## [2.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.2...plugins-transformer-basic-v2.2.3) (2025-04-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.0 ([#20636](https://github.com/cloudquery/cloudquery/issues/20636)) ([1ee4f97](https://github.com/cloudquery/cloudquery/commit/1ee4f9766600e018e9afcdeb4aa11a38fccf7c9d))

## [2.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.1...plugins-transformer-basic-v2.2.2) (2025-04-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.78.0 ([#20597](https://github.com/cloudquery/cloudquery/issues/20597)) ([97111d7](https://github.com/cloudquery/cloudquery/commit/97111d7f32985b4ce64151a3282c9f8dfe558a3e))

## [2.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.2.0...plugins-transformer-basic-v2.2.1) (2025-04-17)


### Bug Fixes

* **deps:** Update module golang.org/x/net to v0.38.0 [SECURITY] ([#20558](https://github.com/cloudquery/cloudquery/issues/20558)) ([7a7a41a](https://github.com/cloudquery/cloudquery/commit/7a7a41a078cfb9164544fa60eea3c19a1c87aaaa))

## [2.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.1.3...plugins-transformer-basic-v2.2.0) (2025-04-15)


### Features

* Document how to escape dots and slashes in JSON paths ([#20554](https://github.com/cloudquery/cloudquery/issues/20554)) ([ae62143](https://github.com/cloudquery/cloudquery/commit/ae62143e00565a3ee881b93905bd9ef654c7d2a3))

## [2.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.1.2...plugins-transformer-basic-v2.1.3) (2025-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.77.0 ([#20528](https://github.com/cloudquery/cloudquery/issues/20528)) ([c219c22](https://github.com/cloudquery/cloudquery/commit/c219c2222582bc4a2d048399e8ab8350b2f4e648))

## [2.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.1.1...plugins-transformer-basic-v2.1.2) (2025-04-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.75.0 ([#20458](https://github.com/cloudquery/cloudquery/issues/20458)) ([346be39](https://github.com/cloudquery/cloudquery/commit/346be394ec9d39be2db65610791be4114bdc5307))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.76.0 ([#20499](https://github.com/cloudquery/cloudquery/issues/20499)) ([6c6c75a](https://github.com/cloudquery/cloudquery/commit/6c6c75aabf6c5585c71fcc649714f9f36fd2eefa))

## [2.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.1.0...plugins-transformer-basic-v2.1.1) (2025-03-26)


### Bug Fixes

* Update validation to include `add_primary_keys` kind ([#20439](https://github.com/cloudquery/cloudquery/issues/20439)) ([7247ebf](https://github.com/cloudquery/cloudquery/commit/7247ebf8ba2548fa55579edf56dceb58b4d0dae5))

## [2.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.0.4...plugins-transformer-basic-v2.1.0) (2025-03-25)


### Features

* Set Primary Key(s) for table ([#20437](https://github.com/cloudquery/cloudquery/issues/20437)) ([3d92b5d](https://github.com/cloudquery/cloudquery/commit/3d92b5d76f81659d288812842c6f15b21c42068e))


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.2.0 ([#20410](https://github.com/cloudquery/cloudquery/issues/20410)) ([ee081fb](https://github.com/cloudquery/cloudquery/commit/ee081fbb1ab7bd0c4c0955556dc6c76e17d4b9f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.2 ([#20434](https://github.com/cloudquery/cloudquery/issues/20434)) ([8db20d6](https://github.com/cloudquery/cloudquery/commit/8db20d6bc12153dc750857fe853ce2e3d95db65c))

## [2.0.4](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.0.3...plugins-transformer-basic-v2.0.4) (2025-03-20)


### Bug Fixes

* **deps:** Update module golang.org/x/net to v0.36.0 [SECURITY] ([#20358](https://github.com/cloudquery/cloudquery/issues/20358)) ([66dd378](https://github.com/cloudquery/cloudquery/commit/66dd3785af221a4eb0ab5d1d9820ff5d3ac54198))

## [2.0.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.0.2...plugins-transformer-basic-v2.0.3) (2025-03-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.1 ([#20311](https://github.com/cloudquery/cloudquery/issues/20311)) ([10f803f](https://github.com/cloudquery/cloudquery/commit/10f803f0555bdc062ccd3c7f30ffeff0746f53ab))

## [2.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.0.1...plugins-transformer-basic-v2.0.2) (2025-02-05)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.4 ([#20218](https://github.com/cloudquery/cloudquery/issues/20218)) ([9276249](https://github.com/cloudquery/cloudquery/commit/9276249f38c54565f25ef02f476b4cf4dc047482))

## [2.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v2.0.0...plugins-transformer-basic-v2.0.1) (2025-01-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.0 ([#20127](https://github.com/cloudquery/cloudquery/issues/20127)) ([6638205](https://github.com/cloudquery/cloudquery/commit/6638205f26d27c64ffb9bd686937d677688dc26a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.2 ([#20142](https://github.com/cloudquery/cloudquery/issues/20142)) ([75964e3](https://github.com/cloudquery/cloudquery/commit/75964e335f6d293bd60b7ebdf83474373069f2f4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.3 ([#20154](https://github.com/cloudquery/cloudquery/issues/20154)) ([847b6ce](https://github.com/cloudquery/cloudquery/commit/847b6ceefa2f60bad025c501823dbbd16330bfe7))

## [2.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.4.0...plugins-transformer-basic-v2.0.0) (2025-01-07)


### ⚠ BREAKING CHANGES

* Create non-nullable string columns ([#20115](https://github.com/cloudquery/cloudquery/issues/20115))

### Bug Fixes

* Create non-nullable string columns ([#20115](https://github.com/cloudquery/cloudquery/issues/20115)) ([4284761](https://github.com/cloudquery/cloudquery/commit/4284761d2c1150ac2876531cc4f3bb0d809a6fc4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.6 ([#20047](https://github.com/cloudquery/cloudquery/issues/20047)) ([e0ca8e0](https://github.com/cloudquery/cloudquery/commit/e0ca8e042f7531d305eb925de22bb972a8b136a8))

## [1.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.5...plugins-transformer-basic-v1.4.0) (2025-01-07)


### Features

* Add rename_column to basic transformer plugin ([#20025](https://github.com/cloudquery/cloudquery/issues/20025)) ([5174148](https://github.com/cloudquery/cloudquery/commit/5174148d976d408f1c3368d95106b1f25adcbe46))

## [1.3.5](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.4...plugins-transformer-basic-v1.3.5) (2025-01-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.4 ([#20005](https://github.com/cloudquery/cloudquery/issues/20005)) ([ce42c41](https://github.com/cloudquery/cloudquery/commit/ce42c4137f9f028301f7880f0dac7e9eb0350c28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.5 ([#20018](https://github.com/cloudquery/cloudquery/issues/20018)) ([f019725](https://github.com/cloudquery/cloudquery/commit/f01972543e11b1176b80cc9ae224adb759b59462))
* **deps:** Update module golang.org/x/net to v0.33.0 [SECURITY] ([#19975](https://github.com/cloudquery/cloudquery/issues/19975)) ([cfe9e1b](https://github.com/cloudquery/cloudquery/commit/cfe9e1b5a15cd24ec24edc4e2daaf9a4ebd0faf9))

## [1.3.4](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.3...plugins-transformer-basic-v1.3.4) (2024-12-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.0 ([#19958](https://github.com/cloudquery/cloudquery/issues/19958)) ([fd56059](https://github.com/cloudquery/cloudquery/commit/fd56059193394801e60413d41633d77977ff9e02))

## [1.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.2...plugins-transformer-basic-v1.3.3) (2024-12-12)


### Bug Fixes

* Bump SDK on transformer plugins ([#19929](https://github.com/cloudquery/cloudquery/issues/19929)) ([291fa4f](https://github.com/cloudquery/cloudquery/commit/291fa4f23177cd74528fdbf87e000eb56cffff93))

## [1.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.1...plugins-transformer-basic-v1.3.2) (2024-12-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.2 ([#19873](https://github.com/cloudquery/cloudquery/issues/19873)) ([1c294aa](https://github.com/cloudquery/cloudquery/commit/1c294aa23b14da8cef9f78ee1a7365e50f304534))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.0 ([#19911](https://github.com/cloudquery/cloudquery/issues/19911)) ([2df1161](https://github.com/cloudquery/cloudquery/commit/2df11619759e8211780274ae870aadb1832411d3))

## [1.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.3.0...plugins-transformer-basic-v1.3.1) (2024-12-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.1 ([#19834](https://github.com/cloudquery/cloudquery/issues/19834)) ([687cefd](https://github.com/cloudquery/cloudquery/commit/687cefd19d03767cd1d949d5a28db36e618699a8))

## [1.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.2.2...plugins-transformer-basic-v1.3.0) (2024-11-27)


### Features

* Add license information ([#19642](https://github.com/cloudquery/cloudquery/issues/19642)) ([a81edd6](https://github.com/cloudquery/cloudquery/commit/a81edd6c5e7c2a25f3396ac80983d28c4af2f1c7))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.69.0 ([#19677](https://github.com/cloudquery/cloudquery/issues/19677)) ([84cd7bd](https://github.com/cloudquery/cloudquery/commit/84cd7bd0e40b310a4e1db19422c5f9c64ccd515a))

## [1.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.2.1...plugins-transformer-basic-v1.2.2) (2024-11-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.3 ([#19604](https://github.com/cloudquery/cloudquery/issues/19604)) ([3d378ea](https://github.com/cloudquery/cloudquery/commit/3d378ea20dba9f2f66416545855b5bd15ee575cf))

## [1.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.2.0...plugins-transformer-basic-v1.2.1) (2024-11-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.0 ([#19515](https://github.com/cloudquery/cloudquery/issues/19515)) ([97c6d41](https://github.com/cloudquery/cloudquery/commit/97c6d41cc6962534c4c4cb1d3368dc38e6074383))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.2 ([#19565](https://github.com/cloudquery/cloudquery/issues/19565)) ([7e5fe64](https://github.com/cloudquery/cloudquery/commit/7e5fe6464d39173709107f512bab4da54a687d28))

## [1.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.5...plugins-transformer-basic-v1.2.0) (2024-10-28)


### Features

* JSON path support for basic transformer ([#19498](https://github.com/cloudquery/cloudquery/issues/19498)) ([875cd18](https://github.com/cloudquery/cloudquery/commit/875cd189b8cfea58807ed7d524c3b2a3d697a255))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.1 ([#19467](https://github.com/cloudquery/cloudquery/issues/19467)) ([7c20418](https://github.com/cloudquery/cloudquery/commit/7c20418bd8fbb5b9a74726c90251fcde9a53b94a))

## [1.1.5](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.4...plugins-transformer-basic-v1.1.5) (2024-10-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.0 ([#19423](https://github.com/cloudquery/cloudquery/issues/19423)) ([50ebeb7](https://github.com/cloudquery/cloudquery/commit/50ebeb7b78779281a1e22c79d676e3a14a8f668a))

## [1.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.3...plugins-transformer-basic-v1.1.4) (2024-10-15)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.1 ([#19380](https://github.com/cloudquery/cloudquery/issues/19380)) ([0b37067](https://github.com/cloudquery/cloudquery/commit/0b3706722e10da4e5f065b86927c555df5fd350f))

## [1.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.2...plugins-transformer-basic-v1.1.3) (2024-10-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.64.0 ([#19287](https://github.com/cloudquery/cloudquery/issues/19287)) ([49941ee](https://github.com/cloudquery/cloudquery/commit/49941ee0c985fe6cb88581818064c8152a388304))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.65.0 ([#19322](https://github.com/cloudquery/cloudquery/issues/19322)) ([87a68ea](https://github.com/cloudquery/cloudquery/commit/87a68ea489068a621948112137f987252b83273c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.0 ([#19332](https://github.com/cloudquery/cloudquery/issues/19332)) ([137a232](https://github.com/cloudquery/cloudquery/commit/137a2328637ef226e5dba446b92c2d670f798540))

## [1.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.1...plugins-transformer-basic-v1.1.2) (2024-09-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.63.0 ([#19176](https://github.com/cloudquery/cloudquery/issues/19176)) ([00b2de0](https://github.com/cloudquery/cloudquery/commit/00b2de08ed424b7dbcc60a143a386c9c42133a70))

## [1.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.1.0...plugins-transformer-basic-v1.1.1) (2024-09-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.62.0 ([#19137](https://github.com/cloudquery/cloudquery/issues/19137)) ([ed315d0](https://github.com/cloudquery/cloudquery/commit/ed315d011d6a205e1a8ba851570f8e9533698c52))

## [1.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.0.2...plugins-transformer-basic-v1.1.0) (2024-09-13)


### Features

* Add new transform that adds a column with the current timestamp ([#19126](https://github.com/cloudquery/cloudquery/issues/19126)) ([78d8065](https://github.com/cloudquery/cloudquery/commit/78d80652475c3f146ea32c0868c111a88d442ab2))

## [1.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.0.1...plugins-transformer-basic-v1.0.2) (2024-09-03)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.61.0 ([#19069](https://github.com/cloudquery/cloudquery/issues/19069)) ([bf8ab33](https://github.com/cloudquery/cloudquery/commit/bf8ab3356a44e3fee8e03f68fbc3994471cdb6fa))

## [1.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-transformer-basic-v1.0.0...plugins-transformer-basic-v1.0.1) (2024-08-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.59.0 ([#18881](https://github.com/cloudquery/cloudquery/issues/18881)) ([8f7667f](https://github.com/cloudquery/cloudquery/commit/8f7667f78c89514203806a458dafcbf3f389e45b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.60.0 ([#18922](https://github.com/cloudquery/cloudquery/issues/18922)) ([7626636](https://github.com/cloudquery/cloudquery/commit/7626636913f7a0b26fb4abd25202697ace7b7132))

## 1.0.0 (2024-08-05)


### Features

* Implement basic transformer (add/remove/obfuscate columns) ([#18704](https://github.com/cloudquery/cloudquery/issues/18704)) ([704102f](https://github.com/cloudquery/cloudquery/commit/704102fb564f97f44ce653404d214ecd38fb8c89))
* Support table name changes on basic transformer. ([#18833](https://github.com/cloudquery/cloudquery/issues/18833)) ([67d3701](https://github.com/cloudquery/cloudquery/commit/67d3701e6e49d6dcbb7844cc654ae8fe2223d6ad))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.0 ([#18448](https://github.com/cloudquery/cloudquery/issues/18448)) ([a5850e1](https://github.com/cloudquery/cloudquery/commit/a5850e1190e7d40437b3fbcea5c3b8f6b4b059ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v4 ([#18822](https://github.com/cloudquery/cloudquery/issues/18822)) ([bfd8765](https://github.com/cloudquery/cloudquery/commit/bfd87651d0fbd5c8346e2b320526bd834ef2aa07))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v4 ([#18842](https://github.com/cloudquery/cloudquery/issues/18842)) ([39beee4](https://github.com/cloudquery/cloudquery/commit/39beee4fa328018fa2a1ee703ebc8f1118137d54))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.0 ([#18821](https://github.com/cloudquery/cloudquery/issues/18821)) ([ef364a2](https://github.com/cloudquery/cloudquery/commit/ef364a26ae0f8064bcf10d683c9ebc2dac8d60f6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.1 ([#18830](https://github.com/cloudquery/cloudquery/issues/18830)) ([605c202](https://github.com/cloudquery/cloudquery/commit/605c2027954f06f8314bad4ebb4f8fb378e7ce93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.0 ([#18839](https://github.com/cloudquery/cloudquery/issues/18839)) ([6b57bca](https://github.com/cloudquery/cloudquery/commit/6b57bca07781db60497006b870d241609ebc8aab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.1 ([#18852](https://github.com/cloudquery/cloudquery/issues/18852)) ([4320340](https://github.com/cloudquery/cloudquery/commit/4320340ac9a0db098696f567956e8b0c721f714c))
