# Changelog

## [5.5.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.5.2...plugins-destination-snowflake-v5.5.3) (2027-01-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.4 ([#23983](https://github.com/cloudquery/cloudquery/issues/23983)) ([4e38607](https://github.com/cloudquery/cloudquery/commit/4e38607af3ab59dd14676258f308b614bafe3b5a))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.4.1 ([#23999](https://github.com/cloudquery/cloudquery/issues/23999)) ([9aa5054](https://github.com/cloudquery/cloudquery/commit/9aa505440b804a4b1fbee24b4232a891fbb21dc5))

## [5.5.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.5.1...plugins-destination-snowflake-v5.5.2) (2026-12-22)


### Bug Fixes

* **deps:** Update go module directive to v1.27.4 ([#23892](https://github.com/cloudquery/cloudquery/issues/23892)) ([cdd644f](https://github.com/cloudquery/cloudquery/commit/cdd644f132b06112819ac568913607bc1c779011))
* Migrate Snowflake primary key column renames without losing rows ATL-989 ([#23945](https://github.com/cloudquery/cloudquery/issues/23945)) ([15e443f](https://github.com/cloudquery/cloudquery/commit/15e443f18134965c9fda8a428a13a6af7bc10215))

## [5.5.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.5.0...plugins-destination-snowflake-v5.5.1) (2026-12-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.3 ([#23913](https://github.com/cloudquery/cloudquery/issues/23913)) ([28af077](https://github.com/cloudquery/cloudquery/commit/28af077c03e47a776562c90876390deac2f5b56e))
* Keep the last row for each primary key in a Snowflake MERGE batch ([#23903](https://github.com/cloudquery/cloudquery/issues/23903)) ([9e34d55](https://github.com/cloudquery/cloudquery/commit/9e34d55e284237873da579f7e817f291585cb641))
* Migrate Snowflake primary key changes without losing the key or rows APO-2110 ([#23915](https://github.com/cloudquery/cloudquery/issues/23915)) ([187c9df](https://github.com/cloudquery/cloudquery/commit/187c9df88bd767094f979a62a3382b1478ff0816))

## [5.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.4.0...plugins-destination-snowflake-v5.5.0) (2026-12-04)


### Features

* Drop support for source plugins on protocol v1 and v2 (plugin-sdk v3 and older) ([#23705](https://github.com/cloudquery/cloudquery/issues/23705)) ([16e0c4d](https://github.com/cloudquery/cloudquery/commit/16e0c4d4e68843cdb3648dd281b7098b7a56e949))


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 3835a01 ([#23803](https://github.com/cloudquery/cloudquery/issues/23803)) ([f338333](https://github.com/cloudquery/cloudquery/commit/f338333cd47ca7384020827c3f91fbbdf7ff1ba8))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.9.0 ([#23789](https://github.com/cloudquery/cloudquery/issues/23789)) ([49c5dd6](https://github.com/cloudquery/cloudquery/commit/49c5dd6bb80af2cbb871025038e564387e2c5411))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.1 ([#23725](https://github.com/cloudquery/cloudquery/issues/23725)) ([c90bb25](https://github.com/cloudquery/cloudquery/commit/c90bb25d6f4147365685e80c27a3699488174a6b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.2 ([#23798](https://github.com/cloudquery/cloudquery/issues/23798)) ([190260b](https://github.com/cloudquery/cloudquery/commit/190260bb1916dc79a70ec1f31d349ce7027f223c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.1 ([#23622](https://github.com/cloudquery/cloudquery/issues/23622)) ([2427faa](https://github.com/cloudquery/cloudquery/commit/2427faa717b7c5bc291e205de401d5f04dfc68d1))
* **deps:** Update module github.com/goccy/go-json to v0.11.2 ([#23692](https://github.com/cloudquery/cloudquery/issues/23692)) ([749ef68](https://github.com/cloudquery/cloudquery/commit/749ef68bef47d20e68cdfb852558f4f813e0aa1d))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.3.0 ([#23694](https://github.com/cloudquery/cloudquery/issues/23694)) ([eaf0b2c](https://github.com/cloudquery/cloudquery/commit/eaf0b2cae70f930a0a7f65f58cfc6c4b96a4f91d))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.4.0 ([#23856](https://github.com/cloudquery/cloudquery/issues/23856)) ([d84be3b](https://github.com/cloudquery/cloudquery/commit/d84be3bcd9104163f55870c20af3faf62ae88fe3))
* **deps:** Update module golang.org/x/sync to v0.24.0 ([#23600](https://github.com/cloudquery/cloudquery/issues/23600)) ([b87ce6e](https://github.com/cloudquery/cloudquery/commit/b87ce6ec86c2fcb5a4f58f07241516b6bd29afff))
* Omit connection string from Snowflake destination connection errors ([#23742](https://github.com/cloudquery/cloudquery/issues/23742)) ([ec2e72b](https://github.com/cloudquery/cloudquery/commit/ec2e72ba925faf577a9b6743d41c36354479ef75))
* Quote table and column identifiers in Snowflake destination statements ([#23755](https://github.com/cloudquery/cloudquery/issues/23755)) ([2b4f493](https://github.com/cloudquery/cloudquery/commit/2b4f493be6abd133145a7b99d11e7484c09fc96c))

## [5.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.3.0...plugins-destination-snowflake-v5.4.0) (2026-10-21)


### Features

* Support flushing writes for state checkpoints ([#23564](https://github.com/cloudquery/cloudquery/issues/23564)) ([46825f9](https://github.com/cloudquery/cloudquery/commit/46825f956639a8b5c7626f4dad55acecd75566ff))


### Bug Fixes

* **deps:** Update go module directive to v1.27.3 ([#23580](https://github.com/cloudquery/cloudquery/issues/23580)) ([9d1c1b3](https://github.com/cloudquery/cloudquery/commit/9d1c1b37650263b7081296a5a5a0a77fbf8abf93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.0 ([#23567](https://github.com/cloudquery/cloudquery/issues/23567)) ([e42450d](https://github.com/cloudquery/cloudquery/commit/e42450d1d35ee7d5c15af590ee7189088a2bb0e7))

## [5.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.14...plugins-destination-snowflake-v5.3.0) (2026-10-08)


### Features

* Assess Snowflake schema impact without a database connection ([#23473](https://github.com/cloudquery/cloudquery/issues/23473)) ([893e58b](https://github.com/cloudquery/cloudquery/commit/893e58b40f8d2f85014fde2d9085e7699385bf38))


### Bug Fixes

* **deps:** Update go module directive to v1.26.6 ([#23344](https://github.com/cloudquery/cloudquery/issues/23344)) ([bfc2d40](https://github.com/cloudquery/cloudquery/commit/bfc2d406c5a6806479ca5b2313977324bdcd7c70))
* **deps:** Update go module directive to v1.27.1 ([#23402](https://github.com/cloudquery/cloudquery/issues/23402)) ([9e24c06](https://github.com/cloudquery/cloudquery/commit/9e24c066c451a1e3ae0576a45c9447e938909e19))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.8.0 ([#23409](https://github.com/cloudquery/cloudquery/issues/23409)) ([825ffd6](https://github.com/cloudquery/cloudquery/commit/825ffd66b700680e65d8119853b2b70072187ee7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.2 ([#23277](https://github.com/cloudquery/cloudquery/issues/23277)) ([d15a83d](https://github.com/cloudquery/cloudquery/commit/d15a83ddc3c2e8af081afa2745f1a54a9cec62ab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.3 ([#23330](https://github.com/cloudquery/cloudquery/issues/23330)) ([2502476](https://github.com/cloudquery/cloudquery/commit/2502476eb0933484ce7acb933b3b3c31b2ad4dea))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.4 ([#23389](https://github.com/cloudquery/cloudquery/issues/23389)) ([c7dc863](https://github.com/cloudquery/cloudquery/commit/c7dc86388bdc63e5eb663fdd36d70e8f99226d0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.6 ([#23414](https://github.com/cloudquery/cloudquery/issues/23414)) ([21c5ffe](https://github.com/cloudquery/cloudquery/commit/21c5ffe0dc57ed3bb7edd97026622b3068a151b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.97.0 ([#23485](https://github.com/cloudquery/cloudquery/issues/23485)) ([8684fe0](https://github.com/cloudquery/cloudquery/commit/8684fe076608257d1870ab12a0881f4998e6a7c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.98.0 ([#23486](https://github.com/cloudquery/cloudquery/issues/23486)) ([0787ffa](https://github.com/cloudquery/cloudquery/commit/0787ffa4957b19d8291212dc97ac4f1e8de8251b))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.2.0 ([#23445](https://github.com/cloudquery/cloudquery/issues/23445)) ([c1ae8b9](https://github.com/cloudquery/cloudquery/commit/c1ae8b9ab1e38038b445a0b5093c3c289129c4ae))
* **deps:** Update module github.com/stretchr/testify to v1.12.1 ([#23322](https://github.com/cloudquery/cloudquery/issues/23322)) ([58653f2](https://github.com/cloudquery/cloudquery/commit/58653f29c681bb584bcd2cfda92691fcba3d9005))
* **deps:** Update module golang.org/x/sync to v0.23.0 ([#23448](https://github.com/cloudquery/cloudquery/issues/23448)) ([0f19774](https://github.com/cloudquery/cloudquery/commit/0f19774bbeebc91802de5990f90d139d50be702f))
* **deps:** Update module google.golang.org/grpc to v1.83.2 [SECURITY] ([#23380](https://github.com/cloudquery/cloudquery/issues/23380)) ([007120e](https://github.com/cloudquery/cloudquery/commit/007120e198fdaa3e6ac9f4d010d46282cccd1281))

## [5.2.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.13...plugins-destination-snowflake-v5.2.14) (2026-08-20)


### Bug Fixes

* Snowflake migrating only first table in batch ([#23261](https://github.com/cloudquery/cloudquery/issues/23261)) ([006f165](https://github.com/cloudquery/cloudquery/commit/006f165a39582fcaf25ba61747f47d7730a35624))

## [5.2.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.12...plugins-destination-snowflake-v5.2.13) (2026-08-12)


### Bug Fixes

* Create Snowflake stage and file format if not exists to avoid concurrent write data loss ([#23175](https://github.com/cloudquery/cloudquery/issues/23175)) ([eeb957a](https://github.com/cloudquery/cloudquery/commit/eeb957a1e73e09171c4b822d274a840040e1e061))
* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23069](https://github.com/cloudquery/cloudquery/issues/23069)) ([4f3b70b](https://github.com/cloudquery/cloudquery/commit/4f3b70b3324698820baf74f4f7060762699e8fa3))
* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23114](https://github.com/cloudquery/cloudquery/issues/23114)) ([75a37bb](https://github.com/cloudquery/cloudquery/commit/75a37bb413b200f39e8f58a638b84996ecc57092))
* **deps:** Update go module directive to v1.26.5 ([#23182](https://github.com/cloudquery/cloudquery/issues/23182)) ([e8bc921](https://github.com/cloudquery/cloudquery/commit/e8bc9211beeec85bf5e76ab673968377a74f0cab))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.7.0 ([#23163](https://github.com/cloudquery/cloudquery/issues/23163)) ([7df4831](https://github.com/cloudquery/cloudquery/commit/7df4831f6f83607541b187dd2bb40ad366465897))
* **deps:** Update module golang.org/x/sync to v0.22.0 ([#23212](https://github.com/cloudquery/cloudquery/issues/23212)) ([6b4ba50](https://github.com/cloudquery/cloudquery/commit/6b4ba50bd7fb487f8915f7bd29daf4acbe4d4d1c))
* **deps:** Update module google.golang.org/grpc to v1.82.1 [SECURITY] ([#23155](https://github.com/cloudquery/cloudquery/issues/23155)) ([f80a2cc](https://github.com/cloudquery/cloudquery/commit/f80a2cc4032aefb90c49ea5f1de081b50df93f22))
* Document staged loading and Snowpipe ([#23244](https://github.com/cloudquery/cloudquery/issues/23244)) ([b49e221](https://github.com/cloudquery/cloudquery/commit/b49e2217b38069bcfbc3a040a4b029838a4b8616))

## [5.2.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.11...plugins-destination-snowflake-v5.2.12) (2026-07-10)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 45e7e20 ([#23047](https://github.com/cloudquery/cloudquery/issues/23047)) ([0eebce9](https://github.com/cloudquery/cloudquery/commit/0eebce9592d70f52dbb8daaf73ba4c4d71a02906))
* **deps:** Update go module directive to v1.26.4 ([#22996](https://github.com/cloudquery/cloudquery/issues/22996)) ([4c6a6b1](https://github.com/cloudquery/cloudquery/commit/4c6a6b19b9c85ea3f69276a77b9213d76bf744c5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.3 ([#22946](https://github.com/cloudquery/cloudquery/issues/22946)) ([b9aac1f](https://github.com/cloudquery/cloudquery/commit/b9aac1f3ab9eb846bb165aa2978be314ee6b8eaf))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.1.0 ([#23031](https://github.com/cloudquery/cloudquery/issues/23031)) ([4f38840](https://github.com/cloudquery/cloudquery/commit/4f388406d5189274a124bd264e7dbbf5a4d771c2))
* **deps:** Update module golang.org/x/crypto to v0.52.0 [SECURITY] ([#23062](https://github.com/cloudquery/cloudquery/issues/23062)) ([f8455ff](https://github.com/cloudquery/cloudquery/commit/f8455ff1a826bc7ab3f2bb641eb5244bf2a1fa59))
* **deps:** Update module golang.org/x/net to v0.55.0 [SECURITY] ([#23049](https://github.com/cloudquery/cloudquery/issues/23049)) ([74bb68e](https://github.com/cloudquery/cloudquery/commit/74bb68ef06456b56a22dfb96744a72319a6ce8b7))
* **deps:** Update module golang.org/x/net to v0.56.0 ([#23033](https://github.com/cloudquery/cloudquery/issues/23033)) ([43c367a](https://github.com/cloudquery/cloudquery/commit/43c367a645b5e26781b06039a0780cffb40bb2cd))
* **deps:** Update module golang.org/x/sync to v0.21.0 ([#23034](https://github.com/cloudquery/cloudquery/issues/23034)) ([ca16ef2](https://github.com/cloudquery/cloudquery/commit/ca16ef207a03115899e564320fed0ebcacb19398))

## [5.2.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.10...plugins-destination-snowflake-v5.2.11) (2026-06-02)


### Bug Fixes

* **deps:** Update go module directive to v1.26.3 ([#22869](https://github.com/cloudquery/cloudquery/issues/22869)) ([ce8d270](https://github.com/cloudquery/cloudquery/commit/ce8d270429e6503b849910035b761effcdbe62ab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.2 ([#22836](https://github.com/cloudquery/cloudquery/issues/22836)) ([86c88b9](https://github.com/cloudquery/cloudquery/commit/86c88b9ce6a26cc85e4503c7507c24c5b22581e3))
* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.0.2 ([#22884](https://github.com/cloudquery/cloudquery/issues/22884)) ([ab97cb9](https://github.com/cloudquery/cloudquery/commit/ab97cb9cd68ecba021816952194b772ba9909d7e))

## [5.2.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.9...plugins-destination-snowflake-v5.2.10) (2026-05-12)


### Bug Fixes

* **deps:** Update dependency go to v1.26.2 ([#22805](https://github.com/cloudquery/cloudquery/issues/22805)) ([59aeaf3](https://github.com/cloudquery/cloudquery/commit/59aeaf3355ed1b82e8675944d6ea3d48d5f80a39))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.6.0 ([#22806](https://github.com/cloudquery/cloudquery/issues/22806)) ([2a7e7d2](https://github.com/cloudquery/cloudquery/commit/2a7e7d21a005267915db763397c1e415e37405da))
* **deps:** Update module github.com/rs/zerolog to v1.35.1 ([#22784](https://github.com/cloudquery/cloudquery/issues/22784)) ([7aa1d85](https://github.com/cloudquery/cloudquery/commit/7aa1d854e61a499efb5b6f181524719b60309905))
* **deps:** Update module golang.org/x/term to v0.42.0 ([#22786](https://github.com/cloudquery/cloudquery/issues/22786)) ([b4a7483](https://github.com/cloudquery/cloudquery/commit/b4a7483737409bc227704cbe49f9cfe515e89a5d))

## [5.2.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.8...plugins-destination-snowflake-v5.2.9) (2026-04-27)


### Bug Fixes

* **deps:** Update module github.com/snowflakedb/gosnowflake/v2 to v2.0.1 ([#22753](https://github.com/cloudquery/cloudquery/issues/22753)) ([a85e567](https://github.com/cloudquery/cloudquery/commit/a85e5679347fd4654f784c0f54e620d1d7aef83e))

## [5.2.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.7...plugins-destination-snowflake-v5.2.8) (2026-04-27)


### Bug Fixes

* Avoid panic during an empty write ([#22750](https://github.com/cloudquery/cloudquery/issues/22750)) ([0a69663](https://github.com/cloudquery/cloudquery/commit/0a69663925dea35e45178a34dbd69e00ff657e52))
* **deps:** Update module google.golang.org/api to v0.275.0 ([#22590](https://github.com/cloudquery/cloudquery/issues/22590)) ([0e4cedc](https://github.com/cloudquery/cloudquery/commit/0e4cedc995e977a7dded30b2abeaf916c95abb90))

## [5.2.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.6...plugins-destination-snowflake-v5.2.7) (2026-04-15)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream to v1.7.8 [SECURITY] ([#22493](https://github.com/cloudquery/cloudquery/issues/22493)) ([bfc0e61](https://github.com/cloudquery/cloudquery/commit/bfc0e610bcff5857b609495ba24c6674ffbba34f))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.97.3 [SECURITY] ([#22494](https://github.com/cloudquery/cloudquery/issues/22494)) ([605bf84](https://github.com/cloudquery/cloudquery/commit/605bf84dff9bf7fbcc5d19a93a9aca7426c86e2b))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v2 ([#22439](https://github.com/cloudquery/cloudquery/issues/22439)) ([5417c8e](https://github.com/cloudquery/cloudquery/commit/5417c8e00bfbc188c795075775e89e818ecb7c88))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp to v0.19.0 [SECURITY] ([#22495](https://github.com/cloudquery/cloudquery/issues/22495)) ([c0a38fd](https://github.com/cloudquery/cloudquery/commit/c0a38fdaddfedba15ff33805985321273f5c7a48))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp to v1.43.0 [SECURITY] ([#22496](https://github.com/cloudquery/cloudquery/issues/22496)) ([1cf6439](https://github.com/cloudquery/cloudquery/commit/1cf6439317babce658328a996e995a7fc4e6644b))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [SECURITY] ([#22497](https://github.com/cloudquery/cloudquery/issues/22497)) ([122ba44](https://github.com/cloudquery/cloudquery/commit/122ba442592fbb0437217eeee9203284ce0a8017))

## [5.2.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.5...plugins-destination-snowflake-v5.2.6) (2026-04-03)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 8dfb902 ([#22368](https://github.com/cloudquery/cloudquery/issues/22368)) ([10faff2](https://github.com/cloudquery/cloudquery/commit/10faff23b1972ef5d1bdf32063db2aeecdca23f8))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.1 ([#22402](https://github.com/cloudquery/cloudquery/issues/22402)) ([c2c84bf](https://github.com/cloudquery/cloudquery/commit/c2c84bf779932b4ff556303a2378ddbbdd3bc4f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.1 ([#22461](https://github.com/cloudquery/cloudquery/issues/22461)) ([86d7bb6](https://github.com/cloudquery/cloudquery/commit/86d7bb6510172cd6d7c6ce78a1a468339465c307))

## [5.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.4...plugins-destination-snowflake-v5.2.5) (2026-03-27)


### Bug Fixes

* **deps:** Update module github.com/buger/jsonparser to v1.1.2 [SECURITY] ([#22325](https://github.com/cloudquery/cloudquery/issues/22325)) ([816b4a0](https://github.com/cloudquery/cloudquery/commit/816b4a0b3b5ddc39e7f21f34f66059863906d9d9))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.0 ([#22347](https://github.com/cloudquery/cloudquery/issues/22347)) ([782290d](https://github.com/cloudquery/cloudquery/commit/782290dbfc1f9a24f6a5ef805d770db5124e00a1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.6 ([#22318](https://github.com/cloudquery/cloudquery/issues/22318)) ([ddde2f0](https://github.com/cloudquery/cloudquery/commit/ddde2f052123ca5561f0e67ea77c14d5bff53cef))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.7 ([#22338](https://github.com/cloudquery/cloudquery/issues/22338)) ([5d71062](https://github.com/cloudquery/cloudquery/commit/5d71062b1d6c2b7cbce4539beedbbbc6c5361819))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.0 ([#22354](https://github.com/cloudquery/cloudquery/issues/22354)) ([35ed376](https://github.com/cloudquery/cloudquery/commit/35ed3768dfc3691f22b21ab863ecd7f1f96665b5))
* **deps:** Update module google.golang.org/grpc to v1.79.3 [SECURITY] ([#22268](https://github.com/cloudquery/cloudquery/issues/22268)) ([3066881](https://github.com/cloudquery/cloudquery/commit/30668813574daee971cb94984327784eb455edd5))
* Update old subdomain URLs to new path-based domains ([#22319](https://github.com/cloudquery/cloudquery/issues/22319)) ([a7cec25](https://github.com/cloudquery/cloudquery/commit/a7cec25bfcedc0a6f8b147ec6ee7b84bf02ed65c))

## [5.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.3...plugins-destination-snowflake-v5.2.4) (2026-03-16)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.2 ([#22195](https://github.com/cloudquery/cloudquery/issues/22195)) ([6a70686](https://github.com/cloudquery/cloudquery/commit/6a70686dff5903bc0f37b8695ddc6c9f7e3339d0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.4 ([#22219](https://github.com/cloudquery/cloudquery/issues/22219)) ([f3899b3](https://github.com/cloudquery/cloudquery/commit/f3899b3c4e525fc6302db9a995e25979b219cc29))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.5 ([#22222](https://github.com/cloudquery/cloudquery/issues/22222)) ([96f95cd](https://github.com/cloudquery/cloudquery/commit/96f95cdede05015fb1ed266034f02be1409395f3))

## [5.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.2...plugins-destination-snowflake-v5.2.3) (2026-03-06)


### Bug Fixes

* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.19.0 ([#22146](https://github.com/cloudquery/cloudquery/issues/22146)) ([dab7e17](https://github.com/cloudquery/cloudquery/commit/dab7e17a5382c11b58be6cf505f09bed266ed5ef))
* **deps:** Update module go.opentelemetry.io/otel/sdk to v1.40.0 [SECURITY] ([#22099](https://github.com/cloudquery/cloudquery/issues/22099)) ([605e22f](https://github.com/cloudquery/cloudquery/commit/605e22ffbdda5a416899e307a3fb348864d2538f))

## [5.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.1...plugins-destination-snowflake-v5.2.2) (2026-02-26)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.37 ([#22036](https://github.com/cloudquery/cloudquery/issues/22036)) ([060bf34](https://github.com/cloudquery/cloudquery/commit/060bf34cb8f15f277d306eea012d5a4d938fb350))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.3 ([#22073](https://github.com/cloudquery/cloudquery/issues/22073)) ([5e82838](https://github.com/cloudquery/cloudquery/commit/5e82838e24b7eb17d437d14c56b2c7b34a1d8d2f))

## [5.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.2.0...plugins-destination-snowflake-v5.2.1) (2026-02-12)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.1 ([#21993](https://github.com/cloudquery/cloudquery/issues/21993)) ([33229b7](https://github.com/cloudquery/cloudquery/commit/33229b7ba1989ba9781aed5b350d3f7f7763628a))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.36 ([#22012](https://github.com/cloudquery/cloudquery/issues/22012)) ([d69d54f](https://github.com/cloudquery/cloudquery/commit/d69d54f29082a637b190f1368f4c910e9530f030))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.1 ([#22011](https://github.com/cloudquery/cloudquery/issues/22011)) ([eae949e](https://github.com/cloudquery/cloudquery/commit/eae949e5351053bbcb4f09e8f1dccd58d4a9016b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.2 ([#22016](https://github.com/cloudquery/cloudquery/issues/22016)) ([1b5c4b1](https://github.com/cloudquery/cloudquery/commit/1b5c4b1385b3bc693c88f9700ecf49c66fa18ca8))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.18.1 ([#21922](https://github.com/cloudquery/cloudquery/issues/21922)) ([8144c1c](https://github.com/cloudquery/cloudquery/commit/8144c1c191bdd6f33eec8e3d563980b6ff2956f2))

## [5.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.7...plugins-destination-snowflake-v5.2.0) (2026-01-15)


### Features

* Bring back Sentry DSNs for existing projects ([#21808](https://github.com/cloudquery/cloudquery/issues/21808)) ([a3b5aeb](https://github.com/cloudquery/cloudquery/commit/a3b5aebc5c7fb8f1253f196d3a8f4fb23b237aae))

## [5.1.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.6...plugins-destination-snowflake-v5.1.7) (2026-01-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.34 ([#21776](https://github.com/cloudquery/cloudquery/issues/21776)) ([44fad18](https://github.com/cloudquery/cloudquery/commit/44fad18d228cb61dc9a9311143abdb71d34f2c79))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.35 ([#21798](https://github.com/cloudquery/cloudquery/issues/21798)) ([451444f](https://github.com/cloudquery/cloudquery/commit/451444fee39e1ac7991e3be8cce41dac34754571))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.0 ([#21811](https://github.com/cloudquery/cloudquery/issues/21811)) ([c22bc0a](https://github.com/cloudquery/cloudquery/commit/c22bc0a15bd69428eaed263a4de467a0d601b749))

## [5.1.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.5...plugins-destination-snowflake-v5.1.6) (2025-12-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.1 ([#21682](https://github.com/cloudquery/cloudquery/issues/21682)) ([8a7596b](https://github.com/cloudquery/cloudquery/commit/8a7596bd5a15e4b79bdb26f385be9eaeafdae108))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.0 ([#21710](https://github.com/cloudquery/cloudquery/issues/21710)) ([f0f2c5b](https://github.com/cloudquery/cloudquery/commit/f0f2c5b5de8f3d3a5cb6a049f0035f17e9d7bbb6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.1 ([#21725](https://github.com/cloudquery/cloudquery/issues/21725)) ([aa46079](https://github.com/cloudquery/cloudquery/commit/aa460797637559c010152c639d2d4363caf3491d))
* **deps:** Update module github.com/dvsekhvalnov/jose2go to v1.7.0 [SECURITY] ([#21620](https://github.com/cloudquery/cloudquery/issues/21620)) ([00e8f5c](https://github.com/cloudquery/cloudquery/commit/00e8f5c19af494304c9dcd048e5792174e5edc11))
* **deps:** Update module golang.org/x/crypto to v0.45.0 [SECURITY] ([#21647](https://github.com/cloudquery/cloudquery/issues/21647)) ([d3f1ff8](https://github.com/cloudquery/cloudquery/commit/d3f1ff8759f26cf5762e51cbd661c70ec9ca2eb4))

## [5.1.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.4...plugins-destination-snowflake-v5.1.5) (2025-11-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.0 ([#21579](https://github.com/cloudquery/cloudquery/issues/21579)) ([496d29a](https://github.com/cloudquery/cloudquery/commit/496d29af60229bcf5b62f4641467bc6b9eda8e9c))

## [5.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.3...plugins-destination-snowflake-v5.1.4) (2025-11-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.33 ([#21571](https://github.com/cloudquery/cloudquery/issues/21571)) ([4abf18d](https://github.com/cloudquery/cloudquery/commit/4abf18d1060aeb7cad06110bf600268a7da74366))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.91.0 ([#21537](https://github.com/cloudquery/cloudquery/issues/21537)) ([db6f9a0](https://github.com/cloudquery/cloudquery/commit/db6f9a083ab8dddb21f15142b058dadb2a54d49e))

## [5.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.2...plugins-destination-snowflake-v5.1.3) (2025-10-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.32 ([#21413](https://github.com/cloudquery/cloudquery/issues/21413)) ([3d3b1cc](https://github.com/cloudquery/cloudquery/commit/3d3b1cc86d676095321e4304a6c04b5b3c4a1278))

## [5.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.1...plugins-destination-snowflake-v5.1.2) (2025-09-05)


### Bug Fixes

* Snowflake unique constraint drop ([#21340](https://github.com/cloudquery/cloudquery/issues/21340)) ([0c86707](https://github.com/cloudquery/cloudquery/commit/0c867072340dff48f875f0cea235db54d888aef4))

## [5.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.1.0...plugins-destination-snowflake-v5.1.1) (2025-09-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.1 ([#21315](https://github.com/cloudquery/cloudquery/issues/21315)) ([cc51f55](https://github.com/cloudquery/cloudquery/commit/cc51f55e575336297662fd0d0495e919f020e71a))

## [5.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.0.1...plugins-destination-snowflake-v5.1.0) (2025-08-28)


### Features

* Added Type Documentation ([#21279](https://github.com/cloudquery/cloudquery/issues/21279)) ([d2945a1](https://github.com/cloudquery/cloudquery/commit/d2945a1caf48505bc6c11f9a9d59723018df8601))

## [5.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v5.0.0...plugins-destination-snowflake-v5.0.1) (2025-08-27)


### Bug Fixes

* Use Decimal128 for NUMBER(38,0) ([#21286](https://github.com/cloudquery/cloudquery/issues/21286)) ([837b87d](https://github.com/cloudquery/cloudquery/commit/837b87d6e354eeb8050eed1e0983418349a61207))

## [5.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.5...plugins-destination-snowflake-v5.0.0) (2025-08-27)


### ⚠ BREAKING CHANGES

* Update migration strategy ([#21277](https://github.com/cloudquery/cloudquery/issues/21277))

### Bug Fixes

* Update migration strategy ([#21277](https://github.com/cloudquery/cloudquery/issues/21277)) ([73796e8](https://github.com/cloudquery/cloudquery/commit/73796e8541c01ccfc92181fbd69976dbd1871571))

## [4.5.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.4...plugins-destination-snowflake-v4.5.5) (2025-08-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.0 ([#21238](https://github.com/cloudquery/cloudquery/issues/21238)) ([deb4cee](https://github.com/cloudquery/cloudquery/commit/deb4cee9012b1506d48db44de78d104b498813cf))

## [4.5.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.3...plugins-destination-snowflake-v4.5.4) (2025-07-31)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.0 ([#21132](https://github.com/cloudquery/cloudquery/issues/21132)) ([1db1daa](https://github.com/cloudquery/cloudquery/commit/1db1daa7df2b3298ed84b4cc86d85bf8c128f037))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.1 ([#21164](https://github.com/cloudquery/cloudquery/issues/21164)) ([7450686](https://github.com/cloudquery/cloudquery/commit/745068650a195dcba4125b484b5f44ea6adcda75))

## [4.5.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.2...plugins-destination-snowflake-v4.5.3) (2025-07-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.3 ([#21010](https://github.com/cloudquery/cloudquery/issues/21010)) ([c78cff9](https://github.com/cloudquery/cloudquery/commit/c78cff97ca8819ffc58a1ecb9fea7e2a9dbc1ffa))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.4 ([#21104](https://github.com/cloudquery/cloudquery/issues/21104)) ([44f77c8](https://github.com/cloudquery/cloudquery/commit/44f77c883bee4dd9cfc1f71f0cf4675452ed49ae))

## [4.5.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.1...plugins-destination-snowflake-v4.5.2) (2025-07-15)


### Bug Fixes

* **deps:** Update github.com/cloudquery/sjson digest to 737185f ([#21023](https://github.com/cloudquery/cloudquery/issues/21023)) ([60f00a1](https://github.com/cloudquery/cloudquery/commit/60f00a17ee6e5dbbec3f2160af5a2ffd4facc8e4))

## [4.5.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.5.0...plugins-destination-snowflake-v4.5.1) (2025-07-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.1 ([#20982](https://github.com/cloudquery/cloudquery/issues/20982)) ([5f23857](https://github.com/cloudquery/cloudquery/commit/5f2385702c9a50390b95104b05f5d211032d6d44))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.2 ([#21008](https://github.com/cloudquery/cloudquery/issues/21008)) ([67fc3e2](https://github.com/cloudquery/cloudquery/commit/67fc3e254eac125d19fb962551e543714a2d39dd))

## [4.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.20...plugins-destination-snowflake-v4.5.0) (2025-07-02)


### Features

* Support Snowpark container service ([#20927](https://github.com/cloudquery/cloudquery/issues/20927)) ([eeddeb5](https://github.com/cloudquery/cloudquery/commit/eeddeb5c02186500dfeb4a9b3d42546260f78fbc))

## [4.4.20](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.19...plugins-destination-snowflake-v4.4.20) (2025-07-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.29 ([#20947](https://github.com/cloudquery/cloudquery/issues/20947)) ([af179be](https://github.com/cloudquery/cloudquery/commit/af179be0ef3223c81a30af9bc229149fc64c9bf1))

## [4.4.19](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.18...plugins-destination-snowflake-v4.4.19) (2025-05-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.82.0 ([#20814](https://github.com/cloudquery/cloudquery/issues/20814)) ([6503ea9](https://github.com/cloudquery/cloudquery/commit/6503ea9d7945dd0bcfe5c8e4cbf407e40ea1e4de))

## [4.4.18](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.17...plugins-destination-snowflake-v4.4.18) (2025-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.2 ([#20778](https://github.com/cloudquery/cloudquery/issues/20778)) ([525352c](https://github.com/cloudquery/cloudquery/commit/525352c3d5ce3dd258358b7396b2cebd6ae3ce87))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.3 ([#20802](https://github.com/cloudquery/cloudquery/issues/20802)) ([2ba2f8e](https://github.com/cloudquery/cloudquery/commit/2ba2f8e59687b329d90bd07461e5ae967e0489f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.81.0 ([#20806](https://github.com/cloudquery/cloudquery/issues/20806)) ([567e252](https://github.com/cloudquery/cloudquery/commit/567e2524195d7f15e7d04f1fec2d8839c7735756))

## [4.4.17](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.16...plugins-destination-snowflake-v4.4.17) (2025-05-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.27 ([#20757](https://github.com/cloudquery/cloudquery/issues/20757)) ([281a0e4](https://github.com/cloudquery/cloudquery/commit/281a0e43702050786f8424d856dd8509da3480a4))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.28 ([#20759](https://github.com/cloudquery/cloudquery/issues/20759)) ([9aaff23](https://github.com/cloudquery/cloudquery/commit/9aaff23ba9bcaed59db0e56c71a635346eb86a71))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.0 ([#20729](https://github.com/cloudquery/cloudquery/issues/20729)) ([35e88d7](https://github.com/cloudquery/cloudquery/commit/35e88d7eab95f4f75c8f45092bfcec0e186f71e5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.1 ([#20765](https://github.com/cloudquery/cloudquery/issues/20765)) ([a780ebf](https://github.com/cloudquery/cloudquery/commit/a780ebf3ab39afac488fdded773e0530c3e6f016))

## [4.4.16](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.15...plugins-destination-snowflake-v4.4.16) (2025-05-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.1 ([#20692](https://github.com/cloudquery/cloudquery/issues/20692)) ([50f909e](https://github.com/cloudquery/cloudquery/commit/50f909e8f847d436b973721cf7450e505af72c67))

## [4.4.15](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.14...plugins-destination-snowflake-v4.4.15) (2025-04-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.0 ([#20636](https://github.com/cloudquery/cloudquery/issues/20636)) ([1ee4f97](https://github.com/cloudquery/cloudquery/commit/1ee4f9766600e018e9afcdeb4aa11a38fccf7c9d))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.13.3 [SECURITY] ([#20661](https://github.com/cloudquery/cloudquery/issues/20661)) ([dbaa2ea](https://github.com/cloudquery/cloudquery/commit/dbaa2eaf2569fdf6c227e3a7ef0dd416e09227c7))

## [4.4.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.13...plugins-destination-snowflake-v4.4.14) (2025-04-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.78.0 ([#20597](https://github.com/cloudquery/cloudquery/issues/20597)) ([97111d7](https://github.com/cloudquery/cloudquery/commit/97111d7f32985b4ce64151a3282c9f8dfe558a3e))

## [4.4.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.12...plugins-destination-snowflake-v4.4.13) (2025-04-17)


### Bug Fixes

* **deps:** Update module golang.org/x/net to v0.38.0 [SECURITY] ([#20558](https://github.com/cloudquery/cloudquery/issues/20558)) ([7a7a41a](https://github.com/cloudquery/cloudquery/commit/7a7a41a078cfb9164544fa60eea3c19a1c87aaaa))

## [4.4.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.11...plugins-destination-snowflake-v4.4.12) (2025-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.25 ([#20501](https://github.com/cloudquery/cloudquery/issues/20501)) ([19996da](https://github.com/cloudquery/cloudquery/commit/19996dab336a2a07bf200e007b183bf5ed38d957))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.26 ([#20537](https://github.com/cloudquery/cloudquery/issues/20537)) ([1175bd5](https://github.com/cloudquery/cloudquery/commit/1175bd5dc5918a17e42ad42e24842296f5c4b455))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.77.0 ([#20528](https://github.com/cloudquery/cloudquery/issues/20528)) ([c219c22](https://github.com/cloudquery/cloudquery/commit/c219c2222582bc4a2d048399e8ab8350b2f4e648))

## [4.4.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.10...plugins-destination-snowflake-v4.4.11) (2025-04-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.24 ([#20471](https://github.com/cloudquery/cloudquery/issues/20471)) ([d18d129](https://github.com/cloudquery/cloudquery/commit/d18d129ca00561b66cb85a1603bd6acb74ad6a27))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.76.0 ([#20499](https://github.com/cloudquery/cloudquery/issues/20499)) ([6c6c75a](https://github.com/cloudquery/cloudquery/commit/6c6c75aabf6c5585c71fcc649714f9f36fd2eefa))

## [4.4.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.9...plugins-destination-snowflake-v4.4.10) (2025-03-26)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.2.0 ([#20410](https://github.com/cloudquery/cloudquery/issues/20410)) ([ee081fb](https://github.com/cloudquery/cloudquery/commit/ee081fbb1ab7bd0c4c0955556dc6c76e17d4b9f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.2 ([#20434](https://github.com/cloudquery/cloudquery/issues/20434)) ([8db20d6](https://github.com/cloudquery/cloudquery/commit/8db20d6bc12153dc750857fe853ce2e3d95db65c))
* **deps:** Update module github.com/golang-jwt/jwt/v5 to v5.2.2 [SECURITY] ([#20407](https://github.com/cloudquery/cloudquery/issues/20407)) ([c6efff0](https://github.com/cloudquery/cloudquery/commit/c6efff091a2f039a3af04aa1077b9b01b4a2447b))

## [4.4.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.8...plugins-destination-snowflake-v4.4.9) (2025-03-20)


### Bug Fixes

* **deps:** Update module golang.org/x/net to v0.36.0 [SECURITY] ([#20358](https://github.com/cloudquery/cloudquery/issues/20358)) ([66dd378](https://github.com/cloudquery/cloudquery/commit/66dd3785af221a4eb0ab5d1d9820ff5d3ac54198))

## [4.4.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.7...plugins-destination-snowflake-v4.4.8) (2025-03-12)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.1 ([#20311](https://github.com/cloudquery/cloudquery/issues/20311)) ([10f803f](https://github.com/cloudquery/cloudquery/commit/10f803f0555bdc062ccd3c7f30ffeff0746f53ab))

## [4.4.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.6...plugins-destination-snowflake-v4.4.7) (2025-02-05)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.23 ([#20216](https://github.com/cloudquery/cloudquery/issues/20216)) ([561f330](https://github.com/cloudquery/cloudquery/commit/561f330a1e9e155c7c412dcaeac617b412cd2fe3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.4 ([#20218](https://github.com/cloudquery/cloudquery/issues/20218)) ([9276249](https://github.com/cloudquery/cloudquery/commit/9276249f38c54565f25ef02f476b4cf4dc047482))

## [4.4.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.5...plugins-destination-snowflake-v4.4.6) (2025-01-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.22 ([#20167](https://github.com/cloudquery/cloudquery/issues/20167)) ([81b5b21](https://github.com/cloudquery/cloudquery/commit/81b5b217d0faa1e8f56dd2e47e1fbb1613c72f73))

## [4.4.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.4...plugins-destination-snowflake-v4.4.5) (2025-01-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.6 ([#20047](https://github.com/cloudquery/cloudquery/issues/20047)) ([e0ca8e0](https://github.com/cloudquery/cloudquery/commit/e0ca8e042f7531d305eb925de22bb972a8b136a8))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.0 ([#20127](https://github.com/cloudquery/cloudquery/issues/20127)) ([6638205](https://github.com/cloudquery/cloudquery/commit/6638205f26d27c64ffb9bd686937d677688dc26a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.2 ([#20142](https://github.com/cloudquery/cloudquery/issues/20142)) ([75964e3](https://github.com/cloudquery/cloudquery/commit/75964e335f6d293bd60b7ebdf83474373069f2f4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.3 ([#20154](https://github.com/cloudquery/cloudquery/issues/20154)) ([847b6ce](https://github.com/cloudquery/cloudquery/commit/847b6ceefa2f60bad025c501823dbbd16330bfe7))
* **deps:** Update module github.com/goccy/go-json to v0.10.4 ([#20048](https://github.com/cloudquery/cloudquery/issues/20048)) ([4e8a580](https://github.com/cloudquery/cloudquery/commit/4e8a58028929d13bcdb4c52751101768859604ee))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.12.1 ([#20098](https://github.com/cloudquery/cloudquery/issues/20098)) ([8b7055e](https://github.com/cloudquery/cloudquery/commit/8b7055e9480165a6cd24e0978e571f0cbe726987))

## [4.4.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.3...plugins-destination-snowflake-v4.4.4) (2025-01-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.4 ([#20005](https://github.com/cloudquery/cloudquery/issues/20005)) ([ce42c41](https://github.com/cloudquery/cloudquery/commit/ce42c4137f9f028301f7880f0dac7e9eb0350c28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.5 ([#20018](https://github.com/cloudquery/cloudquery/issues/20018)) ([f019725](https://github.com/cloudquery/cloudquery/commit/f01972543e11b1176b80cc9ae224adb759b59462))
* **deps:** Update module golang.org/x/net to v0.33.0 [SECURITY] ([#19975](https://github.com/cloudquery/cloudquery/issues/19975)) ([cfe9e1b](https://github.com/cloudquery/cloudquery/commit/cfe9e1b5a15cd24ec24edc4e2daaf9a4ebd0faf9))

## [4.4.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.2...plugins-destination-snowflake-v4.4.3) (2024-12-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.1 ([#19934](https://github.com/cloudquery/cloudquery/issues/19934)) ([0143675](https://github.com/cloudquery/cloudquery/commit/0143675576ac0fe3307669af904a3dc5ad9b00dc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.0 ([#19963](https://github.com/cloudquery/cloudquery/issues/19963)) ([80b3c97](https://github.com/cloudquery/cloudquery/commit/80b3c9799c8d6521cd62bbdab26f5d7a7e432a02))
* **deps:** Update module golang.org/x/crypto to v0.31.0 [SECURITY] ([#19919](https://github.com/cloudquery/cloudquery/issues/19919)) ([d940f9d](https://github.com/cloudquery/cloudquery/commit/d940f9d57b97f0002dbdd5279f1b36bb057bf716))

## [4.4.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.1...plugins-destination-snowflake-v4.4.2) (2024-12-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.21 ([#19907](https://github.com/cloudquery/cloudquery/issues/19907)) ([3fa7b33](https://github.com/cloudquery/cloudquery/commit/3fa7b33d94d91b6f4c1267721c3bd6fc040795be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.2 ([#19873](https://github.com/cloudquery/cloudquery/issues/19873)) ([1c294aa](https://github.com/cloudquery/cloudquery/commit/1c294aa23b14da8cef9f78ee1a7365e50f304534))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.0 ([#19911](https://github.com/cloudquery/cloudquery/issues/19911)) ([2df1161](https://github.com/cloudquery/cloudquery/commit/2df11619759e8211780274ae870aadb1832411d3))

## [4.4.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.4.0...plugins-destination-snowflake-v4.4.1) (2024-12-02)


### Bug Fixes

* Correct major version in `go.mod` ([#19811](https://github.com/cloudquery/cloudquery/issues/19811)) ([56644dc](https://github.com/cloudquery/cloudquery/commit/56644dc87aace839b4a8cb7e00701022ddde528f))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.20 ([#19832](https://github.com/cloudquery/cloudquery/issues/19832)) ([47f140f](https://github.com/cloudquery/cloudquery/commit/47f140f5cc5331eedffe1aaea35e8feb9c6b1f6f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.1 ([#19834](https://github.com/cloudquery/cloudquery/issues/19834)) ([687cefd](https://github.com/cloudquery/cloudquery/commit/687cefd19d03767cd1d949d5a28db36e618699a8))

## [4.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.7...plugins-destination-snowflake-v4.4.0) (2024-11-28)


### Features

* Add license information ([#19642](https://github.com/cloudquery/cloudquery/issues/19642)) ([a81edd6](https://github.com/cloudquery/cloudquery/commit/a81edd6c5e7c2a25f3396ac80983d28c4af2f1c7))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.69.0 ([#19677](https://github.com/cloudquery/cloudquery/issues/19677)) ([84cd7bd](https://github.com/cloudquery/cloudquery/commit/84cd7bd0e40b310a4e1db19422c5f9c64ccd515a))

## [4.3.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.6...plugins-destination-snowflake-v4.3.7) (2024-11-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.3 ([#19604](https://github.com/cloudquery/cloudquery/issues/19604)) ([3d378ea](https://github.com/cloudquery/cloudquery/commit/3d378ea20dba9f2f66416545855b5bd15ee575cf))

## [4.3.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.5...plugins-destination-snowflake-v4.3.6) (2024-11-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.0 ([#19515](https://github.com/cloudquery/cloudquery/issues/19515)) ([97c6d41](https://github.com/cloudquery/cloudquery/commit/97c6d41cc6962534c4c4cb1d3368dc38e6074383))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.2 ([#19565](https://github.com/cloudquery/cloudquery/issues/19565)) ([7e5fe64](https://github.com/cloudquery/cloudquery/commit/7e5fe6464d39173709107f512bab4da54a687d28))

## [4.3.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.4...plugins-destination-snowflake-v4.3.5) (2024-10-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.1 ([#19467](https://github.com/cloudquery/cloudquery/issues/19467)) ([7c20418](https://github.com/cloudquery/cloudquery/commit/7c20418bd8fbb5b9a74726c90251fcde9a53b94a))

## [4.3.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.3...plugins-destination-snowflake-v4.3.4) (2024-10-22)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.0 ([#19423](https://github.com/cloudquery/cloudquery/issues/19423)) ([50ebeb7](https://github.com/cloudquery/cloudquery/commit/50ebeb7b78779281a1e22c79d676e3a14a8f668a))

## [4.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.2...plugins-destination-snowflake-v4.3.3) (2024-10-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.1 ([#19380](https://github.com/cloudquery/cloudquery/issues/19380)) ([0b37067](https://github.com/cloudquery/cloudquery/commit/0b3706722e10da4e5f065b86927c555df5fd350f))

## [4.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.1...plugins-destination-snowflake-v4.3.2) (2024-10-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.64.0 ([#19287](https://github.com/cloudquery/cloudquery/issues/19287)) ([49941ee](https://github.com/cloudquery/cloudquery/commit/49941ee0c985fe6cb88581818064c8152a388304))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.65.0 ([#19322](https://github.com/cloudquery/cloudquery/issues/19322)) ([87a68ea](https://github.com/cloudquery/cloudquery/commit/87a68ea489068a621948112137f987252b83273c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.0 ([#19332](https://github.com/cloudquery/cloudquery/issues/19332)) ([137a232](https://github.com/cloudquery/cloudquery/commit/137a2328637ef226e5dba446b92c2d670f798540))

## [4.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.3.0...plugins-destination-snowflake-v4.3.1) (2024-09-25)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.63.0 ([#19176](https://github.com/cloudquery/cloudquery/issues/19176)) ([00b2de0](https://github.com/cloudquery/cloudquery/commit/00b2de08ed424b7dbcc60a143a386c9c42133a70))

## [4.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.7...plugins-destination-snowflake-v4.3.0) (2024-09-18)


### Features

* Handle updates via `Merge` ([#19173](https://github.com/cloudquery/cloudquery/issues/19173)) ([4ba88b7](https://github.com/cloudquery/cloudquery/commit/4ba88b7eaf0efbdc3274b9fe6fe396cdb18ce794))

## [4.2.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.6...plugins-destination-snowflake-v4.2.7) (2024-09-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.62.0 ([#19137](https://github.com/cloudquery/cloudquery/issues/19137)) ([ed315d0](https://github.com/cloudquery/cloudquery/commit/ed315d011d6a205e1a8ba851570f8e9533698c52))

## [4.2.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.5...plugins-destination-snowflake-v4.2.6) (2024-09-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.61.0 ([#19069](https://github.com/cloudquery/cloudquery/issues/19069)) ([bf8ab33](https://github.com/cloudquery/cloudquery/commit/bf8ab3356a44e3fee8e03f68fbc3994471cdb6fa))

## [4.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.4...plugins-destination-snowflake-v4.2.5) (2024-08-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.59.0 ([#18881](https://github.com/cloudquery/cloudquery/issues/18881)) ([8f7667f](https://github.com/cloudquery/cloudquery/commit/8f7667f78c89514203806a458dafcbf3f389e45b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.60.0 ([#18922](https://github.com/cloudquery/cloudquery/issues/18922)) ([7626636](https://github.com/cloudquery/cloudquery/commit/7626636913f7a0b26fb4abd25202697ace7b7132))

## [4.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.3...plugins-destination-snowflake-v4.2.4) (2024-08-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.56.0 ([#18763](https://github.com/cloudquery/cloudquery/issues/18763)) ([45da614](https://github.com/cloudquery/cloudquery/commit/45da614ef7aaaf83e7820beec5ee33b00e9f5c0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.0 ([#18810](https://github.com/cloudquery/cloudquery/issues/18810)) ([42cc5de](https://github.com/cloudquery/cloudquery/commit/42cc5de457e5734c66d3c0f08ef61b35b2b60ca9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.1 ([#18830](https://github.com/cloudquery/cloudquery/issues/18830)) ([605c202](https://github.com/cloudquery/cloudquery/commit/605c2027954f06f8314bad4ebb4f8fb378e7ce93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.0 ([#18839](https://github.com/cloudquery/cloudquery/issues/18839)) ([6b57bca](https://github.com/cloudquery/cloudquery/commit/6b57bca07781db60497006b870d241609ebc8aab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.1 ([#18852](https://github.com/cloudquery/cloudquery/issues/18852)) ([4320340](https://github.com/cloudquery/cloudquery/commit/4320340ac9a0db098696f567956e8b0c721f714c))

## [4.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.2...plugins-destination-snowflake-v4.2.3) (2024-07-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.54.0 ([#18717](https://github.com/cloudquery/cloudquery/issues/18717)) ([c8ccd1f](https://github.com/cloudquery/cloudquery/commit/c8ccd1ff6c40ef7385a72669769531c72d9c7128))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.55.0 ([#18742](https://github.com/cloudquery/cloudquery/issues/18742)) ([4045944](https://github.com/cloudquery/cloudquery/commit/4045944b8e9f4414145e6484a62692852ba9b174))

## [4.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.1...plugins-destination-snowflake-v4.2.2) (2024-07-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.52.1 ([#18674](https://github.com/cloudquery/cloudquery/issues/18674)) ([01f8463](https://github.com/cloudquery/cloudquery/commit/01f84633e82f1921a2a5a805d1aa1d5a5a6abac6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.0 ([#18703](https://github.com/cloudquery/cloudquery/issues/18703)) ([2fbc27d](https://github.com/cloudquery/cloudquery/commit/2fbc27d8c1aa066d24611c74099c3e437b821617))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.1 ([#18705](https://github.com/cloudquery/cloudquery/issues/18705)) ([5432049](https://github.com/cloudquery/cloudquery/commit/5432049699370d058b7a28b9be546a4871537756))

## [4.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.2.0...plugins-destination-snowflake-v4.2.1) (2024-07-23)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow/go/v16 to v17 ([#18657](https://github.com/cloudquery/cloudquery/issues/18657)) ([3ae9b11](https://github.com/cloudquery/cloudquery/commit/3ae9b1148b93939e436a81f4bca2a446945886d6))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.18 ([#18658](https://github.com/cloudquery/cloudquery/issues/18658)) ([d1b8845](https://github.com/cloudquery/cloudquery/commit/d1b88459ef294590896e9337a16fa848460b8de6))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.19 ([#18666](https://github.com/cloudquery/cloudquery/issues/18666)) ([cf70b57](https://github.com/cloudquery/cloudquery/commit/cf70b57853af4dd4b69be202766d337c1cfe16d7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.4 ([#18616](https://github.com/cloudquery/cloudquery/issues/18616)) ([b818bfb](https://github.com/cloudquery/cloudquery/commit/b818bfbcc5c47839e4d00f28615ed7c7016a32df))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.50.0 ([#18642](https://github.com/cloudquery/cloudquery/issues/18642)) ([703b60c](https://github.com/cloudquery/cloudquery/commit/703b60c58851a6c57f23f1e41a188b83e7e384ae))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.51.0 ([#18664](https://github.com/cloudquery/cloudquery/issues/18664)) ([c98a04d](https://github.com/cloudquery/cloudquery/commit/c98a04d96e2b7a478da0c335143745d9387a8830))

## [4.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.1.4...plugins-destination-snowflake-v4.2.0) (2024-07-16)


### Features

* Add Snowflake connection test ([#18558](https://github.com/cloudquery/cloudquery/issues/18558)) ([f70834f](https://github.com/cloudquery/cloudquery/commit/f70834f4ef997a0b7ce52e6249dfae7b8c3ade6f))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.3 ([#18513](https://github.com/cloudquery/cloudquery/issues/18513)) ([d12da90](https://github.com/cloudquery/cloudquery/commit/d12da90f5ca67b8e590c433ad2762d48c499e6aa))

## [4.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.1.3...plugins-destination-snowflake-v4.1.4) (2024-07-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.0 ([#18448](https://github.com/cloudquery/cloudquery/issues/18448)) ([a5850e1](https://github.com/cloudquery/cloudquery/commit/a5850e1190e7d40437b3fbcea5c3b8f6b4b059ac))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.17 ([#18491](https://github.com/cloudquery/cloudquery/issues/18491)) ([b43fd16](https://github.com/cloudquery/cloudquery/commit/b43fd1602fa41e7df89b1007b119d5796867cc50))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.1 ([#18497](https://github.com/cloudquery/cloudquery/issues/18497)) ([3416eb7](https://github.com/cloudquery/cloudquery/commit/3416eb7d870fb8e9a0132bda3a571a235817a3f6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.2 ([#18504](https://github.com/cloudquery/cloudquery/issues/18504)) ([2d80936](https://github.com/cloudquery/cloudquery/commit/2d80936e5f952b29f1ddf6267c2331a504a38b2d))

## [4.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.1.2...plugins-destination-snowflake-v4.1.3) (2024-07-03)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.0 ([#18415](https://github.com/cloudquery/cloudquery/issues/18415)) ([3f4ef53](https://github.com/cloudquery/cloudquery/commit/3f4ef5366078eebd38ab7c1cc52afc0eaeee08f4))
* **deps:** Update module github.com/hashicorp/go-retryablehttp to v0.7.7 [SECURITY] ([#18369](https://github.com/cloudquery/cloudquery/issues/18369)) ([1e223bf](https://github.com/cloudquery/cloudquery/commit/1e223bf58529449ab7b30d1a0d046a40a0488cf1))

## [4.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.1.1...plugins-destination-snowflake-v4.1.2) (2024-06-25)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/plugin-sdk/v4` to v4.45.6 ([#18338](https://github.com/cloudquery/cloudquery/issues/18338)) ([d34a2c0](https://github.com/cloudquery/cloudquery/commit/d34a2c056095ff94483a54a9db5ae10d455669ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.4 ([#18299](https://github.com/cloudquery/cloudquery/issues/18299)) ([200480a](https://github.com/cloudquery/cloudquery/commit/200480a04ecaa8a826df2aa86429d1e1c9416f73))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.5 ([#18327](https://github.com/cloudquery/cloudquery/issues/18327)) ([42d5850](https://github.com/cloudquery/cloudquery/commit/42d5850e4d11e49d8567c2b182a3b26409cad150))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.0 ([#18341](https://github.com/cloudquery/cloudquery/issues/18341)) ([5db9574](https://github.com/cloudquery/cloudquery/commit/5db9574defbd47b798254dacb1f4e466ccfacf74))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.1 ([#18350](https://github.com/cloudquery/cloudquery/issues/18350)) ([8ff8909](https://github.com/cloudquery/cloudquery/commit/8ff89094c231abfbc1cec38f8901a546139f2d01))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.0 ([#18351](https://github.com/cloudquery/cloudquery/issues/18351)) ([9c5bbdc](https://github.com/cloudquery/cloudquery/commit/9c5bbdccebdc2c65df491f70f76483aa0bb1c533))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.1 ([#18352](https://github.com/cloudquery/cloudquery/issues/18352)) ([b31812a](https://github.com/cloudquery/cloudquery/commit/b31812a821233cffa2b9bbc6a7644797f380fa82))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.48.0 ([#18363](https://github.com/cloudquery/cloudquery/issues/18363)) ([61baf97](https://github.com/cloudquery/cloudquery/commit/61baf97d1704878dcb129be56bd6457109b1719a))

## [4.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.1.0...plugins-destination-snowflake-v4.1.1) (2024-06-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.0 ([#18246](https://github.com/cloudquery/cloudquery/issues/18246)) ([b462a91](https://github.com/cloudquery/cloudquery/commit/b462a91c6c260661171b5afc2a0e063202fcde1d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.1 ([#18273](https://github.com/cloudquery/cloudquery/issues/18273)) ([c54ebbf](https://github.com/cloudquery/cloudquery/commit/c54ebbfadcaac9f5f9085681dd5e4065b494dc74))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.2 ([#18289](https://github.com/cloudquery/cloudquery/issues/18289)) ([c5b1b3e](https://github.com/cloudquery/cloudquery/commit/c5b1b3ec80d7d3cf7d32514a72942d50b2fbf546))

## [4.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.0.2...plugins-destination-snowflake-v4.1.0) (2024-06-11)


### Features

* Remove logging of error events to Sentry in plugins ([#18165](https://github.com/cloudquery/cloudquery/issues/18165)) ([fc4ff27](https://github.com/cloudquery/cloudquery/commit/fc4ff27d37f9250b4cf912474073169406cb01fa))

## [4.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.0.1...plugins-destination-snowflake-v4.0.2) (2024-06-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.1 ([#18076](https://github.com/cloudquery/cloudquery/issues/18076)) ([7cd7012](https://github.com/cloudquery/cloudquery/commit/7cd70128389844d0221f7dce7102375f8931ef77))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.2 ([#18113](https://github.com/cloudquery/cloudquery/issues/18113)) ([508347b](https://github.com/cloudquery/cloudquery/commit/508347b8d2168564f69ccb33171f290267647c12))
* **deps:** Update module github.com/goccy/go-json to v0.10.3 ([#18084](https://github.com/cloudquery/cloudquery/issues/18084)) ([4b787ad](https://github.com/cloudquery/cloudquery/commit/4b787adec363edd2e958c4a9b31af2ae45c761f0))

## [4.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v4.0.0...plugins-destination-snowflake-v4.0.1) (2024-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.1 ([#17965](https://github.com/cloudquery/cloudquery/issues/17965)) ([d652b81](https://github.com/cloudquery/cloudquery/commit/d652b81e18a35d122280ee1e59c601d7b1a0e607))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.2 ([#18000](https://github.com/cloudquery/cloudquery/issues/18000)) ([5fc0f46](https://github.com/cloudquery/cloudquery/commit/5fc0f46ce912a6b5c1d232b405ca6f2a30584461))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.0 ([#18014](https://github.com/cloudquery/cloudquery/issues/18014)) ([20592c8](https://github.com/cloudquery/cloudquery/commit/20592c8ba2a2da05a6dac60701e821fc0623bf60))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.1 ([#18026](https://github.com/cloudquery/cloudquery/issues/18026)) ([364307c](https://github.com/cloudquery/cloudquery/commit/364307c5a7e954cc3521498678e3aa658eb4937a))

## [4.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.6.2...plugins-destination-snowflake-v4.0.0) (2024-05-13)


### ⚠ BREAKING CHANGES

* Store timestamps as `timestamp_tz` ([#17843](https://github.com/cloudquery/cloudquery/issues/17843))

### Features

* Store timestamps as `timestamp_tz` ([#17843](https://github.com/cloudquery/cloudquery/issues/17843)) ([6eb8711](https://github.com/cloudquery/cloudquery/commit/6eb8711240b29e05d15f729b80ac0dc651c9b661))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.0 ([#17917](https://github.com/cloudquery/cloudquery/issues/17917)) ([81f2506](https://github.com/cloudquery/cloudquery/commit/81f25061a461a025595aa0b4ed4bf992f53e67be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.1 ([#17941](https://github.com/cloudquery/cloudquery/issues/17941)) ([b112a67](https://github.com/cloudquery/cloudquery/commit/b112a6798245d12ef82da532504a500c610cac10))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.0 ([#17951](https://github.com/cloudquery/cloudquery/issues/17951)) ([f5befb1](https://github.com/cloudquery/cloudquery/commit/f5befb1fba1089d78c594c39064466795c53a86e))

## [3.6.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.6.1...plugins-destination-snowflake-v3.6.2) (2024-05-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.1 ([#17865](https://github.com/cloudquery/cloudquery/issues/17865)) ([a532364](https://github.com/cloudquery/cloudquery/commit/a532364842076cbfadbf146ab18634607a693ddf))
* **deps:** Upgrade `github.com/apache/arrow/go` to `v16` ([#17889](https://github.com/cloudquery/cloudquery/issues/17889)) ([98b2634](https://github.com/cloudquery/cloudquery/commit/98b2634b1295f0a071acc5146e7672b7d22e316b))
* Explicitly abort on errors ([#17847](https://github.com/cloudquery/cloudquery/issues/17847)) ([dcc0b6b](https://github.com/cloudquery/cloudquery/commit/dcc0b6b3050481d36c1489fcf66c7e3eb4c90e8c))

## [3.6.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.6.0...plugins-destination-snowflake-v3.6.1) (2024-04-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.0 ([#17796](https://github.com/cloudquery/cloudquery/issues/17796)) ([1622575](https://github.com/cloudquery/cloudquery/commit/1622575f1eb776cafc637573010fd66f85877079))

## [3.6.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.5.3...plugins-destination-snowflake-v3.6.0) (2024-04-23)


### Features

* Add `linux/arm64` target for Snowflake destination ([#17706](https://github.com/cloudquery/cloudquery/issues/17706)) ([053d995](https://github.com/cloudquery/cloudquery/commit/053d9950209ddea8266a0c51fbeecc2ca27e19e0))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.39.1 ([#17760](https://github.com/cloudquery/cloudquery/issues/17760)) ([7f6faad](https://github.com/cloudquery/cloudquery/commit/7f6faad99e6678d17d449d0da18e0340a2537848))

## [3.5.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.5.2...plugins-destination-snowflake-v3.5.3) (2024-04-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.14 ([#17658](https://github.com/cloudquery/cloudquery/issues/17658)) ([478eb9c](https://github.com/cloudquery/cloudquery/commit/478eb9c03f764322402703b3975b71b7086a5dea))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.15 ([#17659](https://github.com/cloudquery/cloudquery/issues/17659)) ([58586d0](https://github.com/cloudquery/cloudquery/commit/58586d012a8f4f38b0a693dcbd46d2340bb72a61))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.1 ([#17610](https://github.com/cloudquery/cloudquery/issues/17610)) ([a12d17b](https://github.com/cloudquery/cloudquery/commit/a12d17b6f93ef5379b0c11d1338f02dad28f1914))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.2 ([#17656](https://github.com/cloudquery/cloudquery/issues/17656)) ([058910b](https://github.com/cloudquery/cloudquery/commit/058910bcb37a6130deb55720a4a1afaec123a319))

## [3.5.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.5.1...plugins-destination-snowflake-v3.5.2) (2024-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.4 ([#17485](https://github.com/cloudquery/cloudquery/issues/17485)) ([f370de4](https://github.com/cloudquery/cloudquery/commit/f370de449e61244398e6f413b973cbfa15c019a6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.5 ([#17526](https://github.com/cloudquery/cloudquery/issues/17526)) ([554c499](https://github.com/cloudquery/cloudquery/commit/554c499eb9bc9f98f6f3dc4be23fd02049f48dcd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.37.0 ([#17532](https://github.com/cloudquery/cloudquery/issues/17532)) ([8080970](https://github.com/cloudquery/cloudquery/commit/8080970f40d22b6bc9db4c359780c744b476bb02))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.0 ([#17554](https://github.com/cloudquery/cloudquery/issues/17554)) ([edb6f06](https://github.com/cloudquery/cloudquery/commit/edb6f066c3a3675f5bfca3e492eba3aeb31e770b))

## [3.5.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.5.0...plugins-destination-snowflake-v3.5.1) (2024-04-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.13 ([#17444](https://github.com/cloudquery/cloudquery/issues/17444)) ([da276fe](https://github.com/cloudquery/cloudquery/commit/da276fe64c46ec0a5f182c83ebc32a90d55f5d50))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.1 ([#17372](https://github.com/cloudquery/cloudquery/issues/17372)) ([aaf6187](https://github.com/cloudquery/cloudquery/commit/aaf61873ae5d2e01ea5f3b8b319e4f79afb7b29c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.2 ([#17450](https://github.com/cloudquery/cloudquery/issues/17450)) ([2947506](https://github.com/cloudquery/cloudquery/commit/294750650269f8191c6dfff060c4d3a546405763))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.3 ([#17456](https://github.com/cloudquery/cloudquery/issues/17456)) ([020865a](https://github.com/cloudquery/cloudquery/commit/020865a6fde8c896947a844021f0cd7daeb01b06))

## [3.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.6...plugins-destination-snowflake-v3.5.0) (2024-03-26)


### Features

* Fail on Init with incorrect credentials ([#17341](https://github.com/cloudquery/cloudquery/issues/17341)) ([f316fcf](https://github.com/cloudquery/cloudquery/commit/f316fcf56fd25969c7423c4a15f30fbe23ea94d3))


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 92878fa ([#16718](https://github.com/cloudquery/cloudquery/issues/16718)) ([7fe8588](https://github.com/cloudquery/cloudquery/commit/7fe858818fe1f88fcca6304c873a4614767a57b9))
* **deps:** Update module github.com/apache/arrow/go/v15 to v15.0.2 ([#17318](https://github.com/cloudquery/cloudquery/issues/17318)) ([09dc27b](https://github.com/cloudquery/cloudquery/commit/09dc27bfedb3ca3b6c32579cdebbe3a6a8962a93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.35.0 ([#17299](https://github.com/cloudquery/cloudquery/issues/17299)) ([524ba20](https://github.com/cloudquery/cloudquery/commit/524ba202801c2ae1eb59a5b462a5efc62d1b4000))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.0 ([#17325](https://github.com/cloudquery/cloudquery/issues/17325)) ([eb1b4b8](https://github.com/cloudquery/cloudquery/commit/eb1b4b8b963917b87ff644318cfec9745471d50a))

## [3.4.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.5...plugins-destination-snowflake-v3.4.6) (2024-03-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.0 ([#17203](https://github.com/cloudquery/cloudquery/issues/17203)) ([4b128b6](https://github.com/cloudquery/cloudquery/commit/4b128b6722dea883d66458f2f3c831184926353d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.1 ([#17220](https://github.com/cloudquery/cloudquery/issues/17220)) ([08d4950](https://github.com/cloudquery/cloudquery/commit/08d49504aee10f6883e1bd4f7e1102a274c8ee81))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.2 ([#17229](https://github.com/cloudquery/cloudquery/issues/17229)) ([41ed721](https://github.com/cloudquery/cloudquery/commit/41ed721cfa435a4937f3022501dd4d45a3a880b0))
* **deps:** Update module google.golang.org/protobuf to v1.33.0 [SECURITY] ([#17149](https://github.com/cloudquery/cloudquery/issues/17149)) ([b12867d](https://github.com/cloudquery/cloudquery/commit/b12867d4c7567ba39e48667b2f0ea37781b17ec5))

## [3.4.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.4...plugins-destination-snowflake-v3.4.5) (2024-03-12)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow/go/v15 to v15.0.1 ([#17101](https://github.com/cloudquery/cloudquery/issues/17101)) ([1a462f6](https://github.com/cloudquery/cloudquery/commit/1a462f6729beac8b40ef98220486fe2f79332ccb))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.1 ([#17044](https://github.com/cloudquery/cloudquery/issues/17044)) ([d3592e7](https://github.com/cloudquery/cloudquery/commit/d3592e7f3ae600655778eb508aeccfa4e5b74e8c))

## [3.4.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.3...plugins-destination-snowflake-v3.4.4) (2024-03-05)


### Bug Fixes

* **deps:** Update Azure modules ([#17000](https://github.com/cloudquery/cloudquery/issues/17000)) ([d07f8fa](https://github.com/cloudquery/cloudquery/commit/d07f8fada4969b228bc09284626c2e96b27ff908))
* **deps:** Update golang.org/x/exp digest to 814bf88 ([#16977](https://github.com/cloudquery/cloudquery/issues/16977)) ([d4d0e81](https://github.com/cloudquery/cloudquery/commit/d4d0e8138ec10e2c27eb0bf83e88905e838570d0))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to df926f6 ([#16980](https://github.com/cloudquery/cloudquery/issues/16980)) ([4684a2b](https://github.com/cloudquery/cloudquery/commit/4684a2b84b9c0f3c9dfd214b2cda517a46e8a0fb))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to df926f6 ([#16981](https://github.com/cloudquery/cloudquery/issues/16981)) ([4d6cef9](https://github.com/cloudquery/cloudquery/commit/4d6cef9134401b9a6fcd60e70683f1992e526c4d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.31.0 ([#16899](https://github.com/cloudquery/cloudquery/issues/16899)) ([2fac27a](https://github.com/cloudquery/cloudquery/commit/2fac27a2e3e789f6152b643c0af1c97ee95c4745))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.0 ([#16957](https://github.com/cloudquery/cloudquery/issues/16957)) ([8ffe2fe](https://github.com/cloudquery/cloudquery/commit/8ffe2fe13a11144cc4f463b01ede1d59c49fcc96))

## [3.4.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.2...plugins-destination-snowflake-v3.4.3) (2024-02-27)


### Bug Fixes

* **deps:** Update aws-sdk-go-v2 monorepo ([#16856](https://github.com/cloudquery/cloudquery/issues/16856)) ([b1dc86d](https://github.com/cloudquery/cloudquery/commit/b1dc86d0d82050b4193b323b4b3214aa8d19266f))
* **deps:** Update module github.com/aws/smithy-go to v1.20.1 ([#16859](https://github.com/cloudquery/cloudquery/issues/16859)) ([34e6f24](https://github.com/cloudquery/cloudquery/commit/34e6f2464b26d7c9e8079365fecb8e47cd38535c))
* Use Logger for Client rather than the one that is passed in ([#16788](https://github.com/cloudquery/cloudquery/issues/16788)) ([72c19b5](https://github.com/cloudquery/cloudquery/commit/72c19b51840f1ea47067042593e1f651f1801ca4))

## [3.4.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.1...plugins-destination-snowflake-v3.4.2) (2024-02-20)


### Bug Fixes

* **deps:** Update aws-sdk-go-v2 monorepo ([#16677](https://github.com/cloudquery/cloudquery/issues/16677)) ([d3e9d4a](https://github.com/cloudquery/cloudquery/commit/d3e9d4a2ce472c5bda19ce9dd27f9fb08447ba69))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.30.0 ([#16669](https://github.com/cloudquery/cloudquery/issues/16669)) ([44b9729](https://github.com/cloudquery/cloudquery/commit/44b9729fa5d7590f65b9073ce4a1fc18a529117e))

## [3.4.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.4.0...plugins-destination-snowflake-v3.4.1) (2024-02-13)


### Bug Fixes

* **deps:** Update Azure modules ([#16564](https://github.com/cloudquery/cloudquery/issues/16564)) ([d75ce48](https://github.com/cloudquery/cloudquery/commit/d75ce4891d9790d9fe3e76bba586f7160532ed92))
* **deps:** Update github.com/cloudquery/jsonschema digest to d771afd ([#16483](https://github.com/cloudquery/cloudquery/issues/16483)) ([dcaa994](https://github.com/cloudquery/cloudquery/commit/dcaa9949df43919c0745e05308ce97bf409c4d77))

## [3.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.12...plugins-destination-snowflake-v3.4.0) (2024-02-01)


### Features

* Add JSON schema to snowflake destination plugin ([#16398](https://github.com/cloudquery/cloudquery/issues/16398)) ([8f1f253](https://github.com/cloudquery/cloudquery/commit/8f1f2535e607051518a620d2ef58c7b7b2913879))


### Bug Fixes

* **deps:** Update google.golang.org/genproto/googleapis/api digest to 1f4bbc5 ([#16421](https://github.com/cloudquery/cloudquery/issues/16421)) ([9489931](https://github.com/cloudquery/cloudquery/commit/9489931c1b64bf1f7d5da51997944ee54370215b))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to 1f4bbc5 ([#16422](https://github.com/cloudquery/cloudquery/issues/16422)) ([74e98fc](https://github.com/cloudquery/cloudquery/commit/74e98fcbde6c6e11baf98284aef0341c597d4817))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.28.0 ([#16362](https://github.com/cloudquery/cloudquery/issues/16362)) ([9166b6b](https://github.com/cloudquery/cloudquery/commit/9166b6b603d0d56a30c2e5072c4f2da5c0c837b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.0 ([#16395](https://github.com/cloudquery/cloudquery/issues/16395)) ([fb1102e](https://github.com/cloudquery/cloudquery/commit/fb1102eac8af4b3722b82b882187fdf322546513))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.1 ([#16430](https://github.com/cloudquery/cloudquery/issues/16430)) ([738e89f](https://github.com/cloudquery/cloudquery/commit/738e89f2c969a8a3f1698a8686aeaddb358e7a23))

## [3.3.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.11...plugins-destination-snowflake-v3.3.12) (2024-01-29)


### Bug Fixes

* Don't use `CGO` unless specifically selected to ([#16329](https://github.com/cloudquery/cloudquery/issues/16329)) ([597267a](https://github.com/cloudquery/cloudquery/commit/597267a221f57c7d381ece16faff59949fc0e717))

## [3.3.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.10...plugins-destination-snowflake-v3.3.11) (2024-01-25)


### Bug Fixes

* **deps:** Update Go to `1.21.6` ([#16312](https://github.com/cloudquery/cloudquery/issues/16312)) ([39750e9](https://github.com/cloudquery/cloudquery/commit/39750e9c8c9e70f94ecf521150104bf26d4e9483))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.0 ([#16237](https://github.com/cloudquery/cloudquery/issues/16237)) ([3fcdab0](https://github.com/cloudquery/cloudquery/commit/3fcdab08816ad9de7bb4eecab59c7be1bda3d00c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.1 ([#16296](https://github.com/cloudquery/cloudquery/issues/16296)) ([ab4a0da](https://github.com/cloudquery/cloudquery/commit/ab4a0dace0a870755fd22d92c6e9c999351f594e))

## [3.3.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.9...plugins-destination-snowflake-v3.3.10) (2024-01-23)


### Bug Fixes

* **deps:** Update aws-sdk-go-v2 monorepo ([#16211](https://github.com/cloudquery/cloudquery/issues/16211)) ([1a12eb5](https://github.com/cloudquery/cloudquery/commit/1a12eb53e4cd8feb61a9559fa57806fdda15ce7b))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.7.2 ([#16222](https://github.com/cloudquery/cloudquery/issues/16222)) ([333e565](https://github.com/cloudquery/cloudquery/commit/333e565dfff53cc2729b09636879e7d29973ff43))

## [3.3.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.8...plugins-destination-snowflake-v3.3.9) (2024-01-16)


### Bug Fixes

* **deps:** Update aws-sdk-go-v2 monorepo ([#16110](https://github.com/cloudquery/cloudquery/issues/16110)) ([a5c6019](https://github.com/cloudquery/cloudquery/commit/a5c60193fe9026e38e19fd5ccef4a8203c8c3893))
* **deps:** Update github.com/apache/arrow/go/v15 digest to 6d44906 ([#16115](https://github.com/cloudquery/cloudquery/issues/16115)) ([8b0ae62](https://github.com/cloudquery/cloudquery/commit/8b0ae6266d19a10fe84102837802358f0b9bb1bc))
* **deps:** Update github.com/apache/arrow/go/v15 digest to 7e703aa ([#16134](https://github.com/cloudquery/cloudquery/issues/16134)) ([72d5eb3](https://github.com/cloudquery/cloudquery/commit/72d5eb35644ce78d775790b0298a0c7690788d28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.1 ([#16069](https://github.com/cloudquery/cloudquery/issues/16069)) ([edda65c](https://github.com/cloudquery/cloudquery/commit/edda65c238b2cb78a7a2078b62557a7d8d822e49))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.2 ([#16130](https://github.com/cloudquery/cloudquery/issues/16130)) ([7ae6f41](https://github.com/cloudquery/cloudquery/commit/7ae6f41957edb3446ff3175857aaf3dcea2cf5bc))

## [3.3.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.7...plugins-destination-snowflake-v3.3.8) (2024-01-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.0 ([#15932](https://github.com/cloudquery/cloudquery/issues/15932)) ([2292b5a](https://github.com/cloudquery/cloudquery/commit/2292b5a2aa5936f2529238a05708de0b3bde9a35))

## [3.3.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.6...plugins-destination-snowflake-v3.3.7) (2024-01-02)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to 7c3480e ([#15904](https://github.com/cloudquery/cloudquery/issues/15904)) ([a3ec012](https://github.com/cloudquery/cloudquery/commit/a3ec01203183e5c94630beae86434519e87e225d))
* **deps:** Update github.com/gomarkdown/markdown digest to 1d6d208 ([#15907](https://github.com/cloudquery/cloudquery/issues/15907)) ([86d29a9](https://github.com/cloudquery/cloudquery/commit/86d29a900e6c9dbcad09f5b0c4b0615aee59a2ae))
* **deps:** Update golang.org/x/exp digest to 02704c9 ([#15909](https://github.com/cloudquery/cloudquery/issues/15909)) ([dfe32d2](https://github.com/cloudquery/cloudquery/commit/dfe32d2557dcac0fb6dc741c9df4edccdcb07076))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to 995d672 ([#15911](https://github.com/cloudquery/cloudquery/issues/15911)) ([18ac2b8](https://github.com/cloudquery/cloudquery/commit/18ac2b806d798e0a9052cc10e8442557ab1c4253))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.24.0 ([#15863](https://github.com/cloudquery/cloudquery/issues/15863)) ([47d7899](https://github.com/cloudquery/cloudquery/commit/47d78994370f083912b6d4329f12d5cef9c255d5))

## [3.3.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.5...plugins-destination-snowflake-v3.3.6) (2023-12-28)


### Bug Fixes

* **deps:** Update aws-sdk-go-v2 monorepo ([#15787](https://github.com/cloudquery/cloudquery/issues/15787)) ([5b7fc99](https://github.com/cloudquery/cloudquery/commit/5b7fc9925a41b2e08eef18ba29035e95c2356e4e))
* **deps:** Update github.com/apache/arrow/go/v15 digest to bcaeaa8 ([#15791](https://github.com/cloudquery/cloudquery/issues/15791)) ([89dc812](https://github.com/cloudquery/cloudquery/commit/89dc81201529de2a1fc1ecce5efa74d6f363e57b))
* **deps:** Update module github.com/apache/arrow/go/v12 to v14 ([#15793](https://github.com/cloudquery/cloudquery/issues/15793)) ([30ce176](https://github.com/cloudquery/cloudquery/commit/30ce17692bd3f1c1c5e5ecc549ffce1881d909a3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.23.0 ([#15803](https://github.com/cloudquery/cloudquery/issues/15803)) ([b6f9373](https://github.com/cloudquery/cloudquery/commit/b6f937385020c63ce59b2bc60402752b6c239c6c))

## [3.3.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.4...plugins-destination-snowflake-v3.3.5) (2023-12-21)


### Bug Fixes

* **deps:** Update `github.com/apache/arrow/go` to `v15` ([#15754](https://github.com/cloudquery/cloudquery/issues/15754)) ([bd962eb](https://github.com/cloudquery/cloudquery/commit/bd962eb1093cf09e928e2a0e7782288ec4020ec4))
* **deps:** Update Azure modules ([#15713](https://github.com/cloudquery/cloudquery/issues/15713)) ([a9b8b25](https://github.com/cloudquery/cloudquery/commit/a9b8b25b501d9025ff5c57a82fcc38c8dfc8616e))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.0 ([#15651](https://github.com/cloudquery/cloudquery/issues/15651)) ([6e96125](https://github.com/cloudquery/cloudquery/commit/6e96125a9d9c75616483952edb7a9e402818b264))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.1 ([#15699](https://github.com/cloudquery/cloudquery/issues/15699)) ([67c10c3](https://github.com/cloudquery/cloudquery/commit/67c10c38a04dcdd1512bf6dc739f89bc11baa888))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.2 ([#15724](https://github.com/cloudquery/cloudquery/issues/15724)) ([ad750b1](https://github.com/cloudquery/cloudquery/commit/ad750b1530af06353f2225c7d3397af580093687))
* **deps:** Update module golang.org/x/crypto to v0.17.0 [SECURITY] ([#15730](https://github.com/cloudquery/cloudquery/issues/15730)) ([718be50](https://github.com/cloudquery/cloudquery/commit/718be502014ff36aa50cde3a83453b3d6ce15a83))
* Use column name from database schema when migrating ([#15773](https://github.com/cloudquery/cloudquery/issues/15773)) ([cd91882](https://github.com/cloudquery/cloudquery/commit/cd918827dc0545693b46b5da365b5cbd3a09d9fd))

## [3.3.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.3...plugins-destination-snowflake-v3.3.4) (2023-12-12)


### Bug Fixes

* **deps:** Update AWS modules ([#15148](https://github.com/cloudquery/cloudquery/issues/15148)) ([8af7b00](https://github.com/cloudquery/cloudquery/commit/8af7b007f397842571bbaa1e07733b503ff99610))
* **deps:** Update AWS modules ([#15366](https://github.com/cloudquery/cloudquery/issues/15366)) ([4e2ffc1](https://github.com/cloudquery/cloudquery/commit/4e2ffc1a11af9505049429d332657938e097e991))
* **deps:** Update AWS modules ([#15584](https://github.com/cloudquery/cloudquery/issues/15584)) ([303b335](https://github.com/cloudquery/cloudquery/commit/303b335af541eef48fb165abd1b594e812a5c18e))
* **deps:** Update Azure modules ([#15567](https://github.com/cloudquery/cloudquery/issues/15567)) ([5f5e134](https://github.com/cloudquery/cloudquery/commit/5f5e134a62159be16097d9a5f845c1348af08a05))
* **deps:** Update github.com/gomarkdown/markdown digest to a660076 ([#15517](https://github.com/cloudquery/cloudquery/issues/15517)) ([fa1334c](https://github.com/cloudquery/cloudquery/commit/fa1334c5ce0e157834b0cd676b38af26510fbe43))
* **deps:** Update golang.org/x/exp digest to 6522937 ([#15518](https://github.com/cloudquery/cloudquery/issues/15518)) ([69f9a06](https://github.com/cloudquery/cloudquery/commit/69f9a06754b2feb7c73bd5a80d42fd191c7fdb17))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to 3a041ad ([#15520](https://github.com/cloudquery/cloudquery/issues/15520)) ([b2a322a](https://github.com/cloudquery/cloudquery/commit/b2a322a5ec5c1945af5a655c759493a879a9be09))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.0 ([#15132](https://github.com/cloudquery/cloudquery/issues/15132)) ([81ee138](https://github.com/cloudquery/cloudquery/commit/81ee138ff86c4b92c3ec93208e0a7e05af2b0036))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.1 ([#15263](https://github.com/cloudquery/cloudquery/issues/15263)) ([a9a39ef](https://github.com/cloudquery/cloudquery/commit/a9a39efe8112a564f21c06ba7627fe6c7ced4cdf))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.2 ([#15325](https://github.com/cloudquery/cloudquery/issues/15325)) ([77f2db5](https://github.com/cloudquery/cloudquery/commit/77f2db52634bad6e56d970d55172b08d823b97c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.3 ([#15355](https://github.com/cloudquery/cloudquery/issues/15355)) ([d8455e5](https://github.com/cloudquery/cloudquery/commit/d8455e5ca1059746c7aced395e9bc150ea495591))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.0 ([#15509](https://github.com/cloudquery/cloudquery/issues/15509)) ([41c689d](https://github.com/cloudquery/cloudquery/commit/41c689d0835487a8d924bb11c989c231f5e3df7c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.1 ([#15539](https://github.com/cloudquery/cloudquery/issues/15539)) ([a298555](https://github.com/cloudquery/cloudquery/commit/a298555343fc7ad483361c2f19c3d39693dab882))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.20.0 ([#15574](https://github.com/cloudquery/cloudquery/issues/15574)) ([317dca4](https://github.com/cloudquery/cloudquery/commit/317dca4182478d6f3789082ae563d9e8bd417d20))
* **deps:** Update module github.com/docker/docker to v24 [SECURITY] ([#15060](https://github.com/cloudquery/cloudquery/issues/15060)) ([41acd0e](https://github.com/cloudquery/cloudquery/commit/41acd0e4ac63221e90cca89a7137a8685692267d))

## [3.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.2...plugins-destination-snowflake-v3.3.3) (2023-11-01)


### Bug Fixes

* Separate Windows & other OS file path code ([#15096](https://github.com/cloudquery/cloudquery/issues/15096)) ([08eea2b](https://github.com/cloudquery/cloudquery/commit/08eea2b0fb17e54d92b522593c3d07cfc76c0401))

## [3.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.1...plugins-destination-snowflake-v3.3.2) (2023-11-01)


### Bug Fixes

* Trigger release ([#15093](https://github.com/cloudquery/cloudquery/issues/15093)) ([132cb72](https://github.com/cloudquery/cloudquery/commit/132cb7243b58f4e5cc3ebe33b1527a2783490c34))

## [3.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.3.0...plugins-destination-snowflake-v3.3.1) (2023-11-01)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.1 ([#15075](https://github.com/cloudquery/cloudquery/issues/15075)) ([151769e](https://github.com/cloudquery/cloudquery/commit/151769e7c02028a04ef0ed280951c000ebb1f9c2))

## [3.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.11...plugins-destination-snowflake-v3.3.0) (2023-10-31)


### Features

* Add option to leave files `leave_stage_files` after PUT ([#15062](https://github.com/cloudquery/cloudquery/issues/15062)) ([5a0dcc0](https://github.com/cloudquery/cloudquery/commit/5a0dcc0b141e90035f897b51fe3f9830363b3d35))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.4.2 ([#15034](https://github.com/cloudquery/cloudquery/issues/15034)) ([45c2caa](https://github.com/cloudquery/cloudquery/commit/45c2caa345aa33199ad1592bf378a5a839612c6f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.0 ([#15064](https://github.com/cloudquery/cloudquery/issues/15064)) ([9c2db8c](https://github.com/cloudquery/cloudquery/commit/9c2db8cedaec682a89b444db29e8c0fb45989408))
* **deps:** Update module google.golang.org/grpc to v1.58.3 [SECURITY] ([#14940](https://github.com/cloudquery/cloudquery/issues/14940)) ([e1addea](https://github.com/cloudquery/cloudquery/commit/e1addeaf58ad965e545a3e068860609dadcffa10))

## [3.2.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.10...plugins-destination-snowflake-v3.2.11) (2023-10-23)


### Bug Fixes

* Column Type Change and Case change ([#14795](https://github.com/cloudquery/cloudquery/issues/14795)) ([24609ae](https://github.com/cloudquery/cloudquery/commit/24609aebaf1e85e1305a0d2d3427121c44363b6b))
* **deps:** Update AWS modules ([#14801](https://github.com/cloudquery/cloudquery/issues/14801)) ([6377c70](https://github.com/cloudquery/cloudquery/commit/6377c7087766a5e2b4cbfc353c6d3980f4edc5b5))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to f46436f ([#14803](https://github.com/cloudquery/cloudquery/issues/14803)) ([f5248d7](https://github.com/cloudquery/cloudquery/commit/f5248d749398ded6a50903e09ecabbb996e94a34))

## [3.2.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.9...plugins-destination-snowflake-v3.2.10) (2023-10-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.16.1 ([#14721](https://github.com/cloudquery/cloudquery/issues/14721)) ([1c7ee1d](https://github.com/cloudquery/cloudquery/commit/1c7ee1dc99d7a9cb3358a83e8d827d59be78cefa))
* Set plugin metadata ([#14715](https://github.com/cloudquery/cloudquery/issues/14715)) ([39935e2](https://github.com/cloudquery/cloudquery/commit/39935e2531c4edbd960d5db91e1027b13d7c0a4f))
* Update plugin-SDK to v4.16.0 ([#14702](https://github.com/cloudquery/cloudquery/issues/14702)) ([0dcb545](https://github.com/cloudquery/cloudquery/commit/0dcb5455a71eaa7d28193b1b2fbcdd184dfad2ab))

## [3.2.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.8...plugins-destination-snowflake-v3.2.9) (2023-10-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.2 ([#14662](https://github.com/cloudquery/cloudquery/issues/14662)) ([e274fe4](https://github.com/cloudquery/cloudquery/commit/e274fe419f6cacdf62547cd7134f40916e5ddd96))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.3 ([#14679](https://github.com/cloudquery/cloudquery/issues/14679)) ([0513c19](https://github.com/cloudquery/cloudquery/commit/0513c193919f4555d41f22ba2ff66efaaf5fca67))

## [3.2.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.7...plugins-destination-snowflake-v3.2.8) (2023-10-18)


### Bug Fixes

* Compile DuckDB, SQLite and Snowflake plugins for running under Alpine Linux  ([#14612](https://github.com/cloudquery/cloudquery/issues/14612)) ([c47cd1c](https://github.com/cloudquery/cloudquery/commit/c47cd1cc8bb014d654097087e81a9d658ea8f1dc))
* Conditional static linking for linux/amd64 for DuckDB, SQLite and Snowflake ([#14626](https://github.com/cloudquery/cloudquery/issues/14626)) ([0ba7e3f](https://github.com/cloudquery/cloudquery/commit/0ba7e3f938c11fbc0c9c3f9dc05fce677d311f47))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.9 ([#14627](https://github.com/cloudquery/cloudquery/issues/14627)) ([c1d244c](https://github.com/cloudquery/cloudquery/commit/c1d244c95199141ac39a713a3f0577b2fb3bf736))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.3.0 ([#14635](https://github.com/cloudquery/cloudquery/issues/14635)) ([00b380c](https://github.com/cloudquery/cloudquery/commit/00b380c10be1642f737f871ba5588888ed5dd180))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.4.0 ([#14639](https://github.com/cloudquery/cloudquery/issues/14639)) ([f139c0e](https://github.com/cloudquery/cloudquery/commit/f139c0e9369ef92a3cd874003db40b48e229ab58))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.14.0 ([#14577](https://github.com/cloudquery/cloudquery/issues/14577)) ([223c4c1](https://github.com/cloudquery/cloudquery/commit/223c4c1df6c432d7f1bf67a48114e417282bcd0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.0 ([#14622](https://github.com/cloudquery/cloudquery/issues/14622)) ([b497a6b](https://github.com/cloudquery/cloudquery/commit/b497a6bc5645854bd25d4083fd91ec549a7f274f))

## [3.2.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.6...plugins-destination-snowflake-v3.2.7) (2023-10-16)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to d401686 ([#14459](https://github.com/cloudquery/cloudquery/issues/14459)) ([7ce40f8](https://github.com/cloudquery/cloudquery/commit/7ce40f8dcb1e408c385e877e56b5bb78906b10d2))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to dbcb149 ([#14537](https://github.com/cloudquery/cloudquery/issues/14537)) ([68686f4](https://github.com/cloudquery/cloudquery/commit/68686f4e7636db02bddd961e3d75b60d5218ca85))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.6 ([#14475](https://github.com/cloudquery/cloudquery/issues/14475)) ([83fe7ca](https://github.com/cloudquery/cloudquery/commit/83fe7ca2f5fa83bd3219ddde8fe44fcf1d447480))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.8 ([#14503](https://github.com/cloudquery/cloudquery/issues/14503)) ([4056593](https://github.com/cloudquery/cloudquery/commit/40565937cfc12b33048980b55e91a9a60a62bd47))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.2 ([#14378](https://github.com/cloudquery/cloudquery/issues/14378)) ([a2e0c46](https://github.com/cloudquery/cloudquery/commit/a2e0c4615af4aa205fa082d3f196ea2dc5ce2445))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.3 ([#14436](https://github.com/cloudquery/cloudquery/issues/14436)) ([d529e2d](https://github.com/cloudquery/cloudquery/commit/d529e2d22da93a234492c4165e7eed1257c5767f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.4 ([#14489](https://github.com/cloudquery/cloudquery/issues/14489)) ([9bb45dc](https://github.com/cloudquery/cloudquery/commit/9bb45dc2dacc2c7a6fbd47538b954f731741809b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.5 ([#14516](https://github.com/cloudquery/cloudquery/issues/14516)) ([2d905bf](https://github.com/cloudquery/cloudquery/commit/2d905bf9ea81556282c8ca27dcc6334606a2e83b))
* **deps:** Update module golang.org/x/net to v0.17.0 [SECURITY] ([#14500](https://github.com/cloudquery/cloudquery/issues/14500)) ([9e603d5](https://github.com/cloudquery/cloudquery/commit/9e603d50d28033ed5bf451e569abc7c25014dbfb))
* Late setup for format and stage ([#14528](https://github.com/cloudquery/cloudquery/issues/14528)) ([dcf1a36](https://github.com/cloudquery/cloudquery/commit/dcf1a36aa08f65dc41f448ee201af0cc59131484))
* Setup write before WriteMessage processing ([#14530](https://github.com/cloudquery/cloudquery/issues/14530)) ([07357bb](https://github.com/cloudquery/cloudquery/commit/07357bb7bdf79dd40e6ed1adda7526b26a550b66))

## [3.2.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.5...plugins-destination-snowflake-v3.2.6) (2023-10-04)


### Bug Fixes

* **deps:** Update AWS modules ([#14197](https://github.com/cloudquery/cloudquery/issues/14197)) ([7fb94ca](https://github.com/cloudquery/cloudquery/commit/7fb94ca1bb7b283628736e46fd71138dee9bc1fb))
* **deps:** Update github.com/apache/arrow/go/v14 digest to 00efb06 ([#14202](https://github.com/cloudquery/cloudquery/issues/14202)) ([fc8cc62](https://github.com/cloudquery/cloudquery/commit/fc8cc62ed70db157612e88678c123ba6a34b3b3c))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 7ded38b ([#14246](https://github.com/cloudquery/cloudquery/issues/14246)) ([005891e](https://github.com/cloudquery/cloudquery/commit/005891e1892b41235ddb3b102f4bb6dafd48949a))

## [3.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.4...plugins-destination-snowflake-v3.2.5) (2023-09-28)


### Bug Fixes

* Properly handle file paths for Windows ([#14107](https://github.com/cloudquery/cloudquery/issues/14107)) ([57ff5dc](https://github.com/cloudquery/cloudquery/commit/57ff5dc5fc27a1a074d93f7e35d1894f42da4608))

## [3.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.3...plugins-destination-snowflake-v3.2.4) (2023-09-28)


### Bug Fixes

* **deps:** Update AWS modules ([#13873](https://github.com/cloudquery/cloudquery/issues/13873)) ([9d06ede](https://github.com/cloudquery/cloudquery/commit/9d06edee4cab1360975717f37e547bc660ad99e2))
* **deps:** Update AWS modules ([#14020](https://github.com/cloudquery/cloudquery/issues/14020)) ([3cd58a3](https://github.com/cloudquery/cloudquery/commit/3cd58a3cf45ce9dca955e8cb73f699994253e71d))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to ffb7089 ([#13879](https://github.com/cloudquery/cloudquery/issues/13879)) ([f95ced5](https://github.com/cloudquery/cloudquery/commit/f95ced5daa2b123bd71ddff75bd76b3b008790c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.0 ([#13978](https://github.com/cloudquery/cloudquery/issues/13978)) ([2efdf55](https://github.com/cloudquery/cloudquery/commit/2efdf55aed94a14c35c51632ff61ed454caaf5a5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.2 ([#13988](https://github.com/cloudquery/cloudquery/issues/13988)) ([aebaddf](https://github.com/cloudquery/cloudquery/commit/aebaddfc5ca0d7574b8cd72e9e074ec612472dbe))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.0 ([#14031](https://github.com/cloudquery/cloudquery/issues/14031)) ([ac7cdc4](https://github.com/cloudquery/cloudquery/commit/ac7cdc4f7d71599dad89b3170bb7bda676984228))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.1 ([#14063](https://github.com/cloudquery/cloudquery/issues/14063)) ([5a0ff7b](https://github.com/cloudquery/cloudquery/commit/5a0ff7b67890478c371385b379e0a8ef0c2f4865))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.8.0 ([#13950](https://github.com/cloudquery/cloudquery/issues/13950)) ([15b0b69](https://github.com/cloudquery/cloudquery/commit/15b0b6925932613ed2915a3255b3466f21a5c7bf))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.9.0 ([#13960](https://github.com/cloudquery/cloudquery/issues/13960)) ([f074076](https://github.com/cloudquery/cloudquery/commit/f074076a21dc0b8cadfdc3adb9731473d24d28b1))
* Use correct timezones for `delete`  query for Snowflake Destination ([#14097](https://github.com/cloudquery/cloudquery/issues/14097)) ([91da647](https://github.com/cloudquery/cloudquery/commit/91da6470f2ca0a268011aed40e361c02fe7e1467))

## [3.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.2...plugins-destination-snowflake-v3.2.3) (2023-09-12)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 483f6b2 ([#13780](https://github.com/cloudquery/cloudquery/issues/13780)) ([8d31b44](https://github.com/cloudquery/cloudquery/commit/8d31b44f787f42d47f186cdcc4a5739a3a370a5f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.0 ([#13625](https://github.com/cloudquery/cloudquery/issues/13625)) ([bb5463f](https://github.com/cloudquery/cloudquery/commit/bb5463fb5919f50f1327eecae884b2ab99fb8b34))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.1 ([#13713](https://github.com/cloudquery/cloudquery/issues/13713)) ([73004dc](https://github.com/cloudquery/cloudquery/commit/73004dcabd05bf474d8b5960b8c747a894b98560))

## [3.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.1...plugins-destination-snowflake-v3.2.2) (2023-09-05)


### Bug Fixes

* **deps:** Update AWS modules ([#13596](https://github.com/cloudquery/cloudquery/issues/13596)) ([8bb017d](https://github.com/cloudquery/cloudquery/commit/8bb017d8533591fae209bdce1fc1a143b0c9996c))
* **deps:** Update github.com/99designs/go-keychain digest to 9cf53c8 ([#13561](https://github.com/cloudquery/cloudquery/issues/13561)) ([a170256](https://github.com/cloudquery/cloudquery/commit/a17025657e92b017fe3c8bd37abfaa2354e6e818))
* **deps:** Update github.com/apache/arrow/go/v14 digest to a526ba6 ([#13562](https://github.com/cloudquery/cloudquery/issues/13562)) ([248672b](https://github.com/cloudquery/cloudquery/commit/248672beb020828cde1cb608d5c1ed6d656c777b))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to cd3d411 ([#13598](https://github.com/cloudquery/cloudquery/issues/13598)) ([f22bfa6](https://github.com/cloudquery/cloudquery/commit/f22bfa6b2d4fd0caeacf0726ccd307db38f8860c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.0 ([#13492](https://github.com/cloudquery/cloudquery/issues/13492)) ([c305876](https://github.com/cloudquery/cloudquery/commit/c305876e3d92944aa6c1a26547f786fdc5b50e23))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.4 ([#13519](https://github.com/cloudquery/cloudquery/issues/13519)) ([9d25165](https://github.com/cloudquery/cloudquery/commit/9d25165820703844c6de96688d939aa5033608ae))

## [3.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.2.0...plugins-destination-snowflake-v3.2.1) (2023-08-29)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/arrow/go/v13` to `github.com/apache/arrow/go/v14` ([#13341](https://github.com/cloudquery/cloudquery/issues/13341)) ([feb8f87](https://github.com/cloudquery/cloudquery/commit/feb8f87d8d761eb9c49ce84329ad0397f730a918))
* **deps:** Update AWS modules ([#13245](https://github.com/cloudquery/cloudquery/issues/13245)) ([95c4f80](https://github.com/cloudquery/cloudquery/commit/95c4f807667ea8f7f1ee9dfd8b87e7bbabab4d0e))
* **deps:** Update AWS modules ([#13340](https://github.com/cloudquery/cloudquery/issues/13340)) ([db1631c](https://github.com/cloudquery/cloudquery/commit/db1631c39ff095048f96e1de2cc1a057c5cee726))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 5b83d4f ([#13203](https://github.com/cloudquery/cloudquery/issues/13203)) ([b0a4b8c](https://github.com/cloudquery/cloudquery/commit/b0a4b8ccf7c429bf5a6ed88866865212015b68e4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.1 ([#13195](https://github.com/cloudquery/cloudquery/issues/13195)) ([a184c37](https://github.com/cloudquery/cloudquery/commit/a184c3786ad49df8564344773e9b96f617ef87a1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.2 ([#13262](https://github.com/cloudquery/cloudquery/issues/13262)) ([5c55aa3](https://github.com/cloudquery/cloudquery/commit/5c55aa35282786375e8ce9493b2a4878e0fb27bc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.5 ([#13285](https://github.com/cloudquery/cloudquery/issues/13285)) ([e076abd](https://github.com/cloudquery/cloudquery/commit/e076abd9d67813a29ced0c1b7b1664fd728b9ba8))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.6 ([#13345](https://github.com/cloudquery/cloudquery/issues/13345)) ([a995a05](https://github.com/cloudquery/cloudquery/commit/a995a0598a209e0fe3ba09f4ced2a052dc14b67a))
* List columns using current schema during migration ([#13267](https://github.com/cloudquery/cloudquery/issues/13267)) ([d434a4d](https://github.com/cloudquery/cloudquery/commit/d434a4d930b96bce0e86f09a8f2c903c9f99c4bc))

## [3.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.1.2...plugins-destination-snowflake-v3.2.0) (2023-08-15)


### Features

* Snowflake private_key config option. ([#13053](https://github.com/cloudquery/cloudquery/issues/13053)) ([79ac6f2](https://github.com/cloudquery/cloudquery/commit/79ac6f27e3c7c22a3a92482f4ed534e79bbb2f04))


### Bug Fixes

* **deps:** Update AWS modules ([#13011](https://github.com/cloudquery/cloudquery/issues/13011)) ([8c0ea43](https://github.com/cloudquery/cloudquery/commit/8c0ea4385d45fd2e025052a2c9b797c94cb193c9))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to e9683e1 ([#13015](https://github.com/cloudquery/cloudquery/issues/13015)) ([6557696](https://github.com/cloudquery/cloudquery/commit/65576966d3bd14297499a5b85d3b4fc2c7918df3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.4.0 ([#12850](https://github.com/cloudquery/cloudquery/issues/12850)) ([0861200](https://github.com/cloudquery/cloudquery/commit/086120054b45213947e95be954ba6164b9cf6587))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.0 ([#13068](https://github.com/cloudquery/cloudquery/issues/13068)) ([7bb0e4b](https://github.com/cloudquery/cloudquery/commit/7bb0e4ba654971726e16a6a501393e3831170307))

## [3.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.1.1...plugins-destination-snowflake-v3.1.2) (2023-08-08)


### Bug Fixes

* **deps:** Update AWS modules ([#12588](https://github.com/cloudquery/cloudquery/issues/12588)) ([8f5734d](https://github.com/cloudquery/cloudquery/commit/8f5734d993752e3af97c7536ac6da1db65a4b655))
* **deps:** Update AWS modules ([#12774](https://github.com/cloudquery/cloudquery/issues/12774)) ([db29b90](https://github.com/cloudquery/cloudquery/commit/db29b90264aa9598a5bd2efc4c3a44a74d740f91))
* **deps:** Update github.com/apache/arrow/go/v13 digest to 112f949 ([#12659](https://github.com/cloudquery/cloudquery/issues/12659)) ([48d73a9](https://github.com/cloudquery/cloudquery/commit/48d73a93e678994f43171c363f5a75c29547b0b9))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 3452eb0 ([#12595](https://github.com/cloudquery/cloudquery/issues/12595)) ([c1c0949](https://github.com/cloudquery/cloudquery/commit/c1c09490b17f2e64435e05d745890cdb8b22310d))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f53878d ([#12778](https://github.com/cloudquery/cloudquery/issues/12778)) ([6f5d58e](https://github.com/cloudquery/cloudquery/commit/6f5d58e3b84d3c76b1d1a3d6c5a488f77995a057))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.4 ([#12718](https://github.com/cloudquery/cloudquery/issues/12718)) ([f059a15](https://github.com/cloudquery/cloudquery/commit/f059a159a2ee406ab2b0a33792c244cd217025a6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.5 ([#12731](https://github.com/cloudquery/cloudquery/issues/12731)) ([d267239](https://github.com/cloudquery/cloudquery/commit/d267239aa3aca5f94bd36a8db1ec0d9f7dc0865f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.6 ([#12799](https://github.com/cloudquery/cloudquery/issues/12799)) ([fb0e0d7](https://github.com/cloudquery/cloudquery/commit/fb0e0d75ab010f421c834e58d93676de76fcb423))

## [3.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.1.0...plugins-destination-snowflake-v3.1.1) (2023-07-25)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 10df4b9 ([#12443](https://github.com/cloudquery/cloudquery/issues/12443)) ([e385283](https://github.com/cloudquery/cloudquery/commit/e38528309f862f37bc7e278f9b69cf92d5aa5bd5))

## [3.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v3.0.0...plugins-destination-snowflake-v3.1.0) (2023-07-20)


### Features

* **migrate:** Add `migrate_concurrency` ([#12418](https://github.com/cloudquery/cloudquery/issues/12418)) ([97907e8](https://github.com/cloudquery/cloudquery/commit/97907e8624f14a057a1c5cc15ef4bd7f7ac348de))

## [3.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.4.1...plugins-destination-snowflake-v3.0.0) (2023-07-19)


### ⚠ BREAKING CHANGES

* **snowflake:** Make all quoted column names uppercase to support unquoted queries ([#12412](https://github.com/cloudquery/cloudquery/issues/12412))

### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.3 ([#12307](https://github.com/cloudquery/cloudquery/issues/12307)) ([8f14e4d](https://github.com/cloudquery/cloudquery/commit/8f14e4de7bf4d4c833f501135ea0610916a42f8b))
* **snowflake:** Make all quoted column names uppercase to support unquoted queries ([#12412](https://github.com/cloudquery/cloudquery/issues/12412)) ([7328d74](https://github.com/cloudquery/cloudquery/commit/7328d74a79a4111d517c7378c1d1097ad39c44a3))

## [2.4.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.4.0...plugins-destination-snowflake-v2.4.1) (2023-07-18)


### Bug Fixes

* **deps:** Update AWS modules ([#12216](https://github.com/cloudquery/cloudquery/issues/12216)) ([d2e77a7](https://github.com/cloudquery/cloudquery/commit/d2e77a7db3da96eef586ff04243e541d68e937dd))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0a52533 ([#12091](https://github.com/cloudquery/cloudquery/issues/12091)) ([927cefa](https://github.com/cloudquery/cloudquery/commit/927cefa943ec3969a2ec39b628bc1eba545a2108))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8e2219b ([#12220](https://github.com/cloudquery/cloudquery/issues/12220)) ([24e8fb5](https://github.com/cloudquery/cloudquery/commit/24e8fb588740896fe11a660e8b80231e741b753c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to a2a76eb ([#12104](https://github.com/cloudquery/cloudquery/issues/12104)) ([311f474](https://github.com/cloudquery/cloudquery/commit/311f4749af2491a606f29483190717a5fe238da6))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.7.0 ([#12166](https://github.com/cloudquery/cloudquery/issues/12166)) ([94390dd](https://github.com/cloudquery/cloudquery/commit/94390dde19d0c37fee9d035219d62f6ae7edb127))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.1.0 ([#12174](https://github.com/cloudquery/cloudquery/issues/12174)) ([80f0289](https://github.com/cloudquery/cloudquery/commit/80f02892a4cf876c4bf4dd4fd9367afb3770ad26))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.1.1 ([#12185](https://github.com/cloudquery/cloudquery/issues/12185)) ([cfaff16](https://github.com/cloudquery/cloudquery/commit/cfaff16d89800235b6e3015eeb6957d5783d1393))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.0 ([#12256](https://github.com/cloudquery/cloudquery/issues/12256)) ([eaec331](https://github.com/cloudquery/cloudquery/commit/eaec33165345ad51fdb6ddbffbf8a1199ebd6384))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.1 ([#12272](https://github.com/cloudquery/cloudquery/issues/12272)) ([557ca69](https://github.com/cloudquery/cloudquery/commit/557ca69a7dee9dabb80e6afb6f41f205fd8a80d8))
* **deps:** Upgrade destination plugins to SDK v4.0.0 release ([#12145](https://github.com/cloudquery/cloudquery/issues/12145)) ([09172d3](https://github.com/cloudquery/cloudquery/commit/09172d35baddc68a0267fdb6491e361ed8835285))

## [2.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.3.3...plugins-destination-snowflake-v2.4.0) (2023-07-09)


### Features

* **snowflake:** Support old protobuf versions ([#12087](https://github.com/cloudquery/cloudquery/issues/12087)) ([183154d](https://github.com/cloudquery/cloudquery/commit/183154d797aff4de32732bea7255d08dcdca9521))


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.71 ([#12076](https://github.com/cloudquery/cloudquery/issues/12076)) ([4d3f9d8](https://github.com/cloudquery/cloudquery/commit/4d3f9d8db2409bb5905951f7a0f024312891a66e))
* **postgresql:** Rerun release please ([#12002](https://github.com/cloudquery/cloudquery/issues/12002)) ([9d12843](https://github.com/cloudquery/cloudquery/commit/9d12843462d1019d26bc239f8f928bf5f62940cf))

## [2.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.3.2...plugins-destination-snowflake-v2.3.3) (2023-07-03)


### Bug Fixes

* Close writers ([#11887](https://github.com/cloudquery/cloudquery/issues/11887)) ([26fad6c](https://github.com/cloudquery/cloudquery/commit/26fad6c7cf041abecdd82ebf4d8894e8b1ef13b4))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to df3b664 ([#11882](https://github.com/cloudquery/cloudquery/issues/11882)) ([9635b22](https://github.com/cloudquery/cloudquery/commit/9635b22b10a2cd9ca0f91819cffb7f4ba75dc2d9))

## [2.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.3.1...plugins-destination-snowflake-v2.3.2) (2023-07-02)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v13 digest to 5a06b2e ([#11857](https://github.com/cloudquery/cloudquery/issues/11857)) ([43c2f5f](https://github.com/cloudquery/cloudquery/commit/43c2f5f3a893e5286f67c4943a9d1bc2736e2aeb))
* Update destinations to v4.4.2-rc1 ([#11872](https://github.com/cloudquery/cloudquery/issues/11872)) ([bef90db](https://github.com/cloudquery/cloudquery/commit/bef90db73d0d808ae8013cf5c926e91b63c3cd5f))

## [2.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.3.0...plugins-destination-snowflake-v2.3.1) (2023-06-30)


### Bug Fixes

* **snowflake:** Update to SDK v4.4.0-rc1 ([#11826](https://github.com/cloudquery/cloudquery/issues/11826)) ([c64c29a](https://github.com/cloudquery/cloudquery/commit/c64c29ac00e71c0917f71e0ab20d7a0acaf90ce5))

## [2.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.2.4...plugins-destination-snowflake-v2.3.0) (2023-06-29)


### Features

* **snowflake:** Update to SDK V4 ([#11737](https://github.com/cloudquery/cloudquery/issues/11737)) ([fefdccc](https://github.com/cloudquery/cloudquery/commit/fefdccc956047aaff1a02c4438d87072d7805939))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0656028 ([#11739](https://github.com/cloudquery/cloudquery/issues/11739)) ([7a6ad49](https://github.com/cloudquery/cloudquery/commit/7a6ad49e8402d51e914d6fdc444956c89db91ad3))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 1e68c51 ([#11637](https://github.com/cloudquery/cloudquery/issues/11637)) ([46043bc](https://github.com/cloudquery/cloudquery/commit/46043bce410f86ba42390a6b190f9232fc2a1ded))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 43638cb ([#11672](https://github.com/cloudquery/cloudquery/issues/11672)) ([3c60bbb](https://github.com/cloudquery/cloudquery/commit/3c60bbbb0233b17f934583766938780745145864))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 4d76231 ([#11532](https://github.com/cloudquery/cloudquery/issues/11532)) ([6f04233](https://github.com/cloudquery/cloudquery/commit/6f042333acbd2506f7800ccb89a8c5cbfb7ad8d4))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8366a22 ([#11717](https://github.com/cloudquery/cloudquery/issues/11717)) ([8eeff5b](https://github.com/cloudquery/cloudquery/commit/8eeff5b17486d72845f830b99983f950fee7f5a0))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 95d3199 ([#11708](https://github.com/cloudquery/cloudquery/issues/11708)) ([03f214f](https://github.com/cloudquery/cloudquery/commit/03f214f3dfd719b74ce9eb698ba255a8cf7528c7))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to b0832be ([#11651](https://github.com/cloudquery/cloudquery/issues/11651)) ([71e8c29](https://github.com/cloudquery/cloudquery/commit/71e8c29624494a3e1cd104e46266a610ce57c83c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to d864719 ([#11611](https://github.com/cloudquery/cloudquery/issues/11611)) ([557a290](https://github.com/cloudquery/cloudquery/commit/557a2903af272b8e2e4c9eebb36e39cd8a41a805))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f060192 ([#11730](https://github.com/cloudquery/cloudquery/issues/11730)) ([c7019c2](https://github.com/cloudquery/cloudquery/commit/c7019c26c311f29b66c90fc5d461a0daf71d191c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f0dffc6 ([#11689](https://github.com/cloudquery/cloudquery/issues/11689)) ([18ac0e9](https://github.com/cloudquery/cloudquery/commit/18ac0e9dbef31d06701f1f13d263ad840ac60c5e))
* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.18.1 ([#11652](https://github.com/cloudquery/cloudquery/issues/11652)) ([4230b52](https://github.com/cloudquery/cloudquery/commit/4230b52a19e91b84fc38348291c371c6c8a735af))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.26 ([#11654](https://github.com/cloudquery/cloudquery/issues/11654)) ([969638d](https://github.com/cloudquery/cloudquery/commit/969638d096aacb23ee5c94633ba62ab6ca555a23))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.70 ([#11731](https://github.com/cloudquery/cloudquery/issues/11731)) ([e29d9bb](https://github.com/cloudquery/cloudquery/commit/e29d9bb7b04f077282a06cd45854a753ca90846f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.1.0 ([#11665](https://github.com/cloudquery/cloudquery/issues/11665)) ([d8947c9](https://github.com/cloudquery/cloudquery/commit/d8947c9efa6ab8bf3952ad9d929e8ed81f2dea55))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.0 ([#11720](https://github.com/cloudquery/cloudquery/issues/11720)) ([7ef521d](https://github.com/cloudquery/cloudquery/commit/7ef521db1423c6f0de197b08c73adf22c896f999))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.1 ([#11722](https://github.com/cloudquery/cloudquery/issues/11722)) ([309be72](https://github.com/cloudquery/cloudquery/commit/309be7276d7de157013c281b6fb3934513898b3f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.3 ([#11726](https://github.com/cloudquery/cloudquery/issues/11726)) ([f0ca611](https://github.com/cloudquery/cloudquery/commit/f0ca61195014bde707761a15efa27a92955b59db))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.4 ([#11753](https://github.com/cloudquery/cloudquery/issues/11753)) ([cd4fe1c](https://github.com/cloudquery/cloudquery/commit/cd4fe1c54f85f8511252bebd5671361618ddb0d3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.10.6 ([#11473](https://github.com/cloudquery/cloudquery/issues/11473)) ([7272133](https://github.com/cloudquery/cloudquery/commit/72721336632e127dd37de4541f2f503bf4f73fb6))
* **snowflake:** Update to SDK v4.2.2-rc1 ([#11796](https://github.com/cloudquery/cloudquery/issues/11796)) ([78a6c9c](https://github.com/cloudquery/cloudquery/commit/78a6c9cfaf2fa490d084de4f6f04325bbd176c46))

## [2.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.2.3...plugins-destination-snowflake-v2.2.4) (2023-06-13)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0f7bd3b ([#11412](https://github.com/cloudquery/cloudquery/issues/11412)) ([dd1e2e8](https://github.com/cloudquery/cloudquery/commit/dd1e2e892d95515fd7332339262abaefd2a256c5))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 7f6aaff ([#11432](https://github.com/cloudquery/cloudquery/issues/11432)) ([55dfebc](https://github.com/cloudquery/cloudquery/commit/55dfebc064608fb47caaf3b8e68c8002de8a7dc3))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to d8eacf8 ([#11449](https://github.com/cloudquery/cloudquery/issues/11449)) ([742dafd](https://github.com/cloudquery/cloudquery/commit/742dafd5bf5cdc8facb94fda5de1d84c88897cbd))

## [2.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.2.2...plugins-destination-snowflake-v2.2.3) (2023-06-12)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8f72077 ([#11395](https://github.com/cloudquery/cloudquery/issues/11395)) ([d91fc5c](https://github.com/cloudquery/cloudquery/commit/d91fc5ce24f64c29fff6988b19ec2c2775cc379b))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 90670b8 ([#11279](https://github.com/cloudquery/cloudquery/issues/11279)) ([a6cdc91](https://github.com/cloudquery/cloudquery/commit/a6cdc912e4b38a3faf798c5147a986ffe2539643))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to b359e74 ([#11405](https://github.com/cloudquery/cloudquery/issues/11405)) ([5d92765](https://github.com/cloudquery/cloudquery/commit/5d927659bd4f7c445a0e312487f1655ffb9a60f6))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to e258cfb ([#11391](https://github.com/cloudquery/cloudquery/issues/11391)) ([eacbe9a](https://github.com/cloudquery/cloudquery/commit/eacbe9ad3ea16d88f27c4593fa2774574ac8fe4e))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.6.19 [SECURITY] ([#11411](https://github.com/cloudquery/cloudquery/issues/11411)) ([1c2b68d](https://github.com/cloudquery/cloudquery/commit/1c2b68db18e12d6cbf7c485cd6496f6f477f2626))

## [2.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.2.1...plugins-destination-snowflake-v2.2.2) (2023-06-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.10.4 ([#11234](https://github.com/cloudquery/cloudquery/issues/11234)) ([20fa2d7](https://github.com/cloudquery/cloudquery/commit/20fa2d7f4afc032fcf546cc534b8da2e641ee91b))

## [2.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.2.0...plugins-destination-snowflake-v2.2.1) (2023-06-06)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v13 digest to e07e22c ([#11151](https://github.com/cloudquery/cloudquery/issues/11151)) ([5083cf7](https://github.com/cloudquery/cloudquery/commit/5083cf720f0ae98e07448ba2ae1116048e2d3a90))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 20b0de9 ([#11199](https://github.com/cloudquery/cloudquery/issues/11199)) ([dc3565d](https://github.com/cloudquery/cloudquery/commit/dc3565d3fd6a640d9d10b4fd3a7fe6009a9d02a5))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 88d5dc2 ([#11226](https://github.com/cloudquery/cloudquery/issues/11226)) ([9f306bc](https://github.com/cloudquery/cloudquery/commit/9f306bcaf3833b4611f0df5c50277be43aa19cbb))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to a7aad4c ([#11184](https://github.com/cloudquery/cloudquery/issues/11184)) ([8a0822e](https://github.com/cloudquery/cloudquery/commit/8a0822e31fc0eef99de2cdd2bd6d7e4c8b4131bf))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to c67fb39 ([#11169](https://github.com/cloudquery/cloudquery/issues/11169)) ([dcb0f92](https://github.com/cloudquery/cloudquery/commit/dcb0f9296a770a5cc2eb6bffd6b1ee30fbccb5dc))
* **deps:** Update golang.org/x/exp digest to 2e198f4 ([#11155](https://github.com/cloudquery/cloudquery/issues/11155)) ([c46c62b](https://github.com/cloudquery/cloudquery/commit/c46c62b68692f527485d7f4b84265abc5dc1142c))
* **deps:** Update google.golang.org/genproto digest to e85fd2c ([#11156](https://github.com/cloudquery/cloudquery/issues/11156)) ([dbe7e92](https://github.com/cloudquery/cloudquery/commit/dbe7e9293d693a6821570e0e0b80202a936b6d3c))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.0.9 ([#11240](https://github.com/cloudquery/cloudquery/issues/11240)) ([f92cd4b](https://github.com/cloudquery/cloudquery/commit/f92cd4bfe3c3d0088964d52ab9cd01ca4cf622e1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.6.7 ([#11043](https://github.com/cloudquery/cloudquery/issues/11043)) ([3c6d885](https://github.com/cloudquery/cloudquery/commit/3c6d885c3d201b0b39cbc1406c6e54a57ec5ed5f))

## [2.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.1.1...plugins-destination-snowflake-v2.2.0) (2023-05-25)


### Features

* **snowflake:** Update to SDK v3.6.3 ([#10946](https://github.com/cloudquery/cloudquery/issues/10946)) ([d3f7733](https://github.com/cloudquery/cloudquery/commit/d3f7733bd8cce3247174868c8a433ae0c2e1709e))

## [2.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.1.0...plugins-destination-snowflake-v2.1.1) (2023-05-18)


### Bug Fixes

* Upgrade to plugin-sdk v3.5.2 (Fixes delete-stale for incremental tables) ([#10855](https://github.com/cloudquery/cloudquery/issues/10855)) ([ef35098](https://github.com/cloudquery/cloudquery/commit/ef35098dc0855faa7c9b959119e5881d29a826fa))

## [2.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.0.3...plugins-destination-snowflake-v2.1.0) (2023-05-18)


### Features

* **deps:** Upgrade to Apache Arrow v13 (latest `cqmain`) ([#10605](https://github.com/cloudquery/cloudquery/issues/10605)) ([a55da3d](https://github.com/cloudquery/cloudquery/commit/a55da3dbefafdc68a6bda2d5f1d334d12dd97b97))
* **snowflake:** Migrate to SDK V3 native arrow ([#10822](https://github.com/cloudquery/cloudquery/issues/10822)) ([9b5dfe0](https://github.com/cloudquery/cloudquery/commit/9b5dfe0fce03e6a95047af8c54356a9b97a20b31))


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.24 ([#10787](https://github.com/cloudquery/cloudquery/issues/10787)) ([2056241](https://github.com/cloudquery/cloudquery/commit/205624128bb7b69757d3c3598250c67c8ca578c0))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.67 ([#10788](https://github.com/cloudquery/cloudquery/issues/10788)) ([fd660b2](https://github.com/cloudquery/cloudquery/commit/fd660b25463256ffc4350c2b795bf5138e03fbdb))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.0.8 ([#10798](https://github.com/cloudquery/cloudquery/issues/10798)) ([27ff430](https://github.com/cloudquery/cloudquery/commit/27ff430527932d59a4d488a6767547eda8853940))

## [2.0.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.0.2...plugins-destination-snowflake-v2.0.3) (2023-05-09)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.22 ([#10577](https://github.com/cloudquery/cloudquery/issues/10577)) ([db5918d](https://github.com/cloudquery/cloudquery/commit/db5918d2017fb199834615160dc638a01ff53ffb))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.65 ([#10582](https://github.com/cloudquery/cloudquery/issues/10582)) ([4ed90e3](https://github.com/cloudquery/cloudquery/commit/4ed90e3aa7454e54f956144da544d9fe6532cf1f))

## [2.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.0.1...plugins-destination-snowflake-v2.0.2) (2023-05-02)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v12 digest to 0ea1a10 ([#10461](https://github.com/cloudquery/cloudquery/issues/10461)) ([022709f](https://github.com/cloudquery/cloudquery/commit/022709f710cc6d95aee60260d6f58991698bbf42))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.5.0 ([#10390](https://github.com/cloudquery/cloudquery/issues/10390)) ([f706688](https://github.com/cloudquery/cloudquery/commit/f706688b2f5b8393d09d57020d31fb1d280f0dbd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.5.1 ([#10448](https://github.com/cloudquery/cloudquery/issues/10448)) ([cc85b93](https://github.com/cloudquery/cloudquery/commit/cc85b939fe945939caf72f8c08095e1e744b9ee8))

## [2.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v2.0.0...plugins-destination-snowflake-v2.0.1) (2023-04-25)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.63 ([#10267](https://github.com/cloudquery/cloudquery/issues/10267)) ([7a8a4c7](https://github.com/cloudquery/cloudquery/commit/7a8a4c787bf2849b799014f51d32bec42942d16d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.3.5 ([#10200](https://github.com/cloudquery/cloudquery/issues/10200)) ([5a33693](https://github.com/cloudquery/cloudquery/commit/5a33693fe29f7068b03d80be1859d6e479c42c0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.3.6 ([#10208](https://github.com/cloudquery/cloudquery/issues/10208)) ([91c80a7](https://github.com/cloudquery/cloudquery/commit/91c80a795b46480447cfaef67c4db721a31e3206))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.4.0 ([#10278](https://github.com/cloudquery/cloudquery/issues/10278)) ([a0a713e](https://github.com/cloudquery/cloudquery/commit/a0a713e8490b970b9d8bfaa1b50e01f43ff51c36))
* Update to SDK v2.3.8, remove release calls ([#10263](https://github.com/cloudquery/cloudquery/issues/10263)) ([6783806](https://github.com/cloudquery/cloudquery/commit/678380691ca6afe7b40175e559d7160f7561d925))

## [2.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.18...plugins-destination-snowflake-v2.0.0) (2023-04-19)


### ⚠ BREAKING CHANGES

* This release introduces an internal change to our type system to use [Apache Arrow](https://arrow.apache.org/). This should not have any visible breaking changes, however due to the size of the change we are introducing it under a major version bump to communicate that it might have some bugs that we weren't able to catch during our internal tests. If you encounter an issue during the upgrade, please submit a [bug report](https://github.com/cloudquery/cloudquery/issues/new/choose).

### Features

* Update to use [Apache Arrow](https://arrow.apache.org/) type system ([2ab52fa](https://github.com/cloudquery/cloudquery/commit/2ab52fa1f3c39b21a00395440fcba658c50372ea))


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.17.8 ([#9781](https://github.com/cloudquery/cloudquery/issues/9781)) ([69bb790](https://github.com/cloudquery/cloudquery/commit/69bb790afbeac9ff01a41e71c8f631fb60fe64d1))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.19 ([#9789](https://github.com/cloudquery/cloudquery/issues/9789)) ([220b4af](https://github.com/cloudquery/cloudquery/commit/220b4af68c1ab74c685d35f82613d45191cfa449))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.20 ([#10128](https://github.com/cloudquery/cloudquery/issues/10128)) ([b0517ec](https://github.com/cloudquery/cloudquery/commit/b0517ec247483d23224bbbd737481d5f151c5caf))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.61 ([#9791](https://github.com/cloudquery/cloudquery/issues/9791)) ([f9dcef8](https://github.com/cloudquery/cloudquery/commit/f9dcef81bb81da123b6820ef2c4b204325e64203))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.62 ([#10129](https://github.com/cloudquery/cloudquery/issues/10129)) ([13f8670](https://github.com/cloudquery/cloudquery/commit/13f867006cd17c92bc1b18022ab3a210266258d8))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.45.0 ([#9863](https://github.com/cloudquery/cloudquery/issues/9863)) ([2799d62](https://github.com/cloudquery/cloudquery/commit/2799d62518283ac304beecda9478f8f2db43cdc5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v2.3.4 ([#10196](https://github.com/cloudquery/cloudquery/issues/10196)) ([c6d2f59](https://github.com/cloudquery/cloudquery/commit/c6d2f59c7d77177a351cb82ecdc381dec6aad30c))

## [1.1.18](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.17...plugins-destination-snowflake-v1.1.18) (2023-04-04)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 10a5072 ([#9587](https://github.com/cloudquery/cloudquery/issues/9587)) ([31f913f](https://github.com/cloudquery/cloudquery/commit/31f913f8e3538a2ba41b089bb11eae78aaf42ab2))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.60 ([#9616](https://github.com/cloudquery/cloudquery/issues/9616)) ([d155d28](https://github.com/cloudquery/cloudquery/commit/d155d28f4956be7b2e32ed163f62b4e05432cf6f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.1 ([#9520](https://github.com/cloudquery/cloudquery/issues/9520)) ([202c31b](https://github.com/cloudquery/cloudquery/commit/202c31b2788c3df35b5df7d07fdc750f92e7bb23))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.2 ([#9661](https://github.com/cloudquery/cloudquery/issues/9661)) ([a27dc84](https://github.com/cloudquery/cloudquery/commit/a27dc84a9b67b68b5b75b04dd3afe13e2c556082))
* **deps:** Update module github.com/gabriel-vasile/mimetype to v1.4.2 ([#9604](https://github.com/cloudquery/cloudquery/issues/9604)) ([7723e89](https://github.com/cloudquery/cloudquery/commit/7723e89791849d666713be843e1e7a103a7c6e06))
* **deps:** Update module github.com/mattn/go-isatty to v0.0.18 ([#9609](https://github.com/cloudquery/cloudquery/issues/9609)) ([5b2908e](https://github.com/cloudquery/cloudquery/commit/5b2908e8260c6e48f8c5fd6b8bd6c772f0c779d1))

## [1.1.17](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.16...plugins-destination-snowflake-v1.1.17) (2023-03-28)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.17.7 ([#9425](https://github.com/cloudquery/cloudquery/issues/9425)) ([c8a4ab1](https://github.com/cloudquery/cloudquery/commit/c8a4ab1aaf52a1ae68f816b26b6bf7c47910501e))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.18 ([#9427](https://github.com/cloudquery/cloudquery/issues/9427)) ([b2ef029](https://github.com/cloudquery/cloudquery/commit/b2ef0292574d3fa03b7cba8d8a6d25031210079a))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.59 ([#9429](https://github.com/cloudquery/cloudquery/issues/9429)) ([71c69a1](https://github.com/cloudquery/cloudquery/commit/71c69a110732f30c61e490360dfe0320fe5e211f))

## [1.1.16](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.15...plugins-destination-snowflake-v1.1.16) (2023-03-21)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.17 ([#9228](https://github.com/cloudquery/cloudquery/issues/9228)) ([b203f7f](https://github.com/cloudquery/cloudquery/commit/b203f7fb10a73e542cdf7e19d9f8fcce5af1f001))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.58 ([#9229](https://github.com/cloudquery/cloudquery/issues/9229)) ([f8654b4](https://github.com/cloudquery/cloudquery/commit/f8654b4deaaa1a38c5f653a382c1eb6cff6cec74))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.0 ([#9167](https://github.com/cloudquery/cloudquery/issues/9167)) ([49d6477](https://github.com/cloudquery/cloudquery/commit/49d647730a85ea6fae51e97194ba61c0625d1331))

## [1.1.15](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.14...plugins-destination-snowflake-v1.1.15) (2023-03-14)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.17.6 ([#8882](https://github.com/cloudquery/cloudquery/issues/8882)) ([5fa0031](https://github.com/cloudquery/cloudquery/commit/5fa0031ff61a92ff1fc086c1fd8b201a5417af36))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.16 ([#8884](https://github.com/cloudquery/cloudquery/issues/8884)) ([c205c92](https://github.com/cloudquery/cloudquery/commit/c205c923680293fe130c4fbed5f2e1ddea3e52e4))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.56 ([#8886](https://github.com/cloudquery/cloudquery/issues/8886)) ([8a3db4b](https://github.com/cloudquery/cloudquery/commit/8a3db4b90501b32fbcc87e5800e2f34fa0b299b7))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/v4a to v1.0.22 ([#8890](https://github.com/cloudquery/cloudquery/issues/8890)) ([3c5b412](https://github.com/cloudquery/cloudquery/commit/3c5b41286590308a47207460c93f132e28c8e0a3))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.43.0 ([#8949](https://github.com/cloudquery/cloudquery/issues/8949)) ([31dfc63](https://github.com/cloudquery/cloudquery/commit/31dfc634850b699ba7bb7876399270a7367d6c7e))

## [1.1.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.13...plugins-destination-snowflake-v1.1.14) (2023-03-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.41.0 ([#8682](https://github.com/cloudquery/cloudquery/issues/8682)) ([ea9d065](https://github.com/cloudquery/cloudquery/commit/ea9d065ae9f77c6dd990570974630ae6ac3f153e))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.42.0 ([#8725](https://github.com/cloudquery/cloudquery/issues/8725)) ([b83b277](https://github.com/cloudquery/cloudquery/commit/b83b277a2421d1caf46a26c3229041b27a3da148))
* **deps:** Update module github.com/mattn/go-ieproxy to v0.0.10 ([#8574](https://github.com/cloudquery/cloudquery/issues/8574)) ([f9410de](https://github.com/cloudquery/cloudquery/commit/f9410de3130fb126edca2edbfaf166a3f4136d3f))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.6.18 ([#8579](https://github.com/cloudquery/cloudquery/issues/8579)) ([6aa6434](https://github.com/cloudquery/cloudquery/commit/6aa6434d22d4ae93d2adcb0ba49c092988365297))
* **deps:** Update module github.com/stretchr/testify to v1.8.2 ([#8599](https://github.com/cloudquery/cloudquery/issues/8599)) ([2ec8086](https://github.com/cloudquery/cloudquery/commit/2ec808677328410cc96c97a693ef65022d314c32))

## [1.1.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.12...plugins-destination-snowflake-v1.1.13) (2023-02-28)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.17.5 ([#8446](https://github.com/cloudquery/cloudquery/issues/8446)) ([e86922b](https://github.com/cloudquery/cloudquery/commit/e86922b62e01d609bcdbacc6afdc2e51febeb7f0))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.15 ([#8448](https://github.com/cloudquery/cloudquery/issues/8448)) ([70d1772](https://github.com/cloudquery/cloudquery/commit/70d17726e3db607752f58b0c489ac234aa7db8c4))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.55 ([#8450](https://github.com/cloudquery/cloudquery/issues/8450)) ([416a435](https://github.com/cloudquery/cloudquery/commit/416a435304cbef7c228b6ee1bc90ec9d1197ae1c))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/v4a to v1.0.21 ([#8454](https://github.com/cloudquery/cloudquery/issues/8454)) ([7820d00](https://github.com/cloudquery/cloudquery/commit/7820d00414bebb5890beb2ac26326ce0d5a44199))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.39.0 ([#8344](https://github.com/cloudquery/cloudquery/issues/8344)) ([9c57544](https://github.com/cloudquery/cloudquery/commit/9c57544d06f9a774adcc659bcabd2518a905bdaa))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.39.1 ([#8371](https://github.com/cloudquery/cloudquery/issues/8371)) ([e3274c1](https://github.com/cloudquery/cloudquery/commit/e3274c109739bc107387627d340a713470c3a3c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.40.0 ([#8401](https://github.com/cloudquery/cloudquery/issues/8401)) ([4cf36d6](https://github.com/cloudquery/cloudquery/commit/4cf36d68684f37c0407332930766c1ba60807a93))

## [1.1.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.11...plugins-destination-snowflake-v1.1.12) (2023-02-21)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.13 ([#8232](https://github.com/cloudquery/cloudquery/issues/8232)) ([58ea27b](https://github.com/cloudquery/cloudquery/commit/58ea27b68c3f5f7f742a64f94f3d60f0dd6085e5))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.53 ([#8233](https://github.com/cloudquery/cloudquery/issues/8233)) ([3bc3b86](https://github.com/cloudquery/cloudquery/commit/3bc3b8613a2e59fea4e0838d3b751e4da12b8379))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/v4a to v1.0.20 ([#8234](https://github.com/cloudquery/cloudquery/issues/8234)) ([6516f73](https://github.com/cloudquery/cloudquery/commit/6516f735ac2edb576afbe168bf56f9d5b25eef71))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.38.2 ([#8156](https://github.com/cloudquery/cloudquery/issues/8156)) ([ac2d2d7](https://github.com/cloudquery/cloudquery/commit/ac2d2d70d5c4bc45fb8734bd4deb8a1e36074f6d))
* **deps:** Update module golang.org/x/net to v0.7.0 [SECURITY] ([#8176](https://github.com/cloudquery/cloudquery/issues/8176)) ([fc4cef8](https://github.com/cloudquery/cloudquery/commit/fc4cef86dce4ca76ca8397e897ab744e48975834))

## [1.1.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.10...plugins-destination-snowflake-v1.1.11) (2023-02-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.36.0 ([#7809](https://github.com/cloudquery/cloudquery/issues/7809)) ([c85a9cb](https://github.com/cloudquery/cloudquery/commit/c85a9cb697477520e94a1fd260c56b89da62fc87))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.0 ([#7933](https://github.com/cloudquery/cloudquery/issues/7933)) ([dc9cffb](https://github.com/cloudquery/cloudquery/commit/dc9cffbf37bbc6fae73a20bf47e6bbf17e74d1f9))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.1 ([#8008](https://github.com/cloudquery/cloudquery/issues/8008)) ([c47aac0](https://github.com/cloudquery/cloudquery/commit/c47aac0b5e3190a04299713651b97e360043911f))
* Snowflake migration ([#7833](https://github.com/cloudquery/cloudquery/issues/7833)) ([e738bdd](https://github.com/cloudquery/cloudquery/commit/e738bddb6bb5608e6649ec6438f364a0e098c681))
* Snowflake migrations ([#7844](https://github.com/cloudquery/cloudquery/issues/7844)) ([26f65bc](https://github.com/cloudquery/cloudquery/commit/26f65bc874748b3271bf773116546b556b028242))
* **snowflake:** Strip nulls ([#7836](https://github.com/cloudquery/cloudquery/issues/7836)) ([b5b02b0](https://github.com/cloudquery/cloudquery/commit/b5b02b0b38b8935e00d480a7d7b29e49c2af64d3))

## [1.1.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.9...plugins-destination-snowflake-v1.1.10) (2023-02-07)


### Bug Fixes

* **deps:** Update google.golang.org/genproto digest to 1c01626 ([#7533](https://github.com/cloudquery/cloudquery/issues/7533)) ([c549c27](https://github.com/cloudquery/cloudquery/commit/c549c275077f1cdfb9df0b3f3c129cbf0b150552))
* **deps:** Update module github.com/aws/aws-sdk-go-v2 to v1.17.4 ([#7652](https://github.com/cloudquery/cloudquery/issues/7652)) ([2196050](https://github.com/cloudquery/cloudquery/commit/2196050848b7abdafa9174af97151d0dbdf629c4))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/credentials to v1.13.12 ([#7654](https://github.com/cloudquery/cloudquery/issues/7654)) ([3950ca9](https://github.com/cloudquery/cloudquery/commit/3950ca97e9e31fd25e2ef59dc7259ce405bd7ebc))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.51 ([#7656](https://github.com/cloudquery/cloudquery/issues/7656)) ([43a0c59](https://github.com/cloudquery/cloudquery/commit/43a0c59ca701281fa558c7a73a7673e019ad3ad6))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/v4a to v1.0.19 ([#7660](https://github.com/cloudquery/cloudquery/issues/7660)) ([9035012](https://github.com/cloudquery/cloudquery/commit/9035012d6ac2d41bdbdf0e2bf6f025f1bbac058b))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.0 ([#7595](https://github.com/cloudquery/cloudquery/issues/7595)) ([c5adc75](https://github.com/cloudquery/cloudquery/commit/c5adc750d4b0242563997c04c582f8da27913095))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.1 ([#7614](https://github.com/cloudquery/cloudquery/issues/7614)) ([2fe665c](https://github.com/cloudquery/cloudquery/commit/2fe665cdd80d88c5699bb203bd7accd604dfba99))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.34.0 ([#7719](https://github.com/cloudquery/cloudquery/issues/7719)) ([6a33085](https://github.com/cloudquery/cloudquery/commit/6a33085c75adcf2387f7bbb5aa4f7a84ce7e2957))
* **deps:** Update module github.com/klauspost/compress to v1.15.15 ([#7575](https://github.com/cloudquery/cloudquery/issues/7575)) ([622be2b](https://github.com/cloudquery/cloudquery/commit/622be2b35de050fc013ae4bde3c3465a644dddd8))
* **deps:** Update module github.com/pierrec/lz4/v4 to v4.1.17 ([#7577](https://github.com/cloudquery/cloudquery/issues/7577)) ([b2bc2f6](https://github.com/cloudquery/cloudquery/commit/b2bc2f6a29e99d881905cc9931ed037199e89dd4))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.6.17 ([#7578](https://github.com/cloudquery/cloudquery/issues/7578)) ([a053bce](https://github.com/cloudquery/cloudquery/commit/a053bced9cd0679e296c62d5ff74363077c5a35e))

## [1.1.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.8...plugins-destination-snowflake-v1.1.9) (2023-01-31)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.49 ([#7309](https://github.com/cloudquery/cloudquery/issues/7309)) ([16da39d](https://github.com/cloudquery/cloudquery/commit/16da39d4bd8a6851329cbd25c2d80801b1872663))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.29.0 ([#7121](https://github.com/cloudquery/cloudquery/issues/7121)) ([b7441c9](https://github.com/cloudquery/cloudquery/commit/b7441c93c274ae3a6009474a2b28f44a172dd6dc))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.30.0 ([#7222](https://github.com/cloudquery/cloudquery/issues/7222)) ([73ca21c](https://github.com/cloudquery/cloudquery/commit/73ca21c4259545f7e949c9d780d8184db475d2ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.31.0 ([#7228](https://github.com/cloudquery/cloudquery/issues/7228)) ([36e8549](https://github.com/cloudquery/cloudquery/commit/36e8549f722658d909865723630fad1b2821db62))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.32.0 ([#7334](https://github.com/cloudquery/cloudquery/issues/7334)) ([b684122](https://github.com/cloudquery/cloudquery/commit/b68412222219f9ca160c0753290709d52de7fcd6))

## [1.1.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.7...plugins-destination-snowflake-v1.1.8) (2023-01-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.28.0 ([#7009](https://github.com/cloudquery/cloudquery/issues/7009)) ([12ac005](https://github.com/cloudquery/cloudquery/commit/12ac005428a355d06a5939fbe06a82d49533e662))

## [1.1.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.6...plugins-destination-snowflake-v1.1.7) (2023-01-17)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.2 ([#6695](https://github.com/cloudquery/cloudquery/issues/6695)) ([694ab9f](https://github.com/cloudquery/cloudquery/commit/694ab9f3e20473146e3620d7b03bb17eb259d697))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.0 ([#6745](https://github.com/cloudquery/cloudquery/issues/6745)) ([9c41854](https://github.com/cloudquery/cloudquery/commit/9c418547c3bbff97449765e337182230fb5e40d5))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.1 ([#6805](https://github.com/cloudquery/cloudquery/issues/6805)) ([9da0ce2](https://github.com/cloudquery/cloudquery/commit/9da0ce283f50410eb9274375ec1d22131a80d937))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.26.0 ([#6839](https://github.com/cloudquery/cloudquery/issues/6839)) ([6ccda8d](https://github.com/cloudquery/cloudquery/commit/6ccda8d0bc6e7ce75f4a64a18911e349ccaac277))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.27.0 ([#6856](https://github.com/cloudquery/cloudquery/issues/6856)) ([545799b](https://github.com/cloudquery/cloudquery/commit/545799bb0481087e187b5f27c88f5dde9c99f2f0))

## [1.1.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.5...plugins-destination-snowflake-v1.1.6) (2023-01-10)


### Bug Fixes

* Correct error message in migration ([#6612](https://github.com/cloudquery/cloudquery/issues/6612)) ([434fe4d](https://github.com/cloudquery/cloudquery/commit/434fe4d15746277e903edd3ce5635fe2323ed413))

## [1.1.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.4...plugins-destination-snowflake-v1.1.5) (2023-01-10)


### Bug Fixes

* **deps:** Update module github.com/aws/aws-sdk-go-v2/feature/s3/manager to v1.11.47 ([#6395](https://github.com/cloudquery/cloudquery/issues/6395)) ([71ec9b9](https://github.com/cloudquery/cloudquery/commit/71ec9b99328ae4b7b0739a0c22258a805b586948))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.18.0 ([#6339](https://github.com/cloudquery/cloudquery/issues/6339)) ([158365a](https://github.com/cloudquery/cloudquery/commit/158365a78dfa4389074f716a0f581f18fedc1080))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.19.0 ([#6363](https://github.com/cloudquery/cloudquery/issues/6363)) ([ae6967c](https://github.com/cloudquery/cloudquery/commit/ae6967c22002c554a083f444eb611ac3e6d2698f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.20.0 ([#6376](https://github.com/cloudquery/cloudquery/issues/6376)) ([d6187ec](https://github.com/cloudquery/cloudquery/commit/d6187ec584f13be4fe9362dd393385b19d386113))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.21.0 ([#6382](https://github.com/cloudquery/cloudquery/issues/6382)) ([5baea40](https://github.com/cloudquery/cloudquery/commit/5baea40d2aec4e807db839c928be2e037d572bef))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.22.0 ([#6516](https://github.com/cloudquery/cloudquery/issues/6516)) ([b7e4e73](https://github.com/cloudquery/cloudquery/commit/b7e4e737a5f4d8f254960426ea8ba555d8f9b944))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.23.0 ([#6522](https://github.com/cloudquery/cloudquery/issues/6522)) ([ce24f1d](https://github.com/cloudquery/cloudquery/commit/ce24f1d64394cbb5ab07dcaa4af66c53f77f700f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.1 ([#6553](https://github.com/cloudquery/cloudquery/issues/6553)) ([392b848](https://github.com/cloudquery/cloudquery/commit/392b848b3124f9cf28f6234fdb9a43d671069879))
* **deps:** Update plugin-sdk to v1.21.0 for destinations ([#6419](https://github.com/cloudquery/cloudquery/issues/6419)) ([f3b989f](https://github.com/cloudquery/cloudquery/commit/f3b989f7cbe335481dc01ad2a56cf7eff48e01d5))
* **tests:** Fix Snowflake read test ([#6373](https://github.com/cloudquery/cloudquery/issues/6373)) ([0c334f5](https://github.com/cloudquery/cloudquery/commit/0c334f539674a901703bb8ad499adf7a4bcf438e))

## [1.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.3...plugins-destination-snowflake-v1.1.4) (2023-01-03)


### Bug Fixes

* **deps:** Update module github.com/99designs/keyring to v1.2.2 ([#6204](https://github.com/cloudquery/cloudquery/issues/6204)) ([fece7e4](https://github.com/cloudquery/cloudquery/commit/fece7e402402b5731f0e37e01bcf35ff3480fb8c))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream to v1.4.10 ([#6229](https://github.com/cloudquery/cloudquery/issues/6229)) ([c8b861c](https://github.com/cloudquery/cloudquery/commit/c8b861c2261d773861b0f4cf6d180bd12dc248d2))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/configsources to v1.1.27 ([#6230](https://github.com/cloudquery/cloudquery/issues/6230)) ([158a111](https://github.com/cloudquery/cloudquery/commit/158a111c96a6e95e505b2fa9deda36a5c856c05a))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 to v2.4.21 ([#6231](https://github.com/cloudquery/cloudquery/issues/6231)) ([9f1fce7](https://github.com/cloudquery/cloudquery/commit/9f1fce7ea9aab573c2207595168b592183d922a8))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/internal/v4a to v1.0.18 ([#6232](https://github.com/cloudquery/cloudquery/issues/6232)) ([8931a72](https://github.com/cloudquery/cloudquery/commit/8931a7285934f87844efc79ea32df4b7c5e5c6da))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding to v1.9.11 ([#6233](https://github.com/cloudquery/cloudquery/issues/6233)) ([c703dc7](https://github.com/cloudquery/cloudquery/commit/c703dc7f153cb16e517a78b365eaffcdc6eeb0d1))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/service/internal/checksum to v1.1.22 ([#6234](https://github.com/cloudquery/cloudquery/issues/6234)) ([33d9f7f](https://github.com/cloudquery/cloudquery/commit/33d9f7f9ceae7a790108339dd9cb976ab4454276))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/service/internal/presigned-url to v1.9.21 ([#6235](https://github.com/cloudquery/cloudquery/issues/6235)) ([f4a6bb8](https://github.com/cloudquery/cloudquery/commit/f4a6bb8b79ebc47138c88880a31df5e4f4135b73))
* **deps:** Update module github.com/aws/aws-sdk-go-v2/service/internal/s3shared to v1.13.21 ([#6236](https://github.com/cloudquery/cloudquery/issues/6236)) ([d18c9c6](https://github.com/cloudquery/cloudquery/commit/d18c9c699a8cfd9c3ae51a68a0cabdf0e36ca67b))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.1 ([#6214](https://github.com/cloudquery/cloudquery/issues/6214)) ([53b2415](https://github.com/cloudquery/cloudquery/commit/53b241508d7511d4b5fa74cc4262d180c1e6df66))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.17.2 ([#6260](https://github.com/cloudquery/cloudquery/issues/6260)) ([805972a](https://github.com/cloudquery/cloudquery/commit/805972aa67ce54e3358501c6b7ee5d85e5f65cac))
* **deps:** Update module github.com/snowflakedb/gosnowflake to v1.6.16 ([#6178](https://github.com/cloudquery/cloudquery/issues/6178)) ([2baacfc](https://github.com/cloudquery/cloudquery/commit/2baacfc5b38e98b6883305fc2d4e235aacd42f0f))

## [1.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.2...plugins-destination-snowflake-v1.1.3) (2022-12-31)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.0 ([#6098](https://github.com/cloudquery/cloudquery/issues/6098)) ([7bacdf3](https://github.com/cloudquery/cloudquery/commit/7bacdf3364716eab08fa1a84ae4047b42edeee7e))

## [1.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.1...plugins-destination-snowflake-v1.1.2) (2022-12-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.0 ([#6071](https://github.com/cloudquery/cloudquery/issues/6071)) ([684b525](https://github.com/cloudquery/cloudquery/commit/684b525aaa285fcae70dd87af56679c1205adebe))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.1 ([#6079](https://github.com/cloudquery/cloudquery/issues/6079)) ([650659c](https://github.com/cloudquery/cloudquery/commit/650659c3c6766df571868e2ec3a2007cb76696eb))

## [1.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.1.0...plugins-destination-snowflake-v1.1.1) (2022-12-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.14.0 ([#6025](https://github.com/cloudquery/cloudquery/issues/6025)) ([35b2cfc](https://github.com/cloudquery/cloudquery/commit/35b2cfc7fc7bcdaceb7ee674e3a17f0f5673b366))

## [1.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.7...plugins-destination-snowflake-v1.1.0) (2022-12-23)


### Features

* **destinations:** Migrate to managed batching SDK ([#5805](https://github.com/cloudquery/cloudquery/issues/5805)) ([2f130c1](https://github.com/cloudquery/cloudquery/commit/2f130c12c6e83ccd8a2d036ab5c47b55e2fb5280))

## [1.0.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.6...plugins-destination-snowflake-v1.0.7) (2022-12-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.2 ([#5583](https://github.com/cloudquery/cloudquery/issues/5583)) ([d721c4e](https://github.com/cloudquery/cloudquery/commit/d721c4e06b8a97b5373215aca0e4ed64942ac489))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.3 ([#5639](https://github.com/cloudquery/cloudquery/issues/5639)) ([6452d0e](https://github.com/cloudquery/cloudquery/commit/6452d0ed5a44abad9d7530af6e79cde6504d0c4c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.4 ([#5649](https://github.com/cloudquery/cloudquery/issues/5649)) ([b4aa889](https://github.com/cloudquery/cloudquery/commit/b4aa889e396db3b0887d1684e4bc07da6050af43))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.5 ([#5661](https://github.com/cloudquery/cloudquery/issues/5661)) ([b354b8a](https://github.com/cloudquery/cloudquery/commit/b354b8a3683fa2bc918c1002afac487427d65a5f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.6 ([#5790](https://github.com/cloudquery/cloudquery/issues/5790)) ([8e2663c](https://github.com/cloudquery/cloudquery/commit/8e2663c17c3347afd5e53f665462adc3e709c96c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.7 ([#5797](https://github.com/cloudquery/cloudquery/issues/5797)) ([15da529](https://github.com/cloudquery/cloudquery/commit/15da5294786fa2656228ca5bbc48ef1fc44e486b))

## [1.0.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.5...plugins-destination-snowflake-v1.0.6) (2022-12-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.2 ([#5497](https://github.com/cloudquery/cloudquery/issues/5497)) ([c1876cf](https://github.com/cloudquery/cloudquery/commit/c1876cf793b43d825a25fb3c9ba4996e4b09964f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.0 ([#5539](https://github.com/cloudquery/cloudquery/issues/5539)) ([fb71293](https://github.com/cloudquery/cloudquery/commit/fb71293d5cfe1b2ef32ba83d604ac3c48e662bce))
* Fix potential deadlock in Snowflake destination ([#5553](https://github.com/cloudquery/cloudquery/issues/5553)) ([ebf0eb8](https://github.com/cloudquery/cloudquery/commit/ebf0eb82a0f2829b8f4fbfdbef5db7a067e6c86e))

## [1.0.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.4...plugins-destination-snowflake-v1.0.5) (2022-12-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.1 ([#5458](https://github.com/cloudquery/cloudquery/issues/5458)) ([58b7432](https://github.com/cloudquery/cloudquery/commit/58b74321cd253c9a843c8c103f324abb93952195))
* Prevent concurrent map read & write in snowflake write function ([#5452](https://github.com/cloudquery/cloudquery/issues/5452)) ([a6a74de](https://github.com/cloudquery/cloudquery/commit/a6a74de6c69ee6b91ed2892af59904380f7d0621))

## [1.0.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.3...plugins-destination-snowflake-v1.0.4) (2022-12-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.10.0 ([#5153](https://github.com/cloudquery/cloudquery/issues/5153)) ([ea1f77e](https://github.com/cloudquery/cloudquery/commit/ea1f77e910f430287600e74cedd7d3f4ae79eb18))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.0 ([#5416](https://github.com/cloudquery/cloudquery/issues/5416)) ([2e7ca35](https://github.com/cloudquery/cloudquery/commit/2e7ca35922fdb14fd717f582aaaa9693dae2ef4c))

## [1.0.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.2...plugins-destination-snowflake-v1.0.3) (2022-11-29)


### Bug Fixes

* DeleteStale from relational tables as well ([#5143](https://github.com/cloudquery/cloudquery/issues/5143)) ([23aa159](https://github.com/cloudquery/cloudquery/commit/23aa1597a2db275df85c15a52bcd2986f19d9621))
* **deps:** Update plugin-sdk for snowflake to v1.9.0 ([#5086](https://github.com/cloudquery/cloudquery/issues/5086)) ([0a84139](https://github.com/cloudquery/cloudquery/commit/0a8413964666d1ad1f175d2df96e79d4160ce898))

## [1.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.1...plugins-destination-snowflake-v1.0.2) (2022-11-25)


### Bug Fixes

* Update Snowflake spec and docs ([#5070](https://github.com/cloudquery/cloudquery/issues/5070)) ([670342c](https://github.com/cloudquery/cloudquery/commit/670342c5413248dd95247fdc302bac9170d1c65e))

## [1.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-snowflake-v1.0.0...plugins-destination-snowflake-v1.0.1) (2022-11-24)


### Bug Fixes

* User regular runners for snowflake ([ba5482c](https://github.com/cloudquery/cloudquery/commit/ba5482c5a772527c88fd7f6afe4fcabe876803cd))

## 1.0.0 (2022-11-24)


### Features

* Add Snowflake destination plugin ([#4965](https://github.com/cloudquery/cloudquery/issues/4965)) ([9650bcb](https://github.com/cloudquery/cloudquery/commit/9650bcbebf6a27fd8dd6abde971c40367cba03b1))

## Changelog
