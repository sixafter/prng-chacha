# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Date format: `YYYY-MM-DD`

---
## [Unreleased]

### Added
- **feature:** Added the `test-race` make target, which runs the unit tests with the race detector, and a CI step that runs it.

### Changed
### Deprecated
### Removed
### Fixed
### Security

---

## [1.24.1] - 2026-12-31

### Added
### Changed
### Deprecated
### Removed
### Fixed
- **defect:** Fixed a panic (`chacha20: counter overflow`) in `Read`, including the global `Reader`, once a single pooled PRNG instance had produced 256 GiB with one key. `Read` now switches to a new key before that limit, even when key rotation is disabled.
- **defect:** Fixed the `signature-verify` make target, which compared module checksums instead of verifying the release signatures.

### Security

---

## [1.24.0] - 2026-12-31

### Added
- **feature:** Added the `WithStats` option to enable collection of runtime statistics.

### Changed
- **debt:** Upgraded CI dependencies to their latest stable versions.
- **feature:** Runtime statistics are now off by default to improve concurrent read throughput. `Stats` reports zero for all values unless enabled with `WithStats(true)`.
- **feature:** Added `Stats` to `Interface`. Any custom implementation or mock of `Interface` must add this method.

### Deprecated
### Removed
### Fixed
### Security
- **defect:** Fixed a race condition in key rotation that caused `Read` to intermittently return predictable output when rotation is enabled (`WithEnableKeyRotation(true)`). Key rotation is disabled by default, and the global `Reader` is not affected.

---

## [1.23.0] - 2026-12-24

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security
- risk: Set full `go version` to `1.27.5` in `go.mod`.

---

## [1.22.0] - 2026-12-17

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security
- **risk:** Upgraded to `golang.org/x/crypto` `v0.62.0`.

---

## [1.21.0] - 2026-12-13

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security
- **risk:** Upgraded to `golang.org/x/crypto` `v0.61.0`.

---

## [1.20.0] - 2026-12-06

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security
- **risk:** Upgraded to `golang.org/x/crypto` `v0.60.0`.

---

## [1.19.0] - 2026-11-09

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.18.0] - 2026-10-11

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.17.1] - 2026-09-14

### Added
### Changed
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.17.0] - 2026-08-22

### Added
### Changed
- **debt:** Upgraded to [Go 1.27](https://go.dev/doc/go1.27).
- **debt:** Upgraded dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.6] - 2026-08-13

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.5] - 2026-07-12

### Added
### Changed
### Deprecated
### Removed
### Fixed
### Security
- **debt:** Upgraded all dependencies to their latest stable versions (`golang.org/x/crypto v0.54.0`).

---

## [1.16.4] - 2026-06-29

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.3] - 2026-05-08

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.
- **debt:** Upgraded [Cosign](https://github.com/sigstore/cosign-installer) to latest stable version.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.2] - 2026-05-08

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.1] - 2026-04-08

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.16.0] - 2026-03-14

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions, which includes `golang.org/x/crypto`.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.15.0] - 2026-02-12

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions, which includes Go 1.26.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.14.0] - 2026-01-22

### Added
- **feature:** Added internal usage tracking and key rotation statistics for monitoring cipher lifecycle.

### Changed
- **debt:** Upgraded copyright notice to include 2026.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.13.0] - 2026-01-16

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions, which includes `golang.org/x/crypto v0.47.0` with [Go 1.25.6](https://go.dev/doc/devel/release#go1.25.0).

### Deprecated
### Removed
### Fixed
### Security

---

## [1.12.0] - 2025-12-29

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.
- **risk:** Add retry logic to signature verification make target to handle transient network errors.
- **debt:** `WithShards` now normalizes zero or negative values to `runtime.GOMAXPROCS(0)`.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.11.0] - 2025-12-13

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.10.1] - 2025-11-21

### Added
### Changed
### Deprecated
### Removed
### Fixed
- **defect:** Fixed verify-signature make target to use correct project name.

### Security
- **risk:** Go module verification accepts a specific version of Go for checksum verification.


---

## [1.10.1] - 2025-11-21

### Added
### Changed
### Deprecated
### Removed
### Fixed
- **defect:** Fixed verify-signature make target to use correct project name.

### Security
- **risk:** Go module verification accepts a specific version of Go for checksum verification.

---

## [1.10.0] - 2025-11-20

### Added
- **risk**: Added signature verification make target to match the README instructions.
- **risk:** Add go module verification make target to verify module checksums.

### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
- **defect:** Fixed `README.md` instructions for verifying module checksums.

### Security

---

