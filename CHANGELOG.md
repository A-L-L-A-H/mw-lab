# Changelog

## [1.0.1](https://github.com/A-L-L-A-H/mw-lab/compare/v1.0.0...v1.0.1) (2026-12-05)


### Bug Fixes

* **release:** use valid pinned container actions ([#20](https://github.com/A-L-L-A-H/mw-lab/issues/20)) ([2efd721](https://github.com/A-L-L-A-H/mw-lab/commit/2efd721158e653b62e1f2e52f1b14340a77d9871))


### Miscellaneous Chores

* **deps:** bump the actions-major group across 1 directory with 4 updates ([#14](https://github.com/A-L-L-A-H/mw-lab/issues/14)) ([87816e4](https://github.com/A-L-L-A-H/mw-lab/commit/87816e471037481fd1ee5ac244f92a1e6734948a))
* **main:** release 1.0.1 ([#21](https://github.com/A-L-L-A-H/mw-lab/issues/21)) ([dc2b50f](https://github.com/A-L-L-A-H/mw-lab/commit/dc2b50f01c564228ce3a4d8ad365ece8e81402a7))

## 1.0.0 (2026-12-04)


### Features

* add asymmetric mw-rid JWKS SSO verification with ADR-001 strict RS256 ([c78d87d](https://github.com/A-L-L-A-H/mw-lab/commit/c78d87d1e06cd9553af0046db0391ea1efef9304))
* **ci:** add 3-stage DAG mission dispatcher, push hook wiring, and trigger-ci endpoint ([9cdd809](https://github.com/A-L-L-A-H/mw-lab/commit/9cdd809548ef9d6aa1b29540101c39c422ad5ceb))
* **ci:** add HMAC-SHA256 webhook trigger handler (T15) ([bfe0282](https://github.com/A-L-L-A-H/mw-lab/commit/bfe0282748035001b3cd37198d8ce0bd184ca48e))
* **ci:** add local CI runner with SQLite run persistence (T14) ([65f81cc](https://github.com/A-L-L-A-H/mw-lab/commit/65f81cce7037c5550142634744cfe5e7eeef002e))
* **ci:** add SVG badges, GET /api/ci/runs, and ntfy failure notifier (T16) ([1bbba0b](https://github.com/A-L-L-A-H/mw-lab/commit/1bbba0bf66da5aaa3eae1b220dd8a718c6e98c07))
* **mw-lab:** sovereign Git server, Smart HTTP, LFS 9Drive proxy, mirrors, webhooks ([a170226](https://github.com/A-L-L-A-H/mw-lab/commit/a170226dfaeb72aba600e15f24bbc7860a1f0edb))
* **release:** prepare production release ([#17](https://github.com/A-L-L-A-H/mw-lab/issues/17)) ([ed22ebd](https://github.com/A-L-L-A-H/mw-lab/commit/ed22ebd17893f52b244faed01ed8671688e10918))
* **release:** seed release manifest and document workspace API ([#16](https://github.com/A-L-L-A-H/mw-lab/issues/16)) ([c1eb128](https://github.com/A-L-L-A-H/mw-lab/commit/c1eb1283f697e0c9b60e393052627c8b3c059827))
* **server:** wire local CI runner, badges, webhook, and ntfy notifier (T17) ([61b2435](https://github.com/A-L-L-A-H/mw-lab/commit/61b2435280f9512dd0be2281ae8dc3fcdfdbb6ac))


### Bug Fixes

* **ci:** drop dependabot ecosystems without manifests ([#10](https://github.com/A-L-L-A-H/mw-lab/issues/10)) ([4e596aa](https://github.com/A-L-L-A-H/mw-lab/commit/4e596aadf3361b1de39053e3d5e14aff1f9348dd))
* **gitignore:** anchor root binary ignore so cmd/mw-lab/main.go is tracked ([30ca184](https://github.com/A-L-L-A-H/mw-lab/commit/30ca18409c240303742a0cee11046e478ced3945))


### Documentation

* standardize README format across MoonWitness repos ([#1](https://github.com/A-L-L-A-H/mw-lab/issues/1)) ([dbeea8e](https://github.com/A-L-L-A-H/mw-lab/commit/dbeea8e2dc63a072318af255b8dc79b7bfee2ef6))


### Build System

* **release:** configure path-based release please ([#18](https://github.com/A-L-L-A-H/mw-lab/issues/18)) ([706e330](https://github.com/A-L-L-A-H/mw-lab/commit/706e33028e9d25965837cce4e8d8b5ee65292047))


### Continuous Integration

* **release:** fix pinned mw-gdrive checkout paths ([#15](https://github.com/A-L-L-A-H/mw-lab/issues/15)) ([33e48fa](https://github.com/A-L-L-A-H/mw-lab/commit/33e48fa64c40a8022aa20588db669378cdc3ac5d))


### Miscellaneous Chores

* converge repo-hygiene-ci-2026-11-27 to main (Wave 10) ([#3](https://github.com/A-L-L-A-H/mw-lab/issues/3)) ([7cd57d7](https://github.com/A-L-L-A-H/mw-lab/commit/7cd57d72e0f9369d30c661febcf8c8f80c09758e))
* **deps:** bump github.com/labstack/echo/v4 from 4.16.3 to 4.16.6 ([#4](https://github.com/A-L-L-A-H/mw-lab/issues/4)) ([5d1bfe6](https://github.com/A-L-L-A-H/mw-lab/commit/5d1bfe648399fecef36e4fb2a55a5906ac739641))
* **deps:** bump the actions-major group across 1 directory with 3 updates ([#6](https://github.com/A-L-L-A-H/mw-lab/issues/6)) ([d40d31c](https://github.com/A-L-L-A-H/mw-lab/commit/d40d31c17d5db08846fc9e311e1d3107524922d1))
* **deps:** consolidate dependabot updates ([#11](https://github.com/A-L-L-A-H/mw-lab/issues/11)) ([ccdd94d](https://github.com/A-L-L-A-H/mw-lab/commit/ccdd94d6ee8623aca331097926899ad89bb6a604))
* **lab:** promote validated production changes to main ([3dbbe08](https://github.com/A-L-L-A-H/mw-lab/commit/3dbbe08da06f51a4b066d5d73906cb8cb6737af5))
* repo hygiene (LICENSE, CONTRIBUTING, SECURITY, .env.example) and CI workflow ([#2](https://github.com/A-L-L-A-H/mw-lab/issues/2)) ([bf01af8](https://github.com/A-L-L-A-H/mw-lab/commit/bf01af82801ac46e3862359e4e23233e92c37e4e))
