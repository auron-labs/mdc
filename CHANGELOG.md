# Changelog

## [1.1.1](https://github.com/auron-labs/mdc/compare/v1.1.0...v1.1.1) (2026-12-29)


### Bug Fixes

* respect the project name set by a compose project ([427cf6f](https://github.com/auron-labs/mdc/commit/427cf6fd8f7649da81dc47f61115e85ede21768e))

## [1.1.0](https://github.com/auron-labs/mdc/compare/v1.0.1...v1.1.0) (2026-12-25)


### Features

* show build steps and output in the live view ([0c476a9](https://github.com/auron-labs/mdc/commit/0c476a9b2c12b24cb960e4ec2bd6bf699b73f141))
* show build steps and their output in the live view ([2f2b333](https://github.com/auron-labs/mdc/commit/2f2b333ad724e093d2d540f8cca835c8d062978c))

## [1.0.1](https://github.com/auron-labs/mdc/compare/v1.0.0...v1.0.1) (2026-12-01)


### Bug Fixes

* release-please ([c473f4f](https://github.com/auron-labs/mdc/commit/c473f4f060e39dbe4aeb891be36075c6b7df8010))

## [1.0.0](https://github.com/auron-labs/mdc/compare/v0.3.1...v1.0.0) (2026-11-23)


### ⚠ BREAKING CHANGES

* rebuild mdc on the compose SDK

### Features

* add image commands ([9b76276](https://github.com/auron-labs/mdc/commit/9b7627662c4dc2ff7abed2dbf70336bf8d052346))
* add inspection commands ([c48028c](https://github.com/auron-labs/mdc/commit/c48028c9f8f16d0998636011556339cb8fe0a26c))
* add lifecycle commands ([fb8c67e](https://github.com/auron-labs/mdc/commit/fb8c67e64e17740933864a109c321d944e9f85bb))
* add live progress view ([3656d42](https://github.com/auron-labs/mdc/commit/3656d4256690dd273f20ac70ace624b2016a1ab7))
* add more commands ([960beb9](https://github.com/auron-labs/mdc/commit/960beb927a4a5e1cc19172b045d794a62bfb6b65))
* add streaming commands ([548ca36](https://github.com/auron-labs/mdc/commit/548ca36689b70097b7b0fd1a0b70c48e0b089b98))
* **cli:** add compose build routing with bounded buffering ([d761e8e](https://github.com/auron-labs/mdc/commit/d761e8e7d51e381617d1f96981c4e66966d860ae))
* **cli:** add live up status board and tty smoke test ([90ce2ba](https://github.com/auron-labs/mdc/commit/90ce2ba409ecab5e378c8cb3845edbc30d25e1a4))
* **cli:** add multi-project compose runner ([ff45f99](https://github.com/auron-labs/mdc/commit/ff45f99d86036f89cfe676252b1e8d07bca4f741))
* **cli:** add top-level images aggregation with fallback handling ([b39f116](https://github.com/auron-labs/mdc/commit/b39f1165bc2c312be7adbb576021d305b524f497))
* **cli:** enforce serial-only events mode ([d02dd88](https://github.com/auron-labs/mdc/commit/d02dd88e7e4bc4bf2257b711034e8eb2a5d1d206))
* **cli:** forward stdin to docker compose ([a9164f2](https://github.com/auron-labs/mdc/commit/a9164f229b230478dd07bca49e27b21341578cdd))
* **cli:** preserve attached up streaming ([5231bfa](https://github.com/auron-labs/mdc/commit/5231bfae42a4dbbb819cf7c65cf9f0c90236121a))
* **cli:** style ps output with colors when writing to a tty ([be8c01c](https://github.com/auron-labs/mdc/commit/be8c01c329e85458c989fe0bb403ebca86d2eba1))
* **cli:** tighten logs follow-mode routing and failure coverage ([1f3d665](https://github.com/auron-labs/mdc/commit/1f3d6657ada60bbb5e77e063f8395ebedb75f921))
* improve cli ([2a4d442](https://github.com/auron-labs/mdc/commit/2a4d4421ae3352a8a14e03c9378ea622e3cc7521))
* improve passthrough commands ([2f0e9d1](https://github.com/auron-labs/mdc/commit/2f0e9d14af2bf40a3b7a9a4b4cfdc4f61b3a6206))
* improve release workflow ([9e2549a](https://github.com/auron-labs/mdc/commit/9e2549a58d607be050aac4cbc86cac4ee7dcaf4c))
* summarize live compose results ([5c3f9d7](https://github.com/auron-labs/mdc/commit/5c3f9d7f966d99ceb8e24fb648bd360bb6689cba))


### Bug Fixes

* allow go install by dropping exclude directives ([b2877a1](https://github.com/auron-labs/mdc/commit/b2877a153ba94d8fec9e2239636eb8eecec1c1f6))
* **cli:** cancel compose runs on interrupt ([cc6e585](https://github.com/auron-labs/mdc/commit/cc6e585c0244aa6e1509fd7fde6e08d5a2425f3d))
* **cli:** detect only top-level compose ps ([4cd1a6c](https://github.com/auron-labs/mdc/commit/4cd1a6ce59701c1b40f14484a1cc416e3d40ce6b))
* **cli:** honor quiet targets in buffered output ([7204ebb](https://github.com/auron-labs/mdc/commit/7204ebb9165af912e9e7d6c05df9ed437ecb74ac))
* **cli:** isolate compose project names ([150cd3e](https://github.com/auron-labs/mdc/commit/150cd3e6c7a5f7cf76f9fd2f287dcd5f5453647d))
* **cli:** preserve compose directory names ([afbc04f](https://github.com/auron-labs/mdc/commit/afbc04f1e8cd3cbb1ea6c771df0021cee40156eb))
* **cli:** reduce pull output noise ([a4447c9](https://github.com/auron-labs/mdc/commit/a4447c960f883a6ae9ea34be7c10eee61e0d0fbf))
* **cli:** stream compose output per target ([55abab8](https://github.com/auron-labs/mdc/commit/55abab8219ab5589cd996625bef897c798bb57d2))
* keep live status within terminal bounds ([453b82b](https://github.com/auron-labs/mdc/commit/453b82b9b789ccce1bff17bf4682a744b301a8dd))
* normalize compose diagnostics ([112e2a5](https://github.com/auron-labs/mdc/commit/112e2a5f618addd0097b445eed62490083a7d16a))
* **release:** match homebrew archive ids ([c037826](https://github.com/auron-labs/mdc/commit/c0378268620b5ad6336dc3ba26cce70245956386))
* strip colour from errors on non-terminal stderr ([de5c2af](https://github.com/auron-labs/mdc/commit/de5c2af05520c3774e12556a417da24594ebfca1))


### Code Refactoring

* rebuild mdc on the compose SDK ([075e3fb](https://github.com/auron-labs/mdc/commit/075e3fb34f29448adf7d88c57d1250a96978b836))

## [0.3.1](https://github.com/aaronflorey/mdc/compare/v0.3.0...v0.3.1) (2026-05-19)


### Bug Fixes

* **cli:** reduce pull output noise ([c41a44d](https://github.com/aaronflorey/mdc/commit/c41a44d6bf58b1922ae0cc7bb6de9fa159a20ccc))

## [0.3.0](https://github.com/aaronflorey/mdc/compare/v0.2.1...v0.3.0) (2026-05-19)


### Features

* **cli:** Add multi-project compose runner ([8d6bfc4](https://github.com/aaronflorey/mdc/commit/8d6bfc414479b4ab068b19a90f741e785d2b4f77))
* improve release workflow ([9f44890](https://github.com/aaronflorey/mdc/commit/9f448903705894534ec0e836722f7e68a7b37ab2))


### Bug Fixes

* **cli:** Cancel compose runs on interrupt ([f0d274f](https://github.com/aaronflorey/mdc/commit/f0d274f469c70a7a8b85ef171f3a7281432f160c))
* **cli:** Detect only top-level compose ps ([5462650](https://github.com/aaronflorey/mdc/commit/5462650a3ee493a01d0a5fd541ccac98b690146d))
* **cli:** Isolate compose project names ([e74f461](https://github.com/aaronflorey/mdc/commit/e74f461af5a2f382f5111ce4084a7446b9ab49ff))
* **cli:** preserve compose directory names ([504fbd8](https://github.com/aaronflorey/mdc/commit/504fbd8879d3bf810655367582e9415d33deb61c))
* **cli:** Stream compose output per target ([1981a55](https://github.com/aaronflorey/mdc/commit/1981a5598e01056e2fbb54ede0f00348a1c138e6))
* **release:** Match Homebrew archive ids ([1375f99](https://github.com/aaronflorey/mdc/commit/1375f9922a554d14d949f9cceaca72a2c865aac7))

## [0.2.0](https://github.com/aaronflorey/mdc/compare/v0.1.0...v0.2.0) (2026-04-15)


### Features

* **cli:** Add multi-project compose runner ([8d6bfc4](https://github.com/aaronflorey/mdc/commit/8d6bfc414479b4ab068b19a90f741e785d2b4f77))


### Bug Fixes

* **cli:** Cancel compose runs on interrupt ([f0d274f](https://github.com/aaronflorey/mdc/commit/f0d274f469c70a7a8b85ef171f3a7281432f160c))
* **cli:** Detect only top-level compose ps ([5462650](https://github.com/aaronflorey/mdc/commit/5462650a3ee493a01d0a5fd541ccac98b690146d))
* **cli:** Isolate compose project names ([e74f461](https://github.com/aaronflorey/mdc/commit/e74f461af5a2f382f5111ce4084a7446b9ab49ff))
