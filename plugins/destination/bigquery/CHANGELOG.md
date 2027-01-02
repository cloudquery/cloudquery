# Changelog

## [4.10.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.10.0...plugins-destination-bigquery-v4.10.1) (2027-01-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.4 ([#23983](https://github.com/cloudquery/cloudquery/issues/23983)) ([4e38607](https://github.com/cloudquery/cloudquery/commit/4e38607af3ab59dd14676258f308b614bafe3b5a))

## [4.10.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.9.0...plugins-destination-bigquery-v4.10.0) (2026-12-29)


### Features

* Drop support for source plugins on protocol v1 and v2 (plugin-sdk v3 and older) ([#23705](https://github.com/cloudquery/cloudquery/issues/23705)) ([16e0c4d](https://github.com/cloudquery/cloudquery/commit/16e0c4d4e68843cdb3648dd281b7098b7a56e949))


### Bug Fixes

* Bind embeddings row IDs and validate table names in the BigQuery destination ([#23751](https://github.com/cloudquery/cloudquery/issues/23751)) ([1991f36](https://github.com/cloudquery/cloudquery/commit/1991f36ff7da080126ec6f866aa8602c4fb28e16))
* Create BigQuery embeddings tables when `time_partitioning` is set ([#23966](https://github.com/cloudquery/cloudquery/issues/23966)) ([9f3d887](https://github.com/cloudquery/cloudquery/commit/9f3d8879a051d5d77ac2991d560e37c3f4331356))
* **deps:** Update github.com/cloudquery/jsonschema digest to 3835a01 ([#23803](https://github.com/cloudquery/cloudquery/issues/23803)) ([f338333](https://github.com/cloudquery/cloudquery/commit/f338333cd47ca7384020827c3f91fbbdf7ff1ba8))
* **deps:** Update go module directive to v1.27.4 ([#23892](https://github.com/cloudquery/cloudquery/issues/23892)) ([cdd644f](https://github.com/cloudquery/cloudquery/commit/cdd644f132b06112819ac568913607bc1c779011))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.0 ([#23663](https://github.com/cloudquery/cloudquery/issues/23663)) ([e8905c3](https://github.com/cloudquery/cloudquery/commit/e8905c3e936477b4bfe3c1fa3977ac3513966c7f))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.1 ([#23732](https://github.com/cloudquery/cloudquery/issues/23732)) ([6b8f535](https://github.com/cloudquery/cloudquery/commit/6b8f535d6988b4158c57c9094e6f6d1bc76519fd))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.2 ([#23769](https://github.com/cloudquery/cloudquery/issues/23769)) ([922a887](https://github.com/cloudquery/cloudquery/commit/922a887813f3b01fb1d9ad95852f9945ffa57c58))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.3 ([#23812](https://github.com/cloudquery/cloudquery/issues/23812)) ([ee94522](https://github.com/cloudquery/cloudquery/commit/ee94522854280a7197986d7a2e84819bf537cf32))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.4 ([#23894](https://github.com/cloudquery/cloudquery/issues/23894)) ([933e32c](https://github.com/cloudquery/cloudquery/commit/933e32c0ad607d080a40f4771ba596021b0d07e7))
* **deps:** Update module cloud.google.com/go/bigquery to v1.86.5 ([#23931](https://github.com/cloudquery/cloudquery/issues/23931)) ([03671a0](https://github.com/cloudquery/cloudquery/commit/03671a0b63397bb0a4d0be98d8e41c6c1d195e51))
* **deps:** Update module cloud.google.com/go/bigquery to v1.87.0 ([#23958](https://github.com/cloudquery/cloudquery/issues/23958)) ([2d03d53](https://github.com/cloudquery/cloudquery/commit/2d03d53caa310f38eec15e6d7d185c130ec769da))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.9.0 ([#23789](https://github.com/cloudquery/cloudquery/issues/23789)) ([49c5dd6](https://github.com/cloudquery/cloudquery/commit/49c5dd6bb80af2cbb871025038e564387e2c5411))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.1 ([#23725](https://github.com/cloudquery/cloudquery/issues/23725)) ([c90bb25](https://github.com/cloudquery/cloudquery/commit/c90bb25d6f4147365685e80c27a3699488174a6b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.2 ([#23798](https://github.com/cloudquery/cloudquery/issues/23798)) ([190260b](https://github.com/cloudquery/cloudquery/commit/190260bb1916dc79a70ec1f31d349ce7027f223c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.100.3 ([#23913](https://github.com/cloudquery/cloudquery/issues/23913)) ([28af077](https://github.com/cloudquery/cloudquery/commit/28af077c03e47a776562c90876390deac2f5b56e))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.1 ([#23622](https://github.com/cloudquery/cloudquery/issues/23622)) ([2427faa](https://github.com/cloudquery/cloudquery/commit/2427faa717b7c5bc291e205de401d5f04dfc68d1))
* **deps:** Update module github.com/goccy/go-json to v0.11.2 ([#23692](https://github.com/cloudquery/cloudquery/issues/23692)) ([749ef68](https://github.com/cloudquery/cloudquery/commit/749ef68bef47d20e68cdfb852558f4f813e0aa1d))
* **deps:** Update module golang.org/x/sync to v0.24.0 ([#23600](https://github.com/cloudquery/cloudquery/issues/23600)) ([b87ce6e](https://github.com/cloudquery/cloudquery/commit/b87ce6ec86c2fcb5a4f58f07241516b6bd29afff))
* **deps:** Update module google.golang.org/api to v0.304.0 ([#23617](https://github.com/cloudquery/cloudquery/issues/23617)) ([b33cc53](https://github.com/cloudquery/cloudquery/commit/b33cc532187bfe642156cdb0903c65eeb03ec558))
* **deps:** Update module google.golang.org/api to v0.308.0 ([#23665](https://github.com/cloudquery/cloudquery/issues/23665)) ([ade5fad](https://github.com/cloudquery/cloudquery/commit/ade5fadd31e8dc727a415b34ea07a9a6406f75a4))
* **deps:** Update module google.golang.org/api to v0.310.0 ([#23734](https://github.com/cloudquery/cloudquery/issues/23734)) ([e4a1d37](https://github.com/cloudquery/cloudquery/commit/e4a1d37b44dec564a437fc5bee35b829f191325f))
* **deps:** Update module google.golang.org/api to v0.311.0 ([#23771](https://github.com/cloudquery/cloudquery/issues/23771)) ([71fe7c1](https://github.com/cloudquery/cloudquery/commit/71fe7c157c0889662270959c39f8eb9024413252))
* **deps:** Update module google.golang.org/api to v0.315.0 ([#23786](https://github.com/cloudquery/cloudquery/issues/23786)) ([104579e](https://github.com/cloudquery/cloudquery/commit/104579e80b0a620c83def8f3f88626c713773c2a))
* **deps:** Update module google.golang.org/api to v0.316.0 ([#23815](https://github.com/cloudquery/cloudquery/issues/23815)) ([9228d94](https://github.com/cloudquery/cloudquery/commit/9228d943159489df8103827b27cee87e235a1a2a))
* **deps:** Update module google.golang.org/api to v0.317.0 ([#23897](https://github.com/cloudquery/cloudquery/issues/23897)) ([73a9798](https://github.com/cloudquery/cloudquery/commit/73a97980e2d173292e0631b3d621bf164e18d9cc))
* **deps:** Update module google.golang.org/api to v0.318.0 ([#23934](https://github.com/cloudquery/cloudquery/issues/23934)) ([f90f2c4](https://github.com/cloudquery/cloudquery/commit/f90f2c4700bfa10c307df922ed7131edaf31b431))
* **deps:** Update module google.golang.org/api to v0.319.0 ([#23960](https://github.com/cloudquery/cloudquery/issues/23960)) ([b3f7227](https://github.com/cloudquery/cloudquery/commit/b3f7227295a9e19516af4f62b9cd17dd2ae12edd))
* Prevent BigQuery write failures when `text_embeddings` is set ([#23963](https://github.com/cloudquery/cloudquery/issues/23963)) ([229492a](https://github.com/cloudquery/cloudquery/commit/229492ad459a34d67d0dc27aef95947aa03fd1be))
* Prevent duplicate rows when a BigQuery insert is retried ([#23950](https://github.com/cloudquery/cloudquery/issues/23950)) ([3f9f8b1](https://github.com/cloudquery/cloudquery/commit/3f9f8b10d1753122fd63bdeef9090877b9beb29b))

## [4.9.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.8.0...plugins-destination-bigquery-v4.9.0) (2026-10-21)


### Features

* Support flushing writes for state checkpoints ([#23564](https://github.com/cloudquery/cloudquery/issues/23564)) ([46825f9](https://github.com/cloudquery/cloudquery/commit/46825f956639a8b5c7626f4dad55acecd75566ff))


### Bug Fixes

* **deps:** Update go module directive to v1.27.3 ([#23580](https://github.com/cloudquery/cloudquery/issues/23580)) ([9d1c1b3](https://github.com/cloudquery/cloudquery/commit/9d1c1b37650263b7081296a5a5a0a77fbf8abf93))
* **deps:** Update module cloud.google.com/go/bigquery to v1.85.0 ([#23526](https://github.com/cloudquery/cloudquery/issues/23526)) ([ba46510](https://github.com/cloudquery/cloudquery/commit/ba4651039c98b08a8bf861ab414ed1f85c7d1671))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.99.0 ([#23567](https://github.com/cloudquery/cloudquery/issues/23567)) ([e42450d](https://github.com/cloudquery/cloudquery/commit/e42450d1d35ee7d5c15af590ee7189088a2bb0e7))
* **deps:** Update module google.golang.org/api to v0.300.0 ([#23528](https://github.com/cloudquery/cloudquery/issues/23528)) ([ea6cf01](https://github.com/cloudquery/cloudquery/commit/ea6cf01fc298da327d0cb2a8bf9ec3fa97c0b5c3))
* **deps:** Update module google.golang.org/api to v0.301.0 ([#23558](https://github.com/cloudquery/cloudquery/issues/23558)) ([b2f999e](https://github.com/cloudquery/cloudquery/commit/b2f999eb05d793ac34d315fdbe2c213ff03f20f1))

## [4.8.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.11...plugins-destination-bigquery-v4.8.0) (2026-10-08)


### Features

* Assess BigQuery schema impact without a database connection ([#23480](https://github.com/cloudquery/cloudquery/issues/23480)) ([81706bc](https://github.com/cloudquery/cloudquery/commit/81706bc247367c4f0d5a7eb2b9f0933dbb1c77d1))


### Bug Fixes

* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23069](https://github.com/cloudquery/cloudquery/issues/23069)) ([4f3b70b](https://github.com/cloudquery/cloudquery/commit/4f3b70b3324698820baf74f4f7060762699e8fa3))
* **deps:** Update dependency pytest to v9.0.3 [SECURITY] ([#23114](https://github.com/cloudquery/cloudquery/issues/23114)) ([75a37bb](https://github.com/cloudquery/cloudquery/commit/75a37bb413b200f39e8f58a638b84996ecc57092))
* **deps:** Update go module directive to v1.26.5 ([#23182](https://github.com/cloudquery/cloudquery/issues/23182)) ([e8bc921](https://github.com/cloudquery/cloudquery/commit/e8bc9211beeec85bf5e76ab673968377a74f0cab))
* **deps:** Update go module directive to v1.26.6 ([#23344](https://github.com/cloudquery/cloudquery/issues/23344)) ([bfc2d40](https://github.com/cloudquery/cloudquery/commit/bfc2d406c5a6806479ca5b2313977324bdcd7c70))
* **deps:** Update go module directive to v1.27.1 ([#23402](https://github.com/cloudquery/cloudquery/issues/23402)) ([9e24c06](https://github.com/cloudquery/cloudquery/commit/9e24c066c451a1e3ae0576a45c9447e938909e19))
* **deps:** Update module cloud.google.com/go/bigquery to v1.78.0 ([#23124](https://github.com/cloudquery/cloudquery/issues/23124)) ([9b7c436](https://github.com/cloudquery/cloudquery/commit/9b7c4363e3c6789d6524f479c729a6b1e9687abd))
* **deps:** Update module cloud.google.com/go/bigquery to v1.79.0 ([#23134](https://github.com/cloudquery/cloudquery/issues/23134)) ([d7355fe](https://github.com/cloudquery/cloudquery/commit/d7355fe1ccd4f7f8f2bce6051484913ced5b2200))
* **deps:** Update module cloud.google.com/go/bigquery to v1.79.1 ([#23253](https://github.com/cloudquery/cloudquery/issues/23253)) ([19e46ae](https://github.com/cloudquery/cloudquery/commit/19e46ae578794bb6e96693c7cc9451ed073656fc))
* **deps:** Update module cloud.google.com/go/bigquery to v1.80.0 ([#23271](https://github.com/cloudquery/cloudquery/issues/23271)) ([ba6c986](https://github.com/cloudquery/cloudquery/commit/ba6c986559da9e1524e6f3c65f2b764ac22fdfd7))
* **deps:** Update module cloud.google.com/go/bigquery to v1.81.0 ([#23289](https://github.com/cloudquery/cloudquery/issues/23289)) ([4a3c499](https://github.com/cloudquery/cloudquery/commit/4a3c499a58cf29c26e731d8afa6999dd45a099b6))
* **deps:** Update module cloud.google.com/go/bigquery to v1.82.0 ([#23352](https://github.com/cloudquery/cloudquery/issues/23352)) ([5bcc200](https://github.com/cloudquery/cloudquery/commit/5bcc20091b057a3c9edaefe9b9bf0e3f1c42cfb2))
* **deps:** Update module cloud.google.com/go/bigquery to v1.84.0 ([#23403](https://github.com/cloudquery/cloudquery/issues/23403)) ([724d509](https://github.com/cloudquery/cloudquery/commit/724d50993087a4cc452e3bfe2ef1a743923ce230))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.7.0 ([#23163](https://github.com/cloudquery/cloudquery/issues/23163)) ([7df4831](https://github.com/cloudquery/cloudquery/commit/7df4831f6f83607541b187dd2bb40ad366465897))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.8.0 ([#23409](https://github.com/cloudquery/cloudquery/issues/23409)) ([825ffd6](https://github.com/cloudquery/cloudquery/commit/825ffd66b700680e65d8119853b2b70072187ee7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.2 ([#23277](https://github.com/cloudquery/cloudquery/issues/23277)) ([d15a83d](https://github.com/cloudquery/cloudquery/commit/d15a83ddc3c2e8af081afa2745f1a54a9cec62ab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.3 ([#23330](https://github.com/cloudquery/cloudquery/issues/23330)) ([2502476](https://github.com/cloudquery/cloudquery/commit/2502476eb0933484ce7acb933b3b3c31b2ad4dea))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.4 ([#23389](https://github.com/cloudquery/cloudquery/issues/23389)) ([c7dc863](https://github.com/cloudquery/cloudquery/commit/c7dc86388bdc63e5eb663fdd36d70e8f99226d0d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.96.6 ([#23414](https://github.com/cloudquery/cloudquery/issues/23414)) ([21c5ffe](https://github.com/cloudquery/cloudquery/commit/21c5ffe0dc57ed3bb7edd97026622b3068a151b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.97.0 ([#23485](https://github.com/cloudquery/cloudquery/issues/23485)) ([8684fe0](https://github.com/cloudquery/cloudquery/commit/8684fe076608257d1870ab12a0881f4998e6a7c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.98.0 ([#23486](https://github.com/cloudquery/cloudquery/issues/23486)) ([0787ffa](https://github.com/cloudquery/cloudquery/commit/0787ffa4957b19d8291212dc97ac4f1e8de8251b))
* **deps:** Update module golang.org/x/sync to v0.23.0 ([#23448](https://github.com/cloudquery/cloudquery/issues/23448)) ([0f19774](https://github.com/cloudquery/cloudquery/commit/0f19774bbeebc91802de5990f90d139d50be702f))
* **deps:** Update module google.golang.org/api to v0.287.0 ([#23108](https://github.com/cloudquery/cloudquery/issues/23108)) ([3821a45](https://github.com/cloudquery/cloudquery/commit/3821a45bdfbfc1ec88c81327cb620ca63f62ab76))
* **deps:** Update module google.golang.org/api to v0.288.0 ([#23125](https://github.com/cloudquery/cloudquery/issues/23125)) ([b0e1617](https://github.com/cloudquery/cloudquery/commit/b0e1617c83a9e4303d8651097f3d400cf6d113e9))
* **deps:** Update module google.golang.org/api to v0.289.0 ([#23135](https://github.com/cloudquery/cloudquery/issues/23135)) ([26bd914](https://github.com/cloudquery/cloudquery/commit/26bd914f81f64cbfe622e0b2770b73c5139fcaa7))
* **deps:** Update module google.golang.org/api to v0.290.0 ([#23214](https://github.com/cloudquery/cloudquery/issues/23214)) ([4a21a8f](https://github.com/cloudquery/cloudquery/commit/4a21a8f7ac5ebe53af060fb7a9aeb997a89a14ae))
* **deps:** Update module google.golang.org/api to v0.291.0 ([#23232](https://github.com/cloudquery/cloudquery/issues/23232)) ([f6b3cf6](https://github.com/cloudquery/cloudquery/commit/f6b3cf6eb6725b6665742326dcbb49228eaf5c05))
* **deps:** Update module google.golang.org/api to v0.292.0 ([#23254](https://github.com/cloudquery/cloudquery/issues/23254)) ([800db63](https://github.com/cloudquery/cloudquery/commit/800db638f14b51c93d1a070479f4439bb6e7806e))
* **deps:** Update module google.golang.org/api to v0.293.0 ([#23272](https://github.com/cloudquery/cloudquery/issues/23272)) ([1764c7d](https://github.com/cloudquery/cloudquery/commit/1764c7dbdf5e01cc38a649fea1603fad3b9b200c))
* **deps:** Update module google.golang.org/api to v0.295.0 ([#23354](https://github.com/cloudquery/cloudquery/issues/23354)) ([fc033b8](https://github.com/cloudquery/cloudquery/commit/fc033b891cb0c002b8c574aa34b4a0bc1f2aac5c))
* **deps:** Update module google.golang.org/api to v0.298.0 ([#23405](https://github.com/cloudquery/cloudquery/issues/23405)) ([b844870](https://github.com/cloudquery/cloudquery/commit/b8448704e547ccb2d1efed9ac6a95424a59bca41))
* **deps:** Update module google.golang.org/grpc to v1.82.1 [SECURITY] ([#23137](https://github.com/cloudquery/cloudquery/issues/23137)) ([1756b01](https://github.com/cloudquery/cloudquery/commit/1756b013da6bc72da4018eaadd8688a9ffc82a6a))

## [4.7.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.10...plugins-destination-bigquery-v4.7.11) (2026-07-10)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 45e7e20 ([#23047](https://github.com/cloudquery/cloudquery/issues/23047)) ([0eebce9](https://github.com/cloudquery/cloudquery/commit/0eebce9592d70f52dbb8daaf73ba4c4d71a02906))
* **deps:** Update go module directive to v1.26.4 ([#22996](https://github.com/cloudquery/cloudquery/issues/22996)) ([4c6a6b1](https://github.com/cloudquery/cloudquery/commit/4c6a6b19b9c85ea3f69276a77b9213d76bf744c5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.3 ([#22946](https://github.com/cloudquery/cloudquery/issues/22946)) ([b9aac1f](https://github.com/cloudquery/cloudquery/commit/b9aac1f3ab9eb846bb165aa2978be314ee6b8eaf))
* **deps:** Update module golang.org/x/net to v0.56.0 ([#23033](https://github.com/cloudquery/cloudquery/issues/23033)) ([43c367a](https://github.com/cloudquery/cloudquery/commit/43c367a645b5e26781b06039a0780cffb40bb2cd))
* **deps:** Update module google.golang.org/api to v0.282.0 ([#22929](https://github.com/cloudquery/cloudquery/issues/22929)) ([6e5ca19](https://github.com/cloudquery/cloudquery/commit/6e5ca1916af6cd86f7a2ea3c530fe3964ee759bd))
* **deps:** Update module google.golang.org/api to v0.283.0 ([#22954](https://github.com/cloudquery/cloudquery/issues/22954)) ([8d9fe6a](https://github.com/cloudquery/cloudquery/commit/8d9fe6a6330f85a4c4e7da5da4af8e3a5160bb1d))
* **deps:** Update module google.golang.org/api to v0.284.0 ([#22984](https://github.com/cloudquery/cloudquery/issues/22984)) ([119a7be](https://github.com/cloudquery/cloudquery/commit/119a7bebd9cb7cc2464460ad35dc05de8591bd20))
* **deps:** Update module google.golang.org/api to v0.285.0 ([#22998](https://github.com/cloudquery/cloudquery/issues/22998)) ([8eb7830](https://github.com/cloudquery/cloudquery/commit/8eb783066942a4b05f9b49bd82a2368172206418))
* **deps:** Update module google.golang.org/api to v0.286.0 ([#23052](https://github.com/cloudquery/cloudquery/issues/23052)) ([249c655](https://github.com/cloudquery/cloudquery/commit/249c655f75f254a99f4dd997ae0bef8210ae05f1))

## [4.7.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.9...plugins-destination-bigquery-v4.7.10) (2026-06-02)


### Bug Fixes

* **deps:** Update go module directive to v1.26.3 ([#22869](https://github.com/cloudquery/cloudquery/issues/22869)) ([ce8d270](https://github.com/cloudquery/cloudquery/commit/ce8d270429e6503b849910035b761effcdbe62ab))
* **deps:** Update module cloud.google.com/go/bigquery to v1.77.0 ([#22826](https://github.com/cloudquery/cloudquery/issues/22826)) ([663f591](https://github.com/cloudquery/cloudquery/commit/663f59156688607715a964082801a354e1120325))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.2 ([#22836](https://github.com/cloudquery/cloudquery/issues/22836)) ([86c88b9](https://github.com/cloudquery/cloudquery/commit/86c88b9ce6a26cc85e4503c7507c24c5b22581e3))
* **deps:** Update module google.golang.org/api to v0.278.0 ([#22827](https://github.com/cloudquery/cloudquery/issues/22827)) ([b25623e](https://github.com/cloudquery/cloudquery/commit/b25623ee9ae8aa8fc8686a7e18c6c7df25d04ec2))
* **deps:** Update module google.golang.org/api to v0.279.0 ([#22865](https://github.com/cloudquery/cloudquery/issues/22865)) ([8e00245](https://github.com/cloudquery/cloudquery/commit/8e0024555e862fa7c776d108a4f75c96e334a451))
* **deps:** Update module google.golang.org/api to v0.280.0 ([#22873](https://github.com/cloudquery/cloudquery/issues/22873)) ([f1d5883](https://github.com/cloudquery/cloudquery/commit/f1d588341d8ecd874d49756572d6a01b9aac87a7))

## [4.7.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.8...plugins-destination-bigquery-v4.7.9) (2026-05-12)


### Bug Fixes

* **deps:** Update dependency go to v1.26.2 ([#22805](https://github.com/cloudquery/cloudquery/issues/22805)) ([59aeaf3](https://github.com/cloudquery/cloudquery/commit/59aeaf3355ed1b82e8675944d6ea3d48d5f80a39))
* **deps:** Update module cloud.google.com/go/bigquery to v1.76.0 ([#22588](https://github.com/cloudquery/cloudquery/issues/22588)) ([dfadbea](https://github.com/cloudquery/cloudquery/commit/dfadbea0a0f373656090feb5ffb89975a462bebd))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.6.0 ([#22806](https://github.com/cloudquery/cloudquery/issues/22806)) ([2a7e7d2](https://github.com/cloudquery/cloudquery/commit/2a7e7d21a005267915db763397c1e415e37405da))
* **deps:** Update module github.com/invopop/jsonschema to v0.14.0 ([#22783](https://github.com/cloudquery/cloudquery/issues/22783)) ([94db95e](https://github.com/cloudquery/cloudquery/commit/94db95e486029b1521d087450fb918423fbedc04))
* **deps:** Update module github.com/rs/zerolog to v1.35.1 ([#22784](https://github.com/cloudquery/cloudquery/issues/22784)) ([7aa1d85](https://github.com/cloudquery/cloudquery/commit/7aa1d854e61a499efb5b6f181524719b60309905))
* **deps:** Update module golang.org/x/term to v0.42.0 ([#22786](https://github.com/cloudquery/cloudquery/issues/22786)) ([b4a7483](https://github.com/cloudquery/cloudquery/commit/b4a7483737409bc227704cbe49f9cfe515e89a5d))
* **deps:** Update module google.golang.org/api to v0.275.0 ([#22590](https://github.com/cloudquery/cloudquery/issues/22590)) ([0e4cedc](https://github.com/cloudquery/cloudquery/commit/0e4cedc995e977a7dded30b2abeaf916c95abb90))
* **deps:** Update module google.golang.org/api to v0.276.0 ([#22716](https://github.com/cloudquery/cloudquery/issues/22716)) ([1bede53](https://github.com/cloudquery/cloudquery/commit/1bede53bb70211571530da9b29085e9486d8ec41))
* **deps:** Update module google.golang.org/api to v0.277.0 ([#22815](https://github.com/cloudquery/cloudquery/issues/22815)) ([a39c492](https://github.com/cloudquery/cloudquery/commit/a39c492216305556a008efc81d88ab001615fa13))

## [4.7.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.7...plugins-destination-bigquery-v4.7.8) (2026-04-15)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.75.0 ([#22523](https://github.com/cloudquery/cloudquery/issues/22523)) ([477d7d8](https://github.com/cloudquery/cloudquery/commit/477d7d8990008a7e2cda319539ca24cd6aa44f86))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp to v0.19.0 [SECURITY] ([#22495](https://github.com/cloudquery/cloudquery/issues/22495)) ([c0a38fd](https://github.com/cloudquery/cloudquery/commit/c0a38fdaddfedba15ff33805985321273f5c7a48))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp to v1.43.0 [SECURITY] ([#22496](https://github.com/cloudquery/cloudquery/issues/22496)) ([1cf6439](https://github.com/cloudquery/cloudquery/commit/1cf6439317babce658328a996e995a7fc4e6644b))
* **deps:** Update module go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp to v1.43.0 [SECURITY] ([#22497](https://github.com/cloudquery/cloudquery/issues/22497)) ([122ba44](https://github.com/cloudquery/cloudquery/commit/122ba442592fbb0437217eeee9203284ce0a8017))
* **deps:** Update module google.golang.org/api to v0.273.0 ([#22476](https://github.com/cloudquery/cloudquery/issues/22476)) ([826e24f](https://github.com/cloudquery/cloudquery/commit/826e24f58f81f4fe19c2cee00d670461a372eab6))
* **deps:** Update module google.golang.org/api to v0.274.0 ([#22524](https://github.com/cloudquery/cloudquery/issues/22524)) ([f5067c6](https://github.com/cloudquery/cloudquery/commit/f5067c6249c0f01bbd1465cbc4da0261e380f2e9))

## [4.7.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.6...plugins-destination-bigquery-v4.7.7) (2026-04-03)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 8dfb902 ([#22368](https://github.com/cloudquery/cloudquery/issues/22368)) ([10faff2](https://github.com/cloudquery/cloudquery/commit/10faff23b1972ef5d1bdf32063db2aeecdca23f8))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.1 ([#22402](https://github.com/cloudquery/cloudquery/issues/22402)) ([c2c84bf](https://github.com/cloudquery/cloudquery/commit/c2c84bf779932b4ff556303a2378ddbbdd3bc4f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.1 ([#22461](https://github.com/cloudquery/cloudquery/issues/22461)) ([86d7bb6](https://github.com/cloudquery/cloudquery/commit/86d7bb6510172cd6d7c6ce78a1a468339465c307))
* **deps:** Update module google.golang.org/api to v0.272.0 ([#22398](https://github.com/cloudquery/cloudquery/issues/22398)) ([7772652](https://github.com/cloudquery/cloudquery/commit/777265203d918b53b976caceeb4f3a83682f14fa))

## [4.7.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.5...plugins-destination-bigquery-v4.7.6) (2026-03-27)


### Bug Fixes

* **deps:** Update module github.com/buger/jsonparser to v1.1.2 [SECURITY] ([#22325](https://github.com/cloudquery/cloudquery/issues/22325)) ([816b4a0](https://github.com/cloudquery/cloudquery/commit/816b4a0b3b5ddc39e7f21f34f66059863906d9d9))
* **deps:** Update module github.com/cloudquery/codegen to v0.4.0 ([#22347](https://github.com/cloudquery/cloudquery/issues/22347)) ([782290d](https://github.com/cloudquery/cloudquery/commit/782290dbfc1f9a24f6a5ef805d770db5124e00a1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.6 ([#22318](https://github.com/cloudquery/cloudquery/issues/22318)) ([ddde2f0](https://github.com/cloudquery/cloudquery/commit/ddde2f052123ca5561f0e67ea77c14d5bff53cef))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.7 ([#22338](https://github.com/cloudquery/cloudquery/issues/22338)) ([5d71062](https://github.com/cloudquery/cloudquery/commit/5d71062b1d6c2b7cbce4539beedbbbc6c5361819))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.95.0 ([#22354](https://github.com/cloudquery/cloudquery/issues/22354)) ([35ed376](https://github.com/cloudquery/cloudquery/commit/35ed3768dfc3691f22b21ab863ecd7f1f96665b5))
* **deps:** Update module google.golang.org/api to v0.271.0 ([#22333](https://github.com/cloudquery/cloudquery/issues/22333)) ([07d7e45](https://github.com/cloudquery/cloudquery/commit/07d7e452bea1e4d8ea63aca5fe260a2180ad995e))
* **deps:** Update module google.golang.org/grpc to v1.79.3 [SECURITY] ([#22252](https://github.com/cloudquery/cloudquery/issues/22252)) ([d790f92](https://github.com/cloudquery/cloudquery/commit/d790f92bb9c0c1762624681739c4932cb2e1decc))

## [4.7.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.4...plugins-destination-bigquery-v4.7.5) (2026-03-16)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.74.0 ([#22187](https://github.com/cloudquery/cloudquery/issues/22187)) ([de58d88](https://github.com/cloudquery/cloudquery/commit/de58d8861a85f1ce16ece42f184775b92b98a6b7))
* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.2 ([#22195](https://github.com/cloudquery/cloudquery/issues/22195)) ([6a70686](https://github.com/cloudquery/cloudquery/commit/6a70686dff5903bc0f37b8695ddc6c9f7e3339d0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.4 ([#22219](https://github.com/cloudquery/cloudquery/issues/22219)) ([f3899b3](https://github.com/cloudquery/cloudquery/commit/f3899b3c4e525fc6302db9a995e25979b219cc29))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.5 ([#22222](https://github.com/cloudquery/cloudquery/issues/22222)) ([96f95cd](https://github.com/cloudquery/cloudquery/commit/96f95cdede05015fb1ed266034f02be1409395f3))
* **deps:** Update module google.golang.org/api to v0.269.0 ([#22188](https://github.com/cloudquery/cloudquery/issues/22188)) ([42e836e](https://github.com/cloudquery/cloudquery/commit/42e836ec313611624028fb76f1261540f513ce40))

## [4.7.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.3...plugins-destination-bigquery-v4.7.4) (2026-03-06)


### Bug Fixes

* **deps:** Update module go.opentelemetry.io/otel/sdk to v1.40.0 [SECURITY] ([#22099](https://github.com/cloudquery/cloudquery/issues/22099)) ([605e22f](https://github.com/cloudquery/cloudquery/commit/605e22ffbdda5a416899e307a3fb348864d2538f))
* **deps:** Update module google.golang.org/api to v0.267.0 ([#22091](https://github.com/cloudquery/cloudquery/issues/22091)) ([dd132f4](https://github.com/cloudquery/cloudquery/commit/dd132f44eec43ca9ff6915775056369114fae331))

## [4.7.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.2...plugins-destination-bigquery-v4.7.3) (2026-02-27)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.73.1 ([#22028](https://github.com/cloudquery/cloudquery/issues/22028)) ([9e6a50c](https://github.com/cloudquery/cloudquery/commit/9e6a50cd7273ab9ebb56457cc80ccaf93b3318c0))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.37 ([#22036](https://github.com/cloudquery/cloudquery/issues/22036)) ([060bf34](https://github.com/cloudquery/cloudquery/commit/060bf34cb8f15f277d306eea012d5a4d938fb350))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.3 ([#22073](https://github.com/cloudquery/cloudquery/issues/22073)) ([5e82838](https://github.com/cloudquery/cloudquery/commit/5e82838e24b7eb17d437d14c56b2c7b34a1d8d2f))
* **deps:** Update module google.golang.org/api to v0.265.0 ([#22030](https://github.com/cloudquery/cloudquery/issues/22030)) ([4fc956c](https://github.com/cloudquery/cloudquery/commit/4fc956c6e5d5b2b4a0368a63b56cff3a16d49a31))
* **deps:** Update module google.golang.org/api to v0.266.0 ([#22067](https://github.com/cloudquery/cloudquery/issues/22067)) ([e7cf2f2](https://github.com/cloudquery/cloudquery/commit/e7cf2f2087eec7fcb95d67a47b62b200a9563ea0))

## [4.7.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.1...plugins-destination-bigquery-v4.7.2) (2026-02-12)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.5.1 ([#21993](https://github.com/cloudquery/cloudquery/issues/21993)) ([33229b7](https://github.com/cloudquery/cloudquery/commit/33229b7ba1989ba9781aed5b350d3f7f7763628a))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.36 ([#22012](https://github.com/cloudquery/cloudquery/issues/22012)) ([d69d54f](https://github.com/cloudquery/cloudquery/commit/d69d54f29082a637b190f1368f4c910e9530f030))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.1 ([#22011](https://github.com/cloudquery/cloudquery/issues/22011)) ([eae949e](https://github.com/cloudquery/cloudquery/commit/eae949e5351053bbcb4f09e8f1dccd58d4a9016b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.2 ([#22016](https://github.com/cloudquery/cloudquery/issues/22016)) ([1b5c4b1](https://github.com/cloudquery/cloudquery/commit/1b5c4b1385b3bc693c88f9700ecf49c66fa18ca8))
* **deps:** Update module google.golang.org/api to v0.262.0 ([#21876](https://github.com/cloudquery/cloudquery/issues/21876)) ([49876f7](https://github.com/cloudquery/cloudquery/commit/49876f76f8591e1439042169fb365a2965bfeef3))
* **deps:** Update module google.golang.org/api to v0.264.0 ([#22019](https://github.com/cloudquery/cloudquery/issues/22019)) ([684d31f](https://github.com/cloudquery/cloudquery/commit/684d31f86893541bedae79d62842e117721bb3dc))

## [4.7.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.7.0...plugins-destination-bigquery-v4.7.1) (2026-01-30)


### Bug Fixes

* **deps:** Update module google.golang.org/api to v0.259.0 ([#21852](https://github.com/cloudquery/cloudquery/issues/21852)) ([274d71b](https://github.com/cloudquery/cloudquery/commit/274d71b61f7c34e160c18f3c9d5f9bd68a79b54a))
* **deps:** Update module google.golang.org/api to v0.260.0 ([#21866](https://github.com/cloudquery/cloudquery/issues/21866)) ([8af8b40](https://github.com/cloudquery/cloudquery/commit/8af8b408f3e00e494379bde3539d7ccaf4c11d05))

## [4.7.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.6.4...plugins-destination-bigquery-v4.7.0) (2026-01-15)


### Features

* Bring back Sentry DSNs for existing projects ([#21808](https://github.com/cloudquery/cloudquery/issues/21808)) ([a3b5aeb](https://github.com/cloudquery/cloudquery/commit/a3b5aebc5c7fb8f1253f196d3a8f4fb23b237aae))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.94.0 ([#21811](https://github.com/cloudquery/cloudquery/issues/21811)) ([c22bc0a](https://github.com/cloudquery/cloudquery/commit/c22bc0a15bd69428eaed263a4de467a0d601b749))

## [4.6.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.6.3...plugins-destination-bigquery-v4.6.4) (2026-01-08)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.34 ([#21776](https://github.com/cloudquery/cloudquery/issues/21776)) ([44fad18](https://github.com/cloudquery/cloudquery/commit/44fad18d228cb61dc9a9311143abdb71d34f2c79))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.35 ([#21798](https://github.com/cloudquery/cloudquery/issues/21798)) ([451444f](https://github.com/cloudquery/cloudquery/commit/451444fee39e1ac7991e3be8cce41dac34754571))
* **deps:** Update module google.golang.org/api to v0.258.0 ([#21755](https://github.com/cloudquery/cloudquery/issues/21755)) ([de34e84](https://github.com/cloudquery/cloudquery/commit/de34e842ffd3c09e5fee27bd7d1e99ab48f99b8c))

## [4.6.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.6.2...plugins-destination-bigquery-v4.6.3) (2025-12-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.1 ([#21682](https://github.com/cloudquery/cloudquery/issues/21682)) ([8a7596b](https://github.com/cloudquery/cloudquery/commit/8a7596bd5a15e4b79bdb26f385be9eaeafdae108))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.0 ([#21710](https://github.com/cloudquery/cloudquery/issues/21710)) ([f0f2c5b](https://github.com/cloudquery/cloudquery/commit/f0f2c5b5de8f3d3a5cb6a049f0035f17e9d7bbb6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.93.1 ([#21725](https://github.com/cloudquery/cloudquery/issues/21725)) ([aa46079](https://github.com/cloudquery/cloudquery/commit/aa460797637559c010152c639d2d4363caf3491d))
* **deps:** Update module golang.org/x/crypto to v0.45.0 [SECURITY] ([#21647](https://github.com/cloudquery/cloudquery/issues/21647)) ([d3f1ff8](https://github.com/cloudquery/cloudquery/commit/d3f1ff8759f26cf5762e51cbd661c70ec9ca2eb4))
* **deps:** Update module google.golang.org/api to v0.256.0 ([#21667](https://github.com/cloudquery/cloudquery/issues/21667)) ([040c4b6](https://github.com/cloudquery/cloudquery/commit/040c4b631324a197005ee65066bacccae4a7115e))
* **deps:** Update module google.golang.org/api to v0.257.0 ([#21721](https://github.com/cloudquery/cloudquery/issues/21721)) ([59a7650](https://github.com/cloudquery/cloudquery/commit/59a7650f0cf0e892565ff1b0b5b343d4d3c10279))
* Revise service_account_key_json wording ([#21706](https://github.com/cloudquery/cloudquery/issues/21706)) ([034a668](https://github.com/cloudquery/cloudquery/commit/034a6680c973f2c0d785a502c72a6f5869a9335d))

## [4.6.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.6.1...plugins-destination-bigquery-v4.6.2) (2025-11-14)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.72.0 ([#21613](https://github.com/cloudquery/cloudquery/issues/21613)) ([256fe31](https://github.com/cloudquery/cloudquery/commit/256fe31e77866e503bd7ffdc1663bcf3d1f739ea))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.92.0 ([#21579](https://github.com/cloudquery/cloudquery/issues/21579)) ([496d29a](https://github.com/cloudquery/cloudquery/commit/496d29af60229bcf5b62f4641467bc6b9eda8e9c))

## [4.6.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.6.0...plugins-destination-bigquery-v4.6.1) (2025-11-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.33 ([#21571](https://github.com/cloudquery/cloudquery/issues/21571)) ([4abf18d](https://github.com/cloudquery/cloudquery/commit/4abf18d1060aeb7cad06110bf600268a7da74366))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.91.0 ([#21537](https://github.com/cloudquery/cloudquery/issues/21537)) ([db6f9a0](https://github.com/cloudquery/cloudquery/commit/db6f9a083ab8dddb21f15142b058dadb2a54d49e))

## [4.6.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.5.2...plugins-destination-bigquery-v4.6.0) (2025-10-23)


### Features

* Publish FIPS versions ([#21516](https://github.com/cloudquery/cloudquery/issues/21516)) ([e7e8b98](https://github.com/cloudquery/cloudquery/commit/e7e8b98980db1fafe1b4736d7f4da45e75064fc9))


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.123.0 ([#21468](https://github.com/cloudquery/cloudquery/issues/21468)) ([ca5243e](https://github.com/cloudquery/cloudquery/commit/ca5243e3541a55b0dc8c16ec96da4f5aeb6426af))
* **deps:** Update module cloud.google.com/go/bigquery to v1.71.0 ([#21492](https://github.com/cloudquery/cloudquery/issues/21492)) ([a8f4cf6](https://github.com/cloudquery/cloudquery/commit/a8f4cf6fa6ad22b98c3723a989b828d614fa43ef))
* **deps:** Update module google.golang.org/api to v0.252.0 ([#21508](https://github.com/cloudquery/cloudquery/issues/21508)) ([e84fd33](https://github.com/cloudquery/cloudquery/commit/e84fd33d4af4acc87833596d97f7de744703a5c4))

## [4.5.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.5.1...plugins-destination-bigquery-v4.5.2) (2025-10-02)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#21406](https://github.com/cloudquery/cloudquery/issues/21406)) ([69d09cb](https://github.com/cloudquery/cloudquery/commit/69d09cb980a08bfac05c5073744abd4759d96e11))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.32 ([#21413](https://github.com/cloudquery/cloudquery/issues/21413)) ([3d3b1cc](https://github.com/cloudquery/cloudquery/commit/3d3b1cc86d676095321e4304a6c04b5b3c4a1278))

## [4.5.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.5.0...plugins-destination-bigquery-v4.5.1) (2025-09-26)


### Bug Fixes

* Spec validation with time partitioning options ([#21398](https://github.com/cloudquery/cloudquery/issues/21398)) ([d3d41bb](https://github.com/cloudquery/cloudquery/commit/d3d41bb0ee8ae8bcb9daa8dfa23106797b6c3076))

## [4.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.4.0...plugins-destination-bigquery-v4.5.0) (2025-09-25)


### Features

* Add `time_partitioning_expiration` spec option ([#21391](https://github.com/cloudquery/cloudquery/issues/21391)) ([fa485b2](https://github.com/cloudquery/cloudquery/commit/fa485b28769204f7f238fc841e795011e40f3537))
* Add monthly/yearly partitioning ([#21395](https://github.com/cloudquery/cloudquery/issues/21395)) ([d5725f9](https://github.com/cloudquery/cloudquery/commit/d5725f9759f9e61279ebb87cb51b4753665d4d27))

## [4.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.9...plugins-destination-bigquery-v4.4.0) (2025-09-04)


### Features

* Implement text-embeddings support. ([#21334](https://github.com/cloudquery/cloudquery/issues/21334)) ([fd8255b](https://github.com/cloudquery/cloudquery/commit/fd8255bb91caff423c3548c33909dff983c901b8))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.1 ([#21315](https://github.com/cloudquery/cloudquery/issues/21315)) ([cc51f55](https://github.com/cloudquery/cloudquery/commit/cc51f55e575336297662fd0d0495e919f020e71a))

## [4.3.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.8...plugins-destination-bigquery-v4.3.9) (2025-08-27)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.121.6 ([#21269](https://github.com/cloudquery/cloudquery/issues/21269)) ([3517866](https://github.com/cloudquery/cloudquery/commit/35178667ffc64fa46cebbc801d5584065c545155))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.89.0 ([#21238](https://github.com/cloudquery/cloudquery/issues/21238)) ([deb4cee](https://github.com/cloudquery/cloudquery/commit/deb4cee9012b1506d48db44de78d104b498813cf))

## [4.3.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.7...plugins-destination-bigquery-v4.3.8) (2025-07-31)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.121.4 ([#21125](https://github.com/cloudquery/cloudquery/issues/21125)) ([1be02a3](https://github.com/cloudquery/cloudquery/commit/1be02a30c4bf5b591b41e8550a7142e162217f23))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.0 ([#21132](https://github.com/cloudquery/cloudquery/issues/21132)) ([1db1daa](https://github.com/cloudquery/cloudquery/commit/1db1daa7df2b3298ed84b4cc86d85bf8c128f037))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.88.1 ([#21164](https://github.com/cloudquery/cloudquery/issues/21164)) ([7450686](https://github.com/cloudquery/cloudquery/commit/745068650a195dcba4125b484b5f44ea6adcda75))

## [4.3.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.6...plugins-destination-bigquery-v4.3.7) (2025-07-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.3 ([#21010](https://github.com/cloudquery/cloudquery/issues/21010)) ([c78cff9](https://github.com/cloudquery/cloudquery/commit/c78cff97ca8819ffc58a1ecb9fea7e2a9dbc1ffa))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.4 ([#21104](https://github.com/cloudquery/cloudquery/issues/21104)) ([44f77c8](https://github.com/cloudquery/cloudquery/commit/44f77c883bee4dd9cfc1f71f0cf4675452ed49ae))

## [4.3.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.5...plugins-destination-bigquery-v4.3.6) (2025-07-16)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.121.3 ([#21014](https://github.com/cloudquery/cloudquery/issues/21014)) ([b467bc1](https://github.com/cloudquery/cloudquery/commit/b467bc1283a897013445e21601d04a051208c143))
* **deps:** Update module google.golang.org/api to v0.240.0 ([#21019](https://github.com/cloudquery/cloudquery/issues/21019)) ([f329dfb](https://github.com/cloudquery/cloudquery/commit/f329dfb64ff881156ec0cb45a525979bc7ec9797))

## [4.3.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.4...plugins-destination-bigquery-v4.3.5) (2025-07-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.1 ([#20982](https://github.com/cloudquery/cloudquery/issues/20982)) ([5f23857](https://github.com/cloudquery/cloudquery/commit/5f2385702c9a50390b95104b05f5d211032d6d44))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.87.2 ([#21008](https://github.com/cloudquery/cloudquery/issues/21008)) ([67fc3e2](https://github.com/cloudquery/cloudquery/commit/67fc3e254eac125d19fb962551e543714a2d39dd))

## [4.3.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.3...plugins-destination-bigquery-v4.3.4) (2025-07-02)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.29 ([#20947](https://github.com/cloudquery/cloudquery/issues/20947)) ([af179be](https://github.com/cloudquery/cloudquery/commit/af179be0ef3223c81a30af9bc229149fc64c9bf1))

## [4.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.2...plugins-destination-bigquery-v4.3.3) (2025-06-26)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#20875](https://github.com/cloudquery/cloudquery/issues/20875)) ([04e5176](https://github.com/cloudquery/cloudquery/commit/04e5176b9686dd312878ea626cdcbcce5c7ad1c4))

## [4.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.1...plugins-destination-bigquery-v4.3.2) (2025-05-28)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#20825](https://github.com/cloudquery/cloudquery/issues/20825)) ([f9a4823](https://github.com/cloudquery/cloudquery/commit/f9a4823b1f80158a388eb41787499e9ad93f76e3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.82.0 ([#20814](https://github.com/cloudquery/cloudquery/issues/20814)) ([6503ea9](https://github.com/cloudquery/cloudquery/commit/6503ea9d7945dd0bcfe5c8e4cbf407e40ea1e4de))

## [4.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.3.0...plugins-destination-bigquery-v4.3.1) (2025-05-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.2 ([#20778](https://github.com/cloudquery/cloudquery/issues/20778)) ([525352c](https://github.com/cloudquery/cloudquery/commit/525352c3d5ce3dd258358b7396b2cebd6ae3ce87))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.3 ([#20802](https://github.com/cloudquery/cloudquery/issues/20802)) ([2ba2f8e](https://github.com/cloudquery/cloudquery/commit/2ba2f8e59687b329d90bd07461e5ae967e0489f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.81.0 ([#20806](https://github.com/cloudquery/cloudquery/issues/20806)) ([567e252](https://github.com/cloudquery/cloudquery/commit/567e2524195d7f15e7d04f1fec2d8839c7735756))

## [4.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.18...plugins-destination-bigquery-v4.3.0) (2025-05-15)


### Features

* Add ability to change client project_id ([#20767](https://github.com/cloudquery/cloudquery/issues/20767)) ([8b9eb98](https://github.com/cloudquery/cloudquery/commit/8b9eb98465baaaa41b50e0dc4cecb157ec5a13d7))

## [4.2.18](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.17...plugins-destination-bigquery-v4.2.18) (2025-05-14)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.121.0 ([#20762](https://github.com/cloudquery/cloudquery/issues/20762)) ([481de43](https://github.com/cloudquery/cloudquery/commit/481de433a6654a48445d98357956ed1c30fc9db9))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.27 ([#20757](https://github.com/cloudquery/cloudquery/issues/20757)) ([281a0e4](https://github.com/cloudquery/cloudquery/commit/281a0e43702050786f8424d856dd8509da3480a4))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.28 ([#20759](https://github.com/cloudquery/cloudquery/issues/20759)) ([9aaff23](https://github.com/cloudquery/cloudquery/commit/9aaff23ba9bcaed59db0e56c71a635346eb86a71))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.0 ([#20729](https://github.com/cloudquery/cloudquery/issues/20729)) ([35e88d7](https://github.com/cloudquery/cloudquery/commit/35e88d7eab95f4f75c8f45092bfcec0e186f71e5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.80.1 ([#20765](https://github.com/cloudquery/cloudquery/issues/20765)) ([a780ebf](https://github.com/cloudquery/cloudquery/commit/a780ebf3ab39afac488fdded773e0530c3e6f016))
* **deps:** Update module google.golang.org/api to v0.231.0 ([#20764](https://github.com/cloudquery/cloudquery/issues/20764)) ([8cdb1e1](https://github.com/cloudquery/cloudquery/commit/8cdb1e1bcebfea15af9e17a1743ec5ee82e88e98))

## [4.2.17](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.16...plugins-destination-bigquery-v4.2.17) (2025-05-08)


### Bug Fixes

* **deps:** Update dependency yaml to v2.7.1 ([#20678](https://github.com/cloudquery/cloudquery/issues/20678)) ([c1d3664](https://github.com/cloudquery/cloudquery/commit/c1d3664a6eaea69c9e26382dfa0fe22a8d83df4f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.1 ([#20692](https://github.com/cloudquery/cloudquery/issues/20692)) ([50f909e](https://github.com/cloudquery/cloudquery/commit/50f909e8f847d436b973721cf7450e505af72c67))

## [4.2.16](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.15...plugins-destination-bigquery-v4.2.16) (2025-04-29)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.120.1 ([#20624](https://github.com/cloudquery/cloudquery/issues/20624)) ([e379411](https://github.com/cloudquery/cloudquery/commit/e379411a299b5fc552857e32229df5cc8fc98f82))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.79.0 ([#20636](https://github.com/cloudquery/cloudquery/issues/20636)) ([1ee4f97](https://github.com/cloudquery/cloudquery/commit/1ee4f9766600e018e9afcdeb4aa11a38fccf7c9d))

## [4.2.15](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.14...plugins-destination-bigquery-v4.2.15) (2025-04-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.78.0 ([#20597](https://github.com/cloudquery/cloudquery/issues/20597)) ([97111d7](https://github.com/cloudquery/cloudquery/commit/97111d7f32985b4ce64151a3282c9f8dfe558a3e))

## [4.2.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.13...plugins-destination-bigquery-v4.2.14) (2025-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.25 ([#20501](https://github.com/cloudquery/cloudquery/issues/20501)) ([19996da](https://github.com/cloudquery/cloudquery/commit/19996dab336a2a07bf200e007b183bf5ed38d957))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.26 ([#20537](https://github.com/cloudquery/cloudquery/issues/20537)) ([1175bd5](https://github.com/cloudquery/cloudquery/commit/1175bd5dc5918a17e42ad42e24842296f5c4b455))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.77.0 ([#20528](https://github.com/cloudquery/cloudquery/issues/20528)) ([c219c22](https://github.com/cloudquery/cloudquery/commit/c219c2222582bc4a2d048399e8ab8350b2f4e648))

## [4.2.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.12...plugins-destination-bigquery-v4.2.13) (2025-04-02)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#20449](https://github.com/cloudquery/cloudquery/issues/20449)) ([01834f1](https://github.com/cloudquery/cloudquery/commit/01834f16cd134bf69a765c8880fce775b5d403df))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.24 ([#20471](https://github.com/cloudquery/cloudquery/issues/20471)) ([d18d129](https://github.com/cloudquery/cloudquery/commit/d18d129ca00561b66cb85a1603bd6acb74ad6a27))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.76.0 ([#20499](https://github.com/cloudquery/cloudquery/issues/20499)) ([6c6c75a](https://github.com/cloudquery/cloudquery/commit/6c6c75aabf6c5585c71fcc649714f9f36fd2eefa))

## [4.2.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.11...plugins-destination-bigquery-v4.2.12) (2025-03-26)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow-go/v18 to v18.2.0 ([#20410](https://github.com/cloudquery/cloudquery/issues/20410)) ([ee081fb](https://github.com/cloudquery/cloudquery/commit/ee081fbb1ab7bd0c4c0955556dc6c76e17d4b9f3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.2 ([#20434](https://github.com/cloudquery/cloudquery/issues/20434)) ([8db20d6](https://github.com/cloudquery/cloudquery/commit/8db20d6bc12153dc750857fe853ce2e3d95db65c))

## [4.2.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.10...plugins-destination-bigquery-v4.2.11) (2025-03-20)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.118.3 ([#20390](https://github.com/cloudquery/cloudquery/issues/20390)) ([650a87b](https://github.com/cloudquery/cloudquery/commit/650a87bfa5932b1211d33b7a52926e9675d36056))

## [4.2.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.9...plugins-destination-bigquery-v4.2.10) (2025-03-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.74.1 ([#20311](https://github.com/cloudquery/cloudquery/issues/20311)) ([10f803f](https://github.com/cloudquery/cloudquery/commit/10f803f0555bdc062ccd3c7f30ffeff0746f53ab))

## [4.2.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.8...plugins-destination-bigquery-v4.2.9) (2025-02-19)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#20243](https://github.com/cloudquery/cloudquery/issues/20243)) ([7f0328f](https://github.com/cloudquery/cloudquery/commit/7f0328f6489076a706a0ae0c6e09bb25fe3d74ac))

## [4.2.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.7...plugins-destination-bigquery-v4.2.8) (2025-02-12)


### Bug Fixes

* **deps:** Update module google.golang.org/api to v0.219.0 ([#20251](https://github.com/cloudquery/cloudquery/issues/20251)) ([32d804b](https://github.com/cloudquery/cloudquery/commit/32d804b6608a23a9033426355ba86cdb025e0060))

## [4.2.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.6...plugins-destination-bigquery-v4.2.7) (2025-02-05)


### Bug Fixes

* **deps:** Update dependency @types/node to v22.10.10 ([#20198](https://github.com/cloudquery/cloudquery/issues/20198)) ([5b9c3eb](https://github.com/cloudquery/cloudquery/commit/5b9c3eb0b7145d2b9d01f3507bad097993558c00))
* **deps:** Update dependency typescript to v5.7.3 ([#20204](https://github.com/cloudquery/cloudquery/issues/20204)) ([2165c7c](https://github.com/cloudquery/cloudquery/commit/2165c7c7d50c3ce3e909ac5c500b73187b6c5320))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.23 ([#20216](https://github.com/cloudquery/cloudquery/issues/20216)) ([561f330](https://github.com/cloudquery/cloudquery/commit/561f330a1e9e155c7c412dcaeac617b412cd2fe3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.4 ([#20218](https://github.com/cloudquery/cloudquery/issues/20218)) ([9276249](https://github.com/cloudquery/cloudquery/commit/9276249f38c54565f25ef02f476b4cf4dc047482))

## [4.2.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.5...plugins-destination-bigquery-v4.2.6) (2025-01-29)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.22 ([#20167](https://github.com/cloudquery/cloudquery/issues/20167)) ([81b5b21](https://github.com/cloudquery/cloudquery/commit/81b5b217d0faa1e8f56dd2e47e1fbb1613c72f73))

## [4.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.4...plugins-destination-bigquery-v4.2.5) (2025-01-21)


### Bug Fixes

* **deps:** Update dependency @playwright/test to v1.49.1 ([#20028](https://github.com/cloudquery/cloudquery/issues/20028)) ([d6d2514](https://github.com/cloudquery/cloudquery/commit/d6d25147ae777dda82ee8aa21cba52d2b1746b50))
* **deps:** Update dependency @types/node to v22.10.2 ([#20052](https://github.com/cloudquery/cloudquery/issues/20052)) ([9517572](https://github.com/cloudquery/cloudquery/commit/95175725c726d13f18805fe56d0b5ae114f1d556))
* **deps:** Update dependency dotenv to v16.4.7 ([#20029](https://github.com/cloudquery/cloudquery/issues/20029)) ([4c4613a](https://github.com/cloudquery/cloudquery/commit/4c4613ac87bc5a722e92bac6201fbf7b8c7df559))
* **deps:** Update dependency node to v22.12.0 ([#20058](https://github.com/cloudquery/cloudquery/issues/20058)) ([c1f9c1c](https://github.com/cloudquery/cloudquery/commit/c1f9c1c89099a5bf1dcaf85dc13e8fc91ac3b9af))
* **deps:** Update dependency prettier to v3.4.2 ([#20061](https://github.com/cloudquery/cloudquery/issues/20061)) ([66ab1c5](https://github.com/cloudquery/cloudquery/commit/66ab1c56c1bb4527050a99dc4a232db545258d45))
* **deps:** Update dependency yaml to v2.7.0 ([#20064](https://github.com/cloudquery/cloudquery/issues/20064)) ([bcec062](https://github.com/cloudquery/cloudquery/commit/bcec06206b30b3eecf5c047072873dea76775ed6))
* **deps:** Update dependency yup to v1.6.1 ([#20065](https://github.com/cloudquery/cloudquery/issues/20065)) ([f6c5558](https://github.com/cloudquery/cloudquery/commit/f6c5558b66c93508854c6d4ba02302f1654cc9f1))
* **deps:** Update emotion monorepo to v11.14.0 ([#20067](https://github.com/cloudquery/cloudquery/issues/20067)) ([f44ad52](https://github.com/cloudquery/cloudquery/commit/f44ad5235331bd704da537aa8a077b3384552b7a))
* **deps:** Update eslint packages ([#20068](https://github.com/cloudquery/cloudquery/issues/20068)) ([c9e64e2](https://github.com/cloudquery/cloudquery/commit/c9e64e2ffe9f5bf272d22a5e46bd4fe01b72c2b0))
* **deps:** Update material-ui monorepo ([#20073](https://github.com/cloudquery/cloudquery/issues/20073)) ([2b6d210](https://github.com/cloudquery/cloudquery/commit/2b6d210e1cf142b138b31ad4400bb881928b32db))
* **deps:** Update module cloud.google.com/go to v0.118.0 ([#20134](https://github.com/cloudquery/cloudquery/issues/20134)) ([b5f8cca](https://github.com/cloudquery/cloudquery/commit/b5f8cca7236cbc63fc1a412ee9a08f8367c45cd4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.6 ([#20047](https://github.com/cloudquery/cloudquery/issues/20047)) ([e0ca8e0](https://github.com/cloudquery/cloudquery/commit/e0ca8e042f7531d305eb925de22bb972a8b136a8))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.0 ([#20127](https://github.com/cloudquery/cloudquery/issues/20127)) ([6638205](https://github.com/cloudquery/cloudquery/commit/6638205f26d27c64ffb9bd686937d677688dc26a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.2 ([#20142](https://github.com/cloudquery/cloudquery/issues/20142)) ([75964e3](https://github.com/cloudquery/cloudquery/commit/75964e335f6d293bd60b7ebdf83474373069f2f4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.73.3 ([#20154](https://github.com/cloudquery/cloudquery/issues/20154)) ([847b6ce](https://github.com/cloudquery/cloudquery/commit/847b6ceefa2f60bad025c501823dbbd16330bfe7))
* **deps:** Update module github.com/goccy/go-json to v0.10.4 ([#20048](https://github.com/cloudquery/cloudquery/issues/20048)) ([4e8a580](https://github.com/cloudquery/cloudquery/commit/4e8a58028929d13bcdb4c52751101768859604ee))
* **deps:** Update module google.golang.org/api to v0.215.0 ([#20135](https://github.com/cloudquery/cloudquery/issues/20135)) ([11fde96](https://github.com/cloudquery/cloudquery/commit/11fde9668bbb2b664d5305537eb8c330dd00f525))
* **deps:** Update module google.golang.org/api to v0.216.0 ([#20148](https://github.com/cloudquery/cloudquery/issues/20148)) ([b2205f6](https://github.com/cloudquery/cloudquery/commit/b2205f68115ea778c9306a1707acf2b14823475d))
* **deps:** Update react monorepo ([#20049](https://github.com/cloudquery/cloudquery/issues/20049)) ([b09e66c](https://github.com/cloudquery/cloudquery/commit/b09e66c909073437e51a4bcab9f066f340bc6476))

## [4.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.3...plugins-destination-bigquery-v4.2.4) (2025-01-07)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.117.0 ([#20023](https://github.com/cloudquery/cloudquery/issues/20023)) ([6dd8b57](https://github.com/cloudquery/cloudquery/commit/6dd8b57a75d131638f2a20fcad3768d1327d68d2))
* **deps:** Update module cloud.google.com/go/bigquery to v1.65.0 ([#20014](https://github.com/cloudquery/cloudquery/issues/20014)) ([c8104eb](https://github.com/cloudquery/cloudquery/commit/c8104ebd10b516a6cf3b1d5662d0f5daae6f5720))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.4 ([#20005](https://github.com/cloudquery/cloudquery/issues/20005)) ([ce42c41](https://github.com/cloudquery/cloudquery/commit/ce42c4137f9f028301f7880f0dac7e9eb0350c28))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.5 ([#20018](https://github.com/cloudquery/cloudquery/issues/20018)) ([f019725](https://github.com/cloudquery/cloudquery/commit/f01972543e11b1176b80cc9ae224adb759b59462))
* **deps:** Update module google.golang.org/api to v0.211.0 ([#20016](https://github.com/cloudquery/cloudquery/issues/20016)) ([46dad54](https://github.com/cloudquery/cloudquery/commit/46dad5425b8e4df3798c2abce621941068b28a72))
* **deps:** Update module google.golang.org/api to v0.214.0 ([#20033](https://github.com/cloudquery/cloudquery/issues/20033)) ([c096e66](https://github.com/cloudquery/cloudquery/commit/c096e66de6b94c7cfecb1b434693c52205be13f7))

## [4.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.2...plugins-destination-bigquery-v4.2.3) (2024-12-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.1 ([#19934](https://github.com/cloudquery/cloudquery/issues/19934)) ([0143675](https://github.com/cloudquery/cloudquery/commit/0143675576ac0fe3307669af904a3dc5ad9b00dc))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.72.0 ([#19962](https://github.com/cloudquery/cloudquery/issues/19962)) ([d3e739c](https://github.com/cloudquery/cloudquery/commit/d3e739cf8f3802de63ff173660a7672047bd05d5))
* **deps:** Update module golang.org/x/crypto to v0.31.0 [SECURITY] ([#19919](https://github.com/cloudquery/cloudquery/issues/19919)) ([d940f9d](https://github.com/cloudquery/cloudquery/commit/d940f9d57b97f0002dbdd5279f1b36bb057bf716))

## [4.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.1...plugins-destination-bigquery-v4.2.2) (2024-12-11)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.21 ([#19907](https://github.com/cloudquery/cloudquery/issues/19907)) ([3fa7b33](https://github.com/cloudquery/cloudquery/commit/3fa7b33d94d91b6f4c1267721c3bd6fc040795be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.2 ([#19873](https://github.com/cloudquery/cloudquery/issues/19873)) ([1c294aa](https://github.com/cloudquery/cloudquery/commit/1c294aa23b14da8cef9f78ee1a7365e50f304534))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.71.0 ([#19911](https://github.com/cloudquery/cloudquery/issues/19911)) ([2df1161](https://github.com/cloudquery/cloudquery/commit/2df11619759e8211780274ae870aadb1832411d3))

## [4.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.2.0...plugins-destination-bigquery-v4.2.1) (2024-12-02)


### Bug Fixes

* Correct major version in `go.mod` ([#19811](https://github.com/cloudquery/cloudquery/issues/19811)) ([56644dc](https://github.com/cloudquery/cloudquery/commit/56644dc87aace839b4a8cb7e00701022ddde528f))
* **deps:** Update dependency @types/node to v16.18.121 ([#19732](https://github.com/cloudquery/cloudquery/issues/19732)) ([754059f](https://github.com/cloudquery/cloudquery/commit/754059fffe545f521e70ac805ed5e04636fc82b2))
* **deps:** Update dependency eslint-plugin-import to v2.31.0 ([#19742](https://github.com/cloudquery/cloudquery/issues/19742)) ([f16ef7a](https://github.com/cloudquery/cloudquery/commit/f16ef7aeaa0d213a30e5d6c912858634e943bda5))
* **deps:** Update dependency eslint-plugin-jsx-a11y to v6.10.2 ([#19743](https://github.com/cloudquery/cloudquery/issues/19743)) ([7a2e051](https://github.com/cloudquery/cloudquery/commit/7a2e05188d8c45ab4cecba458d5deb8f86206d8b))
* **deps:** Update dependency eslint-plugin-react to v7.37.2 ([#19747](https://github.com/cloudquery/cloudquery/issues/19747)) ([eacdad0](https://github.com/cloudquery/cloudquery/commit/eacdad04b3d3ada7e7c570078ba30cba07ce475d))
* **deps:** Update dependency node to v22 ([#19770](https://github.com/cloudquery/cloudquery/issues/19770)) ([ceff7a4](https://github.com/cloudquery/cloudquery/commit/ceff7a4b300b38ae0f1a0a110fbef42a424d3644))
* **deps:** Update dependency typescript to v5 ([#19771](https://github.com/cloudquery/cloudquery/issues/19771)) ([fa931ca](https://github.com/cloudquery/cloudquery/commit/fa931ca6848ac46bd2f8c4aea04e87b37bded67f))
* **deps:** Update dependency yaml to v2.6.1 ([#19755](https://github.com/cloudquery/cloudquery/issues/19755)) ([ffb2bf2](https://github.com/cloudquery/cloudquery/commit/ffb2bf2ff5a7fdcf7236f9acaa9332f8a1fa1c5a))
* **deps:** Update emotion monorepo to v11.13.5 ([#19733](https://github.com/cloudquery/cloudquery/issues/19733)) ([f6dd642](https://github.com/cloudquery/cloudquery/commit/f6dd642783d1e7957cf848ea03523648d6d35511))
* **deps:** Update material-ui monorepo ([#19734](https://github.com/cloudquery/cloudquery/issues/19734)) ([25a0cc3](https://github.com/cloudquery/cloudquery/commit/25a0cc366000e9ee2f068ee590ac5f0148de2579))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.20 ([#19832](https://github.com/cloudquery/cloudquery/issues/19832)) ([47f140f](https://github.com/cloudquery/cloudquery/commit/47f140f5cc5331eedffe1aaea35e8feb9c6b1f6f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.70.1 ([#19834](https://github.com/cloudquery/cloudquery/issues/19834)) ([687cefd](https://github.com/cloudquery/cloudquery/commit/687cefd19d03767cd1d949d5a28db36e618699a8))
* **deps:** Update react monorepo ([#19735](https://github.com/cloudquery/cloudquery/issues/19735)) ([0e8a7bf](https://github.com/cloudquery/cloudquery/commit/0e8a7bfa1ea6772a364ab6cfc0c66f82176e4fc8))
* **deps:** Update typescript-eslint monorepo ([#19756](https://github.com/cloudquery/cloudquery/issues/19756)) ([c9333df](https://github.com/cloudquery/cloudquery/commit/c9333df5f09a78f9d2aa91ea957dec680fe6ec12))
* **deps:** Update typescript-eslint monorepo to v8.16.0 ([#19787](https://github.com/cloudquery/cloudquery/issues/19787)) ([1508495](https://github.com/cloudquery/cloudquery/commit/1508495f3c0ed126b97db81832afb56875effb8c))

## [4.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.19...plugins-destination-bigquery-v4.2.0) (2024-11-28)


### Features

* Add license information ([#19642](https://github.com/cloudquery/cloudquery/issues/19642)) ([a81edd6](https://github.com/cloudquery/cloudquery/commit/a81edd6c5e7c2a25f3396ac80983d28c4af2f1c7))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.69.0 ([#19677](https://github.com/cloudquery/cloudquery/issues/19677)) ([84cd7bd](https://github.com/cloudquery/cloudquery/commit/84cd7bd0e40b310a4e1db19422c5f9c64ccd515a))
* **deps:** Update module google.golang.org/api to v0.209.0 ([#19684](https://github.com/cloudquery/cloudquery/issues/19684)) ([fb32ff3](https://github.com/cloudquery/cloudquery/commit/fb32ff360d57aa53d1e1ff829ea889f53f506c1b))

## [4.1.19](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.18...plugins-destination-bigquery-v4.1.19) (2024-11-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.3 ([#19604](https://github.com/cloudquery/cloudquery/issues/19604)) ([3d378ea](https://github.com/cloudquery/cloudquery/commit/3d378ea20dba9f2f66416545855b5bd15ee575cf))

## [4.1.18](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.17...plugins-destination-bigquery-v4.1.18) (2024-11-13)


### Bug Fixes

* **deps:** Update dependency @types/jest to v29.5.14 ([#19544](https://github.com/cloudquery/cloudquery/issues/19544)) ([f0340e5](https://github.com/cloudquery/cloudquery/commit/f0340e50b7c282d1872ee13208fa35c40c4154fe))
* **deps:** Update dependency @types/node to v16.18.119 ([#19545](https://github.com/cloudquery/cloudquery/issues/19545)) ([299926d](https://github.com/cloudquery/cloudquery/commit/299926de3cd4ac6c063d70ecb8cacb7f49611851))
* **deps:** Update material-ui monorepo ([#19548](https://github.com/cloudquery/cloudquery/issues/19548)) ([c3f765e](https://github.com/cloudquery/cloudquery/commit/c3f765e8b052fc12a4ccc3d0399043a783945210))
* **deps:** Update module google.golang.org/api to v0.205.0 ([#19590](https://github.com/cloudquery/cloudquery/issues/19590)) ([0fb46e5](https://github.com/cloudquery/cloudquery/commit/0fb46e5cd200bacf9d7c3e42026602fa3d46dc36))

## [4.1.17](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.16...plugins-destination-bigquery-v4.1.17) (2024-11-06)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.64.0 ([#19555](https://github.com/cloudquery/cloudquery/issues/19555)) ([0ca6640](https://github.com/cloudquery/cloudquery/commit/0ca6640e95e30918e3f705258f4afaef4303cc25))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.0 ([#19515](https://github.com/cloudquery/cloudquery/issues/19515)) ([97c6d41](https://github.com/cloudquery/cloudquery/commit/97c6d41cc6962534c4c4cb1d3368dc38e6074383))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.68.2 ([#19565](https://github.com/cloudquery/cloudquery/issues/19565)) ([7e5fe64](https://github.com/cloudquery/cloudquery/commit/7e5fe6464d39173709107f512bab4da54a687d28))
* **deps:** Update module google.golang.org/api to v0.204.0 ([#19557](https://github.com/cloudquery/cloudquery/issues/19557)) ([edd35e5](https://github.com/cloudquery/cloudquery/commit/edd35e5a0cc7c590fd7dcf9095db9e146861017c))

## [4.1.16](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.15...plugins-destination-bigquery-v4.1.16) (2024-10-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.1 ([#19467](https://github.com/cloudquery/cloudquery/issues/19467)) ([7c20418](https://github.com/cloudquery/cloudquery/commit/7c20418bd8fbb5b9a74726c90251fcde9a53b94a))
* **deps:** Update module google.golang.org/api to v0.203.0 ([#19502](https://github.com/cloudquery/cloudquery/issues/19502)) ([7eba8ac](https://github.com/cloudquery/cloudquery/commit/7eba8ac1ab68970370a3e15cfa64e31ead6af5fb))

## [4.1.15](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.14...plugins-destination-bigquery-v4.1.15) (2024-10-22)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.67.0 ([#19423](https://github.com/cloudquery/cloudquery/issues/19423)) ([50ebeb7](https://github.com/cloudquery/cloudquery/commit/50ebeb7b78779281a1e22c79d676e3a14a8f668a))
* **deps:** Update module google.golang.org/api to v0.201.0 ([#19455](https://github.com/cloudquery/cloudquery/issues/19455)) ([5bc98b8](https://github.com/cloudquery/cloudquery/commit/5bc98b87aeab5309046af921e181b84c9f3c6b44))

## [4.1.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.13...plugins-destination-bigquery-v4.1.14) (2024-10-16)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.116.0 ([#19362](https://github.com/cloudquery/cloudquery/issues/19362)) ([a732e77](https://github.com/cloudquery/cloudquery/commit/a732e77f8f532b501d540412cedc7060ba50fee5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.1 ([#19380](https://github.com/cloudquery/cloudquery/issues/19380)) ([0b37067](https://github.com/cloudquery/cloudquery/commit/0b3706722e10da4e5f065b86927c555df5fd350f))

## [4.1.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.12...plugins-destination-bigquery-v4.1.13) (2024-10-08)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.63.1 ([#19326](https://github.com/cloudquery/cloudquery/issues/19326)) ([c242692](https://github.com/cloudquery/cloudquery/commit/c242692e33e429905c6e5791bd17c5dd3b9630b2))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.64.0 ([#19287](https://github.com/cloudquery/cloudquery/issues/19287)) ([49941ee](https://github.com/cloudquery/cloudquery/commit/49941ee0c985fe6cb88581818064c8152a388304))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.65.0 ([#19322](https://github.com/cloudquery/cloudquery/issues/19322)) ([87a68ea](https://github.com/cloudquery/cloudquery/commit/87a68ea489068a621948112137f987252b83273c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.66.0 ([#19332](https://github.com/cloudquery/cloudquery/issues/19332)) ([137a232](https://github.com/cloudquery/cloudquery/commit/137a2328637ef226e5dba446b92c2d670f798540))

## [4.1.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.11...plugins-destination-bigquery-v4.1.12) (2024-10-02)


### Bug Fixes

* **deps:** Update module google.golang.org/api to v0.199.0 ([#19251](https://github.com/cloudquery/cloudquery/issues/19251)) ([b0e0aae](https://github.com/cloudquery/cloudquery/commit/b0e0aae1298d5d334719c41ba2fcebcf0cea3bb0))

## [4.1.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.10...plugins-destination-bigquery-v4.1.11) (2024-09-24)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.63.0 ([#19229](https://github.com/cloudquery/cloudquery/issues/19229)) ([8fd54b3](https://github.com/cloudquery/cloudquery/commit/8fd54b36a88c88e652962d29a6071781a5ba473e))
* **deps:** Update module google.golang.org/api to v0.198.0 ([#19230](https://github.com/cloudquery/cloudquery/issues/19230)) ([1ebc4fc](https://github.com/cloudquery/cloudquery/commit/1ebc4fc7d4edba31bdb3a474c6bbba896f948005))

## [4.1.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.9...plugins-destination-bigquery-v4.1.10) (2024-09-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.63.0 ([#19176](https://github.com/cloudquery/cloudquery/issues/19176)) ([00b2de0](https://github.com/cloudquery/cloudquery/commit/00b2de08ed424b7dbcc60a143a386c9c42133a70))
* Truncate table description if over the limit ([#19208](https://github.com/cloudquery/cloudquery/issues/19208)) ([6a0b6e1](https://github.com/cloudquery/cloudquery/commit/6a0b6e10e6d1d3b08b44295134bf4dec4bb8e8e1))

## [4.1.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.8...plugins-destination-bigquery-v4.1.9) (2024-09-18)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.62.0 ([#19137](https://github.com/cloudquery/cloudquery/issues/19137)) ([ed315d0](https://github.com/cloudquery/cloudquery/commit/ed315d011d6a205e1a8ba851570f8e9533698c52))
* **deps:** Update module google.golang.org/api to v0.196.0 ([#19117](https://github.com/cloudquery/cloudquery/issues/19117)) ([5a57e87](https://github.com/cloudquery/cloudquery/commit/5a57e875e5921e6957027d66700c4bbca2650aa0))
* **deps:** Update module google.golang.org/api to v0.197.0 ([#19162](https://github.com/cloudquery/cloudquery/issues/19162)) ([7747eef](https://github.com/cloudquery/cloudquery/commit/7747eef974954fad6bd5f48743071bcd8872a06a))

## [4.1.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.7...plugins-destination-bigquery-v4.1.8) (2024-09-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.61.0 ([#19069](https://github.com/cloudquery/cloudquery/issues/19069)) ([bf8ab33](https://github.com/cloudquery/cloudquery/commit/bf8ab3356a44e3fee8e03f68fbc3994471cdb6fa))
* **deps:** Update module google.golang.org/api to v0.195.0 ([#19044](https://github.com/cloudquery/cloudquery/issues/19044)) ([f95f6a3](https://github.com/cloudquery/cloudquery/commit/f95f6a30749d664f7bf7118f8704e1df0b172361))

## [4.1.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.6...plugins-destination-bigquery-v4.1.7) (2024-08-27)


### Bug Fixes

* **deps:** Update module google.golang.org/api to v0.194.0 ([#19005](https://github.com/cloudquery/cloudquery/issues/19005)) ([10331f1](https://github.com/cloudquery/cloudquery/commit/10331f17bec75ce840937010249be2dc37a56599))

## [4.1.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.5...plugins-destination-bigquery-v4.1.6) (2024-08-20)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.115.1 ([#18954](https://github.com/cloudquery/cloudquery/issues/18954)) ([06a0b6a](https://github.com/cloudquery/cloudquery/commit/06a0b6ac9ee90cf119bb21dd65cae8a1413a2794))
* **deps:** Update module google.golang.org/api to v0.192.0 ([#18957](https://github.com/cloudquery/cloudquery/issues/18957)) ([16195bd](https://github.com/cloudquery/cloudquery/commit/16195bdb26d8ca0e0d4d6c2d398cba98906b8230))

## [4.1.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.4...plugins-destination-bigquery-v4.1.5) (2024-08-13)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.59.0 ([#18881](https://github.com/cloudquery/cloudquery/issues/18881)) ([8f7667f](https://github.com/cloudquery/cloudquery/commit/8f7667f78c89514203806a458dafcbf3f389e45b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.60.0 ([#18922](https://github.com/cloudquery/cloudquery/issues/18922)) ([7626636](https://github.com/cloudquery/cloudquery/commit/7626636913f7a0b26fb4abd25202697ace7b7132))
* **deps:** Update module google.golang.org/api to v0.191.0 ([#18907](https://github.com/cloudquery/cloudquery/issues/18907)) ([2812bd4](https://github.com/cloudquery/cloudquery/commit/2812bd46b1bc5167f7cc4c885d2ff33de50e5c0c))

## [4.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.3...plugins-destination-bigquery-v4.1.4) (2024-08-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.56.0 ([#18763](https://github.com/cloudquery/cloudquery/issues/18763)) ([45da614](https://github.com/cloudquery/cloudquery/commit/45da614ef7aaaf83e7820beec5ee33b00e9f5c0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.0 ([#18810](https://github.com/cloudquery/cloudquery/issues/18810)) ([42cc5de](https://github.com/cloudquery/cloudquery/commit/42cc5de457e5734c66d3c0f08ef61b35b2b60ca9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.57.1 ([#18830](https://github.com/cloudquery/cloudquery/issues/18830)) ([605c202](https://github.com/cloudquery/cloudquery/commit/605c2027954f06f8314bad4ebb4f8fb378e7ce93))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.0 ([#18839](https://github.com/cloudquery/cloudquery/issues/18839)) ([6b57bca](https://github.com/cloudquery/cloudquery/commit/6b57bca07781db60497006b870d241609ebc8aab))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.58.1 ([#18852](https://github.com/cloudquery/cloudquery/issues/18852)) ([4320340](https://github.com/cloudquery/cloudquery/commit/4320340ac9a0db098696f567956e8b0c721f714c))
* **deps:** Update module google.golang.org/api to v0.190.0 ([#18846](https://github.com/cloudquery/cloudquery/issues/18846)) ([b7afadf](https://github.com/cloudquery/cloudquery/commit/b7afadfd45191be3ab944647a3e57d1fcf8ebb5d))

## [4.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.2...plugins-destination-bigquery-v4.1.3) (2024-07-30)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.54.0 ([#18717](https://github.com/cloudquery/cloudquery/issues/18717)) ([c8ccd1f](https://github.com/cloudquery/cloudquery/commit/c8ccd1ff6c40ef7385a72669769531c72d9c7128))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.55.0 ([#18742](https://github.com/cloudquery/cloudquery/issues/18742)) ([4045944](https://github.com/cloudquery/cloudquery/commit/4045944b8e9f4414145e6484a62692852ba9b174))

## [4.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.1...plugins-destination-bigquery-v4.1.2) (2024-07-30)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.62.0 ([#18707](https://github.com/cloudquery/cloudquery/issues/18707)) ([413c4e0](https://github.com/cloudquery/cloudquery/commit/413c4e07cc44f6015007f861ec222dcd7b40ece5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.52.1 ([#18674](https://github.com/cloudquery/cloudquery/issues/18674)) ([01f8463](https://github.com/cloudquery/cloudquery/commit/01f84633e82f1921a2a5a805d1aa1d5a5a6abac6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.0 ([#18703](https://github.com/cloudquery/cloudquery/issues/18703)) ([2fbc27d](https://github.com/cloudquery/cloudquery/commit/2fbc27d8c1aa066d24611c74099c3e437b821617))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.53.1 ([#18705](https://github.com/cloudquery/cloudquery/issues/18705)) ([5432049](https://github.com/cloudquery/cloudquery/commit/5432049699370d058b7a28b9be546a4871537756))
* **deps:** Update module google.golang.org/api to v0.189.0 ([#18708](https://github.com/cloudquery/cloudquery/issues/18708)) ([2ab3e52](https://github.com/cloudquery/cloudquery/commit/2ab3e52e07fcbbc52cdc40eace440397c44ed185))

## [4.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.1.0...plugins-destination-bigquery-v4.1.1) (2024-07-23)


### Bug Fixes

* **deps:** Update module github.com/apache/arrow/go/v16 to v17 ([#18657](https://github.com/cloudquery/cloudquery/issues/18657)) ([3ae9b11](https://github.com/cloudquery/cloudquery/commit/3ae9b1148b93939e436a81f4bca2a446945886d6))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.18 ([#18658](https://github.com/cloudquery/cloudquery/issues/18658)) ([d1b8845](https://github.com/cloudquery/cloudquery/commit/d1b88459ef294590896e9337a16fa848460b8de6))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.19 ([#18666](https://github.com/cloudquery/cloudquery/issues/18666)) ([cf70b57](https://github.com/cloudquery/cloudquery/commit/cf70b57853af4dd4b69be202766d337c1cfe16d7))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.4 ([#18616](https://github.com/cloudquery/cloudquery/issues/18616)) ([b818bfb](https://github.com/cloudquery/cloudquery/commit/b818bfbcc5c47839e4d00f28615ed7c7016a32df))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.50.0 ([#18642](https://github.com/cloudquery/cloudquery/issues/18642)) ([703b60c](https://github.com/cloudquery/cloudquery/commit/703b60c58851a6c57f23f1e41a188b83e7e384ae))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.51.0 ([#18664](https://github.com/cloudquery/cloudquery/issues/18664)) ([c98a04d](https://github.com/cloudquery/cloudquery/commit/c98a04d96e2b7a478da0c335143745d9387a8830))

## [4.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.7...plugins-destination-bigquery-v4.1.0) (2024-07-18)


### Features

* Provide better error message when a write fails on entity too large ([#18592](https://github.com/cloudquery/cloudquery/issues/18592)) ([ba3498c](https://github.com/cloudquery/cloudquery/commit/ba3498c593d3d1c770ba9ec19ca086cea966be88))

## [4.0.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.6...plugins-destination-bigquery-v4.0.7) (2024-07-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.3 ([#18513](https://github.com/cloudquery/cloudquery/issues/18513)) ([d12da90](https://github.com/cloudquery/cloudquery/commit/d12da90f5ca67b8e590c433ad2762d48c499e6aa))
* **deps:** Update module google.golang.org/api to v0.188.0 ([#18565](https://github.com/cloudquery/cloudquery/issues/18565)) ([3350e11](https://github.com/cloudquery/cloudquery/commit/3350e1108dd77da16aeab8156d6566e131b7b11d))

## [4.0.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.5...plugins-destination-bigquery-v4.0.6) (2024-07-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.12.0 ([#18448](https://github.com/cloudquery/cloudquery/issues/18448)) ([a5850e1](https://github.com/cloudquery/cloudquery/commit/a5850e1190e7d40437b3fbcea5c3b8f6b4b059ac))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.17 ([#18491](https://github.com/cloudquery/cloudquery/issues/18491)) ([b43fd16](https://github.com/cloudquery/cloudquery/commit/b43fd1602fa41e7df89b1007b119d5796867cc50))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.1 ([#18497](https://github.com/cloudquery/cloudquery/issues/18497)) ([3416eb7](https://github.com/cloudquery/cloudquery/commit/3416eb7d870fb8e9a0132bda3a571a235817a3f6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.2 ([#18504](https://github.com/cloudquery/cloudquery/issues/18504)) ([2d80936](https://github.com/cloudquery/cloudquery/commit/2d80936e5f952b29f1ddf6267c2331a504a38b2d))
* **deps:** Update module google.golang.org/api to v0.187.0 ([#18487](https://github.com/cloudquery/cloudquery/issues/18487)) ([232e893](https://github.com/cloudquery/cloudquery/commit/232e8931d4f5b8cd28ee6d6ab141bf7d8be65409))

## [4.0.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.4...plugins-destination-bigquery-v4.0.5) (2024-07-03)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.49.0 ([#18415](https://github.com/cloudquery/cloudquery/issues/18415)) ([3f4ef53](https://github.com/cloudquery/cloudquery/commit/3f4ef5366078eebd38ab7c1cc52afc0eaeee08f4))
* **deps:** Update module github.com/hashicorp/go-retryablehttp to v0.7.7 [SECURITY] ([#18369](https://github.com/cloudquery/cloudquery/issues/18369)) ([1e223bf](https://github.com/cloudquery/cloudquery/commit/1e223bf58529449ab7b30d1a0d046a40a0488cf1))
* **deps:** Update module google.golang.org/api to v0.186.0 ([#18426](https://github.com/cloudquery/cloudquery/issues/18426)) ([5cd4e0a](https://github.com/cloudquery/cloudquery/commit/5cd4e0a1bebb4e56d0eaf1f88176c127ed21d108))

## [4.0.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.3...plugins-destination-bigquery-v4.0.4) (2024-06-25)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.0 ([#18341](https://github.com/cloudquery/cloudquery/issues/18341)) ([5db9574](https://github.com/cloudquery/cloudquery/commit/5db9574defbd47b798254dacb1f4e466ccfacf74))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.46.1 ([#18350](https://github.com/cloudquery/cloudquery/issues/18350)) ([8ff8909](https://github.com/cloudquery/cloudquery/commit/8ff89094c231abfbc1cec38f8901a546139f2d01))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.0 ([#18351](https://github.com/cloudquery/cloudquery/issues/18351)) ([9c5bbdc](https://github.com/cloudquery/cloudquery/commit/9c5bbdccebdc2c65df491f70f76483aa0bb1c533))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.47.1 ([#18352](https://github.com/cloudquery/cloudquery/issues/18352)) ([b31812a](https://github.com/cloudquery/cloudquery/commit/b31812a821233cffa2b9bbc6a7644797f380fa82))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.48.0 ([#18363](https://github.com/cloudquery/cloudquery/issues/18363)) ([61baf97](https://github.com/cloudquery/cloudquery/commit/61baf97d1704878dcb129be56bd6457109b1719a))
* **deps:** Update module google.golang.org/api to v0.185.0 ([#18358](https://github.com/cloudquery/cloudquery/issues/18358)) ([b1dd8e8](https://github.com/cloudquery/cloudquery/commit/b1dd8e88e7aa44896d13dc4ea885387560a04cbb))

## [4.0.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.2...plugins-destination-bigquery-v4.0.3) (2024-06-20)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/plugin-sdk/v4` to v4.45.6 ([#18338](https://github.com/cloudquery/cloudquery/issues/18338)) ([d34a2c0](https://github.com/cloudquery/cloudquery/commit/d34a2c056095ff94483a54a9db5ae10d455669ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.4 ([#18299](https://github.com/cloudquery/cloudquery/issues/18299)) ([200480a](https://github.com/cloudquery/cloudquery/commit/200480a04ecaa8a826df2aa86429d1e1c9416f73))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.5 ([#18327](https://github.com/cloudquery/cloudquery/issues/18327)) ([42d5850](https://github.com/cloudquery/cloudquery/commit/42d5850e4d11e49d8567c2b182a3b26409cad150))

## [4.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.1...plugins-destination-bigquery-v4.0.2) (2024-06-18)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.115.0 ([#18276](https://github.com/cloudquery/cloudquery/issues/18276)) ([0e93b5a](https://github.com/cloudquery/cloudquery/commit/0e93b5ae39e23a1b455cfcc6a0668868c9d431a6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.0 ([#18246](https://github.com/cloudquery/cloudquery/issues/18246)) ([b462a91](https://github.com/cloudquery/cloudquery/commit/b462a91c6c260661171b5afc2a0e063202fcde1d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.1 ([#18273](https://github.com/cloudquery/cloudquery/issues/18273)) ([c54ebbf](https://github.com/cloudquery/cloudquery/commit/c54ebbfadcaac9f5f9085681dd5e4065b494dc74))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.45.2 ([#18289](https://github.com/cloudquery/cloudquery/issues/18289)) ([c5b1b3e](https://github.com/cloudquery/cloudquery/commit/c5b1b3ec80d7d3cf7d32514a72942d50b2fbf546))
* **deps:** Update module google.golang.org/api to v0.184.0 ([#18278](https://github.com/cloudquery/cloudquery/issues/18278)) ([334aa65](https://github.com/cloudquery/cloudquery/commit/334aa65683af83ab2105652dba90f2ac8281d3ff))

## [4.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v4.0.0...plugins-destination-bigquery-v4.0.1) (2024-06-12)


### Bug Fixes

* Remove Primary Key Validation ([#18234](https://github.com/cloudquery/cloudquery/issues/18234)) ([73e05f8](https://github.com/cloudquery/cloudquery/commit/73e05f829432eece4c49225d0e3c1fc116daf5e6))

## [4.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.6.1...plugins-destination-bigquery-v4.0.0) (2024-06-11)


### ⚠ BREAKING CHANGES

* Apache Arrow `timestamp` now always maps to BigQuery `timestamp` type ([#18198](https://github.com/cloudquery/cloudquery/issues/18198)). Previously, `timestamp` with `nanoseconds` precision was mapped to a `record` type.

### Features

* Remove logging of error events to Sentry in plugins ([#18165](https://github.com/cloudquery/cloudquery/issues/18165)) ([fc4ff27](https://github.com/cloudquery/cloudquery/commit/fc4ff27d37f9250b4cf912474073169406cb01fa))


### Bug Fixes

* **deps:** Update module google.golang.org/api to v0.183.0 ([#18195](https://github.com/cloudquery/cloudquery/issues/18195)) ([c560cfa](https://github.com/cloudquery/cloudquery/commit/c560cfad3c3714cd8537a72b009b2b425f3b3e7c))
* Support Apache Arrow types with non-default options ([#18198](https://github.com/cloudquery/cloudquery/issues/18198)). Previously some Apache Arrow types (namely, `timestamp` with non-default time zone) would result in plugin failure. ([4b775f9](https://github.com/cloudquery/cloudquery/commit/4b775f952e0261c2e4d9e9dbbcbc6aeab295e14b))

## [3.6.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.6.0...plugins-destination-bigquery-v3.6.1) (2024-06-04)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.114.0 ([#18066](https://github.com/cloudquery/cloudquery/issues/18066)) ([3ec0c68](https://github.com/cloudquery/cloudquery/commit/3ec0c681dd7eaf5da47dcc7a34e02a04e352baaa))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.1 ([#18076](https://github.com/cloudquery/cloudquery/issues/18076)) ([7cd7012](https://github.com/cloudquery/cloudquery/commit/7cd70128389844d0221f7dce7102375f8931ef77))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.44.2 ([#18113](https://github.com/cloudquery/cloudquery/issues/18113)) ([508347b](https://github.com/cloudquery/cloudquery/commit/508347b8d2168564f69ccb33171f290267647c12))
* **deps:** Update module github.com/goccy/go-json to v0.10.3 ([#18084](https://github.com/cloudquery/cloudquery/issues/18084)) ([4b787ad](https://github.com/cloudquery/cloudquery/commit/4b787adec363edd2e958c4a9b31af2ae45c761f0))

## [3.6.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.7...plugins-destination-bigquery-v3.6.0) (2024-05-21)


### Features

* Add explicit Test Connection support for BigQuery ([#18031](https://github.com/cloudquery/cloudquery/issues/18031)) ([6dbb010](https://github.com/cloudquery/cloudquery/commit/6dbb010ee71f421a51609e7247f1871efa336951))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.1 ([#17965](https://github.com/cloudquery/cloudquery/issues/17965)) ([d652b81](https://github.com/cloudquery/cloudquery/commit/d652b81e18a35d122280ee1e59c601d7b1a0e607))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.2 ([#18000](https://github.com/cloudquery/cloudquery/issues/18000)) ([5fc0f46](https://github.com/cloudquery/cloudquery/commit/5fc0f46ce912a6b5c1d232b405ca6f2a30584461))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.0 ([#18014](https://github.com/cloudquery/cloudquery/issues/18014)) ([20592c8](https://github.com/cloudquery/cloudquery/commit/20592c8ba2a2da05a6dac60701e821fc0623bf60))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.43.1 ([#18026](https://github.com/cloudquery/cloudquery/issues/18026)) ([364307c](https://github.com/cloudquery/cloudquery/commit/364307c5a7e954cc3521498678e3aa658eb4937a))
* **deps:** Update module google.golang.org/api to v0.181.0 ([#18011](https://github.com/cloudquery/cloudquery/issues/18011)) ([39975aa](https://github.com/cloudquery/cloudquery/commit/39975aa4febdef0750faa9913122c8f3624d6492))

## [3.5.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.6...plugins-destination-bigquery-v3.5.7) (2024-05-14)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.113.0 ([#17948](https://github.com/cloudquery/cloudquery/issues/17948)) ([f81a491](https://github.com/cloudquery/cloudquery/commit/f81a4914ea136c03137d7f4b3a10429fdcb0ce6d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.0 ([#17917](https://github.com/cloudquery/cloudquery/issues/17917)) ([81f2506](https://github.com/cloudquery/cloudquery/commit/81f25061a461a025595aa0b4ed4bf992f53e67be))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.41.1 ([#17941](https://github.com/cloudquery/cloudquery/issues/17941)) ([b112a67](https://github.com/cloudquery/cloudquery/commit/b112a6798245d12ef82da532504a500c610cac10))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.42.0 ([#17951](https://github.com/cloudquery/cloudquery/issues/17951)) ([f5befb1](https://github.com/cloudquery/cloudquery/commit/f5befb1fba1089d78c594c39064466795c53a86e))
* **deps:** Update module google.golang.org/api to v0.180.0 ([#17949](https://github.com/cloudquery/cloudquery/issues/17949)) ([f75032d](https://github.com/cloudquery/cloudquery/commit/f75032da08e210de2ed6d16d15cf1b4641d4b565))

## [3.5.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.5...plugins-destination-bigquery-v3.5.6) (2024-05-07)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.1 ([#17865](https://github.com/cloudquery/cloudquery/issues/17865)) ([a532364](https://github.com/cloudquery/cloudquery/commit/a532364842076cbfadbf146ab18634607a693ddf))
* **deps:** Update module google.golang.org/api to v0.177.0 ([#17849](https://github.com/cloudquery/cloudquery/issues/17849)) ([cd70364](https://github.com/cloudquery/cloudquery/commit/cd703649b914608fb554633f04b846adc32aff1d))
* **deps:** Upgrade `github.com/apache/arrow/go` to `v16` ([#17889](https://github.com/cloudquery/cloudquery/issues/17889)) ([98b2634](https://github.com/cloudquery/cloudquery/commit/98b2634b1295f0a071acc5146e7672b7d22e316b))

## [3.5.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.4...plugins-destination-bigquery-v3.5.5) (2024-04-30)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.61.0 ([#17785](https://github.com/cloudquery/cloudquery/issues/17785)) ([d8e0583](https://github.com/cloudquery/cloudquery/commit/d8e0583e31571d8caaaae892089083631ab607ce))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.40.0 ([#17796](https://github.com/cloudquery/cloudquery/issues/17796)) ([1622575](https://github.com/cloudquery/cloudquery/commit/1622575f1eb776cafc637573010fd66f85877079))
* **deps:** Update module google.golang.org/api to v0.176.1 ([#17786](https://github.com/cloudquery/cloudquery/issues/17786)) ([2010a9e](https://github.com/cloudquery/cloudquery/commit/2010a9e3bd7938210bf7cea703dd3b1b47db846e))

## [3.5.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.3...plugins-destination-bigquery-v3.5.4) (2024-04-23)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.39.0 ([#17710](https://github.com/cloudquery/cloudquery/issues/17710)) ([e6b3986](https://github.com/cloudquery/cloudquery/commit/e6b39865d674cefb5b001a1c97a25779246087b5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.39.1 ([#17760](https://github.com/cloudquery/cloudquery/issues/17760)) ([7f6faad](https://github.com/cloudquery/cloudquery/commit/7f6faad99e6678d17d449d0da18e0340a2537848))
* **deps:** Update module google.golang.org/api to v0.175.0 ([#17748](https://github.com/cloudquery/cloudquery/issues/17748)) ([1518fb0](https://github.com/cloudquery/cloudquery/commit/1518fb0cf08b92b442d2a52005a9342e689a87fc))

## [3.5.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.2...plugins-destination-bigquery-v3.5.3) (2024-04-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/codegen to v0.3.14 ([#17658](https://github.com/cloudquery/cloudquery/issues/17658)) ([478eb9c](https://github.com/cloudquery/cloudquery/commit/478eb9c03f764322402703b3975b71b7086a5dea))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.15 ([#17659](https://github.com/cloudquery/cloudquery/issues/17659)) ([58586d0](https://github.com/cloudquery/cloudquery/commit/58586d012a8f4f38b0a693dcbd46d2340bb72a61))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.1 ([#17610](https://github.com/cloudquery/cloudquery/issues/17610)) ([a12d17b](https://github.com/cloudquery/cloudquery/commit/a12d17b6f93ef5379b0c11d1338f02dad28f1914))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.2 ([#17656](https://github.com/cloudquery/cloudquery/issues/17656)) ([058910b](https://github.com/cloudquery/cloudquery/commit/058910bcb37a6130deb55720a4a1afaec123a319))
* **deps:** Update module google.golang.org/api to v0.172.0 ([#17614](https://github.com/cloudquery/cloudquery/issues/17614)) ([3f91411](https://github.com/cloudquery/cloudquery/commit/3f914115b98008fce257c27f1e9a73ebc8570164))

## [3.5.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.1...plugins-destination-bigquery-v3.5.2) (2024-04-09)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.4 ([#17485](https://github.com/cloudquery/cloudquery/issues/17485)) ([f370de4](https://github.com/cloudquery/cloudquery/commit/f370de449e61244398e6f413b973cbfa15c019a6))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.5 ([#17526](https://github.com/cloudquery/cloudquery/issues/17526)) ([554c499](https://github.com/cloudquery/cloudquery/commit/554c499eb9bc9f98f6f3dc4be23fd02049f48dcd))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.37.0 ([#17532](https://github.com/cloudquery/cloudquery/issues/17532)) ([8080970](https://github.com/cloudquery/cloudquery/commit/8080970f40d22b6bc9db4c359780c744b476bb02))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.38.0 ([#17554](https://github.com/cloudquery/cloudquery/issues/17554)) ([edb6f06](https://github.com/cloudquery/cloudquery/commit/edb6f066c3a3675f5bfca3e492eba3aeb31e770b))

## [3.5.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.5.0...plugins-destination-bigquery-v3.5.1) (2024-04-02)


### Bug Fixes

* **deps:** Update Google Cloud modules ([#17425](https://github.com/cloudquery/cloudquery/issues/17425)) ([770e30e](https://github.com/cloudquery/cloudquery/commit/770e30ef9f46984f9cca8e27e962990e8bf20c21))
* **deps:** Update module github.com/cloudquery/codegen to v0.3.13 ([#17444](https://github.com/cloudquery/cloudquery/issues/17444)) ([da276fe](https://github.com/cloudquery/cloudquery/commit/da276fe64c46ec0a5f182c83ebc32a90d55f5d50))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.1 ([#17372](https://github.com/cloudquery/cloudquery/issues/17372)) ([aaf6187](https://github.com/cloudquery/cloudquery/commit/aaf61873ae5d2e01ea5f3b8b319e4f79afb7b29c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.2 ([#17450](https://github.com/cloudquery/cloudquery/issues/17450)) ([2947506](https://github.com/cloudquery/cloudquery/commit/294750650269f8191c6dfff060c4d3a546405763))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.3 ([#17456](https://github.com/cloudquery/cloudquery/issues/17456)) ([020865a](https://github.com/cloudquery/cloudquery/commit/020865a6fde8c896947a844021f0cd7daeb01b06))

## [3.5.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.6...plugins-destination-bigquery-v3.5.0) (2024-03-26)


### Features

* Fail on Init with incorrect credentials ([#17343](https://github.com/cloudquery/cloudquery/issues/17343)) ([4bdd4d8](https://github.com/cloudquery/cloudquery/commit/4bdd4d871c381628e77e7c722b76bcc2fd362fd7))

## [3.4.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.5...plugins-destination-bigquery-v3.4.6) (2024-03-26)


### Bug Fixes

* **deps:** Update github.com/cloudquery/jsonschema digest to 92878fa ([#16718](https://github.com/cloudquery/cloudquery/issues/16718)) ([7fe8588](https://github.com/cloudquery/cloudquery/commit/7fe858818fe1f88fcca6304c873a4614767a57b9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.35.0 ([#17299](https://github.com/cloudquery/cloudquery/issues/17299)) ([524ba20](https://github.com/cloudquery/cloudquery/commit/524ba202801c2ae1eb59a5b462a5efc62d1b4000))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.36.0 ([#17325](https://github.com/cloudquery/cloudquery/issues/17325)) ([eb1b4b8](https://github.com/cloudquery/cloudquery/commit/eb1b4b8b963917b87ff644318cfec9745471d50a))
* **deps:** Update module google.golang.org/api to v0.171.0 ([#17316](https://github.com/cloudquery/cloudquery/issues/17316)) ([b8bf142](https://github.com/cloudquery/cloudquery/commit/b8bf142d2fc20804b7b5d9aec4986b72da121cba))

## [3.4.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.4...plugins-destination-bigquery-v3.4.5) (2024-03-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.0 ([#17203](https://github.com/cloudquery/cloudquery/issues/17203)) ([4b128b6](https://github.com/cloudquery/cloudquery/commit/4b128b6722dea883d66458f2f3c831184926353d))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.1 ([#17220](https://github.com/cloudquery/cloudquery/issues/17220)) ([08d4950](https://github.com/cloudquery/cloudquery/commit/08d49504aee10f6883e1bd4f7e1102a274c8ee81))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.34.2 ([#17229](https://github.com/cloudquery/cloudquery/issues/17229)) ([41ed721](https://github.com/cloudquery/cloudquery/commit/41ed721cfa435a4937f3022501dd4d45a3a880b0))
* **deps:** Update module google.golang.org/api to v0.170.0 ([#17225](https://github.com/cloudquery/cloudquery/issues/17225)) ([e4584e3](https://github.com/cloudquery/cloudquery/commit/e4584e3ec59f3ef845ce4cb40515315cf2aebb69))
* **deps:** Update module google.golang.org/protobuf to v1.33.0 [SECURITY] ([#17132](https://github.com/cloudquery/cloudquery/issues/17132)) ([68c814c](https://github.com/cloudquery/cloudquery/commit/68c814cdd60a77fdfb1c78cf694e785497eabe52))

## [3.4.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.3...plugins-destination-bigquery-v3.4.4) (2024-03-12)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.1 ([#17044](https://github.com/cloudquery/cloudquery/issues/17044)) ([d3592e7](https://github.com/cloudquery/cloudquery/commit/d3592e7f3ae600655778eb508aeccfa4e5b74e8c))

## [3.4.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.2...plugins-destination-bigquery-v3.4.3) (2024-03-05)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 814bf88 ([#16977](https://github.com/cloudquery/cloudquery/issues/16977)) ([d4d0e81](https://github.com/cloudquery/cloudquery/commit/d4d0e8138ec10e2c27eb0bf83e88905e838570d0))
* **deps:** Update Google Golang modules ([#17001](https://github.com/cloudquery/cloudquery/issues/17001)) ([dc5be28](https://github.com/cloudquery/cloudquery/commit/dc5be28ff7212190d8e984c434285a948c986917))
* **deps:** Update google.golang.org/genproto digest to df926f6 ([#16978](https://github.com/cloudquery/cloudquery/issues/16978)) ([e483a55](https://github.com/cloudquery/cloudquery/commit/e483a55a623f63bd459d9bb7120be2cf44c21c43))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to df926f6 ([#16980](https://github.com/cloudquery/cloudquery/issues/16980)) ([4684a2b](https://github.com/cloudquery/cloudquery/commit/4684a2b84b9c0f3c9dfd214b2cda517a46e8a0fb))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to df926f6 ([#16981](https://github.com/cloudquery/cloudquery/issues/16981)) ([4d6cef9](https://github.com/cloudquery/cloudquery/commit/4d6cef9134401b9a6fcd60e70683f1992e526c4d))
* **deps:** Update module cloud.google.com/go to v0.112.1 ([#16997](https://github.com/cloudquery/cloudquery/issues/16997)) ([59eb6d0](https://github.com/cloudquery/cloudquery/commit/59eb6d052938005cd2364e449ca69553ef1d1e00))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.31.0 ([#16899](https://github.com/cloudquery/cloudquery/issues/16899)) ([2fac27a](https://github.com/cloudquery/cloudquery/commit/2fac27a2e3e789f6152b643c0af1c97ee95c4745))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.32.0 ([#16957](https://github.com/cloudquery/cloudquery/issues/16957)) ([8ffe2fe](https://github.com/cloudquery/cloudquery/commit/8ffe2fe13a11144cc4f463b01ede1d59c49fcc96))

## [3.4.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.1...plugins-destination-bigquery-v3.4.2) (2024-02-27)


### Bug Fixes

* Use Logger for Client rather than the one that is passed in ([#16788](https://github.com/cloudquery/cloudquery/issues/16788)) ([72c19b5](https://github.com/cloudquery/cloudquery/commit/72c19b51840f1ea47067042593e1f651f1801ca4))

## [3.4.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.4.0...plugins-destination-bigquery-v3.4.1) (2024-02-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.30.0 ([#16669](https://github.com/cloudquery/cloudquery/issues/16669)) ([44b9729](https://github.com/cloudquery/cloudquery/commit/44b9729fa5d7590f65b9073ce4a1fc18a529117e))

## [3.4.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.16...plugins-destination-bigquery-v3.4.0) (2024-02-13)


### Features

* Add JSON schema to bigquery destination ([#16490](https://github.com/cloudquery/cloudquery/issues/16490)) ([1c28a05](https://github.com/cloudquery/cloudquery/commit/1c28a053be83745728397c8981d96665b13c915c))


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 1b97071 ([#16419](https://github.com/cloudquery/cloudquery/issues/16419)) ([6d77cd1](https://github.com/cloudquery/cloudquery/commit/6d77cd19b6fc648a4ddb12025c22127e960036a4))
* **deps:** Update google.golang.org/genproto digest to 1f4bbc5 ([#16420](https://github.com/cloudquery/cloudquery/issues/16420)) ([0d2a01d](https://github.com/cloudquery/cloudquery/commit/0d2a01d2a7c3099b6cc31e8937706747f92f5269))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to 1f4bbc5 ([#16421](https://github.com/cloudquery/cloudquery/issues/16421)) ([9489931](https://github.com/cloudquery/cloudquery/commit/9489931c1b64bf1f7d5da51997944ee54370215b))
* **deps:** Update google.golang.org/genproto/googleapis/rpc digest to 1f4bbc5 ([#16422](https://github.com/cloudquery/cloudquery/issues/16422)) ([74e98fc](https://github.com/cloudquery/cloudquery/commit/74e98fcbde6c6e11baf98284aef0341c597d4817))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.0 ([#16395](https://github.com/cloudquery/cloudquery/issues/16395)) ([fb1102e](https://github.com/cloudquery/cloudquery/commit/fb1102eac8af4b3722b82b882187fdf322546513))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.29.1 ([#16430](https://github.com/cloudquery/cloudquery/issues/16430)) ([738e89f](https://github.com/cloudquery/cloudquery/commit/738e89f2c969a8a3f1698a8686aeaddb358e7a23))

## [3.3.16](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.15...plugins-destination-bigquery-v3.3.16) (2024-01-31)


### Bug Fixes

* Add user-agent to BigQuery calls ([#16345](https://github.com/cloudquery/cloudquery/issues/16345)) ([b91d1f7](https://github.com/cloudquery/cloudquery/commit/b91d1f72e7fa7d59e81a40d23745c43b704b0007))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.0 ([#16237](https://github.com/cloudquery/cloudquery/issues/16237)) ([3fcdab0](https://github.com/cloudquery/cloudquery/commit/3fcdab08816ad9de7bb4eecab59c7be1bda3d00c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.1 ([#16296](https://github.com/cloudquery/cloudquery/issues/16296)) ([ab4a0da](https://github.com/cloudquery/cloudquery/commit/ab4a0dace0a870755fd22d92c6e9c999351f594e))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.27.2 ([#16342](https://github.com/cloudquery/cloudquery/issues/16342)) ([f3eb857](https://github.com/cloudquery/cloudquery/commit/f3eb85729e5db16c2530b31d6d276934866d5ef0))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.28.0 ([#16362](https://github.com/cloudquery/cloudquery/issues/16362)) ([9166b6b](https://github.com/cloudquery/cloudquery/commit/9166b6b603d0d56a30c2e5072c4f2da5c0c837b5))

## [3.3.15](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.14...plugins-destination-bigquery-v3.3.15) (2024-01-23)


### Bug Fixes

* **deps:** Update module cloud.google.com/go/bigquery to v1.58.0 ([#16223](https://github.com/cloudquery/cloudquery/issues/16223)) ([ceda946](https://github.com/cloudquery/cloudquery/commit/ceda946737d6be735e857d24e51ffcd5bd904bc7))

## [3.3.14](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.13...plugins-destination-bigquery-v3.3.14) (2024-01-16)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to 6d44906 ([#16115](https://github.com/cloudquery/cloudquery/issues/16115)) ([8b0ae62](https://github.com/cloudquery/cloudquery/commit/8b0ae6266d19a10fe84102837802358f0b9bb1bc))
* **deps:** Update github.com/apache/arrow/go/v15 digest to 7e703aa ([#16134](https://github.com/cloudquery/cloudquery/issues/16134)) ([72d5eb3](https://github.com/cloudquery/cloudquery/commit/72d5eb35644ce78d775790b0298a0c7690788d28))
* **deps:** Update module github.com/apache/arrow/go/v12 to v12.0.1 ([#16116](https://github.com/cloudquery/cloudquery/issues/16116)) ([fa0a4d3](https://github.com/cloudquery/cloudquery/commit/fa0a4d3b9ed98e3c97cc609b3fad3901d44a4d52))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.1 ([#16069](https://github.com/cloudquery/cloudquery/issues/16069)) ([edda65c](https://github.com/cloudquery/cloudquery/commit/edda65c238b2cb78a7a2078b62557a7d8d822e49))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.2 ([#16130](https://github.com/cloudquery/cloudquery/issues/16130)) ([7ae6f41](https://github.com/cloudquery/cloudquery/commit/7ae6f41957edb3446ff3175857aaf3dcea2cf5bc))

## [3.3.13](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.12...plugins-destination-bigquery-v3.3.13) (2024-01-04)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.25.0 ([#15932](https://github.com/cloudquery/cloudquery/issues/15932)) ([2292b5a](https://github.com/cloudquery/cloudquery/commit/2292b5a2aa5936f2529238a05708de0b3bde9a35))

## [3.3.12](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.11...plugins-destination-bigquery-v3.3.12) (2024-01-02)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v15 digest to 7c3480e ([#15904](https://github.com/cloudquery/cloudquery/issues/15904)) ([a3ec012](https://github.com/cloudquery/cloudquery/commit/a3ec01203183e5c94630beae86434519e87e225d))
* **deps:** Update github.com/gomarkdown/markdown digest to 1d6d208 ([#15907](https://github.com/cloudquery/cloudquery/issues/15907)) ([86d29a9](https://github.com/cloudquery/cloudquery/commit/86d29a900e6c9dbcad09f5b0c4b0615aee59a2ae))
* **deps:** Update golang.org/x/exp digest to 02704c9 ([#15909](https://github.com/cloudquery/cloudquery/issues/15909)) ([dfe32d2](https://github.com/cloudquery/cloudquery/commit/dfe32d2557dcac0fb6dc741c9df4edccdcb07076))
* **deps:** Update google.golang.org/genproto digest to 995d672 ([#15910](https://github.com/cloudquery/cloudquery/issues/15910)) ([de15c6b](https://github.com/cloudquery/cloudquery/commit/de15c6b6129535f2022de6fec3f4c875dd897bad))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to 995d672 ([#15911](https://github.com/cloudquery/cloudquery/issues/15911)) ([18ac2b8](https://github.com/cloudquery/cloudquery/commit/18ac2b806d798e0a9052cc10e8442557ab1c4253))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.24.0 ([#15863](https://github.com/cloudquery/cloudquery/issues/15863)) ([47d7899](https://github.com/cloudquery/cloudquery/commit/47d78994370f083912b6d4329f12d5cef9c255d5))

## [3.3.11](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.10...plugins-destination-bigquery-v3.3.11) (2023-12-28)


### Bug Fixes

* **deps:** Update `github.com/apache/arrow/go` to `v15` ([#15754](https://github.com/cloudquery/cloudquery/issues/15754)) ([bd962eb](https://github.com/cloudquery/cloudquery/commit/bd962eb1093cf09e928e2a0e7782288ec4020ec4))
* **deps:** Update github.com/apache/arrow/go/v15 digest to bcaeaa8 ([#15791](https://github.com/cloudquery/cloudquery/issues/15791)) ([89dc812](https://github.com/cloudquery/cloudquery/commit/89dc81201529de2a1fc1ecce5efa74d6f363e57b))
* **deps:** Update module github.com/apache/arrow/go/v12 to v12.0.1 ([#15792](https://github.com/cloudquery/cloudquery/issues/15792)) ([e491b60](https://github.com/cloudquery/cloudquery/commit/e491b607bbe4d6b4092d061145863ff82f88979f))
* **deps:** Update module github.com/apache/arrow/go/v12 to v14 ([#15793](https://github.com/cloudquery/cloudquery/issues/15793)) ([30ce176](https://github.com/cloudquery/cloudquery/commit/30ce17692bd3f1c1c5e5ecc549ffce1881d909a3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.23.0 ([#15803](https://github.com/cloudquery/cloudquery/issues/15803)) ([b6f9373](https://github.com/cloudquery/cloudquery/commit/b6f937385020c63ce59b2bc60402752b6c239c6c))

## [3.3.10](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.9...plugins-destination-bigquery-v3.3.10) (2023-12-19)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.0 ([#15651](https://github.com/cloudquery/cloudquery/issues/15651)) ([6e96125](https://github.com/cloudquery/cloudquery/commit/6e96125a9d9c75616483952edb7a9e402818b264))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.1 ([#15699](https://github.com/cloudquery/cloudquery/issues/15699)) ([67c10c3](https://github.com/cloudquery/cloudquery/commit/67c10c38a04dcdd1512bf6dc739f89bc11baa888))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.21.2 ([#15724](https://github.com/cloudquery/cloudquery/issues/15724)) ([ad750b1](https://github.com/cloudquery/cloudquery/commit/ad750b1530af06353f2225c7d3397af580093687))
* **deps:** Update module golang.org/x/crypto to v0.17.0 [SECURITY] ([#15730](https://github.com/cloudquery/cloudquery/issues/15730)) ([718be50](https://github.com/cloudquery/cloudquery/commit/718be502014ff36aa50cde3a83453b3d6ce15a83))

## [3.3.9](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.8...plugins-destination-bigquery-v3.3.9) (2023-12-12)


### Bug Fixes

* **deps:** Update github.com/gomarkdown/markdown digest to a660076 ([#15517](https://github.com/cloudquery/cloudquery/issues/15517)) ([fa1334c](https://github.com/cloudquery/cloudquery/commit/fa1334c5ce0e157834b0cd676b38af26510fbe43))
* **deps:** Update golang.org/x/exp digest to 6522937 ([#15518](https://github.com/cloudquery/cloudquery/issues/15518)) ([69f9a06](https://github.com/cloudquery/cloudquery/commit/69f9a06754b2feb7c73bd5a80d42fd191c7fdb17))
* **deps:** Update google.golang.org/genproto digest to 3a041ad ([#15519](https://github.com/cloudquery/cloudquery/issues/15519)) ([726ba30](https://github.com/cloudquery/cloudquery/commit/726ba30d1ece590e3cb5de2ef62d202eda61b02d))
* **deps:** Update google.golang.org/genproto/googleapis/api digest to 3a041ad ([#15520](https://github.com/cloudquery/cloudquery/issues/15520)) ([b2a322a](https://github.com/cloudquery/cloudquery/commit/b2a322a5ec5c1945af5a655c759493a879a9be09))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.2 ([#15325](https://github.com/cloudquery/cloudquery/issues/15325)) ([77f2db5](https://github.com/cloudquery/cloudquery/commit/77f2db52634bad6e56d970d55172b08d823b97c9))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.3 ([#15355](https://github.com/cloudquery/cloudquery/issues/15355)) ([d8455e5](https://github.com/cloudquery/cloudquery/commit/d8455e5ca1059746c7aced395e9bc150ea495591))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.0 ([#15509](https://github.com/cloudquery/cloudquery/issues/15509)) ([41c689d](https://github.com/cloudquery/cloudquery/commit/41c689d0835487a8d924bb11c989c231f5e3df7c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.19.1 ([#15539](https://github.com/cloudquery/cloudquery/issues/15539)) ([a298555](https://github.com/cloudquery/cloudquery/commit/a298555343fc7ad483361c2f19c3d39693dab882))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.20.0 ([#15574](https://github.com/cloudquery/cloudquery/issues/15574)) ([317dca4](https://github.com/cloudquery/cloudquery/commit/317dca4182478d6f3789082ae563d9e8bd417d20))

## [3.3.8](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.7...plugins-destination-bigquery-v3.3.8) (2023-11-16)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.4.2 ([#15034](https://github.com/cloudquery/cloudquery/issues/15034)) ([45c2caa](https://github.com/cloudquery/cloudquery/commit/45c2caa345aa33199ad1592bf378a5a839612c6f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.0 ([#15064](https://github.com/cloudquery/cloudquery/issues/15064)) ([9c2db8c](https://github.com/cloudquery/cloudquery/commit/9c2db8cedaec682a89b444db29e8c0fb45989408))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.17.1 ([#15075](https://github.com/cloudquery/cloudquery/issues/15075)) ([151769e](https://github.com/cloudquery/cloudquery/commit/151769e7c02028a04ef0ed280951c000ebb1f9c2))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.0 ([#15132](https://github.com/cloudquery/cloudquery/issues/15132)) ([81ee138](https://github.com/cloudquery/cloudquery/commit/81ee138ff86c4b92c3ec93208e0a7e05af2b0036))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.18.1 ([#15263](https://github.com/cloudquery/cloudquery/issues/15263)) ([a9a39ef](https://github.com/cloudquery/cloudquery/commit/a9a39efe8112a564f21c06ba7627fe6c7ced4cdf))
* **deps:** Update module github.com/docker/docker to v24 [SECURITY] ([#15060](https://github.com/cloudquery/cloudquery/issues/15060)) ([41acd0e](https://github.com/cloudquery/cloudquery/commit/41acd0e4ac63221e90cca89a7137a8685692267d))
* **deps:** Update module google.golang.org/grpc to v1.58.3 [SECURITY] ([#14940](https://github.com/cloudquery/cloudquery/issues/14940)) ([e1addea](https://github.com/cloudquery/cloudquery/commit/e1addeaf58ad965e545a3e068860609dadcffa10))

## [3.3.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.6...plugins-destination-bigquery-v3.3.7) (2023-10-23)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to f46436f ([#14803](https://github.com/cloudquery/cloudquery/issues/14803)) ([f5248d7](https://github.com/cloudquery/cloudquery/commit/f5248d749398ded6a50903e09ecabbb996e94a34))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.3 ([#14679](https://github.com/cloudquery/cloudquery/issues/14679)) ([0513c19](https://github.com/cloudquery/cloudquery/commit/0513c193919f4555d41f22ba2ff66efaaf5fca67))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.16.1 ([#14721](https://github.com/cloudquery/cloudquery/issues/14721)) ([1c7ee1d](https://github.com/cloudquery/cloudquery/commit/1c7ee1dc99d7a9cb3358a83e8d827d59be78cefa))
* Set plugin metadata ([#14715](https://github.com/cloudquery/cloudquery/issues/14715)) ([39935e2](https://github.com/cloudquery/cloudquery/commit/39935e2531c4edbd960d5db91e1027b13d7c0a4f))
* Update plugin-SDK to v4.16.0 ([#14702](https://github.com/cloudquery/cloudquery/issues/14702)) ([0dcb545](https://github.com/cloudquery/cloudquery/commit/0dcb5455a71eaa7d28193b1b2fbcdd184dfad2ab))

## [3.3.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.5...plugins-destination-bigquery-v3.3.6) (2023-10-18)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to d401686 ([#14459](https://github.com/cloudquery/cloudquery/issues/14459)) ([7ce40f8](https://github.com/cloudquery/cloudquery/commit/7ce40f8dcb1e408c385e877e56b5bb78906b10d2))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to dbcb149 ([#14537](https://github.com/cloudquery/cloudquery/issues/14537)) ([68686f4](https://github.com/cloudquery/cloudquery/commit/68686f4e7636db02bddd961e3d75b60d5218ca85))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.6 ([#14475](https://github.com/cloudquery/cloudquery/issues/14475)) ([83fe7ca](https://github.com/cloudquery/cloudquery/commit/83fe7ca2f5fa83bd3219ddde8fe44fcf1d447480))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.8 ([#14503](https://github.com/cloudquery/cloudquery/issues/14503)) ([4056593](https://github.com/cloudquery/cloudquery/commit/40565937cfc12b33048980b55e91a9a60a62bd47))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.2.9 ([#14627](https://github.com/cloudquery/cloudquery/issues/14627)) ([c1d244c](https://github.com/cloudquery/cloudquery/commit/c1d244c95199141ac39a713a3f0577b2fb3bf736))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.3.0 ([#14635](https://github.com/cloudquery/cloudquery/issues/14635)) ([00b380c](https://github.com/cloudquery/cloudquery/commit/00b380c10be1642f737f871ba5588888ed5dd180))
* **deps:** Update module github.com/cloudquery/cloudquery-api-go to v1.4.0 ([#14639](https://github.com/cloudquery/cloudquery/issues/14639)) ([f139c0e](https://github.com/cloudquery/cloudquery/commit/f139c0e9369ef92a3cd874003db40b48e229ab58))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.2 ([#14378](https://github.com/cloudquery/cloudquery/issues/14378)) ([a2e0c46](https://github.com/cloudquery/cloudquery/commit/a2e0c4615af4aa205fa082d3f196ea2dc5ce2445))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.3 ([#14436](https://github.com/cloudquery/cloudquery/issues/14436)) ([d529e2d](https://github.com/cloudquery/cloudquery/commit/d529e2d22da93a234492c4165e7eed1257c5767f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.4 ([#14489](https://github.com/cloudquery/cloudquery/issues/14489)) ([9bb45dc](https://github.com/cloudquery/cloudquery/commit/9bb45dc2dacc2c7a6fbd47538b954f731741809b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.5 ([#14516](https://github.com/cloudquery/cloudquery/issues/14516)) ([2d905bf](https://github.com/cloudquery/cloudquery/commit/2d905bf9ea81556282c8ca27dcc6334606a2e83b))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.14.0 ([#14577](https://github.com/cloudquery/cloudquery/issues/14577)) ([223c4c1](https://github.com/cloudquery/cloudquery/commit/223c4c1df6c432d7f1bf67a48114e417282bcd0f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.0 ([#14622](https://github.com/cloudquery/cloudquery/issues/14622)) ([b497a6b](https://github.com/cloudquery/cloudquery/commit/b497a6bc5645854bd25d4083fd91ec549a7f274f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.15.2 ([#14662](https://github.com/cloudquery/cloudquery/issues/14662)) ([e274fe4](https://github.com/cloudquery/cloudquery/commit/e274fe419f6cacdf62547cd7134f40916e5ddd96))
* **deps:** Update module golang.org/x/net to v0.17.0 [SECURITY] ([#14500](https://github.com/cloudquery/cloudquery/issues/14500)) ([9e603d5](https://github.com/cloudquery/cloudquery/commit/9e603d50d28033ed5bf451e569abc7c25014dbfb))

## [3.3.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.4...plugins-destination-bigquery-v3.3.5) (2023-10-04)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v14 digest to 00efb06 ([#14202](https://github.com/cloudquery/cloudquery/issues/14202)) ([fc8cc62](https://github.com/cloudquery/cloudquery/commit/fc8cc62ed70db157612e88678c123ba6a34b3b3c))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 7ded38b ([#14246](https://github.com/cloudquery/cloudquery/issues/14246)) ([005891e](https://github.com/cloudquery/cloudquery/commit/005891e1892b41235ddb3b102f4bb6dafd48949a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.12.0 ([#14281](https://github.com/cloudquery/cloudquery/issues/14281)) ([85835a9](https://github.com/cloudquery/cloudquery/commit/85835a938bfa58d1b0d320ae17aff5fe7f6cfef2))

## [3.3.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.3...plugins-destination-bigquery-v3.3.4) (2023-09-28)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to ffb7089 ([#13879](https://github.com/cloudquery/cloudquery/issues/13879)) ([f95ced5](https://github.com/cloudquery/cloudquery/commit/f95ced5daa2b123bd71ddff75bd76b3b008790c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.0 ([#13978](https://github.com/cloudquery/cloudquery/issues/13978)) ([2efdf55](https://github.com/cloudquery/cloudquery/commit/2efdf55aed94a14c35c51632ff61ed454caaf5a5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.10.2 ([#13988](https://github.com/cloudquery/cloudquery/issues/13988)) ([aebaddf](https://github.com/cloudquery/cloudquery/commit/aebaddfc5ca0d7574b8cd72e9e074ec612472dbe))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.0 ([#14031](https://github.com/cloudquery/cloudquery/issues/14031)) ([ac7cdc4](https://github.com/cloudquery/cloudquery/commit/ac7cdc4f7d71599dad89b3170bb7bda676984228))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.11.1 ([#14063](https://github.com/cloudquery/cloudquery/issues/14063)) ([5a0ff7b](https://github.com/cloudquery/cloudquery/commit/5a0ff7b67890478c371385b379e0a8ef0c2f4865))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.8.0 ([#13950](https://github.com/cloudquery/cloudquery/issues/13950)) ([15b0b69](https://github.com/cloudquery/cloudquery/commit/15b0b6925932613ed2915a3255b3466f21a5c7bf))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.9.0 ([#13960](https://github.com/cloudquery/cloudquery/issues/13960)) ([f074076](https://github.com/cloudquery/cloudquery/commit/f074076a21dc0b8cadfdc3adb9731473d24d28b1))

## [3.3.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.2...plugins-destination-bigquery-v3.3.3) (2023-09-12)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to 483f6b2 ([#13780](https://github.com/cloudquery/cloudquery/issues/13780)) ([8d31b44](https://github.com/cloudquery/cloudquery/commit/8d31b44f787f42d47f186cdcc4a5739a3a370a5f))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.0 ([#13625](https://github.com/cloudquery/cloudquery/issues/13625)) ([bb5463f](https://github.com/cloudquery/cloudquery/commit/bb5463fb5919f50f1327eecae884b2ab99fb8b34))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.7.1 ([#13713](https://github.com/cloudquery/cloudquery/issues/13713)) ([73004dc](https://github.com/cloudquery/cloudquery/commit/73004dcabd05bf474d8b5960b8c747a894b98560))

## [3.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.1...plugins-destination-bigquery-v3.3.2) (2023-09-05)


### Bug Fixes

* **deps:** Update github.com/99designs/go-keychain digest to 9cf53c8 ([#13561](https://github.com/cloudquery/cloudquery/issues/13561)) ([a170256](https://github.com/cloudquery/cloudquery/commit/a17025657e92b017fe3c8bd37abfaa2354e6e818))
* **deps:** Update github.com/apache/arrow/go/v14 digest to a526ba6 ([#13562](https://github.com/cloudquery/cloudquery/issues/13562)) ([248672b](https://github.com/cloudquery/cloudquery/commit/248672beb020828cde1cb608d5c1ed6d656c777b))
* **deps:** Update github.com/cloudquery/arrow/go/v14 digest to cd3d411 ([#13598](https://github.com/cloudquery/cloudquery/issues/13598)) ([f22bfa6](https://github.com/cloudquery/cloudquery/commit/f22bfa6b2d4fd0caeacf0726ccd307db38f8860c))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.0 ([#13492](https://github.com/cloudquery/cloudquery/issues/13492)) ([c305876](https://github.com/cloudquery/cloudquery/commit/c305876e3d92944aa6c1a26547f786fdc5b50e23))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.6.4 ([#13519](https://github.com/cloudquery/cloudquery/issues/13519)) ([9d25165](https://github.com/cloudquery/cloudquery/commit/9d25165820703844c6de96688d939aa5033608ae))

## [3.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.3.0...plugins-destination-bigquery-v3.3.1) (2023-08-29)


### Bug Fixes

* **deps:** Update `github.com/cloudquery/arrow/go/v13` to `github.com/apache/arrow/go/v14` ([#13341](https://github.com/cloudquery/cloudquery/issues/13341)) ([feb8f87](https://github.com/cloudquery/cloudquery/commit/feb8f87d8d761eb9c49ce84329ad0397f730a918))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 5b83d4f ([#13203](https://github.com/cloudquery/cloudquery/issues/13203)) ([b0a4b8c](https://github.com/cloudquery/cloudquery/commit/b0a4b8ccf7c429bf5a6ed88866865212015b68e4))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.1 ([#13195](https://github.com/cloudquery/cloudquery/issues/13195)) ([a184c37](https://github.com/cloudquery/cloudquery/commit/a184c3786ad49df8564344773e9b96f617ef87a1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.5 ([#13285](https://github.com/cloudquery/cloudquery/issues/13285)) ([e076abd](https://github.com/cloudquery/cloudquery/commit/e076abd9d67813a29ced0c1b7b1664fd728b9ba8))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.6 ([#13345](https://github.com/cloudquery/cloudquery/issues/13345)) ([a995a05](https://github.com/cloudquery/cloudquery/commit/a995a0598a209e0fe3ba09f4ced2a052dc14b67a))
* List handling for multi-row records ([#13263](https://github.com/cloudquery/cloudquery/issues/13263)) ([2dc5d83](https://github.com/cloudquery/cloudquery/commit/2dc5d834fadcbcc410493a9f8d81754507b7dff8))

## [3.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.2.2...plugins-destination-bigquery-v3.3.0) (2023-08-16)


### Features

* Improve error message on table with PKs ([#13135](https://github.com/cloudquery/cloudquery/issues/13135)) ([c730052](https://github.com/cloudquery/cloudquery/commit/c7300523965570461f990fc7aa98ab4b233439c8))

## [3.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.2.1...plugins-destination-bigquery-v3.2.2) (2023-08-15)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to e9683e1 ([#13015](https://github.com/cloudquery/cloudquery/issues/13015)) ([6557696](https://github.com/cloudquery/cloudquery/commit/65576966d3bd14297499a5b85d3b4fc2c7918df3))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.4.0 ([#12850](https://github.com/cloudquery/cloudquery/issues/12850)) ([0861200](https://github.com/cloudquery/cloudquery/commit/086120054b45213947e95be954ba6164b9cf6587))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.5.0 ([#13068](https://github.com/cloudquery/cloudquery/issues/13068)) ([7bb0e4b](https://github.com/cloudquery/cloudquery/commit/7bb0e4ba654971726e16a6a501393e3831170307))

## [3.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.2.0...plugins-destination-bigquery-v3.2.1) (2023-08-08)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v13 digest to 112f949 ([#12659](https://github.com/cloudquery/cloudquery/issues/12659)) ([48d73a9](https://github.com/cloudquery/cloudquery/commit/48d73a93e678994f43171c363f5a75c29547b0b9))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 3452eb0 ([#12595](https://github.com/cloudquery/cloudquery/issues/12595)) ([c1c0949](https://github.com/cloudquery/cloudquery/commit/c1c09490b17f2e64435e05d745890cdb8b22310d))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f53878d ([#12778](https://github.com/cloudquery/cloudquery/issues/12778)) ([6f5d58e](https://github.com/cloudquery/cloudquery/commit/6f5d58e3b84d3c76b1d1a3d6c5a488f77995a057))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.4 ([#12725](https://github.com/cloudquery/cloudquery/issues/12725)) ([42e472f](https://github.com/cloudquery/cloudquery/commit/42e472f6be7eacd78375ded37bea9352c8afa890))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.6 ([#12799](https://github.com/cloudquery/cloudquery/issues/12799)) ([fb0e0d7](https://github.com/cloudquery/cloudquery/commit/fb0e0d75ab010f421c834e58d93676de76fcb423))

## [3.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.1.1...plugins-destination-bigquery-v3.2.0) (2023-07-25)


### Features

* **bigquery:** Add `endpoint` for local testing ([#12435](https://github.com/cloudquery/cloudquery/issues/12435)) ([98e7dfb](https://github.com/cloudquery/cloudquery/commit/98e7dfb58f7508460425523f4948dc79b5c8cef7)), closes [#12131](https://github.com/cloudquery/cloudquery/issues/12131)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 10df4b9 ([#12443](https://github.com/cloudquery/cloudquery/issues/12443)) ([e385283](https://github.com/cloudquery/cloudquery/commit/e38528309f862f37bc7e278f9b69cf92d5aa5bd5))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.3 ([#12307](https://github.com/cloudquery/cloudquery/issues/12307)) ([8f14e4d](https://github.com/cloudquery/cloudquery/commit/8f14e4de7bf4d4c833f501135ea0610916a42f8b))

## [3.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.1.0...plugins-destination-bigquery-v3.1.1) (2023-07-18)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0a52533 ([#12091](https://github.com/cloudquery/cloudquery/issues/12091)) ([927cefa](https://github.com/cloudquery/cloudquery/commit/927cefa943ec3969a2ec39b628bc1eba545a2108))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8e2219b ([#12220](https://github.com/cloudquery/cloudquery/issues/12220)) ([24e8fb5](https://github.com/cloudquery/cloudquery/commit/24e8fb588740896fe11a660e8b80231e741b753c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to a2a76eb ([#12104](https://github.com/cloudquery/cloudquery/issues/12104)) ([311f474](https://github.com/cloudquery/cloudquery/commit/311f4749af2491a606f29483190717a5fe238da6))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.7.0 ([#12166](https://github.com/cloudquery/cloudquery/issues/12166)) ([94390dd](https://github.com/cloudquery/cloudquery/commit/94390dde19d0c37fee9d035219d62f6ae7edb127))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.1.0 ([#12174](https://github.com/cloudquery/cloudquery/issues/12174)) ([80f0289](https://github.com/cloudquery/cloudquery/commit/80f02892a4cf876c4bf4dd4fd9367afb3770ad26))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.1.1 ([#12185](https://github.com/cloudquery/cloudquery/issues/12185)) ([cfaff16](https://github.com/cloudquery/cloudquery/commit/cfaff16d89800235b6e3015eeb6957d5783d1393))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.0 ([#12256](https://github.com/cloudquery/cloudquery/issues/12256)) ([eaec331](https://github.com/cloudquery/cloudquery/commit/eaec33165345ad51fdb6ddbffbf8a1199ebd6384))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v4 to v4.2.1 ([#12272](https://github.com/cloudquery/cloudquery/issues/12272)) ([557ca69](https://github.com/cloudquery/cloudquery/commit/557ca69a7dee9dabb80e6afb6f41f205fd8a80d8))
* **deps:** Upgrade destination plugins to SDK v4.0.0 release ([#12137](https://github.com/cloudquery/cloudquery/issues/12137)) ([bf48760](https://github.com/cloudquery/cloudquery/commit/bf48760eef9fe7ce24d73f54bd25da72287a2ed4))

## [3.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.0.2...plugins-destination-bigquery-v3.1.0) (2023-07-06)


### Features

* **bigquery:** Update to SDK V4 ([#11773](https://github.com/cloudquery/cloudquery/issues/11773)) ([b7d9f92](https://github.com/cloudquery/cloudquery/commit/b7d9f927c7f70fa7b6f1a18a50526897d4e8043c))


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v13 digest to 5a06b2e ([#11857](https://github.com/cloudquery/cloudquery/issues/11857)) ([43c2f5f](https://github.com/cloudquery/cloudquery/commit/43c2f5f3a893e5286f67c4943a9d1bc2736e2aeb))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0656028 ([#11739](https://github.com/cloudquery/cloudquery/issues/11739)) ([7a6ad49](https://github.com/cloudquery/cloudquery/commit/7a6ad49e8402d51e914d6fdc444956c89db91ad3))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 1e68c51 ([#11637](https://github.com/cloudquery/cloudquery/issues/11637)) ([46043bc](https://github.com/cloudquery/cloudquery/commit/46043bce410f86ba42390a6b190f9232fc2a1ded))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 43638cb ([#11672](https://github.com/cloudquery/cloudquery/issues/11672)) ([3c60bbb](https://github.com/cloudquery/cloudquery/commit/3c60bbbb0233b17f934583766938780745145864))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 4d76231 ([#11532](https://github.com/cloudquery/cloudquery/issues/11532)) ([6f04233](https://github.com/cloudquery/cloudquery/commit/6f042333acbd2506f7800ccb89a8c5cbfb7ad8d4))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8366a22 ([#11717](https://github.com/cloudquery/cloudquery/issues/11717)) ([8eeff5b](https://github.com/cloudquery/cloudquery/commit/8eeff5b17486d72845f830b99983f950fee7f5a0))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 95d3199 ([#11708](https://github.com/cloudquery/cloudquery/issues/11708)) ([03f214f](https://github.com/cloudquery/cloudquery/commit/03f214f3dfd719b74ce9eb698ba255a8cf7528c7))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to b0832be ([#11651](https://github.com/cloudquery/cloudquery/issues/11651)) ([71e8c29](https://github.com/cloudquery/cloudquery/commit/71e8c29624494a3e1cd104e46266a610ce57c83c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to d864719 ([#11611](https://github.com/cloudquery/cloudquery/issues/11611)) ([557a290](https://github.com/cloudquery/cloudquery/commit/557a2903af272b8e2e4c9eebb36e39cd8a41a805))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to df3b664 ([#11882](https://github.com/cloudquery/cloudquery/issues/11882)) ([9635b22](https://github.com/cloudquery/cloudquery/commit/9635b22b10a2cd9ca0f91819cffb7f4ba75dc2d9))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f060192 ([#11730](https://github.com/cloudquery/cloudquery/issues/11730)) ([c7019c2](https://github.com/cloudquery/cloudquery/commit/c7019c26c311f29b66c90fc5d461a0daf71d191c))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to f0dffc6 ([#11689](https://github.com/cloudquery/cloudquery/issues/11689)) ([18ac0e9](https://github.com/cloudquery/cloudquery/commit/18ac0e9dbef31d06701f1f13d263ad840ac60c5e))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.1.0 ([#11665](https://github.com/cloudquery/cloudquery/issues/11665)) ([d8947c9](https://github.com/cloudquery/cloudquery/commit/d8947c9efa6ab8bf3952ad9d929e8ed81f2dea55))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.0 ([#11720](https://github.com/cloudquery/cloudquery/issues/11720)) ([7ef521d](https://github.com/cloudquery/cloudquery/commit/7ef521db1423c6f0de197b08c73adf22c896f999))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.2.1 ([#11722](https://github.com/cloudquery/cloudquery/issues/11722)) ([309be72](https://github.com/cloudquery/cloudquery/commit/309be7276d7de157013c281b6fb3934513898b3f))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.3 ([#11726](https://github.com/cloudquery/cloudquery/issues/11726)) ([f0ca611](https://github.com/cloudquery/cloudquery/commit/f0ca61195014bde707761a15efa27a92955b59db))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.3.4 ([#11753](https://github.com/cloudquery/cloudquery/issues/11753)) ([cd4fe1c](https://github.com/cloudquery/cloudquery/commit/cd4fe1c54f85f8511252bebd5671361618ddb0d3))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.5.0 ([#11850](https://github.com/cloudquery/cloudquery/issues/11850)) ([3255857](https://github.com/cloudquery/cloudquery/commit/3255857938bf16862d52491f5c2a8a0fa53faef0))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.6.0 ([#11916](https://github.com/cloudquery/cloudquery/issues/11916)) ([421e752](https://github.com/cloudquery/cloudquery/commit/421e7529360965175c8d156ff006d2b703ee9da2))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.10.6 ([#11473](https://github.com/cloudquery/cloudquery/issues/11473)) ([7272133](https://github.com/cloudquery/cloudquery/commit/72721336632e127dd37de4541f2f503bf4f73fb6))
* **postgresql:** Rerun release please ([#12002](https://github.com/cloudquery/cloudquery/issues/12002)) ([9d12843](https://github.com/cloudquery/cloudquery/commit/9d12843462d1019d26bc239f8f928bf5f62940cf))

## [3.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.0.1...plugins-destination-bigquery-v3.0.2) (2023-06-13)


### Bug Fixes

* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 0f7bd3b ([#11412](https://github.com/cloudquery/cloudquery/issues/11412)) ([dd1e2e8](https://github.com/cloudquery/cloudquery/commit/dd1e2e892d95515fd7332339262abaefd2a256c5))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 7f6aaff ([#11432](https://github.com/cloudquery/cloudquery/issues/11432)) ([55dfebc](https://github.com/cloudquery/cloudquery/commit/55dfebc064608fb47caaf3b8e68c8002de8a7dc3))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 8f72077 ([#11395](https://github.com/cloudquery/cloudquery/issues/11395)) ([d91fc5c](https://github.com/cloudquery/cloudquery/commit/d91fc5ce24f64c29fff6988b19ec2c2775cc379b))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 90670b8 ([#11279](https://github.com/cloudquery/cloudquery/issues/11279)) ([a6cdc91](https://github.com/cloudquery/cloudquery/commit/a6cdc912e4b38a3faf798c5147a986ffe2539643))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to b359e74 ([#11405](https://github.com/cloudquery/cloudquery/issues/11405)) ([5d92765](https://github.com/cloudquery/cloudquery/commit/5d927659bd4f7c445a0e312487f1655ffb9a60f6))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to d8eacf8 ([#11449](https://github.com/cloudquery/cloudquery/issues/11449)) ([742dafd](https://github.com/cloudquery/cloudquery/commit/742dafd5bf5cdc8facb94fda5de1d84c88897cbd))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to e258cfb ([#11391](https://github.com/cloudquery/cloudquery/issues/11391)) ([eacbe9a](https://github.com/cloudquery/cloudquery/commit/eacbe9ad3ea16d88f27c4593fa2774574ac8fe4e))

## [3.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v3.0.0...plugins-destination-bigquery-v3.0.1) (2023-06-06)


### Bug Fixes

* **deps:** Update github.com/apache/arrow/go/v13 digest to e07e22c ([#11151](https://github.com/cloudquery/cloudquery/issues/11151)) ([5083cf7](https://github.com/cloudquery/cloudquery/commit/5083cf720f0ae98e07448ba2ae1116048e2d3a90))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 20b0de9 ([#11199](https://github.com/cloudquery/cloudquery/issues/11199)) ([dc3565d](https://github.com/cloudquery/cloudquery/commit/dc3565d3fd6a640d9d10b4fd3a7fe6009a9d02a5))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to 88d5dc2 ([#11226](https://github.com/cloudquery/cloudquery/issues/11226)) ([9f306bc](https://github.com/cloudquery/cloudquery/commit/9f306bcaf3833b4611f0df5c50277be43aa19cbb))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to a7aad4c ([#11184](https://github.com/cloudquery/cloudquery/issues/11184)) ([8a0822e](https://github.com/cloudquery/cloudquery/commit/8a0822e31fc0eef99de2cdd2bd6d7e4c8b4131bf))
* **deps:** Update github.com/cloudquery/arrow/go/v13 digest to c67fb39 ([#11169](https://github.com/cloudquery/cloudquery/issues/11169)) ([dcb0f92](https://github.com/cloudquery/cloudquery/commit/dcb0f9296a770a5cc2eb6bffd6b1ee30fbccb5dc))
* **deps:** Update golang.org/x/exp digest to 2e198f4 ([#11155](https://github.com/cloudquery/cloudquery/issues/11155)) ([c46c62b](https://github.com/cloudquery/cloudquery/commit/c46c62b68692f527485d7f4b84265abc5dc1142c))
* **deps:** Update google.golang.org/genproto digest to e85fd2c ([#11156](https://github.com/cloudquery/cloudquery/issues/11156)) ([dbe7e92](https://github.com/cloudquery/cloudquery/commit/dbe7e9293d693a6821570e0e0b80202a936b6d3c))
* **deps:** Update module github.com/cloudquery/plugin-pb-go to v1.0.9 ([#11240](https://github.com/cloudquery/cloudquery/issues/11240)) ([f92cd4b](https://github.com/cloudquery/cloudquery/commit/f92cd4bfe3c3d0088964d52ab9cd01ca4cf622e1))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.10.3 ([#11221](https://github.com/cloudquery/cloudquery/issues/11221)) ([e3925ab](https://github.com/cloudquery/cloudquery/commit/e3925ab42a2ac2ab525a55e8073c924cabfd565a))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.10.4 ([#11244](https://github.com/cloudquery/cloudquery/issues/11244)) ([8fceef6](https://github.com/cloudquery/cloudquery/commit/8fceef6f9041e173923555d8ff221cfe83b424c2))
* **deps:** Update module github.com/cloudquery/plugin-sdk/v3 to v3.6.7 ([#11043](https://github.com/cloudquery/cloudquery/issues/11043)) ([3c6d885](https://github.com/cloudquery/cloudquery/commit/3c6d885c3d201b0b39cbc1406c6e54a57ec5ed5f))

## [3.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.6...plugins-destination-bigquery-v3.0.0) (2023-05-24)


### ⚠ BREAKING CHANGES

* This release introduces an internal change to our type system to use [Apache Arrow](https://arrow.apache.org/). This should not have any visible breaking changes, however due to the size of the change we are introducing it under a major version bump to communicate that it might have some bugs that we weren't able to catch during our internal tests. If you encounter an issue during the upgrade, please submit a [bug report](https://github.com/cloudquery/cloudquery/issues/new/choose).

### Features

* **deps:** Upgrade to Apache Arrow v13 (latest `cqmain`) ([#10605](https://github.com/cloudquery/cloudquery/issues/10605)) ([a55da3d](https://github.com/cloudquery/cloudquery/commit/a55da3dbefafdc68a6bda2d5f1d334d12dd97b97))
* Update to use [Apache Arrow](https://arrow.apache.org/) type system ([1583df6](https://github.com/cloudquery/cloudquery/commit/1583df68bbb4665795ebfc99ca2ee5c3f752b505))


### Bug Fixes

* Use NUMERIC for uint64 ([#10907](https://github.com/cloudquery/cloudquery/issues/10907)) ([649420f](https://github.com/cloudquery/cloudquery/commit/649420f5f2127a3f2f0eb7e6a013b803e8719422))

## [2.2.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.5...plugins-destination-bigquery-v2.2.6) (2023-04-25)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.45.0 ([#9863](https://github.com/cloudquery/cloudquery/issues/9863)) ([2799d62](https://github.com/cloudquery/cloudquery/commit/2799d62518283ac304beecda9478f8f2db43cdc5))

## [2.2.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.4...plugins-destination-bigquery-v2.2.5) (2023-04-04)


### Bug Fixes

* **deps:** Update golang.org/x/exp digest to 10a5072 ([#9587](https://github.com/cloudquery/cloudquery/issues/9587)) ([31f913f](https://github.com/cloudquery/cloudquery/commit/31f913f8e3538a2ba41b089bb11eae78aaf42ab2))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.1 ([#9520](https://github.com/cloudquery/cloudquery/issues/9520)) ([202c31b](https://github.com/cloudquery/cloudquery/commit/202c31b2788c3df35b5df7d07fdc750f92e7bb23))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.2 ([#9661](https://github.com/cloudquery/cloudquery/issues/9661)) ([a27dc84](https://github.com/cloudquery/cloudquery/commit/a27dc84a9b67b68b5b75b04dd3afe13e2c556082))
* **deps:** Update module github.com/mattn/go-isatty to v0.0.18 ([#9609](https://github.com/cloudquery/cloudquery/issues/9609)) ([5b2908e](https://github.com/cloudquery/cloudquery/commit/5b2908e8260c6e48f8c5fd6b8bd6c772f0c779d1))

## [2.2.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.3...plugins-destination-bigquery-v2.2.4) (2023-03-21)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.44.0 ([#9167](https://github.com/cloudquery/cloudquery/issues/9167)) ([49d6477](https://github.com/cloudquery/cloudquery/commit/49d647730a85ea6fae51e97194ba61c0625d1331))

## [2.2.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.2...plugins-destination-bigquery-v2.2.3) (2023-03-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.43.0 ([#8949](https://github.com/cloudquery/cloudquery/issues/8949)) ([31dfc63](https://github.com/cloudquery/cloudquery/commit/31dfc634850b699ba7bb7876399270a7367d6c7e))

## [2.2.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.1...plugins-destination-bigquery-v2.2.2) (2023-03-07)


### Bug Fixes

* **deps:** Update module cloud.google.com/go to v0.110.0 ([#8628](https://github.com/cloudquery/cloudquery/issues/8628)) ([eb755b8](https://github.com/cloudquery/cloudquery/commit/eb755b82563a1068abd619cbe6b0004e0af5846b))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.41.0 ([#8682](https://github.com/cloudquery/cloudquery/issues/8682)) ([ea9d065](https://github.com/cloudquery/cloudquery/commit/ea9d065ae9f77c6dd990570974630ae6ac3f153e))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.42.0 ([#8725](https://github.com/cloudquery/cloudquery/issues/8725)) ([b83b277](https://github.com/cloudquery/cloudquery/commit/b83b277a2421d1caf46a26c3229041b27a3da148))
* **deps:** Update module github.com/googleapis/enterprise-certificate-proxy to v0.2.3 ([#8571](https://github.com/cloudquery/cloudquery/issues/8571)) ([3ea55e8](https://github.com/cloudquery/cloudquery/commit/3ea55e8cf1ce27f9637b0d7825655a2b00d4ad4c))
* **deps:** Update module github.com/stretchr/testify to v1.8.2 ([#8599](https://github.com/cloudquery/cloudquery/issues/8599)) ([2ec8086](https://github.com/cloudquery/cloudquery/commit/2ec808677328410cc96c97a693ef65022d314c32))

## [2.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.2.0...plugins-destination-bigquery-v2.2.1) (2023-02-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.39.1 ([#8371](https://github.com/cloudquery/cloudquery/issues/8371)) ([e3274c1](https://github.com/cloudquery/cloudquery/commit/e3274c109739bc107387627d340a713470c3a3c1))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.40.0 ([#8401](https://github.com/cloudquery/cloudquery/issues/8401)) ([4cf36d6](https://github.com/cloudquery/cloudquery/commit/4cf36d68684f37c0407332930766c1ba60807a93))

## [2.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.7...plugins-destination-bigquery-v2.2.0) (2023-02-22)


### Features

* **deps:** Update BigQuery plugin-sdk to v1.39.0 ([#8230](https://github.com/cloudquery/cloudquery/issues/8230)) ([295bc90](https://github.com/cloudquery/cloudquery/commit/295bc90a1d61af20f211e7c07462327adf0af292))

## [2.1.7](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.6...plugins-destination-bigquery-v2.1.7) (2023-02-21)


### Bug Fixes

* **deps:** Update module golang.org/x/net to v0.7.0 [SECURITY] ([#8176](https://github.com/cloudquery/cloudquery/issues/8176)) ([fc4cef8](https://github.com/cloudquery/cloudquery/commit/fc4cef86dce4ca76ca8397e897ab744e48975834))

## [2.1.6](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.5...plugins-destination-bigquery-v2.1.6) (2023-02-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.1 ([#8008](https://github.com/cloudquery/cloudquery/issues/8008)) ([c47aac0](https://github.com/cloudquery/cloudquery/commit/c47aac0b5e3190a04299713651b97e360043911f))

## [2.1.5](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.4...plugins-destination-bigquery-v2.1.5) (2023-02-14)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.36.0 ([#7809](https://github.com/cloudquery/cloudquery/issues/7809)) ([c85a9cb](https://github.com/cloudquery/cloudquery/commit/c85a9cb697477520e94a1fd260c56b89da62fc87))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.37.0 ([#7933](https://github.com/cloudquery/cloudquery/issues/7933)) ([dc9cffb](https://github.com/cloudquery/cloudquery/commit/dc9cffbf37bbc6fae73a20bf47e6bbf17e74d1f9))

## [2.1.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.3...plugins-destination-bigquery-v2.1.4) (2023-02-07)


### Bug Fixes

* **deps:** Update google.golang.org/genproto digest to 1c01626 ([#7533](https://github.com/cloudquery/cloudquery/issues/7533)) ([c549c27](https://github.com/cloudquery/cloudquery/commit/c549c275077f1cdfb9df0b3f3c129cbf0b150552))
* **deps:** Update module cloud.google.com/go to v0.109.0 ([#7584](https://github.com/cloudquery/cloudquery/issues/7584)) ([f95de44](https://github.com/cloudquery/cloudquery/commit/f95de44b6c8392c4b572444f1cb80f3e7e8febda))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.0 ([#7595](https://github.com/cloudquery/cloudquery/issues/7595)) ([c5adc75](https://github.com/cloudquery/cloudquery/commit/c5adc750d4b0242563997c04c582f8da27913095))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.33.1 ([#7614](https://github.com/cloudquery/cloudquery/issues/7614)) ([2fe665c](https://github.com/cloudquery/cloudquery/commit/2fe665cdd80d88c5699bb203bd7accd604dfba99))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.34.0 ([#7719](https://github.com/cloudquery/cloudquery/issues/7719)) ([6a33085](https://github.com/cloudquery/cloudquery/commit/6a33085c75adcf2387f7bbb5aa4f7a84ce7e2957))

## [2.1.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.2...plugins-destination-bigquery-v2.1.3) (2023-01-31)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.29.0 ([#7121](https://github.com/cloudquery/cloudquery/issues/7121)) ([b7441c9](https://github.com/cloudquery/cloudquery/commit/b7441c93c274ae3a6009474a2b28f44a172dd6dc))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.30.0 ([#7222](https://github.com/cloudquery/cloudquery/issues/7222)) ([73ca21c](https://github.com/cloudquery/cloudquery/commit/73ca21c4259545f7e949c9d780d8184db475d2ac))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.31.0 ([#7228](https://github.com/cloudquery/cloudquery/issues/7228)) ([36e8549](https://github.com/cloudquery/cloudquery/commit/36e8549f722658d909865723630fad1b2821db62))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.32.0 ([#7334](https://github.com/cloudquery/cloudquery/issues/7334)) ([b684122](https://github.com/cloudquery/cloudquery/commit/b68412222219f9ca160c0753290709d52de7fcd6))

## [2.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.1...plugins-destination-bigquery-v2.1.2) (2023-01-24)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.28.0 ([#7009](https://github.com/cloudquery/cloudquery/issues/7009)) ([12ac005](https://github.com/cloudquery/cloudquery/commit/12ac005428a355d06a5939fbe06a82d49533e662))

## [2.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.1.0...plugins-destination-bigquery-v2.1.1) (2023-01-17)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.2 ([#6695](https://github.com/cloudquery/cloudquery/issues/6695)) ([694ab9f](https://github.com/cloudquery/cloudquery/commit/694ab9f3e20473146e3620d7b03bb17eb259d697))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.0 ([#6745](https://github.com/cloudquery/cloudquery/issues/6745)) ([9c41854](https://github.com/cloudquery/cloudquery/commit/9c418547c3bbff97449765e337182230fb5e40d5))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.25.1 ([#6805](https://github.com/cloudquery/cloudquery/issues/6805)) ([9da0ce2](https://github.com/cloudquery/cloudquery/commit/9da0ce283f50410eb9274375ec1d22131a80d937))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.26.0 ([#6839](https://github.com/cloudquery/cloudquery/issues/6839)) ([6ccda8d](https://github.com/cloudquery/cloudquery/commit/6ccda8d0bc6e7ce75f4a64a18911e349ccaac277))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.27.0 ([#6856](https://github.com/cloudquery/cloudquery/issues/6856)) ([545799b](https://github.com/cloudquery/cloudquery/commit/545799bb0481087e187b5f27c88f5dde9c99f2f0))

## [2.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.0.4...plugins-destination-bigquery-v2.1.0) (2023-01-10)


### Features

* **bigquery:** Add call to action to type change error message ([#6644](https://github.com/cloudquery/cloudquery/issues/6644)) ([9daa552](https://github.com/cloudquery/cloudquery/commit/9daa5522f07b300d63deaeca62b4eb710cb1d5a0))
* **bigquery:** Add table name to auto migrate error messages ([#6638](https://github.com/cloudquery/cloudquery/issues/6638)) ([e5edf0d](https://github.com/cloudquery/cloudquery/commit/e5edf0d284adbcce9c708977c417051c0da5f732))

## [2.0.4](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.0.3...plugins-destination-bigquery-v2.0.4) (2023-01-10)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.24.1 ([#6553](https://github.com/cloudquery/cloudquery/issues/6553)) ([392b848](https://github.com/cloudquery/cloudquery/commit/392b848b3124f9cf28f6234fdb9a43d671069879))

## [2.0.3](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.0.2...plugins-destination-bigquery-v2.0.3) (2023-01-09)


### Bug Fixes

* **bigquery:** Implement some mitigations for Bigquery data and metadata delays ([#6381](https://github.com/cloudquery/cloudquery/issues/6381)) ([ec1d132](https://github.com/cloudquery/cloudquery/commit/ec1d132529824d16682a92a83ee326fcba939efc))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.22.0 ([#6516](https://github.com/cloudquery/cloudquery/issues/6516)) ([b7e4e73](https://github.com/cloudquery/cloudquery/commit/b7e4e737a5f4d8f254960426ea8ba555d8f9b944))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.23.0 ([#6522](https://github.com/cloudquery/cloudquery/issues/6522)) ([ce24f1d](https://github.com/cloudquery/cloudquery/commit/ce24f1d64394cbb5ab07dcaa4af66c53f77f700f))
* **deps:** Update plugin-sdk to v1.21.0 for destinations ([#6419](https://github.com/cloudquery/cloudquery/issues/6419)) ([f3b989f](https://github.com/cloudquery/cloudquery/commit/f3b989f7cbe335481dc01ad2a56cf7eff48e01d5))
* Set batch size bytes limit in BigQuery ([#6439](https://github.com/cloudquery/cloudquery/issues/6439)) ([2f73cab](https://github.com/cloudquery/cloudquery/commit/2f73cabcdd93b4302f33442f070e7c352a381ee4))

## [2.0.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.0.1...plugins-destination-bigquery-v2.0.2) (2023-01-05)


### Bug Fixes

* **bigquery:** Migrations: ignore extra columns in the table ([#6370](https://github.com/cloudquery/cloudquery/issues/6370)) ([cab6e1e](https://github.com/cloudquery/cloudquery/commit/cab6e1e7e85ecf0aee19d6db4547261cdb7c9b19))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.18.0 ([#6339](https://github.com/cloudquery/cloudquery/issues/6339)) ([158365a](https://github.com/cloudquery/cloudquery/commit/158365a78dfa4389074f716a0f581f18fedc1080))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.19.0 ([#6363](https://github.com/cloudquery/cloudquery/issues/6363)) ([ae6967c](https://github.com/cloudquery/cloudquery/commit/ae6967c22002c554a083f444eb611ac3e6d2698f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.20.0 ([#6376](https://github.com/cloudquery/cloudquery/issues/6376)) ([d6187ec](https://github.com/cloudquery/cloudquery/commit/d6187ec584f13be4fe9362dd393385b19d386113))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.21.0 ([#6382](https://github.com/cloudquery/cloudquery/issues/6382)) ([5baea40](https://github.com/cloudquery/cloudquery/commit/5baea40d2aec4e807db839c928be2e037d572bef))

## [2.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v2.0.0...plugins-destination-bigquery-v2.0.1) (2023-01-03)


### Bug Fixes

* **deps:** Update github.com/golang/groupcache digest to 41bb18b ([#6191](https://github.com/cloudquery/cloudquery/issues/6191)) ([5c6c0aa](https://github.com/cloudquery/cloudquery/commit/5c6c0aa574b21a27173b52ce6fd294acf8c0ae2d))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.1 ([#6214](https://github.com/cloudquery/cloudquery/issues/6214)) ([53b2415](https://github.com/cloudquery/cloudquery/commit/53b241508d7511d4b5fa74cc4262d180c1e6df66))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.17.2 ([#6260](https://github.com/cloudquery/cloudquery/issues/6260)) ([805972a](https://github.com/cloudquery/cloudquery/commit/805972aa67ce54e3358501c6b7ee5d85e5f65cac))

## [2.0.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.3.2...plugins-destination-bigquery-v2.0.0) (2022-12-29)


### ⚠ BREAKING CHANGES

* **bigquery-spec:** Move `batch_size` from the plugin spec to the top level spec ([#6092](https://github.com/cloudquery/cloudquery/issues/6092))

### Bug Fixes

* **bigquery-spec:** Move `batch_size` from the plugin spec to the top level spec ([#6092](https://github.com/cloudquery/cloudquery/issues/6092)) ([a1d706e](https://github.com/cloudquery/cloudquery/commit/a1d706e839d3c81d5cb2cbb5971bdbe05a25288e))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.16.0 ([#6098](https://github.com/cloudquery/cloudquery/issues/6098)) ([7bacdf3](https://github.com/cloudquery/cloudquery/commit/7bacdf3364716eab08fa1a84ae4047b42edeee7e))

## [1.3.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.3.1...plugins-destination-bigquery-v1.3.2) (2022-12-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.0 ([#6071](https://github.com/cloudquery/cloudquery/issues/6071)) ([684b525](https://github.com/cloudquery/cloudquery/commit/684b525aaa285fcae70dd87af56679c1205adebe))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.15.1 ([#6079](https://github.com/cloudquery/cloudquery/issues/6079)) ([650659c](https://github.com/cloudquery/cloudquery/commit/650659c3c6766df571868e2ec3a2007cb76696eb))

## [1.3.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.3.0...plugins-destination-bigquery-v1.3.1) (2022-12-28)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.14.0 ([#6025](https://github.com/cloudquery/cloudquery/issues/6025)) ([35b2cfc](https://github.com/cloudquery/cloudquery/commit/35b2cfc7fc7bcdaceb7ee674e3a17f0f5673b366))

## [1.3.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.2.1...plugins-destination-bigquery-v1.3.0) (2022-12-23)


### Features

* **destinations:** Migrate to managed batching SDK ([#5805](https://github.com/cloudquery/cloudquery/issues/5805)) ([2f130c1](https://github.com/cloudquery/cloudquery/commit/2f130c12c6e83ccd8a2d036ab5c47b55e2fb5280))

## [1.2.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.2.0...plugins-destination-bigquery-v1.2.1) (2022-12-20)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.6 ([#5790](https://github.com/cloudquery/cloudquery/issues/5790)) ([8e2663c](https://github.com/cloudquery/cloudquery/commit/8e2663c17c3347afd5e53f665462adc3e709c96c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.7 ([#5797](https://github.com/cloudquery/cloudquery/issues/5797)) ([15da529](https://github.com/cloudquery/cloudquery/commit/15da5294786fa2656228ca5bbc48ef1fc44e486b))

## [1.2.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.1.2...plugins-destination-bigquery-v1.2.0) (2022-12-16)


### Features

* **bigquery:** Add configurable batch size ([#5681](https://github.com/cloudquery/cloudquery/issues/5681)) ([17e110a](https://github.com/cloudquery/cloudquery/commit/17e110a54c2842eb4f89188f6e97b11624c3f5f6))


### Bug Fixes

* **bigquery:** BQ batch size ([#5684](https://github.com/cloudquery/cloudquery/issues/5684)) ([5288b47](https://github.com/cloudquery/cloudquery/commit/5288b47c71ca197cba773dc9adc5409a865aa19f))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.2 ([#5583](https://github.com/cloudquery/cloudquery/issues/5583)) ([d721c4e](https://github.com/cloudquery/cloudquery/commit/d721c4e06b8a97b5373215aca0e4ed64942ac489))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.3 ([#5639](https://github.com/cloudquery/cloudquery/issues/5639)) ([6452d0e](https://github.com/cloudquery/cloudquery/commit/6452d0ed5a44abad9d7530af6e79cde6504d0c4c))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.4 ([#5649](https://github.com/cloudquery/cloudquery/issues/5649)) ([b4aa889](https://github.com/cloudquery/cloudquery/commit/b4aa889e396db3b0887d1684e4bc07da6050af43))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.5 ([#5661](https://github.com/cloudquery/cloudquery/issues/5661)) ([b354b8a](https://github.com/cloudquery/cloudquery/commit/b354b8a3683fa2bc918c1002afac487427d65a5f))

## [1.1.2](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.1.1...plugins-destination-bigquery-v1.1.2) (2022-12-13)


### Bug Fixes

* BigQuery destination: wait for table migrations to complete ([#5544](https://github.com/cloudquery/cloudquery/issues/5544)) ([712ee39](https://github.com/cloudquery/cloudquery/commit/712ee399368a629e0d86809d117e081321567480))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.12.0 ([#5539](https://github.com/cloudquery/cloudquery/issues/5539)) ([fb71293](https://github.com/cloudquery/cloudquery/commit/fb71293d5cfe1b2ef32ba83d604ac3c48e662bce))
* Fix deadlock in BigQuery destination if error occurs during write ([#5550](https://github.com/cloudquery/cloudquery/issues/5550)) ([e087095](https://github.com/cloudquery/cloudquery/commit/e087095f3f4c32401ca4b7d18e8599b6f589924f))

## [1.1.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.1.0...plugins-destination-bigquery-v1.1.1) (2022-12-09)


### Bug Fixes

* Fix BigQuery JSON credential loading and allow users to set dataset location in config ([#5527](https://github.com/cloudquery/cloudquery/issues/5527)) ([446e486](https://github.com/cloudquery/cloudquery/commit/446e48648ea7d6e4136e10bec8e260a5efa76c0b))

## [1.1.0](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.0.1...plugins-destination-bigquery-v1.1.0) (2022-12-08)


### Features

* Support service account keys in BigQuery destination ([#5508](https://github.com/cloudquery/cloudquery/issues/5508)) ([5059ecc](https://github.com/cloudquery/cloudquery/commit/5059ecca76b1e186024ac4d582c2ef83f7c12e51))


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.1 ([#5458](https://github.com/cloudquery/cloudquery/issues/5458)) ([58b7432](https://github.com/cloudquery/cloudquery/commit/58b74321cd253c9a843c8c103f324abb93952195))
* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.2 ([#5497](https://github.com/cloudquery/cloudquery/issues/5497)) ([c1876cf](https://github.com/cloudquery/cloudquery/commit/c1876cf793b43d825a25fb3c9ba4996e4b09964f))

## [1.0.1](https://github.com/cloudquery/cloudquery/compare/plugins-destination-bigquery-v1.0.0...plugins-destination-bigquery-v1.0.1) (2022-12-06)


### Bug Fixes

* **deps:** Update module github.com/cloudquery/plugin-sdk to v1.11.0 ([#5416](https://github.com/cloudquery/cloudquery/issues/5416)) ([2e7ca35](https://github.com/cloudquery/cloudquery/commit/2e7ca35922fdb14fd717f582aaaa9693dae2ef4c))

## 1.0.0 (2022-12-02)


### Features

* BigQuery destination plugin ([#5102](https://github.com/cloudquery/cloudquery/issues/5102)) ([865fe06](https://github.com/cloudquery/cloudquery/commit/865fe067a769f98eb6b4bcb651541dde4ec39851))