## [1.9.0] - 2025-11-07

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.8.0] - 2025-10-16

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.
- **debt:** Updated documentation and Go-doc comments.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.7.0] - 2025-10-08

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.
- **debt:** Updated documentation and Go-doc comments.
- **debt:** Replaced panic-based failure handling in `NewReader()` with explicit error propagation.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.6.0] - 2025-09-30

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.5.0] - 2025-09-15

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.4.0] - 2025-09-09

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.3.0] - 2025-09-01

### Added
### Changed
- **debt:** Upgraded all dependencies to their latest stable versions.
- **risk:** Updated copyright to reflect date range through present year.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.2.0] - 2025-08-13

### Added
### Changed
- **debt:** Updated to Go 1.25 to leverage the latest language features and performance improvements.

### Deprecated
### Removed
### Fixed
### Security

---

## [1.0.1] - 2025-07-18

### Added
### Changed
### Deprecated
### Removed
### Fixed
- **defect:** Corrected CHANGELOG.

### Security

---

## [1.0.0] - 2025-07-18

### Added
- **feature:** Initial commit.

### Changed
### Deprecated
### Removed
### Fixed
### Security

[Unreleased]: https://github.com/sixafter/prng-chacha/compare/v1.24.1...HEAD
[1.24.1]: https://github.com/sixafter/prng-chacha/compare/v1.24.0...v1.24.1
[1.24.0]: https://github.com/sixafter/prng-chacha/compare/v1.23.0...v1.24.0
[1.23.0]: https://github.com/sixafter/prng-chacha/compare/v1.22.0...v1.23.0
[1.22.0]: https://github.com/sixafter/prng-chacha/compare/v1.21.0...v1.22.0
[1.21.0]: https://github.com/sixafter/prng-chacha/compare/v1.20.0...v1.21.0
[1.20.0]: https://github.com/sixafter/prng-chacha/compare/v1.19.0...v1.20.0
[1.19.0]: https://github.com/sixafter/prng-chacha/compare/v1.18.0...v1.19.0
[1.18.0]: https://github.com/sixafter/prng-chacha/compare/v1.17.1...v1.18.0
[1.17.1]: https://github.com/sixafter/prng-chacha/compare/v1.17.0...v1.17.1
[1.17.0]: https://github.com/sixafter/prng-chacha/compare/v1.16.6...v1.17.0
[1.16.6]: https://github.com/sixafter/prng-chacha/compare/v1.16.5...v1.16.6
[1.16.5]: https://github.com/sixafter/prng-chacha/compare/v1.16.4...v1.16.5
[1.16.4]: https://github.com/sixafter/prng-chacha/compare/v1.16.3...v1.16.4
[1.16.3]: https://github.com/sixafter/prng-chacha/compare/v1.16.2...v1.16.3
[1.16.2]: https://github.com/sixafter/prng-chacha/compare/v1.16.1...v1.16.2
[1.16.1]: https://github.com/sixafter/prng-chacha/compare/v1.16.0...v1.16.1
[1.16.0]: https://github.com/sixafter/prng-chacha/compare/v1.15.0...v1.16.0
[1.15.0]: https://github.com/sixafter/prng-chacha/compare/v1.14.0...v1.15.0
[1.14.0]: https://github.com/sixafter/prng-chacha/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/sixafter/prng-chacha/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/sixafter/prng-chacha/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/sixafter/prng-chacha/compare/v1.10.1...v1.11.0
[1.10.1]: https://github.com/sixafter/prng-chacha/compare/v1.10.0...v1.10.1
[1.10.0]: https://github.com/sixafter/prng-chacha/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/sixafter/prng-chacha/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/sixafter/prng-chacha/compare/v1.7.0...v1.8.0
[1.7.0]: https://github.com/sixafter/prng-chacha/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/sixafter/prng-chacha/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/sixafter/prng-chacha/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/sixafter/prng-chacha/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/sixafter/prng-chacha/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/sixafter/prng-chacha/compare/v1.0.1...v1.2.0
[1.0.1]: https://github.com/sixafter/prng-chacha/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/sixafter/prng-chacha/compare/fa8c7dece7bdfb898d191752cdf6f5b885d43c5b...v1.0.0

[MUST]: https://datatracker.ietf.org/doc/html/rfc2119
[MUST NOT]: https://datatracker.ietf.org/doc/html/rfc2119
[SHOULD]: https://datatracker.ietf.org/doc/html/rfc2119
[SHOULD NOT]: https://datatracker.ietf.org/doc/html/rfc2119
[MAY]: https://datatracker.ietf.org/doc/html/rfc2119
[SHALL]: https://datatracker.ietf.org/doc/html/rfc2119
[SHALL NOT]: https://datatracker.ietf.org/doc/html/rfc2119
[REQUIRED]: https://datatracker.ietf.org/doc/html/rfc2119
[RECOMMENDED]: https://datatracker.ietf.org/doc/html/rfc2119
[NOT RECOMMENDED]: https://datatracker.ietf.org/doc/html/rfc2119
