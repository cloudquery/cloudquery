# Changelog

All notable changes to CloudQuery will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [6.52.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.52.2...cli-v6.52.3) (2027-01-02)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to b60be12 ([#23990](https://github.com/cloudquery/cloudquery/issues/23990)) ([ef669d1](https://github.com/cloudquery/cloudquery/commit/ef669d19271fd4a8d7276b71b30b29293212b2f6))
* **deps:** Update module github.com/cenkalti/backoff/v7 to v7.1.1 ([#24008](https://github.com/cloudquery/cloudquery/issues/24008)) ([0eae3a3](https://github.com/cloudquery/cloudquery/commit/0eae3a308f1a6be49476e404a542c3675ef91057))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.4 ([#23983](https://github.com/cloudquery/cloudquery/issues/23983)) ([4e38607](https://github.com/cloudquery/cloudquery/commit/4e38607af3ab59dd14676258f308b614bafe3b5a))
* **deps:** Update module github.com/getsentry/sentry-go to v0.50.1 ([#23994](https://github.com/cloudquery/cloudquery/issues/23994)) ([7419d86](https://github.com/cloudquery/cloudquery/commit/7419d86f5706ccbf14d6052bd0309eaf9b67d389))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.10.0 ([#24013](https://github.com/cloudquery/cloudquery/issues/24013)) ([cfa4feb](https://github.com/cloudquery/cloudquery/commit/cfa4feba8af4bebc3d45d2326f4aa1430e3b596a))
* **deps:** Update module github.com/moby/moby/client to v0.6.4 ([#23997](https://github.com/cloudquery/cloudquery/issues/23997)) ([d8d014e](https://github.com/cloudquery/cloudquery/commit/d8d014ee8f08791e46bc933a5e395c1128263285))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.5.2 ([#23998](https://github.com/cloudquery/cloudquery/issues/23998)) ([0ae7fc8](https://github.com/cloudquery/cloudquery/commit/0ae7fc815acb66ac5a7c06f3fcb9b2caa1d45c9b))
* **deps:** Update module github.com/yuin/goldmark/v2 to v2.2.1 ([#24016](https://github.com/cloudquery/cloudquery/issues/24016)) ([f2c7980](https://github.com/cloudquery/cloudquery/commit/f2c7980c97682cff3536fea4d48f52ac133d3f0b))
* **deps:** Update module golang.org/x/net to v0.65.0 ([#24018](https://github.com/cloudquery/cloudquery/issues/24018)) ([d165324](https://github.com/cloudquery/cloudquery/commit/d16532435c77e0b961ce5670d128a9ad0689f324))
* **deps:** Update module golang.org/x/term to v0.49.0 ([#24019](https://github.com/cloudquery/cloudquery/issues/24019)) ([0196fe1](https://github.com/cloudquery/cloudquery/commit/0196fe13ece6a27b35f178dfc3754ce305fd5618))
* **deps:** Update opentelemetry-collector monorepo to v1.73.0 ([#24020](https://github.com/cloudquery/cloudquery/issues/24020)) ([839eafd](https://github.com/cloudquery/cloudquery/commit/839eafd8cc52525599b72af58806fce9ce726e85))

## [6.52.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.52.1...cli-v6.52.2) (2026-12-30)


### Bug Fixes

* Confine AI-assisted init file writes to the working directory ([#23939](https://github.com/cloudquery/cloudquery/issues/23939)) ([b7980ce](https://github.com/cloudquery/cloudquery/commit/b7980cea65df681d756b54d3afb99f59604287cb))
* Fix plugin publish to the Docker registry with Docker 29 ([#23964](https://github.com/cloudquery/cloudquery/issues/23964)) ([ad0752a](https://github.com/cloudquery/cloudquery/commit/ad0752a88434056b0879ac1720f9aedb9277c650))
* Limit function calls per message in AI-assisted init ([#23948](https://github.com/cloudquery/cloudquery/issues/23948)) ([d8ada87](https://github.com/cloudquery/cloudquery/commit/d8ada87b4701fb08f907a21a1b6658704505e7ed))
* Report failed destination tables as sync errors ([#23942](https://github.com/cloudquery/cloudquery/issues/23942)) ([dc01183](https://github.com/cloudquery/cloudquery/commit/dc011834c14c2e1e045590c0d2a1eb6536a516d6))
* Stop AI-assisted init after repeated refused function calls ([#23947](https://github.com/cloudquery/cloudquery/issues/23947)) ([93bd95e](https://github.com/cloudquery/cloudquery/commit/93bd95e5dfb714c8bbb411be34b94f64c9edb9c8))

## [6.52.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.52.0...cli-v6.52.1) (2026-12-21)


### Bug Fixes

* **deps:** Update module google.golang.org/grpc to v1.86.0 ([#23936](https://github.com/cloudquery/cloudquery/issues/23936)) ([befc89c](https://github.com/cloudquery/cloudquery/commit/befc89c36ec1c8d521462fcda2ebee87c801fc3b))

## [6.52.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.51.1...cli-v6.52.0) (2026-12-16)


### Features

* Exchange a one-time code for the login token ([#23819](https://github.com/cloudquery/cloudquery/issues/23819)) ([5912618](https://github.com/cloudquery/cloudquery/commit/591261877454973bcadc5ed6dca6f6c725261875))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.24.4 ([#23822](https://github.com/cloudquery/cloudquery/issues/23822)) ([e1b7452](https://github.com/cloudquery/cloudquery/commit/e1b7452faaeec94631b600056bd209ef82638880))
* **deps:** Update github.com/cloudquery/jsonschema digest to 3835a01 ([#23803](https://github.com/cloudquery/cloudquery/issues/23803)) ([f338333](https://github.com/cloudquery/cloudquery/commit/f338333cd47ca7384020827c3f91fbbdf7ff1ba8))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.9.0 ([#23789](https://github.com/cloudquery/cloudquery/issues/23789)) ([49c5dd6](https://github.com/cloudquery/cloudquery/commit/49c5dd6bb80af2cbb871025038e564387e2c5411))
* **deps:** Update module github.com/cenkalti/backoff/v7 to v7.0.3 ([#23829](https://github.com/cloudquery/cloudquery/issues/23829)) ([fb40515](https://github.com/cloudquery/cloudquery/commit/fb40515c18d179eaf90bdb9ba3b83a4422b0ad3a))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.14 ([#23870](https://github.com/cloudquery/cloudquery/issues/23870)) ([fa9aae3](https://github.com/cloudquery/cloudquery/commit/fa9aae3171f1184f37d54b0e51b809bc869604e1))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.29.2 ([#23796](https://github.com/cloudquery/cloudquery/issues/23796)) ([d5f9114](https://github.com/cloudquery/cloudquery/commit/d5f91143a73b03c48183c5b3cb61a667ffb30cda))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.2 ([#23798](https://github.com/cloudquery/cloudquery/issues/23798)) ([190260b](https://github.com/cloudquery/cloudquery/commit/190260bb1916dc79a70ec1f31d349ce7027f223c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.3 ([#23913](https://github.com/cloudquery/cloudquery/issues/23913)) ([28af077](https://github.com/cloudquery/cloudquery/commit/28af077c03e47a776562c90876390deac2f5b56e))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.9.3 ([#23851](https://github.com/cloudquery/cloudquery/issues/23851)) ([bbb9410](https://github.com/cloudquery/cloudquery/commit/bbb9410c275647f1faca220f96b12ab19a1c4eab))
* **deps:** Update module github.com/moby/moby/client to v0.6.3 ([#23833](https://github.com/cloudquery/cloudquery/issues/23833)) ([cddeb17](https://github.com/cloudquery/cloudquery/commit/cddeb172fc5c1ceedbccd8a911adf317c214ec3d))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.5.1 ([#23855](https://github.com/cloudquery/cloudquery/issues/23855)) ([7cc8b7a](https://github.com/cloudquery/cloudquery/commit/7cc8b7a0d88ccad64a3071c877829e76d7c078a0))
* **deps:** Update module github.com/yuin/goldmark/v2 to v2.1.16 ([#23836](https://github.com/cloudquery/cloudquery/issues/23836)) ([a6abd91](https://github.com/cloudquery/cloudquery/commit/a6abd913fdd1dbfcf578edc92f975ce6c633008d))
* **deps:** Update module go.opentelemetry.io/collector/config/confighttp to v1 ([#23868](https://github.com/cloudquery/cloudquery/issues/23868)) ([70ce046](https://github.com/cloudquery/cloudquery/commit/70ce04687cf10c6ebaecff0d1e7080f5a81030a6))
* **deps:** Update module golang.org/x/net to v0.63.0 ([#23859](https://github.com/cloudquery/cloudquery/issues/23859)) ([c559ad7](https://github.com/cloudquery/cloudquery/commit/c559ad7f1275f85aa5c7e0170549a8bf360f88fe))
* **deps:** Update opentelemetry-collector monorepo ([#23861](https://github.com/cloudquery/cloudquery/issues/23861)) ([2e5f5c0](https://github.com/cloudquery/cloudquery/commit/2e5f5c0d23b31db3be82d2a40e98ff2335dfca0a))
* Refuse a platform login token whose API host is not trusted ([#23820](https://github.com/cloudquery/cloudquery/issues/23820)) ([439765e](https://github.com/cloudquery/cloudquery/commit/439765e27dd8e6c4de52753e0c7adfc8d878a29e))
* Reject an empty token in the CLI login callback ([#23794](https://github.com/cloudquery/cloudquery/issues/23794)) ([a8bd4d9](https://github.com/cloudquery/cloudquery/commit/a8bd4d999f53dcf677bb8ceb908fe9183797b275))

## [6.51.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.51.0...cli-v6.51.1) (2026-11-16)


### Bug Fixes

* Apply hardening notes from the monorepo security audit ([#23748](https://github.com/cloudquery/cloudquery/issues/23748)) ([2d26af2](https://github.com/cloudquery/cloudquery/commit/2d26af257e85b46447b1da7fd0e58bca3128aef5))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.29.1 ([#23762](https://github.com/cloudquery/cloudquery/issues/23762)) ([2c5d4a3](https://github.com/cloudquery/cloudquery/commit/2c5d4a3bf8caee96f2ea25aec783798ec63e5b72))
* Skip delete-stale for tables with failed writes in syncs without state checkpoints ([#23756](https://github.com/cloudquery/cloudquery/issues/23756)) ([b9472a9](https://github.com/cloudquery/cloudquery/commit/b9472a98f427734cfb9751695f455e24a66490d1))

## [6.51.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.50.0...cli-v6.51.0) (2026-11-13)


### Features

* Track upgrade check in telemetry ([#23726](https://github.com/cloudquery/cloudquery/issues/23726)) ([82993c2](https://github.com/cloudquery/cloudquery/commit/82993c2fa8173d9620c30c8b2cb6e49a27c5f714))


### Bug Fixes

* Bind the login callback server to loopback and require a state value ([#23724](https://github.com/cloudquery/cloudquery/issues/23724)) ([f5be686](https://github.com/cloudquery/cloudquery/commit/f5be6868132311b3dc2cc42be3ef8aa4cd7ae30c))
* **deps:** Fix open Dependabot alerts in the CLI and Python plugins ([#23710](https://github.com/cloudquery/cloudquery/issues/23710)) ([7837903](https://github.com/cloudquery/cloudquery/commit/783790341d37f6031f837f0cb1abdec1cbe1e13f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.29.0 ([#23718](https://github.com/cloudquery/cloudquery/issues/23718)) ([dd2f918](https://github.com/cloudquery/cloudquery/commit/dd2f91852100fded272033af185c27e53e6524d0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.0 ([#23719](https://github.com/cloudquery/cloudquery/issues/23719)) ([d952904](https://github.com/cloudquery/cloudquery/commit/d95290441b4195038468a74128c5ea01d0c8ae98))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.1 ([#23725](https://github.com/cloudquery/cloudquery/issues/23725)) ([c90bb25](https://github.com/cloudquery/cloudquery/commit/c90bb25d6f4147365685e80c27a3699488174a6b))
* **deps:** Update module google.golang.org/grpc to v1.85.0 ([#23736](https://github.com/cloudquery/cloudquery/issues/23736)) ([bc56dc1](https://github.com/cloudquery/cloudquery/commit/bc56dc15d65c5cb5672c1fadf90619b3766dc7b2))
* **deps:** Update opentelemetry-collector monorepo ([#23696](https://github.com/cloudquery/cloudquery/issues/23696)) ([14b69f6](https://github.com/cloudquery/cloudquery/commit/14b69f673f52824ea09a87625b87fc46d13d3092))
* Restrict CLI login success redirects to trusted hosts ([#23649](https://github.com/cloudquery/cloudquery/issues/23649)) ([5cc907b](https://github.com/cloudquery/cloudquery/commit/5cc907b34d8517a071cf1c45fe2caca14a79f478))
* Validate CLI login redirect origin with a redirect guard ([#23723](https://github.com/cloudquery/cloudquery/issues/23723)) ([f0f5989](https://github.com/cloudquery/cloudquery/commit/f0f5989965cd205c18ab750095e5280009420997))
* Validate platform destination plugin version format in the CLI ([#23743](https://github.com/cloudquery/cloudquery/issues/23743)) ([24f531e](https://github.com/cloudquery/cloudquery/commit/24f531e8966cff026ab230734fe8252dc3dda7e7))

## [6.50.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.49.2...cli-v6.50.0) (2026-11-02)


### Features

* Drop support for source plugins on protocol v1 and v2 ([#23654](https://github.com/cloudquery/cloudquery/issues/23654)) ([2739b66](https://github.com/cloudquery/cloudquery/commit/2739b66301f32613528b0e23dd1326fbde9abef2))
* Remove legacy sync summary analytics client ([#23653](https://github.com/cloudquery/cloudquery/issues/23653)) ([d21b5f6](https://github.com/cloudquery/cloudquery/commit/d21b5f68727a53bee8ae552368370247b3af8c93))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.24.3 ([#23668](https://github.com/cloudquery/cloudquery/issues/23668)) ([bc42892](https://github.com/cloudquery/cloudquery/commit/bc42892a605ef4bb50cce64185887b2c016dbeba))
* **deps:** Update module github.com/cenkalti/backoff/v7 to v7.0.2 ([#23674](https://github.com/cloudquery/cloudquery/issues/23674)) ([92218f0](https://github.com/cloudquery/cloudquery/commit/92218f0f478e0cc7200981905af58fc8cfd454c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.1 ([#23622](https://github.com/cloudquery/cloudquery/issues/23622)) ([2427faa](https://github.com/cloudquery/cloudquery/commit/2427faa717b7c5bc291e205de401d5f04dfc68d1))
* **deps:** Update module github.com/getsentry/sentry-go to v0.50.0 ([#23691](https://github.com/cloudquery/cloudquery/issues/23691)) ([449eb75](https://github.com/cloudquery/cloudquery/commit/449eb75560e99431b565fc78e413a662cf963088))
* **deps:** Update module github.com/pb33f/ordered-map/v2 to v2.3.2 ([#23676](https://github.com/cloudquery/cloudquery/issues/23676)) ([62e3584](https://github.com/cloudquery/cloudquery/commit/62e3584c4c84857e558f2227eb276f1e3c9aaed3))
* **deps:** Update module github.com/yuin/goldmark/v2 to v2.1.8 ([#23679](https://github.com/cloudquery/cloudquery/issues/23679)) ([25e00ee](https://github.com/cloudquery/cloudquery/commit/25e00ee5bf3e92e08941b900b769b687cc77305b))
* **deps:** Update opentelemetry-go monorepo ([#23697](https://github.com/cloudquery/cloudquery/issues/23697)) ([682ee5b](https://github.com/cloudquery/cloudquery/commit/682ee5b4e65046c4899a7bd62e008cf6bc160d72))
* Move from github.com/docker/docker to github.com/moby/moby client modules ([#23647](https://github.com/cloudquery/cloudquery/issues/23647)) ([0afa5d6](https://github.com/cloudquery/cloudquery/commit/0afa5d6f81ce5dd303f5c17ac989025aca562da3))

## [6.49.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.49.1...cli-v6.49.2) (2026-10-22)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to f0251eb ([#23598](https://github.com/cloudquery/cloudquery/issues/23598)) ([94a6e34](https://github.com/cloudquery/cloudquery/commit/94a6e3436577fd2d855f6f89fe60c4f7ce2ee67c))
* **deps:** Update module golang.org/x/net to v0.61.0 ([#23599](https://github.com/cloudquery/cloudquery/issues/23599)) ([3e8c16f](https://github.com/cloudquery/cloudquery/commit/3e8c16f150e4371f8d108fdfef9b36533c91af2c))

## [6.49.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.49.0...cli-v6.49.1) (2026-10-21)


### Bug Fixes

* **deps:** Update go module directive to v1.27.3 ([#23580](https://github.com/cloudquery/cloudquery/issues/23580)) ([9d1c1b3](https://github.com/cloudquery/cloudquery/commit/9d1c1b37650263b7081296a5a5a0a77fbf8abf93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.0 ([#23567](https://github.com/cloudquery/cloudquery/issues/23567)) ([e42450d](https://github.com/cloudquery/cloudquery/commit/e42450d1d35ee7d5c15af590ee7189088a2bb0e7))

## [6.49.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.48.0...cli-v6.49.0) (2026-10-19)


### Features

* Persist source state only after destinations commit the synced records ([#23546](https://github.com/cloudquery/cloudquery/issues/23546)) ([1ad79a6](https://github.com/cloudquery/cloudquery/commit/1ad79a690a0e4ac01d5afdbf9f6806793af76b63))


### Bug Fixes

* Apply transformer table name changes with --no-migrate ([#23550](https://github.com/cloudquery/cloudquery/issues/23550)) ([dbd349e](https://github.com/cloudquery/cloudquery/commit/dbd349e1a905d9ce2f56f9047cb7530cf26f8301))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.28.2 ([#23551](https://github.com/cloudquery/cloudquery/issues/23551)) ([c44b66d](https://github.com/cloudquery/cloudquery/commit/c44b66de1727a38e5033a2f851e32af01ba19e3a))
* Fix nil pointer dereference in getDockerToken on request creation failure ([#23276](https://github.com/cloudquery/cloudquery/issues/23276)) ([5b4f2ee](https://github.com/cloudquery/cloudquery/commit/5b4f2ee40e3eca886571fb742c46f32188c1a870))
* Run delete-stale on every overwrite-delete-stale destination ([#23548](https://github.com/cloudquery/cloudquery/issues/23548)) ([ab7923a](https://github.com/cloudquery/cloudquery/commit/ab7923abdf6142070d39e080fd0ef14abe21f23b))

## [6.48.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.47.0...cli-v6.48.0) (2026-10-12)


### Features

* Make `--source` optional in `upgrade check` when the configuration has one source ([#23539](https://github.com/cloudquery/cloudquery/issues/23539)) ([910a929](https://github.com/cloudquery/cloudquery/commit/910a929257309e4482cccd4bdb332b6fa6633937))

## [6.47.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.46.1...cli-v6.47.0) (2026-10-09)


### Features

* Report additive file schema changes and short Parquet types in upgrade check ([#23506](https://github.com/cloudquery/cloudquery/issues/23506)) ([b84d718](https://github.com/cloudquery/cloudquery/commit/b84d718a41478b5236fbc898ba5d88b59eafb8b8))

## [6.46.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.46.0...cli-v6.46.1) (2026-10-09)


### Bug Fixes

* Show breaking changes first and give correct advice for removed tables in `upgrade check` ([#23504](https://github.com/cloudquery/cloudquery/issues/23504)) ([c134de7](https://github.com/cloudquery/cloudquery/commit/c134de72690c236ea7f610a1b0ef6fb8c9918bb4))

## [6.46.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.45.1...cli-v6.46.0) (2026-10-09)


### Features

* Support local, gRPC and Docker sources in `upgrade check` ([#23497](https://github.com/cloudquery/cloudquery/issues/23497)) ([a45a119](https://github.com/cloudquery/cloudquery/commit/a45a11980e480fcabdcbb501413c7f31149094cd))

## [6.45.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.45.0...cli-v6.45.1) (2026-10-08)


### Bug Fixes

* Fall back to architecture specific path for missing local plugin path ([#23495](https://github.com/cloudquery/cloudquery/issues/23495)) ([5b261c6](https://github.com/cloudquery/cloudquery/commit/5b261c63c3e5bef1380106684acde72544491792))

## [6.45.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.44.0...cli-v6.45.0) (2026-10-08)


### Features

* Recommend `cloudquery upgrade check` when a source is a major version behind ([#23490](https://github.com/cloudquery/cloudquery/issues/23490)) ([88454f5](https://github.com/cloudquery/cloudquery/commit/88454f5d963cf2530dae71d0e0fc4c26d477e7e9))

## [6.44.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.43.0...cli-v6.44.0) (2026-10-08)


### Features

* Add `cloudquery upgrade check` command ([#23459](https://github.com/cloudquery/cloudquery/issues/23459)) ([f5d3d93](https://github.com/cloudquery/cloudquery/commit/f5d3d93589491ba5b1f2add6bece14e221e5f217))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.24.2 ([#23418](https://github.com/cloudquery/cloudquery/issues/23418)) ([8243d06](https://github.com/cloudquery/cloudquery/commit/8243d06da9217c1311c036d009efa358ffc71d85))
* **deps:** Update go module directive to v1.27.1 ([#23402](https://github.com/cloudquery/cloudquery/issues/23402)) ([9e24c06](https://github.com/cloudquery/cloudquery/commit/9e24c066c451a1e3ae0576a45c9447e938909e19))
* **deps:** Update golang.org/x/exp digest to 85c1c22 ([#23416](https://github.com/cloudquery/cloudquery/issues/23416)) ([e61961a](https://github.com/cloudquery/cloudquery/commit/e61961afe221a704e3adf6e023bd37a80408826c))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.8.0 ([#23409](https://github.com/cloudquery/cloudquery/issues/23409)) ([825ffd6](https://github.com/cloudquery/cloudquery/commit/825ffd66b700680e65d8119853b2b70072187ee7))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.13 ([#23387](https://github.com/cloudquery/cloudquery/issues/23387)) ([1adca2e](https://github.com/cloudquery/cloudquery/commit/1adca2e92bb99c7c6498a94709c4602462143ae7))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.22 ([#23394](https://github.com/cloudquery/cloudquery/issues/23394)) ([59cd151](https://github.com/cloudquery/cloudquery/commit/59cd1512d299692a11ad59924aac944ae027981d))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.23 ([#23413](https://github.com/cloudquery/cloudquery/issues/23413)) ([8a09015](https://github.com/cloudquery/cloudquery/commit/8a09015410f0b6a3aa300dba3ddfa0bf0fb7b609))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.24 ([#23484](https://github.com/cloudquery/cloudquery/issues/23484)) ([3e65dc5](https://github.com/cloudquery/cloudquery/commit/3e65dc55d6c7ea36fb52f473a351b324eab484fc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.4 ([#23389](https://github.com/cloudquery/cloudquery/issues/23389)) ([c7dc863](https://github.com/cloudquery/cloudquery/commit/c7dc86388bdc63e5eb663fdd36d70e8f99226d0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.6 ([#23414](https://github.com/cloudquery/cloudquery/issues/23414)) ([21c5ffe](https://github.com/cloudquery/cloudquery/commit/21c5ffe0dc57ed3bb7edd97026622b3068a151b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.97.0 ([#23485](https://github.com/cloudquery/cloudquery/issues/23485)) ([8684fe0](https://github.com/cloudquery/cloudquery/commit/8684fe076608257d1870ab12a0881f4998e6a7c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.98.0 ([#23486](https://github.com/cloudquery/cloudquery/issues/23486)) ([0787ffa](https://github.com/cloudquery/cloudquery/commit/0787ffa4957b19d8291212dc97ac4f1e8de8251b))
* **deps:** Update module github.com/getsentry/sentry-go to v0.49.0 ([#23440](https://github.com/cloudquery/cloudquery/issues/23440)) ([ee52a51](https://github.com/cloudquery/cloudquery/commit/ee52a5195f08b6a6cd97d69fc4e12536849fde78))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.3.1 ([#23444](https://github.com/cloudquery/cloudquery/issues/23444)) ([e478758](https://github.com/cloudquery/cloudquery/commit/e4787586c7b54ab0991961108af5fed37b698d9b))
* **deps:** Update module github.com/yuin/goldmark to v1.8.6 ([#23433](https://github.com/cloudquery/cloudquery/issues/23433)) ([e70f509](https://github.com/cloudquery/cloudquery/commit/e70f509d7c8f9257c783932dbeef4f3f9688edd7))
* **deps:** Update module github.com/yuin/goldmark to v2 ([#23456](https://github.com/cloudquery/cloudquery/issues/23456)) ([160be4c](https://github.com/cloudquery/cloudquery/commit/160be4c4dd7a5f6d9ce0d7a469f77eec17ca0973))
* **deps:** Update module golang.org/x/net to v0.59.0 ([#23447](https://github.com/cloudquery/cloudquery/issues/23447)) ([414e506](https://github.com/cloudquery/cloudquery/commit/414e5069d15a5b68b93486b37b25f443bdec5e47))
* **deps:** Update module golang.org/x/term to v0.46.0 ([#23449](https://github.com/cloudquery/cloudquery/issues/23449)) ([f90b16a](https://github.com/cloudquery/cloudquery/commit/f90b16a3d0d8480d2fd30fbc96e006ad890b9b1f))
* **deps:** Update module google.golang.org/grpc to v1.84.0 ([#23407](https://github.com/cloudquery/cloudquery/issues/23407)) ([e119c35](https://github.com/cloudquery/cloudquery/commit/e119c35f4186fabb72485623bc25c3fb81c895cb))
* **deps:** Update opentelemetry-collector monorepo ([#23450](https://github.com/cloudquery/cloudquery/issues/23450)) ([cde119a](https://github.com/cloudquery/cloudquery/commit/cde119af176a0bcad0de9fe31847a0ac40e32b0f))
* **deps:** Update opentelemetry-go monorepo to v0.22.0 ([#23451](https://github.com/cloudquery/cloudquery/issues/23451)) ([d709f64](https://github.com/cloudquery/cloudquery/commit/d709f6459ce4b401c96b814045d4ecff7c818df1))


### Performance Improvements

* **parser:** eliminate regexps ([160be4c](https://github.com/cloudquery/cloudquery/commit/160be4c4dd7a5f6d9ce0d7a469f77eec17ca0973))

## [6.43.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.42.3...cli-v6.43.0) (2026-09-22)


### Features

* Attach hashed cloud account ids to sync_run_completed ([#23361](https://github.com/cloudquery/cloudquery/issues/23361)) ([1568ed7](https://github.com/cloudquery/cloudquery/commit/1568ed7ef3c32b6b9361912da3714cc4845e2fff))
* Evaluate LaunchDarkly flags from the CLI ([#23360](https://github.com/cloudquery/cloudquery/issues/23360)) ([c4b64a8](https://github.com/cloudquery/cloudquery/commit/c4b64a8424124cecab367de66e1974e9f39b69e3))

## [6.42.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.42.2...cli-v6.42.3) (2026-09-15)


### Bug Fixes

* **deps:** Update go module directive to v1.26.6 ([#23344](https://github.com/cloudquery/cloudquery/issues/23344)) ([bfc2d40](https://github.com/cloudquery/cloudquery/commit/bfc2d406c5a6806479ca5b2313977324bdcd7c70))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.21 ([#23343](https://github.com/cloudquery/cloudquery/issues/23343)) ([6dd430e](https://github.com/cloudquery/cloudquery/commit/6dd430ed8a02c06992775b5c5dc1ee5805e2df32))
* **deps:** Update module google.golang.org/grpc to v1.83.2 ([#23346](https://github.com/cloudquery/cloudquery/issues/23346)) ([86fb163](https://github.com/cloudquery/cloudquery/commit/86fb16319677fa7209e09f098d47b7f7b5075268))
* Return an error instead of panicking when plugin publish has no plugin name ([#23359](https://github.com/cloudquery/cloudquery/issues/23359)) ([8a62778](https://github.com/cloudquery/cloudquery/commit/8a62778d053933015383c45d20535244df82d372))
* Skip outdated-version check for plugin paths that are not org/name ([#23341](https://github.com/cloudquery/cloudquery/issues/23341)) ([ae74c60](https://github.com/cloudquery/cloudquery/commit/ae74c60864587acf4b30753376611a963ee9daab))

## [6.42.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.42.1...cli-v6.42.2) (2026-09-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.20 ([#23337](https://github.com/cloudquery/cloudquery/issues/23337)) ([c5f8420](https://github.com/cloudquery/cloudquery/commit/c5f842012726fa30f1aeb70fa22e5c52b8e336eb))

## [6.42.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.42.0...cli-v6.42.1) (2026-09-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.19 ([#23333](https://github.com/cloudquery/cloudquery/issues/23333)) ([5df8b4e](https://github.com/cloudquery/cloudquery/commit/5df8b4edbc99a8d652283fe6323a4d0a82b47771))

## [6.42.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.41.2...cli-v6.42.0) (2026-09-02)


### Features

* Accept a platform token from the CLI browser login ([#23259](https://github.com/cloudquery/cloudquery/issues/23259)) ([74a1f0d](https://github.com/cloudquery/cloudquery/commit/74a1f0d13288cd12b00eaf541066161b45d15add))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to e88cd73 ([#23298](https://github.com/cloudquery/cloudquery/issues/23298)) ([939a30f](https://github.com/cloudquery/cloudquery/commit/939a30f3c59426abe9686e5ab82da50d13d30c48))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.18 ([#23329](https://github.com/cloudquery/cloudquery/issues/23329)) ([7c15359](https://github.com/cloudquery/cloudquery/commit/7c15359c74cecef3a26e1ba415f2467adc2304ee))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.3 ([#23330](https://github.com/cloudquery/cloudquery/issues/23330)) ([2502476](https://github.com/cloudquery/cloudquery/commit/2502476eb0933484ce7acb933b3b3c31b2ad4dea))
* **deps:** Update module github.com/santhosh-tekuri/jsonschema/v6 to v6.0.3 ([#23309](https://github.com/cloudquery/cloudquery/issues/23309)) ([f61696a](https://github.com/cloudquery/cloudquery/commit/f61696af8bc7fc06d411670fd5bee8311a882c16))
* **deps:** Update module github.com/yuin/goldmark to v1.8.5 ([#23310](https://github.com/cloudquery/cloudquery/issues/23310)) ([5ebf80a](https://github.com/cloudquery/cloudquery/commit/5ebf80a9354dccb8358c5686af20633ed0ac2219))
* **deps:** Update module golang.org/x/net to v0.58.0 ([#23323](https://github.com/cloudquery/cloudquery/issues/23323)) ([08779a8](https://github.com/cloudquery/cloudquery/commit/08779a8720a1b16490bfa023cd5cb36fe56ee886))

## [6.41.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.41.1...cli-v6.41.2) (2026-08-31)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.16 ([#23245](https://github.com/cloudquery/cloudquery/issues/23245)) ([5624401](https://github.com/cloudquery/cloudquery/commit/562440186ab60874b0d0a4471ceeea66e3a9b1f2))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.17 ([#23275](https://github.com/cloudquery/cloudquery/issues/23275)) ([1591dd6](https://github.com/cloudquery/cloudquery/commit/1591dd6f58527db5f578fbb60b2fe55b91fd8feb))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.2 ([#23277](https://github.com/cloudquery/cloudquery/issues/23277)) ([d15a83d](https://github.com/cloudquery/cloudquery/commit/d15a83ddc3c2e8af081afa2745f1a54a9cec62ab))
* **deps:** Update module google.golang.org/grpc to v1.83.0 ([#23234](https://github.com/cloudquery/cloudquery/issues/23234)) ([50bd4c7](https://github.com/cloudquery/cloudquery/commit/50bd4c7644ac5676044018420c21fbbe240c8094))
* **deps:** Update module google.golang.org/grpc to v1.83.1 ([#23288](https://github.com/cloudquery/cloudquery/issues/23288)) ([d0ada1d](https://github.com/cloudquery/cloudquery/commit/d0ada1df1ebc5b4af8f528cde0623b2686df776b))
* **deps:** Update module google.golang.org/protobuf to v1.36.12 ([#23270](https://github.com/cloudquery/cloudquery/issues/23270)) ([269a558](https://github.com/cloudquery/cloudquery/commit/269a558248e34fbf29743bab2e3a3340b14e7f06))
* **deps:** Update opentelemetry-collector monorepo ([#23292](https://github.com/cloudquery/cloudquery/issues/23292)) ([49677fd](https://github.com/cloudquery/cloudquery/commit/49677fd9a5b765bd34f80f74a0028c171fb772a6))
* **deps:** Update opentelemetry-go monorepo ([#23293](https://github.com/cloudquery/cloudquery/issues/23293)) ([9beb3ea](https://github.com/cloudquery/cloudquery/commit/9beb3ea1303890b577aa6338b6f253e25372a7d6))

## [6.41.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.41.0...cli-v6.41.1) (2026-08-06)


### Bug Fixes

* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23114](https://github.com/cloudquery/cloudquery/issues/23114)) ([75a37bb](https://github.com/cloudquery/cloudquery/commit/75a37bb413b200f39e8f58a638b84996ecc57092))
* **deps:** Update go module directive to v1.26.5 ([#23182](https://github.com/cloudquery/cloudquery/issues/23182)) ([e8bc921](https://github.com/cloudquery/cloudquery/commit/e8bc9211beeec85bf5e76ab673968377a74f0cab))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.7.0 ([#23163](https://github.com/cloudquery/cloudquery/issues/23163)) ([7df4831](https://github.com/cloudquery/cloudquery/commit/7df4831f6f83607541b187dd2bb40ad366465897))
* **deps:** Update module github.com/cenkalti/backoff/v6 to v7 ([#23226](https://github.com/cloudquery/cloudquery/issues/23226)) ([86b2c2f](https://github.com/cloudquery/cloudquery/commit/86b2c2fb1b37ed9f7a53cd8a3879a7ec1708e23a))
* **deps:** Update module github.com/getsentry/sentry-go to v0.48.0 ([#23206](https://github.com/cloudquery/cloudquery/issues/23206)) ([8ba4bd7](https://github.com/cloudquery/cloudquery/commit/8ba4bd7705d44715e409e68bec1d76eb629b427d))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.8.3 ([#23186](https://github.com/cloudquery/cloudquery/issues/23186)) ([8a8711e](https://github.com/cloudquery/cloudquery/commit/8a8711ef692f0ef6fe00429e78ee73d221132bf9))
* **deps:** Update module github.com/yuin/goldmark to v1.8.4 ([#23188](https://github.com/cloudquery/cloudquery/issues/23188)) ([aa9ddba](https://github.com/cloudquery/cloudquery/commit/aa9ddba68b248ce8004e08775647823362110981))
* **deps:** Update module golang.org/x/net to v0.57.0 ([#23211](https://github.com/cloudquery/cloudquery/issues/23211)) ([a9514de](https://github.com/cloudquery/cloudquery/commit/a9514ded303a350f17cfc941f0133f5e6fe57b75))
* **deps:** Update module google.golang.org/grpc to v1.82.0 ([#23110](https://github.com/cloudquery/cloudquery/issues/23110)) ([5e4d3e5](https://github.com/cloudquery/cloudquery/commit/5e4d3e58d0566d48aac121335315cb3d0f90e556))
* **deps:** Update module google.golang.org/grpc to v1.82.1 ([#23133](https://github.com/cloudquery/cloudquery/issues/23133)) ([83f5546](https://github.com/cloudquery/cloudquery/commit/83f55465915959be108a3364e7ae5838c038cf29))
* **deps:** Update opentelemetry-collector monorepo ([#23216](https://github.com/cloudquery/cloudquery/issues/23216)) ([44eeda1](https://github.com/cloudquery/cloudquery/commit/44eeda1478dec17cce3960be21c47015b8f3d6f2))
* disable svg in data:image urls ([aa9ddba](https://github.com/cloudquery/cloudquery/commit/aa9ddba68b248ce8004e08775647823362110981))

## [6.41.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.40.1...cli-v6.41.0) (2026-07-10)


### Features

* Scaffold platform sync specs from the platform's recommended source config ([#23101](https://github.com/cloudquery/cloudquery/issues/23101)) ([5372f29](https://github.com/cloudquery/cloudquery/commit/5372f29a08052ba4fe96bdfa502611e91dc35958))


### Bug Fixes

* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23069](https://github.com/cloudquery/cloudquery/issues/23069)) ([4f3b70b](https://github.com/cloudquery/cloudquery/commit/4f3b70b3324698820baf74f4f7060762699e8fa3))

## [6.40.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.40.0...cli-v6.40.1) (2026-07-10)


### Bug Fixes

* Restrict init source picker to platform-supported sources ([#23064](https://github.com/cloudquery/cloudquery/issues/23064)) ([62d6d18](https://github.com/cloudquery/cloudquery/commit/62d6d18c6b49eef0bb62632af665cba63f3dacf4))
* Skip sync_run_completed analytics event for platform-only syncs ([#23066](https://github.com/cloudquery/cloudquery/issues/23066)) ([5828ef7](https://github.com/cloudquery/cloudquery/commit/5828ef7d0dad7f06e108a1aedff6ff4b30c46a3e))

## [6.40.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.39.0...cli-v6.40.0) (2026-07-06)


### Features

* Guard env-credential overrides — warn on mismatch, fail init on a rejected platform token ([#23058](https://github.com/cloudquery/cloudquery/issues/23058)) ([199b992](https://github.com/cloudquery/cloudquery/commit/199b9922c8314e0dd470a278e60f7d62ffa20b44))


### Bug Fixes

* Use platform recommended tables in init-generated configs ([#23056](https://github.com/cloudquery/cloudquery/issues/23056)) ([35f399f](https://github.com/cloudquery/cloudquery/commit/35f399f3a58095800fad98a70692629e9577ec8d))

## [6.39.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.38.0...cli-v6.39.0) (2026-07-06)


### Features

* Pin platform plugin versions in init and validate-config ([#23045](https://github.com/cloudquery/cloudquery/issues/23045)) ([acd54da](https://github.com/cloudquery/cloudquery/commit/acd54da704834313e8ca75e3d18a59a6b1c489e0))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.24.1 ([#23017](https://github.com/cloudquery/cloudquery/issues/23017)) ([c36126e](https://github.com/cloudquery/cloudquery/commit/c36126ec4b5efeb60acd0784f78e9d2cfe9fe2eb))
* **deps:** Update github.com/cloudquery/jsonschema digest to 45e7e20 ([#23047](https://github.com/cloudquery/cloudquery/issues/23047)) ([0eebce9](https://github.com/cloudquery/cloudquery/commit/0eebce9592d70f52dbb8daaf73ba4c4d71a02906))
* **deps:** Update golang.org/x/exp digest to c48552f ([#23008](https://github.com/cloudquery/cloudquery/issues/23008)) ([a236ecf](https://github.com/cloudquery/cloudquery/commit/a236ecfc64f5d8e448aebb0ff7ec15810b533207))
* **deps:** Update module github.com/cenkalti/backoff/v5 to v6 ([#23043](https://github.com/cloudquery/cloudquery/issues/23043)) ([14fcaf7](https://github.com/cloudquery/cloudquery/commit/14fcaf7cd46a2d84b1af218262f304f20540eeb4))
* **deps:** Update module github.com/getsentry/sentry-go to v0.47.0 ([#23027](https://github.com/cloudquery/cloudquery/issues/23027)) ([855fb4e](https://github.com/cloudquery/cloudquery/commit/855fb4e56f5fb9ab7f69ccffa40a02fb89bfc2f1))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.8.1 ([#23030](https://github.com/cloudquery/cloudquery/issues/23030)) ([c7ca3ae](https://github.com/cloudquery/cloudquery/commit/c7ca3ae991edfc6a83be0e8c4ad40266b8de75de))
* **deps:** Update module golang.org/x/net to v0.56.0 ([#23033](https://github.com/cloudquery/cloudquery/issues/23033)) ([43c367a](https://github.com/cloudquery/cloudquery/commit/43c367a645b5e26781b06039a0780cffb40bb2cd))
* **deps:** Update opentelemetry-collector monorepo ([#23036](https://github.com/cloudquery/cloudquery/issues/23036)) ([b200865](https://github.com/cloudquery/cloudquery/commit/b200865dac908af13861ba4e6992b0428b3573ad))
* **deps:** Update opentelemetry-go monorepo ([#23037](https://github.com/cloudquery/cloudquery/issues/23037)) ([046dcd6](https://github.com/cloudquery/cloudquery/commit/046dcd67c7ff188d7fac19f87be2869a0bf9f689))

## [6.38.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.37.0...cli-v6.38.0) (2026-06-30)


### Features

* Headless platform-destination sync via cqpd_ token (no cloudquery login) ([#22992](https://github.com/cloudquery/cloudquery/issues/22992)) ([4f55c23](https://github.com/cloudquery/cloudquery/commit/4f55c23366145cb8add79f40567025035516036d))


### Bug Fixes

* **deps:** Update go module directive to v1.26.4 ([#22996](https://github.com/cloudquery/cloudquery/issues/22996)) ([4c6a6b1](https://github.com/cloudquery/cloudquery/commit/4c6a6b19b9c85ea3f69276a77b9213d76bf744c5))

## [6.37.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.36.1...cli-v6.37.0) (2026-06-25)


### Features

* Sync directly to CloudQuery Platform from the CLI ([#22945](https://github.com/cloudquery/cloudquery/issues/22945)) ([c3cefb4](https://github.com/cloudquery/cloudquery/commit/c3cefb45355abe091f329afb51c3276593208b37))


### Bug Fixes

* Consistent multi-tenant platform-destination resolution (+ hint on ambiguity) ([#22991](https://github.com/cloudquery/cloudquery/issues/22991)) ([9157b03](https://github.com/cloudquery/cloudquery/commit/9157b034f352a5c6bbb5e09ee0daa9be3b5ef246))
* **deps:** Update go module directive to v1.26.3 ([#22869](https://github.com/cloudquery/cloudquery/issues/22869)) ([ce8d270](https://github.com/cloudquery/cloudquery/commit/ce8d270429e6503b849910035b761effcdbe62ab))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.10 ([#22942](https://github.com/cloudquery/cloudquery/issues/22942)) ([24ebdf1](https://github.com/cloudquery/cloudquery/commit/24ebdf1a151787da2e2851ee6a6b9ae98d319b52))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.11 ([#22989](https://github.com/cloudquery/cloudquery/issues/22989)) ([251a571](https://github.com/cloudquery/cloudquery/commit/251a5710829323aeb9edd952be2c37f471a25b80))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.12 ([#22990](https://github.com/cloudquery/cloudquery/issues/22990)) ([a0e78dd](https://github.com/cloudquery/cloudquery/commit/a0e78dddce9982565d4f38e0eb221ea7822c5edd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.3 ([#22946](https://github.com/cloudquery/cloudquery/issues/22946)) ([b9aac1f](https://github.com/cloudquery/cloudquery/commit/b9aac1f3ab9eb846bb165aa2978be314ee6b8eaf))

## [6.36.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.36.0...cli-v6.36.1) (2026-06-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.2 ([#22836](https://github.com/cloudquery/cloudquery/issues/22836)) ([86c88b9](https://github.com/cloudquery/cloudquery/commit/86c88b9ce6a26cc85e4503c7507c24c5b22581e3))
* **deps:** Update module github.com/getsentry/sentry-go to v0.46.2 ([#22882](https://github.com/cloudquery/cloudquery/issues/22882)) ([33e7ebf](https://github.com/cloudquery/cloudquery/commit/33e7ebf9f9f5e099f77eb422e90edd103ba32e6e))
* **deps:** Update module go.uber.org/zap to v1.28.0 ([#22905](https://github.com/cloudquery/cloudquery/issues/22905)) ([5af60e9](https://github.com/cloudquery/cloudquery/commit/5af60e934d4e46e859d9558aeaddf7a490ffc627))
* **deps:** Update module golang.org/x/net to v0.55.0 ([#22906](https://github.com/cloudquery/cloudquery/issues/22906)) ([0ef0f72](https://github.com/cloudquery/cloudquery/commit/0ef0f7210a3aea3bfe5bca75a85940833eb563ec))
* **deps:** Update module google.golang.org/grpc to v1.81.0 ([#22829](https://github.com/cloudquery/cloudquery/issues/22829)) ([1363710](https://github.com/cloudquery/cloudquery/commit/1363710a62215a763d10af152799946af48aee94))
* **deps:** Update module google.golang.org/grpc to v1.81.1 ([#22863](https://github.com/cloudquery/cloudquery/issues/22863)) ([b372000](https://github.com/cloudquery/cloudquery/commit/b3720001208a03b7c0439cf5a673414c393000e1))
* **deps:** Update opentelemetry-collector monorepo ([#22908](https://github.com/cloudquery/cloudquery/issues/22908)) ([343d078](https://github.com/cloudquery/cloudquery/commit/343d078b61b0638ede8058226d0defea73aa8b22))

## [6.36.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.7...cli-v6.36.0) (2026-05-12)


### Features

* Fetch validate-config schemas from Hub API ([#22820](https://github.com/cloudquery/cloudquery/issues/22820)) ([2e7f8af](https://github.com/cloudquery/cloudquery/commit/2e7f8af3595af74874cdb22e68653cf4d8a372c5))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.23.4 ([#22760](https://github.com/cloudquery/cloudquery/issues/22760)) ([ed25041](https://github.com/cloudquery/cloudquery/commit/ed25041c7bfaea72d1308499a8569bd08656a045))
* **deps:** Update dependency go to v1.26.2 ([#22805](https://github.com/cloudquery/cloudquery/issues/22805)) ([59aeaf3](https://github.com/cloudquery/cloudquery/commit/59aeaf3355ed1b82e8675944d6ea3d48d5f80a39))
* **deps:** Update golang.org/x/exp digest to 746e56f ([#22759](https://github.com/cloudquery/cloudquery/issues/22759)) ([fc9dfd9](https://github.com/cloudquery/cloudquery/commit/fc9dfd9105df64c4a15daa6d6fa3655aa12180e3))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.6.0 ([#22806](https://github.com/cloudquery/cloudquery/issues/22806)) ([2a7e7d2](https://github.com/cloudquery/cloudquery/commit/2a7e7d21a005267915db763397c1e415e37405da))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.15 ([#22810](https://github.com/cloudquery/cloudquery/issues/22810)) ([c12068d](https://github.com/cloudquery/cloudquery/commit/c12068d46aad7fa31a8b0f65aa0c6543f1946df8))
* **deps:** Update module github.com/getsentry/sentry-go to v0.46.0 ([#22781](https://github.com/cloudquery/cloudquery/issues/22781)) ([0397a0a](https://github.com/cloudquery/cloudquery/commit/0397a0a87b019bcc7b0f1cb512896c4b1a31cd55))
* **deps:** Update module github.com/invopop/jsonschema to v0.14.0 ([#22783](https://github.com/cloudquery/cloudquery/issues/22783)) ([94db95e](https://github.com/cloudquery/cloudquery/commit/94db95e486029b1521d087450fb918423fbedc04))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.7.10 ([#22770](https://github.com/cloudquery/cloudquery/issues/22770)) ([dfbf730](https://github.com/cloudquery/cloudquery/commit/dfbf730b45628f5acdb8a66e8ca7c2ff3fdec710))
* **deps:** Update module github.com/rs/zerolog to v1.35.1 ([#22784](https://github.com/cloudquery/cloudquery/issues/22784)) ([7aa1d85](https://github.com/cloudquery/cloudquery/commit/7aa1d854e61a499efb5b6f181524719b60309905))
* **deps:** Update module github.com/yuin/goldmark to v1.8.2 ([#22773](https://github.com/cloudquery/cloudquery/issues/22773)) ([adb49b6](https://github.com/cloudquery/cloudquery/commit/adb49b69e833b1bdb8845a017db604eeaa733091))
* **deps:** Update module golang.org/x/net to v0.53.0 ([#22785](https://github.com/cloudquery/cloudquery/issues/22785)) ([ec3680b](https://github.com/cloudquery/cloudquery/commit/ec3680b4d1c94c7a928d21b5bb9ff70c0d994509))
* **deps:** Update module golang.org/x/term to v0.42.0 ([#22786](https://github.com/cloudquery/cloudquery/issues/22786)) ([b4a7483](https://github.com/cloudquery/cloudquery/commit/b4a7483737409bc227704cbe49f9cfe515e89a5d))
* **deps:** Update module google.golang.org/api to v0.275.0 ([#22590](https://github.com/cloudquery/cloudquery/issues/22590)) ([0e4cedc](https://github.com/cloudquery/cloudquery/commit/0e4cedc995e977a7dded30b2abeaf916c95abb90))
* **deps:** Update opentelemetry-collector monorepo ([#22787](https://github.com/cloudquery/cloudquery/issues/22787)) ([d8f0dac](https://github.com/cloudquery/cloudquery/commit/d8f0dac00fc570ab3ff34139dbac48b48d6821d4))
* setext headings positions ([adb49b6](https://github.com/cloudquery/cloudquery/commit/adb49b69e833b1bdb8845a017db604eeaa733091))

## [6.35.7](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.6...cli-v6.35.7) (2026-04-16)


### Bug Fixes

* Promote H1 headings in generated CLI reference docs ([#22553](https://github.com/cloudquery/cloudquery/issues/22553)) ([d028681](https://github.com/cloudquery/cloudquery/commit/d02868104b16095fa44776edeaed116f7353fcd3))

## [6.35.6](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.5...cli-v6.35.6) (2026-04-15)


### Bug Fixes

* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp to v0.19.0 [SECURITY] ([#22490](https://github.com/cloudquery/cloudquery/issues/22490)) ([3bcdbde](https://github.com/cloudquery/cloudquery/commit/3bcdbde5d6720d2affb44618f63d2815d3fc3c89))
* Preserve custom doc sections across generated reference updates ([#22486](https://github.com/cloudquery/cloudquery/issues/22486)) ([046f37e](https://github.com/cloudquery/cloudquery/commit/046f37ed30cda3d3058fc45a51fbdcade1670036))

## [6.35.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.4...cli-v6.35.5) (2026-04-03)


### Bug Fixes

* block positions ([aca5cd8](https://github.com/cloudquery/cloudquery/commit/aca5cd8b6ea9983ea31fa6a4920bc02d8389f6cf))
* **deps:** Update github.com/cloudquery/godebouncer digest to 46b2aff ([#22367](https://github.com/cloudquery/cloudquery/issues/22367)) ([dc6ce1f](https://github.com/cloudquery/cloudquery/commit/dc6ce1f3fdb69ea4c019a01dd643f0c468bcfa1b))
* **deps:** Update github.com/cloudquery/jsonschema digest to 8dfb902 ([#22368](https://github.com/cloudquery/cloudquery/issues/22368)) ([10faff2](https://github.com/cloudquery/cloudquery/commit/10faff23b1972ef5d1bdf32063db2aeecdca23f8))
* **deps:** Update module github.com/cenkalti/backoff/v4 to v5 ([#22448](https://github.com/cloudquery/cloudquery/issues/22448)) ([f753c1f](https://github.com/cloudquery/cloudquery/commit/f753c1f5ed53ff8a575d051b892ec520f3ae7110))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.1 ([#22402](https://github.com/cloudquery/cloudquery/issues/22402)) ([c2c84bf](https://github.com/cloudquery/cloudquery/commit/c2c84bf779932b4ff556303a2378ddbbdd3bc4f3))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.14 ([#22460](https://github.com/cloudquery/cloudquery/issues/22460)) ([b91e5f1](https://github.com/cloudquery/cloudquery/commit/b91e5f176e9ac4d981b790a9fc53b7b9278eaa09))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.1 ([#22461](https://github.com/cloudquery/cloudquery/issues/22461)) ([86d7bb6](https://github.com/cloudquery/cloudquery/commit/86d7bb6510172cd6d7c6ce78a1a468339465c307))
* **deps:** Update module github.com/fatih/color to v1.19.0 ([#22420](https://github.com/cloudquery/cloudquery/issues/22420)) ([463c72b](https://github.com/cloudquery/cloudquery/commit/463c72be34447a1063295effba5df1e435eb6035))
* **deps:** Update module github.com/getsentry/sentry-go to v0.44.1 ([#22421](https://github.com/cloudquery/cloudquery/issues/22421)) ([07f96df](https://github.com/cloudquery/cloudquery/commit/07f96dffc257cf9dee2d200d36a41b3240c9b38b))
* **deps:** Update module github.com/yuin/goldmark to v1.8.1 ([#22424](https://github.com/cloudquery/cloudquery/issues/22424)) ([aca5cd8](https://github.com/cloudquery/cloudquery/commit/aca5cd8b6ea9983ea31fa6a4920bc02d8389f6cf))
* **deps:** Update opentelemetry-collector monorepo ([#22425](https://github.com/cloudquery/cloudquery/issues/22425)) ([66ee4b8](https://github.com/cloudquery/cloudquery/commit/66ee4b8e45f880e7bc6a488178a43f033c0e8fec))
* **deps:** Update opentelemetry-go monorepo to v0.18.0 ([#22426](https://github.com/cloudquery/cloudquery/issues/22426)) ([7e29047](https://github.com/cloudquery/cloudquery/commit/7e290477da7888d6be946b99882032aa22742eae))
* **deps:** Update ubuntu Docker tag to v24 ([#22441](https://github.com/cloudquery/cloudquery/issues/22441)) ([846c48c](https://github.com/cloudquery/cloudquery/commit/846c48c3fdcad4488df31cb16b6a3da86478b296))

## [6.35.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.3...cli-v6.35.4) (2026-03-27)


### Bug Fixes

* CLI outdated docs and links ([#22360](https://github.com/cloudquery/cloudquery/issues/22360)) ([01cd7bf](https://github.com/cloudquery/cloudquery/commit/01cd7bf4205eda54ba2e5dda2d54e166c35b9258))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.13 ([#22353](https://github.com/cloudquery/cloudquery/issues/22353)) ([574b592](https://github.com/cloudquery/cloudquery/commit/574b592b112f1734f5cf701f325bf82b6db98687))

## [6.35.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.2...cli-v6.35.3) (2026-03-27)


### Bug Fixes

* Correct --offline flag reference to --disable-ai in init error message ([#22357](https://github.com/cloudquery/cloudquery/issues/22357)) ([cdf9799](https://github.com/cloudquery/cloudquery/commit/cdf97999bc14415a5daac67858ad2a4631b92b0e))
* **deps:** Update module github.com/buger/jsonparser to v1.1.2 [SECURITY] ([#22325](https://github.com/cloudquery/cloudquery/issues/22325)) ([816b4a0](https://github.com/cloudquery/cloudquery/commit/816b4a0b3b5ddc39e7f21f34f66059863906d9d9))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.9 ([#22352](https://github.com/cloudquery/cloudquery/issues/22352)) ([a98a303](https://github.com/cloudquery/cloudquery/commit/a98a30377be1e30381c56071683783a3464cc01c))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.0 ([#22347](https://github.com/cloudquery/cloudquery/issues/22347)) ([782290d](https://github.com/cloudquery/cloudquery/commit/782290dbfc1f9a24f6a5ef805d770db5124e00a1))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.10 ([#22317](https://github.com/cloudquery/cloudquery/issues/22317)) ([3302565](https://github.com/cloudquery/cloudquery/commit/3302565456362aeb1178ad6079c498906f51a03c))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.11 ([#22343](https://github.com/cloudquery/cloudquery/issues/22343)) ([f435d9d](https://github.com/cloudquery/cloudquery/commit/f435d9dd35c42ee1e8ab98fc0fafab79ea0aa7c9))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.9 ([#22315](https://github.com/cloudquery/cloudquery/issues/22315)) ([683717b](https://github.com/cloudquery/cloudquery/commit/683717b495a21914efa0a494c736ace89affdb69))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.6 ([#22318](https://github.com/cloudquery/cloudquery/issues/22318)) ([ddde2f0](https://github.com/cloudquery/cloudquery/commit/ddde2f052123ca5561f0e67ea77c14d5bff53cef))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.7 ([#22338](https://github.com/cloudquery/cloudquery/issues/22338)) ([5d71062](https://github.com/cloudquery/cloudquery/commit/5d71062b1d6c2b7cbce4539beedbbbc6c5361819))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.0 ([#22354](https://github.com/cloudquery/cloudquery/issues/22354)) ([35ed376](https://github.com/cloudquery/cloudquery/commit/35ed3768dfc3691f22b21ab863ecd7f1f96665b5))
* **deps:** Update module google.golang.org/grpc to v1.79.3 [SECURITY] ([#22249](https://github.com/cloudquery/cloudquery/issues/22249)) ([6f13828](https://github.com/cloudquery/cloudquery/commit/6f13828e80128d44985b410b58c3e0477877cbad))
* Update old subdomain URLs to new path-based domains ([#22319](https://github.com/cloudquery/cloudquery/issues/22319)) ([a7cec25](https://github.com/cloudquery/cloudquery/commit/a7cec25bfcedc0a6f8b147ec6ee7b84bf02ed65c))

## [6.35.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.1...cli-v6.35.2) (2026-03-16)


### Bug Fixes

* Remove plugin version when not needed ([#22084](https://github.com/cloudquery/cloudquery/issues/22084)) ([4162c06](https://github.com/cloudquery/cloudquery/commit/4162c062c635670256c6c671d1da975a0c1fbfea))

## [6.35.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.35.0...cli-v6.35.1) (2026-03-16)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.2 ([#22195](https://github.com/cloudquery/cloudquery/issues/22195)) ([6a70686](https://github.com/cloudquery/cloudquery/commit/6a70686dff5903bc0f37b8695ddc6c9f7e3339d0))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.8 ([#22218](https://github.com/cloudquery/cloudquery/issues/22218)) ([e8d8607](https://github.com/cloudquery/cloudquery/commit/e8d86071b031e1b6726258e215422834d1204746))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.4 ([#22219](https://github.com/cloudquery/cloudquery/issues/22219)) ([f3899b3](https://github.com/cloudquery/cloudquery/commit/f3899b3c4e525fc6302db9a995e25979b219cc29))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.5 ([#22222](https://github.com/cloudquery/cloudquery/issues/22222)) ([96f95cd](https://github.com/cloudquery/cloudquery/commit/96f95cdede05015fb1ed266034f02be1409395f3))
* **deps:** Update module google.golang.org/grpc to v1.79.2 ([#22238](https://github.com/cloudquery/cloudquery/issues/22238)) ([0194825](https://github.com/cloudquery/cloudquery/commit/019482580d38324a1ba10207f883e255698a04fc))

## [6.35.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.34.3...cli-v6.35.0) (2026-03-05)


### Features

* Add support for overwriting the log file between runs through the use of a CLI flag ([#22174](https://github.com/cloudquery/cloudquery/issues/22174)) ([1a7f5da](https://github.com/cloudquery/cloudquery/commit/1a7f5da05952013dbb649c9e9204e6fa34d7e994))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 3dfff04 ([#22125](https://github.com/cloudquery/cloudquery/issues/22125)) ([409e35a](https://github.com/cloudquery/cloudquery/commit/409e35a99ca7876169307d6296021da0368727f5))
* **deps:** Update module github.com/getsentry/sentry-go to v0.42.0 ([#22144](https://github.com/cloudquery/cloudquery/issues/22144)) ([37b5493](https://github.com/cloudquery/cloudquery/commit/37b5493cd2bff4f0990222c4037a18a7707d9935))
* **deps:** Update module golang.org/x/net to v0.51.0 ([#22147](https://github.com/cloudquery/cloudquery/issues/22147)) ([6147442](https://github.com/cloudquery/cloudquery/commit/6147442a0c565a5e4e2d36094ba725b248f5a87c))
* **deps:** Update opentelemetry-collector monorepo ([#22150](https://github.com/cloudquery/cloudquery/issues/22150)) ([8de6fdd](https://github.com/cloudquery/cloudquery/commit/8de6fdd3888f3c70fa0045016db6de9940d55861))
* **deps:** Update opentelemetry-go monorepo to v0.16.0 ([#22151](https://github.com/cloudquery/cloudquery/issues/22151)) ([12b69c7](https://github.com/cloudquery/cloudquery/commit/12b69c7756c281bf8f8205ad5afecdccbfb73c5c))

## [6.34.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.34.2...cli-v6.34.3) (2026-02-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.37 ([#22036](https://github.com/cloudquery/cloudquery/issues/22036)) ([060bf34](https://github.com/cloudquery/cloudquery/commit/060bf34cb8f15f277d306eea012d5a4d938fb350))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.7 ([#22071](https://github.com/cloudquery/cloudquery/issues/22071)) ([281193b](https://github.com/cloudquery/cloudquery/commit/281193b41847fc1b9ddc9c6a460a029547ea6422))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.3 ([#22073](https://github.com/cloudquery/cloudquery/issues/22073)) ([5e82838](https://github.com/cloudquery/cloudquery/commit/5e82838e24b7eb17d437d14c56b2c7b34a1d8d2f))
* **deps:** Update module go.opentelemetry.io/otel/sdk to v1.40.0 [SECURITY] ([#22099](https://github.com/cloudquery/cloudquery/issues/22099)) ([605e22f](https://github.com/cloudquery/cloudquery/commit/605e22ffbdda5a416899e307a3fb348864d2538f))
* **deps:** Update module google.golang.org/grpc to v1.79.1 ([#22069](https://github.com/cloudquery/cloudquery/issues/22069)) ([bab0654](https://github.com/cloudquery/cloudquery/commit/bab0654f32296e7ec210bc914f0b166fb16a1df2))

## [6.34.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.34.1...cli-v6.34.2) (2026-02-12)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 716be56 ([#21881](https://github.com/cloudquery/cloudquery/issues/21881)) ([904e9ef](https://github.com/cloudquery/cloudquery/commit/904e9ef618026c17463d7afef5bb2880613dae17))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.1 ([#21993](https://github.com/cloudquery/cloudquery/issues/21993)) ([33229b7](https://github.com/cloudquery/cloudquery/commit/33229b7ba1989ba9781aed5b350d3f7f7763628a))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.36 ([#22012](https://github.com/cloudquery/cloudquery/issues/22012)) ([d69d54f](https://github.com/cloudquery/cloudquery/commit/d69d54f29082a637b190f1368f4c910e9530f030))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.6 ([#22009](https://github.com/cloudquery/cloudquery/issues/22009)) ([1b096c3](https://github.com/cloudquery/cloudquery/commit/1b096c3ddc395200efa91cb29fbd11e6f33268bc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.1 ([#22011](https://github.com/cloudquery/cloudquery/issues/22011)) ([eae949e](https://github.com/cloudquery/cloudquery/commit/eae949e5351053bbcb4f09e8f1dccd58d4a9016b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.2 ([#22016](https://github.com/cloudquery/cloudquery/issues/22016)) ([1b5c4b1](https://github.com/cloudquery/cloudquery/commit/1b5c4b1385b3bc693c88f9700ecf49c66fa18ca8))
* **deps:** Update module github.com/getsentry/sentry-go to v0.41.0 ([#21912](https://github.com/cloudquery/cloudquery/issues/21912)) ([cc631c9](https://github.com/cloudquery/cloudquery/commit/cc631c97edaf662d2ec3e5516e316014acb814a0))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.7.8 ([#21917](https://github.com/cloudquery/cloudquery/issues/21917)) ([0208ae3](https://github.com/cloudquery/cloudquery/commit/0208ae3613ca6f84a0eddeb095a648bc4c05538e))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.2.3 ([#21887](https://github.com/cloudquery/cloudquery/issues/21887)) ([553dad5](https://github.com/cloudquery/cloudquery/commit/553dad50a8ed9d322091036d77544f6f37577646))
* **deps:** Update module github.com/santhosh-tekuri/jsonschema/v5 to v6 ([#21989](https://github.com/cloudquery/cloudquery/issues/21989)) ([bb162f8](https://github.com/cloudquery/cloudquery/commit/bb162f8a02cd55dd1e26c18275ec2a59852e534d))
* **deps:** Update module github.com/yuin/goldmark to v1.7.16 ([#21889](https://github.com/cloudquery/cloudquery/issues/21889)) ([544733d](https://github.com/cloudquery/cloudquery/commit/544733d30f0715554dd8ac2b150889a3b85ae1ee))
* **deps:** Update opentelemetry-collector monorepo ([#21929](https://github.com/cloudquery/cloudquery/issues/21929)) ([fd3c174](https://github.com/cloudquery/cloudquery/commit/fd3c1742c633b63e51f6c0246207694c50992f4a))

## [6.34.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.34.0...cli-v6.34.1) (2026-01-31)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.23.2 ([#21843](https://github.com/cloudquery/cloudquery/issues/21843)) ([3845510](https://github.com/cloudquery/cloudquery/commit/38455100dd75db2151ea2e6e813388eba7b8f9c3))
* **deps:** Update alpine Docker tag to v3.23.3 ([#21874](https://github.com/cloudquery/cloudquery/issues/21874)) ([603455e](https://github.com/cloudquery/cloudquery/commit/603455e8a30f47baaefab6a57fdf4ed019f16ae8))

## [6.34.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.33.1...cli-v6.34.0) (2026-01-15)


### Features

* Bring back Sentry DSNs for existing projects ([#21808](https://github.com/cloudquery/cloudquery/issues/21808)) ([a3b5aeb](https://github.com/cloudquery/cloudquery/commit/a3b5aebc5c7fb8f1253f196d3a8f4fb23b237aae))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.0 ([#21811](https://github.com/cloudquery/cloudquery/issues/21811)) ([c22bc0a](https://github.com/cloudquery/cloudquery/commit/c22bc0a15bd69428eaed263a4de467a0d601b749))

## [6.33.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.33.0...cli-v6.33.1) (2026-01-08)


### Bug Fixes

* Add AI-assisted setup data collection notice ([#21757](https://github.com/cloudquery/cloudquery/issues/21757)) ([96a6341](https://github.com/cloudquery/cloudquery/commit/96a63415a4c3c296babbdce621ae3d7ae657dae9))
* **deps:** Update golang.org/x/exp digest to 944ab1f ([#21762](https://github.com/cloudquery/cloudquery/issues/21762)) ([fbf4f80](https://github.com/cloudquery/cloudquery/commit/fbf4f808127cb8f7b0a48a05ba750d036585b914))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.8 ([#21775](https://github.com/cloudquery/cloudquery/issues/21775)) ([a3ba8e2](https://github.com/cloudquery/cloudquery/commit/a3ba8e295813cd40435f392d35dfdcdf3fec5ffb))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.34 ([#21776](https://github.com/cloudquery/cloudquery/issues/21776)) ([44fad18](https://github.com/cloudquery/cloudquery/commit/44fad18d228cb61dc9a9311143abdb71d34f2c79))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.35 ([#21798](https://github.com/cloudquery/cloudquery/issues/21798)) ([451444f](https://github.com/cloudquery/cloudquery/commit/451444fee39e1ac7991e3be8cce41dac34754571))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.3 ([#21791](https://github.com/cloudquery/cloudquery/issues/21791)) ([d28a593](https://github.com/cloudquery/cloudquery/commit/d28a5939360b1223ee5f95015d499d2728e3d612))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.4 ([#21795](https://github.com/cloudquery/cloudquery/issues/21795)) ([86b4c7f](https://github.com/cloudquery/cloudquery/commit/86b4c7fab6c74ff7d910b5f0cd314498603f07dc))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.5 ([#21803](https://github.com/cloudquery/cloudquery/issues/21803)) ([326edbe](https://github.com/cloudquery/cloudquery/commit/326edbef6036e00855f583464b62f31217ffe7af))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.2.2 ([#21767](https://github.com/cloudquery/cloudquery/issues/21767)) ([cd4c298](https://github.com/cloudquery/cloudquery/commit/cd4c2989349eacfcd7d66918286cb1d9ec56c710))
* **deps:** Update module google.golang.org/grpc to v1.78.0 ([#21800](https://github.com/cloudquery/cloudquery/issues/21800)) ([a47f6ef](https://github.com/cloudquery/cloudquery/commit/a47f6ef74434501fb4610899def6671974b4b72d))

## [6.33.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.32.0...cli-v6.33.0) (2025-12-17)


### Features

* Add sync duration ms to sync summary ([#21712](https://github.com/cloudquery/cloudquery/issues/21712)) ([80e01b3](https://github.com/cloudquery/cloudquery/commit/80e01b367c19b34de0986c6f083424ed6b87f504))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.7 ([#21722](https://github.com/cloudquery/cloudquery/issues/21722)) ([f84c4ff](https://github.com/cloudquery/cloudquery/commit/f84c4ff30e846e681b7953844c4d20c55bcfc1e2))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.1 ([#21723](https://github.com/cloudquery/cloudquery/issues/21723)) ([d1f3f26](https://github.com/cloudquery/cloudquery/commit/d1f3f26d969441e2d2b9c62a8e78863ccdb216f6))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.2 ([#21724](https://github.com/cloudquery/cloudquery/issues/21724)) ([68d34df](https://github.com/cloudquery/cloudquery/commit/68d34dffa3231beb980946610b38f2eff508880f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.1 ([#21725](https://github.com/cloudquery/cloudquery/issues/21725)) ([aa46079](https://github.com/cloudquery/cloudquery/commit/aa460797637559c010152c639d2d4363caf3491d))
* Send DeleteStale messages before the sync summary ([#21711](https://github.com/cloudquery/cloudquery/issues/21711)) ([f91e8bc](https://github.com/cloudquery/cloudquery/commit/f91e8bc34480745700f6ba9d8fc6c6f1e8f4bb71))

## [6.32.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.31.0...cli-v6.32.0) (2025-12-12)


### Features

* Update OTEL to latest version ([#21709](https://github.com/cloudquery/cloudquery/issues/21709)) ([3f7a271](https://github.com/cloudquery/cloudquery/commit/3f7a271e3e4ca1284fd09c5e870d30531dad2744))


### Bug Fixes

* Properly handle escaping newlines in private keys ([#21633](https://github.com/cloudquery/cloudquery/issues/21633)) ([8ed7614](https://github.com/cloudquery/cloudquery/commit/8ed7614a53b18a4dde9f430213f069200f0f5201))

## [6.31.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.5...cli-v6.31.0) (2025-12-01)


### Features

* Add optional tenant ID field to logger ([#21675](https://github.com/cloudquery/cloudquery/issues/21675)) ([1c79d05](https://github.com/cloudquery/cloudquery/commit/1c79d05968973937178446cb7224fa0f5da30e9f))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.27.0 ([#21676](https://github.com/cloudquery/cloudquery/issues/21676)) ([7b917cc](https://github.com/cloudquery/cloudquery/commit/7b917ccfd9a03ccc11882dff4c72258348d27ed5))
* **deps:** Update module golang.org/x/crypto to v0.45.0 [SECURITY] ([#21647](https://github.com/cloudquery/cloudquery/issues/21647)) ([d3f1ff8](https://github.com/cloudquery/cloudquery/commit/d3f1ff8759f26cf5762e51cbd661c70ec9ca2eb4))

## [6.30.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.4...cli-v6.30.5) (2025-11-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.27 ([#21641](https://github.com/cloudquery/cloudquery/issues/21641)) ([fdf115c](https://github.com/cloudquery/cloudquery/commit/fdf115c2f8290ec722bfcd59a752eee3935ec008))

## [6.30.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.3...cli-v6.30.4) (2025-11-18)


### Bug Fixes

* Allow empty destinations in spec during test connection ([#21635](https://github.com/cloudquery/cloudquery/issues/21635)) ([4507bf6](https://github.com/cloudquery/cloudquery/commit/4507bf6fa3ea7b019c1fd19f498d2312c234a521))

## [6.30.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.2...cli-v6.30.3) (2025-11-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.0 ([#21579](https://github.com/cloudquery/cloudquery/issues/21579)) ([496d29a](https://github.com/cloudquery/cloudquery/commit/496d29af60229bcf5b62f4641467bc6b9eda8e9c))
* Remove duplicate error log ([#21614](https://github.com/cloudquery/cloudquery/issues/21614)) ([4345fa3](https://github.com/cloudquery/cloudquery/commit/4345fa3b1ad820bda1539071f96eb12411057358))

## [6.30.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.1...cli-v6.30.2) (2025-11-06)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.22.2 ([#21540](https://github.com/cloudquery/cloudquery/issues/21540)) ([7c2df0e](https://github.com/cloudquery/cloudquery/commit/7c2df0eed77381a6f6067f4461c674b84f4a7ac0))
* **deps:** Update golang.org/x/exp digest to a4bb9ff ([#21539](https://github.com/cloudquery/cloudquery/issues/21539)) ([ed2988d](https://github.com/cloudquery/cloudquery/commit/ed2988d827acf546583f9cd392bbb3bffbf55206))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.33 ([#21571](https://github.com/cloudquery/cloudquery/issues/21571)) ([4abf18d](https://github.com/cloudquery/cloudquery/commit/4abf18d1060aeb7cad06110bf600268a7da74366))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.26 ([#21572](https://github.com/cloudquery/cloudquery/issues/21572)) ([3c6b388](https://github.com/cloudquery/cloudquery/commit/3c6b3888b80d4d54e3f76722e51fcae9a6e79b8b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.91.0 ([#21537](https://github.com/cloudquery/cloudquery/issues/21537)) ([db6f9a0](https://github.com/cloudquery/cloudquery/commit/db6f9a083ab8dddb21f15142b058dadb2a54d49e))

## [6.30.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.30.0...cli-v6.30.1) (2025-10-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.25 ([#21348](https://github.com/cloudquery/cloudquery/issues/21348)) ([7ea185f](https://github.com/cloudquery/cloudquery/commit/7ea185fa22b7b31fd4c3d5f934db9645f3b13d4b))

## [6.30.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.7...cli-v6.30.0) (2025-10-14)


### Features

* Add create-sql-file tool. ([#21494](https://github.com/cloudquery/cloudquery/issues/21494)) ([f5265dc](https://github.com/cloudquery/cloudquery/commit/f5265dcb49f92849b986fb2d834369501874c3c3))


### Bug Fixes

* **deps:** Update Google Golang modules ([#21467](https://github.com/cloudquery/cloudquery/issues/21467)) ([cdeefd2](https://github.com/cloudquery/cloudquery/commit/cdeefd22414ac4d4fa7d3f21592bc2d99807201e))
* **deps:** Update module google.golang.org/protobuf to v1.36.10 ([#21491](https://github.com/cloudquery/cloudquery/issues/21491)) ([fdad0be](https://github.com/cloudquery/cloudquery/commit/fdad0beb132c7010277710cb8a1c08308f9ebe9a))

## [6.29.7](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.6...cli-v6.29.7) (2025-10-03)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.5 ([#21456](https://github.com/cloudquery/cloudquery/issues/21456)) ([d29fbfe](https://github.com/cloudquery/cloudquery/commit/d29fbfeadc6f4e3e3d9265dab1e66bb37b385473))

## [6.29.6](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.5...cli-v6.29.6) (2025-10-02)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to df92998 ([#21436](https://github.com/cloudquery/cloudquery/issues/21436)) ([21ed4c8](https://github.com/cloudquery/cloudquery/commit/21ed4c88bbf9252c92bcfca184d01d676e6c53ec))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.32 ([#21413](https://github.com/cloudquery/cloudquery/issues/21413)) ([3d3b1cc](https://github.com/cloudquery/cloudquery/commit/3d3b1cc86d676095321e4304a6c04b5b3c4a1278))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.6.8 ([#21443](https://github.com/cloudquery/cloudquery/issues/21443)) ([751c178](https://github.com/cloudquery/cloudquery/commit/751c17858f47838053d618b35d392a8af1fda3a3))

## [6.29.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.4...cli-v6.29.5) (2025-09-26)


### Bug Fixes

* Fix bug where basic interactive should apply. ([#21400](https://github.com/cloudquery/cloudquery/issues/21400)) ([3f63557](https://github.com/cloudquery/cloudquery/commit/3f635573f73b7e13c72858752be35d8f2d4d3fe5))

## [6.29.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.3...cli-v6.29.4) (2025-09-25)


### Bug Fixes

* Better handling of error messages from API ([#21389](https://github.com/cloudquery/cloudquery/issues/21389)) ([6df6ac7](https://github.com/cloudquery/cloudquery/commit/6df6ac7faa0fcac328d4a872a182149a7e845f0c))
* Send a more adequate message on resume. ([#21393](https://github.com/cloudquery/cloudquery/issues/21393)) ([846e106](https://github.com/cloudquery/cloudquery/commit/846e10646c9e21b459723a82a2db324a7e4204a9))
* Update team internal metadata upon switch and login ([#21392](https://github.com/cloudquery/cloudquery/issues/21392)) ([64b36ac](https://github.com/cloudquery/cloudquery/commit/64b36ac82cd6cc5a67feaf210009056e43c72f22))

## [6.29.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.2...cli-v6.29.3) (2025-09-23)


### Bug Fixes

* If there's an issue with AI onboarding, fallback. ([#21373](https://github.com/cloudquery/cloudquery/issues/21373)) ([4087805](https://github.com/cloudquery/cloudquery/commit/408780562008f9e5be15880bbaaa525e12f26ba9))
* Not retry when making AI Onboarding requests. ([#21384](https://github.com/cloudquery/cloudquery/issues/21384)) ([7fbc086](https://github.com/cloudquery/cloudquery/commit/7fbc086c7663a8e112a3a5d59569b66cf4636af8))
* Provide visual feedback of chat completion. ([#21386](https://github.com/cloudquery/cloudquery/issues/21386)) ([440bf75](https://github.com/cloudquery/cloudquery/commit/440bf752e240772b94a1544b202d7a9c864b02a0))

## [6.29.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.1...cli-v6.29.2) (2025-09-19)


### Bug Fixes

* End conversation properly. ([#21371](https://github.com/cloudquery/cloudquery/issues/21371)) ([f7978b1](https://github.com/cloudquery/cloudquery/commit/f7978b1c58e8908a4ea700196383b85ef2ccab22))

## [6.29.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.29.0...cli-v6.29.1) (2025-09-19)


### Bug Fixes

* AI onboarding - Handle SIGINT ([#21366](https://github.com/cloudquery/cloudquery/issues/21366)) ([a972793](https://github.com/cloudquery/cloudquery/commit/a972793762cbc7e58b3b8a129ecbca497c9b8c08))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.4 ([#21370](https://github.com/cloudquery/cloudquery/issues/21370)) ([0b3a0ea](https://github.com/cloudquery/cloudquery/commit/0b3a0ea944e5777bb1932c9e72612670efe9fea2))
* Implement AI Onboarding improvements. ([#21369](https://github.com/cloudquery/cloudquery/issues/21369)) ([1e978f7](https://github.com/cloudquery/cloudquery/commit/1e978f7b5054ba5aebbf0723af81b4c7f7ec4860))

## [6.29.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.28.1...cli-v6.29.0) (2025-09-16)


### Features

* Cloud-API-based AI Onboarding command. ([#21358](https://github.com/cloudquery/cloudquery/issues/21358)) ([3ce1769](https://github.com/cloudquery/cloudquery/commit/3ce17693280a26b4b8803c3a6b0fc2b9f3cea442))
* Log CLI version ([#21361](https://github.com/cloudquery/cloudquery/issues/21361)) ([59f0018](https://github.com/cloudquery/cloudquery/commit/59f0018aea2eb97c127229ade5a3ecca210882bd))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.3 ([#21359](https://github.com/cloudquery/cloudquery/issues/21359)) ([728f484](https://github.com/cloudquery/cloudquery/commit/728f4849ce0d0aef2f61d446bfa5f67f1656c1ee))
* Fix bug on cloudquery-test argument. ([#21362](https://github.com/cloudquery/cloudquery/issues/21362)) ([58ad2c6](https://github.com/cloudquery/cloudquery/commit/58ad2c6501afcf165ab262eabaca5351e82c07af))
* Fix checking user's email while they may not be logged in. ([#21363](https://github.com/cloudquery/cloudquery/issues/21363)) ([229bcda](https://github.com/cloudquery/cloudquery/commit/229bcda68ee13de03af21dafc7a5c3a88ead6a78))

## [6.28.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.28.0...cli-v6.28.1) (2025-09-11)


### Bug Fixes

* Sync Summary: Table duration data in destinations ([#21349](https://github.com/cloudquery/cloudquery/issues/21349)) ([37eebef](https://github.com/cloudquery/cloudquery/commit/37eebef0752e6e219d3a318beaef3b2d804f1729))

## [6.28.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.27.1...cli-v6.28.0) (2025-09-04)


### Features

* Add `durations_per_table_ms` to `cloudquery_sync_summaries` ([#21335](https://github.com/cloudquery/cloudquery/issues/21335)) ([bc00027](https://github.com/cloudquery/cloudquery/commit/bc00027494c2aa386de1a77973df48ca0a23f27c))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 8b4c13b ([#21294](https://github.com/cloudquery/cloudquery/issues/21294)) ([d64326e](https://github.com/cloudquery/cloudquery/commit/d64326e7d03184620e887916316322c9933b2e01))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.2 ([#21308](https://github.com/cloudquery/cloudquery/issues/21308)) ([b145e31](https://github.com/cloudquery/cloudquery/commit/b145e312b4a28efa6dcb229a17c53f38b03bcf01))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.1 ([#21315](https://github.com/cloudquery/cloudquery/issues/21315)) ([cc51f55](https://github.com/cloudquery/cloudquery/commit/cc51f55e575336297662fd0d0495e919f020e71a))

## [6.27.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.27.0...cli-v6.27.1) (2025-08-27)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.22.1 ([#21213](https://github.com/cloudquery/cloudquery/issues/21213)) ([9a52de4](https://github.com/cloudquery/cloudquery/commit/9a52de462bf611493551b8bb842d368c7b89a63a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.0 ([#21238](https://github.com/cloudquery/cloudquery/issues/21238)) ([deb4cee](https://github.com/cloudquery/cloudquery/commit/deb4cee9012b1506d48db44de78d104b498813cf))
* **deps:** Update module github.com/go-viper/mapstructure/v2 to v2.4.0 [SECURITY] ([#21267](https://github.com/cloudquery/cloudquery/issues/21267)) ([630e091](https://github.com/cloudquery/cloudquery/commit/630e0917ef00e2e2d4779a5d540253bbc1aa3426))
* **deps:** Update module google.golang.org/grpc to v1.74.2 ([#21224](https://github.com/cloudquery/cloudquery/issues/21224)) ([3cdd36f](https://github.com/cloudquery/cloudquery/commit/3cdd36f4a587da9c42d3bb5d0a6a233f11316915))
* **deps:** Update module google.golang.org/protobuf to v1.36.7 ([#21231](https://github.com/cloudquery/cloudquery/issues/21231)) ([6b980af](https://github.com/cloudquery/cloudquery/commit/6b980afd936b3c91a99f6dad47d38a8e768d65f6))

## [6.27.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.26.3...cli-v6.27.0) (2025-08-07)


### Features

* Adding more example queries ([#21215](https://github.com/cloudquery/cloudquery/issues/21215)) ([907cad9](https://github.com/cloudquery/cloudquery/commit/907cad9d8cf5452bcce007a6178b985429021b1f))

## [6.26.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.26.2...cli-v6.26.3) (2025-08-05)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 645b1fa ([#21193](https://github.com/cloudquery/cloudquery/issues/21193)) ([1c8c182](https://github.com/cloudquery/cloudquery/commit/1c8c182ff79f21897c6734717275843a229f4e35))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.14.1 ([#21202](https://github.com/cloudquery/cloudquery/issues/21202)) ([98bbf08](https://github.com/cloudquery/cloudquery/commit/98bbf08879226365259a3c389d31c9187a81fcb2))
* Remove requirement for index.html for plugin UI assets ([#21210](https://github.com/cloudquery/cloudquery/issues/21210)) ([fc3ce5b](https://github.com/cloudquery/cloudquery/commit/fc3ce5b981a0dfa7c9756e126a1632e7c2b98169))

## [6.26.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.26.1...cli-v6.26.2) (2025-07-30)


### Bug Fixes

* **deps:** Update docker ([#21179](https://github.com/cloudquery/cloudquery/issues/21179)) ([0ff6e79](https://github.com/cloudquery/cloudquery/commit/0ff6e79ad907345cce351b0b5295cfd1ff84b246))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.18 ([#21187](https://github.com/cloudquery/cloudquery/issues/21187)) ([eb3af75](https://github.com/cloudquery/cloudquery/commit/eb3af7595983521f4a07aed6f3a7f0fb44286b2a))

## [6.26.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.26.0...cli-v6.26.1) (2025-07-30)


### Bug Fixes

* Don't call Tables gRPC method at the beginning of the sync ([#21180](https://github.com/cloudquery/cloudquery/issues/21180)) ([9510f5e](https://github.com/cloudquery/cloudquery/commit/9510f5e70e147cf989c796696e07421cb93c216b))

## [6.26.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.25.2...cli-v6.26.0) (2025-07-29)


### Features

* CLI first successful sync hint message ([#21175](https://github.com/cloudquery/cloudquery/issues/21175)) ([bcf8a63](https://github.com/cloudquery/cloudquery/commit/bcf8a6364d0ff8d9dc4103ea74da6c5481d13c9d))
* CLI onboarding message updates ([#21168](https://github.com/cloudquery/cloudquery/issues/21168)) ([ea5cf7b](https://github.com/cloudquery/cloudquery/commit/ea5cf7bed309dfebb4a56c6a6db7e7656e6c410d))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.16 ([#21176](https://github.com/cloudquery/cloudquery/issues/21176)) ([64068c1](https://github.com/cloudquery/cloudquery/commit/64068c19ebcca61c363caa7ff2125e08e911f546))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.1 ([#21164](https://github.com/cloudquery/cloudquery/issues/21164)) ([7450686](https://github.com/cloudquery/cloudquery/commit/745068650a195dcba4125b484b5f44ea6adcda75))
* **deps:** Update opentelemetry-collector monorepo ([#21136](https://github.com/cloudquery/cloudquery/issues/21136)) ([8ca25b1](https://github.com/cloudquery/cloudquery/commit/8ca25b12d8c8ac4a4476a534eb7b25dc80ec2046))

## [6.25.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.25.1...cli-v6.25.2) (2025-07-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.0 ([#21132](https://github.com/cloudquery/cloudquery/issues/21132)) ([1db1daa](https://github.com/cloudquery/cloudquery/commit/1db1daa7df2b3298ed84b4cc86d85bf8c128f037))
* **deps:** Update opentelemetry-go monorepo ([#21137](https://github.com/cloudquery/cloudquery/issues/21137)) ([4544cfe](https://github.com/cloudquery/cloudquery/commit/4544cfeb659b6e1e3c3227625566a15c7044542c))

## [6.25.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.25.0...cli-v6.25.1) (2025-07-24)


### Bug Fixes

* Data race when reporting progress ([#21117](https://github.com/cloudquery/cloudquery/issues/21117)) ([640b94e](https://github.com/cloudquery/cloudquery/commit/640b94ea2d00acb571b4aee47e2dc8fabf612d3f))

## [6.25.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.24.2...cli-v6.25.0) (2025-07-24)


### Features

* Add per table stats to sync summaries ([#21107](https://github.com/cloudquery/cloudquery/issues/21107)) ([0cbe42f](https://github.com/cloudquery/cloudquery/commit/0cbe42fa5a210f748137beb0fcb68300c6cc0006))

## [6.24.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.24.1...cli-v6.24.2) (2025-07-24)


### Bug Fixes

* Concurrent map access when reporting remote progress ([#21108](https://github.com/cloudquery/cloudquery/issues/21108)) ([189a8c3](https://github.com/cloudquery/cloudquery/commit/189a8c349f195c82a97289fc13c16fc50b862e5c))

## [6.24.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.24.0...cli-v6.24.1) (2025-07-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.3 ([#21010](https://github.com/cloudquery/cloudquery/issues/21010)) ([c78cff9](https://github.com/cloudquery/cloudquery/commit/c78cff97ca8819ffc58a1ecb9fea7e2a9dbc1ffa))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.4 ([#21104](https://github.com/cloudquery/cloudquery/issues/21104)) ([44f77c8](https://github.com/cloudquery/cloudquery/commit/44f77c883bee4dd9cfc1f71f0cf4675452ed49ae))

## [6.24.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.23.0...cli-v6.24.0) (2025-07-18)


### Features

* Add pre login next step information to CLI ([#21053](https://github.com/cloudquery/cloudquery/issues/21053)) ([1bc8f99](https://github.com/cloudquery/cloudquery/commit/1bc8f9909e7b1dbb3989740fe4bcdd84fefe78b9))
* Support the new OTEL metric format removing the client_id metric point granularity ([#21048](https://github.com/cloudquery/cloudquery/issues/21048)) ([6849749](https://github.com/cloudquery/cloudquery/commit/6849749ce37721cc13b5e41b4599f7de413fdc2b))

## [6.23.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.22.1...cli-v6.23.0) (2025-07-16)


### Features

* Add post login steps in the CLI ([#21052](https://github.com/cloudquery/cloudquery/issues/21052)) ([721c4cd](https://github.com/cloudquery/cloudquery/commit/721c4cd96f64944b59da39775289fbe10c9d90be))

## [6.22.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.22.0...cli-v6.22.1) (2025-07-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.1 ([#20982](https://github.com/cloudquery/cloudquery/issues/20982)) ([5f23857](https://github.com/cloudquery/cloudquery/commit/5f2385702c9a50390b95104b05f5d211032d6d44))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.2 ([#21008](https://github.com/cloudquery/cloudquery/issues/21008)) ([67fc3e2](https://github.com/cloudquery/cloudquery/commit/67fc3e254eac125d19fb962551e543714a2d39dd))

## [6.22.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.21.1...cli-v6.22.0) (2025-07-03)


### Features

* Add error handling and per-table metrics ([#20909](https://github.com/cloudquery/cloudquery/issues/20909)) ([a2d9473](https://github.com/cloudquery/cloudquery/commit/a2d94730cfec43fb7baa8774d78c64326826ea99))

## [6.21.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.21.0...cli-v6.21.1) (2025-07-02)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to b7579e2 ([#20935](https://github.com/cloudquery/cloudquery/issues/20935)) ([aac340d](https://github.com/cloudquery/cloudquery/commit/aac340d4ff8ed9f0ffa14f1d5ae26df7addcb9fc))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.10 ([#20920](https://github.com/cloudquery/cloudquery/issues/20920)) ([93fed18](https://github.com/cloudquery/cloudquery/commit/93fed18d443bee5ab334646b4fc88c2e501cd2e8))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.11 ([#20941](https://github.com/cloudquery/cloudquery/issues/20941)) ([a67fcc5](https://github.com/cloudquery/cloudquery/commit/a67fcc5c8538091e78a9fd40426e1e3ec0d068f5))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.29 ([#20947](https://github.com/cloudquery/cloudquery/issues/20947)) ([af179be](https://github.com/cloudquery/cloudquery/commit/af179be0ef3223c81a30af9bc229149fc64c9bf1))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.13 ([#20912](https://github.com/cloudquery/cloudquery/issues/20912)) ([f9ff32f](https://github.com/cloudquery/cloudquery/commit/f9ff32fd09745385c63d65344c4d3b2d35d732be))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.14 ([#20929](https://github.com/cloudquery/cloudquery/issues/20929)) ([41fbbd0](https://github.com/cloudquery/cloudquery/commit/41fbbd0135018d3d85c2a88987583c96a3b298ff))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.15 ([#20943](https://github.com/cloudquery/cloudquery/issues/20943)) ([c8abdae](https://github.com/cloudquery/cloudquery/commit/c8abdae03fd1d8d20226d0bb3da9cc3fa06cce22))
* **deps:** Update module github.com/go-viper/mapstructure/v2 to v2.3.0 [SECURITY] ([#20919](https://github.com/cloudquery/cloudquery/issues/20919)) ([889d994](https://github.com/cloudquery/cloudquery/commit/889d9943c4b8a3e86c33bdefb2e86a64e4725cc7))

## [6.21.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.5...cli-v6.21.0) (2025-06-23)


### Features

* Configures otel log collector ([#20895](https://github.com/cloudquery/cloudquery/issues/20895)) ([146a279](https://github.com/cloudquery/cloudquery/commit/146a279a3505bd25981a56dbaa4519a96e3d042e))
* Transform table name for DeleteRecord ([#20870](https://github.com/cloudquery/cloudquery/issues/20870)) ([8ce11f6](https://github.com/cloudquery/cloudquery/commit/8ce11f690490ee7a95403c14f7203e4b89dc49a0))

## [6.20.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.4...cli-v6.20.5) (2025-05-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.12 ([#20857](https://github.com/cloudquery/cloudquery/issues/20857)) ([0183d30](https://github.com/cloudquery/cloudquery/commit/0183d30c6cc5861bb179382efe302dd408a20d32))

## [6.20.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.3...cli-v6.20.4) (2025-05-26)


### Bug Fixes

* **deps:** Update module google.golang.org/grpc to v1.72.1 ([#20826](https://github.com/cloudquery/cloudquery/issues/20826)) ([64b1b33](https://github.com/cloudquery/cloudquery/commit/64b1b33da621946f5d156992bc3ccd3b0e692925))

## [6.20.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.2...cli-v6.20.3) (2025-05-24)


### Bug Fixes

* Skip redacting environment variables injected by cloud providers or the CLI ([#20821](https://github.com/cloudquery/cloudquery/issues/20821)) ([3c5cd91](https://github.com/cloudquery/cloudquery/commit/3c5cd914ca58ec04e1edad17721624288f58c399))

## [6.20.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.1...cli-v6.20.2) (2025-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.81.0 ([#20806](https://github.com/cloudquery/cloudquery/issues/20806)) ([567e252](https://github.com/cloudquery/cloudquery/commit/567e2524195d7f15e7d04f1fec2d8839c7735756))

## [6.20.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.20.0...cli-v6.20.1) (2025-05-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.3 ([#20802](https://github.com/cloudquery/cloudquery/issues/20802)) ([2ba2f8e](https://github.com/cloudquery/cloudquery/commit/2ba2f8e59687b329d90bd07461e5ae967e0489f3))
* Timestamp field replacement ([#20809](https://github.com/cloudquery/cloudquery/issues/20809)) ([ee81ce9](https://github.com/cloudquery/cloudquery/commit/ee81ce9d71b5e2a6fbb1fd6b3c56f1835f6be543))

## [6.20.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.19.2...cli-v6.20.0) (2025-05-19)


### Features

* Add 'auto_obfuscate' transformation to basic transformer ([#20728](https://github.com/cloudquery/cloudquery/issues/20728)) ([66cbf0a](https://github.com/cloudquery/cloudquery/commit/66cbf0a36ed751481f6d61417777150a24f312a6))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.2 ([#20778](https://github.com/cloudquery/cloudquery/issues/20778)) ([525352c](https://github.com/cloudquery/cloudquery/commit/525352c3d5ce3dd258358b7396b2cebd6ae3ce87))

## [6.19.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.19.1...cli-v6.19.2) (2025-05-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.27 ([#20757](https://github.com/cloudquery/cloudquery/issues/20757)) ([281a0e4](https://github.com/cloudquery/cloudquery/commit/281a0e43702050786f8424d856dd8509da3480a4))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.28 ([#20759](https://github.com/cloudquery/cloudquery/issues/20759)) ([9aaff23](https://github.com/cloudquery/cloudquery/commit/9aaff23ba9bcaed59db0e56c71a635346eb86a71))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.11 ([#20760](https://github.com/cloudquery/cloudquery/issues/20760)) ([cecaba0](https://github.com/cloudquery/cloudquery/commit/cecaba0df7d6b47c651f850dc36aae4a971d2851))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.0 ([#20729](https://github.com/cloudquery/cloudquery/issues/20729)) ([35e88d7](https://github.com/cloudquery/cloudquery/commit/35e88d7eab95f4f75c8f45092bfcec0e186f71e5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.1 ([#20765](https://github.com/cloudquery/cloudquery/issues/20765)) ([a780ebf](https://github.com/cloudquery/cloudquery/commit/a780ebf3ab39afac488fdded773e0530c3e6f016))

## [6.19.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.19.0...cli-v6.19.1) (2025-05-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.9 ([#20724](https://github.com/cloudquery/cloudquery/issues/20724)) ([f3d4dd0](https://github.com/cloudquery/cloudquery/commit/f3d4dd097c5b2db96a0701e1d43583ce662bd34e))

## [6.19.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.18.2...cli-v6.19.0) (2025-05-06)


### Features

* Redact env secrets from output and logs ([#20691](https://github.com/cloudquery/cloudquery/issues/20691)) ([a913f10](https://github.com/cloudquery/cloudquery/commit/a913f10ea3978f68c76c7c349214d207b56534b6))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.1 ([#20692](https://github.com/cloudquery/cloudquery/issues/20692)) ([50f909e](https://github.com/cloudquery/cloudquery/commit/50f909e8f847d436b973721cf7450e505af72c67))

## [6.18.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.18.1...cli-v6.18.2) (2025-05-01)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 7e4ce0a ([#20668](https://github.com/cloudquery/cloudquery/issues/20668)) ([b57b0d5](https://github.com/cloudquery/cloudquery/commit/b57b0d59aa0ec0ce15e9872e960f3abf10cf3ee5))

## [6.18.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.18.0...cli-v6.18.1) (2025-04-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.10 ([#20631](https://github.com/cloudquery/cloudquery/issues/20631)) ([cf44c01](https://github.com/cloudquery/cloudquery/commit/cf44c01b8f667a2882c63e091844bbfc58730fd7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.0 ([#20636](https://github.com/cloudquery/cloudquery/issues/20636)) ([1ee4f97](https://github.com/cloudquery/cloudquery/commit/1ee4f9766600e018e9afcdeb4aa11a38fccf7c9d))

## [6.18.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.6...cli-v6.18.0) (2025-04-28)


### Features

* Support different formats for time variables ([#20626](https://github.com/cloudquery/cloudquery/issues/20626)) ([4242ce5](https://github.com/cloudquery/cloudquery/commit/4242ce53144d65a070f7f9c300789e1bfe98ef16))

## [6.17.6](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.5...cli-v6.17.6) (2025-04-25)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.78.0 ([#20597](https://github.com/cloudquery/cloudquery/issues/20597)) ([97111d7](https://github.com/cloudquery/cloudquery/commit/97111d7f32985b4ce64151a3282c9f8dfe558a3e))

## [6.17.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.4...cli-v6.17.5) (2025-04-09)


### Bug Fixes

* **deps:** Update Google Golang modules ([#20538](https://github.com/cloudquery/cloudquery/issues/20538)) ([f2dfca3](https://github.com/cloudquery/cloudquery/commit/f2dfca3e40aa80b4ded12542fcaedc35559a292a))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.26 ([#20537](https://github.com/cloudquery/cloudquery/issues/20537)) ([1175bd5](https://github.com/cloudquery/cloudquery/commit/1175bd5dc5918a17e42ad42e24842296f5c4b455))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.77.0 ([#20528](https://github.com/cloudquery/cloudquery/issues/20528)) ([c219c22](https://github.com/cloudquery/cloudquery/commit/c219c2222582bc4a2d048399e8ab8350b2f4e648))

## [6.17.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.3...cli-v6.17.4) (2025-04-03)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.24 ([#20471](https://github.com/cloudquery/cloudquery/issues/20471)) ([d18d129](https://github.com/cloudquery/cloudquery/commit/d18d129ca00561b66cb85a1603bd6acb74ad6a27))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.25 ([#20501](https://github.com/cloudquery/cloudquery/issues/20501)) ([19996da](https://github.com/cloudquery/cloudquery/commit/19996dab336a2a07bf200e007b183bf5ed38d957))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.9 ([#20472](https://github.com/cloudquery/cloudquery/issues/20472)) ([bcb8012](https://github.com/cloudquery/cloudquery/commit/bcb8012ba132382dae1ef49e4d3e2452b08c9861))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.76.0 ([#20499](https://github.com/cloudquery/cloudquery/issues/20499)) ([6c6c75a](https://github.com/cloudquery/cloudquery/commit/6c6c75aabf6c5585c71fcc649714f9f36fd2eefa))

## [6.17.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.2...cli-v6.17.3) (2025-04-01)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 054e65f ([#20463](https://github.com/cloudquery/cloudquery/issues/20463)) ([837f2e5](https://github.com/cloudquery/cloudquery/commit/837f2e552b279126fa49f97f73b1ebfe16bbcfcd))
* Only validate version when Cloudquery Registry is used ([#20459](https://github.com/cloudquery/cloudquery/issues/20459)) ([b45dfb7](https://github.com/cloudquery/cloudquery/commit/b45dfb761c6d5aed1feb91490f69532efc5eb2a2))

## [6.17.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.1...cli-v6.17.2) (2025-03-31)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.8 ([#20457](https://github.com/cloudquery/cloudquery/issues/20457)) ([b94b89c](https://github.com/cloudquery/cloudquery/commit/b94b89cb8ee36e2281b0849ca2309f9fc68fc767))
* **deps:** Update module golang.org/x/net to v0.38.0 ([#20453](https://github.com/cloudquery/cloudquery/issues/20453)) ([b5a4289](https://github.com/cloudquery/cloudquery/commit/b5a4289a5bd83226df147d24edd4955bca148835))
* Replace internal columns if exist on Cloud syncs ([#20456](https://github.com/cloudquery/cloudquery/issues/20456)) ([afad73e](https://github.com/cloudquery/cloudquery/commit/afad73e0fdcd2b875e1a009591a018593b472b95))

## [6.17.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.17.0...cli-v6.17.1) (2025-03-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.2 ([#20434](https://github.com/cloudquery/cloudquery/issues/20434)) ([8db20d6](https://github.com/cloudquery/cloudquery/commit/8db20d6bc12153dc750857fe853ce2e3d95db65c))

## [6.17.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.16.0...cli-v6.17.0) (2025-03-24)


### Features

* Enable time substitution in spec templates ([#20399](https://github.com/cloudquery/cloudquery/issues/20399)). See our [docs](https://docs.cloudquery.io/docs/advanced-topics/environment-variable-substitution#time-variable-substitution-example) for more information. ([b46842d](https://github.com/cloudquery/cloudquery/commit/b46842dd04dea349d3dc0df4798cafd27b9cffc4))


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.2.0 ([#20410](https://github.com/cloudquery/cloudquery/issues/20410)) ([ee081fb](https://github.com/cloudquery/cloudquery/commit/ee081fbb1ab7bd0c4c0955556dc6c76e17d4b9f3))

## [6.16.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.5...cli-v6.16.0) (2025-03-20)


### Features

* Sync Run Progress: Report shard num ([#20386](https://github.com/cloudquery/cloudquery/issues/20386)) ([ceca11c](https://github.com/cloudquery/cloudquery/commit/ceca11c8dd43b94e24cb1df33a725cc9d5f5f87e))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.7 ([#20385](https://github.com/cloudquery/cloudquery/issues/20385)) ([388d88b](https://github.com/cloudquery/cloudquery/commit/388d88ba1618cf8748a42752ad60d7e89d1ba985))
* **deps:** Update module golang.org/x/net to v0.36.0 [SECURITY] ([#20358](https://github.com/cloudquery/cloudquery/issues/20358)) ([66dd378](https://github.com/cloudquery/cloudquery/commit/66dd3785af221a4eb0ab5d1d9820ff5d3ac54198))
* **deps:** Update module golang.org/x/net to v0.37.0 ([#20396](https://github.com/cloudquery/cloudquery/issues/20396)) ([f1b3a8c](https://github.com/cloudquery/cloudquery/commit/f1b3a8cdf5418872a963ad7a999315a46939113d))

## [6.15.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.4...cli-v6.15.5) (2025-03-12)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.1 ([#20311](https://github.com/cloudquery/cloudquery/issues/20311)) ([10f803f](https://github.com/cloudquery/cloudquery/commit/10f803f0555bdc062ccd3c7f30ffeff0746f53ab))

## [6.15.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.3...cli-v6.15.4) (2025-03-06)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.21.3 ([#20287](https://github.com/cloudquery/cloudquery/issues/20287)) ([3284d76](https://github.com/cloudquery/cloudquery/commit/3284d76d8137cc8227bd531e02d98d9a41d2fd9e))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.6 ([#20300](https://github.com/cloudquery/cloudquery/issues/20300)) ([e36fb2d](https://github.com/cloudquery/cloudquery/commit/e36fb2d6fbe737b0c55cd03a0c88557afc186c3e))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.8 ([#20302](https://github.com/cloudquery/cloudquery/issues/20302)) ([1f83a61](https://github.com/cloudquery/cloudquery/commit/1f83a61f55ef93629d4f4b241e6d3df5fdf6de94))

## [6.15.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.2...cli-v6.15.3) (2025-02-19)


### Bug Fixes

* **deps:** Update module google.golang.org/protobuf to v1.36.5 ([#20271](https://github.com/cloudquery/cloudquery/issues/20271)) ([f52e507](https://github.com/cloudquery/cloudquery/commit/f52e5079c1c14f32b2b2b18b3fe6ca1bb9a13f08))
* Test connections to report download errors ([#20265](https://github.com/cloudquery/cloudquery/issues/20265)) ([761078c](https://github.com/cloudquery/cloudquery/commit/761078c8c6eca3036a10064748369da6625db3cd))

## [6.15.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.1...cli-v6.15.2) (2025-02-12)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.7 ([#20255](https://github.com/cloudquery/cloudquery/issues/20255)) ([55fbd29](https://github.com/cloudquery/cloudquery/commit/55fbd296aa1ce614b9ecc783e6e7cacacd1b359d))

## [6.15.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.15.0...cli-v6.15.1) (2025-02-05)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.21.2 ([#20197](https://github.com/cloudquery/cloudquery/issues/20197)) ([65f99bf](https://github.com/cloudquery/cloudquery/commit/65f99bf23d76eb28410d7912183e114160abcc2d))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.23 ([#20216](https://github.com/cloudquery/cloudquery/issues/20216)) ([561f330](https://github.com/cloudquery/cloudquery/commit/561f330a1e9e155c7c412dcaeac617b412cd2fe3))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.6 ([#20206](https://github.com/cloudquery/cloudquery/issues/20206)) ([d84c8b3](https://github.com/cloudquery/cloudquery/commit/d84c8b3dba11b4ebdde6a50816a324eb2ffe43b2))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.4 ([#20218](https://github.com/cloudquery/cloudquery/issues/20218)) ([9276249](https://github.com/cloudquery/cloudquery/commit/9276249f38c54565f25ef02f476b4cf4dc047482))

## [6.15.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.14.1...cli-v6.15.0) (2025-01-30)


### Features

* Passtrough `AWS_`-prefixed environment variables to plugins ([#20194](https://github.com/cloudquery/cloudquery/issues/20194)) ([7c3ad4a](https://github.com/cloudquery/cloudquery/commit/7c3ad4a1c9e88cea5cbe5aef66d35e3723e647d3))

## [6.14.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.14.0...cli-v6.14.1) (2025-01-29)


### Bug Fixes

* **deps:** Update Google Golang modules ([#20160](https://github.com/cloudquery/cloudquery/issues/20160)) ([b83ff56](https://github.com/cloudquery/cloudquery/commit/b83ff5639b01adbd15de0476a029d833932295e8))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.22 ([#20167](https://github.com/cloudquery/cloudquery/issues/20167)) ([81b5b21](https://github.com/cloudquery/cloudquery/commit/81b5b217d0faa1e8f56dd2e47e1fbb1613c72f73))

## [6.14.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.13.0...cli-v6.14.0) (2025-01-21)


### Features

* Publish multiplatform images for Ubuntu ([#20155](https://github.com/cloudquery/cloudquery/issues/20155)) ([e75a972](https://github.com/cloudquery/cloudquery/commit/e75a972495f6c55ac6a0c9c63aa0f4a8f80cfa00))


### Bug Fixes

* Allow overriding API key per plugin in isolated env setting ([#20140](https://github.com/cloudquery/cloudquery/issues/20140)) ([5edd4b0](https://github.com/cloudquery/cloudquery/commit/5edd4b079677067189e43feebf474e8800c26f62))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.5 ([#20150](https://github.com/cloudquery/cloudquery/issues/20150)) ([a405208](https://github.com/cloudquery/cloudquery/commit/a405208aee6e35f1dc67563ca2c6ac6718270765))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.2 ([#20142](https://github.com/cloudquery/cloudquery/issues/20142)) ([75964e3](https://github.com/cloudquery/cloudquery/commit/75964e335f6d293bd60b7ebdf83474373069f2f4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.3 ([#20154](https://github.com/cloudquery/cloudquery/issues/20154)) ([847b6ce](https://github.com/cloudquery/cloudquery/commit/847b6ceefa2f60bad025c501823dbbd16330bfe7))
* **deps:** Update module google.golang.org/protobuf to v1.36.2 ([#20146](https://github.com/cloudquery/cloudquery/issues/20146)) ([16a2363](https://github.com/cloudquery/cloudquery/commit/16a2363a206ed22b5d901d33eb59c374c4ce6f8d))
* **deps:** Update opentelemetry-collector monorepo to v0.116.0 ([#20128](https://github.com/cloudquery/cloudquery/issues/20128)) ([2e7da6c](https://github.com/cloudquery/cloudquery/commit/2e7da6cf3aa6e1c2dd780080aea04ed934775dc1))

## [6.13.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.10...cli-v6.13.0) (2025-01-09)


### Features

* Publish UI Bundle Archive ([#20116](https://github.com/cloudquery/cloudquery/issues/20116)) ([28cfb02](https://github.com/cloudquery/cloudquery/commit/28cfb021db1588f752615dba6ff7a13d8a0f8b29))


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.21.1 ([#20051](https://github.com/cloudquery/cloudquery/issues/20051)) ([761ce8a](https://github.com/cloudquery/cloudquery/commit/761ce8a0b3bfb11732544366e20e12f3bfbbe501))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.4 ([#20036](https://github.com/cloudquery/cloudquery/issues/20036)) ([4c594a0](https://github.com/cloudquery/cloudquery/commit/4c594a0d1212fa4c4a55a28bab74e151da0f8ea0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.6 ([#20047](https://github.com/cloudquery/cloudquery/issues/20047)) ([e0ca8e0](https://github.com/cloudquery/cloudquery/commit/e0ca8e042f7531d305eb925de22bb972a8b136a8))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.0 ([#20127](https://github.com/cloudquery/cloudquery/issues/20127)) ([6638205](https://github.com/cloudquery/cloudquery/commit/6638205f26d27c64ffb9bd686937d677688dc26a))
* **deps:** Update module github.com/fatih/color to v1.18.0 ([#20083](https://github.com/cloudquery/cloudquery/issues/20083)) ([6d632b4](https://github.com/cloudquery/cloudquery/commit/6d632b483be8c314d79ea350baf525c1444beef9))
* **deps:** Update module github.com/getsentry/sentry-go to v0.30.0 ([#20086](https://github.com/cloudquery/cloudquery/issues/20086)) ([8dea500](https://github.com/cloudquery/cloudquery/commit/8dea5003a64c904977df817000b2b4972ba8c019))
* **deps:** Update module github.com/jedib0t/go-pretty/v6 to v6.6.5 ([#20092](https://github.com/cloudquery/cloudquery/issues/20092)) ([b75216c](https://github.com/cloudquery/cloudquery/commit/b75216c4a4c5934ea357129f132c8e16354b2fa7))
* **deps:** Update module github.com/yuin/goldmark to v1.7.8 ([#20101](https://github.com/cloudquery/cloudquery/issues/20101)) ([aefac65](https://github.com/cloudquery/cloudquery/commit/aefac65a1718f35797bfec82dd27395093f85a7f))
* **deps:** Update module go.opentelemetry.io/collector/consumer to v0.114.0 ([#20104](https://github.com/cloudquery/cloudquery/issues/20104)) ([0caed85](https://github.com/cloudquery/cloudquery/commit/0caed85c8f66ad7c1bc7032e0f71f322309c5510))

## [6.12.10](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.9...cli-v6.12.10) (2025-01-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.2 ([#20008](https://github.com/cloudquery/cloudquery/issues/20008)) ([44c32ff](https://github.com/cloudquery/cloudquery/commit/44c32ffe558f49cc01c3737b20557f60cc223065))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.3 ([#20017](https://github.com/cloudquery/cloudquery/issues/20017)) ([1f73c41](https://github.com/cloudquery/cloudquery/commit/1f73c41ef803768dd4e1cb8ad5bbf2367ec8f362))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.4 ([#20005](https://github.com/cloudquery/cloudquery/issues/20005)) ([ce42c41](https://github.com/cloudquery/cloudquery/commit/ce42c4137f9f028301f7880f0dac7e9eb0350c28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.5 ([#20018](https://github.com/cloudquery/cloudquery/issues/20018)) ([f019725](https://github.com/cloudquery/cloudquery/commit/f01972543e11b1176b80cc9ae224adb759b59462))
* **deps:** Update module google.golang.org/protobuf to v1.36.1 ([#20032](https://github.com/cloudquery/cloudquery/issues/20032)) ([93edb66](https://github.com/cloudquery/cloudquery/commit/93edb66aed685c7feb4effa621d0ed952ab6370a))

## [6.12.9](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.8...cli-v6.12.9) (2024-12-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.5 ([#20003](https://github.com/cloudquery/cloudquery/issues/20003)) ([e83c820](https://github.com/cloudquery/cloudquery/commit/e83c8206127ea8cc094752c2e2828ea1ce1ccecb))
* **deps:** Update module golang.org/x/net to v0.33.0 [SECURITY] ([#19975](https://github.com/cloudquery/cloudquery/issues/19975)) ([cfe9e1b](https://github.com/cloudquery/cloudquery/commit/cfe9e1b5a15cd24ec24edc4e2daaf9a4ebd0faf9))

## [6.12.8](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.7...cli-v6.12.8) (2024-12-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.26.1 ([#19972](https://github.com/cloudquery/cloudquery/issues/19972)) ([c18eb97](https://github.com/cloudquery/cloudquery/commit/c18eb97c2fdc61aff1d688bdc69aeea38bcfe065))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.1 ([#19934](https://github.com/cloudquery/cloudquery/issues/19934)) ([0143675](https://github.com/cloudquery/cloudquery/commit/0143675576ac0fe3307669af904a3dc5ad9b00dc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.0 ([#19967](https://github.com/cloudquery/cloudquery/issues/19967)) ([0e7ddb3](https://github.com/cloudquery/cloudquery/commit/0e7ddb3bd0cba7a970ad2635d488d8e427f5ccd0))

## [6.12.7](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.6...cli-v6.12.7) (2024-12-11)


### Bug Fixes

* **deps:** Update github.com/cloudquery/godebouncer digest to 4b59d27 ([#19905](https://github.com/cloudquery/cloudquery/issues/19905)) ([2a6e9bb](https://github.com/cloudquery/cloudquery/commit/2a6e9bb2b72aef0f5d8617208f5124c3c1fa54ba))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.21 ([#19907](https://github.com/cloudquery/cloudquery/issues/19907)) ([3fa7b33](https://github.com/cloudquery/cloudquery/commit/3fa7b33d94d91b6f4c1267721c3bd6fc040795be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.2 ([#19873](https://github.com/cloudquery/cloudquery/issues/19873)) ([1c294aa](https://github.com/cloudquery/cloudquery/commit/1c294aa23b14da8cef9f78ee1a7365e50f304534))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.0 ([#19911](https://github.com/cloudquery/cloudquery/issues/19911)) ([2df1161](https://github.com/cloudquery/cloudquery/commit/2df11619759e8211780274ae870aadb1832411d3))

## [6.12.6](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.5...cli-v6.12.6) (2024-12-04)


### Bug Fixes

* Correctly handle integer conversion in all cases ([#19847](https://github.com/cloudquery/cloudquery/issues/19847)) ([2784100](https://github.com/cloudquery/cloudquery/commit/2784100af58a21c38bd476334059c43630981c6d))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.4 ([#19843](https://github.com/cloudquery/cloudquery/issues/19843)) ([27478fe](https://github.com/cloudquery/cloudquery/commit/27478fef5ba90f53de40ee15e498c16623d5bd00))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.25.6 ([#19845](https://github.com/cloudquery/cloudquery/issues/19845)) ([2f78b2b](https://github.com/cloudquery/cloudquery/commit/2f78b2b9d5c1b5438332443bbe6d4710c94f8a49))

## [6.12.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.4...cli-v6.12.5) (2024-12-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.3 ([#19829](https://github.com/cloudquery/cloudquery/issues/19829)) ([580bfd1](https://github.com/cloudquery/cloudquery/commit/580bfd14e6aa47f72fc21793993d3000b253855a))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.20 ([#19832](https://github.com/cloudquery/cloudquery/issues/19832)) ([47f140f](https://github.com/cloudquery/cloudquery/commit/47f140f5cc5331eedffe1aaea35e8feb9c6b1f6f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.25.4 ([#19833](https://github.com/cloudquery/cloudquery/issues/19833)) ([9ce303e](https://github.com/cloudquery/cloudquery/commit/9ce303ed62e5f788646f5a0b5618f82407077cba))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.25.5 ([#19839](https://github.com/cloudquery/cloudquery/issues/19839)) ([53e2cd8](https://github.com/cloudquery/cloudquery/commit/53e2cd8c052a2d2d33157790214c4b38e77c553b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.1 ([#19834](https://github.com/cloudquery/cloudquery/issues/19834)) ([687cefd](https://github.com/cloudquery/cloudquery/commit/687cefd19d03767cd1d949d5a28db36e618699a8))

## [6.12.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.3...cli-v6.12.4) (2024-12-02)


### Bug Fixes

* Reference latest CLI in top level module ([#19807](https://github.com/cloudquery/cloudquery/issues/19807)) ([911821c](https://github.com/cloudquery/cloudquery/commit/911821c7f488a771697dc93a00f48e1dade234e0))

## [6.12.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.2...cli-v6.12.3) (2024-12-02)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 2d47ceb ([#19794](https://github.com/cloudquery/cloudquery/issues/19794)) ([5af258f](https://github.com/cloudquery/cloudquery/commit/5af258f4400742938b39575792ebdb51ff9471d8))
* Version CLI as v6 per current tag ([#19805](https://github.com/cloudquery/cloudquery/issues/19805)) ([0eea0cb](https://github.com/cloudquery/cloudquery/commit/0eea0cbf2977e71dc6eac50b14d3d6efe68c45ba))

## [6.12.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.1...cli-v6.12.2) (2024-11-29)


### Miscellaneous Chores

* Release 6.12.2 ([4d86593](https://github.com/cloudquery/cloudquery/commit/4d865936c8c4d7495c2f7e55133664c5f573c10d))

## [6.12.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.12.0...cli-v6.12.1) (2024-11-28)


### Bug Fixes

* **deps:** Update alpine Docker tag to v3.20.3 ([#19711](https://github.com/cloudquery/cloudquery/issues/19711)) ([35a825b](https://github.com/cloudquery/cloudquery/commit/35a825b070ee0398ba329c2a7ed1a4215469e60a))

## [6.12.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.11.2...cli-v6.12.0) (2024-11-27)


### Features

* Added licenses ([#19671](https://github.com/cloudquery/cloudquery/issues/19671)) ([4410538](https://github.com/cloudquery/cloudquery/commit/441053874212e5b553338a863bcf57edc6baaa5f))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.3 ([#19604](https://github.com/cloudquery/cloudquery/issues/19604)) ([3d378ea](https://github.com/cloudquery/cloudquery/commit/3d378ea20dba9f2f66416545855b5bd15ee575cf))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.69.0 ([#19677](https://github.com/cloudquery/cloudquery/issues/19677)) ([84cd7bd](https://github.com/cloudquery/cloudquery/commit/84cd7bd0e40b310a4e1db19422c5f9c64ccd515a))
* **deps:** Update module google.golang.org/protobuf to v1.35.2 ([#19636](https://github.com/cloudquery/cloudquery/issues/19636)) ([b0d5d87](https://github.com/cloudquery/cloudquery/commit/b0d5d872aef1eac3aa488dd8895f0a29afa68899))

## [6.11.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.11.1...cli-v6.11.2) (2024-11-14)


### Bug Fixes

* Renames tables before writing summary. ([#19600](https://github.com/cloudquery/cloudquery/issues/19600)) ([9dae964](https://github.com/cloudquery/cloudquery/commit/9dae9647ecd3acf1361813f2a0b70bf2ddd196b3))

## [6.11.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.11.0...cli-v6.11.1) (2024-11-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.25.2 ([#19558](https://github.com/cloudquery/cloudquery/issues/19558)) ([6b25195](https://github.com/cloudquery/cloudquery/commit/6b251954c1718b910617b27a09fd7bd30ea3bf5d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.0 ([#19515](https://github.com/cloudquery/cloudquery/issues/19515)) ([97c6d41](https://github.com/cloudquery/cloudquery/commit/97c6d41cc6962534c4c4cb1d3368dc38e6074383))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.2 ([#19565](https://github.com/cloudquery/cloudquery/issues/19565)) ([7e5fe64](https://github.com/cloudquery/cloudquery/commit/7e5fe6464d39173709107f512bab4da54a687d28))
* **deps:** Update module github.com/rudderlabs/analytics-go/v4 to v4.2.1 ([#19550](https://github.com/cloudquery/cloudquery/issues/19550)) ([31b1fb5](https://github.com/cloudquery/cloudquery/commit/31b1fb51be5a7f8d0fcbaa53ebe34e5a3eec61e9))
* **deps:** Update module google.golang.org/grpc to v1.68.0 ([#19593](https://github.com/cloudquery/cloudquery/issues/19593)) ([9d420c9](https://github.com/cloudquery/cloudquery/commit/9d420c96278fe08c35b37a1afb915baf271dee59))

## [6.11.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.10.0...cli-v6.11.0) (2024-10-25)


### Features

* Add source tables, sync group ID, shard to sync summary ([#19497](https://github.com/cloudquery/cloudquery/issues/19497)) ([22786c7](https://github.com/cloudquery/cloudquery/commit/22786c7a8e6f0d73c031396dfee3a907423edb6d))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.24.1 ([#19463](https://github.com/cloudquery/cloudquery/issues/19463)) ([0723f16](https://github.com/cloudquery/cloudquery/commit/0723f16f742b15d205de76ffb8502e4a0f181f15))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.25.0 ([#19494](https://github.com/cloudquery/cloudquery/issues/19494)) ([1d47795](https://github.com/cloudquery/cloudquery/commit/1d47795e6edbd9d8a0ddebd1e7afc159460bbc8d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.1 ([#19467](https://github.com/cloudquery/cloudquery/issues/19467)) ([7c20418](https://github.com/cloudquery/cloudquery/commit/7c20418bd8fbb5b9a74726c90251fcde9a53b94a))

## [6.10.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.9.0...cli-v6.10.0) (2024-10-21)


### Features

* Add hidden `cq-columns-not-null` flag to `migrate` and `sync` commands ([#19450](https://github.com/cloudquery/cloudquery/issues/19450)) ([54a97f7](https://github.com/cloudquery/cloudquery/commit/54a97f72a93f0d44c15cca3520661ae5ff31ff94))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.0 ([#19423](https://github.com/cloudquery/cloudquery/issues/19423)) ([50ebeb7](https://github.com/cloudquery/cloudquery/commit/50ebeb7b78779281a1e22c79d676e3a14a8f668a))
* Return correct error from transformers pipeline ([#19448](https://github.com/cloudquery/cloudquery/issues/19448)) ([95ba941](https://github.com/cloudquery/cloudquery/commit/95ba941e2f72cc2b6439b14d6bd0584b03695339))
* Stop progress bar when the context is done ([#19449](https://github.com/cloudquery/cloudquery/issues/19449)) ([dbb8c0c](https://github.com/cloudquery/cloudquery/commit/dbb8c0c1e8bc6d283331c7f026e09edd37601780))

## [6.9.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.7...cli-v6.9.0) (2024-10-17)


### Features

* Warn on outdated plugins. ([#19376](https://github.com/cloudquery/cloudquery/issues/19376)) ([a91312d](https://github.com/cloudquery/cloudquery/commit/a91312da7c2c4a66ff4e858722f2a9da30e0133c))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.24.0 ([#19414](https://github.com/cloudquery/cloudquery/issues/19414)) ([5b861f2](https://github.com/cloudquery/cloudquery/commit/5b861f2ad9d8297e8ced24aff99cf998452d822d))

## [6.8.7](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.6...cli-v6.8.7) (2024-10-15)


### Bug Fixes

* Fail if both `--table-metrics-location` and `otel_endpoint` are configured ([#19407](https://github.com/cloudquery/cloudquery/issues/19407)) ([92c8175](https://github.com/cloudquery/cloudquery/commit/92c81752ddc95617c48326df97aea353400525fa))
* Wait for last print of table metrics before exiting ([#19409](https://github.com/cloudquery/cloudquery/issues/19409)) ([7513709](https://github.com/cloudquery/cloudquery/commit/7513709b860ed979ba353e64622f74144265f39c))

## [6.8.6](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.5...cli-v6.8.6) (2024-10-15)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.23.1 ([#19381](https://github.com/cloudquery/cloudquery/issues/19381)) ([ae74028](https://github.com/cloudquery/cloudquery/commit/ae7402870b26682c607235e52b968ef789947fc9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.1 ([#19380](https://github.com/cloudquery/cloudquery/issues/19380)) ([0b37067](https://github.com/cloudquery/cloudquery/commit/0b3706722e10da4e5f065b86927c555df5fd350f))
* Remove constraints from internal fields if needed ([#19403](https://github.com/cloudquery/cloudquery/issues/19403)) ([aeb717a](https://github.com/cloudquery/cloudquery/commit/aeb717ad60971dad1cea5a6e9d9a31ae406fdd2a))

## [6.8.5](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.4...cli-v6.8.5) (2024-10-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.1 ([#19374](https://github.com/cloudquery/cloudquery/issues/19374)) ([20edcab](https://github.com/cloudquery/cloudquery/commit/20edcab862eab41e3e11f8f2568086afcd63b07e))
* Send content type when uploading images ([#19373](https://github.com/cloudquery/cloudquery/issues/19373)) ([d037966](https://github.com/cloudquery/cloudquery/commit/d037966ddbb4a4d800c1a1ba53e42dff607b6ddb))

## [6.8.4](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.3...cli-v6.8.4) (2024-10-12)


### Bug Fixes

* Fix incorrect test-connection result for non-cloud requests. ([#19349](https://github.com/cloudquery/cloudquery/issues/19349)) ([1a7555c](https://github.com/cloudquery/cloudquery/commit/1a7555c5ceb57d57f7c9aa97a55efa218a5e6829))

## [6.8.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.2...cli-v6.8.3) (2024-10-10)


### Bug Fixes

* Auto detect SVG content-type ([#19342](https://github.com/cloudquery/cloudquery/issues/19342)) ([f355be8](https://github.com/cloudquery/cloudquery/commit/f355be8d716819873fce34243717da45b9ae5123))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.22.4 ([#19274](https://github.com/cloudquery/cloudquery/issues/19274)) ([c6eda0c](https://github.com/cloudquery/cloudquery/commit/c6eda0c48a5f9384a55c0a817d54093278930aa9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.64.0 ([#19287](https://github.com/cloudquery/cloudquery/issues/19287)) ([49941ee](https://github.com/cloudquery/cloudquery/commit/49941ee0c985fe6cb88581818064c8152a388304))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.65.0 ([#19322](https://github.com/cloudquery/cloudquery/issues/19322)) ([87a68ea](https://github.com/cloudquery/cloudquery/commit/87a68ea489068a621948112137f987252b83273c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.0 ([#19332](https://github.com/cloudquery/cloudquery/issues/19332)) ([137a232](https://github.com/cloudquery/cloudquery/commit/137a2328637ef226e5dba446b92c2d670f798540))
* **deps:** Update module google.golang.org/grpc to v1.67.0 ([#19255](https://github.com/cloudquery/cloudquery/issues/19255)) ([a154662](https://github.com/cloudquery/cloudquery/commit/a154662f8a18a184e2577c778eaef0239d2e9ada))
* **deps:** Update module google.golang.org/grpc to v1.67.1 ([#19327](https://github.com/cloudquery/cloudquery/issues/19327)) ([5299c4b](https://github.com/cloudquery/cloudquery/commit/5299c4b1545fda1659390d3cc51d8bc363ba8b14))

## [6.8.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.1...cli-v6.8.2) (2024-09-25)


### Bug Fixes

* Fix incorrect location of metrics calculation. ([#19239](https://github.com/cloudquery/cloudquery/issues/19239)) ([1e1c3af](https://github.com/cloudquery/cloudquery/commit/1e1c3af60d18e1ce439a14bf24a7ef7d5e4e0485))

## [6.8.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.8.0...cli-v6.8.1) (2024-09-23)


### Bug Fixes

* Add missing OTEL logs component ([#19220](https://github.com/cloudquery/cloudquery/issues/19220)) ([68310fa](https://github.com/cloudquery/cloudquery/commit/68310fa9909de9ef87139fd3863bc868a33ed2f5))
* Shutdown OTEL receiver after plugins shutdown ([#19221](https://github.com/cloudquery/cloudquery/issues/19221)) ([2582deb](https://github.com/cloudquery/cloudquery/commit/2582deb3cade19e585a5a3c0bfd2a321e50b9d13))

## [6.8.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.7.1...cli-v6.8.0) (2024-09-19)


### Features

* Add sharding support ([#19169](https://github.com/cloudquery/cloudquery/issues/19169)) ([e9dfd0b](https://github.com/cloudquery/cloudquery/commit/e9dfd0bb264e3dbea1c39f2401ae50d3f07ace51))

## [6.7.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.7.0...cli-v6.7.1) (2024-09-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.22.3 ([#19171](https://github.com/cloudquery/cloudquery/issues/19171)) ([c690a76](https://github.com/cloudquery/cloudquery/commit/c690a7683bb27a1f1d0fccd6b0111ee2b8796a7f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.63.0 ([#19176](https://github.com/cloudquery/cloudquery/issues/19176)) ([00b2de0](https://github.com/cloudquery/cloudquery/commit/00b2de08ed424b7dbcc60a143a386c9c42133a70))
* Don't interleave send calls from difference Go routines ([#19209](https://github.com/cloudquery/cloudquery/issues/19209)) ([d6dc789](https://github.com/cloudquery/cloudquery/commit/d6dc7893f16d8a22df1c58642883b49cd059bffe))
* Fix lack of error on destination close. ([#19178](https://github.com/cloudquery/cloudquery/issues/19178)) ([c11ad21](https://github.com/cloudquery/cloudquery/commit/c11ad21d2394eb67ae6e77234553b037eed7d5eb))

## [6.7.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.6.3...cli-v6.7.0) (2024-09-16)


### Features

* Add `install` support for Transformer plugins ([#19166](https://github.com/cloudquery/cloudquery/issues/19166)) ([cc6ca4b](https://github.com/cloudquery/cloudquery/commit/cc6ca4b837d4bc832c70f1bf8d2e0b3b05d69084))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.62.0 ([#19137](https://github.com/cloudquery/cloudquery/issues/19137)) ([ed315d0](https://github.com/cloudquery/cloudquery/commit/ed315d011d6a205e1a8ba851570f8e9533698c52))
* **deps:** Update module google.golang.org/grpc to v1.66.2 ([#19160](https://github.com/cloudquery/cloudquery/issues/19160)) ([8699db3](https://github.com/cloudquery/cloudquery/commit/8699db39ca99eb159b2958b0588717917fd0f509))
* Fix transformers-related hang. ([#19165](https://github.com/cloudquery/cloudquery/issues/19165)) ([e151df2](https://github.com/cloudquery/cloudquery/commit/e151df2d2ee09f4d77f13f8d7e92cb3f092c2b03))

## [6.6.3](https://github.com/cloudquery/cloudquery/compare/cli-v6.6.2...cli-v6.6.3) (2024-09-13)


### Bug Fixes

* Use error string for  analytics events ([#19133](https://github.com/cloudquery/cloudquery/issues/19133)) ([3bd759c](https://github.com/cloudquery/cloudquery/commit/3bd759c81d52bdcfd23bb84dabbeef05d212f2e9))

## [6.6.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.6.1...cli-v6.6.2) (2024-09-06)


### Bug Fixes

* Close Transformers pipeline on both source and destination closes ([#19105](https://github.com/cloudquery/cloudquery/issues/19105)) ([25682d6](https://github.com/cloudquery/cloudquery/commit/25682d6f758c1cac3954e14c060cee8e5650b0b1))

## [6.6.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.6.0...cli-v6.6.1) (2024-09-05)


### Bug Fixes

* Use correct spec path in init command hint ([#19096](https://github.com/cloudquery/cloudquery/issues/19096)) ([dc080dd](https://github.com/cloudquery/cloudquery/commit/dc080dd77ab2d33f29956b10003324cabf9e9fbd))

## [6.6.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.5.0...cli-v6.6.0) (2024-09-04)


### Features

* Implement transformations in migrate cmd. ([#19034](https://github.com/cloudquery/cloudquery/issues/19034)) ([9039e89](https://github.com/cloudquery/cloudquery/commit/9039e89819dd5ef252048727e17cbaf9ca676af0))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 9b4947d ([#19051](https://github.com/cloudquery/cloudquery/issues/19051)) ([153f62b](https://github.com/cloudquery/cloudquery/commit/153f62b9aef6197052ced180567ccbea8ab0aa96))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.22.2 ([#19085](https://github.com/cloudquery/cloudquery/issues/19085)) ([ac9fedd](https://github.com/cloudquery/cloudquery/commit/ac9fedda5a0dbd1ee9a7e40fd6bb942b5711709a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.61.0 ([#19069](https://github.com/cloudquery/cloudquery/issues/19069)) ([bf8ab33](https://github.com/cloudquery/cloudquery/commit/bf8ab3356a44e3fee8e03f68fbc3994471cdb6fa))
* **deps:** Update module google.golang.org/grpc to v1.66.0 ([#19048](https://github.com/cloudquery/cloudquery/issues/19048)) ([4407598](https://github.com/cloudquery/cloudquery/commit/44075986f4ff78177be456f881bc35f179f2f4a6))

## [6.5.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.4.2...cli-v6.5.0) (2024-08-27)


### Features

* Add init command ([#19016](https://github.com/cloudquery/cloudquery/issues/19016)) ([2170360](https://github.com/cloudquery/cloudquery/commit/2170360d65ac0211f572043f77fbf645599cd9d0))

## [6.4.2](https://github.com/cloudquery/cloudquery/compare/cli-v6.4.1...cli-v6.4.2) (2024-08-26)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.8 ([#18942](https://github.com/cloudquery/cloudquery/issues/18942)) ([ef63a46](https://github.com/cloudquery/cloudquery/commit/ef63a466b09b17f2dd6a097e889326818ebf7584))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.9 ([#18962](https://github.com/cloudquery/cloudquery/issues/18962)) ([2f42a19](https://github.com/cloudquery/cloudquery/commit/2f42a19260648b18978ef113306a8debfa3b7083))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.13.0 ([#18979](https://github.com/cloudquery/cloudquery/issues/18979)) ([c489e18](https://github.com/cloudquery/cloudquery/commit/c489e18e602d3cb4ef0ab383216d629dba6e9f7a))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.22.1 ([#19010](https://github.com/cloudquery/cloudquery/issues/19010)) ([2e47604](https://github.com/cloudquery/cloudquery/commit/2e4760405773e97dfbaebee6b3f207baa12b0066))

## [6.4.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.4.0...cli-v6.4.1) (2024-08-15)


### Bug Fixes

* Emit event groups in a format that posthog accepts ([#18936](https://github.com/cloudquery/cloudquery/issues/18936)) ([95ebcb3](https://github.com/cloudquery/cloudquery/commit/95ebcb355a38476530940c47fd7113464fb17d15))

## [6.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.3.0...cli-v6.4.0) (2024-08-13)


### Features

* Enable StateClient usage under docker plugins. ([#18880](https://github.com/cloudquery/cloudquery/issues/18880)) ([2d542da](https://github.com/cloudquery/cloudquery/commit/2d542dac2ad412387ef1cfda48753c181980c634))
* Enable user to override `invocation_id` ([#18878](https://github.com/cloudquery/cloudquery/issues/18878)) ([3af7f5e](https://github.com/cloudquery/cloudquery/commit/3af7f5ee72c1131bb4c8191498dfc50e32546568))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.7 ([#18865](https://github.com/cloudquery/cloudquery/issues/18865)) ([32a17d8](https://github.com/cloudquery/cloudquery/commit/32a17d8138aa3bccb717adab7d1e4405061c7530))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.59.0 ([#18881](https://github.com/cloudquery/cloudquery/issues/18881)) ([8f7667f](https://github.com/cloudquery/cloudquery/commit/8f7667f78c89514203806a458dafcbf3f389e45b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.60.0 ([#18922](https://github.com/cloudquery/cloudquery/issues/18922)) ([7626636](https://github.com/cloudquery/cloudquery/commit/7626636913f7a0b26fb4abd25202697ace7b7132))

## [6.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.2.0...cli-v6.3.0) (2024-08-05)


### Features

* Implement transformations support. ([#18669](https://github.com/cloudquery/cloudquery/issues/18669)) ([2af93ed](https://github.com/cloudquery/cloudquery/commit/2af93ed549499a0d2adf99162d5096d73e64546d))
* Support table name changes on basic transformer. ([#18833](https://github.com/cloudquery/cloudquery/issues/18833)) ([67d3701](https://github.com/cloudquery/cloudquery/commit/67d3701e6e49d6dcbb7844cc654ae8fe2223d6ad))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.6 ([#18828](https://github.com/cloudquery/cloudquery/issues/18828)) ([3a48c89](https://github.com/cloudquery/cloudquery/commit/3a48c8973fcbe48f4d5e02d3829f37077ebb5f62))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.1 ([#18830](https://github.com/cloudquery/cloudquery/issues/18830)) ([605c202](https://github.com/cloudquery/cloudquery/commit/605c2027954f06f8314bad4ebb4f8fb378e7ce93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.0 ([#18839](https://github.com/cloudquery/cloudquery/issues/18839)) ([6b57bca](https://github.com/cloudquery/cloudquery/commit/6b57bca07781db60497006b870d241609ebc8aab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.1 ([#18852](https://github.com/cloudquery/cloudquery/issues/18852)) ([4320340](https://github.com/cloudquery/cloudquery/commit/4320340ac9a0db098696f567956e8b0c721f714c))

## [6.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.1.0...cli-v6.2.0) (2024-08-01)


### Features

* Add `PermissionsNeeded` to `tables` command JSON output ([#18711](https://github.com/cloudquery/cloudquery/issues/18711)) ([70eeea4](https://github.com/cloudquery/cloudquery/commit/70eeea48ceb51b71ee8020ee97d38d0a30f99c4c))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 8a7402a ([#18799](https://github.com/cloudquery/cloudquery/issues/18799)) ([feed49d](https://github.com/cloudquery/cloudquery/commit/feed49d232ebd93cfc84148ba0991adc97321600))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.5 ([#18762](https://github.com/cloudquery/cloudquery/issues/18762)) ([68af9ca](https://github.com/cloudquery/cloudquery/commit/68af9ca27cdc41575569eb60fd80d94b28b591fe))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.21.3 ([#18750](https://github.com/cloudquery/cloudquery/issues/18750)) ([abc54d1](https://github.com/cloudquery/cloudquery/commit/abc54d15a9ede4e88aad3eddfc8fe2b3e11d6e23))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.21.4 ([#18809](https://github.com/cloudquery/cloudquery/issues/18809)) ([4f82b9c](https://github.com/cloudquery/cloudquery/commit/4f82b9caec1ef3e79bb93c76c2cdf67203b47d9b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.56.0 ([#18763](https://github.com/cloudquery/cloudquery/issues/18763)) ([45da614](https://github.com/cloudquery/cloudquery/commit/45da614ef7aaaf83e7820beec5ee33b00e9f5c0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.0 ([#18810](https://github.com/cloudquery/cloudquery/issues/18810)) ([42cc5de](https://github.com/cloudquery/cloudquery/commit/42cc5de457e5734c66d3c0f08ef61b35b2b60ca9))
* **deps:** Update module github.com/docker/docker to v26.1.5+incompatible ([#18806](https://github.com/cloudquery/cloudquery/issues/18806)) ([b564721](https://github.com/cloudquery/cloudquery/commit/b5647210aa6ca7458d2cc60be8e368a7d10225c0))
* **deps:** Update module github.com/schollz/progressbar/v3 to v3.14.5 ([#18807](https://github.com/cloudquery/cloudquery/issues/18807)) ([961c5bd](https://github.com/cloudquery/cloudquery/commit/961c5bdf04f4b27d4b26ce0823b6b944f784a57b))

## [6.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v6.0.1...cli-v6.1.0) (2024-07-30)


### Features

* Add `type_schema` to tables JSON ([#18582](https://github.com/cloudquery/cloudquery/issues/18582)) ([1f7e70d](https://github.com/cloudquery/cloudquery/commit/1f7e70d2652ef3e44e12a7e2e31e983decaf0f05))


### Bug Fixes

* **deps:** Update module github.com/apache/arrow/go/v16 to v17 ([#18657](https://github.com/cloudquery/cloudquery/issues/18657)) ([3ae9b11](https://github.com/cloudquery/cloudquery/commit/3ae9b1148b93939e436a81f4bca2a446945886d6))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.4 ([#18713](https://github.com/cloudquery/cloudquery/issues/18713)) ([cd3879b](https://github.com/cloudquery/cloudquery/commit/cd3879be9fc5594cf1f72cef232e0ca54d0709ac))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.18 ([#18662](https://github.com/cloudquery/cloudquery/issues/18662)) ([2169cec](https://github.com/cloudquery/cloudquery/commit/2169cecb0f6686e01e1c789d09c6661d8ec5ddad))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.19 ([#18666](https://github.com/cloudquery/cloudquery/issues/18666)) ([cf70b57](https://github.com/cloudquery/cloudquery/commit/cf70b57853af4dd4b69be202766d337c1cfe16d7))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.21.0 ([#18712](https://github.com/cloudquery/cloudquery/issues/18712)) ([a84b4dc](https://github.com/cloudquery/cloudquery/commit/a84b4dcee8b37db1fcb4f77d2091d78b106cb259))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.21.1 ([#18715](https://github.com/cloudquery/cloudquery/issues/18715)) ([262e36d](https://github.com/cloudquery/cloudquery/commit/262e36dca0a50b26666e6d7986ca136673dd9b47))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.21.2 ([#18745](https://github.com/cloudquery/cloudquery/issues/18745)) ([bfa032d](https://github.com/cloudquery/cloudquery/commit/bfa032d5a5c7fa8b397af8150e6a9c5630a35f18))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.51.0 ([#18664](https://github.com/cloudquery/cloudquery/issues/18664)) ([c98a04d](https://github.com/cloudquery/cloudquery/commit/c98a04d96e2b7a478da0c335143745d9387a8830))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.52.1 ([#18674](https://github.com/cloudquery/cloudquery/issues/18674)) ([01f8463](https://github.com/cloudquery/cloudquery/commit/01f84633e82f1921a2a5a805d1aa1d5a5a6abac6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.0 ([#18703](https://github.com/cloudquery/cloudquery/issues/18703)) ([2fbc27d](https://github.com/cloudquery/cloudquery/commit/2fbc27d8c1aa066d24611c74099c3e437b821617))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.1 ([#18705](https://github.com/cloudquery/cloudquery/issues/18705)) ([5432049](https://github.com/cloudquery/cloudquery/commit/5432049699370d058b7a28b9be546a4871537756))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.54.0 ([#18717](https://github.com/cloudquery/cloudquery/issues/18717)) ([c8ccd1f](https://github.com/cloudquery/cloudquery/commit/c8ccd1ff6c40ef7385a72669769531c72d9c7128))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.55.0 ([#18742](https://github.com/cloudquery/cloudquery/issues/18742)) ([4045944](https://github.com/cloudquery/cloudquery/commit/4045944b8e9f4414145e6484a62692852ba9b174))
* Improve `--tables-metrics-location` reference docs ([#18699](https://github.com/cloudquery/cloudquery/issues/18699)) ([5b18119](https://github.com/cloudquery/cloudquery/commit/5b18119a4350dcbdef0b1a9c2d10bdcccbdd4950))

## [6.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v6.0.0...cli-v6.0.1) (2024-07-22)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.3 ([#18613](https://github.com/cloudquery/cloudquery/issues/18613)) ([9f1ced6](https://github.com/cloudquery/cloudquery/commit/9f1ced6a4ffc2fd7d6751b671d8b463eb0d0bca5))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.7 ([#18645](https://github.com/cloudquery/cloudquery/issues/18645)) ([91172f4](https://github.com/cloudquery/cloudquery/commit/91172f41222c8affca89a5c596a1576bbfdf2593))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.4 ([#18616](https://github.com/cloudquery/cloudquery/issues/18616)) ([b818bfb](https://github.com/cloudquery/cloudquery/commit/b818bfbcc5c47839e4d00f28615ed7c7016a32df))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.50.0 ([#18642](https://github.com/cloudquery/cloudquery/issues/18642)) ([703b60c](https://github.com/cloudquery/cloudquery/commit/703b60c58851a6c57f23f1e41a188b83e7e384ae))
* Use `invocation_id` instead of `invocation-id` in the CLI logger ([#18641](https://github.com/cloudquery/cloudquery/issues/18641)) ([7c51f70](https://github.com/cloudquery/cloudquery/commit/7c51f70587210a6e625ee7bceb6d2d4a10bef1d8))

## [6.0.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.25.1...cli-v6.0.0) (2024-07-18)


### ⚠ BREAKING CHANGES

* Change `skip_dependent_tables` default from `false` to `true` ([#18191](https://github.com/cloudquery/cloudquery/issues/18191)), to avoid new tables implicitly being synced when added to plugins. See more in the [reference docs](https://docs.cloudquery.io/docs/reference/source-spec#skip_dependent_tables)
* Remove unique constraints in append mode ([#17129](https://github.com/cloudquery/cloudquery/issues/17129)). This should not be breaking for most destinations (based on our tests, only DuckDB since it does not support removal of unique constraints), and will allow syncs to work when append mode is configured and the source schema has a unique constraint on a column.

### Features

* Change `skip_dependent_tables` default from `false` to `true` ([#18191](https://github.com/cloudquery/cloudquery/issues/18191)) ([3c86963](https://github.com/cloudquery/cloudquery/commit/3c86963887983774f5782a1647ae274bdce5dbd6))
* Remove unique constraints in append mode ([#17129](https://github.com/cloudquery/cloudquery/issues/17129)) ([4aeb94e](https://github.com/cloudquery/cloudquery/commit/4aeb94e5b7453797009dba47baaef2f5fe3398fe))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.2 ([#18584](https://github.com/cloudquery/cloudquery/issues/18584)) ([d38ac1b](https://github.com/cloudquery/cloudquery/commit/d38ac1b8f7f7369a1c017bd2b7a477b068346724))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.5 ([#18590](https://github.com/cloudquery/cloudquery/issues/18590)) ([5bfa3ca](https://github.com/cloudquery/cloudquery/commit/5bfa3ca8bbdcf9493777bc607b05473dc808cfc7))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.6 ([#18593](https://github.com/cloudquery/cloudquery/issues/18593)) ([64cbb9a](https://github.com/cloudquery/cloudquery/commit/64cbb9a6415ef689f211549c0fef570d89185132))

## [5.25.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.25.0...cli-v5.25.1) (2024-07-15)


### Bug Fixes

* Allow `plugin install` command to be run with a single-plugin spec ([#18571](https://github.com/cloudquery/cloudquery/issues/18571)) ([4c15f86](https://github.com/cloudquery/cloudquery/commit/4c15f86292f28a2d8466ad15bc0e22979bfe4738))
* Allow `tables` command to be run with a single-plugin spec ([#18542](https://github.com/cloudquery/cloudquery/issues/18542)) ([0ed62e5](https://github.com/cloudquery/cloudquery/commit/0ed62e5a2345d37e975e20d67e5733200f32b654))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.2 ([#18504](https://github.com/cloudquery/cloudquery/issues/18504)) ([2d80936](https://github.com/cloudquery/cloudquery/commit/2d80936e5f952b29f1ddf6267c2331a504a38b2d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.3 ([#18513](https://github.com/cloudquery/cloudquery/issues/18513)) ([d12da90](https://github.com/cloudquery/cloudquery/commit/d12da90f5ca67b8e590c433ad2762d48c499e6aa))

## [5.25.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.24.0...cli-v5.25.0) (2024-07-09)


### Features

* Add support for plugin UI uploads ([#18447](https://github.com/cloudquery/cloudquery/issues/18447)) ([54b829e](https://github.com/cloudquery/cloudquery/commit/54b829e74f5738ae82c3b1a5922d0df1e87ebb33))
* Unhide `--tables-metrics-location` flag, add duration to table ([#18498](https://github.com/cloudquery/cloudquery/issues/18498)) ([83948b5](https://github.com/cloudquery/cloudquery/commit/83948b5da60b18113980a03db9699d41b6d1c723))


### Bug Fixes

* Attempt mitigation of race in tests. ([#18446](https://github.com/cloudquery/cloudquery/issues/18446)) ([f9774c1](https://github.com/cloudquery/cloudquery/commit/f9774c15e591dbcfa6f354aa15368d3aa2bff840))
* **deps:** Update golang.org/x/exp digest to 7f521ea ([#18428](https://github.com/cloudquery/cloudquery/issues/18428)) ([5d18290](https://github.com/cloudquery/cloudquery/commit/5d1829066fa91705ea83ecc6d212b7e64704860d))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.0 ([#18448](https://github.com/cloudquery/cloudquery/issues/18448)) ([a5850e1](https://github.com/cloudquery/cloudquery/commit/a5850e1190e7d40437b3fbcea5c3b8f6b4b059ac))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.1 ([#18478](https://github.com/cloudquery/cloudquery/issues/18478)) ([f58c2b7](https://github.com/cloudquery/cloudquery/commit/f58c2b7a942b7988ec20e04d801a2eb163908d06))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.17 ([#18491](https://github.com/cloudquery/cloudquery/issues/18491)) ([b43fd16](https://github.com/cloudquery/cloudquery/commit/b43fd1602fa41e7df89b1007b119d5796867cc50))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.3 ([#18495](https://github.com/cloudquery/cloudquery/issues/18495)) ([86fac37](https://github.com/cloudquery/cloudquery/commit/86fac370045021e57d9f47f4e7fb06465d6ee0bd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.1 ([#18497](https://github.com/cloudquery/cloudquery/issues/18497)) ([3416eb7](https://github.com/cloudquery/cloudquery/commit/3416eb7d870fb8e9a0132bda3a571a235817a3f6))
* **deps:** Update module github.com/docker/docker to v26.1.4+incompatible ([#18435](https://github.com/cloudquery/cloudquery/issues/18435)) ([4bbaece](https://github.com/cloudquery/cloudquery/commit/4bbaece458403f5b3ee746500651f8b5c39f5d41))
* **deps:** Update module github.com/getsentry/sentry-go to v0.28.1 ([#18436](https://github.com/cloudquery/cloudquery/issues/18436)) ([bb88a05](https://github.com/cloudquery/cloudquery/commit/bb88a05f9d99bb5c466e24ef01806b1c6c8be1b4))
* **deps:** Update module github.com/rs/cors to v1.11.0 [SECURITY] ([#18482](https://github.com/cloudquery/cloudquery/issues/18482)) ([2ab40a3](https://github.com/cloudquery/cloudquery/commit/2ab40a3c2f08a72b8c4bfa3cb258cc7e202352d6))
* **deps:** Update module github.com/schollz/progressbar/v3 to v3.14.4 ([#18437](https://github.com/cloudquery/cloudquery/issues/18437)) ([9c089f5](https://github.com/cloudquery/cloudquery/commit/9c089f512920516dd0d711393597c63d4b9a92a2))
* **deps:** Update module google.golang.org/grpc to v1.65.0 ([#18488](https://github.com/cloudquery/cloudquery/issues/18488)) ([4d6343d](https://github.com/cloudquery/cloudquery/commit/4d6343d68ff64e1585c6c791680360695028b79d))
* Don't close metrics file before last print ([#18499](https://github.com/cloudquery/cloudquery/issues/18499)) ([efb8119](https://github.com/cloudquery/cloudquery/commit/efb8119d2c0d126ddd3200df5c44fd2ebeb61b30))

## [5.24.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.23.4...cli-v5.24.0) (2024-06-27)


### Features

* Add per table sync metrics file flag ([#18397](https://github.com/cloudquery/cloudquery/issues/18397)) ([4fd9c94](https://github.com/cloudquery/cloudquery/commit/4fd9c94b489598f4954063e0874ceac1801974c6))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.0 ([#18415](https://github.com/cloudquery/cloudquery/issues/18415)) ([3f4ef53](https://github.com/cloudquery/cloudquery/commit/3f4ef5366078eebd38ab7c1cc52afc0eaeee08f4))

## [5.23.4](https://github.com/cloudquery/cloudquery/compare/cli-v5.23.3...cli-v5.23.4) (2024-06-26)


### Bug Fixes

* Cache sync event details to track Cmd+C. ([#18409](https://github.com/cloudquery/cloudquery/issues/18409)) ([a4e1a03](https://github.com/cloudquery/cloudquery/commit/a4e1a0335bbd2e784a5eae39604dfd0cdbc99487))

## [5.23.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.23.2...cli-v5.23.3) (2024-06-26)


### Bug Fixes

* Align wording and description with current licensing ([#18371](https://github.com/cloudquery/cloudquery/issues/18371)) ([ba91d48](https://github.com/cloudquery/cloudquery/commit/ba91d4823e4a805620650ff0a82ba44387b7d979))
* Remove identify, group events ([#18406](https://github.com/cloudquery/cloudquery/issues/18406)) ([8a1c95d](https://github.com/cloudquery/cloudquery/commit/8a1c95d682cd7c21e809a09e83f6bfceba6625a0))

## [5.23.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.23.1...cli-v5.23.2) (2024-06-26)


### Bug Fixes

* Remove tracking of start and end of each command ([#18400](https://github.com/cloudquery/cloudquery/issues/18400)) ([0a865ff](https://github.com/cloudquery/cloudquery/commit/0a865ff5dc9615a18bd8fbde96c1b501280331c1))

## [5.23.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.23.0...cli-v5.23.1) (2024-06-25)


### Bug Fixes

* **deps:** Update module github.com/hashicorp/go-retryablehttp to v0.7.7 [SECURITY] ([#18369](https://github.com/cloudquery/cloudquery/issues/18369)) ([1e223bf](https://github.com/cloudquery/cloudquery/commit/1e223bf58529449ab7b30d1a0d046a40a0488cf1))
* Fix hardcoded status property on sync_run_completed. ([#18372](https://github.com/cloudquery/cloudquery/issues/18372)) ([024a7ae](https://github.com/cloudquery/cloudquery/commit/024a7ae0cd1f3bc10b1cf1655b66d641c3226ffb))

## [5.23.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.22.1...cli-v5.23.0) (2024-06-25)


### Features

* Enable {{SYNC_ID}} to be used in `sync_group_id` ([#18364](https://github.com/cloudquery/cloudquery/issues/18364)) ([1fe34a5](https://github.com/cloudquery/cloudquery/commit/1fe34a53502d8d21cf2b44ff8d0c0b175b69f98d))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.2 ([#18333](https://github.com/cloudquery/cloudquery/issues/18333)) ([add2213](https://github.com/cloudquery/cloudquery/commit/add221333b03e7910683a19ca0b6ef17993907c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.6 ([#18340](https://github.com/cloudquery/cloudquery/issues/18340)) ([f284668](https://github.com/cloudquery/cloudquery/commit/f284668c7912ce7191cc5d70f11135874f7d98c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.0 ([#18341](https://github.com/cloudquery/cloudquery/issues/18341)) ([5db9574](https://github.com/cloudquery/cloudquery/commit/5db9574defbd47b798254dacb1f4e466ccfacf74))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.1 ([#18350](https://github.com/cloudquery/cloudquery/issues/18350)) ([8ff8909](https://github.com/cloudquery/cloudquery/commit/8ff89094c231abfbc1cec38f8901a546139f2d01))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.0 ([#18351](https://github.com/cloudquery/cloudquery/issues/18351)) ([9c5bbdc](https://github.com/cloudquery/cloudquery/commit/9c5bbdccebdc2c65df491f70f76483aa0bb1c533))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.1 ([#18352](https://github.com/cloudquery/cloudquery/issues/18352)) ([b31812a](https://github.com/cloudquery/cloudquery/commit/b31812a821233cffa2b9bbc6a7644797f380fa82))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.48.0 ([#18363](https://github.com/cloudquery/cloudquery/issues/18363)) ([61baf97](https://github.com/cloudquery/cloudquery/commit/61baf97d1704878dcb129be56bd6457109b1719a))

## [5.22.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.22.0...cli-v5.22.1) (2024-06-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.4 ([#18299](https://github.com/cloudquery/cloudquery/issues/18299)) ([200480a](https://github.com/cloudquery/cloudquery/commit/200480a04ecaa8a826df2aa86429d1e1c9416f73))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.5 ([#18327](https://github.com/cloudquery/cloudquery/issues/18327)) ([42d5850](https://github.com/cloudquery/cloudquery/commit/42d5850e4d11e49d8567c2b182a3b26409cad150))
* Skip relations of incremental tables from delete stale ([#18239](https://github.com/cloudquery/cloudquery/issues/18239)) ([4c65730](https://github.com/cloudquery/cloudquery/commit/4c657304a666e064b3b9a9eb6d2cc5d46a7eb5af))

## [5.22.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.6...cli-v5.22.0) (2024-06-18)


### Features

* Improve tracking of sync command. ([#18282](https://github.com/cloudquery/cloudquery/issues/18282)) ([9291822](https://github.com/cloudquery/cloudquery/commit/929182284f7978dc150b48637ccd71d5015ba760))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.2 ([#18289](https://github.com/cloudquery/cloudquery/issues/18289)) ([c5b1b3e](https://github.com/cloudquery/cloudquery/commit/c5b1b3ec80d7d3cf7d32514a72942d50b2fbf546))

## [5.21.6](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.5...cli-v5.21.6) (2024-06-17)


### Bug Fixes

* Add name property to team group ([#18283](https://github.com/cloudquery/cloudquery/issues/18283)) ([ee5fdb6](https://github.com/cloudquery/cloudquery/commit/ee5fdb6fccba2d6edc7aea2258fb7183ac8c4881))

## [5.21.5](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.4...cli-v5.21.5) (2024-06-15)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.0 ([#18247](https://github.com/cloudquery/cloudquery/issues/18247)) ([54a3569](https://github.com/cloudquery/cloudquery/commit/54a3569cc242398bdefbfcd28021b9e084b61f74))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.20.1 ([#18280](https://github.com/cloudquery/cloudquery/issues/18280)) ([b4d36e0](https://github.com/cloudquery/cloudquery/commit/b4d36e0cd3249bdf85b0eae5542bbe43074ab56a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.0 ([#18246](https://github.com/cloudquery/cloudquery/issues/18246)) ([b462a91](https://github.com/cloudquery/cloudquery/commit/b462a91c6c260661171b5afc2a0e063202fcde1d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.1 ([#18273](https://github.com/cloudquery/cloudquery/issues/18273)) ([c54ebbf](https://github.com/cloudquery/cloudquery/commit/c54ebbfadcaac9f5f9085681dd5e4065b494dc74))
* **deps:** Update module google.golang.org/protobuf to v1.34.2 ([#18275](https://github.com/cloudquery/cloudquery/issues/18275)) ([9f5307a](https://github.com/cloudquery/cloudquery/commit/9f5307af60c1f9056a50ecde5f043bd2d8e6afbc))

## [5.21.4](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.3...cli-v5.21.4) (2024-06-14)


### Bug Fixes

* Add groupType to team Group event ([#18240](https://github.com/cloudquery/cloudquery/issues/18240)) ([18f962c](https://github.com/cloudquery/cloudquery/commit/18f962cf7c6702b295f5ed5a0115369ee002710d))
* When a config file is missing, prompt the user to select run `cloudquery switch &lt;team&gt;` ([#18225](https://github.com/cloudquery/cloudquery/issues/18225)) ([865a989](https://github.com/cloudquery/cloudquery/commit/865a989ba59cf9585283440c34bf4747e213e469))

## [5.21.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.2...cli-v5.21.3) (2024-06-11)


### Bug Fixes

* Don't print rudderstack logs ([#18215](https://github.com/cloudquery/cloudquery/issues/18215)) ([f013215](https://github.com/cloudquery/cloudquery/commit/f0132151acd3fa24cbfbc32d3827881072ec7e75))

## [5.21.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.1...cli-v5.21.2) (2024-06-11)


### Bug Fixes

* Isolate env variables in `test-connection` command if necessary ([#18200](https://github.com/cloudquery/cloudquery/issues/18200)) ([e23ce4a](https://github.com/cloudquery/cloudquery/commit/e23ce4a715912794f2326f8bb0d9ff512712880b))

## [5.21.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.21.0...cli-v5.21.1) (2024-06-11)


### Bug Fixes

* Use plain email string for user email ([#18208](https://github.com/cloudquery/cloudquery/issues/18208)) ([6c396a2](https://github.com/cloudquery/cloudquery/commit/6c396a22db97d3d006bd8a0a10f9d0bcec944fda))

## [5.21.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.5...cli-v5.21.0) (2024-06-11)


### Features

* Track login, sync started, sync ended, generic command start, end events ([#18128](https://github.com/cloudquery/cloudquery/issues/18128)) ([2802209](https://github.com/cloudquery/cloudquery/commit/2802209621f2f8de0311e0768a31989c3886d94c))

## [5.20.5](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.4...cli-v5.20.5) (2024-06-06)


### Bug Fixes

* Check if `CQ_ANALYTICS_HOST` exists to determine if a custom host is set ([#18124](https://github.com/cloudquery/cloudquery/issues/18124)) ([c6f5bbf](https://github.com/cloudquery/cloudquery/commit/c6f5bbf5d59052ac92e9109352a047be9c62c468))
* Progressbar related error when `log-console` option is used ([#18161](https://github.com/cloudquery/cloudquery/issues/18161)) ([bbac469](https://github.com/cloudquery/cloudquery/commit/bbac469cc20bcef6dc963c251288729347499f71))

## [5.20.4](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.3...cli-v5.20.4) (2024-06-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.18 ([#18096](https://github.com/cloudquery/cloudquery/issues/18096)) ([3a37192](https://github.com/cloudquery/cloudquery/commit/3a37192a7d0764c6f6d7331365d36d1597d1e417))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.1 ([#18076](https://github.com/cloudquery/cloudquery/issues/18076)) ([7cd7012](https://github.com/cloudquery/cloudquery/commit/7cd70128389844d0221f7dce7102375f8931ef77))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.2 ([#18113](https://github.com/cloudquery/cloudquery/issues/18113)) ([508347b](https://github.com/cloudquery/cloudquery/commit/508347b8d2168564f69ccb33171f290267647c12))

## [5.20.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.2...cli-v5.20.3) (2024-05-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.17 ([#18052](https://github.com/cloudquery/cloudquery/issues/18052)) ([1cf41f1](https://github.com/cloudquery/cloudquery/commit/1cf41f1f45e887aa79e767bdfacaee9cb937a647))
* Pin alpine version in CLI Dockerfile ([#18051](https://github.com/cloudquery/cloudquery/issues/18051)) ([0e7ff24](https://github.com/cloudquery/cloudquery/commit/0e7ff242a078e8a2c9dac2596950c8a245b90fbb))

## [5.20.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.1...cli-v5.20.2) (2024-05-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.16 ([#18041](https://github.com/cloudquery/cloudquery/issues/18041)) ([9d62b39](https://github.com/cloudquery/cloudquery/commit/9d62b39f2ceaef4c61920f221f9bba1f3a1bf808))
* Remove outdated login hint message ([#18044](https://github.com/cloudquery/cloudquery/issues/18044)) ([6b5a9a5](https://github.com/cloudquery/cloudquery/commit/6b5a9a5a3ff8eb777697c52f180868d9ecfe3e90))

## [5.20.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.20.0...cli-v5.20.1) (2024-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.14 ([#18018](https://github.com/cloudquery/cloudquery/issues/18018)) ([ff3d6b6](https://github.com/cloudquery/cloudquery/commit/ff3d6b62707ed0979d1e930fcc3f0866643de3f5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.1 ([#18026](https://github.com/cloudquery/cloudquery/issues/18026)) ([364307c](https://github.com/cloudquery/cloudquery/commit/364307c5a7e954cc3521498678e3aa658eb4937a))

## [5.20.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.19.0...cli-v5.20.0) (2024-05-20)


### Features

* Test connection using dedicated endpoint ([#17993](https://github.com/cloudquery/cloudquery/issues/17993)) ([0baae95](https://github.com/cloudquery/cloudquery/commit/0baae952587008952f8a9208d6ba1817621b87db))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.11.2 ([#17995](https://github.com/cloudquery/cloudquery/issues/17995)) ([9bc2353](https://github.com/cloudquery/cloudquery/commit/9bc2353b948f70d0701125f3192adab8c9f60407))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.13 ([#18001](https://github.com/cloudquery/cloudquery/issues/18001)) ([042f3b8](https://github.com/cloudquery/cloudquery/commit/042f3b865407a0a5a7d079c758de360bb6fa62b1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.2 ([#18000](https://github.com/cloudquery/cloudquery/issues/18000)) ([5fc0f46](https://github.com/cloudquery/cloudquery/commit/5fc0f46ce912a6b5c1d232b405ca6f2a30584461))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.0 ([#18014](https://github.com/cloudquery/cloudquery/issues/18014)) ([20592c8](https://github.com/cloudquery/cloudquery/commit/20592c8ba2a2da05a6dac60701e821fc0623bf60))

## [5.19.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.18.2...cli-v5.19.0) (2024-05-17)


### Features

* Sync Metadata table ([#17842](https://github.com/cloudquery/cloudquery/issues/17842)) ([377bde2](https://github.com/cloudquery/cloudquery/commit/377bde22106053364a48614cad481ff8057e21ca))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.1 ([#17965](https://github.com/cloudquery/cloudquery/issues/17965)) ([d652b81](https://github.com/cloudquery/cloudquery/commit/d652b81e18a35d122280ee1e59c601d7b1a0e607))
* Remove JSON schema validation warnings ([#17994](https://github.com/cloudquery/cloudquery/issues/17994)) ([7a7ff25](https://github.com/cloudquery/cloudquery/commit/7a7ff25f26b376eb592400b99dd0746c7599c8ae))

## [5.18.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.18.1...cli-v5.18.2) (2024-05-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.10.0 ([#17909](https://github.com/cloudquery/cloudquery/issues/17909)) ([3771f95](https://github.com/cloudquery/cloudquery/commit/3771f95a6b73dcb0d252a7fbef264d3beebc5380))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.11.0 ([#17915](https://github.com/cloudquery/cloudquery/issues/17915)) ([8361550](https://github.com/cloudquery/cloudquery/commit/8361550e38ed7f64bb2d712a69617b057e180c9a))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.11.1 ([#17943](https://github.com/cloudquery/cloudquery/issues/17943)) ([8b9ec39](https://github.com/cloudquery/cloudquery/commit/8b9ec394d39726a76986906a56527f9d0a6230ae))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.9.2 ([#17894](https://github.com/cloudquery/cloudquery/issues/17894)) ([505d386](https://github.com/cloudquery/cloudquery/commit/505d386435e3eaa71082d9f5ecfe8cb28cc56130))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.12 ([#17901](https://github.com/cloudquery/cloudquery/issues/17901)) ([a4bdd27](https://github.com/cloudquery/cloudquery/commit/a4bdd275b4199d16ad2f92f4570f607c1467b900))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.0 ([#17917](https://github.com/cloudquery/cloudquery/issues/17917)) ([81f2506](https://github.com/cloudquery/cloudquery/commit/81f25061a461a025595aa0b4ed4bf992f53e67be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.1 ([#17941](https://github.com/cloudquery/cloudquery/issues/17941)) ([b112a67](https://github.com/cloudquery/cloudquery/commit/b112a6798245d12ef82da532504a500c610cac10))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.0 ([#17951](https://github.com/cloudquery/cloudquery/issues/17951)) ([f5befb1](https://github.com/cloudquery/cloudquery/commit/f5befb1fba1089d78c594c39064466795c53a86e))
* **deps:** Update module google.golang.org/protobuf to v1.34.1 ([#17947](https://github.com/cloudquery/cloudquery/issues/17947)) ([737b52b](https://github.com/cloudquery/cloudquery/commit/737b52bd39370312fc0ced3a152695248197e08c))
* Do not combine source and destination warnings and errors ([#17914](https://github.com/cloudquery/cloudquery/issues/17914)) ([31a9b43](https://github.com/cloudquery/cloudquery/commit/31a9b4311b8539c5dcb9aecb72e42f0d03e47c7b))

## [5.18.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.18.0...cli-v5.18.1) (2024-05-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.10 ([#17861](https://github.com/cloudquery/cloudquery/issues/17861)) ([93e381f](https://github.com/cloudquery/cloudquery/commit/93e381f2e0684ab54b7f51d33ad42457f5051829))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.1 ([#17865](https://github.com/cloudquery/cloudquery/issues/17865)) ([a532364](https://github.com/cloudquery/cloudquery/commit/a532364842076cbfadbf146ab18634607a693ddf))
* **deps:** Update module google.golang.org/protobuf to v1.34.0 ([#17854](https://github.com/cloudquery/cloudquery/issues/17854)) ([308d61d](https://github.com/cloudquery/cloudquery/commit/308d61d3796e38837c2261dadcaf011958a9d6a5))
* **deps:** Upgrade `github.com/apache/arrow/go` to `v16` ([#17889](https://github.com/cloudquery/cloudquery/issues/17889)) ([98b2634](https://github.com/cloudquery/cloudquery/commit/98b2634b1295f0a071acc5146e7672b7d22e316b))

## [5.18.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.17.1...cli-v5.18.0) (2024-04-30)


### Features

* Add log message at end of sync with stats ([#17826](https://github.com/cloudquery/cloudquery/issues/17826)) ([cce9b36](https://github.com/cloudquery/cloudquery/commit/cce9b368f836f3a81c6ea8a8779f625ac134d71e))

## [5.17.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.17.0...cli-v5.17.1) (2024-04-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.0 ([#17796](https://github.com/cloudquery/cloudquery/issues/17796)) ([1622575](https://github.com/cloudquery/cloudquery/commit/1622575f1eb776cafc637573010fd66f85877079))

## [5.17.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.16.1...cli-v5.17.0) (2024-04-23)


### Features

* Updating addon_download cli cmd docs ([#17774](https://github.com/cloudquery/cloudquery/issues/17774)) ([ef8e049](https://github.com/cloudquery/cloudquery/commit/ef8e0499cab2cd96da0f0a75e17330c7dd7cd384))

## [5.16.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.16.0...cli-v5.16.1) (2024-04-23)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.39.1 ([#17760](https://github.com/cloudquery/cloudquery/issues/17760)) ([7f6faad](https://github.com/cloudquery/cloudquery/commit/7f6faad99e6678d17d449d0da18e0340a2537848))

## [5.16.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.15.3...cli-v5.16.0) (2024-04-22)


### Features

* Add sync group ID destination spec configuration ([#17683](https://github.com/cloudquery/cloudquery/issues/17683)) ([d49014c](https://github.com/cloudquery/cloudquery/commit/d49014c901d2a93fcb9c2205d6416f135b3be03a))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.39.0 ([#17710](https://github.com/cloudquery/cloudquery/issues/17710)) ([e6b3986](https://github.com/cloudquery/cloudquery/commit/e6b39865d674cefb5b001a1c97a25779246087b5))

## [5.15.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.15.2...cli-v5.15.3) (2024-04-19)


### Bug Fixes

* **deps:** Update module github.com/docker/docker to v26.0.2+incompatible [SECURITY] ([#17699](https://github.com/cloudquery/cloudquery/issues/17699)) ([2d964d0](https://github.com/cloudquery/cloudquery/commit/2d964d0bfeb8fdb0dcde67360f02f5aa5348d9a8))

## [5.15.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.15.1...cli-v5.15.2) (2024-04-17)


### Bug Fixes

* Don't panic on invalid API key ([#17672](https://github.com/cloudquery/cloudquery/issues/17672)) ([730d78d](https://github.com/cloudquery/cloudquery/commit/730d78d0ff8e2642a84f323c098d61cf391736e9))

## [5.15.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.15.0...cli-v5.15.1) (2024-04-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.14 ([#17658](https://github.com/cloudquery/cloudquery/issues/17658)) ([478eb9c](https://github.com/cloudquery/cloudquery/commit/478eb9c03f764322402703b3975b71b7086a5dea))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.15 ([#17659](https://github.com/cloudquery/cloudquery/issues/17659)) ([58586d0](https://github.com/cloudquery/cloudquery/commit/58586d012a8f4f38b0a693dcbd46d2340bb72a61))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.1 ([#17610](https://github.com/cloudquery/cloudquery/issues/17610)) ([a12d17b](https://github.com/cloudquery/cloudquery/commit/a12d17b6f93ef5379b0c11d1338f02dad28f1914))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.2 ([#17656](https://github.com/cloudquery/cloudquery/issues/17656)) ([058910b](https://github.com/cloudquery/cloudquery/commit/058910bcb37a6130deb55720a4a1afaec123a319))

## [5.15.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.14.1...cli-v5.15.0) (2024-04-10)


### Features

* Add filter flag to tables command ([#17584](https://github.com/cloudquery/cloudquery/issues/17584)) ([591f635](https://github.com/cloudquery/cloudquery/commit/591f635707789c42c34499004f7c904da37fc5c9))


### Bug Fixes

* Get team for API tokens ([#17580](https://github.com/cloudquery/cloudquery/issues/17580)) ([9cbabbc](https://github.com/cloudquery/cloudquery/commit/9cbabbcc42734e4927925fb3a26932d54f929176))

## [5.14.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.14.0...cli-v5.14.1) (2024-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.9 ([#17565](https://github.com/cloudquery/cloudquery/issues/17565)) ([2332df8](https://github.com/cloudquery/cloudquery/commit/2332df8e7522b291f5b3abb5829c6262112f56fe))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.0 ([#17554](https://github.com/cloudquery/cloudquery/issues/17554)) ([edb6f06](https://github.com/cloudquery/cloudquery/commit/edb6f066c3a3675f5bfca3e492eba3aeb31e770b))

## [5.14.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.13.1...cli-v5.14.0) (2024-04-05)


### Features

* Add `validate-config` command ([#17530](https://github.com/cloudquery/cloudquery/issues/17530)) ([959c5f7](https://github.com/cloudquery/cloudquery/commit/959c5f773a0f338284691a1e4b4747edd98c0949))
* Expose `test-connection` command in docs ([#17308](https://github.com/cloudquery/cloudquery/issues/17308)) ([709a4c9](https://github.com/cloudquery/cloudquery/commit/709a4c93946bdae535ae37f7a6095e7165606895))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.8 ([#17482](https://github.com/cloudquery/cloudquery/issues/17482)) ([b37d109](https://github.com/cloudquery/cloudquery/commit/b37d109f963fe1297437559ca2a5b1e79a7a9400))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.4 ([#17485](https://github.com/cloudquery/cloudquery/issues/17485)) ([f370de4](https://github.com/cloudquery/cloudquery/commit/f370de449e61244398e6f413b973cbfa15c019a6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.5 ([#17526](https://github.com/cloudquery/cloudquery/issues/17526)) ([554c499](https://github.com/cloudquery/cloudquery/commit/554c499eb9bc9f98f6f3dc4be23fd02049f48dcd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.37.0 ([#17532](https://github.com/cloudquery/cloudquery/issues/17532)) ([8080970](https://github.com/cloudquery/cloudquery/commit/8080970f40d22b6bc9db4c359780c744b476bb02))

## [5.13.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.13.0...cli-v5.13.1) (2024-04-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.9.1 ([#17478](https://github.com/cloudquery/cloudquery/issues/17478)) ([f04c376](https://github.com/cloudquery/cloudquery/commit/f04c376b241aee0c94aa09c5ffcb25cdfc907c38))

## [5.13.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.12.1...cli-v5.13.0) (2024-04-02)


### Features

* Add local sync summary ([#17112](https://github.com/cloudquery/cloudquery/issues/17112)) ([d98f544](https://github.com/cloudquery/cloudquery/commit/d98f544b87b27d15f769596c5218c3f1f5b3c8e4))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to a685a6e ([#17429](https://github.com/cloudquery/cloudquery/issues/17429)) ([093bc86](https://github.com/cloudquery/cloudquery/commit/093bc86544890918f8a7d8d15357f7103ce47106))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.13 ([#17444](https://github.com/cloudquery/cloudquery/issues/17444)) ([da276fe](https://github.com/cloudquery/cloudquery/commit/da276fe64c46ec0a5f182c83ebc32a90d55f5d50))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.6 ([#17446](https://github.com/cloudquery/cloudquery/issues/17446)) ([cd73a0a](https://github.com/cloudquery/cloudquery/commit/cd73a0a8fd881658694e3fd2434fe6704578d2a7))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.7 ([#17447](https://github.com/cloudquery/cloudquery/issues/17447)) ([48665fb](https://github.com/cloudquery/cloudquery/commit/48665fbe8962567523fabcd2fbf6d4d344482bd6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.2 ([#17450](https://github.com/cloudquery/cloudquery/issues/17450)) ([2947506](https://github.com/cloudquery/cloudquery/commit/294750650269f8191c6dfff060c4d3a546405763))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.3 ([#17456](https://github.com/cloudquery/cloudquery/issues/17456)) ([020865a](https://github.com/cloudquery/cloudquery/commit/020865a6fde8c896947a844021f0cd7daeb01b06))

## [5.12.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.12.0...cli-v5.12.1) (2024-03-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.9.0 ([#17370](https://github.com/cloudquery/cloudquery/issues/17370)) ([ec23e09](https://github.com/cloudquery/cloudquery/commit/ec23e09995081abac2f0a0745f8008a2c9bc2006))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.1 ([#17372](https://github.com/cloudquery/cloudquery/issues/17372)) ([aaf6187](https://github.com/cloudquery/cloudquery/commit/aaf61873ae5d2e01ea5f3b8b319e4f79afb7b29c))

## [5.12.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.11.0...cli-v5.12.0) (2024-03-26)


### Features

* Add `is_incremental` to json Table Output  ([#17306](https://github.com/cloudquery/cloudquery/issues/17306)) ([1ed86a6](https://github.com/cloudquery/cloudquery/commit/1ed86a6948b92af2b9d39d6718e5eba11492eec7))
* Pass the given spec to the `tables` handler of the plugin ([#17235](https://github.com/cloudquery/cloudquery/issues/17235)) ([72d967b](https://github.com/cloudquery/cloudquery/commit/72d967bac74721e6f0dab9b13b1b16e2b7ad4d2e))
* Support Sending the `sync_id` to plugins ([#17236](https://github.com/cloudquery/cloudquery/issues/17236)) ([d70d993](https://github.com/cloudquery/cloudquery/commit/d70d993413fcfc4988bd6ba51f744fce89aca038))


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 92878fa ([#16718](https://github.com/cloudquery/cloudquery/issues/16718)) ([7fe8588](https://github.com/cloudquery/cloudquery/commit/7fe858818fe1f88fcca6304c873a4614767a57b9))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.5 ([#17324](https://github.com/cloudquery/cloudquery/issues/17324)) ([6576a7a](https://github.com/cloudquery/cloudquery/commit/6576a7ae1d281c19182b21db98f6194ad9384e91))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.35.0 ([#17299](https://github.com/cloudquery/cloudquery/issues/17299)) ([524ba20](https://github.com/cloudquery/cloudquery/commit/524ba202801c2ae1eb59a5b462a5efc62d1b4000))
* **deps:** Update module github.com/docker/docker to v25.0.5+incompatible [SECURITY] ([#17287](https://github.com/cloudquery/cloudquery/issues/17287)) ([975667e](https://github.com/cloudquery/cloudquery/commit/975667eb64198fe10911e450aaadb3e2a1daa642))
* Ensure login callback is only handled once ([#17331](https://github.com/cloudquery/cloudquery/issues/17331)) ([3bdfc96](https://github.com/cloudquery/cloudquery/commit/3bdfc96eab5d99ee6e46145d235c6afa6642f36b))

## [5.11.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.10.0...cli-v5.11.0) (2024-03-18)


### Features

* Update sync test connection status ([#17212](https://github.com/cloudquery/cloudquery/issues/17212)) ([322140d](https://github.com/cloudquery/cloudquery/commit/322140d44261ef78dcfe93ed33f33a5a1d70b7ae))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.8.0 ([#17216](https://github.com/cloudquery/cloudquery/issues/17216)) ([5dfe943](https://github.com/cloudquery/cloudquery/commit/5dfe94332e574d3d1a2f32bb9a3e4d259ff48b00))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.8.1 ([#17227](https://github.com/cloudquery/cloudquery/issues/17227)) ([0b92542](https://github.com/cloudquery/cloudquery/commit/0b925425c47a3af703193091bc4ea5d01d70793f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.3 ([#17219](https://github.com/cloudquery/cloudquery/issues/17219)) ([b5e5c19](https://github.com/cloudquery/cloudquery/commit/b5e5c190a47191e3792843ba3b1d7b0cd5d6522f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.4 ([#17228](https://github.com/cloudquery/cloudquery/issues/17228)) ([8a051f3](https://github.com/cloudquery/cloudquery/commit/8a051f36f57b99f92d873a22d2e5f72c36a8e32c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.0 ([#17203](https://github.com/cloudquery/cloudquery/issues/17203)) ([4b128b6](https://github.com/cloudquery/cloudquery/commit/4b128b6722dea883d66458f2f3c831184926353d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.1 ([#17220](https://github.com/cloudquery/cloudquery/issues/17220)) ([08d4950](https://github.com/cloudquery/cloudquery/commit/08d49504aee10f6883e1bd4f7e1102a274c8ee81))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.2 ([#17229](https://github.com/cloudquery/cloudquery/issues/17229)) ([41ed721](https://github.com/cloudquery/cloudquery/commit/41ed721cfa435a4937f3022501dd4d45a3a880b0))

## [5.10.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.9.0...cli-v5.10.0) (2024-03-15)


### Features

* Add `test-connection` command ([#17086](https://github.com/cloudquery/cloudquery/issues/17086)) ([a2bf632](https://github.com/cloudquery/cloudquery/commit/a2bf632e8c57a26f3b85e758ec2a81a5be4b2f32))

## [5.9.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.8.3...cli-v5.9.0) (2024-03-12)


### Features

* Add `invocation-id` to all log statements ([#17087](https://github.com/cloudquery/cloudquery/issues/17087)) ([7154f9e](https://github.com/cloudquery/cloudquery/commit/7154f9eb9fcc55e0e034ffa6dbfbedc31c6f7257))


### Bug Fixes

* **deps:** Update Google Golang modules ([#17094](https://github.com/cloudquery/cloudquery/issues/17094)) ([7055ebf](https://github.com/cloudquery/cloudquery/commit/7055ebf3c4ef3f952e461b243b8b2b57d1e681f9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.1 ([#17044](https://github.com/cloudquery/cloudquery/issues/17044)) ([d3592e7](https://github.com/cloudquery/cloudquery/commit/d3592e7f3ae600655778eb508aeccfa4e5b74e8c))

## [5.8.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.8.2...cli-v5.8.3) (2024-03-05)


### Bug Fixes

* Enable docker API negotiation ([#17033](https://github.com/cloudquery/cloudquery/issues/17033)) ([6b4561b](https://github.com/cloudquery/cloudquery/commit/6b4561b8cb6477533628aa4a6b28dee9cfba03a3))

## [5.8.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.8.1...cli-v5.8.2) (2024-03-05)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.2 ([#17018](https://github.com/cloudquery/cloudquery/issues/17018)) ([9fe5772](https://github.com/cloudquery/cloudquery/commit/9fe5772f2738216e167c5d9fe370abcac802c8ed))

## [5.8.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.8.0...cli-v5.8.1) (2024-03-04)


### Bug Fixes

* Pass HOME env variable through to plugins ([#17004](https://github.com/cloudquery/cloudquery/issues/17004)) ([5c2fb36](https://github.com/cloudquery/cloudquery/commit/5c2fb3688a88cd29641aff0446e57e2d0a6e0485))

## [5.8.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.7.1...cli-v5.8.0) (2024-03-01)


### Features

* Publish ubuntu-based CLI image ([#16989](https://github.com/cloudquery/cloudquery/issues/16989)) ([dc1126f](https://github.com/cloudquery/cloudquery/commit/dc1126fa767fda09f06f033e206b113c90c4f0cf))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 814bf88 ([#16977](https://github.com/cloudquery/cloudquery/issues/16977)) ([d4d0e81](https://github.com/cloudquery/cloudquery/commit/d4d0e8138ec10e2c27eb0bf83e88905e838570d0))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to df926f6 ([#16981](https://github.com/cloudquery/cloudquery/issues/16981)) ([4d6cef9](https://github.com/cloudquery/cloudquery/commit/4d6cef9134401b9a6fcd60e70683f1992e526c4d))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.1 ([#16988](https://github.com/cloudquery/cloudquery/issues/16988)) ([d243152](https://github.com/cloudquery/cloudquery/commit/d243152b783d0438ae35493157fc75750b888171))

## [5.7.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.7.0...cli-v5.7.1) (2024-02-29)


### Bug Fixes

* Clean env prefixes for cloud syncs ([#16967](https://github.com/cloudquery/cloudquery/issues/16967)) ([df2b58f](https://github.com/cloudquery/cloudquery/commit/df2b58f564a53cb042e0382a8e845c1326127b28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.31.0 ([#16899](https://github.com/cloudquery/cloudquery/issues/16899)) ([2fac27a](https://github.com/cloudquery/cloudquery/commit/2fac27a2e3e789f6152b643c0af1c97ee95c4745))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.0 ([#16957](https://github.com/cloudquery/cloudquery/issues/16957)) ([8ffe2fe](https://github.com/cloudquery/cloudquery/commit/8ffe2fe13a11144cc4f463b01ede1d59c49fcc96))
* Ensure not adding duplicate CQ columns ([#16968](https://github.com/cloudquery/cloudquery/issues/16968)) ([d2a08c3](https://github.com/cloudquery/cloudquery/commit/d2a08c38cdbbc96cd17c9902aafa701b023fcd57))

## [5.7.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.6.0...cli-v5.7.0) (2024-02-27)


### Features

* Add support for Private docker registries ([#16837](https://github.com/cloudquery/cloudquery/issues/16837)) ([25d2689](https://github.com/cloudquery/cloudquery/commit/25d26893f75c2a29850183b5129a5d75e4db3654))

## [5.6.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.7...cli-v5.6.0) (2024-02-26)


### Features

* Deprecate `registry: github` ([#16863](https://github.com/cloudquery/cloudquery/issues/16863)) ([985c05d](https://github.com/cloudquery/cloudquery/commit/985c05d4d933361177752b463962a0d24f4a6226))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.19.0 ([#16843](https://github.com/cloudquery/cloudquery/issues/16843)) ([8ab9b43](https://github.com/cloudquery/cloudquery/commit/8ab9b43d2a490460ef79271c7c5af01331516863))

## [5.5.7](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.6...cli-v5.5.7) (2024-02-22)


### Bug Fixes

* Log warning instead of error during JSON schema failure ([#16822](https://github.com/cloudquery/cloudquery/issues/16822)) ([32af4e1](https://github.com/cloudquery/cloudquery/commit/32af4e1108f6032312cb956885d900954b242443))

## [5.5.6](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.5...cli-v5.5.6) (2024-02-21)


### Bug Fixes

* Document log levels ([#16800](https://github.com/cloudquery/cloudquery/issues/16800)) ([5f9416b](https://github.com/cloudquery/cloudquery/commit/5f9416bc4b6266fd0e7976053f35a15f9a1aafef))

## [5.5.5](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.4...cli-v5.5.5) (2024-02-21)


### Bug Fixes

* Always pass _CQ_TEAM_NAME to plugins ([#16780](https://github.com/cloudquery/cloudquery/issues/16780)) ([0e12b01](https://github.com/cloudquery/cloudquery/commit/0e12b01e434b941f86b8e39a977b590514f5dfdf))

## [5.5.4](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.3...cli-v5.5.4) (2024-02-20)


### Bug Fixes

* Always pass CLOUDQUERY_API_KEY to plugins ([#16761](https://github.com/cloudquery/cloudquery/issues/16761)) ([05f036d](https://github.com/cloudquery/cloudquery/commit/05f036d701a61da6858d669c63ca6e0220530871))

## [5.5.3](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.2...cli-v5.5.3) (2024-02-20)


### Bug Fixes

* Isolate plugin environments in the cloud ([#16682](https://github.com/cloudquery/cloudquery/issues/16682)) ([f87942a](https://github.com/cloudquery/cloudquery/commit/f87942a3493806b1e51a5c7dd3fe97e1dfa8fe6b))

## [5.5.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.1...cli-v5.5.2) (2024-02-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.30.0 ([#16669](https://github.com/cloudquery/cloudquery/issues/16669)) ([44b9729](https://github.com/cloudquery/cloudquery/commit/44b9729fa5d7590f65b9073ce4a1fc18a529117e))

## [5.5.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.5.0...cli-v5.5.1) (2024-02-16)


### Bug Fixes

* Add warnings and errors to cloud sync progress reports ([#16654](https://github.com/cloudquery/cloudquery/issues/16654)) ([672135a](https://github.com/cloudquery/cloudquery/commit/672135a871c560232449552da3b7df8289decaed))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.5 ([#16652](https://github.com/cloudquery/cloudquery/issues/16652)) ([d42a8df](https://github.com/cloudquery/cloudquery/commit/d42a8dfce6c78ef16d57cf26b4109de39b2003da))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.17.2 ([#16662](https://github.com/cloudquery/cloudquery/issues/16662)) ([147c230](https://github.com/cloudquery/cloudquery/commit/147c2302e6ab3da4d2bcae3965b539665525d81f))
* Send started status for Cloud Syncs ([#16664](https://github.com/cloudquery/cloudquery/issues/16664)) ([1e67d54](https://github.com/cloudquery/cloudquery/commit/1e67d5444208f0359fea9d17cdbdbfa3778a31b5))

## [5.5.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.4.0...cli-v5.5.0) (2024-02-15)


### Features

* Set sync status to complete when sync is done ([#16640](https://github.com/cloudquery/cloudquery/issues/16640)) ([b61784a](https://github.com/cloudquery/cloudquery/commit/b61784a7c2adfffe454113a035c4f36bbe86ecd3))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.4 ([#16638](https://github.com/cloudquery/cloudquery/issues/16638)) ([4616e6d](https://github.com/cloudquery/cloudquery/commit/4616e6dfe0f5d95e283bb8439bee9097dd8ab0d5))

## [5.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.3.1...cli-v5.4.0) (2024-02-08)


### Features

* Validate plugin spec before init ([#16546](https://github.com/cloudquery/cloudquery/issues/16546)) ([081e1b7](https://github.com/cloudquery/cloudquery/commit/081e1b7840153570c9b3dea2a7ab9144188ced77))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.17.0 ([#16528](https://github.com/cloudquery/cloudquery/issues/16528)) ([c6b0142](https://github.com/cloudquery/cloudquery/commit/c6b01424871865bc3e79ba0548acf63f0009538e))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.17.1 ([#16539](https://github.com/cloudquery/cloudquery/issues/16539)) ([844434b](https://github.com/cloudquery/cloudquery/commit/844434be7fa6362de2a3c9dd47477fbb69d02c6c))

## [5.3.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.3.0...cli-v5.3.1) (2024-02-06)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to d771afd ([#16483](https://github.com/cloudquery/cloudquery/issues/16483)) ([dcaa994](https://github.com/cloudquery/cloudquery/commit/dcaa9949df43919c0745e05308ce97bf409c4d77))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.3 ([#16513](https://github.com/cloudquery/cloudquery/issues/16513)) ([9463676](https://github.com/cloudquery/cloudquery/commit/94636769f67a4c41893742ea1e53b98f3c1614e4))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.8 ([#16467](https://github.com/cloudquery/cloudquery/issues/16467)) ([3a68f8f](https://github.com/cloudquery/cloudquery/commit/3a68f8fb50aaf30490751c86e1212ae1f790b054))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.1 ([#16430](https://github.com/cloudquery/cloudquery/issues/16430)) ([738e89f](https://github.com/cloudquery/cloudquery/commit/738e89f2c969a8a3f1698a8686aeaddb358e7a23))

## [5.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.2.0...cli-v5.3.0) (2024-02-01)


### Features

* Support `PrimaryKeyComponents` in documentation ([#16337](https://github.com/cloudquery/cloudquery/issues/16337)) ([fbde53c](https://github.com/cloudquery/cloudquery/commit/fbde53c0102ef61b683686a0f5f7f42bc6ffeb23))


### Bug Fixes

* **deps:** Update github.com/pkg/browser digest to 5ac0b6a ([#16418](https://github.com/cloudquery/cloudquery/issues/16418)) ([daefd21](https://github.com/cloudquery/cloudquery/commit/daefd21a266ed68163cf2d072836f465a75629e8))
* **deps:** Update golang.org/x/exp digest to 1b97071 ([#16419](https://github.com/cloudquery/cloudquery/issues/16419)) ([6d77cd1](https://github.com/cloudquery/cloudquery/commit/6d77cd19b6fc648a4ddb12025c22127e960036a4))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to 1f4bbc5 ([#16422](https://github.com/cloudquery/cloudquery/issues/16422)) ([74e98fc](https://github.com/cloudquery/cloudquery/commit/74e98fcbde6c6e11baf98284aef0341c597d4817))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.2 ([#16387](https://github.com/cloudquery/cloudquery/issues/16387)) ([a9d1cf0](https://github.com/cloudquery/cloudquery/commit/a9d1cf0d3463e80231a53644fba319f12cd537b4))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.7 ([#16384](https://github.com/cloudquery/cloudquery/issues/16384)) ([2782bdb](https://github.com/cloudquery/cloudquery/commit/2782bdb1d5ba0d01718a9c69fbec4c8b780184fc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.0 ([#16395](https://github.com/cloudquery/cloudquery/issues/16395)) ([fb1102e](https://github.com/cloudquery/cloudquery/commit/fb1102eac8af4b3722b82b882187fdf322546513))

## [5.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.1.2...cli-v5.2.0) (2024-01-31)


### Features

* Support adding a spec json schema to plugin versions ([#16368](https://github.com/cloudquery/cloudquery/issues/16368)) ([7eaf28f](https://github.com/cloudquery/cloudquery/commit/7eaf28f5c52bbf99cd78590ddbcc9c21084ed368))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.1 ([#16381](https://github.com/cloudquery/cloudquery/issues/16381)) ([2693478](https://github.com/cloudquery/cloudquery/commit/2693478c37cd995add76cf8df6c368d7e840837c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.2 ([#16342](https://github.com/cloudquery/cloudquery/issues/16342)) ([f3eb857](https://github.com/cloudquery/cloudquery/commit/f3eb85729e5db16c2530b31d6d276934866d5ef0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.28.0 ([#16362](https://github.com/cloudquery/cloudquery/issues/16362)) ([9166b6b](https://github.com/cloudquery/cloudquery/commit/9166b6b603d0d56a30c2e5072c4f2da5c0c837b5))

## [5.1.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.1.1...cli-v5.1.2) (2024-01-25)


### Bug Fixes

* Properly set team on login ([#16310](https://github.com/cloudquery/cloudquery/issues/16310)) ([9c12d3b](https://github.com/cloudquery/cloudquery/commit/9c12d3b35c778339dbd094b676584b31623136f9))

## [5.1.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.1.0...cli-v5.1.1) (2024-01-24)


### Bug Fixes

* Build arm64 docker images with arm64 platform ([#16231](https://github.com/cloudquery/cloudquery/issues/16231)) ([23dbf9c](https://github.com/cloudquery/cloudquery/commit/23dbf9cf882bd6c9b0895aa1dd99bcb4412a7803))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.1 ([#16296](https://github.com/cloudquery/cloudquery/issues/16296)) ([ab4a0da](https://github.com/cloudquery/cloudquery/commit/ab4a0dace0a870755fd22d92c6e9c999351f594e))

## [5.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v5.0.2...cli-v5.1.0) (2024-01-23)


### Features

* Report progress for sync runs ([#16229](https://github.com/cloudquery/cloudquery/issues/16229)) ([7ec3b59](https://github.com/cloudquery/cloudquery/commit/7ec3b59a3fe09d3ff4b5139c4093e5eb47aecf91))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.7.0 ([#16250](https://github.com/cloudquery/cloudquery/issues/16250)) ([301e99d](https://github.com/cloudquery/cloudquery/commit/301e99d11024a9e5e74ca394266f6e8d5aa29dc5))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.6 ([#16255](https://github.com/cloudquery/cloudquery/issues/16255)) ([4b66624](https://github.com/cloudquery/cloudquery/commit/4b66624a63042bef191e89ef3f79788fbc95d7bb))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.0 ([#16237](https://github.com/cloudquery/cloudquery/issues/16237)) ([3fcdab0](https://github.com/cloudquery/cloudquery/commit/3fcdab08816ad9de7bb4eecab59c7be1bda3d00c))

## [5.0.2](https://github.com/cloudquery/cloudquery/compare/cli-v5.0.1...cli-v5.0.2) (2024-01-23)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.6.5 ([#16190](https://github.com/cloudquery/cloudquery/issues/16190)) ([c2cd8db](https://github.com/cloudquery/cloudquery/commit/c2cd8db33fc327f6610912056b100fd96d78967f))
* Handle Docker no-login or no-team errors ([#16202](https://github.com/cloudquery/cloudquery/issues/16202)) ([1247123](https://github.com/cloudquery/cloudquery/commit/12471230a511bc425795d870e38682e7ff011c87))
* Make `WithRemoveUniqueConstraints` non-breaking ([#16188](https://github.com/cloudquery/cloudquery/issues/16188)) ([5654ad1](https://github.com/cloudquery/cloudquery/commit/5654ad1d8dfbb0ce99f3bf238a5e18654a742caa))
* Remove Unique Constraints in Append Mode ([#16186](https://github.com/cloudquery/cloudquery/issues/16186)) ([6889eed](https://github.com/cloudquery/cloudquery/commit/6889eed19136fe8e63ed712212bb271964aaee24))

## [5.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v5.0.0...cli-v5.0.1) (2024-01-16)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to 7e703aa ([#16134](https://github.com/cloudquery/cloudquery/issues/16134)) ([72d5eb3](https://github.com/cloudquery/cloudquery/commit/72d5eb35644ce78d775790b0298a0c7690788d28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.2 ([#16130](https://github.com/cloudquery/cloudquery/issues/16130)) ([7ae6f41](https://github.com/cloudquery/cloudquery/commit/7ae6f41957edb3446ff3175857aaf3dcea2cf5bc))
* Handle `docker.cloudquery.io` docker registry when checking if auth is needed ([#16159](https://github.com/cloudquery/cloudquery/issues/16159)) ([8d06516](https://github.com/cloudquery/cloudquery/commit/8d06516f314c3e991f2f6fc9c5e1ed9fb352ff59))

## [5.0.0](https://github.com/cloudquery/cloudquery/compare/cli-v4.4.0...cli-v5.0.0) (2024-01-12)


### ⚠ BREAKING CHANGES

* Remove deprecated top level spec options (https://github.com/cloudquery/cloudquery/pull/15999). The following deprecated spec options were removed:
    * source plugin top level spec:
      * `concurrency`
      * `table_concurrency`
      * `resource_concurrency`
      * `backend`
      * `backend_spec`
    * destination plugin top level spec:
      * `batch_size`
      * `batch_size_bytes`
      
    **For most users this shouldn't be a breaking change**. We've deprecated these options a while ago and some were moved to the plugin level spec. If you were using the deprecated options on a CLI version lower than `v5.0.0` you should have gotten a warning about it.

### Features

* Add JSON schema for CLI specs ([#15998](https://github.com/cloudquery/cloudquery/issues/15998)) ([da02049](https://github.com/cloudquery/cloudquery/commit/da020491c5901a1f775515bd86eaaed2950c3b93))
* Remove deprecated spec options (https://github.com/cloudquery/cloudquery/pull/15999) ([9e25f4a](https://github.com/cloudquery/cloudquery/commit/9e25f4a6171c46ed0e09f13a8d4216120e57007f))
* Upload images from markdown files to CDN when publishing ([#16033](https://github.com/cloudquery/cloudquery/issues/16033)) ([cf7cdb1](https://github.com/cloudquery/cloudquery/commit/cf7cdb15219651de2a8195f02799b4e4f1114fe1))


### Bug Fixes

* Add `X-Meta-User-Team-Name` during docker push ([#16013](https://github.com/cloudquery/cloudquery/issues/16013)) ([129b7c2](https://github.com/cloudquery/cloudquery/commit/129b7c2d92db70bb782177cdaa26abc0c8e83d3e))
* Add missing `X-Meta-User-Team-Name` header and manifest types option ([#16113](https://github.com/cloudquery/cloudquery/issues/16113)) ([9d8899e](https://github.com/cloudquery/cloudquery/commit/9d8899ee6e0a06a7b4ad3b64a5169da6e4cdf379))
* **deps:** Update github.com/apache/arrow/go/v15 digest to 6d44906 ([#16115](https://github.com/cloudquery/cloudquery/issues/16115)) ([8b0ae62](https://github.com/cloudquery/cloudquery/commit/8b0ae6266d19a10fe84102837802358f0b9bb1bc))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.6.4 ([#16067](https://github.com/cloudquery/cloudquery/issues/16067)) ([2e7b7d6](https://github.com/cloudquery/cloudquery/commit/2e7b7d67ee28cb3b393455accd10e664c7fff62e))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.2 ([#15948](https://github.com/cloudquery/cloudquery/issues/15948)) ([2def2ef](https://github.com/cloudquery/cloudquery/commit/2def2ef6268352fb7b229d55d27fd84f7e8bba1c))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.3 ([#16002](https://github.com/cloudquery/cloudquery/issues/16002)) ([e2d5605](https://github.com/cloudquery/cloudquery/commit/e2d5605c7cb5239303f0844b1fd9e5aab6cdf2cd))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.4 ([#16126](https://github.com/cloudquery/cloudquery/issues/16126)) ([6a776ae](https://github.com/cloudquery/cloudquery/commit/6a776ae5e26acf417f5d7f1aa9db72da4a3a8af1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.0 ([#15932](https://github.com/cloudquery/cloudquery/issues/15932)) ([2292b5a](https://github.com/cloudquery/cloudquery/commit/2292b5a2aa5936f2529238a05708de0b3bde9a35))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.1 ([#16069](https://github.com/cloudquery/cloudquery/issues/16069)) ([edda65c](https://github.com/cloudquery/cloudquery/commit/edda65c238b2cb78a7a2078b62557a7d8d822e49))

## [4.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.6...cli-v4.4.0) (2024-01-02)


### Features

* Offline licensing support ([#15831](https://github.com/cloudquery/cloudquery/issues/15831)) ([7eab631](https://github.com/cloudquery/cloudquery/commit/7eab6315362cc49adca0d06a5cf8b391237025fb))
* Support publishing to a private docker registry ([#15698](https://github.com/cloudquery/cloudquery/issues/15698)) ([36e0351](https://github.com/cloudquery/cloudquery/commit/36e035107e801e9f0a3751eaecdc39959dd60da5))


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to 7c3480e ([#15904](https://github.com/cloudquery/cloudquery/issues/15904)) ([a3ec012](https://github.com/cloudquery/cloudquery/commit/a3ec01203183e5c94630beae86434519e87e225d))
* **deps:** Update github.com/gomarkdown/markdown digest to 1d6d208 ([#15907](https://github.com/cloudquery/cloudquery/issues/15907)) ([86d29a9](https://github.com/cloudquery/cloudquery/commit/86d29a900e6c9dbcad09f5b0c4b0615aee59a2ae))
* **deps:** Update golang.org/x/exp digest to 02704c9 ([#15909](https://github.com/cloudquery/cloudquery/issues/15909)) ([dfe32d2](https://github.com/cloudquery/cloudquery/commit/dfe32d2557dcac0fb6dc741c9df4edccdcb07076))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.15.0 ([#15851](https://github.com/cloudquery/cloudquery/issues/15851)) ([f51f12d](https://github.com/cloudquery/cloudquery/commit/f51f12d7217843dab594859e0a431b4faf545259))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.16.0 ([#15856](https://github.com/cloudquery/cloudquery/issues/15856)) ([0d63c66](https://github.com/cloudquery/cloudquery/commit/0d63c66360c726eb618804dbe3b8a75f9de6c636))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.24.0 ([#15863](https://github.com/cloudquery/cloudquery/issues/15863)) ([47d7899](https://github.com/cloudquery/cloudquery/commit/47d78994370f083912b6d4329f12d5cef9c255d5))
* **deps:** Update module github.com/prometheus/client_golang to v1.11.1 [SECURITY] ([#15855](https://github.com/cloudquery/cloudquery/issues/15855)) ([676805b](https://github.com/cloudquery/cloudquery/commit/676805b0563cc0e3ed99b1de7e4549257b0ee2c5))

## [4.3.6](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.5...cli-v4.3.6) (2023-12-28)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to bcaeaa8 ([#15791](https://github.com/cloudquery/cloudquery/issues/15791)) ([89dc812](https://github.com/cloudquery/cloudquery/commit/89dc81201529de2a1fc1ecce5efa74d6f363e57b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.23.0 ([#15803](https://github.com/cloudquery/cloudquery/issues/15803)) ([b6f9373](https://github.com/cloudquery/cloudquery/commit/b6f937385020c63ce59b2bc60402752b6c239c6c))

## [4.3.5](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.4...cli-v4.3.5) (2023-12-26)


### Bug Fixes

* **deps:** Update `github.com/apache/arrow/go` to `v15` ([#15754](https://github.com/cloudquery/cloudquery/issues/15754)) ([bd962eb](https://github.com/cloudquery/cloudquery/commit/bd962eb1093cf09e928e2a0e7782288ec4020ec4))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.6.3 ([#15737](https://github.com/cloudquery/cloudquery/issues/15737)) ([d3cacd3](https://github.com/cloudquery/cloudquery/commit/d3cacd32acf793e22f40bb996d08387fd31c4e61))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.1 ([#15699](https://github.com/cloudquery/cloudquery/issues/15699)) ([67c10c3](https://github.com/cloudquery/cloudquery/commit/67c10c38a04dcdd1512bf6dc739f89bc11baa888))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.2 ([#15724](https://github.com/cloudquery/cloudquery/issues/15724)) ([ad750b1](https://github.com/cloudquery/cloudquery/commit/ad750b1530af06353f2225c7d3397af580093687))
* **deps:** Update module golang.org/x/crypto to v0.17.0 [SECURITY] ([#15730](https://github.com/cloudquery/cloudquery/issues/15730)) ([718be50](https://github.com/cloudquery/cloudquery/commit/718be502014ff36aa50cde3a83453b3d6ce15a83))

## [4.3.4](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.3...cli-v4.3.4) (2023-12-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.0 ([#15651](https://github.com/cloudquery/cloudquery/issues/15651)) ([6e96125](https://github.com/cloudquery/cloudquery/commit/6e96125a9d9c75616483952edb7a9e402818b264))
* Set team name in destination download ([#15689](https://github.com/cloudquery/cloudquery/issues/15689)) ([3e2b5a4](https://github.com/cloudquery/cloudquery/commit/3e2b5a4db5157dc58ed3507c4b44f95c7fde5be4))

## [4.3.3](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.2...cli-v4.3.3) (2023-12-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.6.2 ([#15640](https://github.com/cloudquery/cloudquery/issues/15640)) ([ad2d4b4](https://github.com/cloudquery/cloudquery/commit/ad2d4b47bbd3551b546ae21a32685eba0762b1e6))
* Remove existing plugin docs on re-publish ([#15639](https://github.com/cloudquery/cloudquery/issues/15639)) ([7197ba9](https://github.com/cloudquery/cloudquery/commit/7197ba9ea894f08845d16930b5bbfb4e42ceb5da))

## [4.3.2](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.1...cli-v4.3.2) (2023-12-12)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.14.4 ([#15576](https://github.com/cloudquery/cloudquery/issues/15576)) ([b6ad0b7](https://github.com/cloudquery/cloudquery/commit/b6ad0b72497f0d7389132d933ffe667a488017cb))

## [4.3.1](https://github.com/cloudquery/cloudquery/compare/cli-v4.3.0...cli-v4.3.1) (2023-12-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.20.0 ([#15574](https://github.com/cloudquery/cloudquery/issues/15574)) ([317dca4](https://github.com/cloudquery/cloudquery/commit/317dca4182478d6f3789082ae563d9e8bd417d20))

## [4.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v4.2.0...cli-v4.3.0) (2023-12-07)


### Features

* Include `is_paid` field when publishing tables to the Hub ([#15569](https://github.com/cloudquery/cloudquery/issues/15569)) ([970a711](https://github.com/cloudquery/cloudquery/commit/970a71177bed0023a12c1294ef077a3f9fa08388))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.14.3 ([#15570](https://github.com/cloudquery/cloudquery/issues/15570)) ([cdc0462](https://github.com/cloudquery/cloudquery/commit/cdc04626fbfb29a42a1a27247533612f78d87cb2))
* Login with no browser ([#15561](https://github.com/cloudquery/cloudquery/issues/15561)) ([945a900](https://github.com/cloudquery/cloudquery/commit/945a90025dc11d8269170e02892873fcf90b4b3d))

## [4.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v4.1.2...cli-v4.2.0) (2023-12-05)


### Features

* Add `isPaid` indication to JSON docs ([#15548](https://github.com/cloudquery/cloudquery/issues/15548)) ([97d4541](https://github.com/cloudquery/cloudquery/commit/97d4541ef6c7483d81948ac3605a75787f7cabab))


### Bug Fixes

* **deps:** Update github.com/gomarkdown/markdown digest to a660076 ([#15517](https://github.com/cloudquery/cloudquery/issues/15517)) ([fa1334c](https://github.com/cloudquery/cloudquery/commit/fa1334c5ce0e157834b0cd676b38af26510fbe43))
* **deps:** Update golang.org/x/exp digest to 6522937 ([#15518](https://github.com/cloudquery/cloudquery/issues/15518)) ([69f9a06](https://github.com/cloudquery/cloudquery/commit/69f9a06754b2feb7c73bd5a80d42fd191c7fdb17))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.0 ([#15509](https://github.com/cloudquery/cloudquery/issues/15509)) ([41c689d](https://github.com/cloudquery/cloudquery/commit/41c689d0835487a8d924bb11c989c231f5e3df7c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.1 ([#15539](https://github.com/cloudquery/cloudquery/issues/15539)) ([a298555](https://github.com/cloudquery/cloudquery/commit/a298555343fc7ad483361c2f19c3d39693dab882))

## [4.1.2](https://github.com/cloudquery/cloudquery/compare/cli-v4.1.1...cli-v4.1.2) (2023-11-28)


### Bug Fixes

* Add missing new line for paid tables docs ([#15490](https://github.com/cloudquery/cloudquery/issues/15490)) ([e17023c](https://github.com/cloudquery/cloudquery/commit/e17023c2e53098556ecb1c5f7b197c65e32ce168))

## [4.1.1](https://github.com/cloudquery/cloudquery/compare/cli-v4.1.0...cli-v4.1.1) (2023-11-28)


### Bug Fixes

* Move paid table indication to the top ([#15482](https://github.com/cloudquery/cloudquery/issues/15482)) ([3c5e084](https://github.com/cloudquery/cloudquery/commit/3c5e08477c212c6f5032daf1ecfa7e68c8438cd8))

## [4.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v4.0.1...cli-v4.1.0) (2023-11-28)


### Features

* Add indication of Paid Tables in documents generated by tables command ([#15472](https://github.com/cloudquery/cloudquery/issues/15472)) ([f6eaf88](https://github.com/cloudquery/cloudquery/commit/f6eaf884d0f6bbf8d64f50845d34fe033dec3914))

## [4.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v4.0.0...cli-v4.0.1) (2023-11-24)


### Bug Fixes

* Change shutdown sequence after cloudquery login ([#15448](https://github.com/cloudquery/cloudquery/issues/15448)) ([b28b632](https://github.com/cloudquery/cloudquery/commit/b28b632e4f9a90c56336e49eadce77198add0b77))

## [4.0.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.29.2...cli-v4.0.0) (2023-11-23)


### ⚠ BREAKING CHANGES

* Make `registry: cloudquery` the default registry instead of `registry: github` ([#15409](https://github.com/cloudquery/cloudquery/issues/15409))

### Features

* Addon downloads should use the team assigned to api key ([#15435](https://github.com/cloudquery/cloudquery/issues/15435)) ([7d7a2ce](https://github.com/cloudquery/cloudquery/commit/7d7a2ce57646e81ba44673b6376396eb1c9ae260))
* Make `registry: cloudquery` the default registry instead of `registry: github` ([#15409](https://github.com/cloudquery/cloudquery/issues/15409)) ([6d9b2a9](https://github.com/cloudquery/cloudquery/commit/6d9b2a98bd952d43ccf016772386c879b5820e66))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.14.2 ([#15426](https://github.com/cloudquery/cloudquery/issues/15426)) ([9c2873b](https://github.com/cloudquery/cloudquery/commit/9c2873b301e95beda34d4fb144199d02a6827522))

## [3.29.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.29.1...cli-v3.29.2) (2023-11-22)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.3 ([#15355](https://github.com/cloudquery/cloudquery/issues/15355)) ([d8455e5](https://github.com/cloudquery/cloudquery/commit/d8455e5ca1059746c7aced395e9bc150ea495591))
* **deps:** Update plugin-pb-go to v1.14.1 ([#15417](https://github.com/cloudquery/cloudquery/issues/15417)) ([91c4f1d](https://github.com/cloudquery/cloudquery/commit/91c4f1d271f8f960b67430baa63ad8455c537bb3))
* Logout should unset team ([#15393](https://github.com/cloudquery/cloudquery/issues/15393)) ([1cee384](https://github.com/cloudquery/cloudquery/commit/1cee3841390f1f1fdb699163bf3222a95ea12da1))

## [3.29.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.29.0...cli-v3.29.1) (2023-11-17)


### Bug Fixes

* Addon publish command should take `message` as-is unless prefixed with `@` ([#15351](https://github.com/cloudquery/cloudquery/issues/15351)) ([b523440](https://github.com/cloudquery/cloudquery/commit/b523440fdadf590beecfa33c08c9832d98fed5c4))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.6.0 ([#15235](https://github.com/cloudquery/cloudquery/issues/15235)) ([e7ac6b2](https://github.com/cloudquery/cloudquery/commit/e7ac6b28fc83c0bda2b34862c73d27bd6e6bee5c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.2 ([#15325](https://github.com/cloudquery/cloudquery/issues/15325)) ([77f2db5](https://github.com/cloudquery/cloudquery/commit/77f2db52634bad6e56d970d55172b08d823b97c9))
* Simplify `addon download` team reading ([#15285](https://github.com/cloudquery/cloudquery/issues/15285)) ([640f69a](https://github.com/cloudquery/cloudquery/commit/640f69a379add557bebbd15f401c7f2f291945da))

## [3.29.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.28.1...cli-v3.29.0) (2023-11-15)


### Features

* Add `plugin docs` commands for doc updates ([#15264](https://github.com/cloudquery/cloudquery/issues/15264)) ([307d7bd](https://github.com/cloudquery/cloudquery/commit/307d7bd89f48a4acac277d3e0f1d8b4907c1ddf2))
* Add teamName to managed plugin configuration ([#15278](https://github.com/cloudquery/cloudquery/issues/15278)) ([b3cf9b8](https://github.com/cloudquery/cloudquery/commit/b3cf9b8a9a7fe15a936704e1662162318b71f2be))


### Bug Fixes

* Better addon downloads ([#15173](https://github.com/cloudquery/cloudquery/issues/15173)) ([958483f](https://github.com/cloudquery/cloudquery/commit/958483fd0fc6be0a2f1f3fc7530813bc6a474fcb))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.0 ([#15132](https://github.com/cloudquery/cloudquery/issues/15132)) ([81ee138](https://github.com/cloudquery/cloudquery/commit/81ee138ff86c4b92c3ec93208e0a7e05af2b0036))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.1 ([#15263](https://github.com/cloudquery/cloudquery/issues/15263)) ([a9a39ef](https://github.com/cloudquery/cloudquery/commit/a9a39efe8112a564f21c06ba7627fe6c7ced4cdf))

## [3.28.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.28.0...cli-v3.28.1) (2023-11-10)


### Bug Fixes

* Better publish command messages ([#15179](https://github.com/cloudquery/cloudquery/issues/15179)) ([efcbe0a](https://github.com/cloudquery/cloudquery/commit/efcbe0ad28e513c8206fbfea128a4216b9ae878c))
* Improve error messages when downloads fail (upgrades plugin-pb-go to v1.13.5) ([#15215](https://github.com/cloudquery/cloudquery/issues/15215)) ([3619fc7](https://github.com/cloudquery/cloudquery/commit/3619fc758ef628cbe29bb3fa795d45212ee8cb5d))

## [3.28.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.27.3...cli-v3.28.0) (2023-11-07)


### Features

* Add `addon download` command ([#15166](https://github.com/cloudquery/cloudquery/issues/15166)) ([4d88478](https://github.com/cloudquery/cloudquery/commit/4d88478415d2da20a9b33d1238a7d06957d3f735))


### Bug Fixes

* Improve error message if version is specified incorrectly ([#15129](https://github.com/cloudquery/cloudquery/issues/15129)) ([222c4d8](https://github.com/cloudquery/cloudquery/commit/222c4d8aad0d24cc6dc4a47b29d334ec097ef657))
* Make `cloudquery addon` command visible ([#15163](https://github.com/cloudquery/cloudquery/issues/15163)) ([79b8d61](https://github.com/cloudquery/cloudquery/commit/79b8d61e146c63dd351fe188665693a7b0d1514a))

## [3.27.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.27.2...cli-v3.27.3) (2023-11-01)


### Bug Fixes

* Set team context when logging in, and don't clear it when logging out ([#15119](https://github.com/cloudquery/cloudquery/issues/15119)) ([ca3aaf5](https://github.com/cloudquery/cloudquery/commit/ca3aaf560923f81677c5c1396edbbe798b853587))

## [3.27.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.27.1...cli-v3.27.2) (2023-11-01)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.13.4 ([#15107](https://github.com/cloudquery/cloudquery/issues/15107)) ([223f9ff](https://github.com/cloudquery/cloudquery/commit/223f9ff1121183c0019b65ba7649d3d4f19a9017))
* **deps:** Update module github.com/docker/docker to v24 [SECURITY] ([#15060](https://github.com/cloudquery/cloudquery/issues/15060)) ([41acd0e](https://github.com/cloudquery/cloudquery/commit/41acd0e4ac63221e90cca89a7137a8685692267d))

## [3.27.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.27.0...cli-v3.27.1) (2023-11-01)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.13.3 ([#15085](https://github.com/cloudquery/cloudquery/issues/15085)) ([df4b8c2](https://github.com/cloudquery/cloudquery/commit/df4b8c21f3ebf06507c2f1cfde1410402c0e86d7))

## [3.27.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.26.1...cli-v3.27.0) (2023-11-01)


### Features

* Don't require team and name during publish ([#15079](https://github.com/cloudquery/cloudquery/issues/15079)) ([24acb80](https://github.com/cloudquery/cloudquery/commit/24acb80d1edc521a152ad3c6c8ab7ef8730261d9))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.13.1 ([#15035](https://github.com/cloudquery/cloudquery/issues/15035)) ([a872064](https://github.com/cloudquery/cloudquery/commit/a87206492e6355503ba69f4fec001ab9695ef093))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.0 ([#15064](https://github.com/cloudquery/cloudquery/issues/15064)) ([9c2db8c](https://github.com/cloudquery/cloudquery/commit/9c2db8cedaec682a89b444db29e8c0fb45989408))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.1 ([#15075](https://github.com/cloudquery/cloudquery/issues/15075)) ([151769e](https://github.com/cloudquery/cloudquery/commit/151769e7c02028a04ef0ed280951c000ebb1f9c2))
* Update addon_type as part of PK ([#15020](https://github.com/cloudquery/cloudquery/issues/15020)) ([95dfa28](https://github.com/cloudquery/cloudquery/commit/95dfa2839cd5d7dc7277c6e6dc36ec8b4f36d376))

## [3.26.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.26.0...cli-v3.26.1) (2023-10-26)


### Bug Fixes

* Make login and plugin commands visible in CLI help text ([#15013](https://github.com/cloudquery/cloudquery/issues/15013)) ([6cd8398](https://github.com/cloudquery/cloudquery/commit/6cd83980d1fa728fafdf143d2abe5260397fa798))

## [3.26.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.25.2...cli-v3.26.0) (2023-10-26)


### Features

* Pass auth token to download client if needed ([#15000](https://github.com/cloudquery/cloudquery/issues/15000)) ([a9c8a59](https://github.com/cloudquery/cloudquery/commit/a9c8a59808569eb6d39b14b47ffb5b3d2e0112ad))

## [3.25.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.25.1...cli-v3.25.2) (2023-10-26)


### Bug Fixes

* Add missing options to install command ([#15001](https://github.com/cloudquery/cloudquery/issues/15001)) ([a61f51e](https://github.com/cloudquery/cloudquery/commit/a61f51ef2364868e9ec3d3c9c250aa475c737535))
* Add missing options to migrate command ([#15002](https://github.com/cloudquery/cloudquery/issues/15002)) ([b3056ef](https://github.com/cloudquery/cloudquery/commit/b3056efa036d48ec2debeae5483cd736d07118d6))
* Add missing options to tables command ([#15003](https://github.com/cloudquery/cloudquery/issues/15003)) ([af7c8ca](https://github.com/cloudquery/cloudquery/commit/af7c8caefeb9b3f344e913f2a14be45c2bc7a886))
* **deps:** Update module google.golang.org/grpc to v1.58.3 [SECURITY] ([#14940](https://github.com/cloudquery/cloudquery/issues/14940)) ([e1addea](https://github.com/cloudquery/cloudquery/commit/e1addeaf58ad965e545a3e068860609dadcffa10))

## [3.25.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.25.0...cli-v3.25.1) (2023-10-23)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to f46436f ([#14803](https://github.com/cloudquery/cloudquery/issues/14803)) ([f5248d7](https://github.com/cloudquery/cloudquery/commit/f5248d749398ded6a50903e09ecabbb996e94a34))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.3 ([#14679](https://github.com/cloudquery/cloudquery/issues/14679)) ([0513c19](https://github.com/cloudquery/cloudquery/commit/0513c193919f4555d41f22ba2ff66efaaf5fca67))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.16.1 ([#14721](https://github.com/cloudquery/cloudquery/issues/14721)) ([1c7ee1d](https://github.com/cloudquery/cloudquery/commit/1c7ee1dc99d7a9cb3358a83e8d827d59be78cefa))

## [3.25.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.24.0...cli-v3.25.0) (2023-10-18)


### Features

* Addon CLI ([#14564](https://github.com/cloudquery/cloudquery/issues/14564)) ([33e7833](https://github.com/cloudquery/cloudquery/commit/33e7833875de8f1ec6c49e2366bf918a5bc59b91))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.2 ([#14662](https://github.com/cloudquery/cloudquery/issues/14662)) ([e274fe4](https://github.com/cloudquery/cloudquery/commit/e274fe419f6cacdf62547cd7134f40916e5ddd96))

## [3.24.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.23.1...cli-v3.24.0) (2023-10-18)


### Features

* Support DeleteRecord Message ([#14495](https://github.com/cloudquery/cloudquery/issues/14495)) ([03c6ace](https://github.com/cloudquery/cloudquery/commit/03c6ace7b097f00a98dbf175172a4a0be9152531))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.9 ([#14627](https://github.com/cloudquery/cloudquery/issues/14627)) ([c1d244c](https://github.com/cloudquery/cloudquery/commit/c1d244c95199141ac39a713a3f0577b2fb3bf736))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.3.0 ([#14635](https://github.com/cloudquery/cloudquery/issues/14635)) ([00b380c](https://github.com/cloudquery/cloudquery/commit/00b380c10be1642f737f871ba5588888ed5dd180))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.4.0 ([#14639](https://github.com/cloudquery/cloudquery/issues/14639)) ([f139c0e](https://github.com/cloudquery/cloudquery/commit/f139c0e9369ef92a3cd874003db40b48e229ab58))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.0 ([#14622](https://github.com/cloudquery/cloudquery/issues/14622)) ([b497a6b](https://github.com/cloudquery/cloudquery/commit/b497a6bc5645854bd25d4083fd91ec549a7f274f))

## [3.23.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.23.0...cli-v3.23.1) (2023-10-16)


### Bug Fixes

* Don't use templating in Dockers publish config ([#14542](https://github.com/cloudquery/cloudquery/issues/14542)) ([6a2a4c8](https://github.com/cloudquery/cloudquery/commit/6a2a4c8e1a1caa8d246dbf504d88447a2e87040e))

## [3.23.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.22.1...cli-v3.23.0) (2023-10-16)


### Features

* Add  linux `arm64` docker image ([#14515](https://github.com/cloudquery/cloudquery/issues/14515)) ([d04a87c](https://github.com/cloudquery/cloudquery/commit/d04a87c0fd48df20ba6c53b7c1ed034369dd96ed))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to dbcb149 ([#14537](https://github.com/cloudquery/cloudquery/issues/14537)) ([68686f4](https://github.com/cloudquery/cloudquery/commit/68686f4e7636db02bddd961e3d75b60d5218ca85))

## [3.22.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.22.0...cli-v3.22.1) (2023-10-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.12.3 ([#14510](https://github.com/cloudquery/cloudquery/issues/14510)) ([5831032](https://github.com/cloudquery/cloudquery/commit/58310320581c727174e63399ee972e7cd6ecfb0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.5 ([#14516](https://github.com/cloudquery/cloudquery/issues/14516)) ([2d905bf](https://github.com/cloudquery/cloudquery/commit/2d905bf9ea81556282c8ca27dcc6334606a2e83b))

## [3.22.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.21.3...cli-v3.22.0) (2023-10-12)


### Features

* Add team context selection via `switch` ([#14493](https://github.com/cloudquery/cloudquery/issues/14493)) ([d5a7cde](https://github.com/cloudquery/cloudquery/commit/d5a7cde2e4a2fe43afbe78329fa6d88cdf0682fb))
* Update CloudQuery Go API client, remove docs title, ordinal position ([#14498](https://github.com/cloudquery/cloudquery/issues/14498)) ([f91786b](https://github.com/cloudquery/cloudquery/commit/f91786b39eb439ca5e31b0eed53ae630b9c7012b))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to d401686 ([#14459](https://github.com/cloudquery/cloudquery/issues/14459)) ([7ce40f8](https://github.com/cloudquery/cloudquery/commit/7ce40f8dcb1e408c385e877e56b5bb78906b10d2))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.6 ([#14475](https://github.com/cloudquery/cloudquery/issues/14475)) ([83fe7ca](https://github.com/cloudquery/cloudquery/commit/83fe7ca2f5fa83bd3219ddde8fe44fcf1d447480))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.4 ([#14489](https://github.com/cloudquery/cloudquery/issues/14489)) ([9bb45dc](https://github.com/cloudquery/cloudquery/commit/9bb45dc2dacc2c7a6fbd47538b954f731741809b))
* **deps:** Update module golang.org/x/net to v0.17.0 [SECURITY] ([#14500](https://github.com/cloudquery/cloudquery/issues/14500)) ([9e603d5](https://github.com/cloudquery/cloudquery/commit/9e603d50d28033ed5bf451e569abc7c25014dbfb))

## [3.21.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.21.2...cli-v3.21.3) (2023-10-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.3 ([#14436](https://github.com/cloudquery/cloudquery/issues/14436)) ([d529e2d](https://github.com/cloudquery/cloudquery/commit/d529e2d22da93a234492c4165e7eed1257c5767f))

## [3.21.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.21.1...cli-v3.21.2) (2023-10-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.3 ([#14337](https://github.com/cloudquery/cloudquery/issues/14337)) ([37b8097](https://github.com/cloudquery/cloudquery/commit/37b8097f6655dfe6b90cd1b47cf47687954ad011))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.12.0 ([#14370](https://github.com/cloudquery/cloudquery/issues/14370)) ([43eb632](https://github.com/cloudquery/cloudquery/commit/43eb6321951448266f0d14f362821237422662dd))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.12.1 ([#14377](https://github.com/cloudquery/cloudquery/issues/14377)) ([c696bec](https://github.com/cloudquery/cloudquery/commit/c696becfba5cc5c3437ae965a35f5fcd453c8289))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.2 ([#14378](https://github.com/cloudquery/cloudquery/issues/14378)) ([a2e0c46](https://github.com/cloudquery/cloudquery/commit/a2e0c4615af4aa205fa082d3f196ea2dc5ce2445))
* Publish columns with tables ([#14373](https://github.com/cloudquery/cloudquery/issues/14373)) ([4e15e2a](https://github.com/cloudquery/cloudquery/commit/4e15e2a4e20b7399621666c633d623d17a15eca7))

## [3.21.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.21.0...cli-v3.21.1) (2023-10-04)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v14 digest to 00efb06 ([#14202](https://github.com/cloudquery/cloudquery/issues/14202)) ([fc8cc62](https://github.com/cloudquery/cloudquery/commit/fc8cc62ed70db157612e88678c123ba6a34b3b3c))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 7ded38b ([#14246](https://github.com/cloudquery/cloudquery/issues/14246)) ([005891e](https://github.com/cloudquery/cloudquery/commit/005891e1892b41235ddb3b102f4bb6dafd48949a))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.11.1 ([#14280](https://github.com/cloudquery/cloudquery/issues/14280)) ([ec0b0d6](https://github.com/cloudquery/cloudquery/commit/ec0b0d6aa9bed61b0068653318814f5be74b67ea))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.0 ([#14281](https://github.com/cloudquery/cloudquery/issues/14281)) ([85835a9](https://github.com/cloudquery/cloudquery/commit/85835a938bfa58d1b0d320ae17aff5fe7f6cfef2))

## [3.21.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.20.0...cli-v3.21.0) (2023-09-29)


### Features

* Add `install` command to pre-install required plugins ([#13941](https://github.com/cloudquery/cloudquery/issues/13941)) ([c225107](https://github.com/cloudquery/cloudquery/commit/c2251075ee0053aa10fa600f2a65e53d2cf4fbac))

## [3.20.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.19.4...cli-v3.20.0) (2023-09-27)


### Features

* Add Registry Hub ([#14015](https://github.com/cloudquery/cloudquery/issues/14015)) ([6fe52a5](https://github.com/cloudquery/cloudquery/commit/6fe52a56f188d75b6abafe03ce5399d32274bab2))

## [3.19.4](https://github.com/cloudquery/cloudquery/compare/cli-v3.19.3...cli-v3.19.4) (2023-09-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.1 ([#14063](https://github.com/cloudquery/cloudquery/issues/14063)) ([5a0ff7b](https://github.com/cloudquery/cloudquery/commit/5a0ff7b67890478c371385b379e0a8ef0c2f4865))

## [3.19.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.19.2...cli-v3.19.3) (2023-09-27)


### Bug Fixes

* Slugify docs names before publishing ([#14054](https://github.com/cloudquery/cloudquery/issues/14054)) ([a0fb8ab](https://github.com/cloudquery/cloudquery/commit/a0fb8ab10272401665bc16e817c42514ef57a276))

## [3.19.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.19.1...cli-v3.19.2) (2023-09-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.1 ([#14048](https://github.com/cloudquery/cloudquery/issues/14048)) ([5ac778c](https://github.com/cloudquery/cloudquery/commit/5ac778c34a1eaf1af1c5e61aed827105885d77d3))

## [3.19.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.19.0...cli-v3.19.1) (2023-09-26)


### Bug Fixes

* **deps:** Update github.com/gomarkdown/markdown digest to 5421fef [SECURITY] ([#14016](https://github.com/cloudquery/cloudquery/issues/14016)) ([4cd51a9](https://github.com/cloudquery/cloudquery/commit/4cd51a987d7bfe9b06e213c103c0a71cbf12d77f))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.0 ([#14013](https://github.com/cloudquery/cloudquery/issues/14013)) ([58d9aa5](https://github.com/cloudquery/cloudquery/commit/58d9aa53dd9d7e998680d778464a6eec2a5ed220))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.0 ([#14031](https://github.com/cloudquery/cloudquery/issues/14031)) ([ac7cdc4](https://github.com/cloudquery/cloudquery/commit/ac7cdc4f7d71599dad89b3170bb7bda676984228))

## [3.19.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.18.0...cli-v3.19.0) (2023-09-22)


### Features

* Support plugin kind in CLI publish command ([#13997](https://github.com/cloudquery/cloudquery/issues/13997)) ([c2bac9c](https://github.com/cloudquery/cloudquery/commit/c2bac9c11e163690a3c90382a1fc260c2de087ab))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.10.0 ([#13955](https://github.com/cloudquery/cloudquery/issues/13955)) ([46ac73d](https://github.com/cloudquery/cloudquery/commit/46ac73d1061c3a085cf588a0af0bdca21ed3724b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.0 ([#13978](https://github.com/cloudquery/cloudquery/issues/13978)) ([2efdf55](https://github.com/cloudquery/cloudquery/commit/2efdf55aed94a14c35c51632ff61ed454caaf5a5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.2 ([#13988](https://github.com/cloudquery/cloudquery/issues/13988)) ([aebaddf](https://github.com/cloudquery/cloudquery/commit/aebaddfc5ca0d7574b8cd72e9e074ec612472dbe))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.9.0 ([#13960](https://github.com/cloudquery/cloudquery/issues/13960)) ([f074076](https://github.com/cloudquery/cloudquery/commit/f074076a21dc0b8cadfdc3adb9731473d24d28b1))

## [3.18.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.17.1...cli-v3.18.0) (2023-09-20)


### Features

* Publish command ([#13948](https://github.com/cloudquery/cloudquery/issues/13948)) ([ade7aa4](https://github.com/cloudquery/cloudquery/commit/ade7aa455c4c3c1346bfccd925a8c5d8afb46cba))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to ffb7089 ([#13879](https://github.com/cloudquery/cloudquery/issues/13879)) ([f95ced5](https://github.com/cloudquery/cloudquery/commit/f95ced5daa2b123bd71ddff75bd76b3b008790c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.8.0 ([#13950](https://github.com/cloudquery/cloudquery/issues/13950)) ([15b0b69](https://github.com/cloudquery/cloudquery/commit/15b0b6925932613ed2915a3255b3466f21a5c7bf))

## [3.17.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.17.0...cli-v3.17.1) (2023-09-12)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 483f6b2 ([#13780](https://github.com/cloudquery/cloudquery/issues/13780)) ([8d31b44](https://github.com/cloudquery/cloudquery/commit/8d31b44f787f42d47f186cdcc4a5739a3a370a5f))

## [3.17.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.16.3...cli-v3.17.0) (2023-09-07)


### Features

* Add optional login to our future registry ([#13201](https://github.com/cloudquery/cloudquery/issues/13201)) ([6a2258e](https://github.com/cloudquery/cloudquery/commit/6a2258e97ee3037a61b5dfe21e8a8211a805a623))
* Update migrate command description ([#13752](https://github.com/cloudquery/cloudquery/issues/13752)) ([f31037e](https://github.com/cloudquery/cloudquery/commit/f31037e4788bd02455698e9900b7139f3c2542cb))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.0 ([#13625](https://github.com/cloudquery/cloudquery/issues/13625)) ([bb5463f](https://github.com/cloudquery/cloudquery/commit/bb5463fb5919f50f1327eecae884b2ab99fb8b34))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.1 ([#13713](https://github.com/cloudquery/cloudquery/issues/13713)) ([73004dc](https://github.com/cloudquery/cloudquery/commit/73004dcabd05bf474d8b5960b8c747a894b98560))

## [3.16.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.16.2...cli-v3.16.3) (2023-09-05)


### Bug Fixes

* **deps:** Update github.com/99designs/go-keychain digest to 9cf53c8 ([#13561](https://github.com/cloudquery/cloudquery/issues/13561)) ([a170256](https://github.com/cloudquery/cloudquery/commit/a17025657e92b017fe3c8bd37abfaa2354e6e818))
* **deps:** Update github.com/apache/arrow/go/v14 digest to a526ba6 ([#13562](https://github.com/cloudquery/cloudquery/issues/13562)) ([248672b](https://github.com/cloudquery/cloudquery/commit/248672beb020828cde1cb608d5c1ed6d656c777b))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to cd3d411 ([#13598](https://github.com/cloudquery/cloudquery/issues/13598)) ([f22bfa6](https://github.com/cloudquery/cloudquery/commit/f22bfa6b2d4fd0caeacf0726ccd307db38f8860c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.0 ([#13492](https://github.com/cloudquery/cloudquery/issues/13492)) ([c305876](https://github.com/cloudquery/cloudquery/commit/c305876e3d92944aa6c1a26547f786fdc5b50e23))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.4 ([#13519](https://github.com/cloudquery/cloudquery/issues/13519)) ([9d25165](https://github.com/cloudquery/cloudquery/commit/9d25165820703844c6de96688d939aa5033608ae))

## [3.16.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.16.1...cli-v3.16.2) (2023-08-31)


### Bug Fixes

* **main:** Truncate sync time to microsecond ([#13484](https://github.com/cloudquery/cloudquery/issues/13484)) ([8f874b6](https://github.com/cloudquery/cloudquery/commit/8f874b63bbd1542d8d6c48f580c8f58c7e563141))

## [3.16.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.16.0...cli-v3.16.1) (2023-08-30)


### Bug Fixes

* Skip incremental tables when performing delete-stale ([#13482](https://github.com/cloudquery/cloudquery/issues/13482)) ([2ce7387](https://github.com/cloudquery/cloudquery/commit/2ce73877e367d8a48eefaa47abe66987cdf45a80))

## [3.16.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.15.1...cli-v3.16.0) (2023-08-30)


### Features

* Allow use of backend that is not in list of destinations ([#13475](https://github.com/cloudquery/cloudquery/issues/13475)) ([1fea1f8](https://github.com/cloudquery/cloudquery/commit/1fea1f85359b9229c4210aa084db7c8e57b4ed83))

## [3.15.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.15.0...cli-v3.15.1) (2023-08-30)


### Bug Fixes

* Call `types.RegisterAllExtensions` only once in `tables` command ([#13411](https://github.com/cloudquery/cloudquery/issues/13411)) ([041cb8d](https://github.com/cloudquery/cloudquery/commit/041cb8d6c4c63284ec3bab8d7138d5efe0d47d68))

## [3.15.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.5...cli-v3.15.0) (2023-08-29)


### Features

* Add progress to tables command ([#13410](https://github.com/cloudquery/cloudquery/issues/13410)) ([9051b08](https://github.com/cloudquery/cloudquery/commit/9051b0865812fd9091d328918a472ddfff278822))

## [3.14.5](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.4...cli-v3.14.5) (2023-08-29)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/arrow/go/v13` to `github.com/apache/arrow/go/v14` ([#13341](https://github.com/cloudquery/cloudquery/issues/13341)) ([feb8f87](https://github.com/cloudquery/cloudquery/commit/feb8f87d8d761eb9c49ce84329ad0397f730a918))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.6 ([#13345](https://github.com/cloudquery/cloudquery/issues/13345)) ([a995a05](https://github.com/cloudquery/cloudquery/commit/a995a0598a209e0fe3ba09f4ced2a052dc14b67a))

## [3.14.4](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.3...cli-v3.14.4) (2023-08-24)


### Bug Fixes

* Send delete stale when `--no-migrate` is used ([#13310](https://github.com/cloudquery/cloudquery/issues/13310)) ([9232676](https://github.com/cloudquery/cloudquery/commit/92326761f57bedc38e217d5600a6c7125365172d))

## [3.14.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.2...cli-v3.14.3) (2023-08-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.5 ([#13285](https://github.com/cloudquery/cloudquery/issues/13285)) ([e076abd](https://github.com/cloudquery/cloudquery/commit/e076abd9d67813a29ced0c1b7b1664fd728b9ba8))
* Don't add source name and sync time columns for v2 sources and v3 destinations ([#13307](https://github.com/cloudquery/cloudquery/issues/13307)) ([0f6adc6](https://github.com/cloudquery/cloudquery/commit/0f6adc6e2d61a03159ab96a794a38fad0b72e0e1))

## [3.14.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.1...cli-v3.14.2) (2023-08-23)


### Bug Fixes

* Apply schema and record transformations for v2 sources with v3 destinations ([#13291](https://github.com/cloudquery/cloudquery/issues/13291)) ([5fd5b59](https://github.com/cloudquery/cloudquery/commit/5fd5b59dca33b18910d7bd661eb11a514c2e6cee))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 5b83d4f ([#13203](https://github.com/cloudquery/cloudquery/issues/13203)) ([b0a4b8c](https://github.com/cloudquery/cloudquery/commit/b0a4b8ccf7c429bf5a6ed88866865212015b68e4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.1 ([#13195](https://github.com/cloudquery/cloudquery/issues/13195)) ([a184c37](https://github.com/cloudquery/cloudquery/commit/a184c3786ad49df8564344773e9b96f617ef87a1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.2 ([#13262](https://github.com/cloudquery/cloudquery/issues/13262)) ([5c55aa3](https://github.com/cloudquery/cloudquery/commit/5c55aa35282786375e8ce9493b2a4878e0fb27bc))

## [3.14.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.14.0...cli-v3.14.1) (2023-08-17)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.9.3 ([#13169](https://github.com/cloudquery/cloudquery/issues/13169)) ([f2afb88](https://github.com/cloudquery/cloudquery/commit/f2afb88201f2841bb7b20cf4c0c06f208e65764f))

## [3.14.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.13.1...cli-v3.14.0) (2023-08-15)


### Features

* Add verbose error labels to errors in tables_v3 ([#13001](https://github.com/cloudquery/cloudquery/issues/13001)) ([d1e1f63](https://github.com/cloudquery/cloudquery/commit/d1e1f636ac38974ee1cbed97462f1f36f9947b95))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to e9683e1 ([#13015](https://github.com/cloudquery/cloudquery/issues/13015)) ([6557696](https://github.com/cloudquery/cloudquery/commit/65576966d3bd14297499a5b85d3b4fc2c7918df3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.0 ([#13068](https://github.com/cloudquery/cloudquery/issues/13068)) ([7bb0e4b](https://github.com/cloudquery/cloudquery/commit/7bb0e4ba654971726e16a6a501393e3831170307))

## [3.13.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.13.0...cli-v3.13.1) (2023-08-09)


### Bug Fixes

* **main:** Don't migrate in new plugins if `--no-migrate` is used ([#12962](https://github.com/cloudquery/cloudquery/issues/12962)) ([2b3ede7](https://github.com/cloudquery/cloudquery/commit/2b3ede775abf1bb0fede9e804d2fec4f465f16da))

## [3.13.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.12.4...cli-v3.13.0) (2023-08-09)


### Features

* Add protocol v3 tables command (move doc generation to CLI) ([#12758](https://github.com/cloudquery/cloudquery/issues/12758)) ([e2e8575](https://github.com/cloudquery/cloudquery/commit/e2e8575cd4fa8733ceb8c8f709dea1179aa68240))

## [3.12.4](https://github.com/cloudquery/cloudquery/compare/cli-v3.12.3...cli-v3.12.4) (2023-08-08)


### Bug Fixes

* Add missing `skip_dependent_tables` to tables call ([#12861](https://github.com/cloudquery/cloudquery/issues/12861)) ([4dbc280](https://github.com/cloudquery/cloudquery/commit/4dbc28076c0518e4f534272562af242134200928))

## [3.12.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.12.2...cli-v3.12.3) (2023-08-08)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f53878d ([#12778](https://github.com/cloudquery/cloudquery/issues/12778)) ([6f5d58e](https://github.com/cloudquery/cloudquery/commit/6f5d58e3b84d3c76b1d1a3d6c5a488f77995a057))

## [3.12.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.12.1...cli-v3.12.2) (2023-08-02)


### Bug Fixes

* Add warning on usage of top level `backend_spec`, add missing quotes ([#12685](https://github.com/cloudquery/cloudquery/issues/12685)) ([db03f33](https://github.com/cloudquery/cloudquery/commit/db03f3300e3af067791969300389899bea31bc90))

## [3.12.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.12.0...cli-v3.12.1) (2023-08-01)


### Bug Fixes

* Add missing `DeleteStale` messages for old destinations ([#12684](https://github.com/cloudquery/cloudquery/issues/12684)) ([5198ed7](https://github.com/cloudquery/cloudquery/commit/5198ed77757d69df5d6e9258a101d85baa73b60a))

## [3.12.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.11.0...cli-v3.12.0) (2023-08-01)


### Features

* Support Docker registry in CLI ([#12576](https://github.com/cloudquery/cloudquery/issues/12576)) ([6f31129](https://github.com/cloudquery/cloudquery/commit/6f3112955c0c71f66844304cae96fe23a8872a41))


### Bug Fixes

* Add name of destination to error on init ([#12675](https://github.com/cloudquery/cloudquery/issues/12675)) ([095194d](https://github.com/cloudquery/cloudquery/commit/095194d06ab7bd297d64572f849a68f122be5acb))
* **deps:** Update github.com/apache/arrow/go/v13 digest to 112f949 ([#12659](https://github.com/cloudquery/cloudquery/issues/12659)) ([48d73a9](https://github.com/cloudquery/cloudquery/commit/48d73a93e678994f43171c363f5a75c29547b0b9))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 3452eb0 ([#12595](https://github.com/cloudquery/cloudquery/issues/12595)) ([c1c0949](https://github.com/cloudquery/cloudquery/commit/c1c09490b17f2e64435e05d745890cdb8b22310d))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.9.0 ([#12579](https://github.com/cloudquery/cloudquery/issues/12579)) ([4f1f419](https://github.com/cloudquery/cloudquery/commit/4f1f41931cab91667ebfa76a835de3e83b7bd00f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.9.1 ([#12593](https://github.com/cloudquery/cloudquery/issues/12593)) ([19e8ae3](https://github.com/cloudquery/cloudquery/commit/19e8ae3ecc12e41fa41b247ce139d3a062fef218))

## [3.11.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.10.2...cli-v3.11.0) (2023-07-27)


### Features

* **source-spec:** Warn if ineffective options are detected ([#12536](https://github.com/cloudquery/cloudquery/issues/12536)) ([0da111e](https://github.com/cloudquery/cloudquery/commit/0da111e2c5ae175c23be69a318bf92b392584090))

## [3.10.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.10.1...cli-v3.10.2) (2023-07-25)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 10df4b9 ([#12443](https://github.com/cloudquery/cloudquery/issues/12443)) ([e385283](https://github.com/cloudquery/cloudquery/commit/e38528309f862f37bc7e278f9b69cf92d5aa5bd5))

## [3.10.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.10.0...cli-v3.10.1) (2023-07-18)


### Bug Fixes

* **cmd-tables:** Better error message for sources with v3 protocol ([#12332](https://github.com/cloudquery/cloudquery/issues/12332)) ([75c0490](https://github.com/cloudquery/cloudquery/commit/75c0490af75971189e67f7791d4e556e1d3133b5))
* **spec-reader:** Quote content of JSON files that have line breaks during file replacement ([#12294](https://github.com/cloudquery/cloudquery/issues/12294)) ([687f9b9](https://github.com/cloudquery/cloudquery/commit/687f9b9fc224248dda9ce73402f1408c6ce11ce2))

## [3.10.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.9.2...cli-v3.10.0) (2023-07-18)


### Features

* **cli:** Add OpenTelemetry support via otel_endpoint ([#12268](https://github.com/cloudquery/cloudquery/issues/12268)) ([3091166](https://github.com/cloudquery/cloudquery/commit/3091166598c9ed665d3b7354e49f6333f40b8109))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8e2219b ([#12220](https://github.com/cloudquery/cloudquery/issues/12220)) ([24e8fb5](https://github.com/cloudquery/cloudquery/commit/24e8fb588740896fe11a660e8b80231e741b753c))

## [3.9.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.9.1...cli-v3.9.2) (2023-07-14)


### Bug Fixes

* **cmd-migrate:** Set `NoConnection` to true ([#12172](https://github.com/cloudquery/cloudquery/issues/12172)) ([f21dc42](https://github.com/cloudquery/cloudquery/commit/f21dc423030a4421567fd22a690e2c03825a07dd))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.7.0 ([#12166](https://github.com/cloudquery/cloudquery/issues/12166)) ([94390dd](https://github.com/cloudquery/cloudquery/commit/94390dde19d0c37fee9d035219d62f6ae7edb127))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.7.1 ([#12178](https://github.com/cloudquery/cloudquery/issues/12178)) ([8e88bf3](https://github.com/cloudquery/cloudquery/commit/8e88bf3c4bee1d63da61d0463038b645cfae8187))

## [3.9.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.9.0...cli-v3.9.1) (2023-07-13)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0a52533 ([#12091](https://github.com/cloudquery/cloudquery/issues/12091)) ([927cefa](https://github.com/cloudquery/cloudquery/commit/927cefa943ec3969a2ec39b628bc1eba545a2108))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to a2a76eb ([#12104](https://github.com/cloudquery/cloudquery/issues/12104)) ([311f474](https://github.com/cloudquery/cloudquery/commit/311f4749af2491a606f29483190717a5fe238da6))
* Improve version mismatch errors to include plugin type ([#12151](https://github.com/cloudquery/cloudquery/issues/12151)) ([137b0fe](https://github.com/cloudquery/cloudquery/commit/137b0fef57ebad7678ea5fcf6fafeb16abd18247))

## [3.9.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.8.1...cli-v3.9.0) (2023-07-07)


### Features

* **cli:** Add migrate v3 ([#12051](https://github.com/cloudquery/cloudquery/issues/12051)) ([56c9c04](https://github.com/cloudquery/cloudquery/commit/56c9c04d0e41f1ccb63f710dc7d74b0766f59c8b))


### Bug Fixes

* **cli:** Provide helpful message when write fails ([#12056](https://github.com/cloudquery/cloudquery/issues/12056)) ([a6d4ae9](https://github.com/cloudquery/cloudquery/commit/a6d4ae9e4cc4bf24c2cba814dd934d87dd0a198f))
* **postgresql:** Rerun release please ([#12002](https://github.com/cloudquery/cloudquery/issues/12002)) ([9d12843](https://github.com/cloudquery/cloudquery/commit/9d12843462d1019d26bc239f8f928bf5f62940cf))

## [3.8.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.8.0...cli-v3.8.1) (2023-07-06)


### Bug Fixes

* **cli:** Make source_name and sync_time nullable ([#11997](https://github.com/cloudquery/cloudquery/issues/11997)) ([1045c56](https://github.com/cloudquery/cloudquery/commit/1045c56dcaa71c2fb79af004ee88d880326640b4))

## [3.8.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.7.0...cli-v3.8.0) (2023-07-03)


### Features

* Handle State backends in CLI for v3 protocol ([#11899](https://github.com/cloudquery/cloudquery/issues/11899)) ([91b1b75](https://github.com/cloudquery/cloudquery/commit/91b1b75ef15ab31cd7b552ad72ec40ca52d7f59f))
* Handle State backends in CLI for v3 protocol ([#11899](https://github.com/cloudquery/cloudquery/issues/11899)) ([ce0dd7e](https://github.com/cloudquery/cloudquery/commit/ce0dd7ead2abc802de8a70083e81c557758737f6))


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to df3b664 ([#11882](https://github.com/cloudquery/cloudquery/issues/11882)) ([9635b22](https://github.com/cloudquery/cloudquery/commit/9635b22b10a2cd9ca0f91819cffb7f4ba75dc2d9))

## [3.7.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.6.1...cli-v3.7.0) (2023-07-03)


### Features

* Support state backend in proto v3 ([#11896](https://github.com/cloudquery/cloudquery/issues/11896)) ([8674314](https://github.com/cloudquery/cloudquery/commit/867431438761242ccbc763fbce96c04a49c2ade7))


### Bug Fixes

* **cli:** Add variable support ([#11870](https://github.com/cloudquery/cloudquery/issues/11870)) ([68973c4](https://github.com/cloudquery/cloudquery/commit/68973c4f269744e988df5722693e29656b8f9939))
* **deps:** Update github.com/apache/arrow/go/v13 digest to 5a06b2e ([#11857](https://github.com/cloudquery/cloudquery/issues/11857)) ([43c2f5f](https://github.com/cloudquery/cloudquery/commit/43c2f5f3a893e5286f67c4943a9d1bc2736e2aeb))
* Make sure variables start with @[@plugins](https://github.com/plugins). ([#11888](https://github.com/cloudquery/cloudquery/issues/11888)) ([6e1ece9](https://github.com/cloudquery/cloudquery/commit/6e1ece9d1053df63eeebe18dcd21eedbe7092a7d))

## [3.6.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.6.0...cli-v3.6.1) (2023-06-30)


### Bug Fixes

* **cli:** Fix sync in protov3 ([#11822](https://github.com/cloudquery/cloudquery/issues/11822)) ([9a9c202](https://github.com/cloudquery/cloudquery/commit/9a9c20207c8ca777b9f4bafa9c960406e8f25a17))

## [3.6.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.5.4...cli-v3.6.0) (2023-06-28)


### Features

* **cli:** Upgrade to SDK v4, protocol v3 ([#11683](https://github.com/cloudquery/cloudquery/issues/11683)) ([1593f2d](https://github.com/cloudquery/cloudquery/commit/1593f2dcfe4b9407cd3157ed871e5d8814b9104b))


### Bug Fixes

* CLI v4: issue config deprecation warnings, pass options to plugin-level spec ([#11766](https://github.com/cloudquery/cloudquery/issues/11766)) ([16264a0](https://github.com/cloudquery/cloudquery/commit/16264a0b0c4325ef6c93c6b56a2c4e1d3de2ead1))
* **CLI:** Multiple migrations ([#11791](https://github.com/cloudquery/cloudquery/issues/11791)) ([df01ac4](https://github.com/cloudquery/cloudquery/commit/df01ac4e42005f87a47edf2dd7300d729300dc31))
* **cli:** Set SkipDependentTables, DeterministicCqId ([#11759](https://github.com/cloudquery/cloudquery/issues/11759)) ([2bcb1c9](https://github.com/cloudquery/cloudquery/commit/2bcb1c90889042f7a0a64160b8c7fddf8cca23b4))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.0 ([#11720](https://github.com/cloudquery/cloudquery/issues/11720)) ([7ef521d](https://github.com/cloudquery/cloudquery/commit/7ef521db1423c6f0de197b08c73adf22c896f999))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.1 ([#11722](https://github.com/cloudquery/cloudquery/issues/11722)) ([309be72](https://github.com/cloudquery/cloudquery/commit/309be7276d7de157013c281b6fb3934513898b3f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.3 ([#11726](https://github.com/cloudquery/cloudquery/issues/11726)) ([f0ca611](https://github.com/cloudquery/cloudquery/commit/f0ca61195014bde707761a15efa27a92955b59db))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.4 ([#11753](https://github.com/cloudquery/cloudquery/issues/11753)) ([cd4fe1c](https://github.com/cloudquery/cloudquery/commit/cd4fe1c54f85f8511252bebd5671361618ddb0d3))

## [3.5.4](https://github.com/cloudquery/cloudquery/compare/cli-v3.5.3...cli-v3.5.4) (2023-06-20)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/plugin-pb-go` to `v1.1.0` ([333e122](https://github.com/cloudquery/cloudquery/commit/333e12233ad2bc84ef83f434ee7b14515951448f))

## [3.5.3](https://github.com/cloudquery/cloudquery/compare/cli-v3.5.2...cli-v3.5.3) (2023-06-15)


### Bug Fixes

* Fix syncing multiple sources to multiple non-overlapping destinations ([#11612](https://github.com/cloudquery/cloudquery/issues/11612)) ([c9a5c42](https://github.com/cloudquery/cloudquery/commit/c9a5c42fdc03eb28c5ffa54fc17ec4093af0ad27))

## [3.5.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.5.1...cli-v3.5.2) (2023-06-13)


### Bug Fixes

* **cli:** Print full destinations string during sync ([#11437](https://github.com/cloudquery/cloudquery/issues/11437)) ([29e8503](https://github.com/cloudquery/cloudquery/commit/29e85031ab8208d28f2b26d0cc84746de32b0bbc))
* **cli:** Propagate destinations errors ([#11445](https://github.com/cloudquery/cloudquery/issues/11445)) ([fcc2289](https://github.com/cloudquery/cloudquery/commit/fcc22898489c89f65e17860b75f9f90b85b15eba))

## [3.5.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.5.0...cli-v3.5.1) (2023-06-06)


### Bug Fixes

* **cli-deps:** Update plugin-pb-go to 1.0.9 ([#11239](https://github.com/cloudquery/cloudquery/issues/11239)) ([5f159a7](https://github.com/cloudquery/cloudquery/commit/5f159a734f8d03012e25201861c77a6d6ee0dd53))
* **deps:** Update golang.org/x/exp digest to 2e198f4 ([#11155](https://github.com/cloudquery/cloudquery/issues/11155)) ([c46c62b](https://github.com/cloudquery/cloudquery/commit/c46c62b68692f527485d7f4b84265abc5dc1142c))
* **deps:** Update google.golang.org/genproto digest to e85fd2c ([#11156](https://github.com/cloudquery/cloudquery/issues/11156)) ([dbe7e92](https://github.com/cloudquery/cloudquery/commit/dbe7e9293d693a6821570e0e0b80202a936b6d3c))

## [3.5.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.4.0...cli-v3.5.0) (2023-05-25)


### Features

* **cli:** Migrate support SDK V3 arrow native ([#10934](https://github.com/cloudquery/cloudquery/issues/10934)) ([4864235](https://github.com/cloudquery/cloudquery/commit/4864235e6413c7825ec294bcbdb1ef7f85737958))

## [3.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.3.2...cli-v3.4.0) (2023-05-22)


### Features

* **cli:** Mark docker latest correctly ([26c8fe0](https://github.com/cloudquery/cloudquery/commit/26c8fe0ccc49a731c8ddf9eedbcd4eb7ace36f65))

## [3.3.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.3.1...cli-v3.3.2) (2023-05-18)


### Bug Fixes

* **cli:** Regression support 100MB msgs ([#10841](https://github.com/cloudquery/cloudquery/issues/10841)) ([9736cc6](https://github.com/cloudquery/cloudquery/commit/9736cc69f63f7eb2901bced5fbbe906a8f1c34e3))

## [3.3.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.3.0...cli-v3.3.1) (2023-05-15)


### Bug Fixes

* **cli:** Send sync time to new sources ([#10796](https://github.com/cloudquery/cloudquery/issues/10796)) ([8d9b5be](https://github.com/cloudquery/cloudquery/commit/8d9b5be519f6da469f71ae6ce485e710d220e340))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.0.8 ([#10798](https://github.com/cloudquery/cloudquery/issues/10798)) ([27ff430](https://github.com/cloudquery/cloudquery/commit/27ff430527932d59a4d488a6767547eda8853940))

## [3.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.2.1...cli-v3.3.0) (2023-05-15)


### Features

* **cli:** Support V2 sources and V1 destinations ([#10785](https://github.com/cloudquery/cloudquery/issues/10785)) ([e01db3b](https://github.com/cloudquery/cloudquery/commit/e01db3bc5348833865efc9b0c1ea5ab7575f3e5b))

## [3.2.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.2.0...cli-v3.2.1) (2023-05-09)


### Bug Fixes

* **cli:** Close send after write ([#10688](https://github.com/cloudquery/cloudquery/issues/10688)) ([420bb36](https://github.com/cloudquery/cloudquery/commit/420bb36e0edb68a81e899cf196bbecb0344212e9))
* Fix typos in CLI output text and logs ([#10686](https://github.com/cloudquery/cloudquery/issues/10686)) ([ab7870a](https://github.com/cloudquery/cloudquery/commit/ab7870a551414cad73e9542dcc2360296ee93568))

## [3.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.1.0...cli-v3.2.0) (2023-05-09)


### Features

* **deps:** Upgrade to Apache Arrow v13 (latest `cqmain`) ([#10605](https://github.com/cloudquery/cloudquery/issues/10605)) ([a55da3d](https://github.com/cloudquery/cloudquery/commit/a55da3dbefafdc68a6bda2d5f1d334d12dd97b97))


### Bug Fixes

* **cli:** Fix panic in no-migrate mode ([#10636](https://github.com/cloudquery/cloudquery/issues/10636)) ([083cba8](https://github.com/cloudquery/cloudquery/commit/083cba872ed9665551440484537e6b5e384f78f1))

## [3.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v3.0.2...cli-v3.1.0) (2023-05-08)


### Features

* **cli:** Move CLI to use plugin-pb instead of plugin-sdk ([#10565](https://github.com/cloudquery/cloudquery/issues/10565)) ([b270a5d](https://github.com/cloudquery/cloudquery/commit/b270a5d5891072f17a5dcba99d1e9b1260e80f24))

## [3.0.2](https://github.com/cloudquery/cloudquery/compare/cli-v3.0.1...cli-v3.0.2) (2023-05-02)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v12 digest to 0ea1a10 ([#10461](https://github.com/cloudquery/cloudquery/issues/10461)) ([022709f](https://github.com/cloudquery/cloudquery/commit/022709f710cc6d95aee60260d6f58991698bbf42))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.5.0 ([#10390](https://github.com/cloudquery/cloudquery/issues/10390)) ([f706688](https://github.com/cloudquery/cloudquery/commit/f706688b2f5b8393d09d57020d31fb1d280f0dbd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.5.1 ([#10448](https://github.com/cloudquery/cloudquery/issues/10448)) ([cc85b93](https://github.com/cloudquery/cloudquery/commit/cc85b939fe945939caf72f8c08095e1e744b9ee8))

## [3.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v3.0.0...cli-v3.0.1) (2023-04-25)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.4.0 ([#10278](https://github.com/cloudquery/cloudquery/issues/10278)) ([a0a713e](https://github.com/cloudquery/cloudquery/commit/a0a713e8490b970b9d8bfaa1b50e01f43ff51c36))

## [3.0.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.5.3...cli-v3.0.0) (2023-04-20)


### ⚠ BREAKING CHANGES

* With this CLI version the `tables:` source spec configuration is now required. We're making it required as the previous default of `["*"]` (all tables) is not suitable for production usage as it can be slow to sync all tables on popular plugins like AWS, GCP and Azure.

### Features

* **cli:** Upgrade to `github.com/cloudquery/plugin-sdk/v2` ([#9933](https://github.com/cloudquery/cloudquery/issues/9933)) ([a4a8f3e](https://github.com/cloudquery/cloudquery/commit/a4a8f3e91fe503964706e70b871e992c780c51f9)), closes [#9932](https://github.com/cloudquery/cloudquery/issues/9932)
* Update to SDK v2.3.8 ([277e151](https://github.com/cloudquery/cloudquery/commit/277e151c97455111d24017c0e6d2193e7412a4cf))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.45.0 ([#9863](https://github.com/cloudquery/cloudquery/issues/9863)) ([2799d62](https://github.com/cloudquery/cloudquery/commit/2799d62518283ac304beecda9478f8f2db43cdc5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.2.0 ([#10135](https://github.com/cloudquery/cloudquery/issues/10135)) ([cf33b89](https://github.com/cloudquery/cloudquery/commit/cf33b892ead0bb231e3956aa70967de552a21624))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.2.2 ([#10143](https://github.com/cloudquery/cloudquery/issues/10143)) ([8f887e0](https://github.com/cloudquery/cloudquery/commit/8f887e05de2096e8efd1e55863a8cf3c7620ccc3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.0 ([#10163](https://github.com/cloudquery/cloudquery/issues/10163)) ([9a7f214](https://github.com/cloudquery/cloudquery/commit/9a7f21460772200e7a588409ebc7eb19f97b195b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.1 ([#10175](https://github.com/cloudquery/cloudquery/issues/10175)) ([5b53423](https://github.com/cloudquery/cloudquery/commit/5b53423e72672f6c2bfb8ae00cfce1641410443e))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.3 ([#10187](https://github.com/cloudquery/cloudquery/issues/10187)) ([b185248](https://github.com/cloudquery/cloudquery/commit/b1852480b6ec8b721d94c72d8435051352f26932))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.4 ([#10196](https://github.com/cloudquery/cloudquery/issues/10196)) ([c6d2f59](https://github.com/cloudquery/cloudquery/commit/c6d2f59c7d77177a351cb82ecdc381dec6aad30c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.5 ([#10200](https://github.com/cloudquery/cloudquery/issues/10200)) ([5a33693](https://github.com/cloudquery/cloudquery/commit/5a33693fe29f7068b03d80be1859d6e479c42c0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v2 to v2.3.6 ([#10208](https://github.com/cloudquery/cloudquery/issues/10208)) ([91c80a7](https://github.com/cloudquery/cloudquery/commit/91c80a795b46480447cfaef67c4db721a31e3206))

## [2.5.3](https://github.com/cloudquery/cloudquery/compare/cli-v2.5.2...cli-v2.5.3) (2023-04-04)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 10a5072 ([#9587](https://github.com/cloudquery/cloudquery/issues/9587)) ([31f913f](https://github.com/cloudquery/cloudquery/commit/31f913f8e3538a2ba41b089bb11eae78aaf42ab2))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.1 ([#9520](https://github.com/cloudquery/cloudquery/issues/9520)) ([202c31b](https://github.com/cloudquery/cloudquery/commit/202c31b2788c3df35b5df7d07fdc750f92e7bb23))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.2 ([#9661](https://github.com/cloudquery/cloudquery/issues/9661)) ([a27dc84](https://github.com/cloudquery/cloudquery/commit/a27dc84a9b67b68b5b75b04dd3afe13e2c556082))
* **deps:** Update module github.com/mattn/go-isatty to v0.0.18 ([#9609](https://github.com/cloudquery/cloudquery/issues/9609)) ([5b2908e](https://github.com/cloudquery/cloudquery/commit/5b2908e8260c6e48f8c5fd6b8bd6c772f0c779d1))

## [2.5.2](https://github.com/cloudquery/cloudquery/compare/cli-v2.5.1...cli-v2.5.2) (2023-03-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.0 ([#9167](https://github.com/cloudquery/cloudquery/issues/9167)) ([49d6477](https://github.com/cloudquery/cloudquery/commit/49d647730a85ea6fae51e97194ba61c0625d1331))

## [2.5.1](https://github.com/cloudquery/cloudquery/compare/cli-v2.5.0...cli-v2.5.1) (2023-03-14)


### Bug Fixes

* **cmd-tables:** Call terminate client after docs generation ([#9025](https://github.com/cloudquery/cloudquery/issues/9025)) ([80ef109](https://github.com/cloudquery/cloudquery/commit/80ef1096106a2564d6cd94b85d1dbedf1db1a436))

## [2.5.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.4.1...cli-v2.5.0) (2023-03-14)


### Features

* Add command to generate sources tables ([#8803](https://github.com/cloudquery/cloudquery/issues/8803)) ([b50b5d7](https://github.com/cloudquery/cloudquery/commit/b50b5d7b0b17cfc3248daf2a405293a82cb0a818))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.43.0 ([#8949](https://github.com/cloudquery/cloudquery/issues/8949)) ([31dfc63](https://github.com/cloudquery/cloudquery/commit/31dfc634850b699ba7bb7876399270a7367d6c7e))

## [2.4.1](https://github.com/cloudquery/cloudquery/compare/cli-v2.4.0...cli-v2.4.1) (2023-03-07)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to c95f2b4 ([#8560](https://github.com/cloudquery/cloudquery/issues/8560)) ([9c3bd5b](https://github.com/cloudquery/cloudquery/commit/9c3bd5b68f9741a360fde6c54bf3f5f3efe06d9e))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.41.0 ([#8682](https://github.com/cloudquery/cloudquery/issues/8682)) ([ea9d065](https://github.com/cloudquery/cloudquery/commit/ea9d065ae9f77c6dd990570974630ae6ac3f153e))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.42.0 ([#8725](https://github.com/cloudquery/cloudquery/issues/8725)) ([b83b277](https://github.com/cloudquery/cloudquery/commit/b83b277a2421d1caf46a26c3229041b27a3da148))
* **deps:** Update module github.com/rivo/uniseg to v0.4.4 ([#8576](https://github.com/cloudquery/cloudquery/issues/8576)) ([7876a24](https://github.com/cloudquery/cloudquery/commit/7876a24857ac71de530d824fb48a83ff108f7367))
* **deps:** Update module github.com/stretchr/testify to v1.8.2 ([#8599](https://github.com/cloudquery/cloudquery/issues/8599)) ([2ec8086](https://github.com/cloudquery/cloudquery/commit/2ec808677328410cc96c97a693ef65022d314c32))

## [2.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.10...cli-v2.4.0) (2023-02-28)


### Features

* Better handling of Ctrl+C, log failure reason when sync ends abruptly ([#7756](https://github.com/cloudquery/cloudquery/issues/7756)) ([4fbaefe](https://github.com/cloudquery/cloudquery/commit/4fbaefe3cf7707a6fa642fa71879e57f921613d8))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.39.0 ([#8344](https://github.com/cloudquery/cloudquery/issues/8344)) ([9c57544](https://github.com/cloudquery/cloudquery/commit/9c57544d06f9a774adcc659bcabd2518a905bdaa))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.39.1 ([#8371](https://github.com/cloudquery/cloudquery/issues/8371)) ([e3274c1](https://github.com/cloudquery/cloudquery/commit/e3274c109739bc107387627d340a713470c3a3c1))
* Update CLI SDK to sync sources in order they appear in config ([#8403](https://github.com/cloudquery/cloudquery/issues/8403)) ([e36e891](https://github.com/cloudquery/cloudquery/commit/e36e891ce777ea9f0317d79252c18ff58c8c0218))

## [2.3.10](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.9...cli-v2.3.10) (2023-02-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.38.2 ([#8156](https://github.com/cloudquery/cloudquery/issues/8156)) ([ac2d2d7](https://github.com/cloudquery/cloudquery/commit/ac2d2d70d5c4bc45fb8734bd4deb8a1e36074f6d))
* **deps:** Update module golang.org/x/net to v0.7.0 [SECURITY] ([#8176](https://github.com/cloudquery/cloudquery/issues/8176)) ([fc4cef8](https://github.com/cloudquery/cloudquery/commit/fc4cef86dce4ca76ca8397e897ab744e48975834))

## [2.3.9](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.8...cli-v2.3.9) (2023-02-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.36.0 ([#7809](https://github.com/cloudquery/cloudquery/issues/7809)) ([c85a9cb](https://github.com/cloudquery/cloudquery/commit/c85a9cb697477520e94a1fd260c56b89da62fc87))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.36.1 ([#7930](https://github.com/cloudquery/cloudquery/issues/7930)) ([39dccc1](https://github.com/cloudquery/cloudquery/commit/39dccc1bf81f4eb02d181ba0c47b37038a4c5455))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.0 ([#7933](https://github.com/cloudquery/cloudquery/issues/7933)) ([dc9cffb](https://github.com/cloudquery/cloudquery/commit/dc9cffbf37bbc6fae73a20bf47e6bbf17e74d1f9))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.1 ([#8008](https://github.com/cloudquery/cloudquery/issues/8008)) ([c47aac0](https://github.com/cloudquery/cloudquery/commit/c47aac0b5e3190a04299713651b97e360043911f))

## [2.3.8](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.7...cli-v2.3.8) (2023-02-08)


### Bug Fixes

* **cli:** Fix brew latest ([#7830](https://github.com/cloudquery/cloudquery/issues/7830)) ([0a0db62](https://github.com/cloudquery/cloudquery/commit/0a0db626f0d5fc9e032e8ef057c389d5af3bdce3))

## [2.3.7](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.6...cli-v2.3.7) (2023-02-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.34.0 ([#7719](https://github.com/cloudquery/cloudquery/issues/7719)) ([6a33085](https://github.com/cloudquery/cloudquery/commit/6a33085c75adcf2387f7bbb5aa4f7a84ce7e2957))

## [2.3.6](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.5...cli-v2.3.6) (2023-02-01)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.1 ([#7614](https://github.com/cloudquery/cloudquery/issues/7614)) ([2fe665c](https://github.com/cloudquery/cloudquery/commit/2fe665cdd80d88c5699bb203bd7accd604dfba99))

## [2.3.5](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.4...cli-v2.3.5) (2023-02-01)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to f062dba ([#7531](https://github.com/cloudquery/cloudquery/issues/7531)) ([59d5575](https://github.com/cloudquery/cloudquery/commit/59d55758b0951553b8d246d1e78b4e3917ff1976))
* **deps:** Update google.golang.org/genproto digest to 1c01626 ([#7533](https://github.com/cloudquery/cloudquery/issues/7533)) ([c549c27](https://github.com/cloudquery/cloudquery/commit/c549c275077f1cdfb9df0b3f3c129cbf0b150552))
* **deps:** Update module github.com/avast/retry-go/v4 to v4.3.2 ([#7542](https://github.com/cloudquery/cloudquery/issues/7542)) ([7219fc0](https://github.com/cloudquery/cloudquery/commit/7219fc0f0f968812f511f2cf0412f4fd8f3594af))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.0 ([#7595](https://github.com/cloudquery/cloudquery/issues/7595)) ([c5adc75](https://github.com/cloudquery/cloudquery/commit/c5adc750d4b0242563997c04c582f8da27913095))

## [2.3.4](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.3...cli-v2.3.4) (2023-01-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.32.0 ([#7334](https://github.com/cloudquery/cloudquery/issues/7334)) ([b684122](https://github.com/cloudquery/cloudquery/commit/b68412222219f9ca160c0753290709d52de7fcd6))

## [2.3.3](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.2...cli-v2.3.3) (2023-01-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.30.0 ([#7222](https://github.com/cloudquery/cloudquery/issues/7222)) ([73ca21c](https://github.com/cloudquery/cloudquery/commit/73ca21c4259545f7e949c9d780d8184db475d2ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.31.0 ([#7228](https://github.com/cloudquery/cloudquery/issues/7228)) ([36e8549](https://github.com/cloudquery/cloudquery/commit/36e8549f722658d909865723630fad1b2821db62))
* Fix discovery error check ([#7288](https://github.com/cloudquery/cloudquery/issues/7288)) ([f0d5c24](https://github.com/cloudquery/cloudquery/commit/f0d5c24486414c93461d9d00eca238cf96079249))
* Pass cq-dir in to discovery client ([#7291](https://github.com/cloudquery/cloudquery/issues/7291)) ([30698f7](https://github.com/cloudquery/cloudquery/commit/30698f7efe2e9349faec234603afaf229ab111c9))

## [2.3.2](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.1...cli-v2.3.2) (2023-01-26)


### Bug Fixes

* **cli:** Use `syncConnectionV0` for `v0` plugins ([942675b](https://github.com/cloudquery/cloudquery/commit/942675b12058376167e17a9c3f92dc0b170d743c))

## [2.3.1](https://github.com/cloudquery/cloudquery/compare/cli-v2.3.0...cli-v2.3.1) (2023-01-25)


### Bug Fixes

* **cli:** Continue to next source after successful sync/migrate ([#7192](https://github.com/cloudquery/cloudquery/issues/7192)) ([02a405f](https://github.com/cloudquery/cloudquery/commit/02a405f4420477ba95b089e0e6f3c8ab8cb4af79))
* **cli:** Continue to next source after successful sync/migrate ([#7192](https://github.com/cloudquery/cloudquery/issues/7192)) ([e50123c](https://github.com/cloudquery/cloudquery/commit/e50123c22c576d69d6f636a4eb99c945f769fb37))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.29.0 ([#7121](https://github.com/cloudquery/cloudquery/issues/7121)) ([b7441c9](https://github.com/cloudquery/cloudquery/commit/b7441c93c274ae3a6009474a2b28f44a172dd6dc))

## [2.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.2.0...cli-v2.3.0) (2023-01-24)


### Features

* **cli:** Update CLI to support source v1 protocol ([#6986](https://github.com/cloudquery/cloudquery/issues/6986)) ([fe8ff12](https://github.com/cloudquery/cloudquery/commit/fe8ff127bc0ee7f36d2004ee30745e28edf2e8d0))
* Log received signal when shutting down ([#6933](https://github.com/cloudquery/cloudquery/issues/6933)) ([7d9d8cd](https://github.com/cloudquery/cloudquery/commit/7d9d8cd51ecf6d2206f4d13fada307952a0cf56c))

## [2.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.1.1...cli-v2.2.0) (2023-01-17)


### Features

* **cli:** Print and log sources and destinations versions ([#6842](https://github.com/cloudquery/cloudquery/issues/6842)) ([b32363b](https://github.com/cloudquery/cloudquery/commit/b32363bda8a110e74067674655e01d24d97cac93))

## [2.1.1](https://github.com/cloudquery/cloudquery/compare/cli-v2.1.0...cli-v2.1.1) (2023-01-17)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.2 ([#6695](https://github.com/cloudquery/cloudquery/issues/6695)) ([694ab9f](https://github.com/cloudquery/cloudquery/commit/694ab9f3e20473146e3620d7b03bb17eb259d697))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.0 ([#6745](https://github.com/cloudquery/cloudquery/issues/6745)) ([9c41854](https://github.com/cloudquery/cloudquery/commit/9c418547c3bbff97449765e337182230fb5e40d5))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.1 ([#6805](https://github.com/cloudquery/cloudquery/issues/6805)) ([9da0ce2](https://github.com/cloudquery/cloudquery/commit/9da0ce283f50410eb9274375ec1d22131a80d937))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.26.0 ([#6839](https://github.com/cloudquery/cloudquery/issues/6839)) ([6ccda8d](https://github.com/cloudquery/cloudquery/commit/6ccda8d0bc6e7ce75f4a64a18911e349ccaac277))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.27.0 ([#6856](https://github.com/cloudquery/cloudquery/issues/6856)) ([545799b](https://github.com/cloudquery/cloudquery/commit/545799bb0481087e187b5f27c88f5dde9c99f2f0))

## [2.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.31...cli-v2.1.0) (2023-01-10)


### Features

* Hacker News source plugin ([#6336](https://github.com/cloudquery/cloudquery/issues/6336)) ([183299e](https://github.com/cloudquery/cloudquery/commit/183299e8f24c67ed7212e5285b69729d9f591afd))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.21.0 ([#6382](https://github.com/cloudquery/cloudquery/issues/6382)) ([5baea40](https://github.com/cloudquery/cloudquery/commit/5baea40d2aec4e807db839c928be2e037d572bef))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.22.0 ([#6516](https://github.com/cloudquery/cloudquery/issues/6516)) ([b7e4e73](https://github.com/cloudquery/cloudquery/commit/b7e4e737a5f4d8f254960426ea8ba555d8f9b944))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.23.0 ([#6522](https://github.com/cloudquery/cloudquery/issues/6522)) ([ce24f1d](https://github.com/cloudquery/cloudquery/commit/ce24f1d64394cbb5ab07dcaa4af66c53f77f700f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.1 ([#6553](https://github.com/cloudquery/cloudquery/issues/6553)) ([392b848](https://github.com/cloudquery/cloudquery/commit/392b848b3124f9cf28f6234fdb9a43d671069879))

## [2.0.31](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.30...cli-v2.0.31) (2023-01-05)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.18.0 ([#6339](https://github.com/cloudquery/cloudquery/issues/6339)) ([158365a](https://github.com/cloudquery/cloudquery/commit/158365a78dfa4389074f716a0f581f18fedc1080))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.19.0 ([#6363](https://github.com/cloudquery/cloudquery/issues/6363)) ([ae6967c](https://github.com/cloudquery/cloudquery/commit/ae6967c22002c554a083f444eb611ac3e6d2698f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.20.0 ([#6376](https://github.com/cloudquery/cloudquery/issues/6376)) ([d6187ec](https://github.com/cloudquery/cloudquery/commit/d6187ec584f13be4fe9362dd393385b19d386113))

## [2.0.30](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.29...cli-v2.0.30) (2023-01-03)


### Bug Fixes

* **cli:** Update progress bar on secondly interval ([#6155](https://github.com/cloudquery/cloudquery/issues/6155)) ([01a85b1](https://github.com/cloudquery/cloudquery/commit/01a85b1ebeac15dc4276ec38f236f35b0dafd11c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.1 ([#6214](https://github.com/cloudquery/cloudquery/issues/6214)) ([53b2415](https://github.com/cloudquery/cloudquery/commit/53b241508d7511d4b5fa74cc4262d180c1e6df66))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.17.0 ([#6256](https://github.com/cloudquery/cloudquery/issues/6256)) ([b19f6cd](https://github.com/cloudquery/cloudquery/commit/b19f6cd8e2c39994aeb19d78e78e927d6c3cf580))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.17.2 ([#6260](https://github.com/cloudquery/cloudquery/issues/6260)) ([805972a](https://github.com/cloudquery/cloudquery/commit/805972aa67ce54e3358501c6b7ee5d85e5f65cac))
* **deps:** Update module github.com/schollz/progressbar/v3 to v3.12.2 ([#6176](https://github.com/cloudquery/cloudquery/issues/6176)) ([11a693e](https://github.com/cloudquery/cloudquery/commit/11a693e776e1dc07e6b03cf6673428cd72a05ad4))

## [2.0.29](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.28...cli-v2.0.29) (2022-12-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.14.0 ([#6025](https://github.com/cloudquery/cloudquery/issues/6025)) ([35b2cfc](https://github.com/cloudquery/cloudquery/commit/35b2cfc7fc7bcdaceb7ee674e3a17f0f5673b366))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.0 ([#6071](https://github.com/cloudquery/cloudquery/issues/6071)) ([684b525](https://github.com/cloudquery/cloudquery/commit/684b525aaa285fcae70dd87af56679c1205adebe))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.1 ([#6079](https://github.com/cloudquery/cloudquery/issues/6079)) ([650659c](https://github.com/cloudquery/cloudquery/commit/650659c3c6766df571868e2ec3a2007cb76696eb))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.0 ([#6098](https://github.com/cloudquery/cloudquery/issues/6098)) ([7bacdf3](https://github.com/cloudquery/cloudquery/commit/7bacdf3364716eab08fa1a84ae4047b42edeee7e))

## [2.0.28](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.27...cli-v2.0.28) (2022-12-27)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.13.1 ([#5897](https://github.com/cloudquery/cloudquery/issues/5897)) ([ad15915](https://github.com/cloudquery/cloudquery/commit/ad15915f2951a75729859f6f1377ed789f8ba115))

## [2.0.27](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.26...cli-v2.0.27) (2022-12-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.2 ([#5583](https://github.com/cloudquery/cloudquery/issues/5583)) ([d721c4e](https://github.com/cloudquery/cloudquery/commit/d721c4e06b8a97b5373215aca0e4ed64942ac489))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.3 ([#5639](https://github.com/cloudquery/cloudquery/issues/5639)) ([6452d0e](https://github.com/cloudquery/cloudquery/commit/6452d0ed5a44abad9d7530af6e79cde6504d0c4c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.4 ([#5649](https://github.com/cloudquery/cloudquery/issues/5649)) ([b4aa889](https://github.com/cloudquery/cloudquery/commit/b4aa889e396db3b0887d1684e4bc07da6050af43))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.5 ([#5661](https://github.com/cloudquery/cloudquery/issues/5661)) ([b354b8a](https://github.com/cloudquery/cloudquery/commit/b354b8a3683fa2bc918c1002afac487427d65a5f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.6 ([#5790](https://github.com/cloudquery/cloudquery/issues/5790)) ([8e2663c](https://github.com/cloudquery/cloudquery/commit/8e2663c17c3347afd5e53f665462adc3e709c96c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.7 ([#5797](https://github.com/cloudquery/cloudquery/issues/5797)) ([15da529](https://github.com/cloudquery/cloudquery/commit/15da5294786fa2656228ca5bbc48ef1fc44e486b))

## [2.0.26](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.25...cli-v2.0.26) (2022-12-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.2 ([#5497](https://github.com/cloudquery/cloudquery/issues/5497)) ([c1876cf](https://github.com/cloudquery/cloudquery/commit/c1876cf793b43d825a25fb3c9ba4996e4b09964f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.0 ([#5539](https://github.com/cloudquery/cloudquery/issues/5539)) ([fb71293](https://github.com/cloudquery/cloudquery/commit/fb71293d5cfe1b2ef32ba83d604ac3c48e662bce))

## [2.0.25](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.24...cli-v2.0.25) (2022-12-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.1 ([#5458](https://github.com/cloudquery/cloudquery/issues/5458)) ([58b7432](https://github.com/cloudquery/cloudquery/commit/58b74321cd253c9a843c8c103f324abb93952195))

## [2.0.24](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.23...cli-v2.0.24) (2022-12-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.0 ([#5416](https://github.com/cloudquery/cloudquery/issues/5416)) ([2e7ca35](https://github.com/cloudquery/cloudquery/commit/2e7ca35922fdb14fd717f582aaaa9693dae2ef4c))
* Migrate only tables specified in config ([#5424](https://github.com/cloudquery/cloudquery/issues/5424)) ([0ff8663](https://github.com/cloudquery/cloudquery/commit/0ff866320c5301f96b5d0c5f7c1a7a36e1b9d11f))

## [2.0.23](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.22...cli-v2.0.23) (2022-12-02)


### Bug Fixes

* **deps:** Update module google.golang.org/grpc to v1.51.0 ([#5231](https://github.com/cloudquery/cloudquery/issues/5231)) ([2498d05](https://github.com/cloudquery/cloudquery/commit/2498d05cb9f63b31e47ac9cb3e58125bf0e1f4ee))
* Filter results of getTablesForSpec to top-level tables in CLI ([#5294](https://github.com/cloudquery/cloudquery/issues/5294)) ([768e0c5](https://github.com/cloudquery/cloudquery/commit/768e0c5d2f5e41e162d4fb27cc04a56d148bbbdd))

## [2.0.22](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.21...cli-v2.0.22) (2022-11-30)


### Bug Fixes

* Delete stale entries only for tables selected in config ([#5098](https://github.com/cloudquery/cloudquery/issues/5098)) ([801e42e](https://github.com/cloudquery/cloudquery/commit/801e42ec2e65324f45569f834889d44110433e17))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.10.0 ([#5153](https://github.com/cloudquery/cloudquery/issues/5153)) ([ea1f77e](https://github.com/cloudquery/cloudquery/commit/ea1f77e910f430287600e74cedd7d3f4ae79eb18))
* **deps:** Update plugin-sdk for cli to v1.8.1 ([#5034](https://github.com/cloudquery/cloudquery/issues/5034)) ([b9de28f](https://github.com/cloudquery/cloudquery/commit/b9de28f7305c1931942710b4f3897bae0ac9203b))
* **deps:** Update plugin-sdk for cli to v1.8.2 ([#5076](https://github.com/cloudquery/cloudquery/issues/5076)) ([cab8860](https://github.com/cloudquery/cloudquery/commit/cab8860fbda1ff90d79f3881da2ced897d9d63a8))
* **deps:** Update plugin-sdk for cli to v1.9.0 ([#5095](https://github.com/cloudquery/cloudquery/issues/5095)) ([5d8658c](https://github.com/cloudquery/cloudquery/commit/5d8658c010761faf3c4e49f94ab1b864894b87ea))
* Fix spacing in Sync message ([#5091](https://github.com/cloudquery/cloudquery/issues/5091)) ([95511fc](https://github.com/cloudquery/cloudquery/commit/95511fc829ac95c24e5d2c4e1946e6121cd71d70))

## [2.0.21](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.20...cli-v2.0.21) (2022-11-23)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.8.0 ([#4968](https://github.com/cloudquery/cloudquery/issues/4968)) ([9e15184](https://github.com/cloudquery/cloudquery/commit/9e15184ac33cf75cd311ab0c56785b65913b5798))

## [2.0.20](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.19...cli-v2.0.20) (2022-11-22)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.7.0 ([#4905](https://github.com/cloudquery/cloudquery/issues/4905)) ([ec6c79f](https://github.com/cloudquery/cloudquery/commit/ec6c79fd5ee16c22cd55f20fdded70ba8341c00c))

## [2.0.19](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.18...cli-v2.0.19) (2022-11-21)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.6.0 ([#4843](https://github.com/cloudquery/cloudquery/issues/4843)) ([7bf42b2](https://github.com/cloudquery/cloudquery/commit/7bf42b2b8d13abb991e7b7f564fae84f1bc22a2e))

## [2.0.18](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.17...cli-v2.0.18) (2022-11-15)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.5.3 ([#4642](https://github.com/cloudquery/cloudquery/issues/4642)) ([4e39de6](https://github.com/cloudquery/cloudquery/commit/4e39de65b233fae2672d4bf46603b2227f191959))

## [2.0.17](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.16...cli-v2.0.17) (2022-11-15)


### Bug Fixes

* Close log file and analytics client on errors ([#4477](https://github.com/cloudquery/cloudquery/issues/4477)) ([b1bc131](https://github.com/cloudquery/cloudquery/commit/b1bc1317a550042a6b0aec3f7d04a13e1e5392d0))

## [2.0.16](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.15...cli-v2.0.16) (2022-11-14)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.5.2 ([#4557](https://github.com/cloudquery/cloudquery/issues/4557)) ([4a0dc53](https://github.com/cloudquery/cloudquery/commit/4a0dc5312c39c471a227241df27569cdc16f33d9))

## [2.0.15](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.14...cli-v2.0.15) (2022-11-14)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.5.1 ([#4498](https://github.com/cloudquery/cloudquery/issues/4498)) ([18cf5c9](https://github.com/cloudquery/cloudquery/commit/18cf5c90c41d1a72a02012e327a60307086a2b82))

## [2.0.14](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.13...cli-v2.0.14) (2022-11-13)


### Bug Fixes

* Error handling omissions ([#4486](https://github.com/cloudquery/cloudquery/issues/4486)) ([fa6c6e3](https://github.com/cloudquery/cloudquery/commit/fa6c6e37a5462f521ad5b0c0538618bcacd208c3))
* Error handling omissions in sync2 ([#4487](https://github.com/cloudquery/cloudquery/issues/4487)) ([82c8bdd](https://github.com/cloudquery/cloudquery/commit/82c8bdd11ada4ef317df3acace1ec2fcba24f9bb))

## [2.0.13](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.12...cli-v2.0.13) (2022-11-11)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.5.0 ([#4387](https://github.com/cloudquery/cloudquery/issues/4387)) ([cd1b727](https://github.com/cloudquery/cloudquery/commit/cd1b72727e7dd60104f856d01c6c8753c80e40f8))

## [2.0.12](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.11...cli-v2.0.12) (2022-11-10)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.4.1 ([#4290](https://github.com/cloudquery/cloudquery/issues/4290)) ([7d227ef](https://github.com/cloudquery/cloudquery/commit/7d227efcde7593e96e9bbb9ead2684d67696d673))

## [2.0.11](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.10...cli-v2.0.11) (2022-11-10)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.4.0 ([#4228](https://github.com/cloudquery/cloudquery/issues/4228)) ([dfaf6e2](https://github.com/cloudquery/cloudquery/commit/dfaf6e20ca93ae9f67aa5a80286cf72f84e76b42))

## [2.0.10](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.9...cli-v2.0.10) (2022-11-10)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.3.2 ([#4195](https://github.com/cloudquery/cloudquery/issues/4195)) ([7fd1e3d](https://github.com/cloudquery/cloudquery/commit/7fd1e3d22390219f186a89f6d8552d655c41c58e))

## [2.0.9](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.8...cli-v2.0.9) (2022-11-10)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.3.1 ([#4146](https://github.com/cloudquery/cloudquery/issues/4146)) ([0c521db](https://github.com/cloudquery/cloudquery/commit/0c521db2cecd7ccf7d1b86f97a451a45b6e70a19))
* Fix test destination plugin hang ([#4158](https://github.com/cloudquery/cloudquery/issues/4158)) ([d9f9d30](https://github.com/cloudquery/cloudquery/commit/d9f9d30238d25e8e7a6a4641ed71179735742939))

## [2.0.8](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.7...cli-v2.0.8) (2022-11-10)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.3.0 ([#4069](https://github.com/cloudquery/cloudquery/issues/4069)) ([8b4011e](https://github.com/cloudquery/cloudquery/commit/8b4011ee1207f6aab2bb745cbab58a48a400ca02))

## [2.0.7](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.6...cli-v2.0.7) (2022-11-09)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.2.0 ([#4038](https://github.com/cloudquery/cloudquery/issues/4038)) ([ffc242c](https://github.com/cloudquery/cloudquery/commit/ffc242cca72c2ec83c760629b7d84848d8bcb337))

## [2.0.6](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.5...cli-v2.0.6) (2022-11-09)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.1.2 ([#3985](https://github.com/cloudquery/cloudquery/issues/3985)) ([b36a681](https://github.com/cloudquery/cloudquery/commit/b36a681f605b78330ba3e7e8f8cda56da994bb1c))
* **deps:** Update plugin-sdk for csv to v1.1.0 ([#3918](https://github.com/cloudquery/cloudquery/issues/3918)) ([f1acd68](https://github.com/cloudquery/cloudquery/commit/f1acd688fcd90011cc9be1be2285e3fe9369e341))

## [2.0.5](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.4...cli-v2.0.5) (2022-11-09)


### Bug Fixes

* Respect --no-migrate option in sync2 ([#3979](https://github.com/cloudquery/cloudquery/issues/3979)) ([9958b4d](https://github.com/cloudquery/cloudquery/commit/9958b4dd6a0f58ca07ff4f0144de31c0eabda4ed))

## [2.0.4](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.3...cli-v2.0.4) (2022-11-09)


### Bug Fixes

* Optionally send --no-sentry when using managed plugins ([#3762](https://github.com/cloudquery/cloudquery/issues/3762)) ([ac93ddf](https://github.com/cloudquery/cloudquery/commit/ac93ddfb4fbab9d6f878dfab6df77cfe3a4195cf))

## [2.0.3](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.2...cli-v2.0.3) (2022-11-08)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.1.0 ([#3916](https://github.com/cloudquery/cloudquery/issues/3916)) ([bd17b3e](https://github.com/cloudquery/cloudquery/commit/bd17b3e854e18bf038abdb42677e1b14f328af51))

## [2.0.2](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.1...cli-v2.0.2) (2022-11-08)


### Bug Fixes

* Silence zerolog until initialized ([#3908](https://github.com/cloudquery/cloudquery/issues/3908)) ([80138ee](https://github.com/cloudquery/cloudquery/commit/80138ee0c47ead54309769eb898f5d1681a1d87b))

## [2.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v2.0.0...cli-v2.0.1) (2022-11-08)


### Bug Fixes

* **deps:** Upgrade plugin-sdk to v1.0.4 for plugins ([#3889](https://github.com/cloudquery/cloudquery/issues/3889)) ([6767243](https://github.com/cloudquery/cloudquery/commit/6767243ec70bfae7a4c457bf4b5edf013c54c392))

## [2.0.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.9...cli-v2.0.0) (2022-11-08)


### ⚠ BREAKING CHANGES

* Make path a required config parameter (#3872)

### Bug Fixes

* Make path a required config parameter ([#3872](https://github.com/cloudquery/cloudquery/issues/3872)) ([b0b4560](https://github.com/cloudquery/cloudquery/commit/b0b4560c571cab0332e586e1429f6ce66f91c224))

## [1.5.9](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.8...cli-v1.5.9) (2022-11-08)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1.0.3 ([#3847](https://github.com/cloudquery/cloudquery/issues/3847)) ([a252cbf](https://github.com/cloudquery/cloudquery/commit/a252cbf7e845405df510c52fe4e85103315bac74))

## [1.5.8](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.7...cli-v1.5.8) (2022-11-07)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v1 ([#3776](https://github.com/cloudquery/cloudquery/issues/3776)) ([68984c9](https://github.com/cloudquery/cloudquery/commit/68984c9a4dce0fe3b22b48a51120373ff1031934))

## [1.5.7](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.6...cli-v1.5.7) (2022-11-07)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.23 ([#3758](https://github.com/cloudquery/cloudquery/issues/3758)) ([6bf4d0a](https://github.com/cloudquery/cloudquery/commit/6bf4d0a0383f64e2509e017d028c1645a1fbf5a9))

## [1.5.6](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.5...cli-v1.5.6) (2022-11-06)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.22 ([#3679](https://github.com/cloudquery/cloudquery/issues/3679)) ([f79181f](https://github.com/cloudquery/cloudquery/commit/f79181f3ed6ead3b95c2f18e3e08445dc60c5efc))

## [1.5.5](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.4...cli-v1.5.5) (2022-11-06)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.21 ([#3631](https://github.com/cloudquery/cloudquery/issues/3631)) ([7b35c34](https://github.com/cloudquery/cloudquery/commit/7b35c3404d8034200ef38473b62b3584fec5a23f))

## [1.5.4](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.3...cli-v1.5.4) (2022-11-06)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.20 ([#3571](https://github.com/cloudquery/cloudquery/issues/3571)) ([0e99a81](https://github.com/cloudquery/cloudquery/commit/0e99a8102d8745692c8058eadcf31595e4277000))

## [1.5.3](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.2...cli-v1.5.3) (2022-11-03)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.19 ([#3502](https://github.com/cloudquery/cloudquery/issues/3502)) ([d4f5d68](https://github.com/cloudquery/cloudquery/commit/d4f5d686f0ffb4467017bf7773dd98543824918a))

## [1.5.2](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.1...cli-v1.5.2) (2022-11-02)


### Bug Fixes

* Properly set default telemetry level in cobra ([#3458](https://github.com/cloudquery/cloudquery/issues/3458)) ([31ee505](https://github.com/cloudquery/cloudquery/commit/31ee505475b698ef70b2a9a864c26787aeb946f5))

## [1.5.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.5.0...cli-v1.5.1) (2022-11-01)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.18 ([#3401](https://github.com/cloudquery/cloudquery/issues/3401)) ([1c68d33](https://github.com/cloudquery/cloudquery/commit/1c68d33adfedb82886d3f5b4cb77047913736ab6))

## [1.5.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.4.1...cli-v1.5.0) (2022-10-31)


### Features

* Update CLI to SDK v0.13.16 - CQTypes and v2 protocol ([#3359](https://github.com/cloudquery/cloudquery/issues/3359)) ([40e408b](https://github.com/cloudquery/cloudquery/commit/40e408ba56cae233acf2a084239a703092765967))

## [1.4.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.4.0...cli-v1.4.1) (2022-10-31)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.15 ([#3293](https://github.com/cloudquery/cloudquery/issues/3293)) ([edf3f70](https://github.com/cloudquery/cloudquery/commit/edf3f706b16363333412511391476addc39c9312))

## [1.4.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.8...cli-v1.4.0) (2022-10-30)


### Features

* Add migrate command and --no-migrate option to sync ([#3169](https://github.com/cloudquery/cloudquery/issues/3169)) ([b56be8b](https://github.com/cloudquery/cloudquery/commit/b56be8bb6f526cb767ef5648a262ddae1eebfb36))

## [1.3.8](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.7...cli-v1.3.8) (2022-10-27)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.13 ([#3213](https://github.com/cloudquery/cloudquery/issues/3213)) ([9a313bb](https://github.com/cloudquery/cloudquery/commit/9a313bb24316b02538d2abde79bd0873bf81fe03))
* **deps:** Update plugin-sdk for cli to v0.13.14 ([#3229](https://github.com/cloudquery/cloudquery/issues/3229)) ([47f346d](https://github.com/cloudquery/cloudquery/commit/47f346d727e9dbb0db821800fcbad6ee8fe325b9))

## [1.3.7](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.6...cli-v1.3.7) (2022-10-20)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.12 ([#3101](https://github.com/cloudquery/cloudquery/issues/3101)) ([404114c](https://github.com/cloudquery/cloudquery/commit/404114cc0a43fb9393ba83d7552fae38894556dd))

## [1.3.6](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.5...cli-v1.3.6) (2022-10-20)


### Bug Fixes

* Set Sentry server name to oss to make it fully anonymous ([#3089](https://github.com/cloudquery/cloudquery/issues/3089)) ([2c44927](https://github.com/cloudquery/cloudquery/commit/2c4492792c9b14ba1d22ff3eb6d1db4ae937c49d))

## [1.3.5](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.4...cli-v1.3.5) (2022-10-20)


### Bug Fixes

* **cli:** Update binary names to use Go releaser defaults ([#3080](https://github.com/cloudquery/cloudquery/issues/3080)) ([ab3b6f2](https://github.com/cloudquery/cloudquery/commit/ab3b6f27eee85c27bd7c91b8046cab5083adaaf5))

## [1.3.4](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.3...cli-v1.3.4) (2022-10-19)


### Bug Fixes

* **cli:** Update CLI doc command links ([485d6ad](https://github.com/cloudquery/cloudquery/commit/485d6ad8ac22fc3dc13d7902033f5d2a0f48ce78))

## [1.3.3](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.2...cli-v1.3.3) (2022-10-19)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.11 ([#3028](https://github.com/cloudquery/cloudquery/issues/3028)) ([bb62a54](https://github.com/cloudquery/cloudquery/commit/bb62a548875ecf079674880250250090960fff75))

## [1.3.2](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.1...cli-v1.3.2) (2022-10-19)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.10 ([#3013](https://github.com/cloudquery/cloudquery/issues/3013)) ([5b69b16](https://github.com/cloudquery/cloudquery/commit/5b69b1651df34bf2448d65004a09ec58655ee2f6))

## [1.3.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.3.0...cli-v1.3.1) (2022-10-18)


### Bug Fixes

* Minor adjustments to anonymized analytics ([#2990](https://github.com/cloudquery/cloudquery/issues/2990)) ([2102286](https://github.com/cloudquery/cloudquery/commit/21022862cb8fb023a365f09c72edc5b867526f59))

## [1.3.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.2.1...cli-v1.3.0) (2022-10-18)


### Features

* Add anonymised analytics ([#2619](https://github.com/cloudquery/cloudquery/issues/2619)) ([56d09d2](https://github.com/cloudquery/cloudquery/commit/56d09d25540f88a65b8a0f5f5f7f6fe6ba501403))

## [1.2.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.2.0...cli-v1.2.1) (2022-10-18)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.9 ([#2928](https://github.com/cloudquery/cloudquery/issues/2928)) ([017e8e0](https://github.com/cloudquery/cloudquery/commit/017e8e00791a547abd7c92677aaadfcb4a9e4e7a))

## [1.2.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.5...cli-v1.2.0) (2022-10-16)


### Features

* Deprecate --data-dir in favor of --cq-dir ([#2796](https://github.com/cloudquery/cloudquery/issues/2796)) ([75278ae](https://github.com/cloudquery/cloudquery/commit/75278aed376ffceea46d70fd464e7bd5c60fb4ad))

## [1.1.5](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.4...cli-v1.1.5) (2022-10-16)


### Bug Fixes

* **cli:** Deprecate color flag ([#2812](https://github.com/cloudquery/cloudquery/issues/2812)) ([9565195](https://github.com/cloudquery/cloudquery/commit/95651957931271a002a2ca5cc343842b9773aab6))

## [1.1.4](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.3...cli-v1.1.4) (2022-10-16)


### Bug Fixes

* Log timestamps in UTC and RFC3339 ([#2839](https://github.com/cloudquery/cloudquery/issues/2839)) ([44fe6ba](https://github.com/cloudquery/cloudquery/commit/44fe6ba0ab627e18f31290a81c1951ba70f47c6e))

## [1.1.3](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.2...cli-v1.1.3) (2022-10-14)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.8 ([#2850](https://github.com/cloudquery/cloudquery/issues/2850)) ([1a79e1c](https://github.com/cloudquery/cloudquery/commit/1a79e1c2d8ebf8c73afc200696748704088962c4))

## [1.1.2](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.1...cli-v1.1.2) (2022-10-13)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.7 ([#2780](https://github.com/cloudquery/cloudquery/issues/2780)) ([06fd929](https://github.com/cloudquery/cloudquery/commit/06fd92962a00f4cd67fe6fd7d8a6e868f9cc1bd7))

## [1.1.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.0...cli-v1.1.1) (2022-10-12)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.6 ([#2719](https://github.com/cloudquery/cloudquery/issues/2719)) ([dc10caa](https://github.com/cloudquery/cloudquery/commit/dc10caadc188ab9429994331420bc5dae27b2400))

## [1.1.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.9...cli-v1.1.0) (2022-10-12)


### Features

* Warn on usage with plugins with SDK < v0.13 ([#2696](https://github.com/cloudquery/cloudquery/issues/2696)) ([a96e1ec](https://github.com/cloudquery/cloudquery/commit/a96e1ec483a4d223541a665874fbffae8bf262a2))


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.13.5 ([#2592](https://github.com/cloudquery/cloudquery/issues/2592)) ([b45b73b](https://github.com/cloudquery/cloudquery/commit/b45b73b306a8504904124c9b02ee511fa7d64c1f))

## [1.0.9](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.8...cli-v1.0.9) (2022-10-12)


### Bug Fixes

* Use [files and directories] in sync command description ([#2652](https://github.com/cloudquery/cloudquery/issues/2652)) ([8b7caed](https://github.com/cloudquery/cloudquery/commit/8b7caedb6f51c0b009f19ffb9a66f94486793a71))

## [1.0.8](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.7...cli-v1.0.8) (2022-10-12)


### Bug Fixes

* Flush destination plugins when sync finish ([#2651](https://github.com/cloudquery/cloudquery/issues/2651)) ([117e791](https://github.com/cloudquery/cloudquery/commit/117e7912bd12ea7a03ca3e69cba147283df17612))

## [1.0.7](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.6...cli-v1.0.7) (2022-10-09)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.12.10 ([#2546](https://github.com/cloudquery/cloudquery/issues/2546)) ([0b03fb7](https://github.com/cloudquery/cloudquery/commit/0b03fb7304a82f02e9689c2be978f9bc8af8644c))

## [1.0.6](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.5...cli-v1.0.6) (2022-10-08)


### Bug Fixes

* **cli:** Close stdout when using --log-console ([#2459](https://github.com/cloudquery/cloudquery/issues/2459)) ([264c493](https://github.com/cloudquery/cloudquery/commit/264c493653e00c1c2a5b6e0fc886e4f94b80e5f0))
* **deps:** Update plugin-sdk for cli to v0.12.8 ([#2497](https://github.com/cloudquery/cloudquery/issues/2497)) ([33c0c46](https://github.com/cloudquery/cloudquery/commit/33c0c46941eba43a1fd6019402f2081d3769a84b))
* **deps:** Update plugin-sdk for cli to v0.12.9 ([#2511](https://github.com/cloudquery/cloudquery/issues/2511)) ([6787155](https://github.com/cloudquery/cloudquery/commit/678715514c2a7b4da5549ac0c95d647fd5f25748))
* Show sync time ([#2493](https://github.com/cloudquery/cloudquery/issues/2493)) ([014e8aa](https://github.com/cloudquery/cloudquery/commit/014e8aadcc436f3d556dd9e274a67242ec543a62))
* SourceName ([#2522](https://github.com/cloudquery/cloudquery/issues/2522)) ([0b7db32](https://github.com/cloudquery/cloudquery/commit/0b7db3275e66dcf376d9efd0f8b54c2b1be17671))

## [1.0.5](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.4...cli-v1.0.5) (2022-10-05)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.12.5 ([#2418](https://github.com/cloudquery/cloudquery/issues/2418)) ([3d94132](https://github.com/cloudquery/cloudquery/commit/3d941325de7b94878f09e5435f92e89e6a266ab1))
* **deps:** Update plugin-sdk for cli to v0.12.6 ([#2434](https://github.com/cloudquery/cloudquery/issues/2434)) ([112c015](https://github.com/cloudquery/cloudquery/commit/112c0159063e5ba80e870972528ee4e9ebcd9016))
* **deps:** Update plugin-sdk for cli to v0.12.7 ([#2447](https://github.com/cloudquery/cloudquery/issues/2447)) ([7579eed](https://github.com/cloudquery/cloudquery/commit/7579eed5ca78ce51aa61405763817779cc27a813))
* Remove unnecessary error wrapping ([#2415](https://github.com/cloudquery/cloudquery/issues/2415)) ([7296633](https://github.com/cloudquery/cloudquery/commit/72966336a3862b71ade658fce84c577830c4b2b9))

## [1.0.4](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.3...cli-v1.0.4) (2022-10-04)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.12.4 ([#2396](https://github.com/cloudquery/cloudquery/issues/2396)) ([519708f](https://github.com/cloudquery/cloudquery/commit/519708f5964dfb405fbe401b230060d424e5ef4a))

## [1.0.3](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.2...cli-v1.0.3) (2022-10-04)


### Bug Fixes

* Add back missing plugin logs ([#2389](https://github.com/cloudquery/cloudquery/issues/2389)) ([f3335a8](https://github.com/cloudquery/cloudquery/commit/f3335a8a1f71fb519628bc3721b8299ff133b824))

## [1.0.2](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.1...cli-v1.0.2) (2022-10-04)


### Bug Fixes

* **cli:** Dont truncate log (append only) ([#2384](https://github.com/cloudquery/cloudquery/issues/2384)) ([b0c1536](https://github.com/cloudquery/cloudquery/commit/b0c15367b80833ada353141707acdc5e9f8a2a49))

## [1.0.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.0...cli-v1.0.1) (2022-10-04)


### Bug Fixes

* **deps:** Update plugin-sdk for cli to v0.12.3 ([#2354](https://github.com/cloudquery/cloudquery/issues/2354)) ([64af793](https://github.com/cloudquery/cloudquery/commit/64af7935e0e973ac361aec9e0956eeece7d32978))

## [1.0.0](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.12...cli-v1.0.0) (2022-10-04)


### ⚠ BREAKING CHANGES

* [Official v1 release](https://www.cloudquery.io/blog/cloudquery-v1-release)

### Features

* [Official v1 release](https://www.cloudquery.io/blog/cloudquery-v1-release)

## [1.3.0-pre.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.2.1-pre.1...cli-v1.3.0-pre.1) (2022-09-30)


### Features

* **cli:** Use SourceClient and DestinationClient directly ([#2165](https://github.com/cloudquery/cloudquery/issues/2165)) ([e594e61](https://github.com/cloudquery/cloudquery/commit/e594e615de5217ca695592a23a2a18e9fee9cfe7))


### Bug Fixes

* ProgressBar output fix ([#2163](https://github.com/cloudquery/cloudquery/issues/2163)) ([85fbd58](https://github.com/cloudquery/cloudquery/commit/85fbd58ceb755f870b097731e33f36b70d9d97db))

## [1.2.1-pre.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.2.0-pre.1...cli-v1.2.1-pre.1) (2022-09-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v0.10.2 ([#2048](https://github.com/cloudquery/cloudquery/issues/2048)) ([e407991](https://github.com/cloudquery/cloudquery/commit/e4079914772d8191639b9935aa5970b8e27b082f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v0.11.0 ([#2135](https://github.com/cloudquery/cloudquery/issues/2135)) ([1729467](https://github.com/cloudquery/cloudquery/commit/1729467b2119555e18b15d73c91cd501ccf7ecb8))
* Version fetching code and test ([#2097](https://github.com/cloudquery/cloudquery/issues/2097)) ([f174f30](https://github.com/cloudquery/cloudquery/commit/f174f30822d390e41114828fbb54c8505ec02cd5))

## [1.2.0-pre.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.0-pre.1...cli-v1.2.0-pre.1) (2022-09-27)


### Features

* Remove spinner ([#2089](https://github.com/cloudquery/cloudquery/issues/2089)) ([5915181](https://github.com/cloudquery/cloudquery/commit/5915181287d1ddb7a01b06c8ad8732050f1bd4e0))
* Update SDK to v0.10.1 ([#2100](https://github.com/cloudquery/cloudquery/issues/2100)) ([d968032](https://github.com/cloudquery/cloudquery/commit/d9680327b600d0c52c1d18dacc09d2d825564b20))

## [1.1.0-pre.1](https://github.com/cloudquery/cloudquery/compare/cli-v1.1.0-pre.0...cli-v1.1.0-pre.1) (2022-09-26)

### ⚠ BREAKING CHANGES

- **cli:** Remove gen command (#2022)
- CloudQuery V2. (#1463)

### Features

- **cli:** Disable sentry in development ([#1939](https://github.com/cloudquery/cloudquery/issues/1939)) ([e2c417e](https://github.com/cloudquery/cloudquery/commit/e2c417e42e018f1e6e6bbc2b6fe9ace0c990b30c))
- **cli:** Remove gen command ([#2022](https://github.com/cloudquery/cloudquery/issues/2022)) ([83a32dd](https://github.com/cloudquery/cloudquery/commit/83a32ddb6d2973c2235975cf437862fed40371a0))
- CloudQuery V2. ([#1463](https://github.com/cloudquery/cloudquery/issues/1463)) ([d1799f3](https://github.com/cloudquery/cloudquery/commit/d1799f347d1387dcc2b9a4f05aa2f48999ed1090))
- Create directory structure when generating configuration ([#1845](https://github.com/cloudquery/cloudquery/issues/1845)) ([4f9c8de](https://github.com/cloudquery/cloudquery/commit/4f9c8de59ac2e9d6c88e6dd9c4ae6cf457359e61))
- **gcp:** Remove Classify and IgnoreError ([#1757](https://github.com/cloudquery/cloudquery/issues/1757)) ([3d34ca5](https://github.com/cloudquery/cloudquery/commit/3d34ca526941b1579f5c6f4360c2d364bfe96cc2))
- Generate `postgresql` as default destination in `gen` command ([#1863](https://github.com/cloudquery/cloudquery/issues/1863)) ([aad6218](https://github.com/cloudquery/cloudquery/commit/aad6218b92684620850f5cffb7d7ebdaa9997392))
- Generate auto-filled config ([#1764](https://github.com/cloudquery/cloudquery/issues/1764)) ([2255404](https://github.com/cloudquery/cloudquery/commit/2255404012afa97d38b64c11d2f66405dfa84c6f))
- Move to standalone postgresql plugin ([#2074](https://github.com/cloudquery/cloudquery/issues/2074)) ([a0de6d3](https://github.com/cloudquery/cloudquery/commit/a0de6d3dfc0f43aad9b465c469b92a96121db0a1))
- **sync:** Default input directory to '.' ([#1869](https://github.com/cloudquery/cloudquery/issues/1869)) ([005c915](https://github.com/cloudquery/cloudquery/commit/005c9152f7dee2f081d2020612603e1764ea6a5e))
- Use jsonb for json columns ([#1870](https://github.com/cloudquery/cloudquery/issues/1870)) ([78e37fc](https://github.com/cloudquery/cloudquery/commit/78e37fcdd8f960739031c67771ec9ee751bc12c4))
- Use new tag format to download plugins ([#1985](https://github.com/cloudquery/cloudquery/issues/1985)) ([583f54e](https://github.com/cloudquery/cloudquery/commit/583f54ea3ecb8f96b6f76498ddca29770c691831))
- Use spinner instead of progress bar ([#1829](https://github.com/cloudquery/cloudquery/issues/1829)) ([af9129e](https://github.com/cloudquery/cloudquery/commit/af9129ef7f5dea2f87dc0a7e3f5668eb0b261dbe))

### Bug Fixes

- Can't gen with specific version ([#1915](https://github.com/cloudquery/cloudquery/issues/1915)) ([b7ae169](https://github.com/cloudquery/cloudquery/commit/b7ae169974894850f80949e3060c57aad4bb69f1))
- Checksum validation ([#1637](https://github.com/cloudquery/cloudquery/issues/1637)) ([a899cce](https://github.com/cloudquery/cloudquery/commit/a899ccef5f22eb90bb195e902fd766d5c921c916))
- CLI dev version ([#1864](https://github.com/cloudquery/cloudquery/issues/1864)) ([9c18606](https://github.com/cloudquery/cloudquery/commit/9c186062cdfe3fd77292deca5c45aa4d5ede320b))
- **cli:** Fix cli version checking to work with monorepo ([#1510](https://github.com/cloudquery/cloudquery/issues/1510)) ([e0ddfcf](https://github.com/cloudquery/cloudquery/commit/e0ddfcf4f12f991db00c0706bbfc430dc0dd673d))
- **cli:** Remove debug output printed to stdout ([#1929](https://github.com/cloudquery/cloudquery/issues/1929)) ([eec9627](https://github.com/cloudquery/cloudquery/commit/eec962745edf5c1dab8c4bd8aef11ef0f0c22b56))
- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to dc4ac0a ([#1650](https://github.com/cloudquery/cloudquery/issues/1650)) ([9222b5a](https://github.com/cloudquery/cloudquery/commit/9222b5aaadcf3a81fcf5d6d723755f48398a0797))
- **deps:** Update github.com/ProtonMail/go-crypto digest to 4b6e5c5 ([#1649](https://github.com/cloudquery/cloudquery/issues/1649)) ([c71d859](https://github.com/cloudquery/cloudquery/commit/c71d85915f9a80a589d5942728ac15233b2dff49))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.1.2 ([#1750](https://github.com/cloudquery/cloudquery/issues/1750)) ([fbe1b78](https://github.com/cloudquery/cloudquery/commit/fbe1b7835b0677a3d1c79bc10d95b991e2eb5129))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.4 ([#1761](https://github.com/cloudquery/cloudquery/issues/1761)) ([7a83a65](https://github.com/cloudquery/cloudquery/commit/7a83a65446119b5339f5f3a3759f7f160a3716b4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.5 ([#1769](https://github.com/cloudquery/cloudquery/issues/1769)) ([c9c8c05](https://github.com/cloudquery/cloudquery/commit/c9c8c05b97ae349d7a21deef1e524d8a180c512d))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.6 ([#1770](https://github.com/cloudquery/cloudquery/issues/1770)) ([5bc205e](https://github.com/cloudquery/cloudquery/commit/5bc205ec7f4a7b2fa8a34793e8d746a43cbb03ed))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.7 ([#1783](https://github.com/cloudquery/cloudquery/issues/1783)) ([c291499](https://github.com/cloudquery/cloudquery/commit/c2914999f8607b6d313c346cc037829d21f84cfb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.8 ([#1784](https://github.com/cloudquery/cloudquery/issues/1784)) ([b64e2d1](https://github.com/cloudquery/cloudquery/commit/b64e2d18abfaeb6056b6a3aed56f8fdc07e7d535))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.9 ([#1785](https://github.com/cloudquery/cloudquery/issues/1785)) ([c6e8cb0](https://github.com/cloudquery/cloudquery/commit/c6e8cb03c5851f96fef09e11d8c8d34ac74a70fb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.0 ([#1786](https://github.com/cloudquery/cloudquery/issues/1786)) ([cba274b](https://github.com/cloudquery/cloudquery/commit/cba274b3dda610e06129b843ed0c1376f83f09bb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.1 ([#1787](https://github.com/cloudquery/cloudquery/issues/1787)) ([bad385c](https://github.com/cloudquery/cloudquery/commit/bad385c39bbed55a74894591f7cfdd092bcded55))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.2 ([#1789](https://github.com/cloudquery/cloudquery/issues/1789)) ([79a46a2](https://github.com/cloudquery/cloudquery/commit/79a46a2b4719d66df40db128f841e9c3640a9128))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.5.0 ([#1792](https://github.com/cloudquery/cloudquery/issues/1792)) ([0b4834e](https://github.com/cloudquery/cloudquery/commit/0b4834e38bb66d65bd6d44c84847d3538e264d2c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.5.2 ([#1793](https://github.com/cloudquery/cloudquery/issues/1793)) ([36fd6a1](https://github.com/cloudquery/cloudquery/commit/36fd6a18acd5c405bba8c1c52df294e056533ee0))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.0 ([#1817](https://github.com/cloudquery/cloudquery/issues/1817)) ([bd68a9c](https://github.com/cloudquery/cloudquery/commit/bd68a9c8b691f7af4c956259a06eb18ac50b374a))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.1 ([#1820](https://github.com/cloudquery/cloudquery/issues/1820)) ([2613e23](https://github.com/cloudquery/cloudquery/commit/2613e2374ea451e7bf031bda8ea26e895e65528c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.2 ([#1838](https://github.com/cloudquery/cloudquery/issues/1838)) ([5b16c59](https://github.com/cloudquery/cloudquery/commit/5b16c59dd415cf0a775dbc38cd62c99b97f04ea5))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.3 ([#1858](https://github.com/cloudquery/cloudquery/issues/1858)) ([9e3ace7](https://github.com/cloudquery/cloudquery/commit/9e3ace775da2d600968ef4275e9e0013d4dfd825))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.4 ([#1862](https://github.com/cloudquery/cloudquery/issues/1862)) ([5d141cf](https://github.com/cloudquery/cloudquery/commit/5d141cf6006e26cf240ddf295dda53c16f7386a4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.1 ([#1865](https://github.com/cloudquery/cloudquery/issues/1865)) ([474bb70](https://github.com/cloudquery/cloudquery/commit/474bb7081b6e9b6ffc5ac949ed3a664f92083c82))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.12 ([#1916](https://github.com/cloudquery/cloudquery/issues/1916)) ([27d8153](https://github.com/cloudquery/cloudquery/commit/27d81534baaa1312a6bd87294d298dd8b5348a79))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.2 ([#1872](https://github.com/cloudquery/cloudquery/issues/1872)) ([49ed26d](https://github.com/cloudquery/cloudquery/commit/49ed26d231c91ac1b5b00cc55d3d0a8a5a6306f7))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.3 ([#1886](https://github.com/cloudquery/cloudquery/issues/1886)) ([7435d59](https://github.com/cloudquery/cloudquery/commit/7435d593e51ca829d3a328eebc9517e9cb2a4ef0))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.4 ([#1889](https://github.com/cloudquery/cloudquery/issues/1889)) ([63a5362](https://github.com/cloudquery/cloudquery/commit/63a5362995aa680b291f2411d01e776e884896d4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.9 ([#1891](https://github.com/cloudquery/cloudquery/issues/1891)) ([3469f20](https://github.com/cloudquery/cloudquery/commit/3469f20e76e9dcbf48b9c6e3e7c0c2224c5b8ad3))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.0 ([#1997](https://github.com/cloudquery/cloudquery/issues/1997)) ([4fa40da](https://github.com/cloudquery/cloudquery/commit/4fa40da04b427f864d2dc11f133e5c83e53ce4b6))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.1 ([#2024](https://github.com/cloudquery/cloudquery/issues/2024)) ([8f88de4](https://github.com/cloudquery/cloudquery/commit/8f88de4b4eaeabae7369ba309e765a252392ee8c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.2 ([#2044](https://github.com/cloudquery/cloudquery/issues/2044)) ([9b69b46](https://github.com/cloudquery/cloudquery/commit/9b69b468536521b20b77ec1fc180fc85aeeba376))
- **deps:** Update module github.com/hashicorp/go-plugin to v1.4.5 ([#1665](https://github.com/cloudquery/cloudquery/issues/1665)) ([6107aef](https://github.com/cloudquery/cloudquery/commit/6107aef96677e3b44011e8865e47b64d517ae4de))
- **deps:** Update module github.com/mattn/go-isatty to v0.0.16 ([#1666](https://github.com/cloudquery/cloudquery/issues/1666)) ([44f0998](https://github.com/cloudquery/cloudquery/commit/44f099875101c42697b4fe9bf4d4fedcc07a9d72))
- Don't print skip download message to console ([#2008](https://github.com/cloudquery/cloudquery/issues/2008)) ([a947d44](https://github.com/cloudquery/cloudquery/commit/a947d44172a657f3d730b31d3baa9eddce703601))
- **pg:** Fix PKs recreation when nothing changed ([#1938](https://github.com/cloudquery/cloudquery/issues/1938)) ([5db7baa](https://github.com/cloudquery/cloudquery/commit/5db7baa929186e71debfd0cdc5ec4477f42098a3))
- Quote kind string in generated yml files ([#1824](https://github.com/cloudquery/cloudquery/issues/1824)) ([6c184ce](https://github.com/cloudquery/cloudquery/commit/6c184ce2dc927a6a87edc4e0fcc0e18fcb4cc092))
- **release:** Embed correct modules version ([#1849](https://github.com/cloudquery/cloudquery/issues/1849)) ([2095a3b](https://github.com/cloudquery/cloudquery/commit/2095a3be90c7e3986fc4704e6d613dd5a667199c))
- Remove deprecated firebase ([#1568](https://github.com/cloudquery/cloudquery/issues/1568)) ([a879709](https://github.com/cloudquery/cloudquery/commit/a8797092df6c228ae519dbb5af4fb55b4ce0cb52))
- Resolve plugin version from GitHub registry instead of gRPC call ([#1856](https://github.com/cloudquery/cloudquery/issues/1856)) ([14d2ca6](https://github.com/cloudquery/cloudquery/commit/14d2ca6894bdf51597082fbadd1aad7401316e59))
- Use correct binary path on Windows ([#1894](https://github.com/cloudquery/cloudquery/issues/1894)) ([1ee41e7](https://github.com/cloudquery/cloudquery/commit/1ee41e740143663ffe67c48dc5db193c94b3eafb))
- Use postgres defaults in destination config ([#1846](https://github.com/cloudquery/cloudquery/issues/1846)) ([24bbbc1](https://github.com/cloudquery/cloudquery/commit/24bbbc1d8d2bc1d65c54c9adad73a3311e95cb88))
- Use uppercase downloading during progress ([#2006](https://github.com/cloudquery/cloudquery/issues/2006)) ([e6a7a44](https://github.com/cloudquery/cloudquery/commit/e6a7a4465b20a696fa4b773c9beb5481993213aa))

## [1.1.0-pre.0](https://github.com/cloudquery/cloudquery/compare/cli-v1.0.0-pre.0...cli-v1.1.0-pre.0) (2022-09-26)

### Features

- Move to standalone postgresql plugin ([#2074](https://github.com/cloudquery/cloudquery/issues/2074)) ([a0de6d3](https://github.com/cloudquery/cloudquery/commit/a0de6d3dfc0f43aad9b465c469b92a96121db0a1))

## [1.0.0-pre.0](https://github.com/cloudquery/cloudquery/compare/cli-v0.33.4-pre.0...cli-v1.0.0-pre.0) (2022-09-25)

### ⚠ BREAKING CHANGES

- **cli:** Remove gen command (#2022)

### Features

- **cli:** Remove gen command ([#2022](https://github.com/cloudquery/cloudquery/issues/2022)) ([83a32dd](https://github.com/cloudquery/cloudquery/commit/83a32ddb6d2973c2235975cf437862fed40371a0))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.0 ([#1997](https://github.com/cloudquery/cloudquery/issues/1997)) ([4fa40da](https://github.com/cloudquery/cloudquery/commit/4fa40da04b427f864d2dc11f133e5c83e53ce4b6))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.1 ([#2024](https://github.com/cloudquery/cloudquery/issues/2024)) ([8f88de4](https://github.com/cloudquery/cloudquery/commit/8f88de4b4eaeabae7369ba309e765a252392ee8c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.8.2 ([#2044](https://github.com/cloudquery/cloudquery/issues/2044)) ([9b69b46](https://github.com/cloudquery/cloudquery/commit/9b69b468536521b20b77ec1fc180fc85aeeba376))
- Don't print skip download message to console ([#2008](https://github.com/cloudquery/cloudquery/issues/2008)) ([a947d44](https://github.com/cloudquery/cloudquery/commit/a947d44172a657f3d730b31d3baa9eddce703601))
- Use uppercase downloading during progress ([#2006](https://github.com/cloudquery/cloudquery/issues/2006)) ([e6a7a44](https://github.com/cloudquery/cloudquery/commit/e6a7a4465b20a696fa4b773c9beb5481993213aa))

## [0.33.4-pre.0](https://github.com/cloudquery/cloudquery/compare/cli/v0.33.3-pre.0...cli-v0.33.4-pre.0) (2022-09-22)

### Features

- Use new tag format to download plugins ([#1985](https://github.com/cloudquery/cloudquery/issues/1985)) ([583f54e](https://github.com/cloudquery/cloudquery/commit/583f54ea3ecb8f96b6f76498ddca29770c691831))

## [0.33.3-pre.0](https://github.com/cloudquery/cloudquery/compare/cli/v0.33.2-pre.0...cli/v0.33.3-pre.0) (2022-09-22)

### Features

- **cli:** Disable sentry in development ([#1939](https://github.com/cloudquery/cloudquery/issues/1939)) ([e2c417e](https://github.com/cloudquery/cloudquery/commit/e2c417e42e018f1e6e6bbc2b6fe9ace0c990b30c))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.12 ([#1916](https://github.com/cloudquery/cloudquery/issues/1916)) ([27d8153](https://github.com/cloudquery/cloudquery/commit/27d81534baaa1312a6bd87294d298dd8b5348a79))
- **pg:** Fix PKs recreation when nothing changed ([#1938](https://github.com/cloudquery/cloudquery/issues/1938)) ([5db7baa](https://github.com/cloudquery/cloudquery/commit/5db7baa929186e71debfd0cdc5ec4477f42098a3))

## [0.33.2-pre.0](https://github.com/cloudquery/cloudquery/compare/cli/v0.33.1-pre.0...cli/v0.33.2-pre.0) (2022-09-21)

### Bug Fixes

- **cli:** Remove debug output printed to stdout ([#1929](https://github.com/cloudquery/cloudquery/issues/1929)) ([eec9627](https://github.com/cloudquery/cloudquery/commit/eec962745edf5c1dab8c4bd8aef11ef0f0c22b56))

## [0.33.1-pre.0](https://github.com/cloudquery/cloudquery/compare/cli/v0.33.0-pre.0...cli/v0.33.1-pre.0) (2022-09-21)

### Bug Fixes

- Can't gen with specific version ([#1915](https://github.com/cloudquery/cloudquery/issues/1915)) ([b7ae169](https://github.com/cloudquery/cloudquery/commit/b7ae169974894850f80949e3060c57aad4bb69f1))

## [0.33.0-pre.0](https://github.com/cloudquery/cloudquery/compare/cli-v0.32.12-pre.0...cli/v0.33.0-pre.0) (2022-09-21)

### ⚠ BREAKING CHANGES

- CloudQuery V2. (#1463)

### Features

- CloudQuery V2. ([#1463](https://github.com/cloudquery/cloudquery/issues/1463)) ([d1799f3](https://github.com/cloudquery/cloudquery/commit/d1799f347d1387dcc2b9a4f05aa2f48999ed1090))
- Create directory structure when generating configuration ([#1845](https://github.com/cloudquery/cloudquery/issues/1845)) ([4f9c8de](https://github.com/cloudquery/cloudquery/commit/4f9c8de59ac2e9d6c88e6dd9c4ae6cf457359e61))
- **gcp:** Remove Classify and IgnoreError ([#1757](https://github.com/cloudquery/cloudquery/issues/1757)) ([3d34ca5](https://github.com/cloudquery/cloudquery/commit/3d34ca526941b1579f5c6f4360c2d364bfe96cc2))
- Generate `postgresql` as default destination in `gen` command ([#1863](https://github.com/cloudquery/cloudquery/issues/1863)) ([aad6218](https://github.com/cloudquery/cloudquery/commit/aad6218b92684620850f5cffb7d7ebdaa9997392))
- Generate auto-filled config ([#1764](https://github.com/cloudquery/cloudquery/issues/1764)) ([2255404](https://github.com/cloudquery/cloudquery/commit/2255404012afa97d38b64c11d2f66405dfa84c6f))
- **sync:** Default input directory to '.' ([#1869](https://github.com/cloudquery/cloudquery/issues/1869)) ([005c915](https://github.com/cloudquery/cloudquery/commit/005c9152f7dee2f081d2020612603e1764ea6a5e))
- Use jsonb for json columns ([#1870](https://github.com/cloudquery/cloudquery/issues/1870)) ([78e37fc](https://github.com/cloudquery/cloudquery/commit/78e37fcdd8f960739031c67771ec9ee751bc12c4))
- Use spinner instead of progress bar ([#1829](https://github.com/cloudquery/cloudquery/issues/1829)) ([af9129e](https://github.com/cloudquery/cloudquery/commit/af9129ef7f5dea2f87dc0a7e3f5668eb0b261dbe))

### Bug Fixes

- Checksum validation ([#1637](https://github.com/cloudquery/cloudquery/issues/1637)) ([a899cce](https://github.com/cloudquery/cloudquery/commit/a899ccef5f22eb90bb195e902fd766d5c921c916))
- CLI dev version ([#1864](https://github.com/cloudquery/cloudquery/issues/1864)) ([9c18606](https://github.com/cloudquery/cloudquery/commit/9c186062cdfe3fd77292deca5c45aa4d5ede320b))
- **cli-docs:** Fix typos in docs/index ([#1256](https://github.com/cloudquery/cloudquery/issues/1256)) ([424da6d](https://github.com/cloudquery/cloudquery/commit/424da6da710f8294398f49e5bb7f837036f9c81a))
- **cli:** Don't pre-pend cq-provider to monorepo binary name ([#1264](https://github.com/cloudquery/cloudquery/issues/1264)) ([2b1e082](https://github.com/cloudquery/cloudquery/commit/2b1e0820ff731c5d8a6dca3036572aba674e34b5))
- **cli:** Fix cli version checking to work with monorepo ([#1510](https://github.com/cloudquery/cloudquery/issues/1510)) ([e0ddfcf](https://github.com/cloudquery/cloudquery/commit/e0ddfcf4f12f991db00c0706bbfc430dc0dd673d))
- **cli:** Keep old entrypoint name ([#1297](https://github.com/cloudquery/cloudquery/issues/1297)) ([bab4f39](https://github.com/cloudquery/cloudquery/commit/bab4f3972bc8853cdb3bf74cde8da01a399e182b))
- **cli:** Update binary name ([#1304](https://github.com/cloudquery/cloudquery/issues/1304)) ([432c404](https://github.com/cloudquery/cloudquery/commit/432c40444fafc78f9d7a5c882c6203e3433c8627))
- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to dc4ac0a ([#1650](https://github.com/cloudquery/cloudquery/issues/1650)) ([9222b5a](https://github.com/cloudquery/cloudquery/commit/9222b5aaadcf3a81fcf5d6d723755f48398a0797))
- **deps:** Update github.com/ProtonMail/go-crypto digest to 4b6e5c5 ([#1649](https://github.com/cloudquery/cloudquery/issues/1649)) ([c71d859](https://github.com/cloudquery/cloudquery/commit/c71d85915f9a80a589d5942728ac15233b2dff49))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.14.7 ([#1272](https://github.com/cloudquery/cloudquery/issues/1272)) ([8546173](https://github.com/cloudquery/cloudquery/commit/85461731a03c9d2e5f84267e5eb7012226389a24))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.1.2 ([#1750](https://github.com/cloudquery/cloudquery/issues/1750)) ([fbe1b78](https://github.com/cloudquery/cloudquery/commit/fbe1b7835b0677a3d1c79bc10d95b991e2eb5129))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.4 ([#1761](https://github.com/cloudquery/cloudquery/issues/1761)) ([7a83a65](https://github.com/cloudquery/cloudquery/commit/7a83a65446119b5339f5f3a3759f7f160a3716b4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.5 ([#1769](https://github.com/cloudquery/cloudquery/issues/1769)) ([c9c8c05](https://github.com/cloudquery/cloudquery/commit/c9c8c05b97ae349d7a21deef1e524d8a180c512d))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.6 ([#1770](https://github.com/cloudquery/cloudquery/issues/1770)) ([5bc205e](https://github.com/cloudquery/cloudquery/commit/5bc205ec7f4a7b2fa8a34793e8d746a43cbb03ed))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.7 ([#1783](https://github.com/cloudquery/cloudquery/issues/1783)) ([c291499](https://github.com/cloudquery/cloudquery/commit/c2914999f8607b6d313c346cc037829d21f84cfb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.8 ([#1784](https://github.com/cloudquery/cloudquery/issues/1784)) ([b64e2d1](https://github.com/cloudquery/cloudquery/commit/b64e2d18abfaeb6056b6a3aed56f8fdc07e7d535))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.2.9 ([#1785](https://github.com/cloudquery/cloudquery/issues/1785)) ([c6e8cb0](https://github.com/cloudquery/cloudquery/commit/c6e8cb03c5851f96fef09e11d8c8d34ac74a70fb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.0 ([#1786](https://github.com/cloudquery/cloudquery/issues/1786)) ([cba274b](https://github.com/cloudquery/cloudquery/commit/cba274b3dda610e06129b843ed0c1376f83f09bb))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.1 ([#1787](https://github.com/cloudquery/cloudquery/issues/1787)) ([bad385c](https://github.com/cloudquery/cloudquery/commit/bad385c39bbed55a74894591f7cfdd092bcded55))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.4.2 ([#1789](https://github.com/cloudquery/cloudquery/issues/1789)) ([79a46a2](https://github.com/cloudquery/cloudquery/commit/79a46a2b4719d66df40db128f841e9c3640a9128))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.5.0 ([#1792](https://github.com/cloudquery/cloudquery/issues/1792)) ([0b4834e](https://github.com/cloudquery/cloudquery/commit/0b4834e38bb66d65bd6d44c84847d3538e264d2c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.5.2 ([#1793](https://github.com/cloudquery/cloudquery/issues/1793)) ([36fd6a1](https://github.com/cloudquery/cloudquery/commit/36fd6a18acd5c405bba8c1c52df294e056533ee0))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.0 ([#1817](https://github.com/cloudquery/cloudquery/issues/1817)) ([bd68a9c](https://github.com/cloudquery/cloudquery/commit/bd68a9c8b691f7af4c956259a06eb18ac50b374a))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.1 ([#1820](https://github.com/cloudquery/cloudquery/issues/1820)) ([2613e23](https://github.com/cloudquery/cloudquery/commit/2613e2374ea451e7bf031bda8ea26e895e65528c))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.2 ([#1838](https://github.com/cloudquery/cloudquery/issues/1838)) ([5b16c59](https://github.com/cloudquery/cloudquery/commit/5b16c59dd415cf0a775dbc38cd62c99b97f04ea5))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.3 ([#1858](https://github.com/cloudquery/cloudquery/issues/1858)) ([9e3ace7](https://github.com/cloudquery/cloudquery/commit/9e3ace775da2d600968ef4275e9e0013d4dfd825))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.6.4 ([#1862](https://github.com/cloudquery/cloudquery/issues/1862)) ([5d141cf](https://github.com/cloudquery/cloudquery/commit/5d141cf6006e26cf240ddf295dda53c16f7386a4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.1 ([#1865](https://github.com/cloudquery/cloudquery/issues/1865)) ([474bb70](https://github.com/cloudquery/cloudquery/commit/474bb7081b6e9b6ffc5ac949ed3a664f92083c82))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.2 ([#1872](https://github.com/cloudquery/cloudquery/issues/1872)) ([49ed26d](https://github.com/cloudquery/cloudquery/commit/49ed26d231c91ac1b5b00cc55d3d0a8a5a6306f7))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.3 ([#1886](https://github.com/cloudquery/cloudquery/issues/1886)) ([7435d59](https://github.com/cloudquery/cloudquery/commit/7435d593e51ca829d3a328eebc9517e9cb2a4ef0))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.4 ([#1889](https://github.com/cloudquery/cloudquery/issues/1889)) ([63a5362](https://github.com/cloudquery/cloudquery/commit/63a5362995aa680b291f2411d01e776e884896d4))
- **deps:** Update module github.com/cloudquery/plugin-sdk to v0.7.9 ([#1891](https://github.com/cloudquery/cloudquery/issues/1891)) ([3469f20](https://github.com/cloudquery/cloudquery/commit/3469f20e76e9dcbf48b9c6e3e7c0c2224c5b8ad3))
- **deps:** Update module github.com/hashicorp/go-plugin to v1.4.5 ([#1665](https://github.com/cloudquery/cloudquery/issues/1665)) ([6107aef](https://github.com/cloudquery/cloudquery/commit/6107aef96677e3b44011e8865e47b64d517ae4de))
- **deps:** Update module github.com/mattn/go-isatty to v0.0.16 ([#1666](https://github.com/cloudquery/cloudquery/issues/1666)) ([44f0998](https://github.com/cloudquery/cloudquery/commit/44f099875101c42697b4fe9bf4d4fedcc07a9d72))
- Quote kind string in generated yml files ([#1824](https://github.com/cloudquery/cloudquery/issues/1824)) ([6c184ce](https://github.com/cloudquery/cloudquery/commit/6c184ce2dc927a6a87edc4e0fcc0e18fcb4cc092))
- **release:** Embed correct modules version ([#1849](https://github.com/cloudquery/cloudquery/issues/1849)) ([2095a3b](https://github.com/cloudquery/cloudquery/commit/2095a3be90c7e3986fc4704e6d613dd5a667199c))
- Remove deprecated firebase ([#1568](https://github.com/cloudquery/cloudquery/issues/1568)) ([a879709](https://github.com/cloudquery/cloudquery/commit/a8797092df6c228ae519dbb5af4fb55b4ce0cb52))
- Resolve plugin version from GitHub registry instead of gRPC call ([#1856](https://github.com/cloudquery/cloudquery/issues/1856)) ([14d2ca6](https://github.com/cloudquery/cloudquery/commit/14d2ca6894bdf51597082fbadd1aad7401316e59))
- Use correct binary path on Windows ([#1894](https://github.com/cloudquery/cloudquery/issues/1894)) ([1ee41e7](https://github.com/cloudquery/cloudquery/commit/1ee41e740143663ffe67c48dc5db193c94b3eafb))
- Use postgres defaults in destination config ([#1846](https://github.com/cloudquery/cloudquery/issues/1846)) ([24bbbc1](https://github.com/cloudquery/cloudquery/commit/24bbbc1d8d2bc1d65c54c9adad73a3311e95cb88))

## [0.32.12](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.11...cli/v0.32.12) (2022-09-13)

### Bug Fixes

- **cli:** Windows verification check ([#1804](https://github.com/cloudquery/cloudquery/issues/1804)) ([aed04ed](https://github.com/cloudquery/cloudquery/commit/aed04edc30c1af41c68405469f01f5cf7ae02ea5))

## [0.32.11](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.10...cli/v0.32.11) (2022-09-01)

### Bug Fixes

- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to dc4ac0a ([#1650](https://github.com/cloudquery/cloudquery/issues/1650)) ([9222b5a](https://github.com/cloudquery/cloudquery/commit/9222b5aaadcf3a81fcf5d6d723755f48398a0797))
- **deps:** Update github.com/ProtonMail/go-crypto digest to 4b6e5c5 ([#1649](https://github.com/cloudquery/cloudquery/issues/1649)) ([c71d859](https://github.com/cloudquery/cloudquery/commit/c71d85915f9a80a589d5942728ac15233b2dff49))
- **deps:** Update module github.com/hashicorp/go-plugin to v1.4.5 ([#1665](https://github.com/cloudquery/cloudquery/issues/1665)) ([6107aef](https://github.com/cloudquery/cloudquery/commit/6107aef96677e3b44011e8865e47b64d517ae4de))
- **deps:** Update module github.com/mattn/go-isatty to v0.0.16 ([#1666](https://github.com/cloudquery/cloudquery/issues/1666)) ([44f0998](https://github.com/cloudquery/cloudquery/commit/44f099875101c42697b4fe9bf4d4fedcc07a9d72))

## [0.32.10](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.9...cli/v0.32.10) (2022-08-31)

### Bug Fixes

- Checksum validation ([#1637](https://github.com/cloudquery/cloudquery/issues/1637)) ([a899cce](https://github.com/cloudquery/cloudquery/commit/a899ccef5f22eb90bb195e902fd766d5c921c916))

## [0.32.9](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.8...cli/v0.32.9) (2022-08-27)

### Bug Fixes

- Remove deprecated firebase ([#1568](https://github.com/cloudquery/cloudquery/issues/1568)) ([a879709](https://github.com/cloudquery/cloudquery/commit/a8797092df6c228ae519dbb5af4fb55b4ce0cb52))

## [0.32.8](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.7...cli/v0.32.8) (2022-08-21)

### Bug Fixes

- **cli:** Fix cli version checking to work with monorepo ([#1510](https://github.com/cloudquery/cloudquery/issues/1510)) ([e0ddfcf](https://github.com/cloudquery/cloudquery/commit/e0ddfcf4f12f991db00c0706bbfc430dc0dd673d))

## [0.32.7](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.6...cli/v0.32.7) (2022-08-15)

### Bug Fixes

- **cli:** Update binary name ([#1304](https://github.com/cloudquery/cloudquery/issues/1304)) ([432c404](https://github.com/cloudquery/cloudquery/commit/432c40444fafc78f9d7a5c882c6203e3433c8627))

## [0.32.6](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.5...cli/v0.32.6) (2022-08-15)

### Bug Fixes

- **cli:** Keep old entrypoint name ([#1297](https://github.com/cloudquery/cloudquery/issues/1297)) ([bab4f39](https://github.com/cloudquery/cloudquery/commit/bab4f3972bc8853cdb3bf74cde8da01a399e182b))

## [0.32.5](https://github.com/cloudquery/cloudquery/compare/cli/v0.32.4...cli/v0.32.5) (2022-08-15)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.14.7 ([#1272](https://github.com/cloudquery/cloudquery/issues/1272)) ([8546173](https://github.com/cloudquery/cloudquery/commit/85461731a03c9d2e5f84267e5eb7012226389a24))

## [0.32.4](https://github.com/cloudquery/cloudquery/compare/cli-v0.32.3...cli/v0.32.4) (2022-08-14)

### Bug Fixes

- **cli-docs:** Fix typos in docs/index ([#1256](https://github.com/cloudquery/cloudquery/issues/1256)) ([424da6d](https://github.com/cloudquery/cloudquery/commit/424da6da710f8294398f49e5bb7f837036f9c81a))
- **cli:** Don't pre-pend cq-provider to monorepo binary name ([#1264](https://github.com/cloudquery/cloudquery/issues/1264)) ([2b1e082](https://github.com/cloudquery/cloudquery/commit/2b1e0820ff731c5d8a6dca3036572aba674e34b5))

## [0.32.3](https://github.com/cloudquery/cloudquery/compare/v0.32.2...v0.32.3) (2022-08-14)

### Features

- Update CLI to work with monorepo release conventions ([#1224](https://github.com/cloudquery/cloudquery/issues/1224)) ([9cf254d](https://github.com/cloudquery/cloudquery/commit/9cf254d37131abfb110415a83b61b323f116d0e5))

## [0.32.2](https://github.com/cloudquery/cloudquery/compare/v0.32.1...v0.32.2) (2022-08-07)

### Bug Fixes

- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to 5cfe3b4 ([#1140](https://github.com/cloudquery/cloudquery/issues/1140)) ([a991dfc](https://github.com/cloudquery/cloudquery/commit/a991dfc0ee0ceb6f590fbd7e5ad30f9acea6d13a))
- **deps:** Update github.com/ProtonMail/go-crypto digest to d6ffb76 ([#1151](https://github.com/cloudquery/cloudquery/issues/1151)) ([2c8b814](https://github.com/cloudquery/cloudquery/commit/2c8b814cd8e7796955d867f63816871a4c72914e))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.14.5 ([#1138](https://github.com/cloudquery/cloudquery/issues/1138)) ([c9ed3ae](https://github.com/cloudquery/cloudquery/commit/c9ed3ae4927d39a7bb3479f54d6e495f62b01f11))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.14.6 ([#1149](https://github.com/cloudquery/cloudquery/issues/1149)) ([c06ab38](https://github.com/cloudquery/cloudquery/commit/c06ab38a145d0b18dc4debd7d999d35fe05f7c07))
- **deps:** Update module github.com/hashicorp/go-hclog to v1.2.2 ([#1152](https://github.com/cloudquery/cloudquery/issues/1152)) ([3801568](https://github.com/cloudquery/cloudquery/commit/380156800c66c8bc93b77460bf1c1ae46d4118c1))
- **deps:** Update module go to 1.18 ([#1153](https://github.com/cloudquery/cloudquery/issues/1153)) ([ccebe70](https://github.com/cloudquery/cloudquery/commit/ccebe70b5a1f82a1bfa8bff3a962369e08d0fc76))
- **deps:** Update tubone24/update_release digest to 2146f15 ([#1142](https://github.com/cloudquery/cloudquery/issues/1142)) ([7a75bbc](https://github.com/cloudquery/cloudquery/commit/7a75bbc9a7bde3917d754b4d573538a219168cc0))

## [0.32.1](https://github.com/cloudquery/cloudquery/compare/v0.32.0...v0.32.1) (2022-07-27)

### Bug Fixes

- **deps:** Update golang.org/x/term digest to a9ba230 ([#1141](https://github.com/cloudquery/cloudquery/issues/1141)) ([99b63fd](https://github.com/cloudquery/cloudquery/commit/99b63fd65777ef0b3d4c48ef3ac9413e40f87384))
- **deps:** Update module github.com/spf13/afero to v1.9.2 ([#1143](https://github.com/cloudquery/cloudquery/issues/1143)) ([a214d0c](https://github.com/cloudquery/cloudquery/commit/a214d0cb1ff1c7197b1b45646678447d324e2b2e))

## [0.32.0](https://github.com/cloudquery/cloudquery/compare/v0.31.9...v0.32.0) (2022-07-25)

### ⚠ BREAKING CHANGES

- Remove policy command and use pure SQL/psql (#1133)

### Features

- Remove policy command and use pure SQL/psql ([#1133](https://github.com/cloudquery/cloudquery/issues/1133)) ([f1e75ee](https://github.com/cloudquery/cloudquery/commit/f1e75ee40e361d7e69090574ca39eae5c1cc11e9))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.14.2 ([#1136](https://github.com/cloudquery/cloudquery/issues/1136)) ([8913946](https://github.com/cloudquery/cloudquery/commit/89139466e2345357e5b88e45c0601d11d6186be8))

## [0.31.9](https://github.com/cloudquery/cloudquery/compare/v0.31.8...v0.31.9) (2022-07-20)

### Features

- Add dsn_file connection option ([#1131](https://github.com/cloudquery/cloudquery/issues/1131)) ([114c4ed](https://github.com/cloudquery/cloudquery/commit/114c4edb7341702367cf25c011959a9a166dde70))

### Bug Fixes

- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to 152ecd2 ([#1115](https://github.com/cloudquery/cloudquery/issues/1115)) ([830ae91](https://github.com/cloudquery/cloudquery/commit/830ae91bb8ebc2f94b9c724a5c0c19b3e2435e6c))
- **deps:** Update github.com/ProtonMail/go-crypto digest to e85cedf ([#1123](https://github.com/cloudquery/cloudquery/issues/1123)) ([71421fc](https://github.com/cloudquery/cloudquery/commit/71421fcb17ef009ca538917b95074818ac7f4ab9))
- **deps:** Update module github.com/google/go-github/v35 to v45 ([#1075](https://github.com/cloudquery/cloudquery/issues/1075)) ([94d0f01](https://github.com/cloudquery/cloudquery/commit/94d0f01f8f9a3b831ccdc200063c4d74df7ef810))
- **deps:** Update module github.com/spf13/afero to v1.9.0 ([#1124](https://github.com/cloudquery/cloudquery/issues/1124)) ([fac9954](https://github.com/cloudquery/cloudquery/commit/fac9954defc4de54f7c166a072ab050e3aace0d0))
- **deps:** Update module github.com/spf13/viper to v1.12.0 ([#1021](https://github.com/cloudquery/cloudquery/issues/1021)) ([2fa73aa](https://github.com/cloudquery/cloudquery/commit/2fa73aa95ce35bb91a88d23ee4942eef293f9fc7))
- **deps:** Update module google.golang.org/grpc to v1.48.0 ([#1125](https://github.com/cloudquery/cloudquery/issues/1125)) ([c2e483b](https://github.com/cloudquery/cloudquery/commit/c2e483b279d38f6ddf241da908131b26b5917598))
- **deps:** Update tubone24/update_release digest to 87bc28c ([#1116](https://github.com/cloudquery/cloudquery/issues/1116)) ([0748135](https://github.com/cloudquery/cloudquery/commit/074813584eb263412a3fd9b4784409e90ac2bc7d))

## [0.31.8](https://github.com/cloudquery/cloudquery/compare/v0.31.7...v0.31.8) (2022-07-14)

### Features

- Skip Provider Update Check ([#1121](https://github.com/cloudquery/cloudquery/issues/1121)) ([1e3358d](https://github.com/cloudquery/cloudquery/commit/1e3358d30837998550f8ca1eed3b968b5b48aa8b))

### Bug Fixes

- Add GH actions to install src detection ([#1117](https://github.com/cloudquery/cloudquery/issues/1117)) ([398fe43](https://github.com/cloudquery/cloudquery/commit/398fe435cd03e0141e32d20f6a55247f4fc0ebd8))

## [0.31.7](https://github.com/cloudquery/cloudquery/compare/v0.31.6...v0.31.7) (2022-07-08)

### Features

- Add Binary and Installation Source tracking ([#1113](https://github.com/cloudquery/cloudquery/issues/1113)) ([006c54f](https://github.com/cloudquery/cloudquery/commit/006c54f2e21a6ead33fc51d9b08615bbcd02e573))
- Send telemetry about failed COPY FROMs ([#1050](https://github.com/cloudquery/cloudquery/issues/1050)) ([1da0478](https://github.com/cloudquery/cloudquery/commit/1da0478aa05ab409a74d2170bced181aff78e74e))

### Bug Fixes

- Add schema option to connection config ([#1112](https://github.com/cloudquery/cloudquery/issues/1112)) ([4e597e4](https://github.com/cloudquery/cloudquery/commit/4e597e4f4d298c8aaeeea47aefded375cc6467d7))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.13.5 ([#1114](https://github.com/cloudquery/cloudquery/issues/1114)) ([8e6cd35](https://github.com/cloudquery/cloudquery/commit/8e6cd35c5dd05fd901e75eedb6c8c0ebd5e7008d))

## [0.31.6](https://github.com/cloudquery/cloudquery/compare/v0.31.5...v0.31.6) (2022-07-06)

### Features

- Validate OOB config keys ([#1106](https://github.com/cloudquery/cloudquery/issues/1106)) ([0509354](https://github.com/cloudquery/cloudquery/commit/050935452308f00fc279558202324e4b5641ec93))

### Bug Fixes

- **deps:** Update module github.com/hashicorp/go-getter to v2 ([#1076](https://github.com/cloudquery/cloudquery/issues/1076)) ([31c67fa](https://github.com/cloudquery/cloudquery/commit/31c67faaf7b51619f26dfdd65bf3aebe2ec6e68f))
- Env Var Replacement ([#1108](https://github.com/cloudquery/cloudquery/issues/1108)) ([ead598f](https://github.com/cloudquery/cloudquery/commit/ead598f5634785f19f022e477c25022b9a01a9ca))
- Ulimit bug ([#1061](https://github.com/cloudquery/cloudquery/issues/1061)) ([38f1ce5](https://github.com/cloudquery/cloudquery/commit/38f1ce5d38723694613644fc07b403439ff1d5d0))

## [0.31.5](https://github.com/cloudquery/cloudquery/compare/v0.31.4...v0.31.5) (2022-07-04)

### Bug Fixes

- **cmd-version:** Embded commit and date ([#1099](https://github.com/cloudquery/cloudquery/issues/1099)) ([c6a6c23](https://github.com/cloudquery/cloudquery/commit/c6a6c23b841cefaa2e6f13528be7eab793347f43))

## [0.31.4](https://github.com/cloudquery/cloudquery/compare/v0.31.3...v0.31.4) (2022-07-04)

### Bug Fixes

- **cmd-doc:** Generate docs for completion command ([#1096](https://github.com/cloudquery/cloudquery/issues/1096)) ([ff3f940](https://github.com/cloudquery/cloudquery/commit/ff3f94099dd076b77e780f0f3040685bef79905d))
- **config:** Align provider version validation ([#915](https://github.com/cloudquery/cloudquery/issues/915)) ([d5de510](https://github.com/cloudquery/cloudquery/commit/d5de510181adc82c7b054f45d984ec234d6d45c3))

## [0.31.3](https://github.com/cloudquery/cloudquery/compare/v0.31.2...v0.31.3) (2022-07-04)

### Bug Fixes

- Classify MkDir fails as diag.USER ([#1091](https://github.com/cloudquery/cloudquery/issues/1091)) ([c52149e](https://github.com/cloudquery/cloudquery/commit/c52149ebcf2c4a77bab90a91ca580ca45d9fedb6))
- **cmd-providers:** Don't print help for sync command twice ([#1094](https://github.com/cloudquery/cloudquery/issues/1094)) ([fd2813f](https://github.com/cloudquery/cloudquery/commit/fd2813fe1dfe149bf82dccdb4d3974213eedda8e))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.13.4 ([#1093](https://github.com/cloudquery/cloudquery/issues/1093)) ([2ca124c](https://github.com/cloudquery/cloudquery/commit/2ca124ca180bbb3b9a2ae2deb3cad98f359b2c43))

## [0.31.2](https://github.com/cloudquery/cloudquery/compare/v0.31.1...v0.31.2) (2022-07-04)

### Bug Fixes

- **cmd-doc:** Don't add autogenerated tag ([#1087](https://github.com/cloudquery/cloudquery/issues/1087)) ([5d47f54](https://github.com/cloudquery/cloudquery/commit/5d47f548b194b4d8dfa0703fd3e5e65c79baf670))

## [0.31.1](https://github.com/cloudquery/cloudquery/compare/v0.31.0...v0.31.1) (2022-07-04)

### Bug Fixes

- **cmd:** Doc generation ([#1086](https://github.com/cloudquery/cloudquery/issues/1086)) ([4837053](https://github.com/cloudquery/cloudquery/commit/4837053c1ff41cb33403e8ac3b710b7dd29c7f1c))
- **deps:** Update module github.com/vbauerster/mpb/v6 to v7 ([#1077](https://github.com/cloudquery/cloudquery/issues/1077)) ([0e0d387](https://github.com/cloudquery/cloudquery/commit/0e0d3875f5e92d44d9e87efd351a1fa8b24138c5))

## [0.31.0](https://github.com/cloudquery/cloudquery/compare/v0.30.5...v0.31.0) (2022-07-04)

### ⚠ BREAKING CHANGES

- Remove support for HCL configuration ([#1044](https://github.com/cloudquery/cloudquery/issues/1044)) ([c6a9872](https://github.com/cloudquery/cloudquery/commit/c6a9872d5421c71fe84a23e014b4a315d10aa0ce)). For information on the new YAML configuration format [visit our docs](https://docs.cloudquery.io/docs/configuration/overview).

### Bug Fixes

- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to 3402ea6 ([#1069](https://github.com/cloudquery/cloudquery/issues/1069)) ([67ea5cb](https://github.com/cloudquery/cloudquery/commit/67ea5cb63aedb442081ed013168e11310266427d))
- **deps:** Update github.com/johannesboyne/gofakes3 digest to c3ac35d ([#1070](https://github.com/cloudquery/cloudquery/issues/1070)) ([156f757](https://github.com/cloudquery/cloudquery/commit/156f7573fcb89fad7dd90f237da84bb2d4d2697b))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.13.3 ([#1081](https://github.com/cloudquery/cloudquery/issues/1081)) ([e4522ae](https://github.com/cloudquery/cloudquery/commit/e4522ae328929d63bb139f936552d9f7f65b6d57))
- **deps:** Update module github.com/hashicorp/go-version to v1.6.0 ([#1071](https://github.com/cloudquery/cloudquery/issues/1071)) ([bb22b4a](https://github.com/cloudquery/cloudquery/commit/bb22b4a50265f554b1723c11f6be7dea4af120d0))
- **deps:** Update module github.com/stretchr/testify to v1.8.0 ([#1072](https://github.com/cloudquery/cloudquery/issues/1072)) ([23068a8](https://github.com/cloudquery/cloudquery/commit/23068a82f070b7388429e4528fefb5ccf1b48e1d))
- **deps:** Update module github.com/zclconf/go-cty to v1.10.0 ([#1073](https://github.com/cloudquery/cloudquery/issues/1073)) ([6350fa3](https://github.com/cloudquery/cloudquery/commit/6350fa3aaae7f8ef0ba10c2496d96bdafd2eb40d))

### Miscellaneous Chores

- Remove support for HCL configuration ([#1044](https://github.com/cloudquery/cloudquery/issues/1044)) ([c6a9872](https://github.com/cloudquery/cloudquery/commit/c6a9872d5421c71fe84a23e014b4a315d10aa0ce)). For information on the new YAML configuration format [visit our docs](https://docs.cloudquery.io/docs/configuration/overview).

## [0.30.5](https://github.com/cloudquery/cloudquery/compare/v0.30.4...v0.30.5) (2022-07-03)

### Features

- Remove custom completion command ([#1068](https://github.com/cloudquery/cloudquery/issues/1068)) ([c4ab6c5](https://github.com/cloudquery/cloudquery/commit/c4ab6c5d0ee36ccf77529d7120fe878af6c9b3db))

### Bug Fixes

- **deps:** Update module github.com/spf13/cobra to v1.5.0 ([#1019](https://github.com/cloudquery/cloudquery/issues/1019)) ([0facde6](https://github.com/cloudquery/cloudquery/commit/0facde6ac1e12bfd5355a777991d396718e16598))

## [0.30.4](https://github.com/cloudquery/cloudquery/compare/v0.30.3...v0.30.4) (2022-07-03)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.13.2 ([#1064](https://github.com/cloudquery/cloudquery/issues/1064)) ([2429095](https://github.com/cloudquery/cloudquery/commit/2429095c390a68a8953aad80f024e605a35755a3))

## [0.30.3](https://github.com/cloudquery/cloudquery/compare/v0.30.2...v0.30.3) (2022-07-03)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.13.1 ([#1056](https://github.com/cloudquery/cloudquery/issues/1056)) ([f216d90](https://github.com/cloudquery/cloudquery/commit/f216d9012bfe45436c1821455149af1a4b27d618))
- Update 'policy run' help message ([#1037](https://github.com/cloudquery/cloudquery/issues/1037)) ([2235e82](https://github.com/cloudquery/cloudquery/commit/2235e826c956ea1873d18f3d4155f6e08b5edfc2))

## [0.30.2](https://github.com/cloudquery/cloudquery/compare/v0.30.1...v0.30.2) (2022-06-30)

### Bug Fixes

- Don't print duplicate error during init ([#984](https://github.com/cloudquery/cloudquery/issues/984)) ([79d1b54](https://github.com/cloudquery/cloudquery/commit/79d1b540e26b04da0581b24be2aea268e51ee719))

## [0.30.1](https://github.com/cloudquery/cloudquery/compare/v0.30.0...v0.30.1) (2022-06-30)

### Features

- Track config format ([#1040](https://github.com/cloudquery/cloudquery/issues/1040)) ([3a3ad17](https://github.com/cloudquery/cloudquery/commit/3a3ad17dcdd6a5a7d5ac1df3128617140e07b6e8))

### Bug Fixes

- Doc command to generate id meta without space ([#1046](https://github.com/cloudquery/cloudquery/issues/1046)) ([be12ebf](https://github.com/cloudquery/cloudquery/commit/be12ebf97b5bee54c985b8bece00d62757253e2f))
- **docs:** Add code of conduct contact details & commit message guidelines to CONTRIBUTING.md ([#1043](https://github.com/cloudquery/cloudquery/issues/1043)) ([b304bbc](https://github.com/cloudquery/cloudquery/commit/b304bbcaba0024705a4bdb703a7c7a937527d4a0))
- Support env var substitution in YAML config ([#1041](https://github.com/cloudquery/cloudquery/issues/1041)) ([3bc8014](https://github.com/cloudquery/cloudquery/commit/3bc8014c34655d8de7a8d7210be167e7e14f772b))

## [0.30.0](https://github.com/cloudquery/cloudquery/compare/v0.29.0...v0.30.0) (2022-06-29)

### ⚠ BREAKING CHANGES

- Remove 'policy download' feature (#1033)

### Features

- Generate metadata for CLI docs ([#1034](https://github.com/cloudquery/cloudquery/issues/1034)) ([f7ae08a](https://github.com/cloudquery/cloudquery/commit/f7ae08a4803adc69a11e26eddd8bfe5db5648f30))
- Remove 'policy download' feature ([#1033](https://github.com/cloudquery/cloudquery/issues/1033)) ([e376aed](https://github.com/cloudquery/cloudquery/commit/e376aed83c625b92be9d5f44e5bd0b902b50ca9f))

## [0.29.0](https://github.com/cloudquery/cloudquery/compare/v0.28.3...v0.29.0) (2022-06-27)

### ⚠ BREAKING CHANGES

- Remove support for cq init HCL (#993)
- Rename default config to be cloudquery.yml (#1030)

### Bug Fixes

- Configure Provider Yml ([#1001](https://github.com/cloudquery/cloudquery/issues/1001)) ([23b6695](https://github.com/cloudquery/cloudquery/commit/23b66956148885bb5e9b532a80c0136568868eda))
- **deps:** fix(deps): Update module github.com/cloudquery/cq-provider-sdk to v0.12.5 ([#1027](https://github.com/cloudquery/cloudquery/issues/1027)) ([57db8db](https://github.com/cloudquery/cloudquery/commit/57db8db759e24b6563f8a4828b5e093320f897d7))
- Don't decrease ulimit. Change ulimit logs from 'debug' to 'info' ([#1028](https://github.com/cloudquery/cloudquery/issues/1028)) ([079cef1](https://github.com/cloudquery/cloudquery/commit/079cef159718face4d4abb7d40e7353d5c32c267))

### Miscellaneous Chores

- Remove support for cq init HCL ([#993](https://github.com/cloudquery/cloudquery/issues/993)) ([0504e8](https://github.com/cloudquery/cloudquery/commit/0504e849482fe8d76ef52ee9432186509ec254e8))
- Rename default config to be cloudquery.yml ([#1030](https://github.com/cloudquery/cloudquery/issues/1030)) ([c15a9d](https://github.com/cloudquery/cloudquery/commit/c15a9d72ee5b56b6e75951b9c0985a1f3ac04d2e))

## [0.28.3](https://github.com/cloudquery/cloudquery/compare/v0.28.2...v0.28.3) (2022-06-27)

### Features

- More verbose summary ([#996](https://github.com/cloudquery/cloudquery/pull/996)) ([d5d6ac6](https://github.com/cloudquery/cloudquery/commit/d5d6ac613a9abd11c99d4309a151af079704c4bb))

### Bug Fixes

- **deps:** fix(deps): Update module github.com/georgysavva/scany to v0.3.0 ([#1013](https://github.com/cloudquery/cloudquery/issues/1013)) ([a44a3a7](https://github.com/cloudquery/cloudquery/commit/a44a3a7ff99d16fd3792cb15e1f1f403de717fbd))

## [0.28.2](https://github.com/cloudquery/cloudquery/compare/v0.28.1...v0.28.2) (2022-06-27)

### Bug Fixes

- **deps:** fix(deps): Update github.com/hairyhenderson/go-fsimpl digest to d4f0b5a ([#1011](https://github.com/cloudquery/cloudquery/issues/1011)) ([2db5c30](https://github.com/cloudquery/cloudquery/commit/2db5c30c626a273dcace1e43e524cab9bf6f1200))
- **deps:** fix(deps): Update github.com/ProtonMail/go-crypto digest to 5afb4c2 ([#1010](https://github.com/cloudquery/cloudquery/issues/1010)) ([19ba992](https://github.com/cloudquery/cloudquery/commit/19ba9929e49567d97c7829ae835bb461158cc0ce))
- **deps:** fix(deps): Update module github.com/google/go-github/v35 to v35.3.0 ([#1014](https://github.com/cloudquery/cloudquery/issues/1014)) ([1c35b45](https://github.com/cloudquery/cloudquery/commit/1c35b454419c2d5e41545ec85b6c3073a9d40261))
- **deps:** fix(deps): Update module github.com/hashicorp/hcl/v2 to v2.13.0 ([#1015](https://github.com/cloudquery/cloudquery/issues/1015)) ([29e5ed5](https://github.com/cloudquery/cloudquery/commit/29e5ed5bd7fe4f02dfb88a9af4c22be5d961a7c9))
- **deps:** fix(deps): Update module github.com/rs/zerolog to v1.27.0 ([#1016](https://github.com/cloudquery/cloudquery/issues/1016)) ([3643d3d](https://github.com/cloudquery/cloudquery/commit/3643d3dda0439605680e4f39209fdc3e6e122083))
- **deps:** fix(deps): Update module github.com/spf13/afero to v1.8.2 ([#1017](https://github.com/cloudquery/cloudquery/issues/1017)) ([44e8e9b](https://github.com/cloudquery/cloudquery/commit/44e8e9bc27e4420f48069bb1994be218860f1419))
- **deps:** fix(deps): Update module github.com/spf13/cast to v1.5.0 ([#1018](https://github.com/cloudquery/cloudquery/issues/1018)) ([5fb9cc6](https://github.com/cloudquery/cloudquery/commit/5fb9cc6d8e6e716fbe28f25ce3a634a825204f5d))
- **deps:** fix(deps): Update module github.com/stretchr/testify to v1.7.5 ([#1012](https://github.com/cloudquery/cloudquery/issues/1012)) ([a96c37b](https://github.com/cloudquery/cloudquery/commit/a96c37b44542862183b006caedaac71fdd18f777))

## [0.28.1](https://github.com/cloudquery/cloudquery/compare/v0.28.0...v0.28.1) (2022-06-26)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.12.3 ([#1008](https://github.com/cloudquery/cloudquery/issues/1008)) ([2eb7ecf](https://github.com/cloudquery/cloudquery/commit/2eb7ecf22c625ac645d539d6e767b3a2c783db17))
- Policy download test ([#1009](https://github.com/cloudquery/cloudquery/issues/1009)) ([a3312e9](https://github.com/cloudquery/cloudquery/commit/a3312e9af6cc114557adf273e303beb19d7f2cad))
- **providers-sync:** Improve error message ([#1006](https://github.com/cloudquery/cloudquery/issues/1006)) ([a38b443](https://github.com/cloudquery/cloudquery/commit/a38b4430d515dcff7a5d55029afa7bf4186b26a7))

## [0.28.0](https://github.com/cloudquery/cloudquery/compare/v0.27.3...v0.28.0) (2022-06-26)

### ⚠ BREAKING CHANGES

- Merge upgrade/downgrade provider command to sync command (#973)

### Features

- Merge upgrade/downgrade provider command to sync command ([#973](https://github.com/cloudquery/cloudquery/issues/973)) ([d76255a](https://github.com/cloudquery/cloudquery/commit/d76255a4c441deb9539c7616fbcbbb428330b3a9))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.12.2 ([#999](https://github.com/cloudquery/cloudquery/issues/999)) ([a735082](https://github.com/cloudquery/cloudquery/commit/a735082c2b42606d53dcaa00222a2fd2bd611d68))
- Handle Diags ([#997](https://github.com/cloudquery/cloudquery/issues/997)) ([ca41b84](https://github.com/cloudquery/cloudquery/commit/ca41b84812680f7efcf8bcee46a135219603abad))
- Show identifiers values correctly ([#992](https://github.com/cloudquery/cloudquery/issues/992)) ([1487893](https://github.com/cloudquery/cloudquery/commit/148789372cc662da8367427bfa9181d672b3554e))
- Work around the panic in createOutputTable ([#995](https://github.com/cloudquery/cloudquery/issues/995)) ([3e3c957](https://github.com/cloudquery/cloudquery/commit/3e3c95760d449c010b2afa310294bb3ecbaf09f1))

## [0.27.3](https://github.com/cloudquery/cloudquery/compare/v0.27.2...v0.27.3) (2022-06-23)

### Features

- Add doc command to generation doc markdown ([#989](https://github.com/cloudquery/cloudquery/issues/989)) ([3572560](https://github.com/cloudquery/cloudquery/commit/357256056b5784f386c516f5179aae857c6da921))

## [0.27.2](https://github.com/cloudquery/cloudquery/compare/v0.27.1...v0.27.2) (2022-06-23)

### Bug Fixes

- Disallow running of db-using policy operations without config ([#985](https://github.com/cloudquery/cloudquery/issues/985)) ([e4334c2](https://github.com/cloudquery/cloudquery/commit/e4334c2d08fbb43884d9e3d662d58a5b532694f0))
- More panics in policy commands ([#988](https://github.com/cloudquery/cloudquery/issues/988)) ([0fd0867](https://github.com/cloudquery/cloudquery/commit/0fd08677f60dac4ef91b65c5db5ce34a61d35de2))

## [0.27.1](https://github.com/cloudquery/cloudquery/compare/v0.27.0...v0.27.1) (2022-06-22)

### Bug Fixes

- Don't print duplicate errors ([#955](https://github.com/cloudquery/cloudquery/issues/955)) ([18c6b6c](https://github.com/cloudquery/cloudquery/commit/18c6b6c0533533916b444f262747e53dbcec4246))
- Remove unused console print ([#959](https://github.com/cloudquery/cloudquery/issues/959)) ([f1896f1](https://github.com/cloudquery/cloudquery/commit/f1896f160ede732bfae8bc15a1eeb9689eb15a6b))

## [0.27.0](https://github.com/cloudquery/cloudquery/compare/v0.26.4...v0.27.0) (2022-06-22)

### ⚠ BREAKING CHANGES

- Remove drift (#887)
- Remove `plugin_directory` and `policy_directory` from `cloudquery` configuration block. Please use the `--data-dir` CLI flag instead or remove if using default values (#887)

### Features

- Remove drift ([#887](https://github.com/cloudquery/cloudquery/issues/887)) ([3d387bd](https://github.com/cloudquery/cloudquery/commit/3d387bda0ed8afcdb0b32b5ec1ae2d0e9c279e5e))
- Add YAML configuration support ([#887](https://github.com/cloudquery/cloudquery/issues/887)) ([3d387bd](https://github.com/cloudquery/cloudquery/commit/3d387bda0ed8afcdb0b32b5ec1ae2d0e9c279e5e))
- Remove `plugin_directory` and `policy_directory` from `cloudquery` configuration block. Please use the `--data-dir` CLI flag instead or remove if using default values (#887)

### Bug Fixes

- Default alias to name ([#966](https://github.com/cloudquery/cloudquery/issues/966)) ([706447c](https://github.com/cloudquery/cloudquery/commit/706447ce55bedc4f30260ac49100a7715e300ba3))
- Support modules tag in config ([#965](https://github.com/cloudquery/cloudquery/issues/965)) ([379344f](https://github.com/cloudquery/cloudquery/commit/379344f818768fde05c3fd61e976283678ed09e3))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.12.1 ([#972](https://github.com/cloudquery/cloudquery/issues/972)) ([1f871e9](https://github.com/cloudquery/cloudquery/commit/1f871e9191db48bddc7ee7e69ba5ef01a2b284d9))
- Request correct config format (YAML) from provider ([#968](https://github.com/cloudquery/cloudquery/issues/968)) ([999b68d](https://github.com/cloudquery/cloudquery/commit/999b68da85cb71dd3307761cd4051a4357197afe))

## [0.27.0-rc3](https://github.com/cloudquery/cloudquery/compare/v0.27.0-rc2...v0.27.0-rc3) (2022-06-22)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.12.1 ([#972](https://github.com/cloudquery/cloudquery/issues/972)) ([1f871e9](https://github.com/cloudquery/cloudquery/commit/1f871e9191db48bddc7ee7e69ba5ef01a2b284d9))
- Request correct config format (YAML) from provider ([#968](https://github.com/cloudquery/cloudquery/issues/968)) ([999b68d](https://github.com/cloudquery/cloudquery/commit/999b68da85cb71dd3307761cd4051a4357197afe))

### Miscellaneous Chores

- Release 0.27.0-rc3 ([#970](https://github.com/cloudquery/cloudquery/issues/970)) ([a0f432a](https://github.com/cloudquery/cloudquery/commit/a0f432aa29281c8c5d3d4388ef216b6100bca034))

## [0.27.0-rc2](https://github.com/cloudquery/cloudquery/compare/v0.27.0-rc1...v0.27.0-rc2) (2022-06-21)

### Bug Fixes

- Default alias to name ([#966](https://github.com/cloudquery/cloudquery/issues/966)) ([706447c](https://github.com/cloudquery/cloudquery/commit/706447ce55bedc4f30260ac49100a7715e300ba3))
- Support modules tag in config ([#965](https://github.com/cloudquery/cloudquery/issues/965)) ([379344f](https://github.com/cloudquery/cloudquery/commit/379344f818768fde05c3fd61e976283678ed09e3))

### Miscellaneous Chores

- Release 0.27.0-rc2 ([#967](https://github.com/cloudquery/cloudquery/issues/967)) ([cd37a11](https://github.com/cloudquery/cloudquery/commit/cd37a119581da8f6dbe138562c6897e3e5db5b6a))

## [0.27.0-rc1](https://github.com/cloudquery/cloudquery/compare/v0.26.4...v0.27.0-rc1) (2022-06-21)

### ⚠ BREAKING CHANGES

- Remove drift (#887)

### Features

- Remove drift ([#887](https://github.com/cloudquery/cloudquery/issues/887)) ([3d387bd](https://github.com/cloudquery/cloudquery/commit/3d387bda0ed8afcdb0b32b5ec1ae2d0e9c279e5e))

### Miscellaneous Chores

- Release 0.27.0-rc1 ([#962](https://github.com/cloudquery/cloudquery/issues/962)) ([3a2ec6d](https://github.com/cloudquery/cloudquery/commit/3a2ec6d256d488fe06c47a0602978213859555ed))

## [0.26.4](https://github.com/cloudquery/cloudquery/compare/v0.26.3...v0.26.4) (2022-06-21)

### Bug Fixes

- Silence usage on command errors ([#956](https://github.com/cloudquery/cloudquery/issues/956)) ([474473d](https://github.com/cloudquery/cloudquery/commit/474473d29947fae4bef151ae03c275bb0095f5d1))

## [0.26.3](https://github.com/cloudquery/cloudquery/compare/v0.26.2...v0.26.3) (2022-06-20)

### Bug Fixes

- **deps:** Update github.com/hairyhenderson/go-fsimpl digest to 3a8e791 ([#923](https://github.com/cloudquery/cloudquery/issues/923)) ([974933f](https://github.com/cloudquery/cloudquery/commit/974933f6f3b33499237d50cde0796bc9b208ad96))
- **deps:** Update module github.com/aws/aws-sdk-go to v1.44.37 ([#939](https://github.com/cloudquery/cloudquery/issues/939)) ([cc0670d](https://github.com/cloudquery/cloudquery/commit/cc0670dce30e6242983788cb5d6b335a43178e24))
- Revert "fix(deps): Update github.com/hairyhenderson/go-fsimpl digest to 3a8e791 ([#923](https://github.com/cloudquery/cloudquery/issues/923))" ([#950](https://github.com/cloudquery/cloudquery/issues/950)) ([75f870d](https://github.com/cloudquery/cloudquery/commit/75f870d971977b760b6a0224de1beb7d90fc6012))

## [0.26.2](https://github.com/cloudquery/cloudquery/compare/v0.26.1...v0.26.2) (2022-06-20)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.11.4 ([#947](https://github.com/cloudquery/cloudquery/issues/947)) ([2823123](https://github.com/cloudquery/cloudquery/commit/2823123db5ce8e3e12b33c2e04362043faaae330))

## [0.26.1](https://github.com/cloudquery/cloudquery/compare/v0.26.0...v0.26.1) (2022-06-20)

### Features

- Remove handle_command wrapper function ([#918](https://github.com/cloudquery/cloudquery/issues/918)) ([e75a5f9](https://github.com/cloudquery/cloudquery/commit/e75a5f936d2d35f541c6d5c457dc7b527d78e4fb))

### Bug Fixes

- **deps:** Update github.com/jackc/pgerrcode digest to 469b46a ([#924](https://github.com/cloudquery/cloudquery/issues/924)) ([da0c201](https://github.com/cloudquery/cloudquery/commit/da0c20174f19f938371431e3d6f52cd098779336))
- **deps:** Update github.com/johannesboyne/gofakes3 digest to 83a58ec ([#925](https://github.com/cloudquery/cloudquery/issues/925)) ([01c8c92](https://github.com/cloudquery/cloudquery/commit/01c8c9233ecd1159f6767dc4f6f1808ec507e194))
- Progress bar diag count ([#945](https://github.com/cloudquery/cloudquery/issues/945)) ([e3549b3](https://github.com/cloudquery/cloudquery/commit/e3549b392fc43e79d392d5b9e160c9d0dc968c1d)), closes [#883](https://github.com/cloudquery/cloudquery/issues/883)

## [0.26.0](https://github.com/cloudquery/cloudquery/compare/v0.25.7...v0.26.0) (2022-06-20)

### ⚠ BREAKING CHANGES

- Remove fail-on-error (#916)

### Features

- Remove fail-on-error ([#916](https://github.com/cloudquery/cloudquery/issues/916)) ([00fd817](https://github.com/cloudquery/cloudquery/commit/00fd817ef92f81f065c5d8f3c07a431632d8efd8))

### Bug Fixes

- **deps:** Update github.com/ProtonMail/go-crypto digest to 88bb529 ([#922](https://github.com/cloudquery/cloudquery/issues/922)) ([20ce36e](https://github.com/cloudquery/cloudquery/commit/20ce36e5a2d928259aad7728e20c7fbc94da3b8a))

## [0.25.7](https://github.com/cloudquery/cloudquery/compare/v0.25.6...v0.25.7) (2022-06-20)

### Bug Fixes

- **deps:** Update golang.org/x/term digest to 065cf7b ([#926](https://github.com/cloudquery/cloudquery/issues/926)) ([81df0d0](https://github.com/cloudquery/cloudquery/commit/81df0d0621d622d519d7466a843b1a6717b8c066))
- **deps:** Update module github.com/doug-martin/goqu/v9 to v9.18.0 ([#940](https://github.com/cloudquery/cloudquery/issues/940)) ([90e9574](https://github.com/cloudquery/cloudquery/commit/90e95742630db559d24f1f80e9106c424609b7f8))
- **deps:** Update module github.com/golang-migrate/migrate/v4 to v4.15.2 ([#928](https://github.com/cloudquery/cloudquery/issues/928)) ([9dde364](https://github.com/cloudquery/cloudquery/commit/9dde364291bbff3d2557addaaa566fdef4d76a67))
- **deps:** Update module github.com/google/go-cmp to v0.5.8 ([#929](https://github.com/cloudquery/cloudquery/issues/929)) ([ed8d1ea](https://github.com/cloudquery/cloudquery/commit/ed8d1ea7476aecde5c42c5578c59c07d607554e6))
- **deps:** Update module github.com/hashicorp/go-getter to v1.6.2 ([#930](https://github.com/cloudquery/cloudquery/issues/930)) ([a04bd1e](https://github.com/cloudquery/cloudquery/commit/a04bd1e1a174a39e6afdb06cd463e106b78b8c96))
- **deps:** Update module github.com/hashicorp/go-plugin to v1.4.4 ([#931](https://github.com/cloudquery/cloudquery/issues/931)) ([b6a0c09](https://github.com/cloudquery/cloudquery/commit/b6a0c09ea23199a3a210c849478e15c88fff2073))
- **deps:** Update module github.com/jackc/pgconn to v1.12.1 ([#933](https://github.com/cloudquery/cloudquery/issues/933)) ([7939aa9](https://github.com/cloudquery/cloudquery/commit/7939aa9269deefe556cdf87c2d322ea9cb85950f))
- **deps:** Update module github.com/jackc/pgx/v4 to v4.16.1 ([#934](https://github.com/cloudquery/cloudquery/issues/934)) ([d76ed32](https://github.com/cloudquery/cloudquery/commit/d76ed32a51a03febba7b5b48a9f508e7870b96f6))
- **deps:** Update module github.com/lib/pq to v1.10.6 ([#935](https://github.com/cloudquery/cloudquery/issues/935)) ([66d4d51](https://github.com/cloudquery/cloudquery/commit/66d4d5149e9b98fe1f844b31f7217a542ed576ff))
- **deps:** Update module github.com/stretchr/testify to v1.7.2 ([#936](https://github.com/cloudquery/cloudquery/issues/936)) ([8ece5bb](https://github.com/cloudquery/cloudquery/commit/8ece5bb91769a91646d73060a925865a623ff26a))
- **deps:** Update module github.com/vbauerster/mpb/v6 to v6.0.4 ([#938](https://github.com/cloudquery/cloudquery/issues/938)) ([5481d89](https://github.com/cloudquery/cloudquery/commit/5481d89bf74ef5ecb699608de616d12fade30493))

## [0.25.6](https://github.com/cloudquery/cloudquery/compare/v0.25.5...v0.25.6) (2022-06-19)

### Bug Fixes

- **console:** Don't print [@latest](https://github.com/latest) when fetching ([#919](https://github.com/cloudquery/cloudquery/issues/919)) ([3cf9789](https://github.com/cloudquery/cloudquery/commit/3cf97899ef6ede096542964d8c7081a62e97efe7))

## [0.25.5](https://github.com/cloudquery/cloudquery/compare/v0.25.4...v0.25.5) (2022-06-19)

### Bug Fixes

- **command-options:** Hide internal debug flags ([#906](https://github.com/cloudquery/cloudquery/issues/906)) ([67be21e](https://github.com/cloudquery/cloudquery/commit/67be21e8bf51cd0061d42a2300ea8a9bd8e199db))

## [0.25.4](https://github.com/cloudquery/cloudquery/compare/v0.25.3...v0.25.4) (2022-06-15)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.11.2 ([#902](https://github.com/cloudquery/cloudquery/issues/902)) ([573c4f2](https://github.com/cloudquery/cloudquery/commit/573c4f2dfdc9b351e7c8a0a0d599b83aa5427d87))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.11.3 ([#905](https://github.com/cloudquery/cloudquery/issues/905)) ([1d1a321](https://github.com/cloudquery/cloudquery/commit/1d1a3210d9e24dc25bc86c1add7a2380538ccafa))

## [0.25.3](https://github.com/cloudquery/cloudquery/compare/v0.25.2...v0.25.3) (2022-06-15)

### Bug Fixes

- Classify "failed to open file" as USER diags ([#891](https://github.com/cloudquery/cloudquery/issues/891)) ([9e8c489](https://github.com/cloudquery/cloudquery/commit/9e8c48942a01e1836ccdec1727d5a179b9e5c018))
- Remove plugin-dir and data-dir CLI flags ([#899](https://github.com/cloudquery/cloudquery/issues/899)) ([50afe25](https://github.com/cloudquery/cloudquery/commit/50afe253e7a1afd389cdd5d60d6a121c07a76dee))

## [0.25.2](https://github.com/cloudquery/cloudquery/compare/v0.25.1...v0.25.2) (2022-06-14)

### Bug Fixes

- Add missing space when printing provider update message ([#897](https://github.com/cloudquery/cloudquery/issues/897)) ([9694baf](https://github.com/cloudquery/cloudquery/commit/9694baf2dcaba9a67967c964295f8ea2012cf689))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.11.1 ([#892](https://github.com/cloudquery/cloudquery/issues/892)) ([eaecdfe](https://github.com/cloudquery/cloudquery/commit/eaecdfedcfee9d41a99b7ab78e7985621700e805))
- Index out of range in `policy snapshot` ([#894](https://github.com/cloudquery/cloudquery/issues/894)) ([5d0a46d](https://github.com/cloudquery/cloudquery/commit/5d0a46dac1fd48033cc9cdaec2a98328261c1acb))

## [0.25.1](https://github.com/cloudquery/cloudquery/compare/v0.25.0...v0.25.1) (2022-06-13)

### Features

- Add clickable links support ([#882](https://github.com/cloudquery/cloudquery/issues/882)) ([366d585](https://github.com/cloudquery/cloudquery/commit/366d585d34947c1d3cbcb7864bad281798d86dbe))

### Bug Fixes

- **deps:** Bump github.com/hashicorp/go-getter from 1.5.11 to 1.6.1 ([#881](https://github.com/cloudquery/cloudquery/issues/881)) ([1dddb95](https://github.com/cloudquery/cloudquery/commit/1dddb952ec51d6fd17fc5f2c8190c8b23cc76a93))
- Improve invalid provider version error ([#879](https://github.com/cloudquery/cloudquery/issues/879)) ([6a03444](https://github.com/cloudquery/cloudquery/commit/6a0344435d9a7611100e62e1c03fbb01b377bcdf))

## [0.25.0](https://github.com/cloudquery/cloudquery/compare/v0.24.11...v0.25.0) (2022-06-09)

### ⚠ BREAKING CHANGES

- Disable policies in config file, Disallow running more than one policy (#841)

### Features

- Sentry: Report provider version as release ([#874](https://github.com/cloudquery/cloudquery/issues/874)) ([349d4cf](https://github.com/cloudquery/cloudquery/commit/349d4cfc16a7f93cc23346fff9df11dc664a3705))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.11.0 ([#875](https://github.com/cloudquery/cloudquery/issues/875)) ([890ac09](https://github.com/cloudquery/cloudquery/commit/890ac09931db55397fcd4c49a1ee8578465cef16))
- Github detector should not use firebase ([#871](https://github.com/cloudquery/cloudquery/issues/871)) ([2175524](https://github.com/cloudquery/cloudquery/commit/2175524107f41b74d19fc45a33b3f0504f839220))
- Purge command failure ([#869](https://github.com/cloudquery/cloudquery/issues/869)) ([9010f18](https://github.com/cloudquery/cloudquery/commit/9010f1808f59118f6d8803cf70b5dcb3b670d982))
- Redact errors again ([#867](https://github.com/cloudquery/cloudquery/issues/867)) ([9e9f81a](https://github.com/cloudquery/cloudquery/commit/9e9f81a6843f8811607b904ba28324fc0afcd7e2))
- Small fix in deprecation warning for "policy in config" ([#873](https://github.com/cloudquery/cloudquery/issues/873)) ([11d27ab](https://github.com/cloudquery/cloudquery/commit/11d27aba7449af5d6d5720f9a6f6e7a5349e25fc))

### breaking

- Disable policies in config file, Disallow running more than one policy ([#841](https://github.com/cloudquery/cloudquery/issues/841)) ([f97de5d](https://github.com/cloudquery/cloudquery/commit/f97de5df4b45a16a7ad5952cebcc3fe750e66bdf))

## [0.24.11](https://github.com/cloudquery/cloudquery/compare/v0.24.10...v0.24.11) (2022-06-07)

### Features

- Improve policy analytics ([#862](https://github.com/cloudquery/cloudquery/issues/862)) ([7789f82](https://github.com/cloudquery/cloudquery/commit/7789f82563e644e1e7b87f8c2d2f1cc6c4ec47b1))

### Bug Fixes

- **console:** Output to console when console log is enabled in non termial envs ([#853](https://github.com/cloudquery/cloudquery/issues/853)) ([83731e5](https://github.com/cloudquery/cloudquery/commit/83731e5e56c57839d7abb47ba150eca0b8626083))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.10 ([#865](https://github.com/cloudquery/cloudquery/issues/865)) ([13c0b7e](https://github.com/cloudquery/cloudquery/commit/13c0b7e1eb04eead871032dc2cc7c3c7a6712061))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.11 ([#866](https://github.com/cloudquery/cloudquery/issues/866)) ([ed50a3c](https://github.com/cloudquery/cloudquery/commit/ed50a3ca222150fae4ff401329a91ea7683844fa))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.9 ([#863](https://github.com/cloudquery/cloudquery/issues/863)) ([eb998ad](https://github.com/cloudquery/cloudquery/commit/eb998ada94e9f56134d8c57b49d246b9e6b54536))
- Remove deprecated 'policy_directory' and 'plugin_directory' from hcl file ([#855](https://github.com/cloudquery/cloudquery/issues/855)) ([cd3eb90](https://github.com/cloudquery/cloudquery/commit/cd3eb90806f2a73ffba20f9b5f8752fcc429db07))

## [0.24.10](https://github.com/cloudquery/cloudquery/compare/v0.24.9...v0.24.10) (2022-06-07)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.8 ([#860](https://github.com/cloudquery/cloudquery/issues/860)) ([9ec43f5](https://github.com/cloudquery/cloudquery/commit/9ec43f566371f8e081f1016aaa4bab8746b6171d))

## [0.24.9](https://github.com/cloudquery/cloudquery/compare/v0.24.8...v0.24.9) (2022-06-06)

### Bug Fixes

- Improve missing git binary message ([#846](https://github.com/cloudquery/cloudquery/issues/846)) ([28abc99](https://github.com/cloudquery/cloudquery/commit/28abc9917c7b392afb7dc5edfd844c3013f27588))

## [0.24.8](https://github.com/cloudquery/cloudquery/compare/v0.24.7...v0.24.8) (2022-06-02)

### Features

- Change minimum postgres version to 10 ([#838](https://github.com/cloudquery/cloudquery/issues/838)) ([33c3c2c](https://github.com/cloudquery/cloudquery/commit/33c3c2c4d0df9dde2f29725b98dc8ca9a7bf1505))

### Bug Fixes

- Disable Telemetry with special CQ team cookie ([#832](https://github.com/cloudquery/cloudquery/issues/832)) ([550b17b](https://github.com/cloudquery/cloudquery/commit/550b17be108adb2f0393507db4a0ee1c46a0bdac))

## [0.24.7](https://github.com/cloudquery/cloudquery/compare/v0.24.6...v0.24.7) (2022-06-02)

### Bug Fixes

- Policy Output Table ([#830](https://github.com/cloudquery/cloudquery/issues/830)) ([f5f3dc9](https://github.com/cloudquery/cloudquery/commit/f5f3dc912789630b268306f32b42e0e601a9422a))

### [0.24.6](https://github.com/cloudquery/cloudquery/compare/v0.24.5...v0.24.6) (2022-06-01)

### Features

- Add goroutine count to sentry ([#825](https://github.com/cloudquery/cloudquery/issues/825)) ([d4d56c2](https://github.com/cloudquery/cloudquery/commit/d4d56c2011e3f5665feab629ce9ac2d3e46990f9))

### Bug Fixes

- Bad condition db version analytics ([#829](https://github.com/cloudquery/cloudquery/issues/829)) ([6cd8d6d](https://github.com/cloudquery/cloudquery/commit/6cd8d6daeb92a8fc3930d166ebcd3906b0bc7db5))
- Changed level of bad config diagnostics ([#822](https://github.com/cloudquery/cloudquery/issues/822)) ([67b0bd3](https://github.com/cloudquery/cloudquery/commit/67b0bd3ef32401443c20c74b76968a14ed6ac62a))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.7 ([#826](https://github.com/cloudquery/cloudquery/issues/826)) ([f075726](https://github.com/cloudquery/cloudquery/commit/f075726a99122509b10f21ffa9b7384787f28edb))
- Don't fail on PG_TRGM missing ([#821](https://github.com/cloudquery/cloudquery/issues/821)) ([a0672b5](https://github.com/cloudquery/cloudquery/commit/a0672b5411a3858e9c69e590a387b6bd96730fdd)), closes [#816](https://github.com/cloudquery/cloudquery/issues/816)
- Incorrect diagnostics summary count ([#823](https://github.com/cloudquery/cloudquery/issues/823)) ([58760b4](https://github.com/cloudquery/cloudquery/commit/58760b451527c14cb61877c3d75c0aa172b99782))

### [0.24.5](https://github.com/cloudquery/cloudquery/compare/v0.24.4...v0.24.5) (2022-06-01)

### Features

- Add ulimit info to sentry ([#819](https://github.com/cloudquery/cloudquery/issues/819)) ([540878b](https://github.com/cloudquery/cloudquery/commit/540878b5cbc12f07fadc530099fb008f84142569))

### [0.24.4](https://github.com/cloudquery/cloudquery/compare/v0.24.3...v0.24.4) (2022-06-01)

### Features

- Update Error message for Failed Policy Execution ([#814](https://github.com/cloudquery/cloudquery/issues/814)) ([8b9a7b9](https://github.com/cloudquery/cloudquery/commit/8b9a7b9725c66dd6099e44dd83f908905896c459))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.6 ([#818](https://github.com/cloudquery/cloudquery/issues/818)) ([ae48d5f](https://github.com/cloudquery/cloudquery/commit/ae48d5ffdf1c5aa5950f2326fa333bacc7bdb65d))

### [0.24.3](https://github.com/cloudquery/cloudquery/compare/v0.24.2...v0.24.3) (2022-05-31)

### Features

- Add database info metrics ([#810](https://github.com/cloudquery/cloudquery/issues/810)) ([75e0f02](https://github.com/cloudquery/cloudquery/commit/75e0f0278dc345d14ae89963926284788ed50522))

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.4 ([#808](https://github.com/cloudquery/cloudquery/issues/808)) ([b91abf2](https://github.com/cloudquery/cloudquery/commit/b91abf2b2378e856eb9403cee25e9a3c4886dfde))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.5 ([#812](https://github.com/cloudquery/cloudquery/issues/812)) ([0d23f6c](https://github.com/cloudquery/cloudquery/commit/0d23f6ced6181177943548a23e7fa7fc446a07b5))
- Panic During Policy Storage ([#803](https://github.com/cloudquery/cloudquery/issues/803)) ([570d9e2](https://github.com/cloudquery/cloudquery/commit/570d9e24faa7e92adaf26e824ad32126082bf482))

### [0.24.2](https://github.com/cloudquery/cloudquery/compare/v0.24.1...v0.24.2) (2022-05-27)

### Bug Fixes

- Add Git Binary To Docker ([f30c2fe](https://github.com/cloudquery/cloudquery/commit/f30c2fe8f5a262d3f1f044aff9e51ef508f59ee8))
- Skip reattached provider update checks ([#801](https://github.com/cloudquery/cloudquery/issues/801)) ([714b446](https://github.com/cloudquery/cloudquery/commit/714b44678f8afcb2a27b967b89b86f59a5ecb391))

### [0.24.1](https://github.com/cloudquery/cloudquery/compare/v0.24.0...v0.24.1) (2022-05-26)

### Features

- Store Policy Output ([#709](https://github.com/cloudquery/cloudquery/issues/709)) ([bda4a50](https://github.com/cloudquery/cloudquery/commit/bda4a50d7ddf446f92ba72850e8d1e778620be6a))

### Bug Fixes

- Console log log level ([#786](https://github.com/cloudquery/cloudquery/issues/786)) ([8a7b76e](https://github.com/cloudquery/cloudquery/commit/8a7b76ecdeaceb62dd7b5cd376aaf8760ea5f9e3))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.10.2 ([#784](https://github.com/cloudquery/cloudquery/issues/784)) ([f904794](https://github.com/cloudquery/cloudquery/commit/f9047942373cd0650412b7eb6e9a4a1694f31596))
- Error classifier improvements ([#788](https://github.com/cloudquery/cloudquery/issues/788)) ([f32a701](https://github.com/cloudquery/cloudquery/commit/f32a701a8893cdb2f0b5f28c304a98d341ef4f82))
- Panic in loadPolicyFromSource ([#787](https://github.com/cloudquery/cloudquery/issues/787)) ([5953d09](https://github.com/cloudquery/cloudquery/commit/5953d091110c30f6d8760aadc1784fe9a88eff95))
- Panic in OsFs.downloadFile ([#789](https://github.com/cloudquery/cloudquery/issues/789)) ([f2c76e8](https://github.com/cloudquery/cloudquery/commit/f2c76e8d9e95d77b479f0d12bac4bfdfebb9e15a))
- Remove always nil return value ([#778](https://github.com/cloudquery/cloudquery/issues/778)) ([dca8745](https://github.com/cloudquery/cloudquery/commit/dca8745c24fbff70c7b3ba89eafb87b90259daeb))
- Test flakiness ([#790](https://github.com/cloudquery/cloudquery/issues/790)) ([1497c51](https://github.com/cloudquery/cloudquery/commit/1497c511da1f31e7b0cf8eca2a9b159580bbe8e0))

## [0.24.0](https://github.com/cloudquery/cloudquery/compare/v0.23.4...v0.24.0) (2022-05-24)

### ⚠ BREAKING CHANGES

- Remove provider migrations (#731)

### Features

- Classify some policy download errors as USER ([#742](https://github.com/cloudquery/cloudquery/issues/742)) ([8224e60](https://github.com/cloudquery/cloudquery/commit/8224e60d3a76d3b3f181d3b32b9153a63b04816a))
- Remove provider migrations ([#731](https://github.com/cloudquery/cloudquery/issues/731)) ([bb93967](https://github.com/cloudquery/cloudquery/commit/bb93967803a28dfc1fccc0fb45af207d76208b2d))

### Bug Fixes

- Added root policy config inheritance to selected subpolicy ([#702](https://github.com/cloudquery/cloudquery/issues/702)) ([0d8b3c7](https://github.com/cloudquery/cloudquery/commit/0d8b3c77741177e6417c59e269856639dce0155e))
- Check policy version on it's core version ([#773](https://github.com/cloudquery/cloudquery/issues/773)) ([c7c9ad0](https://github.com/cloudquery/cloudquery/commit/c7c9ad0384e2b90c6507c52ab87da65db2bc836f))
- Classify "no policies in config" as USER error ([#743](https://github.com/cloudquery/cloudquery/issues/743)) ([4cbc03e](https://github.com/cloudquery/cloudquery/commit/4cbc03e22f5a0bbfa33812b407e65704727a88fd))
- **deps:** Update SDK ([#758](https://github.com/cloudquery/cloudquery/issues/758)) ([c9b4094](https://github.com/cloudquery/cloudquery/commit/c9b4094cfe2ebbae9b6cbbc8df4568c7460208e5))
- Diag import clean up ([#744](https://github.com/cloudquery/cloudquery/issues/744)) ([437c956](https://github.com/cloudquery/cloudquery/commit/437c956ee941c3ed2c9859a0af6a0b88401b58d8))
- Don't attempt to download provider in re-attach mode ([#748](https://github.com/cloudquery/cloudquery/issues/748)) ([59973b8](https://github.com/cloudquery/cloudquery/commit/59973b84826599915f7b76fc8d8b16626dd26c74))
- FetchId column regression ([#745](https://github.com/cloudquery/cloudquery/issues/745)) ([585d395](https://github.com/cloudquery/cloudquery/commit/585d39589ef6c27ae2aab5d224fc00a2387d7628))
- Handle DeadlineExceeded errors ([#741](https://github.com/cloudquery/cloudquery/issues/741)) ([0167ce4](https://github.com/cloudquery/cloudquery/commit/0167ce4158d4795fc3a4b0f6661c19ae197c20c9))
- Handle Outputting Policies With Selectors ([a3ecfc9](https://github.com/cloudquery/cloudquery/commit/a3ecfc9166170e1bb77011befd11a5fbe1c86007))
- Policy executor ([#769](https://github.com/cloudquery/cloudquery/issues/769)) ([d5b6aef](https://github.com/cloudquery/cloudquery/commit/d5b6aef25f1cccaaf30618c53d5d7204f83d74aa))
- Policy output file name ([#770](https://github.com/cloudquery/cloudquery/issues/770)) ([1a87c25](https://github.com/cloudquery/cloudquery/commit/1a87c259ddf9d0d1694976f551503918ca1557bd))
- Space trimming in telemetry file ([#734](https://github.com/cloudquery/cloudquery/issues/734)) ([16c4cfc](https://github.com/cloudquery/cloudquery/commit/16c4cfce7e15f4474af3ab5d7e0cdb3698d2d08e))
- Upgrade protocol version to V5 ([#774](https://github.com/cloudquery/cloudquery/issues/774)) ([69b405d](https://github.com/cloudquery/cloudquery/commit/69b405d686031dec3443ebc018047f42dd259d0e))
- Use consistent descriptions for flags ([#753](https://github.com/cloudquery/cloudquery/issues/753)) ([cedeb3d](https://github.com/cloudquery/cloudquery/commit/cedeb3d0b1d733b352a03d45753914a6e1d11ee4))

### [0.23.4](https://github.com/cloudquery/cloudquery/compare/v0.23.3...v0.23.4) (2022-05-17)

### Bug Fixes

- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.9.4 ([#725](https://github.com/cloudquery/cloudquery/issues/725)) ([69afca7](https://github.com/cloudquery/cloudquery/commit/69afca7dd34200ef0fda2341293e3fb46ee75faa))
- Don't generate telemetry-random-id in current dir ([#729](https://github.com/cloudquery/cloudquery/issues/729)) ([5eb493b](https://github.com/cloudquery/cloudquery/commit/5eb493b7215dc488d515106beff1a863a384b002))
- Panic on nil fetch response ([#728](https://github.com/cloudquery/cloudquery/issues/728)) ([8118554](https://github.com/cloudquery/cloudquery/commit/811855475622955dcfb323298292bde958f4372d))
- Panic on nil fetch result ([#730](https://github.com/cloudquery/cloudquery/issues/730)) ([7f224d0](https://github.com/cloudquery/cloudquery/commit/7f224d0371ed0014948fb6c572adef20bdb16094))
- squash redact errors ([#727](https://github.com/cloudquery/cloudquery/issues/727)) ([bccf7b7](https://github.com/cloudquery/cloudquery/commit/bccf7b71094eef4552e9227e4290aeec9a47896f))

### [0.23.3](https://github.com/cloudquery/cloudquery/compare/v0.23.2...v0.23.3) (2022-05-17)

### Features

- Add global log id ([#714](https://github.com/cloudquery/cloudquery/issues/714)) ([cece150](https://github.com/cloudquery/cloudquery/commit/cece150a78c83365a36cb3c295de8218ae959995))
- Policy Output ([#664](https://github.com/cloudquery/cloudquery/issues/664)) ([31f7e19](https://github.com/cloudquery/cloudquery/commit/31f7e19463da541b5ec13e18f4faf6d91dcfe6b0))
- Resource list enhancements ([#706](https://github.com/cloudquery/cloudquery/issues/706)) ([1952a27](https://github.com/cloudquery/cloudquery/commit/1952a27f212e109bac7bc74761cf193478aa1289))
- Use database id as unique id ([#705](https://github.com/cloudquery/cloudquery/issues/705)) ([dc00381](https://github.com/cloudquery/cloudquery/commit/dc0038158924b48ac41cbe57f7140084f2059ec3))

### Bug Fixes

- Add missing descriptions ([#700](https://github.com/cloudquery/cloudquery/issues/700)) ([c3c288c](https://github.com/cloudquery/cloudquery/commit/c3c288c62ff134109b2f35ec1a73b6cdd63c2d72))
- Classify not found policies and improve errors ([#697](https://github.com/cloudquery/cloudquery/issues/697)) ([413a2cf](https://github.com/cloudquery/cloudquery/commit/413a2cfe757f6a29ebc2fdb2db07b99b1fa9c4a1))
- Classify policy parse errors as User ([#716](https://github.com/cloudquery/cloudquery/issues/716)) ([f5947bf](https://github.com/cloudquery/cloudquery/commit/f5947bf443631454d41c2764c45bb32e5cfc2058))
- Classify subdir not found error ([#701](https://github.com/cloudquery/cloudquery/issues/701)) ([1a30732](https://github.com/cloudquery/cloudquery/commit/1a307321dab4c75c6697b20f8756d7282689a5cf))
- Completion issue ([#703](https://github.com/cloudquery/cloudquery/issues/703)) ([21c7bfe](https://github.com/cloudquery/cloudquery/commit/21c7bfeeb7afee4f1da7b8492e7be3a4c92b2bca))
- Handle empty policy directory ([#699](https://github.com/cloudquery/cloudquery/issues/699)) ([6acd308](https://github.com/cloudquery/cloudquery/commit/6acd3087cb3a81d990c77f351b969445e12d2bfd))
- Remove empty keys from init config ([#696](https://github.com/cloudquery/cloudquery/issues/696)) ([0e8dda1](https://github.com/cloudquery/cloudquery/commit/0e8dda1aecf5ac8ca785f1f9d4912b412b040ae8))
- Remove lambda support ([#710](https://github.com/cloudquery/cloudquery/issues/710)) ([5254f34](https://github.com/cloudquery/cloudquery/commit/5254f34f30f96b27d82e627a2be6c302bcb174af))
- Remove unused lambda dependency ([#717](https://github.com/cloudquery/cloudquery/issues/717)) ([7c78974](https://github.com/cloudquery/cloudquery/commit/7c78974668ad4144c7d9ded285cb4290fb0b01e6))
- Set ID For all Versions ([#724](https://github.com/cloudquery/cloudquery/issues/724)) ([ac46d2a](https://github.com/cloudquery/cloudquery/commit/ac46d2ad77bc8987e693028211a034bfe70cb06f))

### [0.23.2](https://github.com/cloudquery/cloudquery/compare/v0.23.1...v0.23.2) (2022-05-11)

### Bug Fixes

- **deps:** Bump github.com/hashicorp/go-getter from 1.5.10 to 1.5.11 ([#691](https://github.com/cloudquery/cloudquery/issues/691)) ([2ef215e](https://github.com/cloudquery/cloudquery/commit/2ef215e70af2de6243e2fd424c6785a920a8bfb2))

### [0.23.1](https://github.com/cloudquery/cloudquery/compare/v0.23.0...v0.23.1) (2022-05-11)

### Features

- DSN credentials ([#670](https://github.com/cloudquery/cloudquery/issues/670)) ([35e27d0](https://github.com/cloudquery/cloudquery/commit/35e27d03bb4d1102c93b04b981ed435720171386))

### Bug Fixes

- Handle nil policy run response ([#688](https://github.com/cloudquery/cloudquery/issues/688)) ([bd3e3bd](https://github.com/cloudquery/cloudquery/commit/bd3e3bd36e7a531f0fdb56378c658a9822b1166e))
- Run detectors in order ([#690](https://github.com/cloudquery/cloudquery/issues/690)) ([a39b2b6](https://github.com/cloudquery/cloudquery/commit/a39b2b6c878d41bcd78e81e84daf1ee95f05d125))

## [0.23.0](https://github.com/cloudquery/cloudquery/compare/v0.22.10...v0.23.0) (2022-05-10)

### Features

- Change to rudder ([#650](https://github.com/cloudquery/cloudquery/issues/650)) ([8f3f4c1](https://github.com/cloudquery/cloudquery/commit/8f3f4c14be4b7f95b7c673b1de6d4c2153556f93))
- Track db installations ([#652](https://github.com/cloudquery/cloudquery/issues/652)) ([e38acb7](https://github.com/cloudquery/cloudquery/commit/e38acb7d70297f764b1683dffe8389d908636369))

### Bug Fixes

- Bug where policy_run always fails ([#667](https://github.com/cloudquery/cloudquery/issues/667)) ([402266e](https://github.com/cloudquery/cloudquery/commit/402266ec8995bcd36d58093a2072efa795d89a1b))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.9.2 ([#637](https://github.com/cloudquery/cloudquery/issues/637)) ([55a60a9](https://github.com/cloudquery/cloudquery/commit/55a60a95328e4b5db00a5689ce5da5aed46dcbe5))
- **deps:** Update module github.com/cloudquery/cq-provider-sdk to v0.9.3 ([#658](https://github.com/cloudquery/cloudquery/issues/658)) ([351cce5](https://github.com/cloudquery/cloudquery/commit/351cce50ecfa03d1be6dfd1d3fd7e268368a8aeb))
- Enable logging config through HCL ([#604](https://github.com/cloudquery/cloudquery/issues/604)) ([51bd06c](https://github.com/cloudquery/cloudquery/commit/51bd06c83f2a371b9e18969faf6edb1967b62e62))
- Encode json ([#641](https://github.com/cloudquery/cloudquery/issues/641)) ([1c04e45](https://github.com/cloudquery/cloudquery/commit/1c04e4515a9d865b92475200c9959253735ca9cd))
- panic on sync failure ([#676](https://github.com/cloudquery/cloudquery/issues/676)) ([27d574f](https://github.com/cloudquery/cloudquery/commit/27d574f6262417071c615675ec22b586317c50aa))
- **policy:** Add missing GitHub getter ([#613](https://github.com/cloudquery/cloudquery/issues/613)) ([e3fc361](https://github.com/cloudquery/cloudquery/commit/e3fc361c12139c58de14e42ab7ba89f2a967508a))
- **policy:** Use firebase instead of GitHub API to get latest version ([#618](https://github.com/cloudquery/cloudquery/issues/618)) ([455ed23](https://github.com/cloudquery/cloudquery/commit/455ed23ca3f0d075028385359a47436b8b05ead9))
- Sync support optional provider args ([#642](https://github.com/cloudquery/cloudquery/issues/642)) ([5eac023](https://github.com/cloudquery/cloudquery/commit/5eac02321222f6a50b95308274cc631402ab213a))
- Validate db version before proceeding ([#653](https://github.com/cloudquery/cloudquery/issues/653)) ([5af7f61](https://github.com/cloudquery/cloudquery/commit/5af7f615c580e94d319e2ad99b470ead9afd18f2))

### Miscellaneous Chores

- Release 0.23.0 ([#674](https://github.com/cloudquery/cloudquery/issues/674)) ([d4a2502](https://github.com/cloudquery/cloudquery/commit/d4a250288832b28104ae7e5497fbe6dc9a8f1231))

## [v0.19.0] - 2022-01-10

### Breaking Changes

- Policy command updated and spec changed [#369](https://github.com/cloudquery/cloudquery/pull/369)

### Fixed

- Fixed empty policy bug [#399](https://github.com/cloudquery/cloudquery/pull/399).
- Fixed lambda json conversion [#397](https://github.com/cloudquery/cloudquery/pull/397).
- Removed confusing error message [#391](https://github.com/cloudquery/cloudquery/pull/391).
- Respected absolute file path in policies [#395](https://github.com/cloudquery/cloudquery/pull/395).
- Fixed isLevel for logger [#385](https://github.com/cloudquery/cloudquery/pull/385).
- Fixed pathing for hub to use real source path [#394](https://github.com/cloudquery/cloudquery/pull/394).
- CreateDatabase: check for err in correct place [#389](https://github.com/cloudquery/cloudquery/pull/389).
- Prevented reporting of errors to sentry twice [#386](https://github.com/cloudquery/cloudquery/pull/386).

### :gear: Changed

- Removed stack traces from sentry [#387](https://github.com/cloudquery/cloudquery/pull/87).
- Sentry send stack trace only on panic [#390](https://github.com/cloudquery/cloudquery/pull/390).

## [v0.18.0]- 2022-01-03

### 🚀 Added

- On cancel show error [#371](https://github.com/cloudquery/cloudquery/pull/371)

### 💥 Breaking Changes

- Upgrade to sdk [v0.6.1](https://github.com/cloudquery/cq-provider-sdk/releases/tag/v0.6.1)

### :gear: Changed

- remove the need for json hcl2json convertor [#375](https://github.com/cloudquery/cloudquery/pull/375)
- removed gen config [#370](https://github.com/cloudquery/cloudquery/pull/370)

### :spider: Fixed

- Table upgrades with history mode enabled [#381](https://github.com/cloudquery/cloudquery/pull/381).

## [v0.17.4]- 2021-12-23

### 💥 Breaking Changes

- Removed old terraform deployment from core package, new deployment located [here](https://github.com/cloudquery/terraform-aws-cloudquery) [#357](https://github.com/cloudquery/cloudquery/pull/357).

### :rocket: Added

- Drift: Use correct ID for EMR clusters [#360](https://github.com/cloudquery/cloudquery/pull/360).
- Policy: added more logging to policy execution [#341](https://github.com/cloudquery/cloudquery/pull/341).
- Added hash of config to telemetry [#358](https://github.com/cloudquery/cloudquery/pull/359).

### :spider: Fixed

- Fixed Sentry issues [#347](https://github.com/cloudquery/cloudquery/pull/347).

### :gear: Changed

- Changed how we classify errors for sentry reducing errors sent, so only critical errors are report [#350](https://github.com/cloudquery/cloudquery/pull/350).
- Disable sentry module reporting [#351](https://github.com/cloudquery/cloudquery/pull/351).
- Made `source` attribute optional in CloudQuery config [#352](https://github.com/cloudquery/cloudquery/pull/352).
- Improved misleading help messaeg in cloudquery init [#359](https://github.com/cloudquery/cloudquery/pull/359).

## [v0.17.3]- 2021-12-16

### :spider: Fixed

- Report panics to Sentry [#347](https://github.com/cloudquery/cloudquery/pull/347).

## [v0.17.2] - 2021-12-16

### :spider: Fixed

- Panic on `cloudquery fetch`

## [v0.17.1] - 2021-12-15

### :rocket: Added

- Added [#210](https://github.com/cloudquery/cloudquery/issues/210) contribution [guide](https://github.com/cloudquery/cloudquery/blob/main/CONTRIBUTING.md) [#331](https://github.com/cloudquery/cloudquery/pull/331).
- Added new provider update available notification [#336](https://github.com/cloudquery/cloudquery/pull/336) fixes [#299](https://github.com/cloudquery/cloudquery/issues/299).
- Added notification if an update to CQ core is available [#338](https://github.com/cloudquery/cloudquery/pull/338).
- Added sentry for crash error reporting to improve stability [#342](https://github.com/cloudquery/cloudquery/pull/342).

### :gear: Changed

- Telemetry: collect hash of MAC + Hostname [#339](https://github.com/cloudquery/cloudquery/pull/339).

### :spider: Fixed

- Provider download routine added before to policy run command [#335](https://github.com/cloudquery/cloudquery/pull/335) fixes [#316](https://github.com/cloudquery/cloudquery/issues/316).
- Fixed [#303](https://github.com/cloudquery/cloudquery/issues/303) UUID output in policies [#332](https://github.com/cloudquery/cloudquery/pull/332).
- Fixed Telemetry error counting, changed `debug-telemetry` flag to only set open-telelmetry client to debug mode [#340](https://github.com/cloudquery/cloudquery/pull/340)

## [v0.17.0] - 2021-12-06

### 💥 Breaking Changes

- `policy run` flag `--subpath` has been removed to execute sub policy pass it as second argument i.e `policy run <policy_name> <subpath>`

### :rocket: Added

- Added `policy describe <policy_name>` subcommand, allowing to see all policies and sub-policies available and execution paths
- Added support for CloudQuery History **Alpha** for more info see [docs](https://docs.cloudquery.io/cli/history/overview)
- Exposed diagnostic counts on fetch for telemetry [#319](https://github.com/cloudquery/cloudquery/pull/319)

### :spider: Fixed

- Fixed resource fetch summary total fetched resources wouldn't sum correctly [#326](https://github.com/cloudquery/cloudquery/pull/326)
- Provider fetch failure cancels out other provider fetches [#325](https://github.com/cloudquery/cloudquery/pull/325)

### :gear: Changed

- Upgraded to SDK Version [v0.5.3](https://github.com/cloudquery/cq-provider-sdk/blob/main/CHANGELOG.md).
- Read persisted telemetry ID if exists [#313](https://github.com/cloudquery/cloudquery/pull/313)
- Cleanup init command [#320](https://github.com/cloudquery/cloudquery/pull/320)
- Improve logging for policy execution errors [#323](https://github.com/cloudquery/cloudquery/pull/323)
- Updated drift aws configuration for new version [#329](https://github.com/cloudquery/cloudquery/pull/329)

## [v0.16.2] - 2021-11-29

### :rocket: Added

- Added support for telemetry, to gain better insight on usage to improve features and tool performance. For additional info see [docs](https://docs.cloudquery.io/docs/cli/telemetry) [#280](https://github.com/cloudquery/cloudquery/pull/280).
- Added support for executing policy in policy [#302](https://github.com/cloudquery/cloudquery/issues/302)

### :spider: Fixed

- Fixed Policy Not Found unclear message [#306](https://github.com/cloudquery/cloudquery/issues/306)
- Fixed Logging Statements Output [#305](https://github.com/cloudquery/cloudquery/issues/305)

## [v0.16.1] - 2021-11-22

### :spider: Fixed

- Fix fetch failure on providers that don't support upgrade [#295](https://github.com/cloudquery/cloudquery/pull/295)

## [v0.16.0] - 2021-11-19

### :rocket: Added

- Added support for [Terraform Drift detection](https://www.cloudquery.io/blog/announcing-cloudquery-terraform-drift-detection).
- Allow regex patterns for drift configuration (both local files and s3 bucket + keys [#281](https://github.com/cloudquery/cloudquery/issues/281)
- Run provider upgrades before fetch [#283](https://github.com/cloudquery/cloudquery/pull/283)
- Support running policies from configuration [#269](https://github.com/cloudquery/cloudquery/pull/269)
- Added a changelog :rocket:

### :spider: Fixed

- Fixed Confusing Error when config.hcl doesn't exist [#277](https://github.com/cloudquery/cloudquery/issues/277)

## [0.15.11] - 2021-11-18

Base version at which changelog was introduced.
